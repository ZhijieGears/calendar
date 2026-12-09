// Package isoparse adapts github.com/bsolomon1124/isoparse v0.1.0, a port of python-dateutil's isoparse.
package isoparse

import (
	"strings"

	"github.com/bsolomon1124/isoparse"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func Prepare(k map[string]any) any { return in.Value(k) }

func ISO(v any) any {
	s, _ := v.(string)
	if t, err := isoparse.ParseDatetime(s); err == nil {
		clock := len(s) > 10 && strings.ContainsAny(s, "Tt ")
		offset := clock && (strings.HasSuffix(s, "Z") || strings.LastIndexAny(s, "+-") > strings.IndexAny(s, "Tt "))
		return in.Reading(t, true, clock, offset, 0)
	}
	return "error"
}
