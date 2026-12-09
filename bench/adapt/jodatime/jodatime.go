// Package jodatime adapts github.com/vjeantet/jodaTime v1.0.0: Joda-Time patterns, close to LDML, with English
// names only.
package jodatime

import (
	"strings"

	"github.com/vjeantet/jodaTime"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

// pattern keeps the patterns whose letters jodaTime v1.0.0 knows (its format.go): it reads the rest as literals.
func pattern(p string) (string, bool) {
	for _, f := range in.LDMLFields(p) {
		if f.Letter != 0 && !strings.ContainsRune("GyYMdDEeahHkKmsSzZwx", rune(f.Letter)) {
			return "", false
		}
	}
	return p, true
}

func PrepareFormat(k map[string]any) any { return in.PrepareFormat(k, in.English, pattern) }

func Format(v any) any {
	f, _ := v.(in.FormatIn)
	if !f.OK {
		return in.Unsupported
	}
	return jodaTime.Format(f.Layout, f.T)
}

func PrepareParse(k map[string]any) any { return in.PrepareParse(k, in.English, pattern) }

func Parse(v any) any {
	p, _ := v.(in.ParseIn)
	if !p.OK {
		return in.Unsupported
	}
	t, err := jodaTime.Parse(p.Layout, p.Value)
	if err != nil {
		return "error"
	}
	return in.Reading(t, p.Date, p.Clock, p.Offset, p.Frac)
}
