package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/mshafiee"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("波斯历", mshafiee.Prepare, mshafiee.Run) }
