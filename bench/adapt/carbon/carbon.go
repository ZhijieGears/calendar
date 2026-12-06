package carbon

import (
	"fmt"

	"github.com/dromara/carbon/v2"
	"github.com/dromara/carbon/v2/calendar/hebrew"
	"github.com/dromara/carbon/v2/calendar/persian"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareDate

// hebrewCode maps the months of dromara/carbon v2.7.2, numbered from Nisan (1) to Adar II (13), to month codes.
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

func Hebrew(v any) any {
	h := hebrew.FromStdTime(in.DateOf(v))
	return in.CalendarDate(h.Year(), hebrewCode(h.Month(), h.IsLeapYear()), h.Day())
}

func Persian(v any) any {
	p := persian.FromStdTime(in.DateOf(v))
	return in.CalendarDate(p.Year(), in.MonthCode(p.Month(), false), p.Day())
}

type addIn struct {
	value, unit string
	n           int
}

func PrepareAdd(k map[string]any) any {
	p := in.Params(k)
	return addIn{in.Value(k), in.Str(p["unit"]), in.Int(p["amount"])}
}

func Add(v any) any {
	a, _ := v.(addIn)
	c := carbon.Parse(a.value, "UTC")
	if a.unit == "year" {
		c = c.AddYearsNoOverflow(a.n)
	} else {
		c = c.AddMonthsNoOverflow(a.n)
	}
	return c.ToDateString()
}
