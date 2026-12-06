package main

import (
	"github.com/ZhijieGears/calendar/bench/adapt/carbon"
	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() { measure.Run("波斯历", carbon.Prepare, carbon.Persian) }
