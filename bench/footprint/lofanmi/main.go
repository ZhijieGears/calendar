package main

import (
	"time"

	"github.com/Lofanmi/chinese-calendar-golang/lunar"
	"github.com/Lofanmi/chinese-calendar-golang/solarterm"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		t := measure.Date(v)
		lunar.FromSolarTimestamp(t.Unix())
		l := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.Local)
		solarterm.CalcSolarterm(&l)
	})
}
