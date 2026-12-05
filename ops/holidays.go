package ops

import (
	"fmt"
	"slices"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

// Holidays are the days off and make-up working days of one holidays-country-<CC> package, read once when the
// unit loads: nationwide under subdivision "", the others under their ISO 3166-2 code.
type Holidays struct {
	country      string
	first, last  int
	off, on      map[string][]int
	subdivisions []string
}

func NewHolidays(country string, p *datapack.Pack) (*Holidays, error) {
	h := &Holidays{country: country, first: maxDay, last: minDay, off: map[string][]int{}, on: map[string][]int{}}
	for row := range p.Rows() {
		from, to := p.Period(row)
		if to != from+1 {
			return nil, fmt.Errorf("holidays-country-%s row %d spans %d days", country, row, to-from)
		}
		day, sub := int(from), p.Value(row, "subdivision")
		switch p.Value(row, "kind") {
		case "holiday":
			h.off[sub] = append(h.off[sub], day)
		case "workday":
			h.on[sub] = append(h.on[sub], day)
		default:
			return nil, fmt.Errorf("holidays-country-%s row %d has kind %q", country, row, p.Value(row, "kind"))
		}
		h.first, h.last = min(h.first, day), max(h.last, day)
	}
	if h.first > h.last {
		return nil, fmt.Errorf("holidays-country-%s has no rows", country)
	}
	y1, _, _ := civilFromDays(h.first)
	y2, _, _ := civilFromDays(h.last)
	h.first, h.last = daysFromCivil(y1, 1, 1), daysFromCivil(y2, 12, 31)
	for sub := range h.off {
		slices.Sort(h.off[sub])
	}
	for sub := range h.on {
		slices.Sort(h.on[sub])
	}
	return h, nil
}

// Country is the ISO 3166-1 alpha-2 code the package is for.
func (h *Holidays) Country() string { return h.country }

func (h *Holidays) days(subdivision string) (off, on []int) {
	off, on = slices.Clone(h.off[""]), slices.Clone(h.on[""])
	if subdivision != "" {
		off, on = append(off, h.off[subdivision]...), append(on, h.on[subdivision]...)
	}
	return off, on
}
