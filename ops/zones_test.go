package ops

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/gen"
)

var tzdbPack = sync.OnceValues(func() (*datapack.Pack, error) {
	b, err := data.Pack("tzdb", filepath.Join("..", "tests", "data", "tz"))
	if err != nil {
		return nil, err
	}
	return datapack.Parse(b)
})

func testZones(t testing.TB) *TimeZones {
	t.Helper()
	p, err := tzdbPack()
	if err != nil {
		t.Fatal(err)
	}
	return NewTimeZones(p)
}

var calendarTextPack = sync.OnceValues(func() (*datapack.Pack, error) {
	b, err := data.Pack("calendar-text", filepath.Join("..", "data", "calendar-text", "sources"))
	if err != nil {
		return nil, err
	}
	return datapack.Parse(b)
})

func testTexts(t testing.TB) *CalendarTexts {
	t.Helper()
	p, err := calendarTextPack()
	if err != nil {
		t.Fatal(err)
	}
	texts, err := NewCalendarTexts(p)
	if err != nil {
		t.Fatal(err)
	}
	return texts
}

func testTextContext(t testing.TB, c map[string]any) TextContext {
	t.Helper()
	x, err := testTexts(t).Context(gen.Calendar(str(param(c, "calendar"))), str(param(c, "locale")))
	if err != nil {
		t.Fatal(err)
	}
	return x
}
