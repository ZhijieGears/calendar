package mshafiee

import (
	"github.com/mshafiee/jalali"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareDate

func Run(v any) any {
	j := jalali.ToJalali(in.DateOf(v))
	return in.CalendarDate(j.Year(), in.MonthCode(int(j.Month()), false), j.Day())
}
