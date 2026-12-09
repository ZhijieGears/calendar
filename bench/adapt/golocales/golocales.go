// Package golocales adapts github.com/bep/golocales v0.4.0 (CLDR 48.1): the four date formats of each locale, no
// patterns.
package golocales

import (
	"time"

	"github.com/bep/golocales"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type formatIn struct {
	tr     golocales.Translator
	t      time.Time
	format string
}

func PrepareFormat(k map[string]any) any {
	return formatIn{golocales.New(in.Param(k, "locale")), in.DateTextValue(in.Value(k)), in.Param(k, "format")}
}

func Format(v any) any {
	f, _ := v.(formatIn)
	if f.tr == nil {
		return in.Unsupported
	}
	switch f.format {
	case "full":
		return f.tr.FormatDateFull(f.t)
	case "long":
		return f.tr.FormatDateLong(f.t)
	case "medium":
		return f.tr.FormatDateMedium(f.t)
	case "short":
		return f.tr.FormatDateShort(f.t)
	}
	return in.Unsupported
}
