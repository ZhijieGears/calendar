package ops

import (
	"sync"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

type TimeZones struct {
	pack  *datapack.Pack
	mu    sync.Mutex
	cache map[string]*time.Location
}

func NewTimeZones(p *datapack.Pack) *TimeZones {
	return &TimeZones{pack: p, cache: map[string]*time.Location{}}
}

func (z *TimeZones) Release() string {
	if z.pack.Rows() == 0 {
		return ""
	}
	return z.pack.Value(0, "release")
}

func (z *TimeZones) Location(name string) (*time.Location, bool) {
	z.mu.Lock()
	defer z.mu.Unlock()
	if loc, ok := z.cache[name]; ok {
		return loc, loc != nil
	}
	var loc *time.Location
	if rows := z.pack.Find("zone", name, nil); len(rows) == 1 {
		loc, _ = time.LoadLocationFromTZData(name, []byte(z.pack.Value(rows[0], "tzif")))
	}
	if loc != nil || len(z.cache) < 4096 {
		z.cache[name] = loc
	}
	return loc, loc != nil
}
