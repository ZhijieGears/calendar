package rrulego

import (
	"github.com/teambition/rrule-go"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareRecurrence

func Run(v any) any {
	r, _ := v.(in.RecurrenceIn)
	set, err := rrule.StrToRRuleSet(r.Text)
	if err != nil {
		return "error"
	}
	return r.Collect(set.Iterator())
}
