package ops

import (
	"fmt"
	"slices"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

// Markets reads the trading package where it is mapped (launchpad docs/platform/gears.md section 3.3): an exchange's
// rows are read when a request first names it and kept, so loading the package builds nothing.
type Markets struct {
	p       *datapack.Pack
	markets sync.Map
}

func NewMarkets(p *datapack.Pack) *Markets { return &Markets{p: p} }

// Market gives the closed days of an exchange (ISO 10383 MIC) of a country (ISO 3166-1 alpha-2), nil when the
// package has no such exchange in that country. A half day is a trading day; a market covers the whole years its rows
// fall in, a row of kind covered reaching years without a closed day or half day (data.TradingColumns). Only
// exchanges the package has are kept, so requests cannot grow the cache.
func (m *Markets) Market(cc, mic string) (*DaysOff, error) {
	load, ok := m.markets.Load(mic)
	if !ok {
		lo, hi := rowsOf(m.p, "market", mic)
		if lo == hi {
			return nil, nil
		}
		load, _ = m.markets.LoadOrStore(mic, sync.OnceValues(func() (market, error) { return newMarket(mic, m.p, lo, hi) }))
	}
	get, _ := load.(func() (market, error))
	got, err := get()
	if err != nil || got.country != cc {
		return nil, err
	}
	return got.days, nil
}

type market struct {
	country string
	days    *DaysOff
}

func newMarket(mic string, p *datapack.Pack, lo, hi int) (market, error) {
	m := market{country: p.Value(lo, "country"), days: &DaysOff{first: maxDay, last: minDay}}
	d := m.days
	for row := lo; row < hi; row++ {
		from, to := p.Period(row)
		kind := p.Value(row, "kind")
		if kind != "covered" && to != from+1 {
			return market{}, fmt.Errorf("trading: %s row %d spans %d days", mic, row, to-from)
		}
		day := int(from)
		switch kind {
		case "closed":
			d.off = append(d.off, day)
		case "half_day", "covered":
		default:
			return market{}, fmt.Errorf("trading: %s row %d has kind %q", mic, row, kind)
		}
		d.first, d.last = min(d.first, day), max(d.last, int(to)-1)
	}
	slices.Sort(d.off)
	d.first, d.last = wholeYears(d.first, d.last)
	d.withWeekend(weekendOf(m.country))
	return m, nil
}
