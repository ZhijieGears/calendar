package cldrtext

import "strings"

// CalendarText holds for one locale and calendar the name sets of cldr-json 48.0.0
// (https://github.com/unicode-org/cldr-json) its patterns use, keyed by width ("format-wide", "eraAbbr",
// "abbreviated") and then by CLDR key: Months ("1" to "13", "7-yeartype-leap"), Leap (the pattern of a leap month
// name, "numeric-all" for numeric months), Eras, Days ("sun" to "sat"), Cyclic (the 60 years of a cycle); Week is
// the first day of the week (0 for Sunday) and the minimal days of a first week, for patterns with a week year (Y).
type CalendarText struct {
	Patterns [4]TextPattern               `json:"-"`
	Months   map[string]map[string]string `json:"m"`
	Leap     map[string]string            `json:"l,omitempty"`
	Eras     map[string]map[string]string `json:"e"`
	Days     map[string]map[string]string `json:"d"`
	Cyclic   map[string]map[string]string `json:"c,omitempty"`
	Digits   string                       `json:"-"`
	Week     *[2]int                      `json:"w,omitempty"`
}

// GregorianText holds what patterns of the Gregorian calendar may write for one locale, from cldr-json 48.0.0's
// ca-gregorian.json and timeZoneNames.json (https://github.com/unicode-org/cldr-json): every name set, keyed by
// context and width ("format-wide", "stand-alone-narrow"), Quarters "1" to "4", Periods "am" and "pm" (dayPeriods),
// and Zone, the localized GMT format (UTS #35 part 4 section 7.3: gmtFormat, gmtZeroFormat and hourFormat).
type GregorianText struct {
	Quarters map[string]map[string]string
	Periods  map[string]map[string]string
	Zone     ZoneFormat
}

type ZoneFormat struct {
	GMT     string `json:"g"`
	GMTZero string `json:"z"`
	Hour    string `json:"h"`
}

func (t CalendarText) UsesField(letter byte) bool {
	for _, p := range t.Patterns {
		for _, f := range PatternFields(p.Pattern) {
			if f.Letter == letter {
				return true
			}
		}
	}
	return false
}

// Used keeps the name sets the four patterns refer to (G, M and L, E and c, U by their counts, as the Date Field
// Symbol Table of https://www.unicode.org/reports/tr35/tr35-dates.html reads them).
func (t CalendarText) Used() CalendarText {
	out := CalendarText{Months: map[string]map[string]string{}, Eras: map[string]map[string]string{}, Days: map[string]map[string]string{}, Week: t.Week}
	widths := map[int]string{1: "abbreviated", 2: "abbreviated", 3: "abbreviated", 4: "wide", 5: "narrow", 6: "short"}
	eraWidths := map[int]string{1: "eraAbbr", 2: "eraAbbr", 3: "eraAbbr", 4: "eraNames", 5: "eraNarrow"}
	keepLeap := func(k string) {
		if v, ok := t.Leap[k]; ok {
			if out.Leap == nil {
				out.Leap = map[string]string{}
			}
			out.Leap[k] = v
		}
	}
	for _, p := range t.Patterns {
		for _, f := range PatternFields(p.Pattern) {
			switch {
			case f.Letter == 'G':
				out.Eras[eraWidths[min(f.Count, 5)]] = t.Eras[eraWidths[min(f.Count, 5)]]
			case (f.Letter == 'M' || f.Letter == 'L') && f.Count >= 3:
				k := "format-" + widths[min(f.Count, 5)]
				if f.Letter == 'L' {
					k = "stand-alone-" + widths[min(f.Count, 5)]
				}
				out.Months[k] = t.Months[k]
				keepLeap(k)
			case f.Letter == 'M' || f.Letter == 'L':
				keepLeap("numeric-all")
			case f.Letter == 'E' || f.Letter == 'c' && f.Count >= 3:
				k := "format-" + widths[min(f.Count, 6)]
				if f.Letter == 'c' {
					k = "stand-alone-" + widths[min(f.Count, 6)]
				}
				out.Days[k] = t.Days[k]
			case f.Letter == 'U':
				w := widths[min(f.Count, 5)]
				if out.Cyclic == nil {
					out.Cyclic = map[string]map[string]string{}
				}
				out.Cyclic[w] = t.Cyclic[w]
			}
		}
	}
	return out
}

type PatternField struct {
	Letter  byte
	Count   int
	Literal string
}

// PatternFields splits a date pattern (UTS #35 part 4, section 8): ASCII letters are fields, repeated letters one
// field, text in apostrophes literal, two apostrophes one apostrophe.
func PatternFields(p string) []PatternField {
	var out []PatternField
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			out = append(out, PatternField{Literal: lit.String()})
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
			for j < len(p) {
				if p[j] == '\'' {
					if j+1 < len(p) && p[j+1] == '\'' {
						lit.WriteByte('\'')
						j += 2
						continue
					}
					break
				}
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
			out = append(out, PatternField{Letter: c, Count: j - i})
			i = j
		default:
			lit.WriteByte(c)
			i++
		}
	}
	flush()
	return out
}

// TextPattern is a date pattern (https://www.unicode.org/reports/tr35/tr35-dates.html) with its numbering systems:
// by field letter, "" for every field; a system is ten digits or the name of an algorithmic one (hanidays,
// jpanyear, hebr, romanlow).
type TextPattern struct {
	Pattern string            `json:"v"`
	Numbers map[string]string `json:"s,omitempty"`
}
