package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/go-faster/jx"
)

type caseFile struct {
	Operation string           `json:"operation"`
	Cases     []map[string]any `json:"cases"`
	// RFC 8259 section 4 leaves the order of object members to the reader; raw keeps each value as written so that
	// the order of jCal parameters holds.
	raw []json.RawMessage
}

func loadCases(t testing.TB, name string) caseFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "tests", "cases", name))
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	var raw struct {
		Cases []struct {
			Value json.RawMessage `json:"value"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	for _, c := range raw.Cases {
		f.raw = append(f.raw, c.Value)
	}
	return f
}

func param(c map[string]any, k string) any {
	p, _ := c["params"].(map[string]any)
	return p[k]
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func decode[T any](t testing.TB, v any) T {
	t.Helper()
	var out T
	b, _ := json.Marshal(v)
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func request(c map[string]any) map[string]any {
	r := map[string]any{"values": []any{c["value"]}}
	p, _ := c["params"].(map[string]any)
	for k, v := range p {
		r[k] = v
	}
	return r
}

func rawList(t testing.TB, v json.RawMessage) []jx.Raw {
	t.Helper()
	var list []json.RawMessage
	if err := json.Unmarshal(v, &list); err != nil {
		t.Fatal(err)
	}
	out := make([]jx.Raw, len(list))
	for i, r := range list {
		out[i] = jx.Raw(r)
	}
	return out
}

type marshaler interface{ MarshalJSON() ([]byte, error) }

var run = map[string]func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler{
	"to-calendar-date.json": func(_ testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := ToCalendarDate(gen.Calendar(str(param(c, "calendar"))), str(c["value"]))
		return &r
	},
	"from-calendar-date.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := FromCalendarDate(gen.Calendar(str(param(c, "calendar"))), decode[gen.CalendarDate](t, c["value"]))
		return &r
	},
	"period-of.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		req := decode[gen.PeriodRequest](t, request(c))
		r := PeriodOf(NewPeriodRules(&req), str(c["value"]))
		return &r
	},
	"add-to-date.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		req := decode[gen.AddRequest](t, request(c))
		r := AddToDate(&req, NewWorkingDays(req.WorkingDays, testHolidays(t, req.WorkingDays)), str(c["value"]))
		return &r
	},
	"count-between.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		req := decode[gen.BetweenRequest](t, request(c))
		r := CountBetween(req.Unit, NewWorkingDays(req.WorkingDays, testHolidays(t, req.WorkingDays)), decode[gen.DateRange](t, c["value"]))
		return &r
	},
	"expand-recurrence.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := ExpandRecurrence(testZones(t), decode[gen.Recurrence](t, c["value"]))
		return &r
	},
	"expand-shifts.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := ExpandShifts(decode[gen.ShiftPattern](t, c["value"]))
		return &r
	},
	"parse-icalendar.json": func(_ testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := ParseICalendar(str(c["value"]))
		return &r
	},
	"generate-icalendar.json": func(t testing.TB, _ map[string]any, raw json.RawMessage) marshaler {
		r := GenerateICalendar(rawList(t, raw))
		return &r
	},
	"parse-vcard.json": func(_ testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := ParseVCard(str(c["value"]))
		return &r
	},
	"generate-vcard.json": func(t testing.TB, _ map[string]any, raw json.RawMessage) marshaler {
		r := GenerateVCard(rawList(t, raw))
		return &r
	},
	"resolve-relative-time.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		req := decode[gen.RelativeTimeRequest](t, request(c))
		r := ResolveRelativeTime(NewRelativeContext(&req, testZones(t)), str(c["value"]))
		return &r
	},
	"convert-time-zone.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		req := decode[gen.ConvertTimeZoneRequest](t, request(c))
		r := ConvertTimeZone(NewZoneConversion(testZones(t), &req), str(c["value"]))
		return &r
	},
	"format-calendar-date.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := FormatCalendarDate(testTextContext(t, c), gen.FormatCalendarDateRequestStyle(str(param(c, "style"))), str(c["value"]))
		return &r
	},
	"parse-calendar-date.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := ParseCalendarDate(testTextContext(t, c), str(c["value"]))
		return &r
	},
	"solar-terms.json": func(t testing.TB, c map[string]any, _ json.RawMessage) marshaler {
		r := SolarTerms(decode[int](t, c["value"]))
		return &r
	},
}

func TestCases(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "tests", "cases", "*.json"))
	for _, path := range files {
		name := filepath.Base(path)
		op, ok := run[name]
		if !ok {
			t.Errorf("%s: no operation runs these cases", name)
			continue
		}
		f := loadCases(t, name)
		for i, c := range f.Cases {
			want := map[string]any{}
			for k, v := range c {
				if k != "params" {
					want[k] = v
				}
			}
			b, err := op(t, c, f.raw[i]).MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s %v:\n got  %v\n want %v", name, c["value"], got, want)
			}
		}
	}
}
