package ops

import "github.com/ZhijieGears/calendar/gen"

// Eras and era years after the TC39 Intl Era and Month Code proposal (https://tc39.es/proposal-intl-era-monthcode/,
// tables 2 and 4): an epoch era counts the arithmetic year, an inverse era counts 1 - year, an offset era counts
// year - offset + 1.

type japaneseEra struct {
	code   string
	offset int
	since  int
}

func eraOf(cal gen.Calendar, day, year int) (code string, eraYear int, ok bool) {
	switch cal {
	case gen.CalendarChinese, gen.CalendarDangi:
		return "", 0, false
	case gen.CalendarHebrew, gen.CalendarCoptic:
		return "am", year, true
	case gen.CalendarIslamicUmalqura, gen.CalendarIslamicCivil, gen.CalendarIslamicTbla:
		return "ah", year, true
	case gen.CalendarPersian:
		return "ap", year, true
	case gen.CalendarBuddhist:
		return "be", year, true
	case gen.CalendarIndian:
		return "shaka", year, true
	case gen.CalendarEthioaa:
		return "aa", year, true
	case gen.CalendarEthiopic:
		if year < 1 {
			return "aa", year + 5500, true
		}
		return "am", year, true
	case gen.CalendarRoc:
		if year < 1 {
			return "broc", 1 - year, true
		}
		return "roc", year, true
	case gen.CalendarJapanese:
		for _, e := range japaneseEras.get() {
			if day >= e.since {
				return e.code, year - e.offset + 1, true
			}
		}
		return "ce", year, true
	}
	return "", 0, false
}

// The start dates are those of CLDR 48 supplemental calendarData, japanese eras 232 to 236
// (https://github.com/unicode-org/cldr/blob/release-48/common/supplemental/supplementalData.xml); Meiji counts from
// 1873, when Japan took up the Gregorian calendar, as in the TC39 proposal (https://tc39.es/proposal-intl-era-monthcode/).
var japaneseEras = once[[]japaneseEra]{build: func() []japaneseEra {
	return []japaneseEra{
		{"reiwa", 2019, daysFromCivil(2019, 5, 1)},
		{"heisei", 1989, daysFromCivil(1989, 1, 8)},
		{"showa", 1926, daysFromCivil(1926, 12, 25)},
		{"taisho", 1912, daysFromCivil(1912, 7, 30)},
		{"meiji", 1868, daysFromCivil(1873, 1, 1)},
	}
}}

func yearOfEra(cal gen.Calendar, code string, eraYear int) (int, bool) {
	switch {
	case cal == gen.CalendarEthiopic && code == "aa":
		return eraYear - 5500, true
	case cal == gen.CalendarRoc && code == "broc":
		return 1 - eraYear, true
	case cal == gen.CalendarJapanese:
		for _, e := range japaneseEras.get() {
			if e.code == code {
				return e.offset + eraYear - 1, true
			}
		}
	}
	own, _, ok := eraOf(cal, maxDay, 1)
	return eraYear, ok && code == own || cal == gen.CalendarJapanese && code == "ce"
}
