package calendar

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
	"go.yaml.in/yaml/v4"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/internal/buildcache"
	"github.com/ZhijieGears/calendar/internal/casejson"
)

var builtData string

// The packages built from their archived sources are the ones gear.yaml lists (TestPackagesAreTheReleasedOnes), so
// the tests run on them before a new data version is released; tzdb, built from the latest tzdata, is installed as
// released (launchpad docs/platform/gears.md section 3.3).
var packageSources = map[string]string{
	"calendar-text": filepath.Join("data", "calendar-text", "sources"),
	"holidays":      filepath.Join("data", "holidays", "sources"),
	"trading":       filepath.Join("data", "trading", "sources"),
}

func TestMain(m *testing.M) {
	os.Exit(func() int {
		var err error
		if builtData, err = os.MkdirTemp("", "calendar-data"); err != nil {
			panic(err)
		}
		defer func() { _ = os.RemoveAll(builtData) }()
		for name, src := range packageSources {
			dir, err := buildcache.Dir(".", "package-"+name, dataInputs, func(dir string) error {
				return build.Run(Manifest, data.Recipes, []string{"build", name, src, dir}, io.Discard)
			})
			if err == nil {
				err = os.CopyFS(builtData, os.DirFS(dir))
			}
			if err != nil {
				panic(err)
			}
		}
		if err := installTZDB(builtData); err != nil {
			panic(err)
		}
		return m.Run()
	}())
}

var dataInputs = []string{"data", "cldrtext", "gear.yaml", "go.mod", "go.sum"}

// installTZDB installs the released tzdb package alone (gearkit v0.4.5 datapack.Fetch).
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

func dataDir(t *testing.T) string {
	t.Helper()
	return builtData
}

func serverWith(t *testing.T, dir string, c gearkit.Config) *httptest.Server {
	t.Helper()
	h, err := Open(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(gearkit.Mux(gearkit.Gear{Name: "calendar", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil))))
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

var batch = map[string]struct {
	field string
	item  []string
}{
	"toCalendarDate":      {"values", []string{"value"}},
	"fromCalendarDate":    {"values", []string{"value"}},
	"solarTerms":          {"values", []string{"value"}},
	"periodOf":            {"values", []string{"value"}},
	"addToDate":           {"values", []string{"value"}},
	"countBetween":        {"values", []string{"value"}},
	"expandRecurrence":    {"values", []string{"value"}},
	"expandShifts":        {"values", []string{"value"}},
	"parseICalendar":      {"values", []string{"value"}},
	"generateICalendar":   {"values", []string{"value"}},
	"parseVCard":          {"values", []string{"value"}},
	"generateVCard":       {"values", []string{"value"}},
	"resolveRelativeTime": {"values", []string{"value"}},
	"convertTimeZone":     {"values", []string{"value"}},
	"formatCalendarDate":  {"values", []string{"value"}},
	"parseCalendarDate":   {"values", []string{"value"}},
	"formatDateText":      {"values", []string{"value"}},
	"parseDateText":       {"values", []string{"value"}},
}

func item(c map[string]any, keys []string) any {
	if len(keys) == 1 && !strings.Contains(keys[0], ":") {
		return c[keys[0]]
	}
	m := map[string]any{}
	for _, k := range keys {
		from, to, ok := strings.Cut(k, ":")
		if !ok {
			to = from
		}
		m[to] = c[from]
	}
	return m
}

func TestItemTakesTheBatchFields(t *testing.T) {
	c := map[string]any{"a": 1.0, "a_text": "x", "b": true, "params": map[string]any{}}
	for _, k := range []struct {
		keys []string
		want any
	}{
		{[]string{"a"}, 1.0},
		{[]string{"a_text:a"}, map[string]any{"a": "x"}},
		{[]string{"a_text:a", "b"}, map[string]any{"a": "x", "b": true}},
	} {
		if got := item(c, k.keys); !reflect.DeepEqual(got, k.want) {
			t.Errorf("item(%v) = %v, want %v", k.keys, got, k.want)
		}
	}
}

func TestCaseFilesKeepNumberText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "op.json")
	if err := os.WriteFile(path, []byte(`{"operation": "op", "cases": [{"a": 1.10, "b": "1.10"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	f := readCases(t, path)
	if want := []map[string]any{{"a": json.Number("1.10"), "b": "1.10"}}; f.Operation != "op" || !reflect.DeepEqual(f.Cases, want) {
		t.Errorf("got %#v", f)
	}
}

type caseFile struct {
	Operation string           `json:"operation"`
	Echo      []string         `json:"echo"`
	Cases     []map[string]any `json:"cases"`
}

func readCases(t *testing.T, path string) caseFile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := casejson.Decode(raw, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	// RFC 8259 section 4 leaves the order of object members to the reader; each value goes out as written in the
	// file, so that the order of jCal parameters holds.
	var values struct {
		Cases []struct {
			Value json.RawMessage `json:"value"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &values); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	for i, c := range values.Cases {
		if c.Value != nil {
			f.Cases[i]["value"] = c.Value
		}
	}
	for i, c := range f.Cases {
		f.Cases[i] = casejson.ForBuild(c)
	}
	return f
}

func post(url string, body any) (int, string, []byte, error) {
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		return 0, "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out, err
}

func TestManifestListsEveryOperation(t *testing.T) {
	if !strings.Contains(string(Manifest), "name: calendar\n") {
		t.Fatalf("manifest: %s", Manifest)
	}
	for op := range paths(t) {
		if !strings.Contains(string(Manifest), "  "+op+":") {
			t.Errorf("gear.yaml does not list %s", op)
		}
	}
}

func TestServes(t *testing.T) {
	dir := dataDir(t)
	if len(paths(t)) == 0 {
		if _, err := Open(dir, gearkit.Config{}); err == nil {
			t.Fatal("the Gear starts without any operation in its contract")
		}
		return
	}
	s := serverWith(t, dir, gearkit.Config{})
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if b, _ := io.ReadAll(resp.Body); !bytes.Equal(b, Manifest) {
		t.Errorf("manifest: %s", b)
	}
	code, _, body, err := post(s.URL+"/nope", map[string]any{})
	if err != nil || code != http.StatusNotFound || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s %v", code, body, err)
	}
}

func caseFiles(t *testing.T) (map[string]string, []string) {
	t.Helper()
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	return paths, files
}

// Every case runs with every unit loaded at start-up, the default (launchpad docs/platform/performance.md section 2).
func TestCasesOverHTTP(t *testing.T) {
	paths, files := caseFiles(t)
	if len(files) == 0 {
		return
	}
	s := serverWith(t, dataDir(t), gearkit.Config{})
	for _, path := range files {
		for _, p := range caseProblems(s, paths, readCases(t, path), limits(t, paths)) {
			t.Error(p)
		}
	}
}

// unitCase names, for every load unit New registers, one case that uses it: the file in tests/cases and the case's
// note (launchpad docs/platform/performance.md section 2: one case per unit).
var unitCase = map[string]struct{ file, note string }{
	"tzdb":             {"convert-time-zone.json", "Madrid spring-forward gap"},
	"time-zones":       {"convert-time-zone.json", "after the last moment"},
	"calendar-text":    {"format-calendar-date.json", "first format"},
	"date-text":        {"format-calendar-date.json", "first format"},
	"holidays":         {"add-to-date.json", "CN Spring Festival 2025 from the package"},
	"working-days":     {"add-to-date.json", "Friday-Saturday weekend"},
	"trading":          {"add-to-date.json", "XSHG closed on the make-up Saturday"},
	"calendars":        {"to-calendar-date.json", "first conversion"},
	"icalendar":        {"parse-icalendar.json", "first iCalendar"},
	"vcard":            {"parse-vcard.json", "first vCard"},
	"relative-time-zh": {"resolve-relative-time.json", "first zh"},
	"relative-time-es": {"resolve-relative-time.json", "first es"},
	"relative-time-en": {"resolve-relative-time.json", "first en"},
}

// In the lazy mode each unit loads on its first use, and several requests using it first at once are safe
// (launchpad docs/platform/performance.md section 2); gearcheck -race runs this under the race detector in CI.
func TestLazyUnitsLoadOnFirstUse(t *testing.T) {
	paths, _ := caseFiles(t)
	dir := dataDir(t)
	lazy := gearkit.LoadModes()["lazy"]
	_, units, err := New(dir, lazy)
	if len(paths) == 0 {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range units.Names() {
		if _, ok := unitCase[u]; !ok {
			t.Errorf("load unit %s has no case in unitCase", u)
		}
	}
	for u, c := range unitCase {
		if !slices.Contains(units.Names(), u) {
			t.Errorf("unitCase names %s, which is not a load unit", u)
			continue
		}
		f := readCases(t, filepath.Join("tests", "cases", c.file))
		f.Cases = slices.DeleteFunc(f.Cases, func(k map[string]any) bool { return k["note"] != c.note })
		if len(f.Cases) == 0 {
			t.Errorf("unit %s: no case noted %q in %s", u, c.note, c.file)
			continue
		}
		lim := limits(t, paths)
		t.Run(u, func(t *testing.T) {
			for _, p := range caseProblems(serverWith(t, dir, lazy), paths, f, lim) {
				t.Error(p)
			}
			s := serverWith(t, dir, lazy)
			var wg sync.WaitGroup
			problems := make([][]string, 8)
			for i := range problems {
				wg.Go(func() { problems[i] = caseProblems(s, paths, f, lim) })
			}
			wg.Wait()
			for _, p := range slices.Concat(problems...) {
				t.Error("concurrent first use: " + p)
			}
		})
	}
}

func limits(t *testing.T, paths map[string]string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for op, path := range paths {
		if in := batch[op]; in.field != "" {
			out[op] = maxItems(t, path, in.field)
		}
	}
	return out
}

func caseProblems(s *httptest.Server, paths map[string]string, f caseFile, limits map[string]int) []string {
	in, ok := batch[f.Operation]
	if !ok {
		return []string{fmt.Sprintf("no batch field for %s", f.Operation)}
	}
	if in.field == "" {
		var out []string
		for _, c := range f.Cases {
			code, _, body, err := post(s.URL+paths[f.Operation], c["request"])
			var got map[string]any
			if err != nil || code != http.StatusOK || casejson.Decode(body, &got) != nil {
				out = append(out, fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err))
				continue
			}
			if !casejson.Matches(got, c, nil, f.Echo) {
				out = append(out, fmt.Sprintf("%s %v:\n got  %v\n want %v", f.Operation, c["note"], got, casejson.Expected(c, nil, f.Echo)))
			}
		}
		return out
	}
	batches := map[string][]map[string]any{}
	var order []string
	for _, c := range f.Cases {
		key, _ := json.Marshal(c["params"])
		if _, ok := batches[string(key)]; !ok {
			order = append(order, string(key))
		}
		batches[string(key)] = append(batches[string(key)], c)
	}
	var out []string
	for _, key := range order {
		for cases := range slices.Chunk(batches[key], limits[f.Operation]) {
			out = append(out, batchProblems(s, paths[f.Operation], f, key, in.field, in.item, cases)...)
		}
	}
	return out
}

func batchProblems(s *httptest.Server, path string, f caseFile, key, field string, keys []string, cases []map[string]any) []string {
	req := map[string]any{}
	if p, ok := cases[0]["params"].(map[string]any); ok {
		maps.Copy(req, p)
	}
	items := []any{}
	for _, c := range cases {
		items = append(items, item(c, keys))
	}
	req[field] = items
	code, _, body, err := post(s.URL+path, req)
	if err != nil || code != http.StatusOK {
		return []string{fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err)}
	}
	var got struct{ Results []map[string]any }
	if err := casejson.Decode(body, &got); err != nil {
		return []string{fmt.Sprintf("%s: %v", f.Operation, err)}
	}
	if len(got.Results) != len(cases) {
		return []string{fmt.Sprintf("%s %s: %d results for %d cases", f.Operation, key, len(got.Results), len(cases))}
	}
	var out []string
	for i, c := range cases {
		if !casejson.Matches(got.Results[i], c, keys, f.Echo) {
			out = append(out, fmt.Sprintf("%s %v %v %v:\n got  %v\n want %v", f.Operation, c["note"], item(c, keys), c["params"], got.Results[i], casejson.Expected(c, keys, f.Echo)))
		}
	}
	return out
}

// Each case says where its expected values come from (launchpad docs/platform/gears.md section 2.4): source is an
// https URL of the outside source, or reference when the reference implementation in tests/make or the vectors
// in tests/sources gave them. Fields the implementation echoes are listed in the file's echo and not compared.
func TestCaseSources(t *testing.T) {
	_, files := caseFiles(t)
	_, errMake := os.Stat(filepath.Join("tests", "make"))
	_, errSources := os.Stat(filepath.Join("tests", "sources"))
	for _, path := range files {
		f := readCases(t, path)
		for i, c := range f.Cases {
			switch src, _ := c["source"].(string); {
			case strings.HasPrefix(src, "https://"):
			case src == "reference" && (errMake == nil || errSources == nil):
			case src == "reference":
				t.Errorf("%s case %d (%v): source reference, but there is no tests/make or tests/sources", path, i, c["note"])
			default:
				t.Errorf("%s case %d (%v): source %q is neither an https URL nor reference", path, i, c["note"], c["source"])
			}
		}
	}
}

// A generator in tests/make writes the case files it makes into the directory it is given, under the names they
// have in tests/; they must equal the committed ones. It never calls the implementation under test (launchpad
// docs/platform/gears.md section 2.4), which would write the implementation's output back as expected values.
func TestGeneratedCasesAreCurrent(t *testing.T) {
	if _, err := os.Stat(filepath.Join("tests", "make")); os.IsNotExist(err) {
		return
	}
	deps, err := exec.Command("go", "list", "-deps", "-test=false", "./tests/make").Output()
	if err != nil {
		t.Fatalf("go list ./tests/make: %v", err)
	}
	const module = "github.com/ZhijieGears/calendar"
	for _, d := range strings.Fields(string(deps)) {
		if d == module || (strings.HasPrefix(d, module+"/") && !strings.HasPrefix(d, module+"/tests/make") && d != module+"/internal/casejson") {
			t.Errorf("tests/make imports %s: generators do not call the implementation under test", d)
		}
	}
	out, err := buildcache.Dir(".", "tests-make", []string{"tests/make", "go.mod", "go.sum"}, func(dir string) error {
		if b, err := exec.Command("go", "run", "./tests/make", dir).CombinedOutput(); err != nil {
			return fmt.Errorf("go run ./tests/make: %w\n%s", err, b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	made := 0
	err = filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		made++
		want, err := os.ReadFile(filepath.Join("tests", rel))
		got, _ := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("tests/%s differs from what tests/make writes (%v): run go run ./tests/make tests and commit", rel, err)
		}
		return nil
	})
	if err != nil || made == 0 {
		t.Errorf("tests/make wrote no files: %v", err)
	}
}

func maxItems(t *testing.T, path, field string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	at := func(v any, keys ...string) any {
		for _, k := range keys {
			m, _ := v.(map[string]any)
			v = m[k]
			if r, _ := v.(map[string]any); r != nil {
				if ref, ok := r["$ref"].(string); ok {
					v = doc
					for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
						m, _ := v.(map[string]any)
						v = m[part]
					}
				}
			}
		}
		return v
	}
	n, ok := at(doc, "paths", path, "post", "requestBody", "content", "application/json", "schema", "properties", field, "maxItems").(int)
	if !ok {
		return math.MaxInt
	}
	return n
}

var tooMany = make([]string, 1001)

var rejected = []struct {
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
	{"country the holidays package does not have", "/dates/add", map[string]any{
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
	{"time zone name in a pattern", "/date-text/format", map[string]any{"locale": "en", "format": "HH:mm z", "values": []string{"10:00"}}},
	{"flexible day period", "/date-text/parse", map[string]any{"locale": "en", "formats": []string{"h:mm B"}, "values": []string{"x"}}},
	{"letter of no field", "/date-text/format", map[string]any{"locale": "en", "format": "dd/MM/yyyy i", "values": []string{"2026-01-01"}}},
	{"apostrophe left open", "/date-text/format", map[string]any{"locale": "en", "format": "d 'of MMMM", "values": []string{"2026-01-01"}}},
	{"pattern without locale", "/date-text/parse", map[string]any{"formats": []string{"iso8601", "dd/MM/yyyy"}, "values": []string{"x"}}},
	{"style without locale", "/date-text/format", map[string]any{"format": "short", "values": []string{"2026-01-01"}}},
	{"no complete date", "/date-text/parse", map[string]any{"locale": "en", "formats": []string{"MMM d"}, "values": []string{"Dec 5"}}},
	{"h without a", "/date-text/parse", map[string]any{"locale": "en", "formats": []string{"yyyy-MM-dd h:mm"}, "values": []string{"x"}}},
	{"minutes without an hour", "/date-text/parse", map[string]any{"locale": "en", "formats": []string{"mm:ss"}, "values": []string{"x"}}},
	{"neither date nor time", "/date-text/parse", map[string]any{"locale": "en", "formats": []string{"XXX"}, "values": []string{"x"}}},
	{"no formats", "/date-text/parse", map[string]any{"locale": "en", "formats": []string{}, "values": []string{"x"}}},
	{"two-digit year start out of range", "/date-text/parse", map[string]any{"locale": "en", "formats": []string{"yy-MM-dd"}, "two_digit_year_start": 0, "values": []string{"x"}}},
	{"date text locale not a tag", "/date-text/format", map[string]any{"locale": "e", "format": "short", "values": []string{"2026-01-01"}}},
	{"empty pattern", "/shifts/expand", map[string]any{"values": []any{map[string]any{"pattern": []string{}, "anchor": "2026-01-01", "from": "2026-01-01", "to": "2026-01-02"}}}},
}

func TestRejectedRequests(t *testing.T) {
	server := sync.OnceValue(func() *httptest.Server { return serverWith(t, dataDir(t), gearkit.Config{}) })
	for _, c := range rejected {
		code, ct, body, err := post(server().URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if err != nil || code != http.StatusBadRequest || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
}

func TestPackagesAreTheReleasedOnes(t *testing.T) {
	for name := range packageSources {
		if err := build.Run(Manifest, data.Recipes, []string{"release", name, builtData}, io.Discard); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The holidays package reaches as far as the State Council's last notice in data/holidays/sources, 国办发明电〔2026〕10号
// for 2027 (launchpad docs/platform/gears.md section 3.3: covers).
func TestHolidaysCoverTheLastNoticesYear(t *testing.T) {
	p, err := datapack.Open(builtData, "holidays.gpk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = p.Close() }()
	if p.Meta.Covers != "2027-12-31" || p.Meta.Updates != "P2W" {
		t.Errorf("covers %q, updates %q: want 2027-12-31 and P2W", p.Meta.Covers, p.Meta.Updates)
	}
}

func TestWithoutData(t *testing.T) {
	s := serverWith(t, t.TempDir(), gearkit.Config{})
	for path, body := range map[string]any{
		"/time-zones/convert":    map[string]any{"from": "Europe/Madrid", "to": "UTC", "values": []string{"2026-01-01T10:00:00"}},
		"/recurrence/expand":     map[string]any{"values": []any{map[string]any{"recurrence": "DTSTART:20260101T090000"}}},
		"/relative-time/resolve": map[string]any{"language": "zh", "reference": "2026-12-02T10:15:00", "time_zone": "Asia/Shanghai", "values": []string{"明天"}},
		"/calendar-text/format":  map[string]any{"calendar": "hebrew", "locale": "he", "style": "long", "values": []string{"2026-12-05"}},
		"/calendar-text/parse":   map[string]any{"calendar": "hebrew", "locale": "he", "values": []string{"ה׳ בכסלו תשפ״ז"}},
		"/date-text/format":      map[string]any{"locale": "en", "format": "short", "values": []string{"2026-12-05"}},
		"/date-text/parse":       map[string]any{"locale": "en", "formats": []string{"dd/MM/yyyy"}, "values": []string{"05/12/2026"}},
		"/dates/add": map[string]any{
			"unit": "business_day", "amount": 1, "values": []string{"2026-01-01"}, "working_days": map[string]any{"country": "CN"},
		},
	} {
		code, _, b, err := post(s.URL+path, body)
		if err != nil || code != 503 || !strings.Contains(string(b), gearkit.CodeDataMissing) {
			t.Errorf("%s: %d %s", path, code, b)
		}
	}
	code, _, _, err := post(s.URL+"/solar-terms", map[string]any{"values": []int{2026}})
	if err != nil || code != 200 {
		t.Errorf("solar terms without data: %d", code)
	}
}

func TestCalendarTextLocale(t *testing.T) {
	s := serverWith(t, dataDir(t), gearkit.Config{})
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
		code, _, body, err := post(s.URL+"/calendar-text/format", map[string]any{"calendar": "persian", "locale": tag, "style": "long", "values": []string{"2026-12-05"}})
		var got struct{ Locale string }
		if err == nil {
			err = json.Unmarshal(body, &got)
		}
		if code != 200 || err != nil || got.Locale != want {
			t.Errorf("%s: %d %s, want locale %s", tag, code, body, want)
		}
	}
}

// A market's closed days take the place of the country's holidays (contract/openapi.yaml 0.13.0
// WorkingDays.market): the make-up working day 2026-02-14 of the notice is no trading day.
func TestMarketTradingDays(t *testing.T) {
	add := func(s *httptest.Server, start string, n int, w map[string]any) (int, string) {
		code, _, body, err := post(s.URL+"/dates/add", map[string]any{"unit": "business_day", "amount": n, "values": []string{start}, "working_days": w})
		var r struct {
			Results []struct {
				Date     string
				Problems []string
			}
		}
		if err != nil || code != 200 {
			return code, string(body)
		}
		if err := json.Unmarshal(body, &r); err != nil || len(r.Results) != 1 {
			t.Fatalf("%s", body)
		}
		return code, r.Results[0].Date + strings.Join(r.Results[0].Problems, ",")
	}
	s := serverWith(t, dataDir(t), gearkit.Config{})
	// XSHG closes on the weekdays the State Council notice (国办发明电〔2025〕7号) gives off for the 2026 Spring
	// Festival and on no make-up day; XMAD trades until 14:00 on 2026-12-24; XSHG's rows run to 2028.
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
			t.Errorf("%s + %d %v: %d %s, want %s", c.start, c.n, c.w, code, got, c.want)
		}
	}
	for _, w := range []map[string]any{
		{"market": "XSHG"},
		{"country": "CN", "market": "XSHG", "subdivision": "CN-BJ"},
		{"country": "CN", "market": "XNYS"},
		{"country": "FI", "market": "XHEL"},
	} {
		if code, body := add(s, "2026-02-13", 1, w); code != 400 || !strings.Contains(body, gearkit.CodeInvalidRequest) {
			t.Errorf("%v: %d %s, want 400", w, code, body)
		}
	}
	if code, body := add(serverWith(t, t.TempDir(), gearkit.Config{}), "2026-02-13", 1, map[string]any{"country": "CN", "market": "XSHG"}); code != 503 || !strings.Contains(body, gearkit.CodeDataMissing) {
		t.Errorf("not installed: %d %s", code, body)
	}
}

// A country covers the years of its covered row where no day off reaches them (data.HolidayColumns): in
// vacanza/holidays 0.110 Ukraine has no days off under martial law from 2022, Bouvet Island none, and both still
// answer for 2026.
func TestCoveredYears(t *testing.T) {
	s := serverWith(t, dataDir(t), gearkit.Config{})
	// The packages of data version 2026.12.05.3 cover the years to 2028 (data/vacanza.go: retrieval year + 2).
	for _, c := range []struct {
		days        map[string]any
		value, want string
	}{
		{map[string]any{"country": "UA"}, "2026-01-01", "2026-01-01"},
		{map[string]any{"country": "BV"}, "2026-01-01", "2026-01-01"},
		{map[string]any{"country": "BV"}, "2028-12-29", "2028-12-29"},
		{map[string]any{"country": "BV"}, "2029-01-02", "range"},
		// XJPX's last row is its closure on 2028-12-31, the last day of the years it covers.
		{map[string]any{"country": "JP", "market": "XJPX"}, "2028-12-28", "2028-12-28"},
		{map[string]any{"country": "JP", "market": "XJPX"}, "2029-01-04", "range"},
	} {
		code, _, body, err := post(s.URL+"/dates/add", map[string]any{
			"unit": "business_day", "amount": 0, "values": []string{c.value}, "working_days": c.days,
		})
		var r struct {
			Results []struct {
				Date     string
				Problems []string
			}
		}
		if err == nil {
			err = json.Unmarshal(body, &r)
		}
		got := ""
		if err == nil && len(r.Results) == 1 {
			got = r.Results[0].Date + strings.Join(r.Results[0].Problems, " ")
		}
		if code != 200 || err != nil || got != c.want {
			t.Errorf("%v %s: %d %s, want %s", c.days, c.value, code, body, c.want)
		}
	}
}
