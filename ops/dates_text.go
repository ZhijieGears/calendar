package ops

import "strings"

// RFC 5545 section 3.3.4 to RFC 7265 section 3.6.4: YYYYMMDD to YYYY-MM-DD.
func icalDate(s string) (string, bool) {
	if len(s) != 8 || !validDate(s[:4], s[4:6], s[6:]) {
		return "", false
	}
	return s[:4] + "-" + s[4:6] + "-" + s[6:], true
}

// RFC 5545 section 3.3.12 to RFC 7265 section 3.6.12: HHMMSS[Z] to HH:MM:SS[Z].
func icalTime(s string) (string, bool) {
	zone := ""
	if strings.HasSuffix(s, "Z") {
		s, zone = s[:len(s)-1], "Z"
	}
	if len(s) != 6 || !validTime(s[:2], s[2:4], s[4:]) {
		return "", false
	}
	return s[:2] + ":" + s[2:4] + ":" + s[4:] + zone, true
}

// RFC 5545 section 3.3.5 to RFC 7265 section 3.6.5.
func icalDateTime(s string) (string, bool) {
	d, t, ok := strings.Cut(s, "T")
	if !ok {
		return "", false
	}
	date, ok1 := icalDate(d)
	clock, ok2 := icalTime(t)
	return date + "T" + clock, ok1 && ok2
}

// RFC 5545 section 3.3.14 (+HHMM[SS]) and RFC 6350 section 4.7 (+HH[MM]) to +HH:MM[:SS].
func utcOffset(s string, vcard bool) (string, bool) {
	if len(s) < 3 || s[0] != '+' && s[0] != '-' {
		return "", false
	}
	sign, rest := s[:1], s[1:]
	if !vcard && len(rest) != 4 && len(rest) != 6 || vcard && len(rest) != 2 && len(rest) != 4 {
		return "", false
	}
	out := sign
	for i := 0; i < len(rest); i += 2 {
		if !twoDigits(rest[i:i+2], 59) {
			return "", false
		}
		if i > 0 {
			out += ":"
		}
		out += rest[i : i+2]
	}
	return out, true
}

// RFC 6350 section 4.3.1 to RFC 7095 section 3.5.3: YYYYMMDD, YYYY-MM, YYYY, --MMDD, --MM or ---DD.
func vcardDate(s string) (string, bool) {
	switch {
	case len(s) == 8 && validDate(s[:4], s[4:6], s[6:]):
		return s[:4] + "-" + s[4:6] + "-" + s[6:], true
	case len(s) == 7 && s[4] == '-' && validDate(s[:4], s[5:], "01"):
		return s, true
	case len(s) == 4 && validDate(s, "01", "01"):
		return s, true
	case len(s) == 6 && strings.HasPrefix(s, "--") && validDate("2000", s[2:4], s[4:]):
		return "--" + s[2:4] + "-" + s[4:], true
	case len(s) == 4 && strings.HasPrefix(s, "--") && validDate("2000", s[2:], "01"):
		return s, true
	case len(s) == 5 && strings.HasPrefix(s, "---") && validDate("2000", "01", s[3:]):
		return s, true
	}
	return "", false
}

// RFC 6350 section 4.3.2 to RFC 7095 section 3.5.4: hour[minute[second]], -minute[second] or --second, each with
// an optional zone (Z or a UTC offset); notrunc admits only the first form.
func vcardTime(s string, notrunc bool) (string, bool) {
	lead := 0
	for lead < len(s) && lead < 2 && s[lead] == '-' {
		lead++
	}
	end := lead
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	clock, zone := s[lead:end], s[end:]
	n := len(clock)
	if notrunc && lead > 0 || n == 0 || n%2 == 1 || n > 6-2*lead {
		return "", false
	}
	limits := []int{23, 59, 60}[lead:]
	out := strings.Repeat("-", lead)
	for i := 0; i < n; i += 2 {
		if !twoDigits(clock[i:i+2], limits[i/2]) {
			return "", false
		}
		if i > 0 {
			out += ":"
		}
		out += clock[i : i+2]
	}
	if zone == "" || zone == "Z" {
		return out + zone, true
	}
	z, ok := utcOffset(zone, true)
	return out + z, ok
}

// RFC 6350 section 4.3.3: date-noreduc "T" time-notrunc.
func vcardDateTime(s string) (string, bool) {
	d, t, ok := strings.Cut(s, "T")
	if !ok || len(d) != 8 && len(d) != 6 && len(d) != 5 {
		return "", false
	}
	date, ok1 := vcardDate(d)
	clock, ok2 := vcardTime(t, true)
	return date + "T" + clock, ok1 && ok2
}

// RFC 6350 section 4.3.4: a date-time, a date, or "T" and a time.
func vcardDateAndOrTime(s string) (string, bool) {
	if t, ok := strings.CutPrefix(s, "T"); ok {
		clock, ok := vcardTime(t, false)
		return "T" + clock, ok
	}
	if strings.Contains(s, "T") {
		return vcardDateTime(s)
	}
	return vcardDate(s)
}

// RFC 6350 section 4.3.5: a complete date and a complete time.
func vcardTimestamp(s string) (string, bool) {
	d, t, ok := strings.Cut(s, "T")
	if !ok || len(d) != 8 || len(t) < 6 {
		return "", false
	}
	if _, ok := digits(t[:6]); !ok {
		return "", false
	}
	return vcardDateTime(s)
}

// basicDate and basicTime reverse the extended forms above: no hyphens inside a date (a reduced YYYY-MM keeps its
// hyphen, RFC 6350 section 4.3.1) and no colons in a time; the leading hyphens of a truncated value and the sign of
// a zone stay.
func basicDate(d string) string {
	if _, year := digits(d[:min(4, len(d))]); year && len(d) == 7 && d[4] == '-' {
		return d
	}
	lead := len(d) - len(strings.TrimLeft(d, "-"))
	return d[:lead] + strings.ReplaceAll(d[lead:], "-", "")
}

func basicTime(t string) string { return strings.ReplaceAll(t, ":", "") }

func basicDateTime(s string) string {
	d, t, ok := strings.Cut(s, "T")
	if !ok {
		return basicDate(s)
	}
	return basicDate(d) + "T" + basicTime(t)
}
