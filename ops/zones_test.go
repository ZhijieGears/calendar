package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/gen"
)

var tzdbPack = sync.OnceValues(func() (*datapack.Pack, error) {
	b, err := data.Packs("tzdb", filepath.Join("..", "tests", "data", "tz"))
	if err != nil {
		return nil, err
	}
	return datapack.Parse(b["tzdb"])
})

func testZones(t testing.TB) *TimeZones {
	t.Helper()
	p, err := tzdbPack()
	if err != nil {
		t.Fatal(err)
	}
	return NewTimeZones(p)
}

var calendarTextPacks = sync.OnceValues(func() (map[string]*datapack.Pack, error) {
	built, err := data.Packs("calendar-text", filepath.Join("..", "data", "calendar-text", "sources"))
	if err != nil {
		return nil, err
	}
	out := map[string]*datapack.Pack{}
	for name, b := range built {
		if out[name], err = datapack.Parse(b); err != nil {
			return nil, err
		}
	}
	return out, nil
})

func testTexts(t testing.TB) *CalendarTexts {
	t.Helper()
	packs, err := calendarTextPacks()
	if err != nil {
		t.Fatal(err)
	}
	return NewCalendarTexts(func(name string) (*datapack.Pack, error) {
		if p, ok := packs[name]; ok {
			return p, nil
		}
		return nil, fmt.Errorf("%w: %s", datapack.ErrUnknown, name)
	})
}

func testTextContext(t testing.TB, c map[string]any) TextContext {
	t.Helper()
	x, err := testTexts(t).Context(gen.Calendar(str(param(c, "calendar"))), str(param(c, "locale")))
	if err != nil {
		t.Fatal(err)
	}
	return x
}

var holidayPacks = sync.OnceValues(func() (map[string][]byte, error) {
	return data.Packs("holidays", filepath.Join("..", "data", "holidays", "sources"))
})

var tradingPacks = sync.OnceValues(func() (map[string][]byte, error) {
	return data.Packs("trading", filepath.Join("..", "data", "trading", "sources"))
})

// testDaysOff builds the holidays of the country a request names, or the closed days of its market, from the
// archived sources (data/holidays/sources and data/trading/sources, gearkit v0.4.2 build.Recipe).
func testDaysOff(t testing.TB, o gen.OptWorkingDays) *DaysOff {
	t.Helper()
	if !o.Set || !o.Value.Country.Set {
		return nil
	}
	cc := o.Value.Country.Value
	if o.Value.Market.Set {
		packs, err := tradingPacks()
		if err != nil {
			t.Fatal(err)
		}
		p, err := datapack.Parse(packs[datapack.CountryPackage("trading", cc)])
		if err != nil {
			t.Fatal(err)
		}
		m, err := NewMarkets(cc, p)
		if err != nil {
			t.Fatal(err)
		}
		return m.Market(o.Value.Market.Value)
	}
	packs, err := holidayPacks()
	if err != nil {
		t.Fatal(err)
	}
	p, err := datapack.Parse(packs[datapack.CountryPackage("holidays", cc)])
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewHolidays(cc, p)
	if err != nil {
		t.Fatal(err)
	}
	return h.DaysOff(o.Value.Subdivision.Value)
}

// ops/weekends_data.go is what data.WeekendTable makes from the archived vacanza/holidays 0.110 (go run ./tables
// -weekends in bench/).
func TestWeekendTableIsGenerated(t *testing.T) {
	want, err := data.WeekendTable(filepath.Join("..", "data", "holidays", "sources"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("weekends_data.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Error("ops/weekends_data.go is not what data.WeekendTable makes: run go run ./tables -weekends in bench/")
	}
}
