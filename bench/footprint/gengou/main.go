package main

import (
	"blekksprut.net/gengou"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = gengou.Find(measure.Date(v)) })
}
