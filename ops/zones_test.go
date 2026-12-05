package ops

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/data"
)

var tzdbPack = sync.OnceValues(func() (*datapack.Pack, error) {
	b, err := data.BuildTZDB(filepath.Join("..", "tests", "data", "tz"))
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
