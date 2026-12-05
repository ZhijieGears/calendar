package compare

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/6tail/lunar-go/calendar"
	lofanmilunar "github.com/Lofanmi/chinese-calendar-golang/lunar"
	lofanmiterm "github.com/Lofanmi/chinese-calendar-golang/solarterm"
	klc "github.com/chunghha/go-klc"
	carbonhebrew "github.com/dromara/carbon/v2/calendar/hebrew"
	carbonlunar "github.com/dromara/carbon/v2/calendar/lunar"
	carbonpersian "github.com/dromara/carbon/v2/calendar/persian"
	"github.com/hablullah/go-hijri"
	jalaali "github.com/jalaali/go-jalaali"
	"github.com/mshafiee/jalali"
	ptime "github.com/yaa110/go-persian-calendar"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

type Candidate struct {
	Name      string
	Prepare   func(in Input) func() string
	Footprint string
}

func byValue(f func(v string) string) func(Input) func() string {
	return func(in Input) func() string { return func() string { return f(in.Value) } }
}

const Own = "自己写"

type Part struct {
	Name       string
	Inputs     func() []Input
	Candidates []Candidate
}

func own(cal gen.Calendar) func(string) string {
	return func(v string) string {
		r := ops.ToCalendarDate(cal, v)
		return answer(r.Year.Value, r.MonthCode.Value, r.Day.Value)
	}
}

func parse(v string) time.Time {
	t, _ := time.Parse(time.DateOnly, v)
	return t
}

func chineseCode(month int, leap bool) string {
	if leap {
		return fmt.Sprintf("M%02dL", month)
	}
	return fmt.Sprintf("M%02d", month)
}

// dromara/carbon v2.7.2 numbers Hebrew months from Nisan (1) to Adar II (13).
func hebrewCode(month int, leap bool) string {
	switch {
	case month == 13:
		return "M06"
	case month == 12 && leap:
		return "M05L"
	case month >= 7:
		return fmt.Sprintf("M%02d", month-6)
	}
	return fmt.Sprintf("M%02d", month+6)
}

func yearOf(v string) int {
	y, _ := strconv.Atoi(v)
	return y
}

func ownTerms(v string) string {
	r := ops.SolarTerms(yearOf(v))
	out := make([]string, len(r.Terms))
	for i, t := range r.Terms {
		out[i] = t.Date.Format(time.DateOnly)
	}
	return strings.Join(out, " ")
}

var cst = time.FixedZone("UTC+8", 8*3600)

// 6tail/lunar-go v1.4.7 lists the solar terms of a lunar year, which spans two Gregorian years.
func lunarGoTerms(v string) string {
	y := yearOf(v)
	seen := map[string]bool{}
	for _, m := range []int{1, 7, 12} {
		for _, s := range calendar.NewSolarFromYmd(y, m, 15).GetLunar().GetJieQiTable() {
			if s.GetYear() == y {
				seen[fmt.Sprintf("%04d-%02d-%02d", s.GetYear(), s.GetMonth(), s.GetDay())] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

// Lofanmi/chinese-calendar-golang v0.0.0-20250312143717-353343ff62ba stores the solar terms as Beijing time
// but reads them in time.Local (solarterm.getTimestamp).
func lofanmiTerms(v string) string {
	t := time.Date(yearOf(v), 1, 1, 0, 0, 0, 0, time.Local)
	_, next := lofanmiterm.CalcSolarterm(&t)
	var out []string
	for next != nil && next.Time().Year() == yearOf(v) {
		out = append(out, next.Time().Format(time.DateOnly))
		next = next.Next()
	}
	return strings.Join(out, " ")
}

var Parts = []Part{
	{"农历", chineseInputs, []Candidate{
		{Own, byValue(own(gen.CalendarChinese)), "own"},
		{"6tail/lunar-go", byValue(func(v string) string {
			t := parse(v)
			l := calendar.NewSolarFromYmd(t.Year(), int(t.Month()), t.Day()).GetLunar()
			m := l.GetMonth()
			return answer(l.GetYear(), chineseCode(max(m, -m), m < 0), l.GetDay())
		}), "lunar-go"},
		{"dromara/carbon lunar", byValue(func(v string) string {
			l := carbonlunar.FromStdTime(parse(v))
			if l.Error != nil {
				return ""
			}
			return answer(l.Year(), chineseCode(l.Month(), l.IsLeapMonth()), l.Day())
		}), "carbon-lunar"},
		{"Lofanmi/chinese-calendar-golang", byValue(func(v string) string {
			t := parse(v)
			y, m, d, leap := lofanmilunar.FromSolarTimestamp(time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, cst).Unix())
			return answer(int(y), chineseCode(int(m), leap), int(d))
		}), "lofanmi"},
	}},
	{"朝鲜历", dangiInputs, []Candidate{
		{Own, byValue(own(gen.CalendarDangi)), "own"},
		{"chunghha/go-klc", byValue(func(v string) string {
			t := parse(v)
			if !klc.SetSolarDate(t.Year(), int(t.Month()), t.Day()) {
				return ""
			}
			return answer(klc.GetLunarYear(), chineseCode(klc.GetLunarMonth(), klc.IsIntercalation()), klc.GetLunarDay())
		}), "go-klc"},
	}},
	{"节气", solarTermInputs, []Candidate{
		{Own, byValue(ownTerms), "own"},
		{"6tail/lunar-go", byValue(lunarGoTerms), "lunar-go"},
		{"Lofanmi/chinese-calendar-golang", byValue(lofanmiTerms), "lofanmi"},
	}},
	{"伊斯兰历（乌姆库拉）", ummalquraInputs, []Candidate{
		{Own, byValue(own(gen.CalendarIslamicUmalqura)), "own"},
		{"hablullah/go-hijri umm al-qura", byValue(func(v string) string {
			d, err := hijri.CreateUmmAlQuraDate(parse(v))
			if err != nil {
				return ""
			}
			return answer(int(d.Year), fmt.Sprintf("M%02d", d.Month), int(d.Day))
		}), "go-hijri"},
	}},
	{"伊斯兰历（表格历）", func() []Input { return caseInputs("islamic-civil") }, []Candidate{
		{Own, byValue(own(gen.CalendarIslamicCivil)), "own"},
		{"hablullah/go-hijri", byValue(func(v string) string {
			d, err := hijri.CreateHijriDate(parse(v), hijri.Default)
			if err != nil {
				return ""
			}
			return answer(int(d.Year), fmt.Sprintf("M%02d", d.Month), int(d.Day))
		}), "go-hijri"},
	}},
	{"希伯来历", hebrewInputs, []Candidate{
		{Own, byValue(own(gen.CalendarHebrew)), "own"},
		{"dromara/carbon hebrew", byValue(func(v string) string {
			h := carbonhebrew.FromStdTime(parse(v))
			return answer(h.Year(), hebrewCode(h.Month(), h.IsLeapYear()), h.Day())
		}), "carbon-hebrew"},
	}},
	{"波斯历", persianInputs, []Candidate{
		{Own, byValue(own(gen.CalendarPersian)), "own"},
		{"jalaali/go-jalaali", byValue(func(v string) string {
			t := parse(v)
			y, m, d, err := jalaali.ToJalaali(t.Year(), t.Month(), t.Day())
			if err != nil {
				return ""
			}
			return answer(y, fmt.Sprintf("M%02d", int(m)), d)
		}), "go-jalaali"},
		{"yaa110/go-persian-calendar", byValue(func(v string) string {
			p := ptime.New(parse(v))
			return answer(p.Year(), fmt.Sprintf("M%02d", int(p.Month())), p.Day())
		}), "go-persian-calendar"},
		{"mshafiee/jalali", byValue(func(v string) string {
			j := jalali.ToJalali(parse(v))
			return answer(j.Year(), fmt.Sprintf("M%02d", int(j.Month())), j.Day())
		}), "mshafiee-jalali"},
		{"dromara/carbon persian", byValue(func(v string) string {
			p := carbonpersian.FromStdTime(parse(v))
			return answer(p.Year(), fmt.Sprintf("M%02d", p.Month()), p.Day())
		}), "carbon-persian"},
	}},
}

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

func init() {
	Parts = slices.Concat(Parts, periodParts, holidayParts, recurrenceParts, cardParts, relativeParts, zoneParts, eraParts, textParts)
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}
