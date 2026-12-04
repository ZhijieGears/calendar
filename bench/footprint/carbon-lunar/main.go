package main

import (
	"github.com/dromara/carbon/v2/calendar/lunar"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { lunar.FromStdTime(measure.Date(v)) }) }
