package main

import (
	klc "github.com/chunghha/go-klc"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		t := measure.Date(v)
		klc.SetSolarDate(t.Year(), int(t.Month()), t.Day())
	})
}
