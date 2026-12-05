package ops

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/ZhijieGears/calendar/gen"
)

// foldText leaves out marks of text direction (Unicode category Cf, https://www.unicode.org/reports/tr44/),
// writes any space as U+0020 and letters in lower case.
func foldText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Cf, r):
		case unicode.IsSpace(r):
			b.WriteByte(' ')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func foldedEqual(a, b string) bool {
	a = strings.TrimFunc(a, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) })
	for _, r := range a {
		switch {
		case unicode.Is(unicode.Cf, r):
			continue
		case unicode.IsSpace(r):
			r = ' '
		default:
			r = unicode.ToLower(r)
		}
		br, n := utf8.DecodeRuneInString(b)
		if n == 0 || br != r {
			return false
		}
		b = b[n:]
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

var numeralTables = sync.OnceValue(func() map[string]numeralTable {
	return map[string]numeralTable{
		"hanidays": newNumeralTable(1, 31, haniDay),
		"romanlow": newNumeralTable(1, 13, romanLower),
	}
})

var hebrewLetterValues = func() map[rune]int {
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
}()

// hebrewNumbers reads the Hebrew numerals (CLDR 48.0.0 RBNF %hebrew) that start s: each prefix is summed letter by
// letter (a geresh before further letters closes the thousands; " אלפים" multiplies by a thousand) and kept when
// hebrewNumeral writes the sum back as the same text.
func hebrewNumbers(s string, values, lengths []int) ([]int, []int) {
	try := func(n, length int) {
		if text, ok := hebrewNumeral(n); ok && text == s[:length] {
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
		switch v, ok := hebrewLetterValues[r]; {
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

func (p *parser) numbers(s string, field parseField, values, lengths []int) ([]int, []int) {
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
		table := numeralTables()[system]
		for n := min(len(s), table.longest); n > 0; n-- {
			if v, ok := table.values[s[:n]]; ok {
				values, lengths = append(values, v), append(lengths, n)
			}
		}
		return values, lengths
	}
	digits := field.digits
	neg := 0
	if m := p.c.folded.minus; m != "" && strings.HasPrefix(s, m) {
		neg = len(m)
	}
	n, used := 0, neg
	for used < len(s) {
		d := -1
		for i, dg := range digits {
			if strings.HasPrefix(s[used:], dg) {
				d, used = i, used+len(dg)
				break
			}
		}
		if d < 0 && s[used] >= '0' && s[used] <= '9' {
			d, used = int(s[used]-'0'), used+1
		}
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

func (p *parser) match(fields []parseField, s string, f parsedFields, done func(parsedFields) bool) bool {
	if len(fields) == 0 {
		return strings.TrimSpace(s) == "" && done(f)
	}
	field, rest := fields[0], fields[1:]
	var valueBuf, lengthBuf [16]int
	switch field.Letter {
	case 0:
		lit := field.Literal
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
		if lp := p.c.folded.leapMonth; lp != nil {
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

func (x TextContext) years(f parsedFields, style int) (years []int, incomplete bool) {
	cal := x.cal
	switch {
	case cal == gen.CalendarChinese && f.relSet:
		return []int{f.related}, false
	case cal == gen.CalendarChinese:
		return nil, true
	case f.weekSet:
		y := f.weekYear
		if cal == gen.CalendarBuddhist || cal == gen.CalendarRoc || cal == gen.CalendarJapanese {
			off := map[gen.Calendar]int{gen.CalendarBuddhist: 543, gen.CalendarRoc: -1911}[cal]
			y += off
		}
		return []int{y - 1, y, y + 1}, false
	case !f.yearSet || f.twoDigit:
		return nil, true
	}
	y := f.year
	numbers := x.c.Patterns[style].Numbers
	if cal == gen.CalendarHebrew && (numbers["y"] == "hebr" || numbers[""] == "hebr") && y < 1000 {
		y += 5000
	}
	switch {
	case cal == gen.CalendarJapanese && f.eraKey == "":
		return nil, true
	case cal == gen.CalendarJapanese:
		k, _ := strconv.Atoi(f.eraKey)
		if k < 232 || k > 236 {
			return nil, false
		}
		return []int{japaneseEras[236-k].offset + y - 1}, false
	case f.eraKey == "0" && (cal == gen.CalendarRoc || cal == gen.CalendarCoptic):
		return []int{1 - y}, false
	case f.eraKey == "0" && cal == gen.CalendarEthiopic:
		return []int{y - 5500}, false
	case f.eraKey == "" && (cal == gen.CalendarRoc || cal == gen.CalendarCoptic):
		return []int{y, 1 - y}, false
	case f.eraKey == "" && cal == gen.CalendarEthiopic:
		return []int{y, y - 5500}, false
	}
	return []int{y}, false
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
	var readings []reading
	incomplete := false
	for style := range 4 {
		p := &parser{cal: x.cal, c: x.c, style: style, text: text}
		p.match(x.c.folded.fields[style], text, parsedFields{}, func(f parsedFields) bool {
			years, inc := x.years(f, style)
			if inc {
				incomplete = true
				return false
			}
			for _, year := range years {
				code, ok := x.monthCodeOf(f, year)
				if !ok {
					continue
				}
				m, pr := calendars[x.cal].month(year, code)
				if pr != "" || f.day < 1 || f.day > m.length {
					continue
				}
				day := m.start + f.day - 1
				d, pr := newTextDate(x.cal, day)
				if pr != "" {
					continue
				}
				if back, ok := x.c.format(style, d); ok && foldedEqual(back, text) {
					readings = append(readings, reading{style, day, m.year, code})
				}
			}
			return false
		})
	}
	switch {
	case len(readings) == 0 && incomplete:
		return fail(ProblemIncomplete)
	case len(readings) == 0:
		return fail(ProblemDate)
	case incomplete || slices.ContainsFunc(readings, func(o reading) bool { return o.day != readings[0].day }):
		return fail(ProblemIncomplete)
	}
	g := readings[0]
	era, eraYear, _ := eraOf(x.cal, g.day, g.year)
	r.Valid = true
	r.Style = gen.NewOptParsedCalendarDateStyle(gen.ParsedCalendarDateStyle([]string{"full", "long", "medium", "short"}[g.style]))
	r.Year = gen.NewOptInt(g.year)
	if x.cal != gen.CalendarChinese {
		r.Era, r.EraYear = gen.NewOptString(era), gen.NewOptInt(eraYear)
	}
	r.MonthCode = gen.NewOptString(g.code)
	m, _ := calendars[x.cal].month(g.year, g.code)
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
	case gen.CalendarChinese, gen.CalendarHebrew, gen.CalendarIslamicUmalqura, gen.CalendarIslamicCivil,
		gen.CalendarIslamicTbla, gen.CalendarPersian, gen.CalendarBuddhist, gen.CalendarEthioaa, gen.CalendarIndian:
	}
	return []string{"0"}
}
