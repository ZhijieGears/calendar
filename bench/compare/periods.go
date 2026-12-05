package compare

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/jinzhu/now"
	"github.com/rickar/cal/v2"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

func readCases(file string) []map[string]any {
	b, err := os.ReadFile(root("tests", "cases", file))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	return f.Cases
}

func opInputs(file string, keep func(params map[string]any) bool, want func(c map[string]any) string) func() []Input {
	return func() []Input {
		var out []Input
		for _, c := range readCases(file) {
			p, _ := c["params"].(map[string]any)
			if c["valid"] == true && keep(p) {
				v, _ := c["value"].(string)
				out = append(out, Input{Value: v, Params: p, Want: want(c)})
			}
		}
		return out
	}
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func periodAnswer(c map[string]any) string {
	return str(c["start"]) + " " + str(c["end"]) + " " + str(c["label"])
}

func unitIn(units ...string) func(map[string]any) bool {
	return func(p map[string]any) bool {
		for _, u := range units {
			if p["unit"] == u {
				return true
			}
		}
		return false
	}
}

// callerDays keeps the business-day cases whose days off the caller gives: the cases naming a country read the
// holidays package (contract/openapi.yaml 0.11.0 WorkingDays.country), which rickar/cal v2.1.35 has no package for
// (no cn), so they stay out of the comparison.
func callerDays(p map[string]any) bool {
	w, _ := p["working_days"].(map[string]any)
	return unitIn("business_day")(p) && w["country"] == nil
}

func request[T any](in Input) T {
	r := map[string]any{"values": []string{in.Value}}
	for k, v := range in.Params {
		r[k] = v
	}
	return decodeJSON[T](r)
}

func decodeJSON[T any](v any) T {
	b, _ := json.Marshal(v)
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return out
}

func ownPeriod(in Input) func() string {
	req := request[gen.PeriodRequest](in)
	rules := ops.NewPeriodRules(&req)
	return func() string {
		r := ops.PeriodOf(rules, in.Value)
		return r.Start.Value.Format(time.DateOnly) + " " + r.End.Value.Format(time.DateOnly) + " " + r.Label.Value
	}
}

var nowWeekdays = map[string]time.Weekday{
	"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday,
	"thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday,
}

func nowPeriod(in Input) func() string {
	unit := str(in.Params["unit"])
	start := time.Monday
	if ws, ok := in.Params["week_start"].(string); ok {
		start = nowWeekdays[ws]
	}
	return func() string {
		t, err := time.Parse(time.DateOnly, in.Value)
		if err != nil {
			return ""
		}
		n := &now.Now{Time: t, Config: &now.Config{WeekStartDay: start}}
		var a, b time.Time
		label := ""
		switch unit {
		case "week":
			a, b = n.BeginningOfWeek(), n.EndOfWeek()
			if start == time.Monday {
				y, w := t.ISOWeek()
				label = fmt.Sprintf("%04d-W%02d", y, w)
			}
		case "month":
			a, b = n.BeginningOfMonth(), n.EndOfMonth()
			label = t.Format("2006-01")
		case "quarter":
			a, b = n.BeginningOfQuarter(), n.EndOfQuarter()
			label = fmt.Sprintf("%04d-Q%d", t.Year(), n.Quarter())
		case "half_year":
			a, b = n.BeginningOfHalf(), n.EndOfHalf()
			label = fmt.Sprintf("%04d-H%d", t.Year(), (int(t.Month())-1)/6+1)
		case "year":
			a, b = n.BeginningOfYear(), n.EndOfYear()
			label = t.Format("2006")
		}
		return a.Format(time.DateOnly) + " " + b.Format(time.DateOnly) + " " + label
	}
}

func ownAdd(in Input) func() string {
	req := request[gen.AddRequest](in)
	w := ops.NewWorkingDays(req.WorkingDays, nil)
	return func() string { return ops.AddToDate(&req, w, in.Value).Date.Value.Format(time.DateOnly) }
}

func amount(in Input) int {
	n, _ := in.Params["amount"].(float64)
	return int(n)
}

func carbonAdd(in Input) func() string {
	n, unit := amount(in), str(in.Params["unit"])
	return func() string {
		c := carbon.Parse(in.Value, "UTC")
		if unit == "year" {
			c = c.AddYearsNoOverflow(n)
		} else {
			c = c.AddMonthsNoOverflow(n)
		}
		return c.ToDateString()
	}
}

func stdlibAdd(in Input) func() string {
	n, unit := amount(in), str(in.Params["unit"])
	return func() string {
		t, _ := time.Parse(time.DateOnly, in.Value)
		if unit == "year" {
			return t.AddDate(n, 0, 0).Format(time.DateOnly)
		}
		return t.AddDate(0, n, 0).Format(time.DateOnly)
	}
}

func dateSet(v any) map[string]bool {
	out := map[string]bool{}
	list, _ := v.([]any)
	for _, d := range list {
		out[str(d)] = true
	}
	return out
}

// rickar/cal v2.1.35 WorkdaysFrom returns the date unchanged for an offset of 0, so the adapter rolls forward itself.
func rickarAdd(in Input) func() string {
	wd, _ := in.Params["working_days"].(map[string]any)
	weekend := map[time.Weekday]bool{time.Saturday: true, time.Sunday: true}
	if list, ok := wd["weekend"].([]any); ok {
		weekend = map[time.Weekday]bool{}
		for _, d := range list {
			weekend[nowWeekdays[str(d)]] = true
		}
	}
	holidays, working := dateSet(wd["holidays"]), dateSet(wd["working_days"])
	c := cal.NewBusinessCalendar()
	c.WorkdayFunc = func(t time.Time) bool {
		d := t.Format(time.DateOnly)
		return !holidays[d] && (!weekend[t.Weekday()] || working[d])
	}
	n := amount(in)
	return func() string {
		t, _ := time.Parse(time.DateOnly, in.Value)
		if n == 0 {
			for !c.IsWorkday(t) {
				t = t.AddDate(0, 0, 1)
			}
			return t.Format(time.DateOnly)
		}
		return c.WorkdaysFrom(t, n).Format(time.DateOnly)
	}
}

var periodParts = []Part{
	{"自然周期", opInputs("period-of.json", unitIn("week", "month", "quarter", "half_year", "year"), periodAnswer), []Candidate{
		{Own, ownPeriod, "own"},
		{"jinzhu/now", nowPeriod, "now"},
	}},
	{"财务期", opInputs("period-of.json", unitIn("fiscal_month", "fiscal_quarter", "fiscal_half_year", "fiscal_year"), periodAnswer), []Candidate{
		{Own, ownPeriod, "own"},
	}},
	{"按月与年加减", opInputs("add-to-date.json", unitIn("month", "year"), func(c map[string]any) string { return str(c["date"]) }), []Candidate{
		{Own, ownAdd, "own"},
		{"dromara/carbon", carbonAdd, "carbon"},
		{"Go 标准库 time.AddDate", stdlibAdd, "baseline"},
	}},
	{"工作日", opInputs("add-to-date.json", callerDays, func(c map[string]any) string { return str(c["date"]) }), []Candidate{
		{Own, ownAdd, "own"},
		{"rickar/cal", rickarAdd, "rickar-cal"},
	}},
}
