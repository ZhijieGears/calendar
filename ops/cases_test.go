package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ZhijieGears/calendar/gen"
)

type caseFile struct {
	Operation string           `json:"operation"`
	Cases     []map[string]any `json:"cases"`
}

func loadCases(t testing.TB, name string) caseFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "tests", "cases", name))
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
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

type marshaler interface{ MarshalJSON() ([]byte, error) }

var run = map[string]func(t testing.TB, c map[string]any) marshaler{
	"to-calendar-date.json": func(_ testing.TB, c map[string]any) marshaler {
		r := ToCalendarDate(gen.Calendar(str(param(c, "calendar"))), str(c["value"]))
		return &r
	},
	"from-calendar-date.json": func(t testing.TB, c map[string]any) marshaler {
		r := FromCalendarDate(gen.Calendar(str(param(c, "calendar"))), decode[gen.CalendarDate](t, c["value"]))
		return &r
	},
	"period-of.json": func(t testing.TB, c map[string]any) marshaler {
		req := decode[gen.PeriodRequest](t, request(c))
		r := PeriodOf(NewPeriodRules(&req), str(c["value"]))
		return &r
	},
	"add-to-date.json": func(t testing.TB, c map[string]any) marshaler {
		req := decode[gen.AddRequest](t, request(c))
		r := AddToDate(&req, NewWorkingDays(req.WorkingDays), str(c["value"]))
		return &r
	},
	"count-between.json": func(t testing.TB, c map[string]any) marshaler {
		req := decode[gen.BetweenRequest](t, request(c))
		r := CountBetween(req.Unit, NewWorkingDays(req.WorkingDays), decode[gen.DateRange](t, c["value"]))
		return &r
	},
	"expand-recurrence.json": func(t testing.TB, c map[string]any) marshaler {
		r := ExpandRecurrence(decode[gen.Recurrence](t, c["value"]))
		return &r
	},
	"expand-shifts.json": func(t testing.TB, c map[string]any) marshaler {
		r := ExpandShifts(decode[gen.ShiftPattern](t, c["value"]))
		return &r
	},
	"solar-terms.json": func(t testing.TB, c map[string]any) marshaler {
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
		for _, c := range loadCases(t, name).Cases {
			want := map[string]any{}
			for k, v := range c {
				if k != "params" {
					want[k] = v
				}
			}
			b, err := op(t, c).MarshalJSON()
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
