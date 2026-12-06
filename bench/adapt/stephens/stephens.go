package stephens

import (
	"strings"
	"time"

	"github.com/stephens2424/rrule"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type recurrenceIn struct {
	in.RecurrenceIn
	loops bool
}

// Prepare marks the inputs stephens2424/rrule v1.2.0 loops for ever on, so that they count as wrong without
// running: WEEKLY with BYSETPOS (its Next never returns on the case from 20170203T010000).
func Prepare(k map[string]any) any {
	r, _ := in.PrepareRecurrence(k).(in.RecurrenceIn)
	return recurrenceIn{r, strings.Contains(r.Text, "FREQ=WEEKLY") && strings.Contains(r.Text, "BYSETPOS")}
}

func Run(v any) any {
	r, _ := v.(recurrenceIn)
	if r.loops {
		return "loops"
	}
	rec, err := rrule.ParseRecurrence([]byte(r.Text), time.UTC)
	if err != nil {
		return "error"
	}
	it := rec.Iterator()
	return r.Collect(func() (time.Time, bool) {
		t := it.Next()
		if t == nil {
			return time.Time{}, false
		}
		return *t, true
	})
}
