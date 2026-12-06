package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/ptime"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("波斯历", ptime.Prepare, ptime.Run) }
