// Package synchro adapts github.com/Code-Hex/synchro v0.5.4 iso8601: calendar, ordinal, week and quarter dates,
// basic and extended, date-times and times. The adapter adds what contract/openapi.yaml parseDateText reads and it
// does not: white space around the value left out, t and z in lower case; and refuses 24:00, which the contract
// answers range and it reads.
package synchro

import (
	"strings"
	"time"

	"github.com/Code-Hex/synchro/iso8601"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func Prepare(k map[string]any) any { return strings.ToUpper(strings.TrimSpace(in.Value(k))) }

func ISO(v any) any {
	s, _ := v.(string)
	if strings.Contains(s, "T24") || strings.Contains(s, " 24") || strings.HasPrefix(s, "24") {
		return "error"
	}
	if !strings.ContainsAny(s, "Tt ") {
		if d, err := iso8601.ParseDate(s); err == nil {
			dd := d.Date()
			return in.Reading(time.Date(dd.Year, dd.Month, dd.Day, 0, 0, 0, 0, time.UTC), true, false, false, 0)
		}
	}
	// Without the location Code-Hex/synchro v0.5.4 reads a local time in the machine's zone (time.Local).
	if t, err := iso8601.ParseDateTime(s, iso8601.WithTimeDesignators('T', ' '), iso8601.WithInLocation(time.UTC)); err == nil {
		offset := strings.HasSuffix(s, "Z") || strings.LastIndexAny(s, "+-") > strings.IndexAny(s, "Tt ")
		return in.Reading(t, true, true, offset, 0)
	}
	// A time alone: Code-Hex/synchro v0.5.4 iso8601.ParseTime reads no zone, so the zone designator goes to iso8601.ParseZone.
	clock, zone, offset := strings.TrimPrefix(s, "T"), "", false
	if i := strings.LastIndexAny(clock, "Z+-"); i >= 0 {
		clock, zone, offset = clock[:i], clock[i:], true
	}
	t, err := iso8601.ParseTime(clock)
	if err != nil {
		return "error"
	}
	loc := time.UTC
	if offset {
		z, err := iso8601.ParseZone(zone)
		if err != nil {
			return "error"
		}
		loc = time.FixedZone("", z.Offset())
	}
	return in.Reading(time.Date(2000, 1, 1, t.Hour, t.Minute, t.Second, t.Nanosecond, loc), false, true, offset, 0)
}
