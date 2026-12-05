package data

import (
	"bytes"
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
// the holiday in the country's language. The years a package covers are the whole years its rows fall in, from
// the first to the last: a row of kind covered (name empty), spanning whole years, reaches the years without a day
// off or make-up day at either end (Ukraine has no days off under martial law from 2022, Bouvet Island none at all).
var HolidayColumns = []string{"country", "subdivision", "name", "kind"}

// holidays is split by country (launchpad docs/platform/gears.md section 3.3), each country from its most
// authoritative source: China from the State Council's notices (cnNotices), the others from vacanza/holidays
// (vacanzaCountries). Official documents of state organs are not protected by copyright (中华人民共和国著作权法
// 第五条), so China's package is public domain.
var holidays = build.Recipe{
	Sources: func(time.Time) map[string]string {
		out := maps.Clone(cnNoticeURLs)
		maps.Copy(out, vacanzaURLs)
		return out
	},
	Units: append([]string{datapack.CountryUnit + "CN"}, prefixed(datapack.CountryUnit, vacanzaCountries)...),
	Unit: func(unit string) build.Package {
		meta := datapack.Meta{Columns: HolidayColumns, Keys: map[string][]string{"subdivision": {"subdivision"}}}
		cc := strings.TrimPrefix(unit, datapack.CountryUnit)
		if cc != "CN" {
			return build.Package{
				License: vacanzaLicense, Attribution: vacanzaAttribution, Files: []string{dateutilWheel, holidaysWheel},
				Build: func(sources *os.Root, recorded []datapack.Source) (datapack.Meta, []datapack.Row, error) {
					rows, err := vacanzaHolidays(cc, sources, recorded)
					return meta, rows, err
				},
			}
		}
		return build.Package{License: "public domain", Files: slices.Sorted(maps.Keys(cnNoticeURLs)), Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
			rows, err := holidayRows("CN", cnNotices, sources)
			return meta, rows, err
		}}
	},
}

func prefixed(prefix string, list []string) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = prefix + s
	}
	return out
}

// vacanzaHolidays gives a country's rows from vacanza/holidays 0.110: its days off nationwide and those its subdivisions
// add (kind holiday), and the weekend days it makes working days (kind workday).
func vacanzaHolidays(cc string, sources *os.Root, recorded []datapack.Source) ([]datapack.Row, error) {
	entries, err := runVacanza(sources, recorded, "countries", len(vacanzaCountries))
	if err != nil {
		return nil, err
	}
	got := slices.Sorted(maps.Keys(entries))
	if want := append([]string{"CN"}, vacanzaCountries...); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		return nil, fmt.Errorf("vacanza/holidays gives countries %v: update vacanzaCountries", got)
	}
	e := entries[cc]
	rows := make([]datapack.Row, 0, len(e.Rows))
	for _, r := range e.Rows {
		t, err := time.Parse(time.DateOnly, r[0])
		if err != nil {
			return nil, err
		}
		d := datapack.Day(t)
		rows = append(rows, datapack.Row{From: d, To: d + 1, Values: map[string]string{
			"country": cc, "subdivision": r[1], "name": r[2], "kind": r[3],
		}})
	}
	return covered(rows, e.First, e.Last, map[string]string{"country": cc, "subdivision": "", "name": "", "kind": "covered"}), nil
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
