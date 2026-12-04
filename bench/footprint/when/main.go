package main

import (
	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/en"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	w := when.New(nil)
	w.Add(en.All...)
	w.Add(common.All...)
	measure.Run(func(v string) { _, _ = w.Parse("next wednesday at 3pm", measure.Date(v)) })
}
