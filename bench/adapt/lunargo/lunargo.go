package lunargo

import (
	"fmt"
	"slices"
	"strings"

	"github.com/6tail/lunar-go/calendar"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func PrepareYear(k map[string]any) any { return in.Int(k["value"]) }

// Terms lists the solar terms of a Gregorian year: 6tail/lunar-go v1.4.7 gives those of a lunar year, which spans
// two Gregorian years.
func Terms(v any) any {
	y, _ := v.(int)
	seen := map[string]bool{}
	for _, m := range []int{1, 7, 12} {
		for _, s := range calendar.NewSolarFromYmd(y, m, 15).GetLunar().GetJieQiTable() {
			if s.GetYear() == y {
				seen[fmt.Sprintf("%04d-%02d-%02d", s.GetYear(), s.GetMonth(), s.GetDay())] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}
