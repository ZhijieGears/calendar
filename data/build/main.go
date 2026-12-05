package main

import (
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/calendar"
	"github.com/ZhijieGears/calendar/data"
)

func main() { build.Main(calendar.Manifest, data.Recipes) }
