package ops

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

func day(s string) int64 {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return datapack.Day(t)
}

func packRow(from, to string, values map[string]string) datapack.Row {
	return datapack.Row{From: day(from), To: day(to), Values: values}
}

func testPack(t *testing.T, columns []string, rows []datapack.Row) *datapack.Pack {
	t.Helper()
	b, err := datapack.Build(datapack.Meta{Name: "t", Version: "1", License: "MIT", Columns: columns, Keys: map[string][]string{}}, rows)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "t.gpk"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := datapack.Open(dir, "t.gpk")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func tradingRow(from, to, mic, kind string) datapack.Row {
	return packRow(from, to, map[string]string{"market": mic, "country": "US", "name": "", "kind": kind})
}

// TestMarketReadsOnlyItsRows reads a market's rows: a covered row spans its years, and the next market's first row
// is not the market's.
func TestMarketReadsOnlyItsRows(t *testing.T) {
	cols := []string{"market", "country", "name", "kind"}
	p := testPack(t, cols, []datapack.Row{
		tradingRow("2026-03-02", "2026-03-03", "AAAA", "closed"),
		tradingRow("2026-01-01", "2027-01-01", "AAAA", "covered"),
		tradingRow("2026-03-03", "2026-03-04", "BBBB", "closed"),
	})
	d, err := NewMarkets(p).Market("US", "AAAA")
	if err != nil || d == nil {
		t.Fatalf("Market: %v, %v", d, err)
	}
	if !slices.Equal(d.off, []int{int(day("2026-03-02"))}) {
		t.Errorf("off = %v, want only 2026-03-02", d.off)
	}
	p = testPack(t, cols, []datapack.Row{tradingRow("2026-03-02", "2026-03-04", "AAAA", "closed")})
	if _, err := NewMarkets(p).Market("US", "AAAA"); err == nil || !strings.Contains(err.Error(), "spans 2 days") {
		t.Errorf("a closure of two days: %v, want spans 2 days", err)
	}
}

func TestCountryRowOfOneDay(t *testing.T) {
	p := testPack(t, []string{"country", "subdivision", "name", "kind"}, []datapack.Row{
		packRow("2026-03-02", "2026-03-04", map[string]string{"country": "US", "subdivision": "", "name": "x", "kind": "holiday"}),
	})
	if _, err := NewHolidays(p).Country("US"); err == nil || !strings.Contains(err.Error(), "spans 2 days") {
		t.Errorf("a holiday of two days: %v, want spans 2 days", err)
	}
}
