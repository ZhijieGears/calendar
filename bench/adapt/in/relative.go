package in

import "time"

// RelativeIn is a phrase with the language, reference time and zone of a resolve-relative-time case, as the
// libraries take them; OK is false when the zone or reference does not read.
type RelativeIn struct {
	Text, Lang string
	Ref        time.Time
	Loc        *time.Location
	DateOnly   bool
	OK         bool
}

// PrepareRelative loads the zone from the system's tzdata (time.LoadLocation): the libraries take a *time.Location.
// DateOnly marks the cases whose answer is a day, which the libraries' times are written as.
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

// EnglishOnly runs a parser that reads English phrases only.
func EnglishOnly(parse func(string, time.Time) (time.Time, error)) func(any) any {
	return func(v any) any {
		r := v.(RelativeIn)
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
