package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/now"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("自然周期", now.Prepare, now.Run) }
