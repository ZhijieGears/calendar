package calendar

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/calendar/internal/casejson"
)

// referenceCases are the cases of a case file whose source is reference, in order: the inputs ICU4J ran
// (tests/sources/icu4j/Reference.java).
func referenceCases(t *testing.T, file string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, c := range readCases(t, filepath.Join("tests", "cases", file)).Cases {
		if c["source"] == "reference" {
			out = append(out, c)
		}
	}
	return out
}

func decodedValue(t *testing.T, c map[string]any) any {
	t.Helper()
	var v any
	raw, _ := c["value"].(interface{ MarshalJSON() ([]byte, error) })
	b, err := raw.MarshalJSON()
	if err == nil {
		err = casejson.Decode(b, &v)
	}
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// icu4jFormatDifferences: where formatDateText answers differently from ICU4J 78.3, keyed by locale, format and
// value.
const amPmFromCLDR = "cldr-json 48.0.0 resolves the locale's abbreviated and narrow AM and PM to root's AM and PM, which the contract writes; ICU4J 78.3 writes the locale's wide ones"

var icu4jFormatDifferences = differences{}

// TestFormatDateTextAgainstICU4J compares formatDateText with ICU4J 78.3, the reference, on every case of
// tests/cases/format-date-text.json with source reference (tests/sources/icu4j/format-date-text.json).
func TestFormatDateTextAgainstICU4J(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value  string         `json:"value"`
			Params map[string]any `json:"params"`
			Text   string         `json:"text"`
			Error  string         `json:"error"`
		}
	}
	readVectors(t, "ICU4J", &f, "icu4j", "format-date-text.json")
	cases := referenceCases(t, "format-date-text.json")
	if len(cases) != len(f.Vectors) {
		t.Fatalf("%d vectors for %d reference cases", len(f.Vectors), len(cases))
	}
	s, met := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}
	for i, v := range f.Vectors {
		if value := decodedValue(t, cases[i]); value != v.Value || !reflect.DeepEqual(cases[i]["params"], v.Params) {
			t.Fatalf("vector %d is %v %v, the case %v %v", i, v.Params, v.Value, cases[i]["params"], value)
		}
		got := ask(t, s, "formatDateText", v.Params, v.Value)
		agree := got["text"] == v.Text
		if v.Error != "" {
			agree = got["valid"] == false
		}
		key := fmt.Sprintf("%s %s %s", v.Params["locale"], v.Params["format"], v.Value)
		icu4jFormatDifferences.check(t, "ICU4J format", met, key, agree, fmt.Sprintf("own %v, ICU4J %+v", got, v))
	}
	icu4jFormatDifferences.allMetOnce(t, "ICU4J format", met)
}

// icu4jLocaleDifferences: where formatDateText writes a locale's text differently from ICU4J 78.3, keyed by locale,
// format and value.
var icu4jLocaleDifferences = differences{
	"ko G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T09:30+05:30":    amPmFromCLDR,
	"ko G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T21:00-08:00":    amPmFromCLDR,
	"ko G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T12:00Z":         amPmFromCLDR,
	"ko-CN G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T09:30+05:30": amPmFromCLDR,
	"ko-CN G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T21:00-08:00": amPmFromCLDR,
	"ko-CN G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T12:00Z":      amPmFromCLDR,
	"ko-KP G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T09:30+05:30": amPmFromCLDR,
	"ko-KP G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T21:00-08:00": amPmFromCLDR,
	"ko-KP G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T12:00Z":      amPmFromCLDR,
	"ps G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T09:30+05:30":    amPmFromCLDR,
	"ps G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T21:00-08:00":    amPmFromCLDR,
	"ps G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T12:00Z":         amPmFromCLDR,
	"ps-PK G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T09:30+05:30": amPmFromCLDR,
	"ps-PK G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T21:00-08:00": amPmFromCLDR,
	"ps-PK G|GGGG|GGGGG|a|aaaa|aaaaa|O|OOOO|ZZZZ 2026-12-09T12:00Z":      amPmFromCLDR,
}

// TestDateTextLocalesAgainstICU4J writes, in every locale ICU4J 78.3 and cldr-json 48.0.0 both have, the four date
// formats and every name set, and compares with ICU4J (tests/sources/icu4j/locales.json); each text of a date format
// is read back with that format as its date (two-digit years from 1950).
func TestDateTextLocalesAgainstICU4J(t *testing.T) {
	var f struct {
		Formats []struct {
			Format string   `json:"format"`
			Values []string `json:"values"`
		} `json:"formats"`
		Locales []struct {
			Locale string   `json:"locale"`
			Texts  []string `json:"texts"`
		} `json:"locales"`
	}
	readVectors(t, "ICU4J", &f, "icu4j", "locales.json")
	if len(f.Locales) < 600 {
		t.Fatalf("%d locales", len(f.Locales))
	}
	s, met := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}
	for _, l := range f.Locales {
		k := 0
		for _, fm := range f.Formats {
			values := make([]any, len(fm.Values))
			for i, v := range fm.Values {
				values[i] = v
			}
			got := askAll(t, s, "formatDateText", map[string]any{"locale": l.Locale, "format": fm.Format}, values)
			var read []map[string]any
			style := !strings.ContainsRune(fm.Format, '|')
			if style {
				texts := make([]any, len(fm.Values))
				for i := range fm.Values {
					texts[i] = l.Texts[k+i]
				}
				read = askAll(t, s, "parseDateText", map[string]any{"locale": l.Locale, "formats": []string{fm.Format}, "two_digit_year_start": 1950}, texts)
			}
			for i, v := range fm.Values {
				want := l.Texts[k]
				k++
				key := fmt.Sprintf("%s %s %s", l.Locale, fm.Format, v)
				icu4jLocaleDifferences.check(t, "ICU4J locales", met, key, got[i]["text"] == want, fmt.Sprintf("own %q, ICU4J %q", got[i]["text"], want))
				// A short format writes a two-digit year (CLDR 48.0.0 dateFormats short, yy in most locales): 0987 reads back
				// in 1950 to 2049.
				if style && (fm.Format != "short" || v != "0987-07-04") && read[i]["date"] != v {
					key := fmt.Sprintf("%s %s read %s", l.Locale, fm.Format, want)
					icu4jLocaleDifferences.check(t, "ICU4J locales", met, key, false, fmt.Sprintf("own %v, ICU4J wrote it for %s", read[i], v))
				}
			}
		}
	}
	icu4jLocaleDifferences.allMetOnce(t, "ICU4J locales", met)
}

// icu4jParseDifferences: where parseDateText reads a text differently from ICU4J 78.3's strict SimpleDateFormat,
// keyed by locale, format and text.
var icu4jParseDifferences = differences{
	"en [yMMdd] 20260305":                      "ICU4J reads a run of abutting fields only with each field's count of digits; the contract lets the first field of a run read what the others leave",
	"en [d MMMM y] 5March2026":                 "a space of the format matches no space in the text in the contract; ICU4J's strict parsing wants one",
	"en [MMMMM d y] F 5 2026":                  "ICU4J reads no narrow month names; the contract reads them and answers incomplete when several months share one",
	"en [d MMMM y G] 5 March 2026 Anno Domini": "the contract reads every width of an era name for G; ICU4J's strict parsing reads the abbreviated era only",
}

// TestParseDateTextAgainstICU4J compares parseDateText with ICU4J 78.3 parsing strictly (setLenient(false)), the
// reference, on every case of tests/cases/parse-date-text.json with one format that is not iso8601
// (tests/sources/icu4j/parse-date-text.json): both read the same date, time and offset, or both read none.
func TestParseDateTextAgainstICU4J(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value  string         `json:"value"`
			Params map[string]any `json:"params"`
			Date   string         `json:"date"`
			Time   string         `json:"time"`
			Offset int            `json:"offset_seconds"`
			Error  string         `json:"error"`
		}
	}
	readVectors(t, "ICU4J", &f, "icu4j", "parse-date-text.json")
	var cases []map[string]any
	for _, c := range readCases(t, filepath.Join("tests", "cases", "parse-date-text.json")).Cases {
		if fs, _ := c["params"].(map[string]any)["formats"].([]any); len(fs) == 1 && fs[0] != "iso8601" {
			cases = append(cases, c)
		}
	}
	if len(cases) != len(f.Vectors) {
		t.Fatalf("%d vectors for %d cases", len(f.Vectors), len(cases))
	}
	s, met := serverWith(t, dataDir(t), gearkit.Config{}), map[string]int{}
	for i, v := range f.Vectors {
		if value := decodedValue(t, cases[i]); value != v.Value {
			t.Fatalf("vector %d is %q, the case %v", i, v.Value, value)
		}
		got := ask(t, s, "parseDateText", v.Params, v.Value)
		agree := got["valid"] == false
		if v.Error == "" && got["valid"] == true {
			agree = true
			if d, ok := got["date"].(string); ok && d != v.Date {
				agree = false
			}
			if tm, ok := got["time"].(string); ok && !sameTime(tm, v.Time) {
				agree = false
			}
			if o, ok := got["offset"].(string); ok && o != offsetText(v.Offset) {
				agree = false
			}
		}
		key := fmt.Sprintf("%s %v %s", v.Params["locale"], v.Params["formats"], v.Value)
		icu4jParseDifferences.check(t, "ICU4J parse", met, key, agree, fmt.Sprintf("own %v, ICU4J %+v", got, v))
	}
	icu4jParseDifferences.allMetOnce(t, "ICU4J parse", met)
}

// sameTime compares hh:mm:ss[.f] with ICU4J 78.3's hh:mm:ss.SSS, to the millisecond ICU4J keeps.
func sameTime(own, icu string) bool {
	frac := ""
	if i := strings.IndexByte(own, '.'); i >= 0 {
		own, frac = own[:i], own[i+1:]
	}
	frac = (frac + "000")[:3]
	return own+"."+frac == icu
}

func offsetText(sec int) string {
	sign := "+"
	if sec < 0 {
		sign, sec = "-", -sec
	}
	out := fmt.Sprintf("%s%02d:%02d", sign, sec/3600, sec/60%60)
	if sec%60 != 0 {
		out += fmt.Sprintf(":%02d", sec%60)
	}
	return out
}

// cpythonISODifferences: where parseDateText reads ISO 8601 differently from CPython's datetime.fromisoformat,
// keyed by the text.
var cpythonISODifferences = differences{
	"1981-095":              "CPython 3.14 datetime.fromisoformat reads no ordinal dates (its documentation says so); ISO 8601-1:2019 has them",
	"1981095":               "CPython 3.14 datetime.fromisoformat reads no ordinal dates (its documentation says so); ISO 8601-1:2019 has them",
	"t10:15:30,25z":         "the contract reads T and Z in either case, as RFC 3339 section 5.6 allows; CPython wants them upper case",
	"  2026-03-05  ":        "the contract leaves out white space around a value (parseDateText, Text); CPython does not",
	"2026-W10":              "CPython reads a week without its day as the week's Monday; the contract does not guess the day (incomplete)",
	"2026-03-05T24:00":      "CPython reads 24:00 as the next midnight; the contract does not read it (range)",
	"2026-03-05T10:15+0100": "ISO 8601-1:2019 writes a date-time all in basic or all in extended form; CPython reads an extended time with a basic offset",
	"20260305T10:15":        "ISO 8601-1:2019 writes a date-time all in basic or all in extended form; CPython reads a basic date with an extended time",
}

// TestISOAgainstCPython compares parseDateText with CPython's datetime.fromisoformat, the reference for ISO 8601, on
// every case of tests/cases/parse-date-text.json whose only format is iso8601 (tests/sources/cpython).
func TestISOAgainstCPython(t *testing.T) {
	var f struct {
		Vectors []struct {
			Value, Date, Time, Offset, Error string
		}
	}
	readVectors(t, "CPython datetime", &f, "cpython", "parse-date-text-iso.json")
	var values []any
	for _, c := range readCases(t, filepath.Join("tests", "cases", "parse-date-text.json")).Cases {
		if fs, _ := c["params"].(map[string]any)["formats"].([]any); len(fs) == 1 && fs[0] == "iso8601" {
			values = append(values, decodedValue(t, c))
		}
	}
	if len(values) != len(f.Vectors) {
		t.Fatalf("%d vectors for %d cases", len(f.Vectors), len(values))
	}
	got := askAll(t, serverWith(t, dataDir(t), gearkit.Config{}), "parseDateText", map[string]any{"formats": []string{"iso8601"}}, values)
	met := map[string]int{}
	for i, v := range f.Vectors {
		if values[i] != v.Value {
			t.Fatalf("vector %d is %q, the case %v", i, v.Value, values[i])
		}
		g := got[i]
		own := fmt.Sprint(g["date"], g["time"], g["offset"])
		py := fmt.Sprint(orNil(v.Date), orNil(trimFraction(v.Time)), orNil(v.Offset))
		agree := g["valid"] == (v.Error == "") && (v.Error != "" || own == py)
		cpythonISODifferences.check(t, "CPython ISO", met, v.Value, agree, fmt.Sprintf("own %v, CPython %+v", g, v))
	}
	cpythonISODifferences.allMetOnce(t, "CPython ISO", met)
}

func orNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// trimFraction writes CPython 3.14.4's microseconds (23:20:50.520000) as the contract writes the fraction the text gives.
func trimFraction(s string) string {
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}
