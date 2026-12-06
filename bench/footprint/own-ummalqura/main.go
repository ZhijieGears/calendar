package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/own"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("伊斯兰历（乌姆库拉）", own.PrepareCalendar, own.Calendar) }
