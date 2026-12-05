package ops

import (
	"slices"
	"sort"
	"time"

	"github.com/ZhijieGears/calendar/gen"
)

type WorkingDays struct {
	weekend [7]bool
	perWeek int
	off, on []int
	// covered is the span the data package covers; a business-day count outside it reports range
	// (contract/openapi.yaml 0.12.0, problem range).
	covered     bool
	first, last int
}

var weekdays = once[map[gen.Weekday]int]{build: func() map[gen.Weekday]int {
	return map[gen.Weekday]int{
		gen.WeekdaySunday: 0, gen.WeekdayMonday: 1, gen.WeekdayTuesday: 2, gen.WeekdayWednesday: 3,
		gen.WeekdayThursday: 4, gen.WeekdayFriday: 5, gen.WeekdaySaturday: 6,
	}
}}

func weekday(day int) int { return mod(day+4, 7) }

func dayOf(t time.Time) int { return daysFromCivil(t.Year(), int(t.Month()), t.Day()) }

// NewWorkingDays takes the weekend, holidays and working days of a request, and the days off and make-up working
// days of the data package it names (d: the country's holidays, or the market's closed days; nil without either).
// Without a weekend in the request the weekend is the country's (DaysOff.weekend, earlier weekends as days off and
// working days), else saturday and sunday. A day that is both a holiday and a working day is a holiday
// (contract/openapi.yaml 0.12.0 WorkingDays).
func NewWorkingDays(o gen.OptWorkingDays, d *DaysOff) WorkingDays {
	var w WorkingDays
	var holidays, working []int
	switch {
	case o.Set && o.Value.Weekend != nil:
		for _, day := range o.Value.Weekend {
			w.weekend[weekdays.get()[day]] = true
		}
	case d != nil:
		for i := range w.weekend {
			w.weekend[i] = d.weekend&(1<<i) != 0
		}
		holidays, working = slices.Clone(d.weekendOff), slices.Clone(d.weekendOn)
	default:
		w.weekend[0], w.weekend[6] = true, true
	}
	for _, off := range w.weekend {
		if !off {
			w.perWeek++
		}
	}
	if d != nil {
		holidays, working = append(holidays, d.off...), append(working, d.on...)
		w.covered, w.first, w.last = true, d.first, d.last
	}
	for _, t := range o.Value.Holidays {
		holidays = append(holidays, dayOf(t))
	}
	for _, t := range o.Value.WorkingDays {
		working = append(working, dayOf(t))
	}
	slices.Sort(holidays)
	holidays = slices.Compact(holidays)
	for _, d := range holidays {
		if !w.weekend[weekday(d)] {
			w.off = append(w.off, d)
		}
	}
	for _, d := range working {
		if w.weekend[weekday(d)] && countIn(holidays, d, d) == 0 {
			w.on = append(w.on, d)
		}
	}
	slices.Sort(w.on)
	w.on = slices.Compact(w.on)
	return w
}

// Covers reports whether a business-day count from a to b (in either order) stays in the years the data package
// covers; without one every day is covered (contract/openapi.yaml 0.12.0, problem range).
func (w WorkingDays) Covers(a, b int) bool {
	return !w.covered || min(a, b) >= w.first && max(a, b) <= w.last
}

func countIn(sorted []int, a, b int) int {
	return sort.SearchInts(sorted, b+1) - sort.SearchInts(sorted, a)
}

func (w WorkingDays) count(a, b int) int {
	if a > b {
		return 0
	}
	n := (b - a + 1) / 7 * w.perWeek
	for d := a + (b-a+1)/7*7; d <= b; d++ {
		if !w.weekend[weekday(d)] {
			n++
		}
	}
	return n - countIn(w.off, a, b) + countIn(w.on, a, b)
}

func (w WorkingDays) add(day, n int) int {
	slack := (abs(n)+len(w.off))*7/w.perWeek + 7
	switch {
	case n > 0:
		return day + 1 + sort.Search(slack, func(i int) bool { return w.count(day+1, day+1+i) >= n })
	case n < 0:
		return day - 1 - sort.Search(slack, func(i int) bool { return w.count(day-1-i, day-1) >= -n })
	}
	return day + sort.Search(slack, func(i int) bool { return w.count(day, day+i) >= 1 })
}

func (w WorkingDays) between(start, end int) int {
	if start <= end {
		return w.count(start+1, end)
	}
	return -w.count(end, start-1)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
