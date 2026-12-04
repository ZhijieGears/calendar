package main

import (
	"github.com/dromara/carbon/v2/calendar/hebrew"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { hebrew.FromStdTime(measure.Date(v)) }) }
