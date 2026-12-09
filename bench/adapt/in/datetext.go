package in

import (
	"strings"
	"time"
)

// LDMLField is a field or literal of an LDML date pattern (UTS #35 part 4 section 8), as the candidates' adapters
// translate it into their own layouts.
type LDMLField struct {
	Letter  byte
	Count   int
	Literal string
}

// LDMLFields splits a pattern as UTS #35 part 4 section 8 does: letters are fields, text in apostrophes and anything
// else literal.
func LDMLFields(p string) []LDMLField {
	var out []LDMLField
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			out = append(out, LDMLField{Literal: lit.String()})
			lit.Reset()
		}
	}
	for i := 0; i < len(p); {
		c := p[i]
		switch {
		case c == '\'' && i+1 < len(p) && p[i+1] == '\'':
			lit.WriteByte('\'')
			i += 2
		case c == '\'':
			j := i + 1
			for j < len(p) && p[j] != '\'' {
				lit.WriteByte(p[j])
				j++
			}
			i = j + 1
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			flush()
			j := i
			for j < len(p) && p[j] == c {
				j++
			}
			out = append(out, LDMLField{Letter: c, Count: j - i})
			i = j
		default:
			lit.WriteByte(c)
			i++
		}
	}
	flush()
	return out
}

func Translate(p string, field func(LDMLField) (string, bool), literal func(string) (string, bool)) (string, bool) {
	var b strings.Builder
	for _, f := range LDMLFields(p) {
		var s string
		var ok bool
		if f.Letter == 0 {
			s, ok = literal(f.Literal)
		} else {
			s, ok = field(f)
		}
		if !ok {
			return "", false
		}
		b.WriteString(s)
	}
	return b.String(), true
}

// GoLayout translates a pattern into a layout of Go's time package (Go 1.27.4 time.Layout): only the fields it has,
// and literals without the digits and words it would read as fields.
func GoLayout(p string) (string, bool) {
	return Translate(p, func(f LDMLField) (string, bool) {
		s, ok := map[string]string{
			"yyyy": "2006", "y": "2006", "yy": "06", "MM": "01", "M": "1", "MMM": "Jan", "MMMM": "January",
			"dd": "02", "d": "2", "EEE": "Mon", "EEEE": "Monday", "HH": "15", "hh": "03", "h": "3", "mm": "04",
			"m": "4", "ss": "05", "s": "5", "a": "PM", "SSS": "000", "S": "0", "SS": "00", "SSSSSS": "000000",
			"SSSSSSSSS": "000000000", "XXX": "Z07:00", "XX": "Z0700", "X": "Z07", "xxx": "-07:00", "xx": "-0700",
			"Z": "-0700", "ZZZZZ": "Z07:00", "DDD": "002",
		}[strings.Repeat(string(f.Letter), f.Count)]
		return s, ok
	}, goLiteral)
}

func goLiteral(s string) (string, bool) {
	for _, word := range []string{"Jan", "Mon", "MST", "PM", "pm", "Z07", "_"} {
		if strings.Contains(s, word) {
			return "", false
		}
	}
	return s, !strings.ContainsAny(s, "0123456789")
}

// Strftime translates a pattern into C strftime (POSIX.1-2024, https://pubs.opengroup.org/onlinepubs/9799919799/functions/strftime.html):
// padded fields and English names only.
func Strftime(p string) (string, bool) {
	return Translate(p, func(f LDMLField) (string, bool) {
		s, ok := map[string]string{
			"yyyy": "%Y", "y": "%Y", "yy": "%y", "MM": "%m", "MMM": "%b", "MMMM": "%B", "dd": "%d", "EEE": "%a",
			"EEEE": "%A", "HH": "%H", "hh": "%I", "mm": "%M", "ss": "%S", "a": "%p", "DDD": "%j", "xx": "%z", "Z": "%z",
		}[strings.Repeat(string(f.Letter), f.Count)]
		return s, ok
	}, func(s string) (string, bool) { return strings.ReplaceAll(s, "%", "%%"), true })
}

// Parts gives what a pattern reads (contract/openapi.yaml parseDateText): a date, a time, a UTC offset, and the
// digits of its fraction field.
func Parts(p string) (date, clock, offset bool, frac int) {
	for _, f := range LDMLFields(p) {
		switch {
		case f.Letter == 0:
		case strings.IndexByte("GyuYwWQqMLdDFgEec", f.Letter) >= 0:
			date = true
		case f.Letter == 'S':
			clock, frac = true, f.Count
		case strings.IndexByte("ahHKkmsA", f.Letter) >= 0:
			clock = true
		default:
			offset = true
		}
	}
	return date, clock, offset, frac
}

// Reading writes what a candidate read in the form of the cases of tests/cases/parse-date-text.json: date, time and
// offset, each empty when the format gives none; frac digits of the second's fraction, or as many as it has when
// frac is 0.
func Reading(t time.Time, date, clock, offset bool, frac int) string {
	var d, c, o string
	if date {
		d = t.Format(time.DateOnly)
	}
	if clock {
		c = t.Format(time.TimeOnly)
		nanos := t.Format(".000000000")
		switch {
		case frac > 0:
			c += nanos[:1+frac]
		case t.Nanosecond() != 0:
			c += strings.TrimRight(nanos, "0")
		}
	}
	if offset {
		o = t.Format("-07:00")
	}
	return d + "|" + c + "|" + o
}

// Expected is a case of tests/cases/parse-date-text.json in the form Reading writes.
func Expected(k map[string]any) string {
	return Str(k["date"]) + "|" + Str(k["time"]) + "|" + Str(k["offset"])
}

// DateTextValue reads a value of formatDateText (contract/openapi.yaml formatDateText) as a time.
func DateTextValue(v string) time.Time {
	for _, layout := range []string{
		"2006-01-02T15:04:05.999999999Z07:00", "2006-01-02T15:04:05.999999999", "2006-01-02T15:04Z07:00", "2006-01-02T15:04",
		time.DateOnly, "15:04:05.999999999Z07:00", "15:04:05.999999999", "15:04Z07:00", "15:04",
	} {
		if t, err := time.Parse(layout, v); err == nil {
			return t
		}
	}
	return time.Time{}
}
