package main

import (
	"github.com/mshafiee/jalali"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { jalali.ToJalali(measure.Date(v)) }) }
