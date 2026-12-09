package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/owndata"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run("ISO 8601 日期与时间（读）", owndata.PrepareParseText, owndata.ParseText)
}
