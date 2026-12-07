package data

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/calendar/cldrtext"
)

// cldr-json (https://github.com/unicode-org/cldr-json, Unicode License v3) publishes CLDR resolved per locale: the
// npm packages cldr-cal-<calendar>-full hold main/<locale>/ca-<calendar>.json, cldr-numbers-full each locale's default numbering system and cldr-core the supplemental data.
const cldrVersion = "48.0.0"

func calendarTextPackages() []string {
	out := []string{"cldr-numbers-full", "cldr-core"}
	for _, p := range cldrCalendarPackages {
		out = append(out, "cldr-cal-"+p+"-full")
	}
	return out
}

var cldrCalendarPackages = []string{"buddhist", "chinese", "coptic", "dangi", "ethiopic", "hebrew", "indian", "islamic", "japanese", "persian", "roc"}

const cldrAttribution = "Unicode CLDR " + cldrVersion + " (cldr-json), Copyright Unicode, Inc., licensed under the " +
	"Unicode License v3 (https://www.unicode.org/license.txt)"

// calendarText is one package: all of CLDR 48.0.0's locales fit in well under 8 MB, so the table is released whole
// and read where it is mapped (launchpad docs/platform/gears.md section 3.3); a locale resolves through its likely
// subtags and parents down to root (und), as UTS #35 part 1 section 4.4 resolves bundles.
var calendarText = build.Recipe{
	Snapshot: true,
	License:  "Unicode-3.0", Attribution: cldrAttribution,
	// CLDR releases twice a year (https://cldr.unicode.org/index/process).
	Updates: "P6M",
	Sources: func(time.Time) map[string]string {
		out := map[string]string{}
		for _, name := range calendarTextPackages() {
			out[name+".tgz"] = "https://registry.npmjs.org/" + name + "/-/" + name + "-" + cldrVersion + ".tgz"
		}
		return out
	},
	Build: buildCalendarText,
}

// CalendarTextColumns: a row per locale and calendar ("zh/chinese") of cldr-json 48.0.0: patterns is the JSON of
// the full, long, medium and short date formats ([4]cldrtext.TextPattern); months, leap, eras, days and cyclic
// the JSON of the name sets they use and the week rules of the locale's region when a pattern has a week year (the
// fields of CalendarText); digits the ten digits of the locale's default numbering system followed by its minus
// sign. Rows "likely/<language or language-region>" have the likely subtags (CLDR likelySubtags) in patterns, rows
// "parent/<locale>" the parent locale (CLDR parentLocales).
var CalendarTextColumns = []string{"key", "patterns", "months", "leap", "eras", "days", "cyclic", "week", "digits"}

// japaneseEraNames keeps the eras from Meiji (CLDR 48.0.0 japanese era 232) on, the ones the Gear counts years in.
func japaneseEraNames(eras map[string]map[string]string) map[string]map[string]string {
	out := map[string]map[string]string{}
	for width, names := range eras {
		out[width] = map[string]string{}
		for k := 232; k <= 236; k++ {
			out[width][fmt.Sprint(k)] = names[fmt.Sprint(k)]
		}
	}
	return out
}

var calendarIDs = map[string]string{
	"ca-buddhist.json": "buddhist", "ca-chinese.json": "chinese", "ca-coptic.json": "coptic", "ca-dangi.json": "dangi",
	"ca-ethiopic.json": "ethiopic", "ca-ethiopic-amete-alem.json": "ethioaa", "ca-hebrew.json": "hebrew",
	"ca-indian.json": "indian", "ca-islamic-civil.json": "islamic-civil", "ca-islamic-tbla.json": "islamic-tbla",
	"ca-islamic-umalqura.json": "islamic-umalqura", "ca-japanese.json": "japanese", "ca-persian.json": "persian",
	"ca-roc.json": "roc",
}

func readTgz(sources *os.Root, file string, keep func(name string) bool) (map[string][]byte, error) {
	f, err := sources.Open(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	out := map[string][]byte{}
	t := tar.NewReader(z)
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if h.Typeflag == tar.TypeReg && keep(h.Name) {
			if out[h.Name], err = io.ReadAll(io.LimitReader(t, 1<<24)); err != nil {
				return nil, fmt.Errorf("%s %s: %w", file, h.Name, err)
			}
		}
	}
}

type cldrPattern struct {
	Value   string
	Numbers string
}

func (p *cldrPattern) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, &p.Value)
	}
	var v struct {
		Value   string `json:"_value"`
		Numbers string `json:"_numbers"`
	}
	err := json.Unmarshal(b, &v)
	p.Value, p.Numbers = v.Value, v.Numbers
	return err
}

type cldrCalendar struct {
	Months        map[string]map[string]map[string]string `json:"months"`
	MonthPatterns map[string]map[string]struct {
		Leap string `json:"leap"`
	} `json:"monthPatterns"`
	Days           map[string]map[string]map[string]string `json:"days"`
	Eras           map[string]map[string]string            `json:"eras"`
	CyclicNameSets struct {
		Years struct {
			Format map[string]map[string]string `json:"format"`
		} `json:"years"`
	} `json:"cyclicNameSets"`
	DateFormats struct {
		Full, Long, Medium, Short cldrPattern
	} `json:"dateFormats"`
}

func flatten(m map[string]map[string]map[string]string) map[string]map[string]string {
	out := map[string]map[string]string{}
	for context, widths := range m {
		for width, names := range widths {
			out[context+"-"+width] = names
		}
	}
	return out
}

func buildCalendarText(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	core, err := readTgz(sources, "cldr-core.tgz", func(n string) bool { return path.Dir(n) == "package/supplemental" })
	if err != nil {
		return fail(err)
	}
	var systems struct {
		Supplemental struct {
			NumberingSystems map[string]struct {
				Digits string `json:"_digits"`
				Type   string `json:"_type"`
			} `json:"numberingSystems"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(core["package/supplemental/numberingSystems.json"], &systems); err != nil {
		return fail(fmt.Errorf("numberingSystems.json: %w", err))
	}
	system := func(name string) (string, error) {
		s, ok := systems.Supplemental.NumberingSystems[name]
		switch {
		case !ok:
			return "", fmt.Errorf("unknown numbering system %q", name)
		case s.Type == "numeric":
			return s.Digits, nil
		}
		return name, nil
	}
	numbers, err := readTgz(sources, "cldr-numbers-full.tgz", func(n string) bool { return path.Base(n) == "numbers.json" })
	if err != nil {
		return fail(err)
	}
	digits := map[string]string{}
	for n, b := range numbers {
		locale := path.Base(path.Dir(n))
		var f struct {
			Main map[string]struct {
				Numbers map[string]json.RawMessage `json:"numbers"`
			} `json:"main"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			return fail(fmt.Errorf("%s: %w", n, err))
		}
		var def string
		var symbols struct {
			MinusSign string `json:"minusSign"`
		}
		nums := f.Main[locale].Numbers
		if err := json.Unmarshal(nums["defaultNumberingSystem"], &def); err != nil {
			return fail(fmt.Errorf("%s: %w", n, err))
		}
		if err := json.Unmarshal(nums["symbols-numberSystem-"+def], &symbols); err != nil {
			return fail(fmt.Errorf("%s symbols of %s: %w", n, def, err))
		}
		d, err := system(def)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", n, err))
		}
		digits[locale] = d + symbols.MinusSign
	}
	week, err := weekRules(core)
	if err != nil {
		return fail(err)
	}
	likely, parents, err := calendarTextLocales(core, digits)
	if err != nil {
		return fail(err)
	}
	var rows []datapack.Row
	for _, p := range cldrCalendarPackages {
		file := "cldr-cal-" + p + "-full.tgz"
		files, err := readTgz(sources, file, func(n string) bool { return calendarIDs[path.Base(n)] != "" })
		if err != nil {
			return fail(err)
		}
		names := make([]string, 0, len(files))
		for n := range files {
			names = append(names, n)
		}
		slices.Sort(names)
		for _, n := range names {
			locale, cal := path.Base(path.Dir(n)), calendarIDs[path.Base(n)]
			var f struct {
				Main map[string]struct {
					Dates struct {
						Calendars map[string]cldrCalendar `json:"calendars"`
					} `json:"dates"`
				} `json:"main"`
			}
			if err := json.Unmarshal(files[n], &f); err != nil {
				return fail(fmt.Errorf("%s %s: %w", file, n, err))
			}
			key := strings.TrimPrefix(strings.TrimSuffix(path.Base(n), ".json"), "ca-")
			c, ok := f.Main[locale].Dates.Calendars[key]
			if !ok {
				return fail(fmt.Errorf("%s %s: no calendar %s", file, n, key))
			}
			d, ok := digits[locale]
			if !ok {
				return fail(fmt.Errorf("%s: no default numbering system", locale))
			}
			t := cldrtext.CalendarText{Months: flatten(c.Months), Days: flatten(c.Days), Eras: c.Eras, Digits: d}
			if len(c.CyclicNameSets.Years.Format) > 0 {
				t.Cyclic = c.CyclicNameSets.Years.Format
			}
			for context, widths := range c.MonthPatterns {
				for width, v := range widths {
					if t.Leap == nil {
						t.Leap = map[string]string{}
					}
					t.Leap[context+"-"+width] = v.Leap
				}
			}
			for i, cp := range []cldrPattern{c.DateFormats.Full, c.DateFormats.Long, c.DateFormats.Medium, c.DateFormats.Short} {
				t.Patterns[i].Pattern = cp.Value
				// UTS #35 part 4 section 4: numbers="hebr" applies to every numeric field, "d=hanidays" to one.
				for _, part := range strings.Split(cp.Numbers, ";") {
					if part == "" {
						continue
					}
					field, name, found := strings.Cut(part, "=")
					if !found {
						field, name = "", part
					}
					s, err := system(name)
					if err != nil {
						return fail(fmt.Errorf("%s %s: %w", locale, cal, err))
					}
					if t.Patterns[i].Numbers == nil {
						t.Patterns[i].Numbers = map[string]string{}
					}
					t.Patterns[i].Numbers[field] = s
				}
			}
			patterns, err := json.Marshal(t.Patterns)
			if err != nil {
				return fail(err)
			}
			if cal == "japanese" {
				t.Eras = japaneseEraNames(t.Eras)
			}
			if t.UsesField('Y') {
				w := week(locale, likely)
				t.Week = &w
			}
			u := t.Used()
			values := map[string]string{"key": locale + "/" + cal, "patterns": string(patterns), "digits": t.Digits}
			for col, v := range map[string]any{"months": u.Months, "leap": u.Leap, "eras": u.Eras, "days": u.Days, "cyclic": u.Cyclic, "week": u.Week} {
				b, err := json.Marshal(v)
				if err != nil {
					return fail(err)
				}
				values[col] = string(b)
			}
			rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: values})
		}
	}
	for _, m := range []struct {
		prefix string
		values map[string]string
	}{{"likely/", likely}, {"parent/", parents}} {
		for _, k := range slices.Sorted(maps.Keys(m.values)) {
			rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{"key": m.prefix + k, "patterns": m.values[k]}})
		}
	}
	return datapack.Meta{Columns: CalendarTextColumns, Keys: map[string][]string{"key": {"key"}}}, rows, nil
}

// calendarTextLocales gives the likely subtags of the languages with data (the locales of digits) and of their
// language-region pairs, the pairs UTS #35 part 1 section 4.4 looks up, and the parents of locales.
func calendarTextLocales(core map[string][]byte, digits map[string]string) (likely, parents map[string]string, err error) {
	var l struct {
		Supplemental struct {
			LikelySubtags map[string]string `json:"likelySubtags"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(core["package/supplemental/likelySubtags.json"], &l); err != nil {
		return nil, nil, fmt.Errorf("likelySubtags.json: %w", err)
	}
	var p struct {
		Supplemental struct {
			ParentLocales struct {
				ParentLocale map[string]string `json:"parentLocale"`
			} `json:"parentLocales"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(core["package/supplemental/parentLocales.json"], &p); err != nil {
		return nil, nil, fmt.Errorf("parentLocales.json: %w", err)
	}
	languages := map[string]bool{}
	for locale := range digits {
		languages[strings.Split(locale, "-")[0]] = true
	}
	likely = map[string]string{}
	for k, v := range l.Supplemental.LikelySubtags {
		if parts := strings.Split(k, "-"); languages[parts[0]] && (len(parts) == 1 || len(parts) == 2 && len(parts[1]) != 4) {
			likely[k] = v
		}
	}
	return likely, p.Supplemental.ParentLocales.ParentLocale, nil
}

// weekRules gives, for a locale, the first day of the week (0 for Sunday) and the minimal days of a first week of
// its region (CLDR 48.0.0 weekData, 001 when the region has none); the region comes from the locale or its likely
// subtags.
func weekRules(core map[string][]byte) (func(locale string, likely map[string]string) [2]int, error) {
	var w struct {
		Supplemental struct {
			WeekData struct {
				FirstDay map[string]string `json:"firstDay"`
				MinDays  map[string]string `json:"minDays"`
			} `json:"weekData"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(core["package/supplemental/weekData.json"], &w); err != nil {
		return nil, fmt.Errorf("weekData.json: %w", err)
	}
	days := map[string]int{"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6}
	return func(locale string, likely map[string]string) [2]int {
		region := ""
		parts := strings.Split(locale, "-")
		for _, p := range parts[1:] {
			if len(p) == 2 || len(p) == 3 {
				region = p
			}
		}
		if region == "" {
			if m := strings.Split(likely[parts[0]], "-"); len(m) == 3 {
				region = m[2]
			}
		}
		first, ok := w.Supplemental.WeekData.FirstDay[region]
		if !ok {
			first = w.Supplemental.WeekData.FirstDay["001"]
		}
		minDays, ok := w.Supplemental.WeekData.MinDays[region]
		if !ok {
			minDays = w.Supplemental.WeekData.MinDays["001"]
		}
		n := 0
		_, _ = fmt.Sscan(minDays, &n)
		return [2]int{days[first], n}
	}, nil
}
