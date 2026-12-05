package ops

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

// Holidays are the days off and make-up working days of one holidays-country-<CC> package, read once when the
// unit loads: nationwide under subdivision "", the others under their ISO 3166-2 code; the package covers the whole
// years its rows fall in, a row of kind covered reaching years without such a day (data.HolidayColumns).
type Holidays struct {
	country      string
	first, last  int
	off, on      map[string][]int
	subdivisions []string
	days         map[string]*DaysOff
}

func NewHolidays(country string, p *datapack.Pack) (*Holidays, error) {
	h := &Holidays{country: country, first: maxDay, last: minDay, off: map[string][]int{}, on: map[string][]int{}}
	for row := range p.Rows() {
		from, to := p.Period(row)
		kind, day, sub := p.Value(row, "kind"), int(from), p.Value(row, "subdivision")
		if kind != "covered" && to != from+1 {
			return nil, fmt.Errorf("holidays-country-%s row %d spans %d days", country, row, to-from)
		}
		switch kind {
		case "holiday":
			h.off[sub] = append(h.off[sub], day)
		case "workday":
			h.on[sub] = append(h.on[sub], day)
		case "covered":
		default:
			return nil, fmt.Errorf("holidays-country-%s row %d has kind %q", country, row, kind)
		}
		h.first, h.last = min(h.first, day), max(h.last, int(to)-1)
	}
	if h.first > h.last {
		return nil, fmt.Errorf("holidays-country-%s has no rows", country)
	}
	h.first, h.last = wholeYears(h.first, h.last)
	h.days = map[string]*DaysOff{}
	subs := append(weekendSubdivisions(country), "")
	for sub := range h.off {
		subs = append(subs, sub)
	}
	for sub := range h.on {
		subs = append(subs, sub)
	}
	for _, sub := range subs {
		if h.days[sub] != nil {
			continue
		}
		d := &DaysOff{off: slices.Clone(h.off[""]), on: slices.Clone(h.on[""]), first: h.first, last: h.last}
		key := country
		if sub != "" {
			d.off, d.on = append(d.off, h.off[sub]...), append(d.on, h.on[sub]...)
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

// Country is the ISO 3166-1 alpha-2 code the package is for.
func (h *Holidays) Country() string { return h.country }

// DaysOff gives the nationwide days off and make-up working days, and those of a subdivision (ISO 3166-2) when it is
// not "".
func (h *Holidays) DaysOff(subdivision string) *DaysOff {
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
