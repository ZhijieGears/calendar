package in

import (
	"strings"
	"time"
)

// RecurrenceIn is a recurrence (RFC 5545 DTSTART and RRULE lines) and the most occurrences to list, as the
// libraries take it.
type RecurrenceIn struct {
	Text   string
	Limit  int
	Format func(time.Time) string
}

// PrepareRecurrence reads a case of expand-recurrence: the limit is 100 when the case gives none
// (contract/openapi.yaml Recurrence.limit).
func PrepareRecurrence(k map[string]any) any {
	v, _ := k["value"].(map[string]any)
	limit := Int(v["limit"])
	if limit == 0 {
		limit = 100
	}
	text := Str(v["recurrence"])
	return RecurrenceIn{text, limit, formatLike(text)}
}

// formatLike writes an occurrence as the start is written: a date, a UTC time, a time in a zone, or a floating time.
func formatLike(text string) func(time.Time) string {
	start, _, _ := strings.Cut(text, "\n")
	value := start[strings.LastIndexByte(start, ':')+1:]
	switch {
	case len(value) == 8:
		return func(t time.Time) string { return t.Format(time.DateOnly) }
	case strings.HasSuffix(value, "Z"):
		return func(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }
	case strings.Contains(start, "TZID="):
		return func(t time.Time) string { return t.Format(time.RFC3339) }
	}
	return func(t time.Time) string { return t.Format("2006-01-02T15:04:05") }
}

// Collect lists the occurrences next gives, at most limit, marking "more" when there are others.
func (r RecurrenceIn) Collect(next func() (time.Time, bool)) string {
	var occ []string
	for {
		t, ok := next()
		if !ok {
			return Occurrences(occ, false)
		}
		if len(occ) == r.Limit {
			return Occurrences(occ, true)
		}
		occ = append(occ, r.Format(t))
	}
}

// Occurrences is the answer the recurrence expansions are compared on.
func Occurrences(occ []string, more bool) string {
	if more {
		return strings.Join(occ, " ") + " more"
	}
	return strings.Join(occ, " ")
}
