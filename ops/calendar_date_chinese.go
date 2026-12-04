package ops

import (
	"sort"

	"github.com/ZhijieGears/calendar/gen"
)

type chinese struct{}

type chineseYear struct {
	start, known, leap int
	lengths            uint32
}

func (y chineseYear) months() int {
	if y.leap > 0 {
		return 13
	}
	return 12
}

// code gives the month code of the k-th month of the year, from 0.
func (y chineseYear) code(k int) string {
	switch {
	case y.leap == 0 || k < y.leap:
		return monthCode(k+1, false)
	case k == y.leap:
		return monthCode(k, true)
	}
	return monthCode(k, false)
}

func (y chineseYear) length(k int) int { return 29 + int(y.lengths>>k&1) }

var chineseYearList = func() []chineseYear {
	out := make([]chineseYear, len(chineseYears))
	for i, v := range chineseYears {
		out[i] = chineseYear{
			start:   daysFromCivil(1901+i, 1, 1) + int(v>>17&0x3f),
			known:   int(v >> 23 & 0xf),
			leap:    int(v >> 13 & 0xf),
			lengths: v & 0x1fff,
		}
	}
	return out
}()

func (chinese) bounds() (int, int) {
	last := chineseYearList[len(chineseYearList)-1]
	end := last.start
	for k := range last.known {
		end += last.length(k)
	}
	return chineseYearList[0].start, end - 1
}

func chineseMonth(i, k, start int) month {
	y := chineseYearList[i]
	return month{year: 1901 + i, ordinal: k + 1, code: y.code(k), start: start, length: y.length(k), monthsInYear: y.months()}
}

func (chinese) monthOf(day int) (month, bool) {
	i := sort.Search(len(chineseYearList), func(i int) bool { return chineseYearList[i].start > day }) - 1
	y := chineseYearList[i]
	start := y.start
	for k := range y.known {
		if day < start+y.length(k) {
			return chineseMonth(i, k, start), true
		}
		start += y.length(k)
	}
	return month{}, false
}

func (chinese) month(year int, code string) (month, gen.ValueProblem) {
	i := year - 1901
	if i < 0 || i >= len(chineseYearList) {
		return month{}, ProblemRange
	}
	y := chineseYearList[i]
	start := y.start
	for k := range y.months() {
		if y.code(k) == code {
			if k >= y.known {
				return month{}, ProblemRange
			}
			return chineseMonth(i, k, start), ""
		}
		if k < y.known {
			start += y.length(k)
		}
	}
	return month{}, ProblemMonth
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

func chineseExtras(r *gen.CalendarDateResult, m month, day int) {
	r.CyclicYear = gen.NewOptString(heavenlyStems[mod(m.year-4, 10)] + earthlyBranches[mod(m.year-4, 12)])
	r.Zodiac = gen.NewOptCalendarDateResultZodiac(zodiacs[mod(m.year-4, 12)])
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
