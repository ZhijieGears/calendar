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

// pack builds a table's package from its archived sources (gearkit v0.4.5 build.Recipe).
func pack(table string, sources ...string) func() (*datapack.Pack, error) {
	return sync.OnceValues(func() (*datapack.Pack, error) {
		b, err := data.Pack(table, filepath.Join(append([]string{".."}, sources...)...))
		if err != nil {
			return nil, err
		}
		return datapack.Parse(b)
	})
}

var (
	tzdbPack         = pack("tzdb", "tests", "data", "tz")
	calendarTextPack = pack("calendar-text", "data", "calendar-text", "sources")
	holidaysPack     = pack("holidays", "data", "holidays", "sources")
	tradingPack      = pack("trading", "data", "trading", "sources")
)

func built(t testing.TB, open func() (*datapack.Pack, error)) *datapack.Pack {
	t.Helper()
	p, err := open()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func testZones(t testing.TB) *TimeZones {
	t.Helper()
	return NewTimeZones(built(t, tzdbPack))
}

func testTexts(t testing.TB) *CalendarTexts {
	t.Helper()
	p := built(t, calendarTextPack)
	return NewCalendarTexts(func(name string) (*datapack.Pack, error) {
		if name == "calendar-text" {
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

var (
	testHolidays = sync.OnceValue(func() *Holidays { p, _ := holidaysPack(); return NewHolidays(p) })
	testMarkets  = sync.OnceValue(func() *Markets { p, _ := tradingPack(); return NewMarkets(p) })
)

// testDaysOff gives the holidays of the country a request names, or the closed days of its market, from the
// packages built from the archived sources (data/holidays/sources and data/trading/sources).
func testDaysOff(t testing.TB, o gen.OptWorkingDays) *DaysOff {
	t.Helper()
	if !o.Set || !o.Value.Country.Set {
		return nil
	}
	cc := o.Value.Country.Value
	built(t, holidaysPack)
	built(t, tradingPack)
	if o.Value.Market.Set {
		d, err := testMarkets().Market(cc, o.Value.Market.Value)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	h, err := testHolidays().Country(cc)
	if err != nil || h == nil {
		t.Fatalf("holidays of %s: %v", cc, err)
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
