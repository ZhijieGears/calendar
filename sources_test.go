package calendar

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/calendar/internal/casejson"
)

// readVectors reads the stored outputs of a reference into v after checking the header that names it exactly as
// candidates.yaml does, with its version and runtime (launchpad docs/platform/gears.md section 2.4).
func readVectors(t *testing.T, name string, v any, path ...string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"tests", "sources"}, path...)...))
	var h struct {
		Reference struct {
			Name    string `json:"name"`
			Version string `json:"version"`
			Runtime string `json:"runtime"`
		} `json:"reference"`
	}
	if err == nil {
		err = casejson.Decode(b, &h)
	}
	if err == nil {
		err = casejson.Decode(b, v)
	}
	if err != nil {
		t.Fatal(err)
	}
	if r := h.Reference; r.Name != name || r.Version == "" || r.Runtime == "" {
		t.Fatalf("%v: the header names %q %q %q, not %s with its version and runtime", path, r.Name, r.Version, r.Runtime, name)
	}
}

// vectorsOfCases checks that a reference's vectors hold one entry per case of the case file, for the same value, in
// the same order (launchpad docs/platform/gears.md section 2.4).
func vectorsOfCases(t *testing.T, file string, values []any) []map[string]any {
	t.Helper()
	cases := readCases(t, filepath.Join("tests", "cases", file)).Cases
	if len(values) != len(cases) {
		t.Fatalf("%s: %d vectors for %d cases", file, len(values), len(cases))
	}
	for i, v := range values {
		var want any
		raw, _ := cases[i]["value"].(json.RawMessage)
		if err := casejson.Decode(raw, &want); err != nil || !reflect.DeepEqual(v, want) {
			t.Fatalf("%s: vector %d is %v, the case %v", file, i, v, cases[i]["value"])
		}
	}
	return cases
}

// contractLimits keeps the paths and batch limits of the contract, which askAll would otherwise read for every
// request (about 50 ms each: thousands of requests in TestDateTextLocalesAgainstICU4J).
var contractLimits struct {
	sync.Mutex
	paths map[string]string
	max   map[string]int
}

func askAll(t *testing.T, s *httptest.Server, op string, params map[string]any, values []any) []map[string]any {
	t.Helper()
	contractLimits.Lock()
	if contractLimits.paths == nil {
		contractLimits.paths = paths(t)
		contractLimits.max = limits(t, contractLimits.paths)
	}
	ps, limit := contractLimits.paths, contractLimits.max[op]
	contractLimits.Unlock()
	var out []map[string]any
	for chunk := range slices.Chunk(values, limit) {
		req := maps.Clone(params)
		if req == nil {
			req = map[string]any{}
		}
		req["values"] = chunk
		code, _, body, err := post(s.URL+ps[op], req)
		var got struct{ Results []map[string]any }
		if err == nil && code == http.StatusOK {
			err = casejson.Decode(body, &got)
		}
		if err != nil || code != http.StatusOK || len(got.Results) != len(chunk) {
			t.Fatalf("%s %v: status %d %s %v", op, params, code, body, err)
		}
		out = append(out, got.Results...)
	}
	return out
}

func ask(t *testing.T, s *httptest.Server, op string, params map[string]any, value any) map[string]any {
	t.Helper()
	return askAll(t, s, op, params, []any{value})[0]
}

// differences lists, per input, why the contract answers differently from a reference; a listed input must still
// differ, and every listed input must be met exactly once (launchpad docs/platform/gears.md section 2.4).
type differences map[string]string

func (d differences) check(t *testing.T, ref string, met map[string]int, key string, agree bool, detail string) {
	t.Helper()
	why, listed := d[key]
	if listed {
		met[key]++
	}
	switch {
	case listed && agree:
		t.Errorf("%s %s: listed as differing (%s) but agrees", ref, key, why)
	case !listed && !agree:
		t.Errorf("%s %s: %s", ref, key, detail)
	}
}

func (d differences) allMetOnce(t *testing.T, ref string, met map[string]int) {
	t.Helper()
	for key := range d {
		if met[key] != 1 {
			t.Errorf("%s: the difference %s is met %d times, not once", ref, key, met[key])
		}
	}
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func number(v any) string {
	if n, ok := v.(json.Number); ok {
		return n.String()
	}
	return fmt.Sprint(v)
}

type dateFields struct {
	Value  string         `json:"value"`
	Params map[string]any `json:"params"`
	Era    string         `json:"era"`
	Year   int            `json:"year"`
	Month  string         `json:"month"`
	Day    int            `json:"day"`
}

// icuEras are the era codes of the TC39 Intl Era and Month Code proposal (https://tc39.es/proposal-intl-era-monthcode/)
// for the long English era names ICU 78.3 writes.
var icuEras = map[string]string{
	"Meiji": "meiji", "Taishō": "taisho", "Shōwa": "showa", "Heisei": "heisei", "Reiwa": "reiwa",
	"AM": "am", "AA": "aa",
}

// TestErasAgainstICU compares toCalendarDate in the japanese, ethiopic and ethioaa calendars with ICU 78.3, the
// reference, on the days of tests/sources/icu4c (from Node.js's Intl.DateTimeFormat): era, era year, month and day.
func TestErasAgainstICU(t *testing.T) {
	s := serverWith(t, dataDir(t), gearkit.Config{})
	for _, file := range []string{"japanese-dates.json", "ethiopic-dates.json"} {
		var f struct{ Vectors []dateFields }
		readVectors(t, "ICU4C", &f, "icu4c", file)
		if len(f.Vectors) == 0 {
			t.Fatalf("%s: no vectors", file)
		}
		byCalendar := map[string][]dateFields{}
		for _, v := range f.Vectors {
			byCalendar[str(v.Params["calendar"])] = append(byCalendar[str(v.Params["calendar"])], v)
		}
		for cal, vs := range byCalendar {
			values := make([]any, len(vs))
			for i, v := range vs {
				values[i] = v.Value
			}
			got := askAll(t, s, "toCalendarDate", map[string]any{"calendar": cal}, values)
			for i, v := range vs {
				g := got[i]
				if g["valid"] != true || str(g["era"]) != icuEras[v.Era] || number(g["era_year"]) != fmt.Sprint(v.Year) ||
					str(g["month_code"]) != fmt.Sprintf("M%02s", v.Month) || number(g["day"]) != fmt.Sprint(v.Day) {
					t.Errorf("ICU4C %s %s: own %v, ICU %+v", cal, v.Value, g, v)
				}
			}
		}
	}
}

// icuFormatDifferences: where the contract answers differently from ICU 78.3's Intl.DateTimeFormat, keyed by locale,
// calendar, style and value.
var icuFormatDifferences = differences{
	"ja japanese long 1872-12-31":         "before 1873 the contract answers range; ICU writes a Meiji year as if Japan had used the Gregorian calendar then",
	"en-abc-GB buddhist short 2026-03-05": "Intl.DateTimeFormat refuses the tag; the contract leaves out the subtag it does not know and writes en-GB",
	"en-US-GB buddhist short 2026-03-05":  "Intl.DateTimeFormat refuses the tag (two regions); the contract takes the first region and writes en-US",
}

// TestDateTextAgainstICU compares formatCalendarDate with ICU 78.3, the reference, case by case
// (tests/sources/icu4c/format-calendar-date.json): the same text, or both reject the value.
func TestDateTextAgainstICU(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value  any            `json:"value"`
			Params map[string]any `json:"params"`
			Text   string         `json:"text"`
			Error  string         `json:"error"`
		}
	}
	readVectors(t, "ICU4C", &f, "icu4c", "format-calendar-date.json")
	values := make([]any, len(f.Vectors))
	for i, v := range f.Vectors {
		values[i] = v.Value
	}
	vectorsOfCases(t, "format-calendar-date.json", values)
	s, met := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}
	for _, v := range f.Vectors {
		got := ask(t, s, "formatCalendarDate", v.Params, v.Value)
		agree := got["text"] == v.Text
		if v.Error != "" {
			agree = got["valid"] == false
		}
		key := fmt.Sprintf("%s %s %s %v", v.Params["locale"], v.Params["calendar"], v.Params["style"], v.Value)
		icuFormatDifferences.check(t, "ICU4C format", met, key, agree, fmt.Sprintf("own %v, ICU %+v", got, v))
	}
	icuFormatDifferences.allMetOnce(t, "ICU4C format", met)
}

// icuParseDifferences: where the contract reads a text ICU 78.3 writes differently, keyed by locale, calendar and
// the text.
var icuParseDifferences = differences{
	"xx persian Azar 14, 1405 AP": "ICU writes an unknown language in its default locale, en; the contract reads it as CLDR's root, whose long form is AP 1405 Azar 14",
}

// TestDateTextReadsWhatICUWrites reads back, for every case of tests/cases/parse-calendar-date.json with a date and a
// style, the text ICU 78.3 writes for that date in that style (tests/sources/icu4c/parse-calendar-date.json): the
// Gear must read it as that date.
func TestDateTextReadsWhatICUWrites(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value  any            `json:"value"`
			Params map[string]any `json:"params"`
			Date   string         `json:"date"`
			Text   string         `json:"text"`
			Error  string         `json:"error"`
			Skip   string         `json:"skip"`
		}
	}
	readVectors(t, "ICU4C", &f, "icu4c", "parse-calendar-date.json")
	values := make([]any, len(f.Vectors))
	for i, v := range f.Vectors {
		values[i] = v.Value
	}
	vectorsOfCases(t, "parse-calendar-date.json", values)
	s, met, read := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}, 0
	for _, v := range f.Vectors {
		switch {
		case v.Skip != "":
			continue
		case v.Error != "" || v.Text == "":
			t.Errorf("ICU4C parse %v: ICU wrote no text for %s (%s)", v.Value, v.Date, v.Error)
			continue
		}
		read++
		got := ask(t, s, "parseCalendarDate", v.Params, v.Text)
		key := fmt.Sprintf("%s %s %s", v.Params["locale"], v.Params["calendar"], v.Text)
		icuParseDifferences.check(t, "ICU4C parse", met, key, got["date"] == v.Date, fmt.Sprintf("own %v, ICU wrote it for %s", got, v.Date))
	}
	if read == 0 {
		t.Fatal("no texts read")
	}
	icuParseDifferences.allMetOnce(t, "ICU4C parse", met)
}

// hebrewMonths are the month codes of the Gear (CLDR, M05L for Adar I) for convertdate 2.5.1's months, which count
// from Nisan; 12 is Adar I in a leap year and Adar otherwise.
var hebrewMonths = map[int]string{
	1: "M07", 2: "M08", 3: "M09", 4: "M10", 5: "M11", 6: "M12", 7: "M01", 8: "M02", 9: "M03",
	10: "M04", 11: "M05", 13: "M06",
}

// TestCalendarsAgainstConvertdate compares toCalendarDate in the hebrew and persian calendars with convertdate 2.5.1,
// the reference, on the days of tests/sources/convertdate: year, month and day.
func TestCalendarsAgainstConvertdate(t *testing.T) {
	s := serverWith(t, dataDir(t), gearkit.Config{})
	for _, cal := range []string{"hebrew", "persian"} {
		var f struct {
			Vectors []struct {
				Value  string         `json:"value"`
				Params map[string]any `json:"params"`
				Year   int            `json:"year"`
				Month  int            `json:"month"`
				Day    int            `json:"day"`
			}
		}
		readVectors(t, "convertdate", &f, "convertdate", cal+"-dates.json")
		differing := map[string]int{}
		if len(f.Vectors) == 0 {
			t.Fatalf("%s: no vectors", cal)
		}
		values := make([]any, len(f.Vectors))
		for i, v := range f.Vectors {
			values[i] = v.Value
		}
		got := askAll(t, s, "toCalendarDate", map[string]any{"calendar": cal}, values)
		for i, v := range f.Vectors {
			g := got[i]
			month := fmt.Sprintf("M%02d", v.Month)
			if cal == "hebrew" {
				month = hebrewMonths[v.Month]
				if v.Month == 12 {
					month = "M06"
					if number(g["months_in_year"]) == "13" {
						month = "M05L"
					}
				}
			}
			agree := g["valid"] == true && number(g["year"]) == fmt.Sprint(v.Year) && str(g["month_code"]) == month &&
				number(g["day"]) == fmt.Sprint(v.Day)
			if _, listed := persianYearDifferences[number(g["year"])]; cal == "persian" && listed {
				if !agree {
					differing[number(g["year"])]++
				}
				continue
			}
			if !agree {
				t.Errorf("convertdate %s %s: own %v, convertdate %d %d %d", cal, v.Value, g, v.Year, v.Month, v.Day)
			}
		}
		if cal == "persian" {
			for y, why := range persianYearDifferences {
				if differing[y] == 0 {
					t.Errorf("convertdate persian %s: listed as differing (%s) but agrees on every day", y, why)
				}
			}
		}
	}
}

// persianYearDifferences are the Persian years whose first day the calendar authority's table (tests/sources/kabise.txt,
// the Gear's) puts one day before convertdate 2.5.1, which starts each year at the March equinox it computes itself;
// the table marks them with asterisks.
var persianYearDifferences = map[string]string{
	"1243": "the table starts it on 1864-03-20", "1255": "the table starts it on 1876-03-20",
	"1259": "the table starts it on 1880-03-20", "1267": "the table starts it on 1888-03-20",
	"1271": "the table starts it on 1892-03-20", "1276": "the table starts it on 1897-03-20",
}

// vacanzaDifferences: where the contract's days off in China differ from vacanza/holidays 0.110, keyed by date.
var vacanzaDifferences = differences{}

// TestChinaDaysOffAgainstVacanza compares the business days of China, day by day from 2001 to 2026, with
// vacanza/holidays 0.110, the reference (tests/sources/vacanza-holidays/cn.json): a day is a business day when it is a
// working weekend day, or a weekday that is no holiday.
func TestChinaDaysOffAgainstVacanza(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value string `json:"value"`
			Kind  string `json:"kind"`
		}
	}
	readVectors(t, "vacanza/holidays", &f, "vacanza-holidays", "cn.json")
	holiday, workday := map[string]bool{}, map[string]bool{}
	for _, v := range f.Vectors {
		switch v.Kind {
		case "holiday":
			holiday[v.Value] = true
		case "workday":
			workday[v.Value] = true
		default:
			t.Fatalf("%s: kind %q", v.Value, v.Kind)
		}
	}
	if len(holiday) == 0 || len(workday) == 0 {
		t.Fatal("no holidays or no working weekend days")
	}
	var days []string
	var values []any
	for d := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() <= 2026; d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format(time.DateOnly))
		// countBetween counts the business days after start up to and including end (contract/openapi.yaml).
		values = append(values, map[string]any{"start": d.AddDate(0, 0, -1).Format(time.DateOnly), "end": d.Format(time.DateOnly)})
	}
	s, met := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}
	got := askAll(t, s, "countBetween", map[string]any{"unit": "business_day", "working_days": map[string]any{"country": "CN"}}, values)
	for i, d := range days {
		day, _ := time.Parse(time.DateOnly, d)
		weekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
		want := workday[d] || !weekend && !holiday[d]
		own := number(got[i]["count"]) == "1"
		vacanzaDifferences.check(t, "vacanza/holidays CN", met, d, own == want, fmt.Sprintf("own business day %v (%v), vacanza %v", own, got[i], want))
	}
	vacanzaDifferences.allMetOnce(t, "vacanza/holidays CN", met)
}

// jcal is a jCal component in a form two writers of the same data agree on (RFC 7265): properties in any order, and a
// recur rule part with one value written as that value.
func jcal(c any) string {
	parts, _ := c.([]any)
	if len(parts) != 3 {
		b, _ := json.Marshal(c)
		return string(b)
	}
	props, _ := parts[1].([]any)
	comps, _ := parts[2].([]any)
	var ps, cs []string
	for _, p := range props {
		p, _ := p.([]any)
		p = slices.Clone(p)
		if len(p) > 3 && p[2] == "recur" {
			for i := 3; i < len(p); i++ {
				r, _ := p[i].(map[string]any)
				r = maps.Clone(r)
				for k, v := range r {
					if l, ok := v.([]any); ok && len(l) == 1 {
						r[k] = l[0]
					}
				}
				p[i] = r
			}
		}
		b, _ := json.Marshal(p)
		ps = append(ps, string(b))
	}
	for _, c := range comps {
		cs = append(cs, jcal(c))
	}
	slices.Sort(ps)
	slices.Sort(cs)
	return fmt.Sprintf("[%v %s %s]", parts[0], strings.Join(ps, ","), strings.Join(cs, ","))
}

// icalendarDifferences: where the contract answers differently from icalendar 7.3.2, keyed by case index.
var icalendarDifferences = differences{
	"10": "TRIGGER:19980403T120000Z lacks the VALUE=DATE-TIME RFC 5545 section 3.8.6.3 requires: the contract keeps it as unknown (RFC 7265 section 5.1), icalendar reads a date-time",
	"11": "DTSTART:20261345T090000 is no date-time: the contract keeps it as unknown, icalendar as text",
	"12": "PERCENT-COMPLETE:1.5 is no integer: the contract keeps it as unknown, icalendar refuses the whole text",
	"16": "END:VCALENDAR before END:VEVENT: the contract answers syntax, icalendar reads it",
	"17": "a VCARD, not a VCALENDAR: the contract answers syntax, icalendar reads a calendar of it",
}

// TestICalendarAgainstIcalendar compares parseICalendar with icalendar 7.3.2, the reference, case by case
// (tests/sources/icalendar/parse-icalendar.json): the same jCal, or both reject the text.
func TestICalendarAgainstIcalendar(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value string `json:"value"`
			JCal  []any  `json:"jcal"`
			Error string `json:"error"`
		}
	}
	readVectors(t, "icalendar", &f, "icalendar", "parse-icalendar.json")
	values := make([]any, len(f.Vectors))
	for i, v := range f.Vectors {
		values[i] = v.Value
	}
	vectorsOfCases(t, "parse-icalendar.json", values)
	s, met := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}
	for i, v := range f.Vectors {
		got := ask(t, s, "parseICalendar", nil, v.Value)
		var agree bool
		if v.Error != "" || len(v.JCal) == 0 {
			agree = got["valid"] == false
		} else {
			own, _ := got["jcal"].([]any)
			agree = len(own) == len(v.JCal)
			for j := 0; agree && j < len(own); j++ {
				agree = jcal(own[j]) == jcal(v.JCal[j])
			}
		}
		icalendarDifferences.check(t, "icalendar", met, fmt.Sprint(i), agree, fmt.Sprintf("own %v, icalendar %v %s", got, v.JCal, v.Error))
	}
	icalendarDifferences.allMetOnce(t, "icalendar", met)
}

// TestTimeZonesAgainstZoneinfo compares convertTimeZone with Python's zoneinfo over tzdata 2026.3, the reference,
// case by case (tests/sources/python-zoneinfo/convert-time-zone.json): instant, local time, offset, abbreviation and
// daylight saving, or both reject the value.
func TestTimeZonesAgainstZoneinfo(t *testing.T) {
	var f struct {
		Vectors []map[string]any `json:"vectors"`
	}
	readVectors(t, "Python zoneinfo", &f, "python-zoneinfo", "convert-time-zone.json")
	values := make([]any, len(f.Vectors))
	for i, v := range f.Vectors {
		values[i] = v["value"]
	}
	vectorsOfCases(t, "convert-time-zone.json", values)
	s, compared := serverWith(t, dataDir(t), gearkit.Config{}), 0
	for _, v := range f.Vectors {
		if str(v["skip"]) != "" {
			continue
		}
		compared++
		params, _ := v["params"].(map[string]any)
		got := ask(t, s, "convertTimeZone", params, v["value"])
		agree := got["valid"] == false
		if v["error"] == nil {
			agree = got["valid"] == true
			for _, k := range []string{"instant", "local", "offset", "abbreviation", "dst"} {
				agree = agree && got[k] == v[k]
			}
		}
		if !agree {
			t.Errorf("zoneinfo %v %v: own %v, zoneinfo %v", params, v["value"], got, v)
		}
	}
	if compared == 0 {
		t.Fatal("no vectors compared")
	}
}

// dateutilDifferences: where the contract answers differently from python-dateutil 4.0.0, keyed by case index.
var dateutilDifferences = differences{
	"49": "DTSTART off the rule is the first occurrence and counts in COUNT (RFC 5545 section 3.8.5.3); dateutil leaves it out",
	"50": "DTSTART off the rule is the first occurrence (RFC 5545 section 3.8.5.3); dateutil leaves it out",
	"52": "RDATE;VALUE=DATE (RFC 5545 section 3.8.5.2); dateutil 4.0.0 refuses the parameter",
	"53": "BYDAY=1TU,FR gives the days of either (RFC 5545 section 3.3.10); dateutil only days that are both",
	"54": "with WKST=SU, 2027-01-01 is in week 52 of 2026 (RFC 5545 section 3.3.10); dateutil counts it as week 53",
	"55": "BYSETPOS takes its positions in the whole first week (RFC 5545 section 3.3.10), not from DTSTART on as dateutil",
	"58": "two RRULEs (RFC 5545 section 3.6.1 allows one): the contract answers rule, dateutil joins them",
	"62": "DTSTART:2026-01-05 is not the form of RFC 5545 section 3.3.4: the contract answers rule, dateutil reads it",
	"65": "COUNT with UNTIL, which RFC 5545 section 3.3.10 rules out: the contract answers rule, dateutil reads it",
	"66": "BYWEEKNO without FREQ=YEARLY, which RFC 5545 section 3.3.10 rules out: the contract answers rule, dateutil ignores it",
	"67": "BYSETPOS without another BYxxx part, which RFC 5545 section 3.3.10 rules out: the contract answers rule, dateutil reads it",
	"68": "a numbered BYDAY with FREQ=WEEKLY, which RFC 5545 section 3.3.10 rules out: the contract answers rule, dateutil ignores the number",
	"70": "a repeated rule part, which RFC 5545 section 3.3.10 rules out: the contract answers rule, dateutil takes the last",
}

// TestRecurrenceAgainstDateutil compares expandRecurrence with python-dateutil 4.0.0, the reference, case by case
// (tests/sources/python-dateutil/expand-recurrence.json): the same occurrences and more, or both reject the rule.
func TestRecurrenceAgainstDateutil(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value       any      `json:"value"`
			Occurrences []string `json:"occurrences"`
			More        bool     `json:"more"`
			Error       string   `json:"error"`
			Skip        string   `json:"skip"`
		}
	}
	readVectors(t, "python-dateutil", &f, "python-dateutil", "expand-recurrence.json")
	values := make([]any, len(f.Vectors))
	for i, v := range f.Vectors {
		values[i] = v.Value
	}
	vectorsOfCases(t, "expand-recurrence.json", values)
	s, met := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}
	for i, v := range f.Vectors {
		if v.Skip != "" {
			continue
		}
		got := ask(t, s, "expandRecurrence", nil, v.Value)
		agree := got["valid"] == false
		if v.Error == "" {
			var own []string
			occ, _ := got["occurrences"].([]any)
			for _, o := range occ {
				own = append(own, str(o))
			}
			agree = got["valid"] == true && slices.Equal(own, v.Occurrences) && got["more"] == v.More
		}
		dateutilDifferences.check(t, "python-dateutil", met, fmt.Sprint(i), agree, fmt.Sprintf("own %v, dateutil %+v", got, v))
	}
	dateutilDifferences.allMetOnce(t, "python-dateutil", met)
}
