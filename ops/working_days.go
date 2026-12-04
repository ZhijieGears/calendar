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
}

var weekdays = map[gen.Weekday]int{
	gen.WeekdaySunday: 0, gen.WeekdayMonday: 1, gen.WeekdayTuesday: 2, gen.WeekdayWednesday: 3,
	gen.WeekdayThursday: 4, gen.WeekdayFriday: 5, gen.WeekdaySaturday: 6,
}

func weekday(day int) int { return mod(day+4, 7) }

func dayOf(t time.Time) int { return daysFromCivil(t.Year(), int(t.Month()), t.Day()) }

func NewWorkingDays(o gen.OptWorkingDays) WorkingDays {
	var w WorkingDays
	weekend := []gen.Weekday{gen.WeekdaySaturday, gen.WeekdaySunday}
	if o.Set && o.Value.Weekend != nil {
		weekend = o.Value.Weekend
	}
	for _, d := range weekend {
		w.weekend[weekdays[d]] = true
	}
	for _, off := range w.weekend {
		if !off {
			w.perWeek++
		}
	}
	holidays := make([]int, len(o.Value.Holidays))
	for i, t := range o.Value.Holidays {
		holidays[i] = dayOf(t)
	}
	slices.Sort(holidays)
	holidays = slices.Compact(holidays)
	for _, d := range holidays {
		if !w.weekend[weekday(d)] {
			w.off = append(w.off, d)
		}
	}
	for _, t := range o.Value.WorkingDays {
		if d := dayOf(t); w.weekend[weekday(d)] && countIn(holidays, d, d) == 0 {
			w.on = append(w.on, d)
		}
	}
	slices.Sort(w.on)
	w.on = slices.Compact(w.on)
	return w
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
