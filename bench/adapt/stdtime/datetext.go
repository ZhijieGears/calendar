package stdtime

import (
	"time"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

// PrepareFormat takes the cases Go 1.27.4 time.Format can write: English names, the fields of time.Layout.
func PrepareFormat(k map[string]any) any { return in.PrepareFormat(k, in.English, in.GoLayout) }

func Format(v any) any {
	f, _ := v.(in.FormatIn)
	if !f.OK {
		return in.Unsupported
	}
	return f.T.Format(f.Layout)
}

func PrepareParse(k map[string]any) any { return in.PrepareParse(k, in.English, in.GoLayout) }

func Parse(v any) any {
	p, _ := v.(in.ParseIn)
	if !p.OK {
		return in.Unsupported
	}
	t, err := time.Parse(p.Layout, p.Value)
	if err != nil {
		return "error"
	}
	return in.Reading(t, p.Date, p.Clock, p.Offset, p.Frac)
}

// isoLayouts are the ISO 8601 forms time.Parse reads: RFC 3339 with and without fraction and offset, the date alone.
var isoLayouts = []struct {
	layout              string
	date, clock, offset bool
}{
	{time.RFC3339Nano, true, true, true},
	{"2006-01-02T15:04:05.999999999", true, true, false},
	{"2006-01-02T15:04Z07:00", true, true, true},
	{"2006-01-02T15:04", true, true, false},
	{time.DateOnly, true, false, false},
}

func PrepareISO(k map[string]any) any { return in.Value(k) }

func ISO(v any) any {
	s, _ := v.(string)
	for _, l := range isoLayouts {
		if t, err := time.Parse(l.layout, s); err == nil {
			return in.Reading(t, l.date, l.clock, l.offset, 0)
		}
	}
	return "error"
}
