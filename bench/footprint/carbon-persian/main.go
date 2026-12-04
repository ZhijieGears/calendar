package main

import (
	"github.com/dromara/carbon/v2/calendar/persian"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { persian.FromStdTime(measure.Date(v)) }) }
