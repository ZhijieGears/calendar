package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/rickar"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("工作日", rickar.Prepare, rickar.Run) }
