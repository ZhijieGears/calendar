package ops

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/ZhijieGears/calendar/gen"
)

func referenceWorking(day int, weekend map[int]bool, holidays, working map[int]bool) bool {
	if holidays[day] {
		return false
	}
	return !weekend[weekday(day)] || working[day]
}

func referenceAdd(day, n int, isWorking func(int) bool) int {
	if n == 0 {
		for !isWorking(day) {
			day++
		}
		return day
	}
	step := 1
	if n < 0 {
		step, n = -1, -n
	}
	for n > 0 {
		day += step
		if isWorking(day) {
			n--
		}
	}
	return day
}

func TestBusinessDaysAgainstDayByDay(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	all := []gen.Weekday{
		gen.WeekdayMonday, gen.WeekdayTuesday, gen.WeekdayWednesday, gen.WeekdayThursday,
		gen.WeekdayFriday, gen.WeekdaySaturday, gen.WeekdaySunday,
	}
	base := daysFromCivil(2026, 1, 1)
	for round := range 200 {
		var w gen.WorkingDays
		weekend := map[int]bool{}
		w.Weekend = []gen.Weekday{}
		for _, d := range all[:rng.IntN(7)] {
			w.Weekend = append(w.Weekend, d)
			weekend[weekdays.get()[d]] = true
		}
		holidays, working := map[int]bool{}, map[int]bool{}
		for range rng.IntN(40) {
			d := base + rng.IntN(400)
			holidays[d] = true
			w.Holidays = append(w.Holidays, toTime(d))
		}
		for range rng.IntN(10) {
			d := base + rng.IntN(400)
			working[d] = true
			w.WorkingDays = append(w.WorkingDays, toTime(d))
		}
		isWorking := func(d int) bool { return referenceWorking(d, weekend, holidays, working) }
		cal := NewWorkingDays(gen.NewOptWorkingDays(w), nil)
		for range 50 {
			day, n := base+rng.IntN(400), rng.IntN(121)-60
			req := gen.AddRequest{Unit: gen.AddRequestUnitBusinessDay, Amount: n}
			got := AddToDate(&req, cal, toTime(day).Format(time.DateOnly))
			want := referenceAdd(day, n, isWorking)
			if got.Date.Value != toTime(want) {
				t.Fatalf("round %d: %s + %d business days = %s, want %s", round, toTime(day).Format(time.DateOnly), n,
					got.Date.Value.Format(time.DateOnly), toTime(want).Format(time.DateOnly))
			}
			if n != 0 {
				back := CountBetween(gen.BetweenRequestUnitBusinessDay, cal, gen.DateRange{
					Start: toTime(day).Format(time.DateOnly), End: toTime(want).Format(time.DateOnly),
				})
				if back.Count.Value != n {
					t.Fatalf("round %d: business days from %s to %s = %d, want %d", round,
						toTime(day).Format(time.DateOnly), toTime(want).Format(time.DateOnly), back.Count.Value, n)
				}
			}
		}
	}
}
