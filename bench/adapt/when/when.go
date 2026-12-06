package when

import (
	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/en"
	"github.com/olebedev/when/rules/zh"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type whenIn struct {
	in.RelativeIn
	w *when.Parser
}

// Prepare builds a parser with the rules of the case's language: olebedev/when v1.1.0 has zh and en (and others the
// cases do not use).
func Prepare(k map[string]any) any {
	r, _ := in.PrepareRelative(k).(in.RelativeIn)
	w := when.New(nil)
	switch r.Lang {
	case "zh":
		w.Add(zh.All...)
	case "en":
		w.Add(en.All...)
	default:
		r.OK = false
	}
	w.Add(common.All...)
	return whenIn{r, w}
}

func Run(v any) any {
	x, _ := v.(whenIn)
	if !x.OK {
		return "language"
	}
	r, err := x.w.Parse(x.Text, x.Ref)
	if err != nil || r == nil {
		return "error"
	}
	return x.Format(r.Time)
}
