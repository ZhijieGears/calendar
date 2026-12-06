package in

import "time"

type RelativeIn struct {
	Text, Lang string
	Ref        time.Time
	Loc        *time.Location
	DateOnly   bool
	OK         bool
}

func PrepareRelative(k map[string]any) any {
	r := RelativeIn{Text: Value(k), Lang: Param(k, "language"), DateOnly: len(Str(k["start"])) == len(time.DateOnly)}
	loc, err := time.LoadLocation(Param(k, "time_zone"))
	if err != nil {
		return r
	}
	r.Loc = loc
	r.Ref, err = time.ParseInLocation("2006-01-02T15:04:05", Param(k, "reference"), loc)
	r.OK = err == nil
	return r
}

func (r RelativeIn) Format(t time.Time) string {
	if r.DateOnly {
		return t.In(r.Loc).Format(time.DateOnly)
	}
	return t.In(r.Loc).Format(time.RFC3339)
}

func EnglishOnly(parse func(string, time.Time) (time.Time, error)) func(any) any {
	return func(v any) any {
		r, _ := v.(RelativeIn)
		if !r.OK || r.Lang != "en" {
			return "language"
		}
		t, err := parse(r.Text, r.Ref)
		if err != nil {
			return "error"
		}
		return r.Format(t)
	}
}
