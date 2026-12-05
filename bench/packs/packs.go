package packs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

// Holidays gives the holidays-country-<CC> packages built from vacanza/holidays 0.110 and the State Council notices
// archived in data/holidays/sources, by country.
func Holidays(root string) map[string]*datapack.Pack {
	return byCountry(open("holidays", filepath.Join(root, "data", "holidays", "sources")), "holidays")
}

// Trading gives the trading-country-<CC> packages built from vacanza/holidays 0.110 and ISO 10383 archived in
// data/trading/sources, by country.
func Trading(root string) map[string]*datapack.Pack {
	return byCountry(open("trading", filepath.Join(root, "data", "trading", "sources")), "trading")
}

func byCountry(packs map[string]*datapack.Pack, table string) map[string]*datapack.Pack {
	out := map[string]*datapack.Pack{}
	for name, p := range packs {
		out[strings.TrimPrefix(name, datapack.CountryPackage(table, ""))] = p
	}
	return out
}
