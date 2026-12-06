package ops

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ZhijieGears/calendar/gen"
)

func sourceLines(t *testing.T, name string) [][]string {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "tests", "sources", name))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var out [][]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := sc.Text(); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, strings.Fields(l))
		}
	}
	return out
}

func atoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func dayBefore(date string) string {
	d, _ := parseDate(date)
	return toTime(d - 1).Format("2006-01-02")
}

func checkMonthStarts(t *testing.T, cal gen.Calendar, starts [][3]string) {
	t.Helper()
	for i, s := range starts {
		date, year, code := s[0], atoi(t, s[1]), s[2]
		got := ToCalendarDate(cal, date)
		if !got.Valid || got.Year.Value != year || got.MonthCode.Value != code || got.Day.Value != 1 {
			t.Errorf("%s %s: got %d %s %d %v", cal, date, got.Year.Value, got.MonthCode.Value, got.Day.Value, got.Problems)
		}
		back := FromCalendarDate(cal, gen.CalendarDate{Year: gen.NewOptInt(year), MonthCode: code, Day: 1})
		if !back.Valid || back.Date.Value.Format("2006-01-02") != date {
			t.Errorf("%s %d %s 1: got %v %v, want %s", cal, year, code, back.Date.Value, back.Problems, date)
		}
		if i > 0 {
			prev := ToCalendarDate(cal, dayBefore(date))
			if prev.Day.Value != prev.DaysInMonth.Value || prev.MonthCode.Value != starts[i-1][2] {
				t.Errorf("%s %s: day before is %s %d of %d", cal, date, prev.MonthCode.Value, prev.Day.Value, prev.DaysInMonth.Value)
			}
		}
	}
}

func TestChineseMonthsAgainstHKO(t *testing.T) {
	var starts [][3]string
	for _, r := range sourceLines(t, "hko-lunar-months.txt") {
		starts = append(starts, [3]string{r[0], r[1], r[2]})
	}
	last := starts[len(starts)-1]
	checkMonthStarts(t, gen.CalendarChinese, starts[:len(starts)-1])
	if got := ToCalendarDate(gen.CalendarChinese, last[0]); got.Valid {
		t.Errorf("%s: the length of this month is not published, got %v", last[0], got)
	}
}

func TestDangiMonthsAgainstICU(t *testing.T) {
	var starts [][3]string
	for _, r := range sourceLines(t, "icu-dangi-months.txt") {
		starts = append(starts, [3]string{r[0], r[1], r[2]})
	}
	last := starts[len(starts)-1]
	checkMonthStarts(t, gen.CalendarDangi, starts[:len(starts)-1])
	if got := ToCalendarDate(gen.CalendarDangi, last[0]); got.Valid {
		t.Errorf("%s: lunar year %s is out of range, got %v", last[0], last[1], got)
	}
	if got := ToCalendarDate(gen.CalendarDangi, dayBefore(last[0])); !got.Valid {
		t.Errorf("%s: the last day of lunar year 2100 is in range, got %v", dayBefore(last[0]), got.Problems)
	}
}

func TestSolarTermsAgainstHKO(t *testing.T) {
	for _, r := range sourceLines(t, "hko-solar-terms.txt") {
		got := SolarTerms(atoi(t, r[0]))
		for k, md := range r[1:] {
			if want := r[0] + "-" + md; got.Terms[k].Date.Format("2006-01-02") != want {
				t.Errorf("%s %s: got %s, want %s", r[0], solarTermNames[k], got.Terms[k].Date.Format("2006-01-02"), want)
			}
			if day := ToCalendarDate(gen.CalendarChinese, r[0]+"-"+md); day.Valid && day.SolarTerm.Value != solarTermNames[k] {
				t.Errorf("%s-%s: solar term %q, want %s", r[0], md, day.SolarTerm.Value, solarTermNames[k])
			}
		}
	}
}

func TestUmmAlQuraAgainstVanGent(t *testing.T) {
	var starts [][3]string
	for _, r := range sourceLines(t, "ummalqura-months.txt") {
		starts = append(starts, [3]string{r[0], r[1], monthCode(atoi(t, r[2]), false)})
	}
	last := starts[len(starts)-1]
	checkMonthStarts(t, gen.CalendarIslamicUmalqura, starts[:len(starts)-1])
	if got := ToCalendarDate(gen.CalendarIslamicUmalqura, last[0]); got.Valid {
		t.Errorf("%s is after 1500 AH, got %v", last[0], got)
	}
	if got := FromCalendarDate(gen.CalendarIslamicUmalqura, gen.CalendarDate{Year: gen.NewOptInt(1501), MonthCode: "M01", Day: 1}); got.Valid {
		t.Errorf("1501 AH is after the table, got %v", got)
	}
}

// TestPersianAgainstCalendarAuthority checks every month of the years in kabise.txt: Iran's calendar law (1925)
// gives the first six months 31 days, the next five 30, Esfand 29 or 30 in a leap year.
func TestPersianAgainstCalendarAuthority(t *testing.T) {
	rows := sourceLines(t, "kabise.txt")
	var starts [][3]string
	for _, r := range rows {
		year := atoi(t, strings.TrimRight(r[0], "*"))
		leap := strings.HasSuffix(r[0], "*")
		start, _ := parseDate(r[1])
		for m := 1; m <= 12; m++ {
			starts = append(starts, [3]string{toTime(start).Format("2006-01-02"), strconv.Itoa(year), monthCode(m, false)})
			start += persianLength(m, leap)
		}
		if got := FromCalendarDate(gen.CalendarPersian, gen.CalendarDate{Year: gen.NewOptInt(year), MonthCode: "M12", Day: 30}); got.Valid != leap {
			t.Errorf("%d: 30 Esfand valid %v, leap year %v", year, got.Valid, leap)
		}
	}
	checkMonthStarts(t, gen.CalendarPersian, starts)
	after := atoi(t, strings.TrimRight(rows[len(rows)-1][0], "*")) + 1
	if got := FromCalendarDate(gen.CalendarPersian, gen.CalendarDate{Year: gen.NewOptInt(after), MonthCode: "M12", Day: 1}); got.Valid {
		t.Errorf("%d is after the table, got %v", after, got)
	}
}

func persianLength(m int, leap bool) int {
	switch {
	case m <= 6:
		return 31
	case m <= 11 || leap:
		return 30
	}
	return 29
}

func TestHebrewAgainstHebcal(t *testing.T) {
	for _, r := range sourceLines(t, "hebcal-dates.txt") {
		year, day := atoi(t, r[1]), atoi(t, r[3])
		got := ToCalendarDate(gen.CalendarHebrew, r[0])
		if got.Year.Value != year || got.MonthCode.Value != r[2] || got.Day.Value != day {
			t.Errorf("%s: got %d %s %d, want %s %s %s", r[0], got.Year.Value, got.MonthCode.Value, got.Day.Value, r[1], r[2], r[3])
		}
		back := FromCalendarDate(gen.CalendarHebrew, gen.CalendarDate{Year: gen.NewOptInt(year), MonthCode: r[2], Day: day})
		if back.Date.Value.Format("2006-01-02") != r[0] {
			t.Errorf("%s %s %s: got %v", r[1], r[2], r[3], back.Date.Value)
		}
	}
}

// TestRecurrenceAgainstRRuleGo expands the random rules of tests/sources/rrule-go-random.txt (written by tests/make
// with teambition/rrule-go v1.8.2) and compares the occurrences less than 290 years after DTSTART, the span
// rrule-go expands.
func TestRecurrenceAgainstRRuleGo(t *testing.T) {
	wrong := 0
	for _, r := range sourceLines(t, "rrule-go-random.txt") {
		start, rule, want := r[0], r[1], r[2:]
		got := ExpandRecurrence(nil, gen.Recurrence{Recurrence: "DTSTART:" + start + "\nRRULE:" + rule, Limit: gen.NewOptInt(1000)})
		end := strconv.Itoa(atoi(t, start[:4]) + 290)
		i, _ := slices.BinarySearch(got.Occurrences, end)
		if !got.Valid || !slices.Equal(got.Occurrences[:i], want) {
			if wrong++; wrong <= 10 {
				t.Errorf("DTSTART:%s RRULE:%s\n got %v %v\nwant %v", start, rule, got.Problems, got.Occurrences, want)
			}
		}
	}
	if wrong > 0 {
		t.Errorf("%d rules differ", wrong)
	}
}
