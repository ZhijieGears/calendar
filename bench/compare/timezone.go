package compare

import (
	"sync"
	"time"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/tzpack"
)

var zones = sync.OnceValue(func() *ops.TimeZones { return tzpack.Open(root()) })

func zoneInputs() []Input {
	var out []Input
	for _, c := range readCases("convert-time-zone.json") {
		if c["valid"] == true {
			p, _ := c["params"].(map[string]any)
			out = append(out, Input{Value: str(c["value"]), Params: p, Want: str(c["instant"]) + " " + str(c["local"])})
		}
	}
	return out
}

func ownZone(in Input) func() string {
	req := request[gen.ConvertTimeZoneRequest](in)
	c := ops.NewZoneConversion(zones(), &req)
	return func() string {
		r := ops.ConvertTimeZone(c, in.Value)
		return r.Instant.Value + " " + r.Local.Value
	}
}

// Go's time package reads a wall clock with time.Date (or time.ParseInLocation), which in a gap or an overlap
// picks one of the moments without a guarantee which (the documentation of time.Date), and loads zones from the
// system's tzdata through time.LoadLocation (Go 1.27.4, https://pkg.go.dev/time#Date).
func goTimeZone(in Input) func() string {
	to, errTo := time.LoadLocation(str(in.Params["to"]))
	var from *time.Location
	var errFrom error
	if f := str(in.Params["from"]); f != "" {
		from, errFrom = time.LoadLocation(f)
	}
	return func() string {
		if errTo != nil || errFrom != nil {
			return "time zone"
		}
		var t time.Time
		var err error
		for _, layout := range []string{"2006-01-02T15:04:05Z07:00", "20060102T150405Z07:00"} {
			if t, err = time.Parse(layout, in.Value); err == nil {
				break
			}
		}
		if err != nil {
			if from == nil {
				return "time zone"
			}
			for _, layout := range []string{"2006-01-02T15:04:05", "20060102T150405"} {
				if t, err = time.ParseInLocation(layout, in.Value, from); err == nil {
					break
				}
			}
		}
		if err != nil {
			return "error"
		}
		return t.UTC().Format("2006-01-02T15:04:05Z") + " " + t.In(to).Format("2006-01-02T15:04:05")
	}
}

var zoneParts = []Part{
	{"时区换算", zoneInputs, []Candidate{
		{Own, ownZone, "own"},
		{"Go 标准库 time", goTimeZone, "go-time"},
	}},
}
