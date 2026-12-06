package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/jalaali"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("波斯历", jalaali.Prepare, jalaali.Run) }
