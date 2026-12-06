// Package stdtime adapts Go's time package (Go 1.27.4).
package stdtime

import (
	"time"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type addIn struct {
	t    time.Time
	unit string
	n    int
}

func PrepareAdd(k map[string]any) any {
	p := in.Params(k)
	return addIn{in.Date(in.Value(k)), in.Str(p["unit"]), in.Int(p["amount"])}
}

func Add(v any) any {
	a, _ := v.(addIn)
	if a.unit == "year" {
		return a.t.AddDate(a.n, 0, 0).Format(time.DateOnly)
	}
	return a.t.AddDate(0, a.n, 0).Format(time.DateOnly)
}

type zoneIn struct {
	value    string
	to, from *time.Location
	err      bool
}

func PrepareZone(k map[string]any) any {
	z := zoneIn{value: in.Value(k)}
	var err error
	if z.to, err = time.LoadLocation(in.Param(k, "to")); err != nil {
		z.err = true
	}
	if f := in.Param(k, "from"); f != "" {
		if z.from, err = time.LoadLocation(f); err != nil {
			z.err = true
		}
	}
	return z
}

// Zone reads a wall clock with time.ParseInLocation, which in a gap or an overlap picks one of the moments without a
// guarantee which (the documentation of time.Date, https://pkg.go.dev/time#Date), and loads zones from the system's
// tzdata through time.LoadLocation.
func Zone(v any) any {
	z, _ := v.(zoneIn)
	if z.err {
		return "time zone"
	}
	var t time.Time
	var err error
	for _, layout := range []string{"2006-01-02T15:04:05Z07:00", "20060102T150405Z07:00"} {
		if t, err = time.Parse(layout, z.value); err == nil {
			break
		}
	}
	if err != nil {
		if z.from == nil {
			return "time zone"
		}
		for _, layout := range []string{"2006-01-02T15:04:05", "20060102T150405"} {
			if t, err = time.ParseInLocation(layout, z.value, z.from); err == nil {
				break
			}
		}
	}
	if err != nil {
		return "error"
	}
	return t.UTC().Format("2006-01-02T15:04:05Z") + " " + t.In(z.to).Format("2006-01-02T15:04:05")
}
