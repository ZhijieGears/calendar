package ops

import (
	"strings"
	"unicode/utf8"
)

type grammar func(c RelativeContext, s string) (span, bool)

func (g grammar) parse(c RelativeContext, s string) (span, bool) { return g(c, s) }

func zhNumber(s string) (int, bool) {
	if n, ok := digits(s); ok {
		return n, true
	}
	r := []rune(s)
	switch {
	case len(r) == 1 && r[0] == '十':
		return 10, true
	case len(r) == 1:
		n, ok := zhDigits.get()[r[0]]
		return n, ok
	case len(r) == 2 && r[0] == '十':
		n, ok := zhDigits.get()[r[1]]
		return 10 + n, ok && n > 0
	case len(r) == 2 && r[1] == '十':
		n, ok := zhDigits.get()[r[0]]
		return 10 * n, ok && n > 1
	case len(r) == 3 && r[1] == '十':
		a, ok1 := zhDigits.get()[r[0]]
		b, ok2 := zhDigits.get()[r[2]]
		return 10*a + b, ok1 && ok2 && a > 1 && b > 0
	}
	return 0, false
}

var zhDigits = once[map[rune]int]{build: func() map[rune]int {
	return map[rune]int{'零': 0, '〇': 0, '一': 1, '二': 2, '两': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
}}

const zhNum = `([0-9]+|[零〇一二两三四五六七八九十]+)`

var (
	zhAmountRe = &lazyRegexp{expr: `^(?:` + zhNum + `|(半))个?(天|日|周|星期|礼拜|月|年|小时|钟头|分钟|分)(后|以后|之后|前|以前|之前)$`, needs: []string{"后", "前"}}
	zhUnits    = once[map[string]unit]{build: func() map[string]unit {
		return map[string]unit{"天": unitDay, "日": unitDay, "周": unitWeek, "星期": unitWeek, "礼拜": unitWeek, "月": unitMonth, "年": unitYear, "小时": unitHour, "钟头": unitHour, "分钟": unitMinute, "分": unitMinute}
	}}
	zhDays = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"今天": 0, "今日": 0, "明天": 1, "明日": 1, "后天": 2, "大后天": 3, "昨天": -1, "昨日": -1, "前天": -2, "大前天": -3}
	}}
	zhWeekdayRe = &lazyRegexp{expr: `^(这个?|本|下下个?|下个?|上上个?|上个?)?(?:周|星期|礼拜)([一二三四五六日天])$`, needs: []string{"周", "星期", "礼拜"}}
	zhWeekRe    = &lazyRegexp{expr: `^(这个?|本|下下个?|下个?|上上个?|上个?)(周|星期|礼拜|周末|月|季度|季)$`, needs: []string{"周", "星期", "礼拜", "月", "季"}}
	zhWeekdays  = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"日": 0, "天": 0, "一": 1, "二": 2, "三": 3, "四": 4, "五": 5, "六": 6}
	}}
	zhYears = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"今年": 0, "明年": 1, "后年": 2, "去年": -1, "前年": -2}
	}}
	zhMonthPart = &lazyRegexp{expr: `^(本月|这个月|下个?月|上个?月)?(月初|上旬|月中|中旬|月底|月末|下旬)$`, needs: []string{"月", "旬"}}
	zhYearPart  = &lazyRegexp{expr: `^(今年|明年|去年)?(年初|年底|年末)$`, needs: []string{"年"}}
	zhTimeRe    = &lazyRegexp{expr: `^(凌晨|早上|早晨|上午|中午|下午|傍晚|晚上|夜里)?` + zhNum + `(?:点|时)(?:(半)|(一刻)|(三刻)|` + zhNum + `分?)?$`, needs: []string{"点", "时"}}
	zhClockRe   = &lazyRegexp{expr: `^(凌晨|早上|早晨|上午|中午|下午|傍晚|晚上|夜里)?([0-9]{1,2}):([0-9]{2})$`, needs: []string{":"}}
	zhShorthand = once[*strings.Replacer]{build: func() *strings.Replacer {
		return strings.NewReplacer("今早", "今天早上", "今晚", "今天晚上", "明早", "明天早上", "明晚", "明天晚上", "昨晚", "昨天晚上")
	}}
)

func zhOffset(p string) int {
	p = strings.TrimSuffix(p, "个")
	switch p {
	case "下":
		return 1
	case "下下":
		return 2
	case "上":
		return -1
	case "上上":
		return -2
	}
	return 0
}

func zhMonthOffset(p string) int {
	switch strings.TrimSuffix(strings.TrimSuffix(p, "月"), "个") {
	case "下":
		return 1
	case "上":
		return -1
	}
	return 0
}

func zhAmount(c RelativeContext, s string) (span, bool) {
	m := zhAmountRe.FindStringSubmatch(s)
	if m == nil {
		return span{}, false
	}
	u := zhUnits.get()[m[3]]
	n := 0
	if m[2] == "半" {
		if u != unitHour {
			return span{}, false
		}
		n, u = 30, unitMinute
	} else {
		var ok bool
		if n, ok = zhNumber(m[1]); !ok {
			return span{}, false
		}
	}
	if strings.HasSuffix(m[4], "前") {
		n = -n
	}
	return c.amount(n, u), true
}

func zhDay(c RelativeContext, s string) (span, bool) {
	if n, ok := zhDays.get()[s]; ok {
		return days(c.refDay+n, c.refDay+n), true
	}
	if n, ok := zhYears.get()[s]; ok {
		return days(yearOf(c.refDay, n)), true
	}
	if m := zhWeekdayRe.FindStringSubmatch(s); m != nil {
		wd := zhWeekdays.get()[m[2]]
		if m[1] == "" {
			return c.weekdayNext(wd, false), true
		}
		return c.weekdayIn(wd, zhOffset(m[1])), true
	}
	if m := zhWeekRe.FindStringSubmatch(s); m != nil {
		n := zhOffset(m[1])
		switch m[2] {
		case "周末":
			return c.weekend(n), true
		case "月":
			return days(monthOf(c.refDay, n)), true
		case "季度", "季":
			return days(quarterOf(c.refDay, n)), true
		}
		start := c.weekOf(c.refDay, n)
		return days(start, start+6), true
	}
	switch s {
	case "周末":
		return c.weekend(0), true
	case "下月":
		return days(monthOf(c.refDay, 1)), true
	case "上月":
		return days(monthOf(c.refDay, -1)), true
	}
	if m := zhMonthPart.FindStringSubmatch(s); m != nil {
		first, last := monthOf(c.refDay, zhMonthOffset(m[1]))
		part := map[string]int{"月初": 0, "上旬": 0, "月中": 1, "中旬": 1}[m[2]]
		if m[2] == "月底" || m[2] == "月末" || m[2] == "下旬" {
			part = 2
		}
		return monthPart(first, last, part), true
	}
	if m := zhYearPart.FindStringSubmatch(s); m != nil {
		first, last := yearOf(c.refDay, zhYears.get()[m[1]])
		if m[2] == "年初" {
			return days(first, first+30), true
		}
		return yearEnd(last), true
	}
	return span{}, false
}

func zhHour(part string, h int) int {
	switch part {
	case "下午", "傍晚", "晚上", "夜里":
		if h < 12 {
			return h + 12
		}
		if part != "下午" && h == 12 {
			return 24
		}
	case "中午":
		if h < 11 {
			return h + 12
		}
	case "凌晨", "早上", "早晨", "上午":
		if h == 12 {
			return 0
		}
	}
	return h
}

func zhTime(s string) (int, int, bool) {
	if s == "中午" {
		return 12, 0, true
	}
	if s == "午夜" || s == "半夜" {
		return 24, 0, true
	}
	if m := zhClockRe.FindStringSubmatch(s); m != nil {
		h, _ := digits(m[2])
		mi, _ := digits(m[3])
		if m[1] != "" && h > 12 {
			return 0, 0, false
		}
		return zhHour(m[1], h), mi, true
	}
	m := zhTimeRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}
	h, ok := zhNumber(m[2])
	if !ok || h > 24 || m[1] != "" && h > 12 {
		return 0, 0, false
	}
	mi := 0
	switch {
	case m[3] != "":
		mi = 30
	case m[4] != "":
		mi = 15
	case m[5] != "":
		mi = 45
	case m[6] != "":
		if mi, ok = zhNumber(m[6]); !ok {
			return 0, 0, false
		}
	}
	return zhHour(m[1], h), mi, true
}

func zhPoint(c RelativeContext, s string) (span, bool) {
	if d, ok := zhDay(c, s); ok {
		return d, true
	}
	for i := range s {
		if i == len(s) || !utf8.RuneStart(s[i]) {
			continue
		}
		h, mi, ok := zhTime(s[i:])
		if !ok {
			continue
		}
		day := days(c.refDay, c.refDay)
		if i > 0 {
			if day, ok = zhDay(c, s[:i]); !ok {
				continue
			}
		}
		return c.withTime(day, h, mi)
	}
	return span{}, false
}

var zhGrammar = grammar(func(c RelativeContext, s string) (span, bool) {
	s = zhShorthand.get().Replace(s)
	if out, ok := zhAmount(c, s); ok {
		return out, true
	}
	for _, suffix := range []string{"之前", "以前", "前"} {
		if inner, ok := strings.CutSuffix(s, suffix); ok && inner != "" {
			if x, ok := zhPoint(c, inner); ok {
				return c.deadline(x, true)
			}
		}
	}
	return zhPoint(c, s)
})
