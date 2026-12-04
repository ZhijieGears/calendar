package main

import (
	"github.com/6tail/lunar-go/calendar"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		t := measure.Date(v)
		calendar.NewSolarFromYmd(t.Year(), int(t.Month()), t.Day()).GetLunar().GetJieQiTable()
	})
}
