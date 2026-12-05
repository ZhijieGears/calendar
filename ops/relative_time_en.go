package ops

import (
	"strings"
)

var (
	enWords = once[map[string]int]{build: func() map[string]int {
		return map[string]int{
			"zero": 0, "a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7,
			"eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
			"sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19,
		}
	}}
	enTens = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90}
	}}
)

func enNumber(s string) (int, bool) {
	return wordNumber(s, enWords.get(), enTens.get(), []string{"-", " "})
}

const (
	enNum     = `([0-9]+|[a-z]+(?:[- ][a-z]+)?)`
	enUnit    = `(days?|weeks?|months?|years?|hours?|minutes?|mins?)`
	enDayName = `(monday|tuesday|wednesday|thursday|friday|saturday|sunday)`
)

var (
	enUnits = once[map[string]unit]{build: func() map[string]unit {
		return map[string]unit{"day": unitDay, "week": unitWeek, "month": unitMonth, "year": unitYear, "hour": unitHour, "minute": unitMinute, "min": unitMinute}
	}}
	enAfter = []*lazyRegexp{
		{expr: `^(?:in|after) ` + enNum + ` ` + enUnit + `$`, needs: []string{"in ", "after "}},
		{expr: `^` + enNum + ` ` + enUnit + ` (?:later|from now)$`, needs: []string{"later", "from now"}},
	}
	enAgo      = &lazyRegexp{expr: `^` + enNum + ` ` + enUnit + ` ago$`, needs: []string{" ago"}}
	enHalfHour = &lazyRegexp{expr: `^in half an hour$`, needs: []string{"half an hour"}}
	enDays     = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"today": 0, "tomorrow": 1, "the day after tomorrow": 2, "yesterday": -1, "the day before yesterday": -2}
	}}
	enWeekdays = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"sunday": 0, "monday": 1, "tuesday": 2, "wednesday": 3, "thursday": 4, "friday": 5, "saturday": 6}
	}}
	enWeekdayRe = &lazyRegexp{expr: `^(?:on )?(this |next |last )?` + enDayName + `$`, needs: []string{"day"}}
	enPeriodRe  = &lazyRegexp{expr: `^(?:the )?(this|next|last)? ?(week|month|quarter|year|weekend)$`, needs: []string{"week", "month", "quarter", "year"}}
	enPartRe    = &lazyRegexp{expr: `^(?:at )?(?:the )?(beginning|start|middle|end) of (?:the )?(this |next |last )?(month|year)$`, needs: []string{" of "}}
	enTimeRe    = &lazyRegexp{expr: `^(?:at )?` + enNum + `(?::([0-9]{2}))?(?: ?(am|pm|a\.m\.|p\.m\.)| o'clock)?(?: (in the morning|in the afternoon|in the evening|at night|tonight))?$`}
	enShorthand = once[map[string]string]{build: func() map[string]string { return map[string]string{"tonight": "today at 8 pm"} }}
)

func enAmount(c RelativeContext, s string) (span, bool) {
	if enHalfHour.MatchString(s) {
		return c.amount(30, unitMinute), true
	}
	sign, m := 1, []string(nil)
	for _, re := range enAfter {
		if m = re.FindStringSubmatch(s); m != nil {
			break
		}
	}
	if m == nil {
		if m = enAgo.FindStringSubmatch(s); m == nil {
			return span{}, false
		}
		sign = -1
	}
	n, ok := enNumber(m[1])
	u, known := enUnits.get()[strings.TrimSuffix(m[2], "s")]
	if !ok || !known {
		return span{}, false
	}
	return c.amount(sign*n, u), true
}

func enOffset(word string) int {
	switch strings.TrimSpace(word) {
	case "next":
		return 1
	case "last":
		return -1
	}
	return 0
}

func enDay(c RelativeContext, s string) (span, bool) {
	if n, ok := enDays.get()[s]; ok {
		return days(c.refDay+n, c.refDay+n), true
	}
	if m := enWeekdayRe.FindStringSubmatch(s); m != nil {
		wd := enWeekdays.get()[m[2]]
		switch strings.TrimSpace(m[1]) {
		case "":
			return c.weekdayNext(wd, false), true
		case "this":
			return c.weekdayIn(wd, 0), true
		}
		return c.weekdayIn(wd, enOffset(m[1])), true
	}
	if m := enPeriodRe.FindStringSubmatch(s); m != nil && (m[1] != "" || m[2] == "weekend") {
		return c.period(m[2], enOffset(m[1])), true
	}
	if m := enPartRe.FindStringSubmatch(s); m != nil {
		part := map[string]int{"beginning": 0, "start": 0, "middle": 1, "end": 2}[m[1]]
		if m[3] == "month" {
			first, last := monthOf(c.refDay, enOffset(m[2]))
			return monthPart(first, last, part), true
		}
		first, last := yearOf(c.refDay, enOffset(m[2]))
		switch part {
		case 0:
			return days(first, first+30), true
		case 2:
			return yearEnd(last), true
		}
	}
	return span{}, false
}

func enTime(s string) (int, int, bool) {
	switch s {
	case "noon", "at noon", "midday", "at midday":
		return 12, 0, true
	case "midnight", "at midnight":
		return 24, 0, true
	}
	m := enTimeRe.FindStringSubmatch(s)
	if m == nil || !strings.HasPrefix(s, "at ") && m[2] == "" && m[3] == "" && m[4] == "" && !strings.Contains(s, "o'clock") {
		return 0, 0, false
	}
	h, ok := enNumber(m[1])
	twelve := m[3] != "" || m[4] != "" || strings.Contains(s, "o'clock")
	if !ok || h > 24 || twelve && (h > 12 || h == 0) {
		return 0, 0, false
	}
	mi := 0
	if m[2] != "" {
		mi, _ = digits(m[2])
	}
	pm := strings.HasPrefix(m[3], "p") || m[4] == "in the afternoon" || m[4] == "in the evening" || m[4] == "at night" && h >= 6
	switch {
	case pm && h < 12:
		h += 12
	case strings.HasPrefix(m[3], "a") && h == 12:
		h = 0
	case m[4] == "at night" && h == 12:
		h = 24
	}
	return h, mi, true
}

func enPoint(c RelativeContext, s string) (span, bool) {
	if full, ok := enShorthand.get()[s]; ok {
		s = full
	}
	if d, ok := enDay(c, s); ok {
		return d, true
	}
	if h, mi, ok := enTime(s); ok {
		return c.withTime(days(c.refDay, c.refDay), h, mi)
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			continue
		}
		if day, ok := enDay(c, s[:i]); ok {
			if h, mi, ok := enTime(s[i+1:]); ok {
				return c.withTime(day, h, mi)
			}
		}
		if h, mi, ok := enTime(s[:i]); ok {
			if day, ok := enDay(c, s[i+1:]); ok {
				return c.withTime(day, h, mi)
			}
		}
	}
	return span{}, false
}

var enGrammar = grammar(func(c RelativeContext, s string) (span, bool) {
	if out, ok := enAmount(c, s); ok {
		return out, true
	}
	for _, p := range []struct {
		prefix   string
		included bool
	}{{"before ", false}, {"by ", true}} {
		if inner, ok := strings.CutPrefix(s, p.prefix); ok {
			if x, ok := enPoint(c, inner); ok {
				return c.deadline(x, p.included)
			}
		}
	}
	return enPoint(c, s)
})
