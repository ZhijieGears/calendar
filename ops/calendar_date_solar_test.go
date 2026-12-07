package ops

import (
	"testing"

	"github.com/ZhijieGears/calendar/gen"
)

// TestRDOffset checks rdOffset against Calendrical Calculations, 4th ed. (2018), where R.D. 1 is 0001-01-01 of the
// proleptic Gregorian calendar.
func TestRDOffset(t *testing.T) {
	if got, want := 1-rdOffset, daysFromCivil(1, 1, 1); got != want {
		t.Errorf("R.D. 1 = %d days from 1970-01-01, want %d", got, want)
	}
}

// TestMonthBounds checks what month refuses for the solar calendars: leap codes and months past their last (month),
// and years outside the ones it computes (range), at the first and last years it computes; those cover 0001 to 9999
// (contract/openapi.yaml 0.13.0).
func TestMonthBounds(t *testing.T) {
	for _, c := range []struct {
		name string
		cal  calendar
		year int
		code string
		want gen.ValueProblem
	}{
		{"buddhist leap", gregorianYears{yearOffset: 543}, 2569, "M01L", ProblemMonth},
		{"buddhist M13", gregorianYears{yearOffset: 543}, 2569, "M13", ProblemMonth},
		{"buddhist M12", gregorianYears{yearOffset: 543}, 2569, "M12", ""},
		{"buddhist before 1 CE", gregorianYears{yearOffset: 543}, 543, "M01", ProblemRange},
		{"buddhist 1 CE", gregorianYears{yearOffset: 543}, 544, "M01", ""},
		{"buddhist 9999 CE", gregorianYears{yearOffset: 543}, 10542, "M12", ""},
		{"buddhist after 9999 CE", gregorianYears{yearOffset: 543}, 10543, "M01", ProblemRange},
		{"coptic leap", copticCalendar, 1742, "M01L", ProblemMonth},
		{"coptic M13", copticCalendar, 1742, "M13", ""},
		{"coptic -1001", copticCalendar, -1001, "M01", ProblemRange},
		{"coptic -1000", copticCalendar, -1000, "M01", ""},
		{"coptic 11000", copticCalendar, 11000, "M13", ""},
		{"coptic 11001", copticCalendar, 11001, "M01", ProblemRange},
		{"ethioaa 4499", ethioaaCalendar, 4499, "M01", ProblemRange},
		{"ethioaa 4500", ethioaaCalendar, 4500, "M01", ""},
		{"indian leap", indian{}, 1948, "M01L", ProblemMonth},
		{"indian M13", indian{}, 1948, "M13", ProblemMonth},
		{"indian M12", indian{}, 1948, "M12", ""},
		{"indian -79", indian{}, -79, "M01", ProblemRange},
		{"indian -78", indian{}, -78, "M01", ""},
		{"indian 9922", indian{}, 9922, "M12", ""},
		{"indian 9923", indian{}, 9923, "M01", ProblemRange},
	} {
		if _, got := c.cal.month(c.year, c.code); got != c.want {
			t.Errorf("%s: month(%d, %s) = %q, want %q", c.name, c.year, c.code, got, c.want)
		}
	}
}
