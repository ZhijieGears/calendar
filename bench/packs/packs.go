package packs

import (
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/ops"
)

func open(table, sources string) *datapack.Pack {
	b, err := data.Pack(table, sources)
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "packs")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, table+".gpk"), b, 0o600); err != nil {
		panic(err)
	}
	p, err := datapack.Open(dir, table+".gpk")
	if err != nil {
		panic(err)
	}
	_ = os.RemoveAll(dir)
	return p
}

func Zones(root string) *ops.TimeZones {
	return ops.NewTimeZones(open("tzdb", filepath.Join(root, "tests", "data", "tz")))
}

func Texts(root string) *ops.CalendarTexts {
	t, err := ops.NewCalendarTexts(open("calendar-text", filepath.Join(root, "data", "calendar-text", "sources")))
	if err != nil {
		panic(err)
	}
	return t
}
