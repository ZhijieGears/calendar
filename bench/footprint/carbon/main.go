package main

import (
	"github.com/dromara/carbon/v2"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { carbon.Parse(v, "UTC").AddMonthsNoOverflow(1).ToDateString() })
}
