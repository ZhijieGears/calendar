package main

import (
	ethcal "github.com/lgirma/ethiopian-calendar"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		t := measure.Date(v)
		ethcal.ToEthiopian(ethcal.NewDate(t.Year(), int(t.Month()), t.Day()))
	})
}
