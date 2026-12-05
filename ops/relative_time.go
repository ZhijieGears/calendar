package ops

import (
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/calendar/gen"
)

type span struct {
	start, end       int
	startSec, endSec int
	exact            *time.Time
	closing          bool
}

func days(a, b int) span { return span{start: a, end: b, startSec: -1, endSec: -1} }

func (s span) moment() bool { return s.startSec >= 0 }

type RelativeContext struct {
	lang      gen.RelativeTimeRequestLanguage
	zone      timeValue
	ref       time.Time
	refDay    int
	refSec    int
	weekStart int
	problem   gen.ValueProblem
}

func NewRelativeContext(req *gen.RelativeTimeRequest, zones *TimeZones) RelativeContext {
	c := RelativeContext{lang: req.Language, weekStart: 1}
	if ws, ok := req.WeekStart.Get(); ok {
		c.weekStart = weekdays.get()[ws]
	}
	loc, ok := zones.Location(req.TimeZone)
	if !ok {
		c.problem = ProblemZone
		return c
	}
	c.zone = timeValue{kindZoned, loc}
	ref, err := time.ParseInLocation("2006-01-02T15:04:05", req.Reference, time.UTC)
	if err != nil {
		c.problem = ProblemDate
		return c
	}
	c.ref = ref
	c.refDay = dayOf(ref)
	c.refSec = ref.Hour()*3600 + ref.Minute()*60 + ref.Second()
	return c
}

func (c RelativeContext) wall(day, sec int) time.Time {
	y, m, d := civilFromDays(day)
	return time.Date(y, time.Month(m), d, 0, 0, sec, 0, time.UTC)
}

func (c RelativeContext) refMoment() span {
	return span{start: c.refDay, end: c.refDay, startSec: c.refSec, endSec: c.refSec}
}

func (c RelativeContext) afterDuration(d time.Duration) span {
	t := c.zone.instant(c.ref).Add(d)
	w := wallClock(t, c.zone.loc)
	day, sec := dayOf(w), w.Hour()*3600+w.Minute()*60+w.Second()
	return span{start: day, end: day, startSec: sec, endSec: sec, exact: &t}
}

func (c RelativeContext) format(day, sec int, exact *time.Time) string {
	if sec < 0 {
		return dateText(day)
	}
	if exact != nil {
		return exact.In(c.zone.loc).Format(time.RFC3339)
	}
	return c.zone.instant(c.wall(day, sec)).Format(time.RFC3339)
}

func (c RelativeContext) weekOf(day, offset int) int {
	return day - mod(weekday(day)-c.weekStart, 7) + 7*offset
}

func monthOf(day, offset int) (int, int) {
	y, m, _ := civilFromDays(day)
	first := addMonths(monthStart(y, m), offset, false)
	y, m, _ = civilFromDays(first)
	return first, first + daysInGregorianMonth(y, m) - 1
}

func quarterOf(day, offset int) (int, int) {
	y, m, _ := civilFromDays(day)
	first := addMonths(monthStart(y, (m-1)/3*3+1), 3*offset, false)
	last := addMonths(first, 3, false) - 1
	return first, last
}

func yearOf(day, offset int) (int, int) {
	y, _, _ := civilFromDays(day)
	return daysFromCivil(y+offset, 1, 1), daysFromCivil(y+offset, 12, 31)
}

type unit int

const (
	unitDay unit = iota
	unitWeek
	unitMonth
	unitYear
	unitHour
	unitMinute
)

func (c RelativeContext) amount(n int, u unit) span {
	switch u {
	case unitDay:
		return days(c.refDay+n, c.refDay+n)
	case unitWeek:
		return days(c.refDay+7*n, c.refDay+7*n)
	case unitMonth:
		d := addMonths(c.refDay, n, false)
		return days(d, d)
	case unitYear:
		d := addMonths(c.refDay, 12*n, false)
		return days(d, d)
	case unitHour:
		return c.afterDuration(time.Duration(n) * time.Hour)
	case unitMinute:
	}
	return c.afterDuration(time.Duration(n) * time.Minute)
}

func monthPart(first, last int, part int) span {
	switch part {
	case 0:
		return days(first, first+9)
	case 1:
		return days(first+10, first+19)
	}
	out := days(first+20, last)
	out.closing = true
	return out
}

func yearEnd(last int) span {
	out := days(last-30, last)
	out.closing = true
	return out
}

func (c RelativeContext) weekend(offset int) span {
	start := c.weekOf(c.refDay, offset)
	var out []int
	for d := start; d < start+7; d++ {
		if wd := weekday(d); wd == 0 || wd == 6 {
			out = append(out, d)
		}
	}
	return days(out[0], out[len(out)-1])
}

func (c RelativeContext) weekdayIn(wd, offset int) span {
	start := c.weekOf(c.refDay, offset)
	d := start + mod(wd-c.weekStart, 7)
	return days(d, d)
}

func (c RelativeContext) weekdayNext(wd int, strict bool) span {
	d := c.refDay + mod(wd-weekday(c.refDay), 7)
	if strict && d == c.refDay {
		d += 7
	}
	return days(d, d)
}

func (c RelativeContext) weekdayLast(wd int) span {
	d := c.refDay - mod(weekday(c.refDay)-wd, 7)
	if d == c.refDay {
		d -= 7
	}
	return days(d, d)
}

func (c RelativeContext) withTime(day span, h, m int) (span, bool) {
	if day.moment() || day.start != day.end || h < 0 || h > 24 || m < 0 || m > 59 || h == 24 && m > 0 {
		return span{}, false
	}
	d, sec := day.start, h*3600+m*60
	if h == 24 {
		d, sec = d+1, 0
	}
	return span{start: d, end: d, startSec: sec, endSec: sec}, true
}

func (c RelativeContext) deadline(x span, included bool) (span, bool) {
	if x.moment() {
		end, endSec := x.start, x.startSec
		if included {
			end, endSec = x.end, x.endSec
		} else if endSec--; endSec < 0 {
			end, endSec = end-1, 86399
		}
		out := span{start: c.refDay, end: end, startSec: c.refSec, endSec: endSec}
		return out, end > c.refDay || end == c.refDay && endSec >= c.refSec
	}
	end := x.start - 1
	if included || x.closing {
		end = x.end
	}
	return days(c.refDay, end), end >= c.refDay
}

func asciiSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\f' || r == '\r' }

func (c RelativeContext) normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimRight(s, ".,;!?。，！？")
	if c.lang == gen.RelativeTimeRequestLanguageZh {
		return strings.Join(strings.FieldsFunc(s, asciiSpace), "")
	}
	if c.lang == gen.RelativeTimeRequestLanguageEs && !isASCII(s) {
		var b strings.Builder
		for _, r := range norm.NFD.String(s) {
			if r < 0x300 || r > 0x36f {
				b.WriteRune(r)
			}
		}
		s = b.String()
	}
	return strings.Join(strings.FieldsFunc(s, asciiSpace), " ")
}

var grammars = once[map[gen.RelativeTimeRequestLanguage]grammar]{build: func() map[gen.RelativeTimeRequestLanguage]grammar {
	return map[gen.RelativeTimeRequestLanguage]grammar{
		gen.RelativeTimeRequestLanguageZh: zhGrammar,
		gen.RelativeTimeRequestLanguageEs: esGrammar,
		gen.RelativeTimeRequestLanguageEn: enGrammar,
	}
}}

func ResolveRelativeTime(c RelativeContext, v string) gen.RelativeTimeResult {
	r := gen.RelativeTimeResult{Value: v, Problems: []gen.ValueProblem{}}
	if c.problem != "" {
		r.Problems = append(r.Problems, c.problem)
		return r
	}
	s := c.normalize(v)
	if s == "" {
		r.Problems = append(r.Problems, ProblemEmpty)
		return r
	}
	g := grammars.get()[c.lang]
	out, ok := g.parse(c, s)
	if !ok {
		r.Problems = append(r.Problems, ProblemPhrase)
		return r
	}
	if !inRange(out.start) || !inRange(out.end) {
		r.Problems = append(r.Problems, ProblemRange)
		return r
	}
	r.Valid = true
	r.Precision = gen.NewOptRelativeTimeResultPrecision(gen.RelativeTimeResultPrecisionDay)
	if out.moment() {
		r.Precision = gen.NewOptRelativeTimeResultPrecision(gen.RelativeTimeResultPrecisionSecond)
	}
	r.Start = gen.NewOptString(c.format(out.start, out.startSec, out.exact))
	r.End = gen.NewOptString(c.format(out.end, out.endSec, out.exact))
	return r
}
