package main

import (
	jalaali "github.com/jalaali/go-jalaali"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		t := measure.Date(v)
		_, _, _, _ = jalaali.ToJalaali(t.Year(), t.Month(), t.Day())
	})
}
