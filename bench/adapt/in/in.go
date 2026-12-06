package in

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func Str(v any) string {
	s, _ := v.(string)
	return s
}

func Int(v any) int {
	switch n := v.(type) {
	case json.Number:
		i, _ := strconv.Atoi(string(n))
		return i
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

func Params(k map[string]any) map[string]any {
	p, _ := k["params"].(map[string]any)
	return p
}

func Param(k map[string]any, name string) string { return Str(Params(k)[name]) }

func Value(k map[string]any) string { return Str(k["value"]) }

func Date(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

func Decode[T any](v any) T {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return out
}

func Request[T any](k map[string]any) T {
	r := map[string]any{"values": []any{k["value"]}}
	for p, v := range Params(k) {
		r[p] = v
	}
	return Decode[T](r)
}

func Strs(v any) string {
	list, _ := v.([]any)
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = Str(s)
	}
	return strings.Join(out, " ")
}

func CalendarDate(year int, code string, day int) string {
	return fmt.Sprintf("%d %s %d", year, code, day)
}

func EraDate(era string, eraYear int, code string, day int) string {
	return fmt.Sprintf("%s %d %s %d", era, eraYear, code, day)
}

func MonthCode(month int, leap bool) string {
	if leap {
		return fmt.Sprintf("M%02dL", month)
	}
	return fmt.Sprintf("M%02d", month)
}

type DateIn struct{ T time.Time }

func PrepareDate(k map[string]any) any { return DateIn{Date(Value(k))} }

func DateOf(v any) time.Time {
	d, _ := v.(DateIn)
	return d.T
}
