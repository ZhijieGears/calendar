// Package razor1 adapts github.com/razor-1/localizer v0.2.31 with github.com/razor-1/cldr v0.3.1 (CLDR 47):
// Calendar.Format with an LDML pattern, FmtDateFull to FmtDateShort for the date formats.
package razor1

import (
	"time"

	"github.com/razor-1/cldr"
	"github.com/razor-1/localizer"
	"golang.org/x/text/language"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type formatIn struct {
	cal    *cldr.Calendar
	t      time.Time
	format string
}

func PrepareFormat(k map[string]any) any {
	tag, err := language.Parse(in.Param(k, "locale"))
	if err != nil {
		return formatIn{}
	}
	l, err := localizer.GetLocaleData(tag)
	if err != nil {
		return formatIn{}
	}
	return formatIn{&l.Calendar, in.DateTextValue(in.Value(k)), in.Param(k, "format")}
}

func Format(v any) any {
	f, _ := v.(formatIn)
	if f.cal == nil || f.format == "iso8601" {
		return in.Unsupported
	}
	var s string
	var err error
	switch f.format {
	case "full":
		s, err = f.cal.FmtDateFull(f.t)
	case "long":
		s, err = f.cal.FmtDateLong(f.t)
	case "medium":
		s, err = f.cal.FmtDateMedium(f.t)
	case "short":
		s, err = f.cal.FmtDateShort(f.t)
	default:
		s, err = f.cal.Format(f.t, f.format)
	}
	if err != nil {
		return "error"
	}
	return s
}
