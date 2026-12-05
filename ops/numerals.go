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
	hebrewSpecial  = map[int]string{15: "ט״ו", 16: "ט״ז", 298: "רח״צ", 304: "ד״ש", 344: "שד״מ", 698: "תרח״צ", 744: "תשד״מ"}
)

// hebrewNumeral writes 1 to 999999 as CLDR 48.0.0 RBNF %hebrew does: geresh (׳) after a single letter, gershayim
// (״) before the last of several, thousands first with a geresh, whole thousands from 3000 as a number of
// thousands (ICU 78.3 writes 5000 as ה׳ אלפים); ok is false outside that range.
func hebrewNumeral(n int) (string, bool) {
	if s, ok := hebrewSpecial[n]; ok {
		return s, true
	}
	switch {
	case n < 1 || n > 999999:
		return "", false
	case n == 1000:
		return "אלף", true
	case n == 2000:
		return "אלפיים", true
	case n%1000 == 0:
		s, _ := hebrewNumeral(n / 1000)
		return s + " אלפים", true
	case n > 1000:
		k := n / 1000
		thousands, _ := hebrewNumeral(k)
		// CLDR 48.0.0 RBNF %%hebrew-thousands adds a geresh to 10 to 400 unless they are whole tens or hundreds, and to all
		// above.
		if k >= 10 && (k > 400 || k%10 != 0 && k < 100 || k%100 != 0 && k >= 100) {
			thousands += "׳"
		}
		rest, _ := hebrewNumeral(n % 1000)
		return thousands + rest, true
	}
	hundreds, rest := hebrewHundreds[n/100], n%100
	var letters string
	switch {
	case rest == 15 || rest == 16:
		return hundreds + hebrewSpecial[rest], true
	case rest == 0:
		letters = hundreds
	case rest == 80 && hundreds != "":
		// CLDR 48.0.0 RBNF %%hebrew-0-99 writes a final pe for 80 after hundreds.
		letters = hundreds + "ף"
	default:
		letters = hundreds + hebrewTens[rest/10] + hebrewUnits[rest%10]
	}
	r := []rune(letters)
	if len(r) == 1 {
		return letters + "׳", true
	}
	return string(r[:len(r)-1]) + "״" + string(r[len(r)-1]), true
}

var romanLower = func() func(int) string {
	ones := []string{"", "i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix"}
	tens := []string{"", "x", "xx", "xxx", "xl", "l", "lx", "lxx", "lxxx", "xc"}
	return func(n int) string { return tens[n/10%10] + ones[n%10] }
}()
