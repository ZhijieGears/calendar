package main

import (
	"github.com/jinzhu/now"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		n := now.With(measure.Date(v))
		n.BeginningOfWeek()
		n.EndOfQuarter()
	})
}
