package main

import (
	"github.com/ijt/go-anytime"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = anytime.Parse("next wednesday", measure.Date(v)) })
}
