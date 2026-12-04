package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/calendar"
)

var version = "dev"

func main() {
	h, err := calendar.Handler(calendar.New())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "calendar", Version: version, Manifest: calendar.Manifest, Handler: h,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
