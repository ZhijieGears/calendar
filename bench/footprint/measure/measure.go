package measure

import (
	"fmt"
	"runtime"
	"time"

	_ "github.com/ZhijieGears/calendar/gen"
)

// values are every seventh day from 1937-03-14 to 2077-11-16, the dates every calendar of the Gear covers.
func values() []string {
	var out []string
	for t := time.Date(1937, 3, 14, 0, 0, 0, 0, time.UTC); t.Year() < 2077; t = t.AddDate(0, 0, 7) {
		out = append(out, t.Format(time.DateOnly))
	}
	return out
}

func Run(convert func(string)) {
	vs := values()
	for range 10 {
		for _, v := range vs {
			func() {
				defer func() { _ = recover() }()
				convert(v)
			}()
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(vs)
}

func Date(v string) time.Time {
	t, _ := time.Parse(time.DateOnly, v)
	return t
}
