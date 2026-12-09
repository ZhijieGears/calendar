// Package relvacode adapts github.com/relvacode/iso8601 v1.8.3: ISO 8601 date-times to a time.Time.
package relvacode

import (
	"strings"

	"github.com/relvacode/iso8601"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func Prepare(k map[string]any) any { return in.Value(k) }

// ISO gives a date, a time when the text has one and an offset when it names one: relvacode/iso8601 v1.8.3 answers
// a time.Time either way.
func ISO(v any) any {
	s, _ := v.(string)
	t, err := iso8601.ParseString(s)
	if err != nil {
		return "error"
	}
	clock := strings.ContainsAny(s, "T ")
	offset := clock && (strings.HasSuffix(s, "Z") || strings.LastIndexAny(s, "+-") > strings.IndexByte(s, 'T'))
	return in.Reading(t, true, clock, offset, 0)
}
