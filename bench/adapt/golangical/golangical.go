package golangical

import (
	"strings"

	ics "github.com/arran4/golang-ical"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

// Prepare splits the text into its VCALENDAR objects: arran4/golang-ical v0.3.8 reads one per call.
func Prepare(k map[string]any) any {
	var out []string
	for _, part := range strings.SplitAfter(in.Value(k), "END:VCALENDAR") {
		if strings.TrimSpace(part) != "" {
			out = append(out, strings.TrimLeft(part, "\r\n")+"\r\n")
		}
	}
	return out
}

func Run(v any) any {
	var out strings.Builder
	parts, _ := v.([]string)
	for _, part := range parts {
		cal, err := ics.ParseCalendar(strings.NewReader(part))
		if err != nil {
			return "error"
		}
		out.WriteString(cal.Serialize())
	}
	return in.NormalText(out.String())
}
