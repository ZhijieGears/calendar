package ops

import "testing"

// TestCalendarEpochs checks the epoch literals against the R.D. numbers of E.M. Reingold and N. Dershowitz,
// Calendrical Calculations, 4th ed. (2018), where R.D. 1 is 0001-01-01 of the proleptic Gregorian calendar.
func TestCalendarEpochs(t *testing.T) {
	rd := func(n int) int { return daysFromCivil(1, 1, 1) + n - 1 }
	for name, c := range map[string]struct{ got, rd int }{
		"islamic-civil": {islamicCivil.epoch, 227015},
		"islamic-tbla":  {islamicTBLA.epoch, 227014},
		"coptic":        {copticCalendar.epoch, 103605},
		"ethiopic":      {ethiopicCalendar.epoch, 2796},
		"ethioaa":       {ethioaaCalendar.epoch, 2796},
	} {
		if want := rd(c.rd); c.got != want {
			t.Errorf("%s epoch = %d, want R.D. %d = %d", name, c.got, c.rd, want)
		}
	}
	if ethioaaCalendar.yearOffset != 5500 {
		t.Errorf("ethioaa year offset = %d, want 5500", ethioaaCalendar.yearOffset)
	}
}
