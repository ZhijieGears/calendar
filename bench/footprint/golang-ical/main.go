package main

import (
	"strings"

	ics "github.com/arran4/golang-ical"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		d := strings.ReplaceAll(v, "-", "")
		if cal, err := ics.ParseCalendar(strings.NewReader("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//x//y//EN\r\nBEGIN:VEVENT\r\nUID:a\r\nDTSTAMP:" + d + "T090000Z\r\nDTSTART;VALUE=DATE:" + d + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")); err == nil {
			_ = cal.Serialize()
		}
	})
}
