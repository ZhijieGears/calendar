package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/own"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("波斯历", own.PrepareCalendar, own.Calendar) }
