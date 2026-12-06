package dateparser

import (
	"github.com/markusmobius/go-dateparser"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type parserIn struct {
	in.RelativeIn
	cfg *dateparser.Configuration
}

func Prepare(k map[string]any) any {
	r, _ := in.PrepareRelative(k).(in.RelativeIn)
	return parserIn{r, &dateparser.Configuration{Languages: []string{r.Lang}, CurrentTime: r.Ref, DefaultTimezone: r.Loc}}
}

func Run(v any) any {
	x, _ := v.(parserIn)
	if !x.OK {
		return "error"
	}
	d, err := dateparser.Parse(x.cfg, x.Text)
	if err != nil {
		return "error"
	}
	return x.Format(d.Time)
}
