package ops

import (
	"testing"
	"time"

	"github.com/ZhijieGears/calendar/gen"
)

func TestDateTextMatchesTimeFormat(t *testing.T) {
	for day := minDay; day <= maxDay; day += 997 {
		if got, want := dateText(day), toTime(day).Format(time.DateOnly); got != want {
			t.Fatalf("dateText(%d) = %s, want %s", day, got, want)
		}
	}
	if got, want := dateText(maxDay), "9999-12-31"; got != want {
		t.Fatalf("dateText(maxDay) = %s, want %s", got, want)
	}
}

// TestValidLocale checks the shape contract/openapi.yaml 0.13.0 TextLocale gives (RFC 5646 section 2.1 subtags).
func TestValidLocale(t *testing.T) {
	for tag, want := range map[string]bool{
		"en": true, "EN-gb": true, "zh_Hant_TW": true, "es-419": true, "de-CH-1996": true, "abcdefgh": true,
		"en-u-ca-buddhist": true, "en-x-1": true, "zz-a1b2c3d4": true,
		"": false, "e": false, "abcdefghi": false, "en-abcdefghi": false, "e1": false, "1en": false, "en-é": false,
		"en-@": false, "en-[": false, "en-`": false, "en-{": false, "en-/": false, "en-:": false, "e@": false, "e{": false,
		"az": true, "AZ": true, "en-09": true, "-en": false, "_en": false, "en-": false, "en_": false,
		"en--US": false, "en__US": false, "en-_US": false, "en_-US": false,
	} {
		if got := ValidLocale(tag); got != want {
			t.Errorf("ValidLocale(%q) = %v, want %v", tag, got, want)
		}
	}
}

// TestStandAloneMonthNames formats a pattern with stand-alone month fields, which no date pattern of CLDR 48.0.0 has:
// L takes the stand-alone names and M the format names (UTS #35 Part 4, Date Field Symbol Table).
func TestStandAloneMonthNames(t *testing.T) {
	c := &textCalendar{digits: []rune("0123456789")}
	c.Patterns[0].Pattern = "LLLL|MMMM|LLL|MMM|cccc|EEEE"
	c.Months = map[string]map[string]string{
		"format-wide": {"1": "of January"}, "stand-alone-wide": {"1": "January"},
		"format-abbreviated": {"1": "of Jan"}, "stand-alone-abbreviated": {"1": "Jan"},
	}
	c.Days = map[string]map[string]string{"format-wide": {"thu": "on Thursday"}, "stand-alone-wide": {"thu": "Thursday"}}
	c.compile(gen.CalendarBuddhist)
	d, problem := newTextDate(gen.CalendarBuddhist, daysFromCivil(2026, 1, 15))
	if problem != "" {
		t.Fatal(problem)
	}
	if got, want := must(c.format(0, d)), "January|of January|Jan|of Jan|Thursday|on Thursday"; got != want {
		t.Errorf("format = %q, want %q", got, want)
	}
}

func must(s string, ok bool) string {
	if !ok {
		return "<not written>"
	}
	return s
}
