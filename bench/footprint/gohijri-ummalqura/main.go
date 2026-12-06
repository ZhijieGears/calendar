package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/gohijri"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("伊斯兰历（乌姆库拉）", gohijri.Prepare, gohijri.UmmAlQura) }
