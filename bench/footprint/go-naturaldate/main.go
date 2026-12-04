package main

import (
	"github.com/tj/go-naturaldate"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = naturaldate.Parse("next wednesday", measure.Date(v)) })
}
