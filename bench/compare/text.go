package compare

import (
	"sync"

	"blekksprut.net/gengou"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/packs"
)

var texts = sync.OnceValue(func() *ops.CalendarTexts { return packs.Texts(root()) })

func dateTextInputs(file, want string) func() []Input {
	return func() []Input {
		var out []Input
		for _, c := range readCases(file) {
			if c["valid"] == true {
				p, _ := c["params"].(map[string]any)
				out = append(out, Input{Value: str(c["value"]), Params: p, Want: str(c[want])})
			}
		}
		return out
	}
}

func textContext(in Input) ops.TextContext {
	x, err := texts().Context(gen.Calendar(str(in.Params["calendar"])), str(in.Params["locale"]))
	if err != nil {
		panic(err)
	}
	return x
}

func ownFormat(in Input) func() string {
	x, style := textContext(in), gen.FormatCalendarDateRequestStyle(str(in.Params["style"]))
	return func() string { return ops.FormatCalendarDate(x, style, in.Value).Text.Value }
}

func ownParse(in Input) func() string {
	x := textContext(in)
	return func() string {
		r := ops.ParseCalendarDate(x, in.Value)
		return r.Date.Value.Format("2006-01-02")
	}
}

// blekksprut.net/gengou v0.1.0 writes a Japanese era date as 令和8年12月5日 (gengou.EraDate), the long and medium
// formats of ja; it has no other locale or format.
func gengouText(in Input) func() string {
	t := parse(in.Value)
	ok := in.Params["calendar"] == "japanese" && in.Params["locale"] == "ja" && (in.Params["style"] == "long" || in.Params["style"] == "medium")
	return func() string {
		if !ok {
			return "unsupported"
		}
		return gengou.EraDate(t)
	}
}

var textParts = []Part{
	{"非公历的日期文本（写）", dateTextInputs("format-calendar-date.json", "text"), []Candidate{
		{Own, ownFormat, "own"},
		{"blekksprut.net/gengou", gengouText, "gengou"},
	}},
	{"非公历的日期文本（读）", dateTextInputs("parse-calendar-date.json", "date"), []Candidate{
		{Own, ownParse, "own"},
	}},
}
