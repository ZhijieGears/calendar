package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/ZhijieGears/calendar/gen"
)

func TestRegexpNeedsAreNecessary(t *testing.T) {
	all := append([]*lazyRegexp{
		zhAmountRe, zhWeekdayRe, zhWeekRe, zhMonthPart, zhYearPart, zhTimeRe, zhClockRe,
		enAgo, enHalfHour, enWeekdayRe, enPeriodRe, enPartRe, enTimeRe,
		esAgo, esHalfHour, esBare, esThis, esComing, esPast, esOfWeek, esPeriodRe, esMonthPart, esTimeRe,
	}, append(enAfter, esAfter...)...)
	b, err := os.ReadFile(filepath.Join("..", "tests", "cases", "resolve-relative-time.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct{ Cases []map[string]any }
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for _, c := range f.Cases {
		params, _ := c["params"].(map[string]any)
		lang, _ := params["language"].(string)
		v, _ := c["value"].(string)
		s := RelativeContext{lang: gen.RelativeTimeRequestLanguage(lang)}.normalize(v)
		for i := 0; i < len(s); i++ {
			for j := i + 1; j <= len(s); j++ {
				if !utf8.RuneStart(s[i]) || j < len(s) && !utf8.RuneStart(s[j]) {
					continue
				}
				for _, l := range all {
					if l.get().MatchString(s[i:j]) && !l.possible(s[i:j]) {
						t.Errorf("%q matches %s but has none of %q", s[i:j], l.expr, l.needs)
					}
				}
			}
		}
	}
}
