package ops

import (
	"fmt"
	"slices"
	"time"

	"github.com/ZhijieGears/calendar/gen"
)

type wallAdjustment string

const (
	wallExact   wallAdjustment = ""
	wallGap     wallAdjustment = "gap"
	wallOverlap wallAdjustment = "overlap"
)

// localInstant reads a wall clock (held in UTC) in loc as RFC 5545 section 3.3.5 does: in a gap with the UTC
// offset before the gap, in an overlap as the first of the two moments.
func localInstant(loc *time.Location, wall time.Time) (time.Time, wallAdjustment) {
	u := wall.Unix()
	// No UTC offset in tzdb reaches 16 hours (the largest are local mean times such as Asia/Manila's -15:56:08 before
	// 1844 in the asia file of tzdata 2026c,
	// https://data.iana.org/time-zones/releases/tzdata2026c.tar.gz), so the moments that may show this wall clock lie within two days of it read as UTC.
	var offsets []int
	x := time.Unix(u-2*86400, 0)
	end := time.Unix(u+2*86400, 0)
	for {
		_, off := x.In(loc).Zone()
		if !slices.Contains(offsets, off) {
			offsets = append(offsets, off)
		}
		_, next := x.In(loc).ZoneBounds()
		if next.IsZero() || !next.Before(end) {
			break
		}
		// Go 1.27.4's time.Time.ZoneBounds gives the moment itself as the end at the last transition of a slim
		// TZif file, where the POSIX footer takes over (Europe/Madrid at 1996-12-31T00:00Z, also in Go's own
		// lib/time/zoneinfo.zip); the zone does not change there.
		if !next.After(x) {
			x = x.Add(time.Second)
			continue
		}
		_, after := next.In(loc).Zone()
		if next.Unix()+int64(off) <= u && u < next.Unix()+int64(after) {
			return time.Unix(u-int64(off), 0).In(loc), wallGap
		}
		x = next
	}
	first, count := int64(0), 0
	for _, o := range offsets {
		i := u - int64(o)
		if _, at := time.Unix(i, 0).In(loc).Zone(); at == o {
			if count == 0 || i < first {
				first = i
			}
			count++
		}
	}
	if count > 1 {
		return time.Unix(first, 0).In(loc), wallOverlap
	}
	return time.Unix(first, 0).In(loc), wallExact
}

func twoDigitsAt(s string, i int) (int, bool) {
	if i+2 > len(s) || s[i] < '0' || s[i] > '9' || s[i+1] < '0' || s[i+1] > '9' {
		return 0, false
	}
	return int(s[i]-'0')*10 + int(s[i+1]-'0'), true
}

// parseDateTime reads the RFC 5545 DATE-TIME form (section 3.3.5) or the ISO 8601 extended form with an
// optional Z or UTC offset (RFC 3339 section 5.6); zoned tells whether the value names its own moment.
func parseDateTime(s string) (wall time.Time, offset int, zoned bool, ok bool) {
	var fields [6]int
	var at []int
	var rest string
	switch {
	case len(s) >= 15 && s[8] == 'T':
		at, rest = []int{0, 2, 4, 6, 9, 11, 13}, s[15:]
	case len(s) >= 19 && s[4] == '-' && s[7] == '-' && s[10] == 'T' && s[13] == ':' && s[16] == ':':
		at, rest = []int{0, 2, 5, 8, 11, 14, 17}, s[19:]
	default:
		return time.Time{}, 0, false, false
	}
	hi, ok1 := twoDigitsAt(s, at[0])
	lo, ok2 := twoDigitsAt(s, at[1])
	if !ok1 || !ok2 {
		return time.Time{}, 0, false, false
	}
	fields[0] = hi*100 + lo
	for k := 1; k < 6; k++ {
		n, ok := twoDigitsAt(s, at[k+1])
		if !ok {
			return time.Time{}, 0, false, false
		}
		fields[k] = n
	}
	y, m, d, h, mi, sec := fields[0], fields[1], fields[2], fields[3], fields[4], fields[5]
	if y < 1 || m < 1 || m > 12 || d < 1 || d > daysInGregorianMonth(y, m) || h > 23 || mi > 59 || sec > 59 {
		return time.Time{}, 0, false, false
	}
	wall = time.Date(y, time.Month(m), d, h, mi, sec, 0, time.UTC)
	switch {
	case rest == "":
		return wall, 0, false, true
	case rest == "Z":
		return wall, 0, true, true
	case len(rest) == 6 && s[10] == 'T' && (rest[0] == '+' || rest[0] == '-') && rest[3] == ':':
		oh, ok1 := twoDigitsAt(rest, 1)
		om, ok2 := twoDigitsAt(rest, 4)
		if !ok1 || !ok2 || oh > 23 || om > 59 {
			return time.Time{}, 0, false, false
		}
		offset = oh*3600 + om*60
		if rest[0] == '-' {
			offset = -offset
		}
		return wall, offset, true, true
	}
	return time.Time{}, 0, false, false
}

func offsetText(off int) string {
	sign := "+"
	if off < 0 {
		sign, off = "-", -off
	}
	if off%60 != 0 {
		return fmt.Sprintf("%s%02d:%02d:%02d", sign, off/3600, off/60%60, off%60)
	}
	return fmt.Sprintf("%s%02d:%02d", sign, off/3600, off/60%60)
}

type ZoneConversion struct {
	from, to *time.Location
	problem  gen.ValueProblem
	noFrom   bool
}

func NewZoneConversion(zones *TimeZones, req *gen.ConvertTimeZoneRequest) ZoneConversion {
	var c ZoneConversion
	var ok bool
	if c.to, ok = zones.Location(req.To); !ok {
		c.problem = ProblemZone
	}
	if name, set := req.From.Get(); set {
		if c.from, ok = zones.Location(name); !ok {
			c.problem = ProblemZone
		}
	} else {
		c.noFrom = true
	}
	return c
}

var (
	firstMoment = once[time.Time]{build: func() time.Time { return time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC) }}
	lastMoment  = once[time.Time]{build: func() time.Time { return time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC) }}
)

func ConvertTimeZone(c ZoneConversion, v string) gen.ConvertTimeZoneResult {
	r := gen.ConvertTimeZoneResult{Value: v, Problems: []gen.ValueProblem{}}
	fail := func(p gen.ValueProblem) gen.ConvertTimeZoneResult {
		r.Problems = append(r.Problems, p)
		return r
	}
	if v == "" {
		return fail(ProblemEmpty)
	}
	if c.problem != "" {
		return fail(c.problem)
	}
	wall, offset, zoned, ok := parseDateTime(v)
	if !ok {
		return fail(ProblemDateTime)
	}
	var t time.Time
	adjusted := wallExact
	switch {
	case zoned:
		t = wall.Add(-time.Duration(offset) * time.Second)
	case c.noFrom:
		return fail(ProblemZone)
	default:
		t, adjusted = localInstant(c.from, wall)
	}
	local := t.In(c.to)
	wallTo := time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), local.Second(), 0, time.UTC)
	if t.Before(firstMoment.get()) || t.After(lastMoment.get()) || wallTo.Before(firstMoment.get()) || wallTo.After(lastMoment.get()) {
		return fail(ProblemRange)
	}
	name, off := local.Zone()
	r.Valid = true
	r.Instant = gen.NewOptString(t.UTC().Format("2006-01-02T15:04:05Z"))
	r.Local = gen.NewOptString(wallTo.Format("2006-01-02T15:04:05"))
	r.Offset = gen.NewOptString(offsetText(off))
	r.Abbreviation = gen.NewOptString(name)
	r.Dst = gen.NewOptBool(local.IsDST())
	if adjusted != wallExact {
		r.Adjusted = gen.NewOptConvertTimeZoneResultAdjusted(gen.ConvertTimeZoneResultAdjusted(adjusted))
	}
	return r
}
