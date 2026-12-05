package ops

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ZhijieGears/calendar/gen"
)

// foldText leaves out marks of text direction (Unicode category Cf, https://www.unicode.org/reports/tr44/),
// writes any space as U+0020 and letters in lower case.
func foldText(s string) string {
	plain := true
	for i := range len(s) {
		if c := s[i]; c >= utf8.RuneSelf || c >= 'A' && c <= 'Z' || c != ' ' && spaceByte(c) {
			plain = false
			break
		}
	}
	if plain {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r, keep := foldRune(r); keep {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func spaceByte(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }

func foldRune(r rune) (folded rune, keep bool) {
	switch {
	case r == ' ' || r >= '\t' && r <= '\r':
		return ' ', true
	case r >= 'A' && r <= 'Z':
		return r + 'a' - 'A', true
	case r < utf8.RuneSelf:
		return r, true
	case unicode.IsLetter(r):
		return unicode.ToLower(r), true
	case unicode.Is(unicode.Cf, r):
		return 0, false
	case unicode.IsSpace(r):
		return ' ', true
	}
	return unicode.ToLower(r), true
}

func foldedEqual(a []byte, b string) bool {
	if string(a) == b {
		return true
	}
	leading := true
	for len(a) > 0 {
		r, n := utf8.DecodeRune(a)
		a = a[n:]
		r, keep := foldRune(r)
		switch {
		case !keep || leading && r == ' ':
			continue
		case b == "":
			if r != ' ' {
				return false
			}
			continue
		}
		leading = false
		br, m := utf8.DecodeRuneInString(b)
		if br != r {
			return false
		}
		b = b[m:]
	}
	return b == ""
}

type parsedFields struct {
	eraKey   string
	year     int
	yearSet  bool
	twoDigit bool
	weekYear int
	weekSet  bool
	related  int
	relSet   bool
	cycle    int
	month    int
	monthKey string
	leap     bool
	day      int
}

type parser struct {
	cal   gen.Calendar
	c     *textCalendar
	style int
	text  string
}

type numeralTable struct {
	values  map[string]int
	longest int
}

func newNumeralTable(from, to int, write func(int) string) numeralTable {
	t := numeralTable{values: map[string]int{}}
	for n := from; n <= to; n++ {
		s := write(n)
		t.values[s] = n
		t.longest = max(t.longest, len(s))
	}
	return t
}

var numeralTables = once[map[string]numeralTable]{build: func() map[string]numeralTable {
	return map[string]numeralTable{
		"hanidays": newNumeralTable(1, 31, haniDay),
		"romanlow": newNumeralTable(1, 13, romanLower.get()),
	}
}}

var hebrewLetterValues = once[map[rune]int]{build: func() map[rune]int {
	out := map[rune]int{'ף': 80}
	for i, l := range hebrewUnits[1:] {
		out[[]rune(l)[0]] = i + 1
	}
	for i, l := range hebrewTens[1:] {
		out[[]rune(l)[0]] = (i + 1) * 10
	}
	for i, l := range []string{"ק", "ר", "ש", "ת"} {
		out[[]rune(l)[0]] = (i + 1) * 100
	}
	return out
}}

// hebrewNumbers reads the Hebrew numerals (CLDR 48.0.0 RBNF %hebrew) that start s: each prefix is summed letter by
// letter (a geresh before further letters closes the thousands; " אלפים" multiplies by a thousand) and kept when
// hebrewNumeral writes the sum back as the same text.
func hebrewNumbers(s string, values, lengths []int) ([]int, []int) {
	try := func(n, length int) {
		var buf [64]byte
		if text, ok := appendHebrewNumeral(buf[:0], n); ok && string(text) == s[:length] {
			values, lengths = append(values, n), append(lengths, length)
		}
	}
	// CLDR 48.0.0 RBNF %hebrew writes 1000 and 2000 as words.
	for _, w := range []struct {
		n    int
		text string
	}{{2000, "אלפיים"}, {1000, "אלף"}} {
		if strings.HasPrefix(s, w.text) {
			return append(values, w.n), append(lengths, len(w.text))
		}
	}
	thousands, sum := 0, 0
	for i, r := range s {
		end := i + utf8.RuneLen(r)
		switch v, ok := hebrewLetterValues.get()[r]; {
		case ok:
			sum += v
			try(thousands+sum, end)
		case r == '׳' || r == '״':
			try(thousands+sum, end)
			// A geresh may end the number or close its thousands (CLDR 48.0.0 RBNF %%hebrew-thousands).
			if r == '׳' && thousands == 0 {
				thousands, sum = sum*1000, 0
			}
		default:
			if strings.HasPrefix(s[i:], " אלפים") {
				try((thousands/1000+sum)*1000, i+len(" אלפים"))
			}
			return reversed(values), reversed(lengths)
		}
	}
	return reversed(values), reversed(lengths)
}

func reversed(s []int) []int {
	slices.Reverse(s)
	return s
}

func (p *parser) numbers(s string, field *textField, values, lengths []int) ([]int, []int) {
	system := field.system
	if system == "jpanyear" {
		if strings.HasPrefix(s, "元") {
			values, lengths = append(values, 1), append(lengths, len("元"))
		}
		system = ""
	}
	if system == "hebr" {
		return hebrewNumbers(s, values, lengths)
	}
	if system == "hanidays" || system == "romanlow" {
		table := numeralTables.get()[system]
		for n := min(len(s), table.longest); n > 0; n-- {
			if v, ok := table.values[s[:n]]; ok {
				values, lengths = append(values, v), append(lengths, n)
			}
		}
		return values, lengths
	}
	neg := 0
	if m := p.c.foldedMinus; m != "" && strings.HasPrefix(s, m) {
		neg = len(m)
	}
	n, used := 0, neg
	for used < len(s) {
		d := -1
		r, size := utf8.DecodeRuneInString(s[used:])
		if i := slices.Index(field.digits[:], r); i >= 0 {
			d = i
		} else if r >= '0' && r <= '9' {
			d = int(r - '0')
		}
		used += size
		if d < 0 || n > 1e6 {
			break
		}
		n = n*10 + d
		v := n
		if neg > 0 {
			v = -n
		}
		values, lengths = append(values, v), append(lengths, used)
	}
	slices.Reverse(values)
	slices.Reverse(lengths)
	return values, lengths
}

func (p *parser) match(fields []textField, s string, f parsedFields, done func(parsedFields) bool) bool {
	if len(fields) == 0 {
		return strings.TrimSpace(s) == "" && done(f)
	}
	field, rest := &fields[0], fields[1:]
	var valueBuf, lengthBuf [16]int
	switch field.Letter {
	case 0:
		lit := field.folded
		if strings.HasPrefix(s, lit) || s == "" && strings.TrimSpace(lit) == "" {
			if s == "" {
				return p.match(rest, s, f, done)
			}
			return p.match(rest, s[len(lit):], f, done)
		}
		if t := strings.TrimSpace(lit); t != lit && strings.HasPrefix(strings.TrimLeft(s, " "), t) {
			return p.match(rest, strings.TrimLeft(strings.TrimLeft(s, " ")[len(t):], " "), f, done)
		}
		return false
	case 'G':
		for _, m := range field.names {
			if !strings.HasPrefix(s, m.text) {
				continue
			}
			g := f
			g.eraKey = m.key
			if p.match(rest, s[len(m.text):], g, done) {
				return true
			}
		}
	case 'U':
		for _, m := range field.names {
			if !strings.HasPrefix(s, m.text) {
				continue
			}
			g := f
			g.cycle, _ = strconv.Atoi(m.key)
			if p.match(rest, s[len(m.text):], g, done) {
				return true
			}
		}
	case 'E', 'c':
		for _, m := range field.names {
			if !strings.HasPrefix(s, m.text) {
				continue
			}
			if p.match(rest, s[len(m.text):], f, done) {
				return true
			}
		}
	case 'M', 'L':
		if field.Count >= 3 {
			for _, m := range field.names {
				if !strings.HasPrefix(s, m.text) {
					continue
				}
				g := f
				g.monthKey, g.leap = m.key, m.leap
				if p.match(rest, s[len(m.text):], g, done) {
					return true
				}
			}
			return false
		}
		type try struct {
			prefix, suffix string
			leap           bool
		}
		tries := [2]try{{"", "", false}}
		if lp := p.c.foldedLeap; lp != nil {
			tries[1] = try{lp[0], lp[1], true}
		}
		for i, t := range tries {
			if i == 1 && !t.leap {
				break
			}
			if !strings.HasPrefix(s, t.prefix) {
				continue
			}
			rem := s[len(t.prefix):]
			values, lengths := p.numbers(rem, field, valueBuf[:0], lengthBuf[:0])
			for i, v := range values {
				if !strings.HasPrefix(rem[lengths[i]:], t.suffix) {
					continue
				}
				g := f
				g.month, g.leap = v, t.leap
				if p.match(rest, rem[lengths[i]+len(t.suffix):], g, done) {
					return true
				}
			}
		}
	case 'y', 'Y', 'r', 'd':
		values, lengths := p.numbers(s, field, valueBuf[:0], lengthBuf[:0])
		for i, v := range values {
			g := f
			switch field.Letter {
			case 'y':
				// ICU 78.3 SimpleDateFormat::subParse fixes the century of a two-letter year field only when its text has
				// exactly two digits; other text is the year itself.
				g.year, g.yearSet = v, true
				g.twoDigit = field.Count == 2 && v >= 0 && utf8.RuneCountInString(s[:lengths[i]]) == 2
			case 'Y':
				g.weekYear, g.weekSet = v, true
			case 'r':
				g.related, g.relSet = v, true
			case 'd':
				g.day = v
			}
			if p.match(rest, s[lengths[i]:], g, done) {
				return true
			}
		}
	}
	return false
}

func (x TextContext) years(f parsedFields, style int) (years [3]int, n int, incomplete bool) {
	cal := x.cal
	switch {
	case cyclicYears(cal) && f.relSet:
		return [3]int{f.related}, 1, false
	case cyclicYears(cal):
		return years, 0, true
	case f.weekSet:
		y := f.weekYear
		if cal == gen.CalendarBuddhist || cal == gen.CalendarRoc || cal == gen.CalendarJapanese {
			off := map[gen.Calendar]int{gen.CalendarBuddhist: 543, gen.CalendarRoc: -1911}[cal]
			y += off
		}
		return [3]int{y - 1, y, y + 1}, 3, false
	case !f.yearSet || f.twoDigit:
		return years, 0, true
	}
	y := f.year
	numbers := x.c.Patterns[style].Numbers
	if cal == gen.CalendarHebrew && (numbers["y"] == "hebr" || numbers[""] == "hebr") && y < 1000 {
		y += 5000
	}
	switch {
	case cal == gen.CalendarJapanese && f.eraKey == "":
		return years, 0, true
	case cal == gen.CalendarJapanese:
		k, _ := strconv.Atoi(f.eraKey)
		if k < 232 || k > 236 {
			return years, 0, false
		}
		return [3]int{japaneseEras.get()[236-k].offset + y - 1}, 1, false
	case f.eraKey == "0" && (cal == gen.CalendarRoc || cal == gen.CalendarCoptic):
		return [3]int{1 - y}, 1, false
	case f.eraKey == "0" && cal == gen.CalendarEthiopic:
		return [3]int{y - 5500}, 1, false
	case f.eraKey == "" && (cal == gen.CalendarRoc || cal == gen.CalendarCoptic):
		return [3]int{y, 1 - y}, 2, false
	case f.eraKey == "" && cal == gen.CalendarEthiopic:
		return [3]int{y, y - 5500}, 2, false
	}
	return [3]int{y}, 1, false
}

func (x TextContext) monthCodeOf(f parsedFields, year int) (string, bool) {
	if x.cal == gen.CalendarHebrew {
		leapYear := hebrewLeap(year)
		if f.monthKey != "" {
			n, err := strconv.Atoi(strings.TrimSuffix(f.monthKey, "-yeartype-leap"))
			switch {
			case err != nil || n < 1 || n > 13:
				return "", false
			case n == 6:
				return "M05L", leapYear
			case n >= 7:
				return monthCode(n-1, false), true
			}
			return monthCode(n, false), true
		}
		switch {
		case f.month == 6 && leapYear:
			return "M05L", true
		case f.month >= 7 && leapYear:
			return monthCode(f.month-1, false), f.month <= 13
		}
		return monthCode(f.month, false), f.month >= 1 && f.month <= 12
	}
	n := f.month
	if f.monthKey != "" {
		n, _ = strconv.Atoi(f.monthKey)
	}
	if n < 1 || n > 13 {
		return "", false
	}
	return monthCode(n, f.leap), true
}

func ParseCalendarDate(x TextContext, v string) gen.ParsedCalendarDate {
	r := gen.ParsedCalendarDate{Value: v, Problems: []gen.ValueProblem{}}
	fail := func(p gen.ValueProblem) gen.ParsedCalendarDate {
		r.Problems = append(r.Problems, p)
		return r
	}
	if strings.TrimSpace(v) == "" {
		return fail(ProblemEmpty)
	}
	text := strings.TrimSpace(foldText(v))
	type reading struct {
		style, day, year int
		code             string
	}
	var first reading
	found, differ := false, false
	buf := make([]byte, 0, 128)
	incomplete := false
	for style := range 4 {
		p := &parser{cal: x.cal, c: x.c, style: style, text: text}
		p.match(x.c.fields[style], text, parsedFields{}, func(f parsedFields) bool {
			years, n, inc := x.years(f, style)
			if inc {
				incomplete = true
				return false
			}
			for _, year := range years[:n] {
				code, ok := x.monthCodeOf(f, year)
				if !ok {
					continue
				}
				m, pr := calendars.get()[x.cal].month(year, code)
				if pr != "" || f.day < 1 || f.day > m.length {
					continue
				}
				day := m.start + f.day - 1
				d, pr := newTextDate(x.cal, day)
				if pr != "" {
					continue
				}
				if buf, ok = x.c.appendFormat(buf[:0], style, d); ok && foldedEqual(buf, text) {
					if !found {
						first, found = reading{style, day, m.year, code}, true
					}
					differ = differ || day != first.day
				}
			}
			return false
		})
	}
	switch {
	case !found && incomplete:
		return fail(ProblemIncomplete)
	case !found:
		return fail(ProblemDate)
	case incomplete || differ:
		return fail(ProblemIncomplete)
	}
	g := first
	era, eraYear, _ := eraOf(x.cal, g.day, g.year)
	r.Valid = true
	r.Style = gen.NewOptParsedCalendarDateStyle(gen.ParsedCalendarDateStyle([]string{"full", "long", "medium", "short"}[g.style]))
	r.Year = gen.NewOptInt(g.year)
	if !cyclicYears(x.cal) {
		r.Era, r.EraYear = gen.NewOptString(era), gen.NewOptInt(eraYear)
	}
	r.MonthCode = gen.NewOptString(g.code)
	m, _ := calendars.get()[x.cal].month(g.year, g.code)
	r.Day = gen.NewOptInt(g.day - m.start + 1)
	r.Date = gen.NewOptDate(toTime(g.day))
	return r
}

func eraKeys(cal gen.Calendar) []string {
	switch cal {
	case gen.CalendarJapanese:
		return []string{"232", "233", "234", "235", "236"}
	case gen.CalendarRoc, gen.CalendarCoptic, gen.CalendarEthiopic:
		return []string{"0", "1"}
	case gen.CalendarChinese, gen.CalendarDangi, gen.CalendarHebrew, gen.CalendarIslamicUmalqura, gen.CalendarIslamicCivil,
		gen.CalendarIslamicTbla, gen.CalendarPersian, gen.CalendarBuddhist, gen.CalendarEthioaa, gen.CalendarIndian:
	}
	return []string{"0"}
}
