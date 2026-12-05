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

type CalendarTexts struct {
	pack  *datapack.Pack
	mu    sync.Mutex
	cache map[string]*textCalendar
}

type textCalendar struct {
	cldrtext.CalendarText
	locale string
	digits []string
	minus  string
	fields [4][]cldrtext.PatternField
	folded struct {
		fields    [4][]parseField
		minus     string
		leapMonth []string
	}
}

type parseField struct {
	cldrtext.PatternField
	names  []nameMatch
	digits []string
	system string
}

type nameMatch struct {
	key  string
	leap bool
	text string
}

func NewCalendarTexts(p *datapack.Pack) (*CalendarTexts, error) {
	t := &CalendarTexts{pack: p, cache: map[string]*textCalendar{}}
	if t.row("likely/", "en") == "" {
		return nil, errNoLocales
	}
	return t, nil
}

func (t *CalendarTexts) row(prefix, k string) string {
	var buf [1]int
	if rows := t.pack.Find("key", prefix+k, buf[:0]); len(rows) == 1 {
		return t.pack.Value(rows[0], "patterns")
	}
	return ""
}

type textError string

func (e textError) Error() string { return string(e) }

const errNoLocales = textError("the calendar-text package has no likely subtags")

// candidates lists the locales to look up for a BCP 47 tag, as UTS #35 part 1 section 4.4 resolves bundles: the
// tag without extensions as given, then the tag with likely subtags added (the script left out where it is the
// language's likely one, as CLDR names its locales) and each of its parents (parentLocales, or the tag less its last
// subtag), down to root (und). zh-TW thus reads zh-Hant, not zh.
func (t *CalendarTexts) candidates(tag string) []string {
	parts := strings.Split(strings.ReplaceAll(tag, "_", "-"), "-")
	var lang, script, region string
	for i, p := range parts {
		if i > 0 && len(p) == 1 {
			// RFC 5646 section 2.2.6: a singleton starts an extension.
			break
		}
		switch {
		case i == 0:
			lang = strings.ToLower(p)
		case len(p) == 4 && script == "" && region == "":
			script = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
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
		if m := t.row("likely/", k); m != "" {
			return strings.Split(m, "-")
		}
		return nil
	}
	m := likely(join(lang, region))
	if m == nil {
		m = likely(lang)
	}
	langScript := ""
	if l := likely(lang); len(l) > 1 {
		langScript = l[1]
	}
	if script == "" && len(m) > 1 {
		script = m[1]
	}
	if script == langScript {
		script = ""
	}
	for l := join(lang, script, region); l != ""; {
		out = append(out, l)
		if p := t.row("parent/", l); p != "" {
			l = p
			continue
		}
		k := strings.LastIndexByte(l, '-')
		if k < 0 {
			break
		}
		l = l[:k]
	}
	return append(out, "und")
}

func (t *CalendarTexts) lookup(tag string, cal gen.Calendar) (*textCalendar, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := tag + "/" + string(cal)
	if c, ok := t.cache[key]; ok {
		return c, c != nil
	}
	var c *textCalendar
	for _, l := range t.candidates(tag) {
		if rows := t.pack.Find("key", l+"/"+string(cal), nil); len(rows) == 1 {
			if c = t.load(rows[0]); c != nil {
				c.locale = l
			}
			break
		}
	}
	if c != nil || len(t.cache) < 4096 {
		t.cache[key] = c
	}
	return c, c != nil
}

func (t *CalendarTexts) load(row int) *textCalendar {
	c := &textCalendar{}
	for col, v := range map[string]any{
		"patterns": &c.Patterns, "months": &c.Months, "leap": &c.Leap, "eras": &c.Eras, "days": &c.Days, "cyclic": &c.Cyclic, "week": &c.Week,
	} {
		if err := json.Unmarshal([]byte(t.pack.Value(row, col)), v); err != nil {
			return nil
		}
	}
	for i, r := range t.pack.Value(row, "digits") {
		if len(c.digits) == 10 {
			c.minus = t.pack.Value(row, "digits")[i:]
			break
		}
		c.digits = append(c.digits, string(r))
	}
	if len(c.digits) != 10 {
		return nil
	}
	for i, p := range c.Patterns {
		c.fields[i] = cldrtext.PatternFields(p.Pattern)
	}
	key := t.pack.Value(row, "key")
	c.fold(gen.Calendar(key[strings.LastIndexByte(key, '/')+1:]))
	return c
}

func (c *textCalendar) fold(cal gen.Calendar) {
	f := &c.folded
	names := func(set map[string]string, keys []string, leap string) []nameMatch {
		var list []nameMatch
		for _, k := range keys {
			// A key the locale has no name for is written as nothing (CLDR 48.0.0 coptic era 0 in many locales).
			list = append(list, nameMatch{k, false, foldText(set[k])})
			if leap != "" {
				list = append(list, nameMatch{k, true, foldText(strings.Replace(leap, "{0}", set[k], 1))})
			}
		}
		slices.SortStableFunc(list, func(a, b nameMatch) int { return len(b.text) - len(a.text) })
		return list
	}
	sorted := func(set map[string]string) []string { return slices.Sorted(maps.Keys(set)) }
	for i, fields := range c.fields {
		for _, field := range fields {
			pf := parseField{PatternField: field}
			pf.Literal = foldText(field.Literal)
			standAlone := field.Letter == 'c' || field.Letter == 'L'
			switch field.Letter {
			case 'G':
				pf.names = names(c.Eras[eraWidths[min(field.Count, 5)]], eraKeys(cal), "")
			case 'U':
				set := c.Cyclic[nameWidths[min(field.Count, 5)]]
				pf.names = names(set, sorted(set), "")
			case 'E', 'c':
				k := "format-" + nameWidths[min(field.Count, 6)]
				if standAlone {
					k = "stand-alone-" + nameWidths[min(field.Count, 6)]
				}
				pf.names = names(c.Days[k], sorted(c.Days[k]), "")
			case 'M', 'L':
				k := "format-" + nameWidths[min(field.Count, 5)]
				if standAlone {
					k = "stand-alone-" + nameWidths[min(field.Count, 5)]
				}
				pf.names = names(c.Months[k], sorted(c.Months[k]), c.Leap[k])
			}
			numbers := c.Patterns[i].Numbers
			if pf.system = numbers[string(field.Letter)]; pf.system == "" {
				pf.system = numbers[""]
			}
			pf.digits = c.digits
			if utf8.RuneCountInString(pf.system) == 10 {
				pf.digits = nil
				for _, r := range pf.system {
					pf.digits = append(pf.digits, string(r))
				}
			}
			f.fields[i] = append(f.fields[i], pf)
		}
	}
	f.minus = foldText(c.minus)
	if lp := c.Leap["numeric-all"]; lp != "" {
		before, after, _ := strings.Cut(foldText(lp), "{0}")
		f.leapMonth = []string{before, after}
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
	c := calendars[cal]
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

var styleIndex = map[gen.FormatCalendarDateRequestStyle]int{"full": 0, "long": 1, "medium": 2, "short": 3}

var nameWidths = map[int]string{1: "abbreviated", 2: "abbreviated", 3: "abbreviated", 4: "wide", 5: "narrow", 6: "short"}

var eraWidths = map[int]string{1: "eraAbbr", 2: "eraAbbr", 3: "eraAbbr", 4: "eraNames", 5: "eraNarrow"}

func (c *textCalendar) format(style int, d textDate) (string, bool) {
	var b strings.Builder
	b.Grow(3 * len(c.Patterns[style].Pattern))
	ok := true
	num := func(n, width int, system string, field byte) string {
		s, good := c.number(n, width, system, field)
		ok = ok && good
		return s
	}
	numbers := c.Patterns[style].Numbers
	for _, f := range c.fields[style] {
		system := numbers[string(f.Letter)]
		if system == "" {
			system = numbers[""]
		}
		switch f.Letter {
		case 0:
			b.WriteString(f.Literal)
		case 'G':
			b.WriteString(c.Eras[eraWidths[min(f.Count, 5)]][d.eraKey])
		case 'Y':
			b.WriteString(num(c.weekYear(d), f.Count, system, f.Letter))
		case 'y':
			y := d.eraYear
			if d.cal == gen.CalendarChinese {
				y = mod(d.m.year-4, 60) + 1
			}
			if f.Count == 2 {
				// ICU 78.3 SimpleDateFormat keeps the sign of a negative year and its last two digits.
				b.WriteString(num(y%100, 2, system, f.Letter))
			} else {
				b.WriteString(num(y, f.Count, system, f.Letter))
			}
		case 'r':
			b.WriteString(num(d.m.year, f.Count, system, f.Letter))
		case 'U':
			b.WriteString(c.Cyclic[nameWidths[min(f.Count, 5)]][strconv.Itoa(mod(d.m.year-4, 60)+1)])
		case 'M', 'L':
			b.WriteString(c.month(f, d, system, num))
		case 'd':
			b.WriteString(num(d.day, f.Count, system, f.Letter))
		case 'E', 'c':
			k := "format-" + nameWidths[min(f.Count, 6)]
			if f.Letter == 'c' {
				k = "stand-alone-" + nameWidths[min(f.Count, 6)]
			}
			b.WriteString(c.Days[k][weekdayKeys[d.weekday]])
		}
	}
	return b.String(), ok
}

func (c *textCalendar) month(f cldrtext.PatternField, d textDate, system string, num func(n, width int, system string, field byte) string) string {
	n, leap, _ := parseMonthCode(d.m.code)
	if d.cal == gen.CalendarHebrew {
		leap = false
	}
	if f.Count <= 2 {
		v := d.m.ordinal
		if d.cal == gen.CalendarChinese {
			v = n
		}
		text := num(v, f.Count, system, 'M')
		if leap {
			text = strings.Replace(c.Leap["numeric-all"], "{0}", text, 1)
		}
		return text
	}
	k := "format-" + nameWidths[min(f.Count, 5)]
	if f.Letter == 'L' {
		k = "stand-alone-" + nameWidths[min(f.Count, 5)]
	}
	key := strconv.Itoa(n)
	if d.cal == gen.CalendarHebrew {
		key = hebrewMonthKey(d.m)
	}
	text := c.Months[k][key]
	if leap {
		text = strings.Replace(c.Leap[k], "{0}", text, 1)
	}
	return text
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

func (c *textCalendar) number(n, width int, system string, field byte) (string, bool) {
	switch system {
	case "hanidays":
		return haniDay(n), true
	case "jpanyear":
		if n == 1 {
			return "元", true
		}
		return strconv.Itoa(n), true
	case "hebr":
		// ICU 78.3 SimpleDateFormat drops the thousands of a Hebrew year from 5001 to 5999 (HEBREW_CAL_CUR_MILLENIUM).
		if field == 'y' && n > 5000 && n < 6000 {
			n -= 5000
		}
		return hebrewNumeral(n)
	case "romanlow":
		return romanLower(n), true
	}
	digits := c.digits
	if utf8.RuneCountInString(system) == 10 {
		digits = digits[:0:0]
		for _, r := range system {
			digits = append(digits, string(r))
		}
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	var b strings.Builder
	if neg {
		b.WriteString(c.minus)
	}
	for i := range len(s) {
		b.WriteString(digits[s[i]-'0'])
	}
	return b.String(), true
}

type TextContext struct {
	cal gen.Calendar
	c   *textCalendar
}

func (t *CalendarTexts) Context(cal gen.Calendar, locale string) (TextContext, error) {
	c, ok := t.lookup(locale, cal)
	if !ok {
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
	text, ok := x.c.format(styleIndex[style], d)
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
		m, _ := calendars[d.cal].month(y, "M01")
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
