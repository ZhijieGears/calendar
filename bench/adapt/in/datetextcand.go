package in

import "time"

// FormatIn is a case of tests/cases/format-date-text.json as a candidate takes it: the value as a time, the
// candidate's layout, and whether the candidate has that locale and every field of the format.
type FormatIn struct {
	T      time.Time
	Layout string
	OK     bool
}

// ParseIn is a case of tests/cases/parse-date-text.json: the text, the candidate's layout and what the format reads.
type ParseIn struct {
	Value, Layout           string
	Date, Clock, Offset, OK bool
	Frac                    int
}

func English(locale string) bool { return locale == "en" || len(locale) > 3 && locale[:3] == "en-" }

func PrepareFormat(k map[string]any, locales func(string) bool, layout func(string) (string, bool)) any {
	l, ok := layout(Param(k, "format"))
	return FormatIn{DateTextValue(Value(k)), l, ok && locales(Param(k, "locale"))}
}

func PrepareParse(k map[string]any, locales func(string) bool, layout func(string) (string, bool)) any {
	formats, _ := Params(k)["formats"].([]any)
	if len(formats) != 1 {
		return ParseIn{}
	}
	f := Str(formats[0])
	l, ok := layout(f)
	date, clock, offset, frac := Parts(f)
	return ParseIn{Value(k), l, date, clock, offset, ok && locales(Param(k, "locale")), frac}
}

const Unsupported = "unsupported"
