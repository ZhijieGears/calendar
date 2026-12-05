package ops

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// The recurrence rule of RFC 5545 section 3.3.10, expanded on wall clocks: an occurrence is the seconds since
// 1970-01-01T00:00:00 of its wall clock, the zone applied when it is written out (timeValue.format).

type frequency int

const (
	secondly frequency = iota
	minutely
	hourly
	daily
	weekly
	monthly
	yearly
)

type nthWeekday struct{ n, weekday int }

type rrule struct {
	freq                frequency
	interval, count     int
	until               int64
	hasUntil            bool
	hours, minutes      []int
	seconds             []int
	weekdays            []int
	nthWeekdays         []nthWeekday
	monthDays, yearDays []int
	weekNos, months     []int
	setPos              []int
	wkst                int
	times               []int
}

// maxInterval is above every span the dates 0001–9999 hold in any unit (3.2e11 s), so a larger INTERVAL steps
// past the range just as it would.
const maxInterval = 1 << 40

func ruleWeekday(s string) (int, bool) {
	i := strings.Index("MOTUWETHFRSASU", s)
	if len(s) != 2 || i < 0 || i%2 != 0 {
		return 0, false
	}
	return i / 2, true
}

func ruleFrequency(s string) (frequency, bool) {
	switch s {
	case "SECONDLY":
		return secondly, true
	case "MINUTELY":
		return minutely, true
	case "HOURLY":
		return hourly, true
	case "DAILY":
		return daily, true
	case "WEEKLY":
		return weekly, true
	case "MONTHLY":
		return monthly, true
	case "YEARLY":
		return yearly, true
	}
	return 0, false
}

// ruleInts reads a comma-separated list of integers in lo..hi, or also in -hi..-lo when signed (RFC 5545 section
// 3.3.10), sorted without repeats.
func ruleInts(v string, lo, hi int, signed bool) ([]int, bool) {
	var out []int
	for _, s := range strings.Split(v, ",") {
		n, err := strconv.Atoi(s)
		if err != nil || (n < lo || n > hi) && (!signed || n > -lo || n < -hi) {
			return nil, false
		}
		out = append(out, n)
	}
	slices.Sort(out)
	return slices.Compact(out), true
}

func ruleUntil(v string, zone *time.Location) (int64, bool) {
	var t time.Time
	var err error
	switch len(v) {
	case 8:
		t, err = time.ParseInLocation("20060102", v, time.UTC)
	case 15:
		t, err = time.ParseInLocation("20060102T150405", v, time.UTC)
	case 16:
		t, err = time.ParseInLocation("20060102T150405Z", v, time.UTC)
		if err == nil && zone != nil {
			t = wallClock(t, zone)
		}
	default:
		return 0, false
	}
	return t.Unix(), err == nil
}

// parseRule reads the value of an RRULE: the rule parts of RFC 5545 section 3.3.10 once each, in any order and
// case, and rejects the combinations it says MUST NOT occur. start is DTSTART; zone is its zone when it has one, to
// move a UTC UNTIL to its wall clock there.
func parseRule(value string, start int64, zone *time.Location) (*rrule, bool) {
	r := &rrule{interval: 1, freq: -1}
	seen := map[string]bool{}
	ok := true
	for _, part := range strings.Split(strings.ToUpper(value), ";") {
		k, v, found := strings.Cut(part, "=")
		if !found || v == "" || seen[k] {
			return nil, false
		}
		seen[k] = true
		switch k {
		case "FREQ":
			r.freq, ok = ruleFrequency(v)
		case "INTERVAL", "COUNT":
			n, err := strconv.Atoi(v)
			ok = err == nil && n >= 1
			n = min(n, maxInterval)
			if k == "COUNT" {
				r.count = n
			} else {
				r.interval = n
			}
		case "UNTIL":
			r.until, ok = ruleUntil(v, zone)
			r.hasUntil = true
		case "BYSECOND":
			r.seconds, ok = ruleInts(v, 0, 59, false)
		case "BYMINUTE":
			r.minutes, ok = ruleInts(v, 0, 59, false)
		case "BYHOUR":
			r.hours, ok = ruleInts(v, 0, 23, false)
		case "BYDAY":
			for _, s := range strings.Split(v, ",") {
				if len(s) < 2 {
					return nil, false
				}
				wd, okd := ruleWeekday(s[len(s)-2:])
				if !okd {
					return nil, false
				}
				if s = s[:len(s)-2]; s == "" {
					r.weekdays = append(r.weekdays, wd)
					continue
				}
				n, err := strconv.Atoi(s)
				if err != nil || n == 0 || n > 53 || n < -53 {
					return nil, false
				}
				r.nthWeekdays = append(r.nthWeekdays, nthWeekday{n, wd})
			}
			slices.Sort(r.weekdays)
			r.weekdays = slices.Compact(r.weekdays)
		case "BYMONTHDAY":
			r.monthDays, ok = ruleInts(v, 1, 31, true)
		case "BYYEARDAY":
			r.yearDays, ok = ruleInts(v, 1, 366, true)
		case "BYWEEKNO":
			r.weekNos, ok = ruleInts(v, 1, 53, true)
		case "BYMONTH":
			r.months, ok = ruleInts(v, 1, 12, false)
		case "BYSETPOS":
			r.setPos, ok = ruleInts(v, 1, 366, true)
		case "WKST":
			r.wkst, ok = ruleWeekday(v)
		default:
			return nil, false
		}
		if !ok {
			return nil, false
		}
	}
	// RFC 5545 section 3.3.10: FREQ is required; COUNT and UNTIL MUST NOT both occur; BYWEEKNO only with YEARLY;
	// BYYEARDAY not with DAILY, WEEKLY or MONTHLY; BYMONTHDAY not with WEEKLY; a numbered BYDAY only with MONTHLY
	// or YEARLY, and not with YEARLY and BYWEEKNO; BYSETPOS only with another BYxxx part.
	f := r.freq
	byOther := len(r.seconds)+len(r.minutes)+len(r.hours)+len(r.weekdays)+len(r.nthWeekdays)+len(r.monthDays)+
		len(r.yearDays)+len(r.weekNos)+len(r.months) > 0
	if f < 0 || r.count > 0 && r.hasUntil || len(r.weekNos) > 0 && f != yearly ||
		len(r.yearDays) > 0 && (f == daily || f == weekly || f == monthly) || len(r.monthDays) > 0 && f == weekly ||
		len(r.nthWeekdays) > 0 && (f < monthly || f == yearly && len(r.weekNos) > 0) || len(r.setPos) > 0 && !byOther {
		return nil, false
	}
	r.defaults(start)
	return r, true
}

// defaults fills the parts DTSTART implies (RFC 5545 section 3.3.10: "Information, not contained in the rule,
// necessary to determine the various recurrence instance start time and dates are derived from the Start Time
// ("DTSTART") component attribute"), as python-dateutil 4.0.0 does.
func (r *rrule) defaults(start int64) {
	day := floorDiv(int(start), 86400)
	sod := int(start) - day*86400
	_, m, d := civilFromDays(day)
	if len(r.weekNos)+len(r.yearDays)+len(r.monthDays)+len(r.weekdays)+len(r.nthWeekdays) == 0 {
		switch r.freq {
		case yearly:
			if len(r.months) == 0 {
				r.months = []int{m}
			}
			r.monthDays = []int{d}
		case monthly:
			r.monthDays = []int{d}
		case weekly:
			r.weekdays = []int{mod(day+3, 7)}
		case daily, hourly, minutely, secondly:
		}
	}
	if len(r.hours) == 0 && r.freq > hourly {
		r.hours = []int{sod / 3600}
	}
	if len(r.minutes) == 0 && r.freq > minutely {
		r.minutes = []int{sod / 60 % 60}
	}
	if len(r.seconds) == 0 && r.freq > secondly {
		r.seconds = []int{sod % 60}
	}
	if r.freq >= daily {
		for _, h := range r.hours {
			for _, mi := range r.minutes {
				for _, s := range r.seconds {
					r.times = append(r.times, h*3600+mi*60+s)
				}
			}
		}
	}
}

func has(list []int, v int) bool { return slices.Contains(list, v) }

// weekNoMatches reports whether a day (index i from 0 in a year of n days whose 1 January is weekday jan1, Monday
// 0) is in a week BYWEEKNO names: week 1 is the first week from WKST with at least four days of the year (RFC 5545
// section 3.3.10); a day before it is in the last week of the year before, a day after the last week in week 1
// of the year after.
func (r *rrule) weekNoMatches(y, i, n, jan1 int) bool {
	weeks := func(n, jan1 int) (first, count int) {
		first = mod(r.wkst-jan1, 7)
		if first >= 4 {
			first -= 7
		}
		return first, (n - first + 3) / 7
	}
	first, count := weeks(n, jan1)
	switch {
	case i < first:
		pn := 365
		if isLeapGregorian(y - 1) {
			pn = 366
		}
		_, last := weeks(pn, mod(jan1-pn, 7))
		return has(r.weekNos, last) || has(r.weekNos, -1)
	case (i-first)/7 >= count:
		next := 365
		if isLeapGregorian(y + 1) {
			next = 366
		}
		_, c := weeks(next, mod(jan1+n, 7))
		return has(r.weekNos, 1) || has(r.weekNos, -c)
	}
	w := (i-first)/7 + 1
	return has(r.weekNos, w) || has(r.weekNos, w-count-1)
}

// dayMatches applies the date parts to one day: BYMONTH, BYWEEKNO, BYYEARDAY, BYMONTHDAY and BYDAY, a numbered
// BYDAY counted in the month with MONTHLY or with YEARLY and BYMONTH, else in the year (RFC 5545 section 3.3.10).
func (r *rrule) dayMatches(day int) bool {
	y, m, d := civilFromDays(day)
	if len(r.months) > 0 && !has(r.months, m) {
		return false
	}
	wd := mod(day+3, 7)
	if len(r.weekdays) > 0 || len(r.nthWeekdays) > 0 {
		ok := has(r.weekdays, wd)
		if !ok && len(r.nthWeekdays) > 0 {
			var pos, neg int
			if r.freq == monthly || len(r.months) > 0 {
				ml := daysInGregorianMonth(y, m)
				pos, neg = (d-1)/7+1, -((ml-d)/7 + 1)
			} else {
				yd := day - daysFromCivil(y, 1, 1)
				yl := daysFromCivil(y+1, 1, 1) - daysFromCivil(y, 1, 1)
				pos, neg = yd/7+1, -((yl-1-yd)/7 + 1)
			}
			for _, x := range r.nthWeekdays {
				if x.weekday == wd && (x.n == pos || x.n == neg) {
					ok = true
				}
			}
		}
		if !ok {
			return false
		}
	}
	if len(r.monthDays) > 0 && !has(r.monthDays, d) && !has(r.monthDays, d-daysInGregorianMonth(y, m)-1) {
		return false
	}
	if len(r.yearDays) > 0 || len(r.weekNos) > 0 {
		jan1 := daysFromCivil(y, 1, 1)
		n := daysFromCivil(y+1, 1, 1) - jan1
		i := day - jan1
		if len(r.yearDays) > 0 && !has(r.yearDays, i+1) && !has(r.yearDays, i-n) {
			return false
		}
		if len(r.weekNos) > 0 && !r.weekNoMatches(y, i, n, mod(jan1+3, 7)) {
			return false
		}
	}
	return true
}

// ruleIter gives the occurrences of a rule from DTSTART on, one period of FREQ and INTERVAL at a time (RFC 5545
// section 3.3.10).
type ruleIter struct {
	r          *rrule
	start      int64
	k          int
	base       int
	baseSec    int64
	step       int64
	left       int
	done       bool
	buf, days  []int64
	pos        int
	quiet      int64
	lastOutput int64
	// startCounts: DTSTART is always the first occurrence and counts in COUNT, also when the rule does not give it
	// (RFC 5545 section 3.8.5.3), so the rule then gives one fewer.
	startCounts, started bool
}

// gregorianCycle is the 146097 days of 400 Gregorian years, after which the date parts repeat (ISO 8601-1 section
// 4.3.2.1, the Gregorian calendar).
const gregorianCycle = 146097

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func (r *rrule) iterator(start int64) *ruleIter {
	it := &ruleIter{r: r, start: start, left: r.count, lastOutput: start}
	day := floorDiv(int(start), 86400)
	y, m, _ := civilFromDays(day)
	switch r.freq {
	case yearly:
		it.base = y
	case monthly:
		it.base = y*12 + m - 1
	case weekly:
		it.base = day - mod(mod(day+3, 7)-r.wkst, 7)
	case daily:
		it.base = day
	case hourly, minutely, secondly:
		unit := int64(1)
		switch r.freq {
		case hourly:
			unit = 3600
		case minutely:
			unit = 60
		case secondly, daily, weekly, monthly, yearly:
		}
		it.baseSec = start - start%unit
		it.step = unit * int64(r.interval)
		if !it.timeReachable() {
			it.done = true
		}
	}
	if len(r.setPos) > 0 && !r.setPosReachable() {
		it.done = true
	}
	// The date and time parts of RFC 5545 section 3.3.10 repeat every gregorianCycle days; stepping by INTERVAL,
	// the periods do after INTERVAL such cycles (a sub-daily step s: s / gcd(s, cycle) cycles), so a longer span
	// without an occurrence has no more.
	cycle := int64(gregorianCycle) * 86400
	n := int64(r.interval)
	if it.step > 0 {
		n = it.step / gcd(it.step, cycle)
	}
	it.quiet = cycle * min(n, 1<<20)
	return it
}

// setPosReachable reports whether a BYSETPOS position (RFC 5545 section 3.3.10) falls within the most occurrences a
// period can have: its most days (366, 31, 7 or 1) times its times of day.
func (r *rrule) setPosReachable() bool {
	n := 1
	switch r.freq {
	case yearly:
		n = 366
	case monthly:
		n = 31
	case weekly:
		n = 7
	case daily, hourly, minutely, secondly:
	}
	switch r.freq {
	case hourly:
		n = len(r.minutes) * len(r.seconds)
	case minutely:
		n = len(r.seconds)
	case secondly:
	case daily, weekly, monthly, yearly:
		n *= len(r.times)
	}
	for _, p := range r.setPos {
		if p <= n && -p <= n {
			return true
		}
	}
	return false
}

// timeReachable reports whether a sub-daily rule reaches any time of day its BYHOUR, BYMINUTE and BYSECOND allow
// (RFC 5545 section 3.3.10): the periods start at the times of day congruent to the first one modulo
// gcd(step, 86400).
func (it *ruleIter) timeReachable() bool {
	r := it.r
	g := gcd(it.step, 86400)
	want := mod(int(it.baseSec), int(g))
	orAll := func(list []int, n int) []int {
		if len(list) > 0 {
			return list
		}
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out
	}
	hours, minutes, seconds := orAll(r.hours, 24), []int{0}, []int{0}
	if r.freq <= minutely {
		minutes = orAll(r.minutes, 60)
	}
	if r.freq == secondly {
		seconds = orAll(r.seconds, 60)
	}
	for _, h := range hours {
		for _, m := range minutes {
			for _, s := range seconds {
				if (h*3600+m*60+s)%int(g) == want {
					return true
				}
			}
		}
	}
	return false
}

func (it *ruleIter) next() (int64, bool) {
	for it.pos >= len(it.buf) {
		if it.done {
			return 0, false
		}
		it.fill()
	}
	t := it.buf[it.pos]
	it.pos++
	return t, true
}

// fill puts the occurrences of the next period in buf, as RFC 5545 section 3.3.10 expands and limits them: its days
// that pass the date parts, at its times of day, BYSETPOS taken from them, those before DTSTART left out, up to
// UNTIL or COUNT.
func (it *ruleIter) fill() {
	r := it.r
	it.buf, it.pos, it.days = it.buf[:0], 0, it.days[:0]
	var periodStart int64
	times := r.times
	addDays := func(from, to int) {
		for d := from; d < to; d++ {
			if r.dayMatches(d) {
				it.days = append(it.days, int64(d))
			}
		}
	}
	switch r.freq {
	case yearly:
		y := it.base + it.k*r.interval
		if y > 9999 {
			it.done = true
			return
		}
		from := daysFromCivil(y, 1, 1)
		periodStart = int64(from) * 86400
		addDays(from, daysFromCivil(y+1, 1, 1))
	case monthly:
		mm := it.base + it.k*r.interval
		y, m := floorDiv(mm, 12), mod(mm, 12)+1
		if y > 9999 {
			it.done = true
			return
		}
		from := daysFromCivil(y, m, 1)
		periodStart = int64(from) * 86400
		addDays(from, from+daysInGregorianMonth(y, m))
	case weekly, daily:
		n := 1
		if r.freq == weekly {
			n = 7
		}
		from := it.base + it.k*r.interval*n
		if from > maxDay {
			it.done = true
			return
		}
		periodStart = int64(from) * 86400
		addDays(from, from+n)
	case hourly, minutely, secondly:
		p := it.baseSec + int64(it.k)*it.step
		day := int64(floorDiv(int(p), 86400))
		if day > maxDay {
			it.done = true
			return
		}
		periodStart = p
		sod := int(p - day*86400)
		h, mi, s := sod/3600, sod/60%60, sod%60
		skip := int64(0)
		switch {
		case !r.dayMatches(int(day)):
			skip = (day + 1) * 86400
		case len(r.hours) > 0 && !has(r.hours, h):
			skip = day*86400 + int64(h+1)*3600
		case r.freq <= minutely && len(r.minutes) > 0 && !has(r.minutes, mi):
			skip = day*86400 + int64(h*3600+(mi+1)*60)
		case r.freq == secondly && len(r.seconds) > 0 && !has(r.seconds, s):
			skip = p + 1
		}
		if skip > 0 {
			it.k = int((skip - it.baseSec + it.step - 1) / it.step)
			it.checkQuiet(periodStart)
			return
		}
		it.days = append(it.days, day)
		times = nil
		switch r.freq {
		case hourly:
			for _, m := range r.minutes {
				for _, sec := range r.seconds {
					times = append(times, h*3600+m*60+sec)
				}
			}
		case minutely:
			for _, sec := range r.seconds {
				times = append(times, h*3600+mi*60+sec)
			}
		case secondly, daily, weekly, monthly, yearly:
			times = []int{sod}
		}
	}
	it.k++
	at := func(i int) int64 { return it.days[i/len(times)]*86400 + int64(times[i%len(times)]) }
	n := len(it.days) * len(times)
	var cands []int64
	if len(r.setPos) > 0 {
		for _, p := range r.setPos {
			i := p - 1
			if p < 0 {
				i = n + p
			}
			if i >= 0 && i < n {
				cands = append(cands, at(i))
			}
		}
		slices.Sort(cands)
		cands = slices.Compact(cands)
	} else {
		cands = make([]int64, n)
		for i := range cands {
			cands[i] = at(i)
		}
	}
	for _, t := range cands {
		if r.hasUntil && t > r.until {
			it.done = true
			break
		}
		if t < it.start {
			continue
		}
		if !it.started {
			it.started = true
			if it.startCounts && r.count > 0 && t != it.start {
				if it.left--; it.left == 0 {
					it.done = true
					break
				}
			}
		}
		it.buf = append(it.buf, t)
		if r.count > 0 {
			if it.left--; it.left == 0 {
				it.done = true
				break
			}
		}
	}
	if len(it.buf) > 0 {
		it.lastOutput = periodStart
	}
	it.checkQuiet(periodStart)
}

func (it *ruleIter) checkQuiet(periodStart int64) {
	if periodStart-it.lastOutput > it.quiet {
		it.done = true
	}
}
