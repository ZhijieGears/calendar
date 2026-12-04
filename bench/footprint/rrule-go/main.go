package main

import (
	"strings"

	"github.com/teambition/rrule-go"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		set, err := rrule.StrToRRuleSet("DTSTART;TZID=Europe/Madrid:" + strings.ReplaceAll(v, "-", "") + "T100000\nRRULE:FREQ=WEEKLY;COUNT=10")
		if err == nil {
			set.All()
		}
	})
}
