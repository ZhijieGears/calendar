package compare

import (
	"strings"
	"time"

	srrule "github.com/stephens2424/rrule"
	"github.com/teambition/rrule-go"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

func recurrenceInputs() []Input {
	var out []Input
	for _, c := range readCases("expand-recurrence.json") {
		v, _ := c["value"].(map[string]any)
		if c["valid"] != true || v["from"] != nil || v["to"] != nil {
			continue
		}
		var occ []string
		list, _ := c["occurrences"].([]any)
		for _, o := range list {
			occ = append(occ, str(o))
		}
		more, _ := c["more"].(bool)
		limit, _ := v["limit"].(float64)
		if limit == 0 {
			limit = 100
		}
		out = append(out, Input{Value: str(v["recurrence"]), Params: map[string]any{"limit": int(limit)}, Want: answerOccurrences(occ, more)})
	}
	return out
}

func limitOf(in Input) int {
	n, _ := in.Params["limit"].(int)
	return n
}

func answerOccurrences(occ []string, more bool) string {
	if more {
		return strings.Join(occ, " ") + " more"
	}
	return strings.Join(occ, " ")
}

func ownRecurrence(in Input) func() string {
	v := gen.Recurrence{Recurrence: in.Value, Limit: gen.NewOptInt(limitOf(in))}
	return func() string {
		r := ops.ExpandRecurrence(zones(), v)
		return answerOccurrences(r.Occurrences, r.More.Value)
	}
}

func formatLike(text string) func(time.Time) string {
	start, _, _ := strings.Cut(text, "\n")
	value := start[strings.LastIndexByte(start, ':')+1:]
	switch {
	case len(value) == 8:
		return func(t time.Time) string { return t.Format(time.DateOnly) }
	case strings.HasSuffix(value, "Z"):
		return func(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }
	case strings.Contains(start, "TZID="):
		return func(t time.Time) string { return t.Format(time.RFC3339) }
	}
	return func(t time.Time) string { return t.Format("2006-01-02T15:04:05") }
}

func collect(next func() (time.Time, bool), limit int, format func(time.Time) string) string {
	var occ []string
	for {
		t, ok := next()
		if !ok {
			return answerOccurrences(occ, false)
		}
		if len(occ) == limit {
			return answerOccurrences(occ, true)
		}
		occ = append(occ, format(t))
	}
}

func teambitionRecurrence(in Input) func() string {
	limit, format := limitOf(in), formatLike(in.Value)
	return func() string {
		set, err := rrule.StrToRRuleSet(in.Value)
		if err != nil {
			return "error"
		}
		return collect(set.Iterator(), limit, format)
	}
}

// stephensRecurrence counts an input as wrong without running it when stephens2424/rrule v1.2.0 loops for ever on it:
// WEEKLY with BYSETPOS (its Next never returns on the case from 20170203T010000), so the comparison ends.
func stephensRecurrence(in Input) func() string {
	limit, format := limitOf(in), formatLike(in.Value)
	if strings.Contains(in.Value, "FREQ=WEEKLY") && strings.Contains(in.Value, "BYSETPOS") {
		return func() string { return "loops" }
	}
	return func() string {
		r, err := srrule.ParseRecurrence([]byte(in.Value), time.UTC)
		if err != nil {
			return "error"
		}
		it := r.Iterator()
		return collect(func() (time.Time, bool) { return derefTime(it.Next()) }, limit, format)
	}
}

func derefTime(t *time.Time) (time.Time, bool) {
	if t == nil {
		return time.Time{}, false
	}
	return *t, true
}

func shiftInputs() []Input {
	var out []Input
	for _, c := range readCases("expand-shifts.json") {
		if c["valid"] != true {
			continue
		}
		v, _ := c["value"].(map[string]any)
		var shifts []string
		list, _ := c["shifts"].([]any)
		for _, s := range list {
			shifts = append(shifts, str(s))
		}
		out = append(out, Input{Value: str(v["anchor"]), Params: v, Want: strings.Join(shifts, ",")})
	}
	return out
}

func ownShifts(in Input) func() string {
	v := decodeJSON[gen.ShiftPattern](in.Params)
	return func() string { return strings.Join(ops.ExpandShifts(v).Shifts, ",") }
}

var recurrenceParts = []Part{
	{"重复规则展开", recurrenceInputs, []Candidate{
		{Own, ownRecurrence, "own"},
		{"teambition/rrule-go", teambitionRecurrence, "rrule-go"},
		{"stephens2424/rrule", stephensRecurrence, "stephens-rrule"},
	}},
	{"班次日历", shiftInputs, []Candidate{
		{Own, ownShifts, "own"},
	}},
}
