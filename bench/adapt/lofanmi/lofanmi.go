package lofanmi

import (
	"strings"
	"time"

	"github.com/Lofanmi/chinese-calendar-golang/lunar"
	"github.com/Lofanmi/chinese-calendar-golang/solarterm"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareDate

var cst = time.FixedZone("UTC+8", 8*3600)

func Lunar(v any) any {
	t := in.DateOf(v)
	y, m, d, leap := lunar.FromSolarTimestamp(time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, cst).Unix())
	return in.CalendarDate(int(y), in.MonthCode(int(m), leap), int(d))
}

func PrepareYear(k map[string]any) any { return in.Int(k["value"]) }

// Terms lists a year's solar terms: Lofanmi/chinese-calendar-golang v0.0.0-20250312143717-353343ff62ba stores them as
// Beijing time but reads them in time.Local (solarterm.getTimestamp).
func Terms(v any) any {
	y, _ := v.(int)
	t := time.Date(y, 1, 1, 0, 0, 0, 0, time.Local)
	_, next := solarterm.CalcSolarterm(&t)
	var out []string
	for next != nil && next.Time().Year() == y {
		out = append(out, next.Time().Format(time.DateOnly))
		next = next.Next()
	}
	return strings.Join(out, " ")
}
