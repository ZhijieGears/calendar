package ops

import (
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/calendar/gen"
)

type timeKind int

const (
	kindDate timeKind = iota
	kindFloating
	kindUTC
	kindZoned
)

type timeValue struct {
	kind timeKind
	loc  *time.Location
}

func (k timeValue) format(t time.Time) string {
	switch k.kind {
	case kindDate:
		return t.Format(time.DateOnly)
	case kindFloating:
		return t.Format("2006-01-02T15:04:05")
	case kindUTC:
		return t.Format("2006-01-02T15:04:05Z")
	case kindZoned:
		return k.instant(t).Format(time.RFC3339)
	}
	return ""
}

// instant follows RFC 5545 section 3.3.5: a wall clock in a gap is read with the UTC offset before the gap, and one
// that occurs twice is the first of the two. Go 1.27 time.Date gives the later one in an overlap.
func (k timeValue) instant(wall time.Time) time.Time {
	t := time.Date(wall.Year(), wall.Month(), wall.Day(), wall.Hour(), wall.Minute(), wall.Second(), 0, k.loc)
	_, now := t.Zone()
	_, before := t.Add(-24 * time.Hour).Zone()
	if before > now {
		if e := t.Add(-time.Duration(before-now) * time.Second); e.Format(time.DateTime) == t.Format(time.DateTime) {
			return e
		}
	}
	return t
}

func wallClock(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
}

// parseTimes reads the DATE and DATE-TIME values of a property (RFC 5545 sections 3.3.4 and 3.3.5) as wall
// clocks; def is the kind of DTSTART, used for values without TZID, and a UTC value or a value in another zone of a
// zoned set is moved to its wall clock in the zone of DTSTART.
func parseTimes(p property, def timeValue, zones *TimeZones) ([]time.Time, timeValue, gen.ValueProblem) {
	kind := def
	if tz, ok := p.param("TZID"); ok {
		loc, ok := zones.Location(tz)
		if !ok {
			return nil, kind, ProblemZone
		}
		kind = timeValue{kindZoned, loc}
	}
	if v, _ := p.param("VALUE"); v != "" && v != "DATE" && v != "DATE-TIME" {
		return nil, kind, ProblemRule
	}
	var out []time.Time
	for _, s := range strings.Split(p.value, ",") {
		k := kind
		var t time.Time
		var err error
		switch {
		case len(s) == 8:
			k = timeValue{kindDate, time.UTC}
			t, err = time.ParseInLocation("20060102", s, time.UTC)
		case len(s) == 16 && s[15] == 'Z':
			t, err = time.ParseInLocation("20060102T150405Z", s, time.UTC)
			if def.kind == kindZoned {
				t = wallClock(t, def.loc)
			} else {
				k = timeValue{kindUTC, time.UTC}
			}
		case len(s) == 15:
			if k.kind == kindDate || k.kind == kindUTC {
				k = timeValue{kindFloating, time.UTC}
			}
			t, err = time.ParseInLocation("20060102T150405", s, time.UTC)
			if def.kind == kindZoned && k.loc != def.loc {
				t = wallClock(k.instant(t), def.loc)
			}
		default:
			return nil, kind, ProblemRule
		}
		if err != nil {
			return nil, kind, ProblemRule
		}
		if len(out) == 0 {
			kind = k
		}
		out = append(out, t)
	}
	return out, kind, ""
}

func parseBound(s string) (time.Time, bool) {
	if t, err := time.ParseInLocation(time.DateOnly, s, time.UTC); err == nil {
		return t, true
	}
	t, err := time.ParseInLocation("2006-01-02T15:04:05", s, time.UTC)
	return t, err == nil
}

// recurrence is a recurrence set (RFC 5545 section 3.8.5.3): DTSTART, the occurrences of its RRULE and its RDATEs,
// less its EXDATEs, in order and once each.
type recurrence struct {
	rule  *ruleIter
	dates []int64
	ex    []int64
}

func recurrenceSet(text string, zones *TimeZones) (*recurrence, timeValue, gen.ValueProblem) {
	var props []property
	for _, l := range unfold(text) {
		if strings.TrimSpace(l) == "" {
			continue
		}
		p, ok := parseProperty(l, nil)
		if !ok {
			return nil, timeValue{}, ProblemRule
		}
		props = append(props, p)
	}
	var start []time.Time
	var kind timeValue
	for _, p := range props {
		if p.name == "DTSTART" {
			if start != nil {
				return nil, kind, ProblemRule
			}
			var problem gen.ValueProblem
			start, kind, problem = parseTimes(p, timeValue{kindFloating, time.UTC}, zones)
			if problem != "" {
				return nil, kind, problem
			}
		}
	}
	if len(start) != 1 {
		return nil, kind, ProblemRule
	}
	first := start[0].Unix()
	set := &recurrence{dates: []int64{first}}
	var zone *time.Location
	if kind.kind == kindZoned {
		zone = kind.loc
	}
	for _, p := range props {
		switch p.name {
		case "DTSTART":
		case "RRULE":
			r, ok := parseRule(p.value, first, zone)
			if !ok || set.rule != nil {
				return nil, kind, ProblemRule
			}
			set.rule = r.iterator(first)
			set.rule.startCounts = true
		case "RDATE", "EXDATE":
			ts, _, problem := parseTimes(p, kind, zones)
			if problem != "" {
				return nil, kind, problem
			}
			for _, t := range ts {
				if p.name == "RDATE" {
					set.dates = append(set.dates, t.Unix())
				} else {
					set.ex = append(set.ex, t.Unix())
				}
			}
		default:
			return nil, kind, ProblemRule
		}
	}
	slices.Sort(set.dates)
	set.dates = slices.Compact(set.dates)
	slices.Sort(set.ex)
	return set, kind, ""
}

// next gives the occurrences in order, each once, the EXDATEs left out (RFC 5545 section 3.8.5.3).
func (s *recurrence) next() (time.Time, bool) {
	for {
		var t int64
		r, rok := int64(0), false
		if s.rule != nil {
			if s.rule.pos >= len(s.rule.buf) && !s.rule.done {
				s.rule.fill()
				continue
			}
			if s.rule.pos < len(s.rule.buf) {
				r, rok = s.rule.buf[s.rule.pos], true
			}
		}
		switch {
		case rok && (len(s.dates) == 0 || r <= s.dates[0]):
			t = r
			s.rule.pos++
			if len(s.dates) > 0 && s.dates[0] == r {
				s.dates = s.dates[1:]
			}
		case len(s.dates) > 0:
			t, s.dates = s.dates[0], s.dates[1:]
		default:
			return time.Time{}, false
		}
		if _, found := slices.BinarySearch(s.ex, t); !found {
			return time.Unix(t, 0).UTC(), true
		}
	}
}

func ExpandRecurrence(zones *TimeZones, v gen.Recurrence) gen.RecurrenceResult {
	r := gen.RecurrenceResult{Value: v, Problems: []gen.ValueProblem{}}
	if strings.TrimSpace(v.Recurrence) == "" {
		r.Problems = append(r.Problems, ProblemEmpty)
		return r
	}
	set, kind, p := recurrenceSet(v.Recurrence, zones)
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	var from, to time.Time
	for _, b := range []struct {
		s string
		t *time.Time
	}{{v.From.Value, &from}, {v.To.Value, &to}} {
		if b.s == "" {
			continue
		}
		t, ok := parseBound(b.s)
		if !ok {
			r.Problems = append(r.Problems, ProblemDate)
			return r
		}
		*b.t = t
	}
	limit := v.Limit.Or(100)
	r.Occurrences = []string{}
	for {
		t, ok := set.next()
		if !ok || !to.IsZero() && !t.Before(to) {
			break
		}
		if t.Before(from) {
			continue
		}
		if len(r.Occurrences) == limit {
			r.More = gen.NewOptBool(true)
			break
		}
		r.Occurrences = append(r.Occurrences, kind.format(t))
	}
	r.Valid = true
	if !r.More.Set {
		r.More = gen.NewOptBool(false)
	}
	return r
}
