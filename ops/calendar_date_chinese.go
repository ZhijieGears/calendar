package ops

import (
	"sort"

	"github.com/ZhijieGears/calendar/gen"
)

type lunisolar struct{ years []lunarYear }

type lunarYear struct {
	start, known, leap int
	lengths            uint32
}

func (y lunarYear) months() int {
	if y.leap > 0 {
		return 13
	}
	return 12
}

func (y lunarYear) code(k int) string {
	switch {
	case y.leap == 0 || k < y.leap:
		return monthCode(k+1, false)
	case k == y.leap:
		return monthCode(k, true)
	}
	return monthCode(k, false)
}

func (y lunarYear) length(k int) int { return 29 + int(y.lengths>>k&1) }

func newLunisolar(table []uint32) lunisolar {
	out := make([]lunarYear, len(table))
	for i, v := range table {
		out[i] = lunarYear{
			start:   daysFromCivil(1901+i, 1, 1) + int(v>>17&0x3f),
			known:   int(v >> 23 & 0xf),
			leap:    int(v >> 13 & 0xf),
			lengths: v & 0x1fff,
		}
	}
	return lunisolar{out}
}

var (
	chineseCalendar = once[lunisolar]{build: func() lunisolar { return newLunisolar(chineseYears[:]) }}
	dangiCalendar   = once[lunisolar]{build: func() lunisolar { return newLunisolar(dangiYears[:]) }}
)

func (c lunisolar) bounds() (int, int) {
	last := c.years[len(c.years)-1]
	end := last.start
	for k := range last.known {
		end += last.length(k)
	}
	return c.years[0].start, end - 1
}

func (c lunisolar) monthAt(i, k, start int) month {
	y := c.years[i]
	return month{year: 1901 + i, ordinal: k + 1, code: y.code(k), start: start, length: y.length(k), monthsInYear: y.months()}
}

func (c lunisolar) monthOf(day int) (month, bool) {
	i := sort.Search(len(c.years), func(i int) bool { return c.years[i].start > day }) - 1
	y := c.years[i]
	start := y.start
	for k := range y.known {
		if day < start+y.length(k) {
			return c.monthAt(i, k, start), true
		}
		start += y.length(k)
	}
	return month{}, false
}

func (c lunisolar) month(year int, code string) (month, gen.ValueProblem) {
	i := year - 1901
	if i < 0 || i >= len(c.years) {
		return month{}, ProblemRange
	}
	y := c.years[i]
	start := y.start
	for k := range y.months() {
		if y.code(k) == code {
			if k >= y.known {
				return month{}, ProblemRange
			}
			return c.monthAt(i, k, start), ""
		}
		if k < y.known {
			start += y.length(k)
		}
	}
	return month{}, ProblemMonth
}

// The TC39 Intl Era and Month Code proposal (https://tc39.es/proposal-intl-era-monthcode/) gives chinese and dangi
// no era; their years are named in the 60-year cycle.
func cyclicYears(cal gen.Calendar) bool {
	return cal == gen.CalendarChinese || cal == gen.CalendarDangi
}

var (
	heavenlyStems   = []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}
	earthlyBranches = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}
	zodiacs         = []gen.CalendarDateResultZodiac{
		gen.CalendarDateResultZodiacRat, gen.CalendarDateResultZodiacOx, gen.CalendarDateResultZodiacTiger,
		gen.CalendarDateResultZodiacRabbit, gen.CalendarDateResultZodiacDragon, gen.CalendarDateResultZodiacSnake,
		gen.CalendarDateResultZodiacHorse, gen.CalendarDateResultZodiacGoat, gen.CalendarDateResultZodiacMonkey,
		gen.CalendarDateResultZodiacRooster, gen.CalendarDateResultZodiacDog, gen.CalendarDateResultZodiacPig,
	}
	lunarMonthNames = []string{"正", "二", "三", "四", "五", "六", "七", "八", "九", "十", "十一", "十二"}
	lunarDayNames   = []string{
		"初一", "初二", "初三", "初四", "初五", "初六", "初七", "初八", "初九", "初十",
		"十一", "十二", "十三", "十四", "十五", "十六", "十七", "十八", "十九", "二十",
		"廿一", "廿二", "廿三", "廿四", "廿五", "廿六", "廿七", "廿八", "廿九", "三十",
	}
)

func cyclicExtras(r *gen.CalendarDateResult, m month) {
	r.CyclicYear = gen.NewOptString(heavenlyStems[mod(m.year-4, 10)] + earthlyBranches[mod(m.year-4, 12)])
	r.Zodiac = gen.NewOptCalendarDateResultZodiac(zodiacs[mod(m.year-4, 12)])
}

func chineseExtras(r *gen.CalendarDateResult, m month, day int) {
	n, leap, _ := parseMonthCode(m.code)
	text := lunarMonthNames[n-1] + "月" + lunarDayNames[day-m.start]
	if leap {
		text = "闰" + text
	}
	r.Text = gen.NewOptString(text)
	y, mo, d := civilFromDays(day)
	if y >= 1901 && y <= 2100 {
		for _, k := range []int{2 * (mo - 1), 2*(mo-1) + 1} {
			if int(solarTermDays[y-1901][k]) == d {
				r.SolarTerm = gen.NewOptString(solarTermNames[k])
			}
		}
	}
}
