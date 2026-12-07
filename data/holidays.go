package data

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// HolidayColumns: a row per day off (kind holiday) or make-up working day (kind workday) of a country (ISO 3166-1
// alpha-2), nationwide (subdivision empty) or in one subdivision (ISO 3166-2); the row's period is the day, name
// the holiday in the country's language. The years a country covers are the whole years its rows fall in, from
// the first to the last: a row of kind covered (name empty), spanning whole years, reaches the years without a day
// off or make-up day at either end (Ukraine has no days off under martial law from 2022, Bouvet Island none at all).
// Rows are sorted by country, then day (sortRows), so a country's rows are found by binary search where the package
// is mapped.
var HolidayColumns = []string{"country", "subdivision", "name", "kind"}

// holidays is one package for every country: the whole table is under 8 MB, so it is released whole and read where
// it is mapped (launchpad docs/platform/gears.md section 3.3). Each country comes from its most authoritative source:
// China from the State Council's notices (cnNotices), the others from vacanza/holidays. Official documents of state
// organs are not protected by copyright (中华人民共和国著作权法 第五条), so China's rows are public domain and the
// package carries vacanza/holidays' MIT License for the rest.
//
// The package is possibly stale (launchpad docs/platform/gears.md section 3.3) after its most frequent source's period:
// vacanza/holidays releases on the 1st and 3rd Tuesday of each month (https://github.com/vacanza/holidays#readme),
// the State Council once a year. It covers what the State Council's last notice names: the year it arranges, to the
// end of that year; the other countries follow rules expanded to vacanzaYears, which no source gives as a reach.
var holidays = build.Recipe{
	License: vacanzaLicense, Attribution: vacanzaAttribution + "; CN from the State Council's notices (public domain)",
	Updates: "P2W",
	Sources: func(time.Time) map[string]string {
		out := maps.Clone(cnNoticeURLs)
		maps.Copy(out, vacanzaURLs)
		return out
	},
	Build: func(sources *os.Root, recorded []datapack.Source) (datapack.Meta, []datapack.Row, error) {
		meta := datapack.Meta{Columns: HolidayColumns, Keys: map[string][]string{}}
		rows, err := holidayRows("CN", cnNotices, sources)
		if err != nil {
			return meta, nil, err
		}
		if len(rows) > 0 {
			meta.Covers = fmt.Sprintf("%d-12-31", datapack.DayTime(rows[len(rows)-1].From).Year())
		}
		more, err := vacanzaHolidays(sources, recorded)
		return meta, sortRows(append(rows, more...), "country"), err
	},
}

// vacanzaHolidays gives the rows of every country of vacanza/holidays 0.110 but China: its days off nationwide and
// those its subdivisions add (kind holiday), and the weekend days it makes working days (kind workday).
func vacanzaHolidays(sources *os.Root, recorded []datapack.Source) ([]datapack.Row, error) {
	entries, err := runVacanza(sources, recorded, "countries")
	if err != nil {
		return nil, err
	}
	var rows []datapack.Row
	for _, cc := range slices.Sorted(maps.Keys(entries)) {
		if cc == "CN" {
			continue
		}
		e := entries[cc]
		country := make([]datapack.Row, 0, len(e.Rows))
		for _, r := range e.Rows {
			t, err := time.Parse(time.DateOnly, r[0])
			if err != nil {
				return nil, err
			}
			d := datapack.Day(t)
			country = append(country, datapack.Row{From: d, To: d + 1, Values: map[string]string{
				"country": cc, "subdivision": r[1], "name": r[2], "kind": r[3],
			}})
		}
		rows = append(rows, covered(country, e.First, e.Last, map[string]string{"country": cc, "subdivision": "", "name": "", "kind": "covered"})...)
	}
	return rows, nil
}

func sortRows(rows []datapack.Row, column string) []datapack.Row {
	slices.SortStableFunc(rows, func(a, b datapack.Row) int {
		if c := strings.Compare(a.Values[column], b.Values[column]); c != 0 {
			return c
		}
		return cmp.Compare(a.From, b.From)
	})
	return rows
}

func covered(rows []datapack.Row, first, last int, values map[string]string) []datapack.Row {
	lo, hi := int64(math.MaxInt64), int64(math.MinInt64)
	for _, r := range rows {
		lo, hi = min(lo, r.From), max(hi, r.To-1)
	}
	if len(rows) > 0 && datapack.DayTime(lo).Year() == first && datapack.DayTime(hi).Year() == last {
		return rows
	}
	from, to := datapack.Day(time.Date(first, 1, 1, 0, 0, 0, 0, time.UTC)), datapack.Day(time.Date(last+1, 1, 1, 0, 0, 0, 0, time.UTC))
	return append(rows, datapack.Row{From: from, To: to, Values: values})
}

// holidayRows reads a transcription in the form of cnNotices, checking that each archived notice carries the
// document number the transcription gives it (the measures of 1999, 国务院令第270号, a scanned PDF, are not checked).
func holidayRows(country, table string, sources *os.Root) ([]datapack.Row, error) {
	type day struct {
		date       time.Time
		kind, name string
	}
	var days []day
	for n, line := range strings.Split(table, "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) == 0:
			continue
		case f[0] == "notice" && len(f) == 3:
			if strings.HasSuffix(f[1], ".pdf") {
				continue
			}
			b, err := sources.ReadFile(f[1])
			if err != nil {
				return nil, err
			}
			if !bytes.Contains(b, []byte(f[2])) {
				return nil, fmt.Errorf("%s does not carry %s", f[1], f[2])
			}
			continue
		case f[0] == "replaces" && len(f) == 3:
			days = slices.DeleteFunc(days, func(d day) bool { return fmt.Sprint(d.date.Year()) == f[1] && d.name == f[2] })
			continue
		case len(f) != 3 || f[1] != "holiday" && f[1] != "workday":
			return nil, fmt.Errorf("line %d: %q is not <day or from..to> <holiday|workday> <name>", n+1, line)
		}
		from, to, _ := strings.Cut(f[0], "..")
		if to == "" {
			to = from
		}
		a, err1 := time.Parse(time.DateOnly, from)
		b, err2 := time.Parse(time.DateOnly, to)
		if err1 != nil || err2 != nil || b.Before(a) {
			return nil, fmt.Errorf("line %d: %q is not a day or a range of days", n+1, f[0])
		}
		if f[1] == "workday" && (a != b || a.Weekday() != time.Saturday && a.Weekday() != time.Sunday) {
			return nil, fmt.Errorf("line %d: a make-up working day is one weekend day, not %s", n+1, f[0])
		}
		for d := a; !d.After(b); d = d.AddDate(0, 0, 1) {
			days = append(days, day{d, f[1], f[2]})
		}
	}
	slices.SortStableFunc(days, func(a, b day) int { return a.date.Compare(b.date) })
	rows := make([]datapack.Row, 0, len(days))
	for i, d := range days {
		if i > 0 && days[i-1].date.Equal(d.date) {
			return nil, fmt.Errorf("%s is listed twice", d.date.Format(time.DateOnly))
		}
		day := datapack.Day(d.date)
		rows = append(rows, datapack.Row{From: day, To: day + 1, Values: map[string]string{
			"country": country, "name": d.name, "kind": d.kind,
		}})
	}
	return rows, nil
}
