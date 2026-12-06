package lgirma

import (
	ethcal "github.com/lgirma/ethiopian-calendar"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type eraIn struct {
	d  ethcal.Date
	aa bool
}

func Prepare(k map[string]any) any {
	t := in.Date(in.Value(k))
	return eraIn{ethcal.NewDate(t.Year(), int(t.Month()), t.Day()), in.Param(k, "calendar") == "ethioaa"}
}

// Run counts years from the incarnation (era am) as lgirma/ethiopian-calendar v1.0.2 does, and from the creation
// (aa, 5500 years earlier) when the case asks for it.
func Run(v any) any {
	e, _ := v.(eraIn)
	d := ethcal.ToEthiopian(e.d)
	if e.aa {
		return in.EraDate("aa", d.Year+5500, in.MonthCode(d.Month, false), d.Day)
	}
	return in.EraDate("am", d.Year, in.MonthCode(d.Month, false), d.Day)
}
