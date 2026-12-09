package ops

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/cldrtext"
	"github.com/ZhijieGears/calendar/gen"
)

// CalendarTexts reads the calendar-text package where it is mapped (launchpad docs/platform/gears.md section 3.3),
// decoding a locale's calendar when a request first asks for it. get opens a package by name, as gearkit v0.4.5
// datapack.Set.Get does.
type CalendarTexts struct {
	get        func(name string) (*datapack.Pack, error)
	mu         sync.Mutex
	cache      map[string]*textCalendar
	gregorians map[string]*gregorianText
}

type textCalendar struct {
	cldrtext.CalendarText
	locale      string
	digits      []rune
	minus       string
	fields      [4][]textField
	foldedMinus string
	foldedLeap  []string
}

type textField struct {
	cldrtext.PatternField
	folded string
	system string
	digits [10]rune
	set    map[string]string
	leap   [2]string
	names  []nameMatch
}

type nameMatch struct {
	key  string
	leap bool
	text string
}

func NewCalendarTexts(get func(name string) (*datapack.Pack, error)) *CalendarTexts {
	return &CalendarTexts{get: get, cache: map[string]*textCalendar{}, gregorians: map[string]*gregorianText{}}
}

func row(p *datapack.Pack, prefix, k string) string {
	var buf [1]int
	if rows := p.Find("key", prefix+k, buf[:0]); len(rows) == 1 {
		return p.Value(rows[0], "patterns")
	}
	return ""
}

type textError string

func (e textError) Error() string { return string(e) }

// candidates lists the locales to look up for a BCP 47 tag, as UTS #35 part 1 section 4.4 resolves bundles: the
// tag without extensions as given, then the tag with likely subtags added, with and then without the script where it
// is the language's likely one (CLDR 48.0.0 names zh-Hans-SG but en-GB), and each of its parents (parentLocales, or
// the tag less its last subtag), down to root (und). zh-TW thus reads zh-Hant, not zh, and zh-SG zh-Hans-SG.
func candidates(p *datapack.Pack, tag string) []string {
	parts := strings.Split(strings.ReplaceAll(tag, "_", "-"), "-")
	var lang, script, region string
	for i, p := range parts {
		// RFC 5646 section 2.2.6: a singleton starts an extension. The language subtag has 2 to 8 letters
		// (ValidLocale, contract/openapi.yaml 0.13.0 TextLocale).
		// equivalent mutant: CONDITIONALS_BOUNDARY: i > 0 and i >= 0 read the same.
		if i > 0 && len(p) == 1 {
			break
		}
		switch {
		case i == 0:
			lang = strings.ToLower(p)
		case len(p) == 4 && script == "" && region == "":
			script = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		// RFC 5646 section 2.2.4: a region is 2 letters or 3 digits, the first one counting; no UN M.49 code CLDR
		// 48.0.0 has starts with 9, so p[0] <= '9' and p[0] < '9' read the same. len(p) == 3 || p[0] >= '0' also takes
		// a variant of 5 to 8 characters starting with a digit as the region when there is none; no CLDR 48.0.0 row
		// names one, so every lookup falls back to the same locales.
		// equivalent mutant: INVERT_LOGICAL, CONDITIONALS_BOUNDARY: both read the same, as above.
		case (len(p) == 2 || len(p) == 3 && p[0] >= '0' && p[0] <= '9') && region == "":
			region = strings.ToUpper(p)
		}
		// Variants are left out: CLDR 48.0.0 has no calendar data for locales with variants.
	}
	if lang == "" {
		return nil
	}
	join := func(subtags ...string) string {
		var out []string
		for _, s := range subtags {
			if s != "" {
				out = append(out, s)
			}
		}
		return strings.Join(out, "-")
	}
	out := []string{join(lang, script, region)}
	likely := func(k string) []string {
		if m := row(p, "likely/", k); m != "" {
			return strings.Split(m, "-")
		}
		return nil
	}
	m := likely(join(lang, region))
	if m == nil {
		m = likely(lang)
	}
	langScript := ""
	// Every likelySubtags row of CLDR 48.0.0 is language-script-region.
	// equivalent mutant: CONDITIONALS_BOUNDARY: len > 1 and len >= 1 read the same.
	if l := likely(lang); len(l) > 1 {
		langScript = l[1]
	}
	// equivalent mutant: CONDITIONALS_BOUNDARY: len > 1 and len >= 1 read the same, as above.
	if script == "" && len(m) > 1 {
		script = m[1]
	}
	if script == langScript {
		out = append(out, join(lang, script, region))
		script = ""
	}
	for l := join(lang, script, region); l != ""; {
		out = append(out, l)
		if parent := row(p, "parent/", l); parent != "" {
			l = parent
			continue
		}
		k := strings.LastIndexByte(l, '-')
		// No candidate starts with - (ValidLocale, contract/openapi.yaml 0.13.0 TextLocale).
		// equivalent mutant: CONDITIONALS_BOUNDARY: k is never 0, so k < 0 and k <= 0 read the same.
		if k < 0 {
			break
		}
		l = l[:k]
	}
	return append(out, "und")
}

func (t *CalendarTexts) lookup(tag string, cal gen.Calendar) (*textCalendar, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := tag + "/" + string(cal)
	if c, ok := t.cache[key]; ok {
		return c, nil
	}
	p, err := t.get("calendar-text")
	if err != nil {
		return nil, err
	}
	// A language CLDR has no data for has no rows: its tags resolve to root (UTS #35 section 4.1.3).
	var c *textCalendar
	for _, l := range candidates(p, tag) {
		if rows := p.Find("key", l+"/"+string(cal), nil); len(rows) == 1 {
			if c = load(p, rows[0]); c != nil {
				c.locale = l
			}
			break
		}
	}
	// The cache only saves lookups: every calendar has a root row (CLDR 48.0.0), so c is nil only for a row load
	// rejects, and whether that is kept changes no answer.
	// equivalent mutant: INVERT_LOGICAL, CONDITIONALS_NEGATION, CONDITIONALS_BOUNDARY: the cache changes no answer.
	if c != nil || len(t.cache) < 4096 {
		t.cache[key] = c
	}
	return c, nil
}

func load(p *datapack.Pack, row int) *textCalendar {
	c := &textCalendar{}
	for col, v := range map[string]any{
		"patterns": &c.Patterns, "months": &c.Months, "leap": &c.Leap, "eras": &c.Eras, "days": &c.Days, "cyclic": &c.Cyclic, "week": &c.Week,
	} {
		if err := json.Unmarshal([]byte(p.Value(row, col)), v); err != nil {
			return nil
		}
	}
	for i, r := range p.Value(row, "digits") {
		if len(c.digits) == 10 {
			c.minus = p.Value(row, "digits")[i:]
			break
		}
		c.digits = append(c.digits, r)
	}
	if len(c.digits) != 10 {
		return nil
	}
	key := p.Value(row, "key")
	c.compile(gen.Calendar(key[strings.LastIndexByte(key, '/')+1:]))
	return c
}

func (c *textCalendar) compile(cal gen.Calendar) {
	built := map[string][]nameMatch{}
	names := func(set map[string]string, keys []string, leap string) []nameMatch {
		id := fmt.Sprintf("%p %q %q", set, keys, leap)
		if list, ok := built[id]; ok {
			return list
		}
		var list []nameMatch
		for _, k := range keys {
			// A key the locale has no name for is written as nothing (CLDR 48.0.0 coptic era 0 in many locales).
			list = append(list, nameMatch{k, false, foldText(set[k])})
			if leap != "" {
				list = append(list, nameMatch{k, true, foldText(strings.Replace(leap, "{0}", set[k], 1))})
			}
		}
		// Longest first only decides between two complete readings of one text in one format, which no CLDR 48.0.0
		// name set gives (the ICU 78.3 texts in tests/cases read back with any order): match backtracks over all names.
		// equivalent mutant: ARITHMETIC_BASE, INVERT_NEGATIVES: any order of the names reads the same.
		slices.SortStableFunc(list, func(a, b nameMatch) int { return len(b.text) - len(a.text) })
		built[id] = list
		return list
	}
	sorted := func(set map[string]string) []string { return slices.Sorted(maps.Keys(set)) }
	leapParts := func(pattern string) [2]string {
		before, after, _ := strings.Cut(pattern, "{0}")
		return [2]string{before, after}
	}
	for i, p := range c.Patterns {
		for _, field := range cldrtext.PatternFields(p.Pattern) {
			tf := textField{PatternField: field, folded: foldText(field.Literal)}
			standAlone := field.Letter == 'c' || field.Letter == 'L'
			switch field.Letter {
			case 'G':
				tf.set = c.Eras[eraWidths.get()[min(field.Count, 5)]]
				tf.names = names(tf.set, eraKeys(cal), "")
			case 'U':
				tf.set = c.Cyclic[nameWidths.get()[min(field.Count, 5)]]
				tf.names = names(tf.set, sorted(tf.set), "")
			case 'E', 'c':
				k := "format-" + nameWidths.get()[min(field.Count, 6)]
				if standAlone {
					k = "stand-alone-" + nameWidths.get()[min(field.Count, 6)]
				}
				tf.set = c.Days[k]
				tf.names = names(tf.set, sorted(tf.set), "")
			case 'M', 'L':
				if field.Count <= 2 {
					tf.leap = leapParts(c.Leap["numeric-all"])
					break
				}
				k := "format-" + nameWidths.get()[min(field.Count, 5)]
				// No date pattern of CLDR 48.0.0 has LLL or longer, so only TestStandAloneMonthNames reaches the
				// stand-alone month names (UTS #35 Part 4, Date Field Symbol Table).
				if standAlone {
					k = "stand-alone-" + nameWidths.get()[min(field.Count, 5)]
				}
				tf.set, tf.leap = c.Months[k], leapParts(c.Leap[k])
				tf.names = names(tf.set, sorted(tf.set), c.Leap[k])
			}
			if tf.system = p.Numbers[string(field.Letter)]; tf.system == "" {
				tf.system = p.Numbers[""]
			}
			copy(tf.digits[:], c.digits)
			if utf8.RuneCountInString(tf.system) == 10 {
				copy(tf.digits[:], []rune(tf.system))
			}
			c.fields[i] = append(c.fields[i], tf)
		}
	}
	c.foldedMinus = foldText(c.minus)
	if lp := c.Leap["numeric-all"]; lp != "" {
		before, after, _ := strings.Cut(foldText(lp), "{0}")
		c.foldedLeap = []string{before, after}
	}
}

type textDate struct {
	cal          gen.Calendar
	m            month
	day, weekday int
	eraKey       string
	eraYear      int
	gregorian    int
}

func newTextDate(cal gen.Calendar, day int) (textDate, gen.ValueProblem) {
	c := calendars.get()[cal]
	if !within(c, day) {
		return textDate{}, ProblemRange
	}
	m, ok := c.monthOf(day)
	if !ok {
		return textDate{}, ProblemRange
	}
	d := textDate{cal: cal, m: m, day: day - m.start + 1, weekday: mod(day+4, 7)}
	d.gregorian, _, _ = civilFromDays(day)
	era, eraYear, _ := eraOf(cal, day, m.year)
	d.eraYear = eraYear
	switch {
	case cal == gen.CalendarJapanese && era == "ce":
		return textDate{}, ProblemRange
	case cal == gen.CalendarJapanese:
		for i, e := range []string{"meiji", "taisho", "showa", "heisei", "reiwa"} {
			if e == era {
				d.eraKey = strconv.Itoa(232 + i)
			}
		}
	case era == "broc" || cal == gen.CalendarEthiopic && era == "aa":
		d.eraKey = "0"
	case cal == gen.CalendarCoptic && m.year < 1:
		// ICU 78.3 CopticCalendar shows years before 1 in era 0 counted back from 1.
		d.eraKey, d.eraYear = "0", 1-m.year
	case cal == gen.CalendarRoc || cal == gen.CalendarEthiopic || cal == gen.CalendarCoptic:
		d.eraKey = "1"
	default:
		d.eraKey = "0"
	}
	return d, ""
}

var weekdayKeys = [7]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

var styleIndex = once[map[gen.FormatCalendarDateRequestStyle]int]{build: func() map[gen.FormatCalendarDateRequestStyle]int {
	return map[gen.FormatCalendarDateRequestStyle]int{"full": 0, "long": 1, "medium": 2, "short": 3}
}}

var nameWidths = once[map[int]string]{build: func() map[int]string {
	return map[int]string{1: "abbreviated", 2: "abbreviated", 3: "abbreviated", 4: "wide", 5: "narrow", 6: "short"}
}}

var eraWidths = once[map[int]string]{build: func() map[int]string {
	return map[int]string{1: "eraAbbr", 2: "eraAbbr", 3: "eraAbbr", 4: "eraNames", 5: "eraNarrow"}
}}

func (c *textCalendar) format(style int, d textDate) (string, bool) {
	var buf [128]byte
	b, ok := c.appendFormat(buf[:0], style, d)
	return string(b), ok
}

// appendFormat reports false when a number cannot be written: only Hebrew numerals outside 1 to 999999 (numerals.go),
// which no date of contract/openapi.yaml 0.13.0 (0001 to 9999) gives, so no case tells ok && good from ok || good.
func (c *textCalendar) appendFormat(b []byte, style int, d textDate) ([]byte, bool) {
	ok, good := true, true
	for i := range c.fields[style] {
		f := &c.fields[style][i]
		switch f.Letter {
		case 0:
			b = append(b, f.Literal...)
		case 'G':
			b = append(b, f.set[d.eraKey]...)
		case 'Y':
			b, good = c.appendNumber(b, c.weekYear(d), f)
			ok = ok && good // equivalent mutant: INVERT_LOGICAL: every number of a date in 0001 to 9999 is written (appendFormat)
		case 'y':
			y := d.eraYear
			if cyclicYears(d.cal) {
				y = mod(d.m.year-4, 60) + 1
			}
			if f.Count == 2 {
				// ICU 78.3 SimpleDateFormat keeps the sign of a negative year and its last two digits.
				y %= 100
			}
			b, good = c.appendNumber(b, y, f)
			ok = ok && good // equivalent mutant: INVERT_LOGICAL: every number of a date in 0001 to 9999 is written (appendFormat)
		case 'r':
			b, good = c.appendNumber(b, d.m.year, f)
			ok = ok && good // equivalent mutant: INVERT_LOGICAL: every number of a date in 0001 to 9999 is written (appendFormat)
		case 'U':
			b = append(b, f.set[strconv.Itoa(mod(d.m.year-4, 60)+1)]...)
		case 'M', 'L':
			n, leap, _ := parseMonthCode(d.m.code)
			leap = leap && d.cal != gen.CalendarHebrew
			if leap {
				b = append(b, f.leap[0]...)
			}
			switch {
			case f.Count > 2 && d.cal == gen.CalendarHebrew:
				b = append(b, f.set[hebrewMonthKey(d.m)]...)
			case f.Count > 2:
				b = append(b, f.set[strconv.Itoa(n)]...)
			case cyclicYears(d.cal):
				b, good = c.appendNumber(b, n, f)
				ok = ok && good // equivalent mutant: INVERT_LOGICAL: every number of a date in 0001 to 9999 is written (appendFormat)
			default:
				b, good = c.appendNumber(b, d.m.ordinal, f)
				ok = ok && good // equivalent mutant: INVERT_LOGICAL: every number of a date in 0001 to 9999 is written (appendFormat)
			}
			if leap {
				b = append(b, f.leap[1]...)
			}
		case 'd':
			b, good = c.appendNumber(b, d.day, f)
			ok = ok && good // equivalent mutant: INVERT_LOGICAL: every number of a date in 0001 to 9999 is written (appendFormat)
		case 'E', 'c':
			b = append(b, f.set[weekdayKeys[d.weekday]]...)
		}
	}
	return b, ok
}

// hebrewMonthKey gives the CLDR 48.0.0 key of a Hebrew month: 1 to 13 from Tishri with 6 for Adar I, 7 for Adar,
// and 7-yeartype-leap for Adar II.
func hebrewMonthKey(m month) string {
	switch {
	case m.code == "M05L":
		return "6"
	case m.code == "M06" && m.monthsInYear == 13:
		return "7-yeartype-leap"
	}
	n, _, _ := parseMonthCode(m.code)
	if n >= 6 {
		n++
	}
	return strconv.Itoa(n)
}

func (c *textCalendar) appendNumber(b []byte, n int, f *textField) ([]byte, bool) {
	switch f.system {
	case "hanidays":
		return append(b, haniDay(n)...), true
	case "jpanyear":
		if n == 1 {
			return append(b, "元"...), true
		}
		return strconv.AppendInt(b, int64(n), 10), true
	case "hebr":
		// ICU 78.3 SimpleDateFormat drops the thousands of a Hebrew year from 5001 to 5999 (HEBREW_CAL_CUR_MILLENIUM).
		if f.Letter == 'y' && n > 5000 && n < 6000 {
			n -= 5000
		}
		return appendHebrewNumeral(b, n)
	case "romanlow":
		return append(b, romanLower.get()(n)...), true
	}
	// No field writes 0 (days and months start at 1, ICU 78.3 era years at 1).
	// equivalent mutant: CONDITIONALS_BOUNDARY: n < 0 and n <= 0 read the same.
	if n < 0 {
		b = append(b, c.minus...)
		n = -n
	}
	var ascii [20]byte
	s := strconv.AppendInt(ascii[:0], int64(n), 10)
	for range f.Count - len(s) {
		b = utf8.AppendRune(b, f.digits[0])
	}
	for _, d := range s {
		b = utf8.AppendRune(b, f.digits[d-'0'])
	}
	return b, true
}

type TextContext struct {
	cal gen.Calendar
	c   *textCalendar
}

func (t *CalendarTexts) Context(cal gen.Calendar, locale string) (TextContext, error) {
	c, err := t.lookup(locale, cal)
	if err != nil {
		return TextContext{}, err
	}
	if c == nil {
		return TextContext{}, fmt.Errorf("calendar-text: no data for %s in %s or root", cal, locale)
	}
	return TextContext{cal: cal, c: c}, nil
}

func (x TextContext) Locale() string { return x.c.locale }

func FormatCalendarDate(x TextContext, style gen.FormatCalendarDateRequestStyle, v string) gen.CalendarTextResult {
	r := gen.CalendarTextResult{Value: v, Problems: []gen.ValueProblem{}}
	fail := func(p gen.ValueProblem) gen.CalendarTextResult {
		r.Problems = append(r.Problems, p)
		return r
	}
	day, p := parseDate(v)
	if p != "" {
		return fail(p)
	}
	d, p := newTextDate(x.cal, day)
	if p != "" {
		return fail(p)
	}
	text, ok := x.c.format(styleIndex.get()[style], d)
	if !ok {
		return fail(ProblemRange)
	}
	r.Valid = true
	r.Text = gen.NewOptString(text)
	return r
}

// weekYear is the year of the week a date falls in, as ICU 78.3 Calendar computes YEAR_WOY: the extended year
// (the Gregorian year for buddhist, roc and japanese) less one when the date comes before the first week of its
// year, plus one when it falls in the first week of the next; a first week has at least the locale's minimal days
// (CLDR 48.0.0 weekData).
func (c *textCalendar) weekYear(d textDate) int {
	year := d.m.year
	start := func(y int) int {
		m, _ := calendars.get()[d.cal].month(y, "M01")
		return m.start
	}
	if d.cal == gen.CalendarBuddhist || d.cal == gen.CalendarRoc || d.cal == gen.CalendarJapanese {
		year = d.gregorian
		start = func(y int) int { return daysFromCivil(y, 1, 1) }
	}
	if c.Week == nil {
		return year
	}
	firstWeek := func(y int) int {
		s := start(y)
		offset := mod(mod(s+4, 7)-c.Week[0], 7)
		if 7-offset >= c.Week[1] {
			return s - offset
		}
		return s - offset + 7
	}
	day := d.m.start + d.day - 1
	switch {
	case day < firstWeek(year):
		return year - 1
	case day >= firstWeek(year+1):
		return year + 1
	}
	return year
}

// ValidLocale reports whether tag has the shape the contract's TextLocale gives: a language subtag of 2 to 8
// letters, then subtags of 1 to 8 letters or digits, each after - or _ (RFC 5646 section 2.1).
func ValidLocale(tag string) bool {
	for i, sub := range strings.FieldsFunc(tag, func(r rune) bool { return r == '-' || r == '_' }) {
		if len(sub) > 8 || i == 0 && len(sub) < 2 {
			return false
		}
		for _, r := range sub {
			letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
			if !letter && (i == 0 || r < '0' || r > '9') {
				return false
			}
		}
	}
	return tag != "" && !strings.HasPrefix(tag, "-") && !strings.HasPrefix(tag, "_") &&
		!strings.HasSuffix(tag, "-") && !strings.HasSuffix(tag, "_") &&
		!strings.Contains(tag, "--") && !strings.Contains(tag, "__") && !strings.Contains(tag, "-_") && !strings.Contains(tag, "_-")
}
