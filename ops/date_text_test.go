package ops

import (
	"testing"
	"time"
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
