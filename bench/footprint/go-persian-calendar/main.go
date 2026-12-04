package main

import (
	ptime "github.com/yaa110/go-persian-calendar"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { ptime.New(measure.Date(v)) }) }
