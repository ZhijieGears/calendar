package main

import (
	"bytes"
	"strings"

	"github.com/emersion/go-ical"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		d := strings.ReplaceAll(v, "-", "")
		cal, err := ical.NewDecoder(strings.NewReader("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//x//y//EN\r\nBEGIN:VEVENT\r\nUID:a\r\nDTSTAMP:" + d + "T090000Z\r\nDTSTART;VALUE=DATE:" + d + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")).Decode()
		if err == nil {
			var b bytes.Buffer
			_ = ical.NewEncoder(&b).Encode(cal)
		}
	})
}
