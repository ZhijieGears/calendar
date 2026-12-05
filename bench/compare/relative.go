package compare

import (
	"time"

	"github.com/ijt/go-anytime"
	"github.com/markusmobius/go-dateparser"
	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/en"
	"github.com/olebedev/when/rules/zh"
	"github.com/tj/go-naturaldate"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

func relativeInputs() []Input {
	var out []Input
	for _, c := range readCases("resolve-relative-time.json") {
		if c["valid"] == true {
			p, _ := c["params"].(map[string]any)
			out = append(out, Input{Value: str(c["value"]), Params: p, Want: str(c["start"])})
		}
	}
	return out
}

type relativeSetting struct {
	lang string
	ref  time.Time
	loc  *time.Location
}

func settingOf(in Input) (relativeSetting, bool) {
	loc, err := time.LoadLocation(str(in.Params["time_zone"]))
	if err != nil {
		return relativeSetting{}, false
	}
	ref, err := time.ParseInLocation("2006-01-02T15:04:05", str(in.Params["reference"]), loc)
	return relativeSetting{str(in.Params["language"]), ref, loc}, err == nil
}

func (s relativeSetting) format(t time.Time, want string) string {
	if len(want) == len(time.DateOnly) {
		return t.In(s.loc).Format(time.DateOnly)
	}
	return t.In(s.loc).Format(time.RFC3339)
}

func ownRelative(in Input) func() string {
	req := request[gen.RelativeTimeRequest](in)
	c := ops.NewRelativeContext(&req, zones())
	return func() string { return ops.ResolveRelativeTime(c, in.Value).Start.Value }
}

func whenRelative(in Input) func() string {
	s, ok := settingOf(in)
	w := when.New(nil)
	switch s.lang {
	case "zh":
		w.Add(zh.All...)
	case "en":
		w.Add(en.All...)
	default:
		ok = false
	}
	w.Add(common.All...)
	return func() string {
		if !ok {
			return "language"
		}
		r, err := w.Parse(in.Value, s.ref)
		if err != nil || r == nil {
			return "error"
		}
		return s.format(r.Time, in.Want)
	}
}

func dateparserRelative(in Input) func() string {
	s, ok := settingOf(in)
	cfg := &dateparser.Configuration{Languages: []string{s.lang}, CurrentTime: s.ref, DefaultTimezone: s.loc}
	return func() string {
		if !ok {
			return "error"
		}
		d, err := dateparser.Parse(cfg, in.Value)
		if err != nil {
			return "error"
		}
		return s.format(d.Time, in.Want)
	}
}

func englishOnly(parse func(string, time.Time) (time.Time, error)) func(Input) func() string {
	return func(in Input) func() string {
		s, ok := settingOf(in)
		return func() string {
			if !ok || s.lang != "en" {
				return "language"
			}
			t, err := parse(in.Value, s.ref)
			if err != nil {
				return "error"
			}
			return s.format(t, in.Want)
		}
	}
}

var relativeParts = []Part{
	{"相对时间", relativeInputs, []Candidate{
		{Own, ownRelative, "own"},
		{"olebedev/when", whenRelative, "when"},
		{"markusmobius/go-dateparser", dateparserRelative, "go-dateparser"},
		{"tj/go-naturaldate", englishOnly(func(v string, ref time.Time) (time.Time, error) { return naturaldate.Parse(v, ref) }), "go-naturaldate"},
		{"ijt/go-anytime", englishOnly(func(v string, ref time.Time) (time.Time, error) { return anytime.Parse(v, ref) }), "go-anytime"},
	}},
}
