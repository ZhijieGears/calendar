// Package packs builds the Gear's data packages from their archived sources and maps them as the Gear does
// (gearkit v0.4.5 datapack.Set), for the adapters of the own code.
package packs

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/ops"
)

// root is the Gear's repository, two directories above this file: the bench programs run from its source tree.
var root = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func open(table string, sources ...string) *datapack.Pack {
	b, err := data.Pack(table, filepath.Join(append([]string{root()}, sources...)...))
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "packs")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.WriteFile(filepath.Join(dir, table+".gpk"), b, 0o600); err != nil {
		panic(err)
	}
	p, err := datapack.Open(dir, table+".gpk")
	if err != nil {
		panic(err)
	}
	return p
}

var (
	Zones = sync.OnceValue(func() *ops.TimeZones { return ops.NewTimeZones(open("tzdb", "tests", "data", "tz")) })
	Texts = sync.OnceValue(func() *ops.CalendarTexts {
		p := open("calendar-text", "data", "calendar-text", "sources")
		return ops.NewCalendarTexts(func(name string) (*datapack.Pack, error) {
			if name == "calendar-text" {
				return p, nil
			}
			return nil, fmt.Errorf("%w: %s", datapack.ErrUnknown, name)
		})
	})
	Holidays = sync.OnceValue(func() *ops.Holidays { return ops.NewHolidays(open("holidays", "data", "holidays", "sources")) })
	Markets  = sync.OnceValue(func() *ops.Markets { return ops.NewMarkets(open("trading", "data", "trading", "sources")) })
)
