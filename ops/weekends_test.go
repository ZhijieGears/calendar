package ops

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/internal/buildcache"
)

// ops/weekends_data.go is what data.WeekendTable makes from the archived vacanza/holidays 0.110 (go run ./tables
// -weekends in bench/).
func TestWeekendTableIsGenerated(t *testing.T) {
	dir, err := buildcache.Dir("..", "weekends", []string{"data", "cldrtext", "go.mod", "go.sum"}, func(dir string) error {
		table, err := data.WeekendTable(filepath.Join("..", "data", "holidays", "sources"))
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, "weekends_data.go"), []byte(table), 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(dir, "weekends_data.go"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("weekends_data.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("ops/weekends_data.go is not what data.WeekendTable makes: run go run ./tables -weekends in bench/")
	}
}
