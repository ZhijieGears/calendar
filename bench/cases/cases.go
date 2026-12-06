// Package cases gives each part of bench/compare its cases: the valid cases of an operation's file that the part
// covers, and for the calendar conversions also those generated from the reference tables in tests/sources (every
// month's first and last day). A generated case carries its answer in "want".
package cases

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/calendar/internal/casejson"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func param(c map[string]any, name string) any {
	p, _ := c["params"].(map[string]any)
	return p[name]
}

// valid keeps the valid cases that pass every test of keep.
func valid(keep ...func(c map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool {
		if c["valid"] != true {
			return false
		}
		for _, k := range keep {
			if !k(c) {
				return false
			}
		}
		return true
	}
}

func calendarIn(cals ...string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		for _, cal := range cals {
			if param(c, "calendar") == cal {
				return true
			}
		}
		return false
	}
}

func unitIn(units ...string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		for _, u := range units {
			if param(c, "unit") == u {
				return true
			}
		}
		return false
	}
}

func workingDays(c map[string]any) map[string]any {
	w, _ := param(c, "working_days").(map[string]any)
	return w
}

// callerDays keeps the business-day cases whose days off the caller gives; byCountry those that read the holidays
// package (market false) or the trading package (market true).
func callerDays(c map[string]any) bool { return workingDays(c)["country"] == nil }

func byCountry(market bool) func(map[string]any) bool {
	return func(c map[string]any) bool {
		w := workingDays(c)
		return w["country"] != nil && (w["market"] != nil) == market
	}
}

// noWindow keeps the recurrences expanded from their start, without from or to.
func noWindow(c map[string]any) bool {
	v, _ := c["value"].(map[string]any)
	return v["from"] == nil && v["to"] == nil
}

// root is the Gear's repository, two directories above this file: a Generate has no root, and the bench programs
// run from its source tree.
func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func sourceLines(name string) [][]string {
	f, err := os.Open(filepath.Join(root(), "tests", "sources", name))
	if err != nil {
		panic(err)
	}
	defer func() { _ = f.Close() }()
	var out [][]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := sc.Text(); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, strings.Fields(l))
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	return out
}

func date(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func generated(cal, value, want string) map[string]any {
	return map[string]any{"params": map[string]any{"calendar": cal}, "value": value, "want": want}
}

// monthStarts gives a case for the first and the last day of each month but the last listed, from rows of first
// day, year and month code.
func monthStarts(cal string, rows [][3]string) []map[string]any {
	var out []map[string]any
	for i := 0; i+1 < len(rows); i++ {
		start, next := date(rows[i][0]), date(rows[i+1][0])
		out = append(out,
			generated(cal, rows[i][0], rows[i][1]+" "+rows[i][2]+" 1"),
			generated(cal, next.AddDate(0, 0, -1).Format(time.DateOnly),
				fmt.Sprintf("%s %s %d", rows[i][1], rows[i][2], int(next.Sub(start).Hours()/24))))
	}
	return out
}

func lunisolar(cal, file string) func() []map[string]any {
	return func() []map[string]any {
		var rows [][3]string
		for _, r := range sourceLines(file) {
			rows = append(rows, [3]string{r[0], r[1], r[2]})
		}
		return monthStarts(cal, rows)
	}
}

func ummalqura() []map[string]any {
	var rows [][3]string
	for _, r := range sourceLines("ummalqura-months.txt") {
		var m int
		if _, err := fmt.Sscan(r[2], &m); err != nil {
			panic(err)
		}
		rows = append(rows, [3]string{r[0], r[1], fmt.Sprintf("M%02d", m)})
	}
	return monthStarts("islamic-umalqura", rows)
}

// persian gives the first day of each year in kabise.txt and the last day of the year before it, 30 Esfand after a
// leap year (marked *) and 29 after a common one.
func persian() []map[string]any {
	var out []map[string]any
	rows := sourceLines("kabise.txt")
	for i, r := range rows {
		year := strings.TrimRight(r[0], "*")
		out = append(out, generated("persian", r[1], year+" M01 1"))
		if i > 0 {
			prev := strings.TrimRight(rows[i-1][0], "*")
			days := 29
			if strings.HasSuffix(rows[i-1][0], "*") {
				days = 30
			}
			out = append(out, generated("persian", date(r[1]).AddDate(0, 0, -1).Format(time.DateOnly), fmt.Sprintf("%s M12 %d", prev, days)))
		}
	}
	return out
}

func hebrew() []map[string]any {
	var out []map[string]any
	for _, r := range sourceLines("hebcal-dates.txt") {
		out = append(out, generated("hebrew", r[0], r[1]+" "+r[2]+" "+r[3]))
	}
	return out
}

func solarTerms() []map[string]any {
	var out []map[string]any
	for _, r := range sourceLines("hko-solar-terms.txt") {
		dates := make([]string, len(r)-1)
		for i, md := range r[1:] {
			dates[i] = r[0] + "-" + md
		}
		year, err := strconv.Atoi(r[0])
		if err != nil {
			panic(err)
		}
		out = append(out, map[string]any{"value": year, "want": strings.Join(dates, " ")})
	}
	return out
}

var Sources = map[string]Source{
	"农历":         {File: "to-calendar-date.json", Select: valid(calendarIn("chinese")), Generate: lunisolar("chinese", "hko-lunar-months.txt")},
	"朝鲜历":        {File: "to-calendar-date.json", Select: valid(calendarIn("dangi")), Generate: lunisolar("dangi", "icu-dangi-months.txt")},
	"节气":         {Generate: solarTerms},
	"伊斯兰历（乌姆库拉）": {File: "to-calendar-date.json", Select: valid(calendarIn("islamic-umalqura")), Generate: ummalqura},
	"伊斯兰历（表格历）":  {File: "to-calendar-date.json", Select: valid(calendarIn("islamic-civil"))},
	"希伯来历":       {File: "to-calendar-date.json", Select: valid(calendarIn("hebrew")), Generate: hebrew},
	"波斯历":        {File: "to-calendar-date.json", Select: valid(calendarIn("persian")), Generate: persian},
	"佛历与民国纪年":    {File: "to-calendar-date.json", Select: valid(calendarIn("buddhist", "roc"))},
	"日本年号":       {File: "to-calendar-date.json", Select: valid(calendarIn("japanese"))},
	"科普特历":       {File: "to-calendar-date.json", Select: valid(calendarIn("coptic"))},
	"埃塞俄比亚历":     {File: "to-calendar-date.json", Select: valid(calendarIn("ethiopic", "ethioaa"))},
	"印度国定历":      {File: "to-calendar-date.json", Select: valid(calendarIn("indian"))},
	"伊斯兰历（天文纪元表格历）": {File: "to-calendar-date.json", Select: valid(calendarIn("islamic-tbla"))},
	"自然周期":        {File: "period-of.json", Select: valid(unitIn("week", "month", "quarter", "half_year", "year"))},
	"财务期":         {File: "period-of.json", Select: valid(unitIn("fiscal_month", "fiscal_quarter", "fiscal_half_year", "fiscal_year"))},
	"按月与年加减":      {File: "add-to-date.json", Select: valid(unitIn("month", "year"))},
	"工作日":         {File: "add-to-date.json", Select: valid(unitIn("business_day"), callerDays)},
	"公共假日":        {File: "add-to-date.json", Select: valid(unitIn("business_day"), byCountry(false))},
	"交易日":         {File: "add-to-date.json", Select: valid(unitIn("business_day"), byCountry(true))},
	"时区换算":        {File: "convert-time-zone.json", Select: valid()},
	"重复规则展开":      {File: "expand-recurrence.json", Select: valid(noWindow)},
	"班次日历":        {File: "expand-shifts.json", Select: valid()},
	"iCalendar":   {File: "parse-icalendar.json", Select: valid()},
	"vCard":       {File: "parse-vcard.json", Select: valid()},
	"相对时间":        {File: "resolve-relative-time.json", Select: valid()},
	"非公历的日期文本（写）": {File: "format-calendar-date.json", Select: valid()},
	"非公历的日期文本（读）": {File: "parse-calendar-date.json", Select: valid()},
}
