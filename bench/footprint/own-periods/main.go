package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/own"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("自然周期", own.PreparePeriod, own.Period) }
