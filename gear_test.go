package calendar

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/calendar/data"
)

var dataDir string

// The packages built from their archived sources are the released ones (TestPackagesAreTheReleasedOnes); tzdb,
// built from the latest tzdata, is installed as released (launchpad docs/platform/gears.md section 3.3).
var packageSources = map[string]string{
	"calendar-text": filepath.Join("data", "calendar-text", "sources"),
	"holidays":      filepath.Join("data", "holidays", "sources"),
	"trading":       filepath.Join("data", "trading", "sources"),
}

func TestMain(m *testing.M) {
	os.Exit(func() int {
		cache, err := os.MkdirTemp("", "calendar-cache")
		if err != nil {
			panic(err)
		}
		defer func() { _ = os.RemoveAll(cache) }()
		if err := os.Setenv("XDG_CACHE_HOME", cache); err != nil {
			panic(err)
		}
		if dataDir, err = os.MkdirTemp("", "calendar-data"); err != nil {
			panic(err)
		}
		defer func() { _ = os.RemoveAll(dataDir) }()
		for name, src := range packageSources {
			if err := build.Run(Manifest, data.Recipes, []string{"build", name, src, dataDir}, io.Discard); err != nil {
				panic(err)
			}
		}
		if err := installTZDB(dataDir); err != nil {
			panic(err)
		}
		return m.Run()
	}())
}

// installTZDB installs the released tzdb package alone (gearkit v0.4.2 datapack.Fetch).
func installTZDB(dir string) error {
	m, err := datapack.ParseManifest(Manifest)
	if err != nil {
		return err
	}
	for _, d := range m.Data {
		if d.Name != "tzdb" {
			continue
		}
		f, err := datapack.Fetch(d.Release, d.SHA256)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, d.FileName()), b, 0o600)
	}
	return errors.New("gear.yaml lists no tzdb")
}

var loadModes = []struct {
	name string
	c    gearkit.Config
}{{"eager", gearkit.LoadModes()["eager"]}, {"lazy", gearkit.LoadModes()["lazy"]}}

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	return serverWith(t, dataDir, loadModes[0].c)
}

func serverWith(t *testing.T, dir string, c gearkit.Config) *httptest.Server {
	t.Helper()
	h, err := Open(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	mux := gearkit.Mux(gearkit.Gear{Name: "calendar", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

func params(c map[string]any) map[string]any {
	p := map[string]any{}
	if m, ok := c["params"].(map[string]any); ok {
		for k, v := range m {
			p[k] = v
		}
	}
	return p
}

func results(c map[string]any) map[string]any {
	r := map[string]any{}
	for k, v := range c {
		if k != "params" {
			r[k] = v
		}
	}
	return r
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

// The cases run with every unit loaded at start-up and with every unit loaded on first use (launchpad
// docs/platform/performance.md section 2).
func TestCasesOverHTTP(t *testing.T) {
	for _, m := range loadModes {
		t.Run(m.name, func(t *testing.T) { casesOverHTTP(t, serverWith(t, dataDir, m.c)) })
	}
}

func casesOverHTTP(t *testing.T, s *httptest.Server) {
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	ops := map[string]bool{}
	for _, path := range files {
		raw, _ := os.ReadFile(path)
		var f struct {
			Operation string           `json:"operation"`
			Cases     []map[string]any `json:"cases"`
		}
		// RFC 8259 section 4 leaves the order of object members to the reader; the values go out as written in the file
		// so that the order of jCal parameters holds.
		var rawValues struct {
			Cases []struct {
				Value json.RawMessage `json:"value"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &rawValues); err != nil {
			t.Fatal(err)
		}
		ops[f.Operation] = true
		batches := map[string][]int{}
		var order []string
		for i, c := range f.Cases {
			key, _ := json.Marshal(params(c))
			if _, ok := batches[string(key)]; !ok {
				order = append(order, string(key))
			}
			batches[string(key)] = append(batches[string(key)], i)
		}
		for _, key := range order {
			indexes := batches[key]
			req := params(f.Cases[indexes[0]])
			values := []any{}
			for _, i := range indexes {
				values = append(values, rawValues.Cases[i].Value)
			}
			req["values"] = values
			code, _, body := post(t, s.URL+paths[f.Operation], req)
			if code != 200 {
				t.Fatalf("%s: status %d %s", f.Operation, code, body)
			}
			var got struct{ Results []map[string]any }
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			for n, i := range indexes {
				c := f.Cases[i]
				if want := results(c); !reflect.DeepEqual(got.Results[n], want) {
					t.Errorf("%s %v:\n got  %v\n want %v", f.Operation, c["value"], got.Results[n], want)
				}
			}
		}
	}
	for op := range paths {
		if !ops[op] {
			t.Errorf("no cases for %s", op)
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	s := testServer(t)
	tooMany := make([]string, 1001)
	cases := []struct {
		name, path string
		body       any
	}{
		{"no values", "/calendar-date/from-gregorian", map[string]any{"calendar": "chinese"}},
		{"empty batch", "/calendar-date/from-gregorian", map[string]any{"calendar": "chinese", "values": []string{}}},
		{"too many", "/calendar-date/from-gregorian", map[string]any{"calendar": "chinese", "values": tooMany}},
		{"too long", "/calendar-date/from-gregorian", map[string]any{"calendar": "chinese", "values": []string{strings.Repeat("1", 33)}}},
		{"no calendar", "/calendar-date/from-gregorian", map[string]any{"values": []string{"2026-01-01"}}},
		{"unknown calendar", "/calendar-date/from-gregorian", map[string]any{"calendar": "julian", "values": []string{"2026-01-01"}}},
		{"date without day", "/calendar-date/to-gregorian", map[string]any{"calendar": "hebrew", "values": []any{map[string]any{"year": 5787, "month_code": "M01"}}}},
		{"year not a number", "/solar-terms", map[string]any{"values": []any{"2026"}}},
		{"not json", "/solar-terms", "{"},
		{"fiscal year from the 30th", "/periods/containing", map[string]any{"unit": "fiscal_year", "fiscal_year_start": "02-30", "values": []string{"2026-01-01"}}},
		{"amount too large", "/dates/add", map[string]any{"unit": "day", "amount": 100001, "values": []string{"2026-01-01"}}},
		{"no working weekday", "/dates/add", map[string]any{
			"unit": "business_day", "amount": 1, "values": []string{"2026-01-01"},
			"working_days": map[string]any{"weekend": []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}},
		}},
		{"holiday not a date", "/dates/between", map[string]any{
			"unit": "business_day", "values": []any{map[string]string{"start": "2026-01-01", "end": "2026-01-02"}},
			"working_days": map[string]any{"holidays": []string{"2026-02-30"}},
		}},
		{"country without holidays package", "/dates/add", map[string]any{
			"unit": "business_day", "amount": 1, "values": []string{"2026-01-01"}, "working_days": map[string]any{"country": "XX"},
		}},
		{"subdivision of another country", "/dates/add", map[string]any{
			"unit": "business_day", "amount": 1, "values": []string{"2026-01-01"}, "working_days": map[string]any{"country": "CN", "subdivision": "ES-MD"},
		}},
		{"subdivision without country", "/dates/between", map[string]any{
			"unit": "business_day", "values": []any{map[string]string{"start": "2026-01-01", "end": "2026-01-02"}},
			"working_days": map[string]any{"subdivision": "CN-BJ"},
		}},
		{"locale not a language tag", "/calendar-text/format", map[string]any{"calendar": "hebrew", "locale": "h", "style": "long", "values": []string{"2026-12-05"}}},
		{"locale with an empty subtag", "/calendar-text/parse", map[string]any{"calendar": "hebrew", "locale": "he--IL", "values": []string{"x"}}},
		{"limit too large", "/recurrence/expand", map[string]any{"values": []any{map[string]any{"recurrence": "DTSTART:20260101T090000", "limit": 10001}}}},
		{"jcal not a list", "/icalendar/from-jcal", map[string]any{"values": []any{"BEGIN:VCALENDAR"}}},
		{"icalendar not a string", "/icalendar/to-jcal", map[string]any{"values": []any{[]any{"vcalendar"}}}},
		{"no reference", "/relative-time/resolve", map[string]any{"language": "zh", "time_zone": "Asia/Shanghai", "values": []string{"明天"}}},
		{"unknown language", "/relative-time/resolve", map[string]any{"language": "fr", "reference": "2026-12-02T10:15:00", "time_zone": "Europe/Paris", "values": []string{"demain"}}},
		{"no target time zone", "/time-zones/convert", map[string]any{"from": "Europe/Madrid", "values": []string{"2026-01-01T10:00:00"}}},
		{"empty pattern", "/shifts/expand", map[string]any{"values": []any{map[string]any{"pattern": []string{}, "anchor": "2026-01-01", "from": "2026-01-01", "to": "2026-01-02"}}}},
	}
	for _, c := range cases {
		code, ct, body := post(t, s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != 400 || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
	code, _, body := post(t, s.URL+"/nope", map[string]any{"values": []string{"x"}})
	if code != 404 || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s", code, body)
	}
}

func TestManifest(t *testing.T) {
	s := testServer(t)
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(b, Manifest) || !strings.Contains(string(b), "name: calendar") {
		t.Fatalf("manifest: %s", b)
	}
	for op := range paths(t) {
		if !strings.Contains(string(b), op+":") {
			t.Errorf("manifest does not list %s", op)
		}
	}
}

func TestPackagesAreTheReleasedOnes(t *testing.T) {
	for name := range packageSources {
		if err := build.Run(Manifest, data.Recipes, []string{"release", name, dataDir}, io.Discard); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWithoutData(t *testing.T) {
	s := serverWith(t, t.TempDir(), loadModes[0].c)
	for path, body := range map[string]any{
		"/time-zones/convert":    map[string]any{"from": "Europe/Madrid", "to": "UTC", "values": []string{"2026-01-01T10:00:00"}},
		"/recurrence/expand":     map[string]any{"values": []any{map[string]any{"recurrence": "DTSTART:20260101T090000"}}},
		"/relative-time/resolve": map[string]any{"language": "zh", "reference": "2026-12-02T10:15:00", "time_zone": "Asia/Shanghai", "values": []string{"明天"}},
		"/calendar-text/format":  map[string]any{"calendar": "hebrew", "locale": "he", "style": "long", "values": []string{"2026-12-05"}},
		"/calendar-text/parse":   map[string]any{"calendar": "hebrew", "locale": "he", "values": []string{"ה׳ בכסלו תשפ״ז"}},
		"/dates/add": map[string]any{
			"unit": "business_day", "amount": 1, "values": []string{"2026-01-01"}, "working_days": map[string]any{"country": "CN"},
		},
	} {
		code, _, b := post(t, s.URL+path, body)
		if code != 503 || !strings.Contains(string(b), gearkit.CodeDataMissing) {
			t.Errorf("%s: %d %s", path, code, b)
		}
	}
	code, _, _ := post(t, s.URL+"/solar-terms", map[string]any{"values": []int{2026}})
	if code != 200 {
		t.Errorf("solar terms without data: %d", code)
	}
}

func TestCalendarTextLocale(t *testing.T) {
	s := testServer(t)
	// UTS #35 part 1 section 4.4: likely subtags before a shorter tag, the likely script left out as CLDR names its
	// locales, parentLocales, extensions and variants left out, root last.
	for tag, want := range map[string]string{
		"zh-TW":        "zh-Hant",
		"zh-Hans-CN":   "zh",
		"zh-HK":        "zh-Hant-HK",
		"ja-JP":        "ja",
		"en-AU":        "en-AU",
		"en-Latn-AU":   "en-AU",
		"sr-ME":        "sr-Latn-ME",
		"de_CH":        "de-CH",
		"de-CH-1996":   "de-CH",
		"ar-u-nu-latn": "ar",
		"xx":           "und",
	} {
		code, _, body := post(t, s.URL+"/calendar-text/format", map[string]any{"calendar": "persian", "locale": tag, "style": "long", "values": []string{"2026-12-05"}})
		var got struct{ Locale string }
		if err := json.Unmarshal(body, &got); code != 200 || err != nil || got.Locale != want {
			t.Errorf("%s: %d %s, want locale %s", tag, code, body, want)
		}
	}
}

// Installed alone, calendar-text-common serves the languages CLDR has no data for (root) and leaves the others
// data_missing instead of answering them from root (launchpad docs/platform/gears.md section 3.3).
func TestCalendarTextLanguageNotInstalled(t *testing.T) {
	dir := t.TempDir()
	b, err := os.ReadFile(filepath.Join(dataDir, "calendar-text-common.gpk"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "calendar-text-common.gpk"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	s := serverWith(t, dir, loadModes[0].c)
	for tag, want := range map[string]int{"xx": 200, "he": 503} {
		code, _, body := post(t, s.URL+"/calendar-text/format", map[string]any{"calendar": "hebrew", "locale": tag, "style": "long", "values": []string{"2026-12-05"}})
		if code != want {
			t.Errorf("%s: %d %s, want %d", tag, code, body, want)
		}
	}
}

// A market's closed days take the place of the country's holidays (contract/openapi.yaml 0.12.0
// WorkingDays.market): the make-up working day 2026-02-14 of the notice is no trading day.
func TestMarketTradingDays(t *testing.T) {
	for _, mode := range loadModes {
		s := serverWith(t, dataDir, mode.c)
		add := func(s *httptest.Server, start string, n int, w map[string]any) (int, string) {
			code, _, body := post(t, s.URL+"/dates/add", map[string]any{"unit": "business_day", "amount": n, "values": []string{start}, "working_days": w})
			var r struct {
				Results []struct {
					Date     string
					Problems []string
				}
			}
			if code != 200 {
				return code, string(body)
			}
			if err := json.Unmarshal(body, &r); err != nil || len(r.Results) != 1 {
				t.Fatalf("%s: %s", mode.name, body)
			}
			return code, r.Results[0].Date + strings.Join(r.Results[0].Problems, ",")
		}
		// XSHG closes on the weekdays the State Council notice (国办发明电〔2025〕7号) gives off for the 2026 Spring
		// Festival and on no make-up day; XMAD trades until 14:00 on 2026-12-24; trading-country-CN runs to 2028.
		for _, c := range []struct {
			start string
			n     int
			w     map[string]any
			want  string
		}{
			{"2026-02-13", 1, map[string]any{"country": "CN", "market": "XSHG"}, "2026-02-24"},
			{"2026-02-13", 1, map[string]any{"country": "CN", "market": "XSHE"}, "2026-02-24"},
			{"2026-02-13", 1, map[string]any{"country": "CN", "market": "XSHG", "holidays": []string{"2026-02-24"}}, "2026-02-25"},
			{"2026-12-23", 1, map[string]any{"country": "ES", "market": "XMAD"}, "2026-12-24"},
			{"2028-12-29", 1, map[string]any{"country": "CN", "market": "XSHG"}, "range"},
		} {
			if code, got := add(s, c.start, c.n, c.w); code != 200 || got != c.want {
				t.Errorf("%s: %s + %d %v: %d %s, want %s", mode.name, c.start, c.n, c.w, code, got, c.want)
			}
		}
		for _, w := range []map[string]any{
			{"market": "XSHG"},
			{"country": "CN", "market": "XSHG", "subdivision": "CN-BJ"},
			{"country": "CN", "market": "XNYS"},
			{"country": "FI", "market": "XHEL"},
		} {
			if code, body := add(s, "2026-02-13", 1, w); code != 400 || !strings.Contains(body, gearkit.CodeInvalidRequest) {
				t.Errorf("%s: %v: %d %s, want 400", mode.name, w, code, body)
			}
		}
		if code, body := add(serverWith(t, t.TempDir(), mode.c), "2026-02-13", 1, map[string]any{"country": "CN", "market": "XSHG"}); code != 503 || !strings.Contains(body, gearkit.CodeDataMissing) {
			t.Errorf("%s: not installed: %d %s", mode.name, code, body)
		}
	}
}

// A package covers the years of its covered row where no day off reaches them (data.HolidayColumns): in
// vacanza/holidays 0.110 Ukraine has no days off under martial law from 2022, Bouvet Island none, and both still
// answer for 2026.
func TestCoveredYears(t *testing.T) {
	s := testServer(t)
	for cc, want := range map[string]string{"UA": "2026-01-01", "BV": "2026-01-01"} {
		code, _, body := post(t, s.URL+"/dates/add", map[string]any{
			"unit": "business_day", "amount": 0, "values": []string{"2026-01-01"}, "working_days": map[string]any{"country": cc},
		})
		var r struct{ Results []struct{ Date string } }
		if err := json.Unmarshal(body, &r); code != 200 || err != nil || len(r.Results) != 1 || r.Results[0].Date != want {
			t.Errorf("%s: %d %s, want %s", cc, code, body, want)
		}
	}
}
