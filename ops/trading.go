package ops

import (
	"fmt"
	"slices"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

// Markets are the closed days of the exchanges of one trading-country-<CC> package, by ISO 10383 MIC, read once
// when the unit loads. A half day is a trading day; each market covers the whole years its rows fall in, a row of kind
// covered reaching years without a closed day or half day (data.TradingColumns).
type Markets struct {
	country string
	markets map[string]*DaysOff
}

func NewMarkets(country string, p *datapack.Pack) (*Markets, error) {
	m := &Markets{country: country, markets: map[string]*DaysOff{}}
	for row := range p.Rows() {
		from, to := p.Period(row)
		kind, mic := p.Value(row, "kind"), p.Value(row, "market")
		if kind != "covered" && to != from+1 {
			return nil, fmt.Errorf("trading-country-%s row %d spans %d days", country, row, to-from)
		}
		d := m.markets[mic]
		if d == nil {
			d = &DaysOff{first: maxDay, last: minDay}
			m.markets[mic] = d
		}
		day := int(from)
		switch kind {
		case "closed":
			d.off = append(d.off, day)
		case "half_day", "covered":
		default:
			return nil, fmt.Errorf("trading-country-%s row %d has kind %q", country, row, kind)
		}
		d.first, d.last = min(d.first, day), max(d.last, int(to)-1)
	}
	for _, d := range m.markets {
		slices.Sort(d.off)
		d.first, d.last = wholeYears(d.first, d.last)
		d.withWeekend(weekendOf(country))
	}
	return m, nil
}

func (m *Markets) Market(mic string) *DaysOff { return m.markets[mic] }
