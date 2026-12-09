// Package lestrrat adapts github.com/lestrrat-go/strftime v1.2.3: strftime only (no parsing), English names unless
// the caller supplies others.
package lestrrat

import (
	"github.com/lestrrat-go/strftime"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func PrepareFormat(k map[string]any) any { return in.PrepareFormat(k, in.English, in.Strftime) }

func Format(v any) any {
	f, _ := v.(in.FormatIn)
	if !f.OK {
		return in.Unsupported
	}
	s, err := strftime.Format(f.Layout, f.T)
	if err != nil {
		return "error"
	}
	return s
}
