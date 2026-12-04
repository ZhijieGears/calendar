package main

import (
	"strings"
	"time"

	"github.com/stephens2424/rrule"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		r, err := rrule.ParseRecurrence([]byte("DTSTART;TZID=Europe/Madrid:"+strings.ReplaceAll(v, "-", "")+"T100000\nRRULE:FREQ=WEEKLY;COUNT=10"), time.UTC)
		if err == nil {
			rrule.All(r.Iterator(), 10)
		}
	})
}
