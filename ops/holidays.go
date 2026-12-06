package ops

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

// Holidays reads the holidays package where it is mapped (launchpad docs/platform/gears.md section 3.3): a country's
// rows are read when a request first names it and kept, so loading the package builds nothing.
type Holidays struct {
	p         *datapack.Pack
	countries sync.Map
}

func NewHolidays(p *datapack.Pack) *Holidays { return &Holidays{p: p} }

// Country gives the days off and make-up working days of a country (ISO 3166-1 alpha-2), nil when the package has
// none for it; only countries the package has are kept, so requests cannot grow the cache.
func (h *Holidays) Country(cc string) (*CountryHolidays, error) {
	c, ok := h.countries.Load(cc)
	if !ok {
		lo, hi := rowsOf(h.p, "country", cc)
		if lo == hi {
			return nil, nil
		}
		c, _ = h.countries.LoadOrStore(cc, sync.OnceValues(func() (*CountryHolidays, error) { return newCountryHolidays(cc, h.p, lo, hi) }))
	}
	return c.(func() (*CountryHolidays, error))()
}

// CountryHolidays are a country's days off and make-up working days: nationwide under subdivision "", the others
// under their ISO 3166-2 code; they cover the whole years the country's rows fall in, a row of kind covered reaching
// years without such a day (data.HolidayColumns).
type CountryHolidays struct {
	first, last int
	days        map[string]*DaysOff
}

// rowsOf gives the rows [lo, hi) whose column is key, by binary search in a package sorted by that column
// (data.HolidayColumns, data.TradingColumns).
func rowsOf(p *datapack.Pack, column, key string) (lo, hi int) {
	n := p.Rows()
	lo = sort.Search(n, func(i int) bool { return p.Value(i, column) >= key })
	hi = lo + sort.Search(n-lo, func(i int) bool { return p.Value(lo+i, column) > key })
	return lo, hi
}

func newCountryHolidays(country string, p *datapack.Pack, lo, hi int) (*CountryHolidays, error) {
	h := &CountryHolidays{first: maxDay, last: minDay}
	off, on := map[string][]int{}, map[string][]int{}
	for row := lo; row < hi; row++ {
		from, to := p.Period(row)
		kind, day, sub := p.Value(row, "kind"), int(from), p.Value(row, "subdivision")
		if kind != "covered" && to != from+1 {
			return nil, fmt.Errorf("holidays: %s row %d spans %d days", country, row, to-from)
		}
		switch kind {
		case "holiday":
			off[sub] = append(off[sub], day)
		case "workday":
			on[sub] = append(on[sub], day)
		case "covered":
		default:
			return nil, fmt.Errorf("holidays: %s row %d has kind %q", country, row, kind)
		}
		h.first, h.last = min(h.first, day), max(h.last, int(to)-1)
	}
	h.first, h.last = wholeYears(h.first, h.last)
	h.days = map[string]*DaysOff{}
	subs := append(weekendSubdivisions(country), "")
	for sub := range off {
		subs = append(subs, sub)
	}
	for sub := range on {
		subs = append(subs, sub)
	}
	for _, sub := range subs {
		if h.days[sub] != nil {
			continue
		}
		d := &DaysOff{off: slices.Clone(off[""]), on: slices.Clone(on[""]), first: h.first, last: h.last}
		key := country
		if sub != "" {
			d.off, d.on = append(d.off, off[sub]...), append(d.on, on[sub]...)
			if strings.Contains(weekendTable, "\n"+sub+" ") {
				key = sub
			}
		}
		slices.Sort(d.off)
		slices.Sort(d.on)
		d.withWeekend(weekendOf(key))
		h.days[sub] = d
	}
	return h, nil
}

// DaysOff gives the nationwide days off and make-up working days, and those of a subdivision (ISO 3166-2) when it is
// not "".
func (h *CountryHolidays) DaysOff(subdivision string) *DaysOff {
	if d := h.days[subdivision]; d != nil {
		return d
	}
	return h.days[""]
}

type DaysOff struct {
	off, on     []int
	first, last int
	// weekend is the country's weekend now (bit 0 Sunday) as vacanza/holidays 0.110 gives it; weekendOff and
	// weekendOn are the days earlier weekends make off or working where it differs (withWeekend).
	weekend               int
	weekendOff, weekendOn []int
}

func wholeYears(first, last int) (int, int) {
	y1, _, _ := civilFromDays(first)
	y2, _, _ := civilFromDays(last)
	return daysFromCivil(y1, 1, 1), daysFromCivil(y2, 12, 31)
}
