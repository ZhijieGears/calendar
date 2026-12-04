package tz

import (
	"fmt"
	"strings"
)

// footer is the TZ string of RFC 8536 section 3.3 for the last zone line: a standard time, or a standard
// and a daylight time with the two rules that never end. The standard half is the rule state of save 0,
// so that a negative save (Europe/Dublin) comes out as zic writes it.
func (db *Database) footer(z *zone) (string, error) {
	l := z.lines[len(z.lines)-1]
	if l.ruleName == "" {
		a, _ := abbr(l, "", l.saveIsDST, l.save)
		if l.saveIsDST {
			return posixName(a) + posixOffset(l.stdoff+l.save) + posixName(a) + ",0/0,J365/25", nil
		}
		return posixName(a) + posixOffset(l.stdoff+l.save), nil
	}
	var ongoing []rule
	var lastRule rule
	lastAt := int64(-1 << 62)
	for _, r := range db.rules[l.ruleName] {
		if r.to == maxYear {
			ongoing = append(ongoing, r)
			continue
		}
		if at := local(r, r.to); at > lastAt {
			lastRule, lastAt = r, at
		}
	}
	switch len(ongoing) {
	case 0:
		a, _ := abbr(l, lastRule.letters, lastRule.isDST, lastRule.save)
		if lastRule.isDST {
			return posixName(a) + posixOffset(l.stdoff+lastRule.save) + posixName(a) + ",0/0,J365/25", nil
		}
		return posixName(a) + posixOffset(l.stdoff+lastRule.save), nil
	case 2:
	default:
		return "", fmt.Errorf("%d rules of %s never end; a TZ string holds two", len(ongoing), l.ruleName)
	}
	std, dst := ongoing[0], ongoing[1]
	if std.save != 0 {
		std, dst = dst, std
	}
	if std.save != 0 || dst.save == 0 {
		return "", fmt.Errorf("the rules of %s that never end have no standard time", l.ruleName)
	}
	stdAbbr, _ := abbr(l, std.letters, std.isDST, std.save)
	dstAbbr, _ := abbr(l, dst.letters, dst.isDST, dst.save)
	var b strings.Builder
	b.WriteString(posixName(stdAbbr) + posixOffset(l.stdoff) + posixName(dstAbbr))
	if dst.save != 3600 {
		b.WriteString(posixOffset(l.stdoff + dst.save))
	}
	start, err := posixRule(dst, l.stdoff, 0)
	if err != nil {
		return "", err
	}
	end, err := posixRule(std, l.stdoff, dst.save)
	if err != nil {
		return "", err
	}
	b.WriteString("," + start + "," + end)
	return b.String(), nil
}

func posixName(a string) string {
	for _, c := range a {
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			return "<" + a + ">"
		}
	}
	return a
}

func posixOffset(off int) string {
	return strings.TrimPrefix(posixTime(-off), "+")
}

func posixTime(t int) string {
	sign := ""
	if t < 0 {
		sign, t = "-", -t
	}
	h, m, s := t/3600, t/60%60, t%60
	switch {
	case s != 0:
		return fmt.Sprintf("%s%d:%02d:%02d", sign, h, m, s)
	case m != 0:
		return fmt.Sprintf("%s%d:%02d", sign, h, m)
	}
	return fmt.Sprintf("%s%d", sign, h)
}

// posixRule writes a rule date as Mm.w.d with the wall clock time before the transition; a weekday on or
// after a day that does not start a week moves to an earlier weekday and adds the days to the time, as
// zic does (Israel's Fri>=23 becomes M3.4.4/26). A fixed date is Jn, which never counts 29 February (zic.c of tzcode 2026c, https://data.iana.org/time-zones/releases/tzcode2026c.tar.gz).
func posixRule(r rule, stdoff, saveBefore int) (string, error) {
	t := r.at
	if r.atUT {
		t += stdoff + saveBefore
	} else if r.atStd {
		t += saveBefore
	}
	var date string
	switch r.day.kind {
	case 'l':
		date = fmt.Sprintf("M%d.5.%d", r.month, r.day.weekday)
	case '>', '<':
		first := r.day.day
		if r.day.kind == '<' {
			first -= 6
		}
		if first < 1 {
			return "", fmt.Errorf("rule day %d of month %d cannot be written as a TZ string", r.day.day, r.month)
		}
		shift := (first - 1) % 7
		week := (first-1)/7 + 1
		wd := (r.day.weekday - shift + 7) % 7
		t += shift * day
		if week >= 5 {
			return "", fmt.Errorf("rule day %d of month %d cannot be written as a TZ string", r.day.day, r.month)
		}
		date = fmt.Sprintf("M%d.%d.%d", r.month, week, wd)
	default:
		if r.month == 2 && r.day.day == 29 {
			return "", fmt.Errorf("29 February cannot be written as a TZ string")
		}
		n := int(civilDays(2001, r.month, r.day.day)-civilDays(2001, 1, 1)) + 1
		date = fmt.Sprintf("J%d", n)
	}
	if t != 7200 {
		date += "/" + posixTime(t)
	}
	return date, nil
}
