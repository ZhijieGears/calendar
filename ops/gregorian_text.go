package ops

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/cldrtext"
)

// gregorianText is the Gregorian calendar of one locale in the calendar-text package (cldr-json 48.0.0
// ca-gregorian.json and timeZoneNames.json): every name set, the week rules, the localized GMT format, the four date formats and the digits of
// the locale's default numbering system; patterns compiled on it are kept for the next request.
type gregorianText struct {
	locale   string
	digits   [10]rune
	months   map[string]map[string]string
	days     map[string]map[string]string
	eras     map[string]map[string]string
	quarters map[string]map[string]string
	periods  map[string]map[string]string
	week     [2]int
	zone     cldrtext.ZoneFormat
	styles   [4]cldrtext.TextPattern

	mu       sync.Mutex
	compiled map[string]*dateFormat
}

func loadGregorian(p *datapack.Pack, row int) (*gregorianText, error) {
	g := &gregorianText{compiled: map[string]*dateFormat{}}
	for col, v := range map[string]any{
		"patterns": &g.styles, "months": &g.months, "eras": &g.eras, "days": &g.days, "week": &g.week,
		"quarters": &g.quarters, "periods": &g.periods, "zone": &g.zone,
	} {
		if err := json.Unmarshal([]byte(p.Value(row, col)), v); err != nil {
			return nil, fmt.Errorf("calendar-text %s: %s: %w", p.Value(row, "key"), col, err)
		}
	}
	digits := []rune(p.Value(row, "digits"))
	if len(digits) < 10 {
		return nil, fmt.Errorf("calendar-text %s: digits %q", p.Value(row, "key"), string(digits))
	}
	copy(g.digits[:], digits)
	return g, nil
}

// Gregorian gives the Gregorian calendar of the locale a BCP 47 tag resolves to, as lookup does for the other
// calendars (UTS #35 part 1 section 4.4, down to root).
func (t *CalendarTexts) gregorian(tag string) (*gregorianText, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if g, ok := t.gregorians[tag]; ok {
		return g, nil
	}
	p, err := t.get("calendar-text")
	if err != nil {
		return nil, err
	}
	for _, l := range candidates(p, tag) {
		rows := p.Find("key", l+"/gregorian", nil)
		if len(rows) != 1 {
			continue
		}
		g, err := loadGregorian(p, rows[0])
		if err != nil {
			return nil, err
		}
		g.locale = l
		// A request names one locale (contract/openapi.yaml 0.14.0 TextLocale); 4096 tags bound the cache.
		if len(t.gregorians) < 4096 {
			t.gregorians[tag] = g
		}
		return g, nil
	}
	return nil, fmt.Errorf("calendar-text: no Gregorian data for %s or root", tag)
}

// The keywords of contract/openapi.yaml 0.14.0 DateTextFormat that are not patterns.
const formatISO = "iso8601"

var styleNames = []string{"full", "long", "medium", "short"}

// dateFormat is one format of contract/openapi.yaml 0.14.0 DateTextFormat compiled for a locale.
type dateFormat struct {
	text             string
	iso              bool
	fields           []dateField
	date, time, zone bool
	has              [128]bool
}

type dateField struct {
	letter  byte
	count   int
	literal string
	folded  string
	// system is "" for the locale's digits, or the algorithmic numbering system of a date format (CLDR 48.0.0 haw
	// short writes M in romanlow).
	system string
	digits [10]rune
	// set is the name set the field writes; names are the names it reads (contract/openapi.yaml 0.14.0
	// parseDateText, Names).
	set   map[string]string
	names []nameMatch
	// numeric marks a field read as a number. In a run of numeric fields with no literal between them (yyyyMMdd)
	// every field but the first reads exactly count digits, and the first reads what the others leave: rest is the
	// digits they take, and fixed is set on the others (contract/openapi.yaml 0.14.0 parseDateText).
	numeric bool
	fixed   bool
	rest    int
	// The localized GMT format (UTS #35 part 4 section 7.3) for reading O and ZZZZ: the folded prefix and suffix of
	// gmtFormat, and of each half of hourFormat the sign, the separator before minutes and the text after them.
	gmt  [2]string
	hour [2]offsetPattern
}

type offsetPattern struct{ sign, sep, after string }

// fieldGroups: the letters of contract/openapi.yaml 0.14.0 DateTextFormat by what they need of a value.
func fieldGroup(letter byte) (date, time, zone bool) {
	switch letter {
	case 'G', 'y', 'u', 'r', 'Y', 'w', 'W', 'Q', 'q', 'M', 'L', 'd', 'D', 'F', 'g', 'E', 'e', 'c':
		return true, false, false
	case 'a', 'h', 'H', 'K', 'k', 'm', 's', 'S', 'A':
		return false, true, false
	case 'X', 'x', 'Z', 'O':
		return false, false, true
	}
	return false, false, false
}

// unsupported gives why a letter is no field of contract/openapi.yaml 0.14.0 DateTextFormat.
func unsupported(letter byte) string {
	switch letter {
	case 'z', 'v', 'V':
		return "time zone names are not written or read; use X, x, Z or O"
	case 'b', 'B':
		return "flexible day periods are not written or read; use a"
	case 'U':
		return "cyclic years are not in the Gregorian calendar"
	}
	return "it is no date field of UTS #35 part 4 that the Gear writes"
}

// widths of the name sets by count, as UTS #35 part 4 (Date Field Symbol Table) gives them and ICU 78.3
// SimpleDateFormat writes them: names (M, L, Q, q at 3 or more; E, e, c), eras (G) and day periods (a).
func nameWidth(letter byte, count int) string {
	switch letter {
	case 'E', 'e', 'c':
		return [...]string{"abbreviated", "abbreviated", "abbreviated", "abbreviated", "wide", "narrow", "short"}[min(count, 6)]
	case 'G':
		return [...]string{"eraAbbr", "eraAbbr", "eraAbbr", "eraAbbr", "eraNames", "eraNarrow"}[min(count, 5)]
	case 'a':
		return [...]string{"abbreviated", "abbreviated", "abbreviated", "abbreviated", "wide", "narrow"}[min(count, 5)]
	}
	return [...]string{"abbreviated", "abbreviated", "abbreviated", "abbreviated", "wide", "narrow"}[min(count, 5)]
}

// nameField reports whether a field writes a name rather than a number (https://www.unicode.org/reports/tr35/tr35-dates.html#Date_Field_Symbol_Table).
func nameField(letter byte, count int) bool {
	switch letter {
	case 'G', 'E', 'a':
		return true
	case 'M', 'L', 'Q', 'q', 'e', 'c':
		return count >= 3
	}
	return false
}

type formatError string

func (e formatError) Error() string { return string(e) }

// openQuote reports an apostrophe that opens literal text and never closes it (UTS #35 part 4 section 8: ” is
// an apostrophe).
func openQuote(p string) bool {
	in := false
	for i := 0; i < len(p); i++ {
		if p[i] != '\'' {
			continue
		}
		if i+1 < len(p) && p[i+1] == '\'' {
			i++
			continue
		}
		in = !in
	}
	return in
}

// format compiles a format of a request (contract/openapi.yaml 0.14.0 DateTextFormat) for this locale; reading
// checks that a pattern fixes a date or a time (contract/openapi.yaml 0.14.0 parseDateText).
func (g *gregorianText) format(text string, reading bool) (*dateFormat, error) {
	key := text
	if reading {
		key = "r" + text
	}
	g.mu.Lock()
	f, ok := g.compiled[key]
	g.mu.Unlock()
	if ok {
		return f, nil
	}
	pattern, numbers := text, map[string]string(nil)
	if i := slices.Index(styleNames, text); i >= 0 {
		pattern, numbers = g.styles[i].Pattern, g.styles[i].Numbers
	}
	f, err := g.compile(text, pattern, numbers)
	if err == nil && reading {
		err = f.readable()
	}
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	// A request has at most 16 formats (contract/openapi.yaml 0.14.0 ParseDateTextRequest); 1024 bound the kept ones.
	if len(g.compiled) < 1024 {
		g.compiled[key] = f
	}
	g.mu.Unlock()
	return f, nil
}

func (g *gregorianText) compile(text, pattern string, numbers map[string]string) (*dateFormat, error) {
	if openQuote(pattern) {
		return nil, formatError(fmt.Sprintf("format %q: an apostrophe opens literal text that does not end", text))
	}
	f := &dateFormat{text: text}
	for _, pf := range cldrtext.PatternFields(pattern) {
		df := dateField{letter: pf.Letter, count: pf.Count, literal: pf.Literal, folded: foldText(pf.Literal)}
		if pf.Letter == 0 {
			f.fields = append(f.fields, df)
			continue
		}
		date, time, zone := fieldGroup(pf.Letter)
		if !date && !time && !zone {
			return nil, formatError(fmt.Sprintf("format %q: letter %c: %s", text, pf.Letter, unsupported(pf.Letter)))
		}
		f.date, f.time, f.zone = f.date || date, f.time || time, f.zone || zone
		f.has[pf.Letter] = true
		df.digits = g.digits
		if df.system = numbers[string(pf.Letter)]; df.system == "" {
			df.system = numbers[""]
		}
		g.names(&df)
		df.numeric = !nameField(pf.Letter, pf.Count) && !zone
		if pf.Letter == 'O' || pf.Letter == 'Z' && pf.Count == 4 {
			df.gmt, df.hour = g.gmtParts()
		}
		f.fields = append(f.fields, df)
	}
	// Runs of numeric fields (contract/openapi.yaml 0.14.0 parseDateText, Numbers).
	for i := 0; i < len(f.fields); i++ {
		if !f.fields[i].numeric {
			continue
		}
		j := i + 1
		for j < len(f.fields) && f.fields[j].numeric {
			f.fields[j].fixed = true
			f.fields[i].rest += f.fields[j].count
			j++
		}
		i = j - 1
	}
	return f, nil
}

// names sets the name set a field writes and the names it reads: up to four letters (six for a day of week) the
// abbreviated, wide and short names of both contexts, five the narrow ones (contract/openapi.yaml 0.14.0
// parseDateText, Names).
func (g *gregorianText) names(df *dateField) {
	if !nameField(df.letter, df.count) {
		return
	}
	var sets map[string]map[string]string
	standAlone := df.letter == 'L' || df.letter == 'q' || df.letter == 'c'
	switch df.letter {
	case 'G':
		df.set = g.eras[nameWidth('G', df.count)]
		widths := []string{"eraAbbr", "eraNames"}
		if df.count == 5 {
			widths = []string{"eraNarrow"}
		}
		for _, w := range widths {
			df.names = appendNames(df.names, g.eras[w])
		}
		sortNames(df.names)
		return
	case 'M', 'L':
		sets = g.months
	case 'Q', 'q':
		sets = g.quarters
	case 'E', 'e', 'c':
		sets = g.days
	case 'a':
		sets = g.periods
	}
	context := "format-"
	if standAlone {
		context = "stand-alone-"
	}
	df.set = sets[context+nameWidth(df.letter, df.count)]
	widths := []string{"abbreviated", "wide", "short"}
	if df.count == 5 {
		widths = []string{"narrow"}
	}
	for _, c := range []string{"format-", "stand-alone-"} {
		for _, w := range widths {
			df.names = appendNames(df.names, sets[c+w])
		}
	}
	sortNames(df.names)
}

func appendNames(list []nameMatch, set map[string]string) []nameMatch {
	for k, v := range set {
		if n := (nameMatch{key: k, text: foldText(v)}); v != "" && !slices.Contains(list, n) {
			list = append(list, n)
		}
	}
	return list
}

func sortNames(list []nameMatch) {
	slices.SortFunc(list, func(a, b nameMatch) int {
		if d := len(b.text) - len(a.text); d != 0 {
			return d
		}
		return strings.Compare(a.text+"\x00"+a.key, b.text+"\x00"+b.key)
	})
}

// gmtParts splits the localized GMT format (UTS #35 part 4 section 7.3): gmtFormat around {0}, and each half of
// hourFormat ("+HH:mm;-HH:mm") into the sign before the hours, the separator between hours and minutes and the
// text after the minutes, all folded.
func (g *gregorianText) gmtParts() (gmt [2]string, hour [2]offsetPattern) {
	before, after, _ := strings.Cut(g.zone.GMT, "{0}")
	gmt = [2]string{foldText(before), foldText(after)}
	pos, neg, _ := strings.Cut(g.zone.Hour, ";")
	for i, p := range []string{pos, neg} {
		h := strings.IndexByte(p, 'H')
		m := strings.Index(p, "mm")
		if h < 0 || m < h {
			continue
		}
		hEnd := h + 1
		for hEnd < len(p) && p[hEnd] == 'H' {
			hEnd++
		}
		hour[i] = offsetPattern{sign: foldText(p[:h]), sep: foldText(p[hEnd:m]), after: foldText(p[m+2:])}
	}
	return gmt, hour
}

// readable checks that a pattern read gives a date or a time (contract/openapi.yaml 0.14.0 parseDateText, What a
// reading gives).
func (f *dateFormat) readable() error {
	h := &f.has
	if f.text == formatISO {
		return nil
	}
	year := h['y'] || h['u'] || h['r']
	fullDate := year && (h['M'] || h['L']) && h['d'] || year && h['D'] || h['Y'] && h['w'] && (h['E'] || h['e'] || h['c']) || h['g']
	hour := h['H'] || h['k'] || h['A'] || (h['h'] || h['K']) && h['a']
	switch {
	case (h['h'] || h['K']) && !h['a']:
		return formatError(fmt.Sprintf("format %q: h and K need a (AM or PM) to give an hour", f.text))
	case f.date && !fullDate:
		return formatError(fmt.Sprintf("format %q: its date fields give no date: a reading needs yMd, yD, Ywe or g", f.text))
	case f.time && !hour:
		return formatError(fmt.Sprintf("format %q: its time fields give no hour: a reading needs H, k, A, or h or K with a", f.text))
	case !f.date && !f.time:
		return formatError(fmt.Sprintf("format %q gives neither a date nor a time", f.text))
	}
	return nil
}

type DateTextFormats struct {
	g       *gregorianText
	formats []*dateFormat
}

// Locale is the CLDR locale whose data the formats use, empty when they are all iso8601 (contract/openapi.yaml
// 0.14.0 parseDateText locale).
func (x DateTextFormats) Locale() string {
	if x.g == nil {
		return ""
	}
	return x.g.locale
}

// ErrNoLocale is a request whose formats need a locale and that names none (contract/openapi.yaml 0.14.0
// FormatDateTextRequest and ParseDateTextRequest).
var ErrNoLocale = errors.New("a format other than iso8601 needs a locale")

// DateTextFormats compiles the formats of a request for the locale; a format error is an invalid request
// (contract/openapi.yaml 0.14.0 DateTextFormat).
func (t *CalendarTexts) DateTextFormats(locale string, hasLocale bool, formats []string, reading bool) (DateTextFormats, error) {
	var x DateTextFormats
	for _, text := range formats {
		if text == formatISO {
			x.formats = append(x.formats, &dateFormat{text: formatISO, iso: true, date: true, time: true, zone: true})
			continue
		}
		if !hasLocale {
			return x, ErrNoLocale
		}
		if x.g == nil {
			g, err := t.gregorian(locale)
			if err != nil {
				return x, err
			}
			x.g = g
		}
		f, err := x.g.format(text, reading)
		if err != nil {
			return x, err
		}
		x.formats = append(x.formats, f)
	}
	return x, nil
}

func IsFormatError(err error) bool {
	var f formatError
	return errors.As(err, &f) || errors.Is(err, ErrNoLocale)
}
