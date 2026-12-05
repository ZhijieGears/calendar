package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/calendar"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "calendar", Version: version, Manifest: calendar.Manifest, Open: calendar.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
