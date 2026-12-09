// Package dateparse adapts github.com/araddon/dateparse (2021-04-29): it guesses the layout of English date text;
// the format of the case says which parts the answer has.
package dateparse

import (
	"time"

	"github.com/araddon/dateparse"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func PrepareParse(k map[string]any) any {
	return in.PrepareParse(k, in.English, func(p string) (string, bool) { return p, true })
}

func Parse(v any) any {
	p, _ := v.(in.ParseIn)
	if !p.OK {
		return in.Unsupported
	}
	t, err := dateparse.ParseIn(p.Value, time.UTC)
	if err != nil {
		return "error"
	}
	return in.Reading(t, p.Date, p.Clock, p.Offset, p.Frac)
}
