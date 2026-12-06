package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/lofanmi"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("农历", lofanmi.Prepare, lofanmi.Lunar) }
