package gengou

import (
	"time"

	"blekksprut.net/gengou"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var eras = map[string]string{"明治": "meiji", "大正": "taisho", "昭和": "showa", "平成": "heisei", "令和": "reiwa"}

// PrepareEra takes the moment in Japan Standard Time, where blekksprut.net/gengou v0.1.0 finds the era (gengou.Offset).
func PrepareEra(k map[string]any) any {
	return in.Date(in.Value(k)).Add(gengou.Offset * time.Second).In(time.FixedZone("JST", gengou.Offset))
}

func Era(v any) any {
	t, _ := v.(time.Time)
	e, err := gengou.Find(t)
	if err != nil {
		return "error"
	}
	return in.EraDate(eras[e.Name], t.Year()-e.Y+1, in.MonthCode(int(t.Month()), false), t.Day())
}

type textIn struct {
	t  time.Time
	ok bool
}

// PrepareText marks the requests blekksprut.net/gengou v0.1.0 can answer: it writes a Japanese era date as
// 令和8年12月5日 (gengou.EraDate), the long and medium formats of ja, and has no other locale or format.
func PrepareText(k map[string]any) any {
	style := in.Param(k, "style")
	return textIn{in.Date(in.Value(k)), in.Param(k, "calendar") == "japanese" && in.Param(k, "locale") == "ja" && (style == "long" || style == "medium")}
}

func Text(v any) any {
	t, _ := v.(textIn)
	if !t.ok {
		return "unsupported"
	}
	return gengou.EraDate(t.t)
}
