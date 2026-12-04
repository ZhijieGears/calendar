package main

import (
	"github.com/hablullah/go-hijri"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		_, _ = hijri.CreateUmmAlQuraDate(measure.Date(v))
		_, _ = hijri.CreateHijriDate(measure.Date(v), hijri.Default)
	})
}
