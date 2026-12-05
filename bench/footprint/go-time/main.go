package main

import (
	"time"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	from, _ := time.LoadLocation("Europe/Madrid")
	to, _ := time.LoadLocation("Asia/Shanghai")
	measure.Run(func(v string) {
		t, _ := time.ParseInLocation("2006-01-02T15:04:05", v+"T02:30:00", from)
		_ = t.In(to).Format(time.RFC3339)
	})
}
