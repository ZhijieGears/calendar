package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/own"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("农历", own.PrepareCalendar, own.Calendar) }
