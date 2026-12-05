package packs

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/ops"
)

// open builds a table's packages from its archived sources and maps them as the Gear does (gearkit v0.4.2 datapack.Set).
func open(table, sources string) map[string]*datapack.Pack {
	built, err := data.Packs(table, sources)
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "packs")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	out := map[string]*datapack.Pack{}
	for name, b := range built {
		if err := os.WriteFile(filepath.Join(dir, name+".gpk"), b, 0o600); err != nil {
			panic(err)
		}
		if out[name], err = datapack.Open(dir, name+".gpk"); err != nil {
			panic(err)
		}
	}
	return out
}

func Zones(root string) *ops.TimeZones {
	return ops.NewTimeZones(open("tzdb", filepath.Join(root, "tests", "data", "tz"))["tzdb"])
}

func Texts(root string) *ops.CalendarTexts {
	packs := open("calendar-text", filepath.Join(root, "data", "calendar-text", "sources"))
	return ops.NewCalendarTexts(func(name string) (*datapack.Pack, error) {
		if p, ok := packs[name]; ok {
			return p, nil
		}
		return nil, fmt.Errorf("%w: %s", datapack.ErrUnknown, name)
	})
}
