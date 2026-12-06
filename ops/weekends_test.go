package ops

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ZhijieGears/calendar/data"
)

// ops/weekends_data.go is what data.WeekendTable makes from the archived vacanza/holidays 0.110 (go run ./tables
// -weekends in bench/).
func TestWeekendTableIsGenerated(t *testing.T) {
	want, err := data.WeekendTable(filepath.Join("..", "data", "holidays", "sources"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("weekends_data.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Error("ops/weekends_data.go is not what data.WeekendTable makes: run go run ./tables -weekends in bench/")
	}
}
