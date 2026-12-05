package ops

import "strings"

// The algorithmic numbering systems that CLDR 48 date patterns name, after the CLDR 48 RBNF rules
// (https://github.com/unicode-org/cldr/tree/release-48/common/rbnf): hanidays (zh %spellout-numbering-days),
// hebr (root %hebrew) and romanlow (root %roman-lower).

var haniDigits = []string{"〇", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

func haniNumber(n int) string {
	switch {
	case n < 10:
		return haniDigits[n]
	case n < 20:
		return "十" + strings.TrimPrefix(haniNumber(n%10), "〇")
	}
	s := haniDigits[n/10] + "十"
	if n%10 != 0 {
		s += haniDigits[n%10]
	}
	return s
}

func haniDay(n int) string {
	switch {
	case n <= 10:
		return "初" + haniNumber(n)
	case n <= 20 || n%10 == 0:
		return haniNumber(n)
	case n < 30:
		return "廿" + haniDigits[n%10]
	}
	return "丗" + haniDigits[n%10]
}

var (
	hebrewUnits = []string{"", "א", "ב", "ג", "ד", "ה", "ו", "ז", "ח", "ט"}
	hebrewTens  = []string{"", "י", "כ", "ל", "מ", "נ", "ס", "ע", "פ", "צ"}
	// The hundreds before the last two digits (CLDR 48.0.0 RBNF %%hebrew-item-hundreds).
	hebrewHundreds = []string{"", "ק", "ר", "ש", "ת", "תק", "תר", "תש", "תת", "תתק"}
	hebrewSpecial  = once[map[int]string]{build: func() map[int]string {
		return map[int]string{15: "ט״ו", 16: "ט״ז", 298: "רח״צ", 304: "ד״ש", 344: "שד״מ", 698: "תרח״צ", 744: "תשד״מ"}
	}}
)

// hebrewNumeral writes 1 to 999999 as CLDR 48.0.0 RBNF %hebrew does: geresh (׳) after a single letter, gershayim
// (״) before the last of several, thousands first with a geresh, whole thousands from 3000 as a number of
// thousands (ICU 78.3 writes 5000 as ה׳ אלפים); ok is false outside that range.
func hebrewNumeral(n int) (string, bool) {
	b, ok := appendHebrewNumeral(nil, n)
	return string(b), ok
}

func appendHebrewNumeral(b []byte, n int) ([]byte, bool) {
	if s, ok := hebrewSpecial.get()[n]; ok {
		return append(b, s...), true
	}
	switch {
	case n < 1 || n > 999999:
		return b, false
	case n == 1000:
		return append(b, "אלף"...), true
	case n == 2000:
		return append(b, "אלפיים"...), true
	case n%1000 == 0:
		b, _ = appendHebrewNumeral(b, n/1000)
		return append(b, " אלפים"...), true
	case n > 1000:
		k := n / 1000
		b, _ = appendHebrewNumeral(b, k)
		// CLDR 48.0.0 RBNF %%hebrew-thousands adds a geresh to 10 to 400 unless they are whole tens or hundreds, and to all
		// above.
		if k >= 10 && (k > 400 || k%10 != 0 && k < 100 || k%100 != 0 && k >= 100) {
			b = append(b, "׳"...)
		}
		return appendHebrewNumeral(b, n%1000)
	}
	hundreds, rest := hebrewHundreds[n/100], n%100
	if rest == 15 || rest == 16 {
		return append(append(b, hundreds...), hebrewSpecial.get()[rest]...), true
	}
	var buf [16]byte
	letters := append(buf[:0], hundreds...)
	switch {
	case rest == 80 && hundreds != "":
		// CLDR 48.0.0 RBNF %%hebrew-0-99 writes a final pe for 80 after hundreds.
		letters = append(letters, "ף"...)
	case rest != 0:
		letters = append(append(letters, hebrewTens[rest/10]...), hebrewUnits[rest%10]...)
	}
	// Every Hebrew letter takes two bytes in UTF-8 (U+05D0 to U+05EA, https://www.unicode.org/charts/PDF/U0590.pdf).
	if len(letters) == 2 {
		return append(append(b, letters...), "׳"...), true
	}
	last := len(letters) - 2
	return append(append(append(b, letters[:last]...), "״"...), letters[last:]...), true
}

var romanLower = once[func(int) string]{build: func() func(int) string {
	ones := []string{"", "i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix"}
	tens := []string{"", "x", "xx", "xxx", "xl", "l", "lx", "lxx", "lxxx", "xc"}
	return func(n int) string { return tens[n/10%10] + ones[n%10] }
}}
