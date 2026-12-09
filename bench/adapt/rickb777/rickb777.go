// Package rickb777 adapts github.com/rickb777/date/v2 v2.9.0: ISO 8601 calendar and ordinal dates (dates only).
package rickb777

import (
	"github.com/rickb777/date/v2"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func Prepare(k map[string]any) any { return in.Value(k) }

func ISO(v any) any {
	s, _ := v.(string)
	d, err := date.ParseISO(s)
	if err != nil {
		if d, err = date.ParseOrdinal(s); err != nil {
			return "error"
		}
	}
	return d.String() + "||"
}
