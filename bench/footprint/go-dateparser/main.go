package main

import (
	"github.com/markusmobius/go-dateparser"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		_, _ = dateparser.Parse(&dateparser.Configuration{Languages: []string{"en"}, CurrentTime: measure.Date(v)}, "in 3 days")
	})
}
