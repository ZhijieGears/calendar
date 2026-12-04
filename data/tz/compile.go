package tz

import (
	"fmt"
	"slices"
	"strings"
)

// Type is a local time type of RFC 8536 section 3.2.
type Type struct {
	Offset int
	IsDST  bool
	Abbr   string
}

// Transition is the moment, in seconds since 1970-01-01 UTC, from which Type applies.
type Transition struct {
	At   int64
	Type Type
	keep bool
}

// Zone is a compiled zone: the type before the first transition, the transitions, and the TZ string
// (POSIX.1-2017 section 8.3) that continues the last transition indefinitely.
type Zone struct {
	First       Type
	Transitions []Transition
	Footer      string
}

const day = 86400

func civilDays(y, m, d int) int64 {
	if m <= 2 {
		y--
	}
	era := y / 400
	if y < 0 && y%400 != 0 {
		era = (y - 399) / 400
	}
	yoe := y - era*400
	mp := (m + 9) % 12
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return int64(era)*146097 + int64(doe) - 719468
}

func weekday(days int64) int { return int(((days+4)%7 + 7) % 7) }

func daysInMonth(y, m int) int {
	if m == 12 {
		return int(civilDays(y+1, 1, 1) - civilDays(y, 12, 1))
	}
	return int(civilDays(y, m+1, 1) - civilDays(y, m, 1))
}

func dayOf(y, m int, d daySpec) int64 {
	switch d.kind {
	case 'l':
		t := civilDays(y, m, daysInMonth(y, m))
		return t - int64((weekday(t)-d.weekday+7)%7)
	case '>':
		t := civilDays(y, m, 1) + int64(d.day-1)
		return t + int64((d.weekday-weekday(t)+7)%7)
	case '<':
		t := civilDays(y, m, 1) + int64(d.day-1)
		return t - int64((weekday(t)-d.weekday+7)%7)
	}
	return civilDays(y, m, 1) + int64(d.day-1)
}

func local(r rule, y int) int64 { return dayOf(y, r.month, r.day)*day + int64(r.at) }

// abbr follows doabbr of zic.c: a slash picks the standard or daylight half, %z the offset, %s the letters (zic.c of tzcode 2026c, https://data.iana.org/time-zones/releases/tzcode2026c.tar.gz).
func abbr(l zoneLine, letters string, isDST bool, save int) (string, bool) {
	if std, dst, ok := strings.Cut(l.format, "/"); ok {
		if isDST {
			return dst, true
		}
		return std, true
	}
	switch {
	case strings.Contains(l.format, "%z"):
		return strings.Replace(l.format, "%z", offsetAbbr(l.stdoff+save), 1), true
	case strings.Contains(l.format, "%s"):
		if letters == "\x00" {
			return "", false
		}
		return strings.Replace(l.format, "%s", letters, 1), true
	}
	return l.format, true
}

func offsetAbbr(off int) string {
	sign := "+"
	if off < 0 {
		sign, off = "-", -off
	}
	h, m, s := off/3600, off/60%60, off%60
	switch {
	case s != 0:
		return fmt.Sprintf("%s%02d%02d%02d", sign, h, m, s)
	case m != 0:
		return fmt.Sprintf("%s%02d%02d", sign, h, m)
	}
	return fmt.Sprintf("%s%02d", sign, h)
}

type pending struct {
	r    rule
	year int
	at   int64
}

// Compile follows outzone of zic.c: each zone line starts at the UNTIL of the line before; within a line
// the rule transitions are taken in time order, a rule time counted in the wall clock, standard time or
// UT as its suffix says, with the save in effect before it (zic.c of tzcode 2026c, https://data.iana.org/time-zones/releases/tzcode2026c.tar.gz).
func (db *Database) Compile(name string) (*Zone, error) {
	if target, ok := db.Links[name]; ok {
		name = target
	}
	z, ok := db.zones[name]
	if !ok {
		return nil, fmt.Errorf("no zone %s", name)
	}
	out := &Zone{}
	haveFirst := false
	var tt []Transition
	add := func(at int64, t Type) { tt = append(tt, Transition{At: at, Type: t}) }
	// nonTZ is the last transition that the TZ string does not give (nonTZlimtime of zic.c) (zic.c of tzcode 2026c, https://data.iana.org/time-zones/releases/tzcode2026c.tar.gz).
	nonTZ, nonTZType, haveNonTZ := int64(0), Type{}, false
	var start int64
	startStd, startUT := false, false
	for i, l := range z.lines {
		useStart := i > 0
		useUntil := i < len(z.lines)-1
		var untilLocal int64
		if useUntil {
			untilLocal = local(l.until, l.untilYear)
		}
		startOff := l.stdoff
		startAbbr := ""
		save := 0
		if l.ruleName == "" {
			save = l.save
			a, _ := abbr(l, "", l.saveIsDST, save)
			t := Type{l.stdoff + save, l.saveIsDST, a}
			if useStart {
				add(start, t)
				if !haveNonTZ || nonTZ < start {
					nonTZ, nonTZType, haveNonTZ = start, t, true
				}
			} else if !haveFirst {
				out.First, haveFirst = t, true
			}
		} else {
			rules := db.rules[l.ruleName]
			last := lastYear(rules, l, useUntil)
			var ps []pending
			for _, r := range rules {
				for y := max(r.from, firstYear(rules)); y <= min(r.to, last); y++ {
					ps = append(ps, pending{r, y, local(r, y)})
				}
			}
			for len(ps) > 0 {
				untilAt := int64(0)
				if useUntil {
					untilAt = untilLocal
					if !l.until.atUT {
						untilAt -= int64(l.stdoff)
					}
					if !l.until.atStd {
						untilAt -= int64(save)
					}
				}
				k, kAt := -1, int64(0)
				for j, p := range ps {
					off := 0
					if !p.r.atUT {
						off = l.stdoff
					}
					if !p.r.atStd {
						off += save
					}
					if at := p.at - int64(off); k < 0 || at < kAt || at == kAt && p.year < ps[k].year {
						k, kAt = j, at
					}
				}
				p := ps[k]
				ps = slices.Delete(ps, k, k+1)
				if useUntil && kAt >= untilAt {
					if startAbbr == "" && l.stdoff+p.r.save == startOff {
						startAbbr, _ = abbr(l, p.r.letters, p.r.isDST, p.r.save)
					}
					break
				}
				save = p.r.save
				if useStart && kAt == start {
					useStart = false
				}
				if useStart {
					if kAt < start {
						startOff = l.stdoff + save
						startAbbr, _ = abbr(l, p.r.letters, p.r.isDST, p.r.save)
						continue
					}
					if startAbbr == "" && startOff == l.stdoff+save {
						startAbbr, _ = abbr(l, p.r.letters, p.r.isDST, p.r.save)
					}
				}
				a, _ := abbr(l, p.r.letters, p.r.isDST, p.r.save)
				t := Type{l.stdoff + p.r.save, p.r.isDST, a}
				if !haveFirst && !t.IsDST {
					out.First, haveFirst = t, true
				}
				add(kAt, t)
				if (useUntil || p.r.to != maxYear) && (!haveNonTZ || nonTZ < kAt) {
					nonTZ, nonTZType, haveNonTZ = kAt, t, true
				}
			}
			if useStart {
				isDST := startOff != l.stdoff
				if startAbbr == "" {
					var ok bool
					if startAbbr, ok = abbr(l, "\x00", isDST, save); !ok {
						return nil, fmt.Errorf("zone %s: no abbreviation just after %d", name, start)
					}
				}
				t := Type{startOff, isDST, startAbbr}
				if !haveFirst && !isDST {
					out.First, haveFirst = t, true
				}
				add(start, t)
			}
		}
		if useUntil {
			startStd, startUT = l.until.atStd, l.until.atUT
			start = untilLocal
			if !startStd {
				start -= int64(save)
			}
			if !startUT {
				start -= int64(l.stdoff)
			}
		}
	}
	if !haveFirst {
		if len(tt) == 0 {
			return nil, fmt.Errorf("zone %s has no local time type", name)
		}
		out.First = tt[0].Type
	}
	slices.SortStableFunc(tt, func(a, b Transition) int {
		switch {
		case a.At < b.At:
			return -1
		case a.At > b.At:
			return 1
		}
		return 0
	})
	footer, err := db.footer(z)
	if err != nil {
		return nil, fmt.Errorf("zone %s: %w", name, err)
	}
	out.Footer = footer
	// outzone of zic.c without bloat: the TZ string governs from the first transition after nonTZ on;
	// later transitions are left to it, and that one is kept even when its type does not change (zic.c of tzcode 2026c, https://data.iana.org/time-zones/releases/tzcode2026c.tar.gz).
	tzStart, found := int64(0), false
	for _, t := range tt {
		if (!haveNonTZ || nonTZ < t.At) && (!found || t.At < tzStart) {
			tzStart, found = t.At, true
		}
	}
	if !found {
		tzStart = nonTZ
	}
	trimmed := tt[:0]
	for _, t := range tt {
		if !found && !haveNonTZ || t.At <= tzStart {
			t.keep = t.At == tzStart && (!haveNonTZ || nonTZType != t.Type || strings.Contains(footer, ","))
			trimmed = append(trimmed, t)
		}
	}
	// writezone of zic.c: a transition whose local time is not later than that of the one before replaces
	// its type, and a transition to the same type is dropped unless it is kept (zic.c of tzcode 2026c, https://data.iana.org/time-zones/releases/tzcode2026c.tar.gz).
	var kept []Transition
	for _, t := range trimmed {
		if n := len(kept); n > 0 {
			before := out.First
			if n > 1 {
				before = kept[n-2].Type
			}
			if t.At+int64(kept[n-1].Type.Offset) <= kept[n-1].At+int64(before.Offset) {
				if t.Type == before {
					kept = kept[:n-1]
				} else {
					kept[n-1].Type = t.Type
				}
				continue
			}
		}
		if n := len(kept); n == 0 || t.keep || kept[n-1].Type != t.Type {
			kept = append(kept, t)
		}
	}
	out.Transitions = kept
	return out, nil
}

func firstYear(rules []rule) int {
	y := maxYear
	for _, r := range rules {
		y = min(y, r.from)
	}
	return y
}

func lastYear(rules []rule, l zoneLine, useUntil bool) int {
	if useUntil {
		return l.untilYear
	}
	y := 0
	for _, r := range rules {
		if r.to != maxYear {
			y = max(y, r.to)
		}
		y = max(y, r.from)
	}
	return y + 1
}
