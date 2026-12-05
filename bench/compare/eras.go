package compare

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"blekksprut.net/gengou"
	ethcal "github.com/lgirma/ethiopian-calendar"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

func eraAnswer(era string, eraYear int, code string, day int) string {
	return fmt.Sprintf("%s %d %s %d", era, eraYear, code, day)
}

func eraInputs(cals ...string) func() []Input {
	return func() []Input {
		b, err := os.ReadFile(root("tests", "cases", "to-calendar-date.json"))
		if err != nil {
			panic(err)
		}
		var f struct {
			Cases []struct {
				Params    map[string]string `json:"params"`
				Value     string            `json:"value"`
				Valid     bool              `json:"valid"`
				Era       string            `json:"era"`
				EraYear   int               `json:"era_year"`
				MonthCode string            `json:"month_code"`
				Day       int               `json:"day"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(err)
		}
		var out []Input
		for _, c := range f.Cases {
			for _, cal := range cals {
				if c.Params["calendar"] == cal && c.Valid {
					out = append(out, Input{Value: c.Value, Params: map[string]any{"calendar": cal}, Want: eraAnswer(c.Era, c.EraYear, c.MonthCode, c.Day)})
				}
			}
		}
		return out
	}
}

func ownEra(in Input) func() string {
	cal := gen.Calendar(str(in.Params["calendar"]))
	return func() string {
		r := ops.ToCalendarDate(cal, in.Value)
		return eraAnswer(r.Era.Value, r.EraYear.Value, r.MonthCode.Value, r.Day.Value)
	}
}

var gengouEras = map[string]string{"明治": "meiji", "大正": "taisho", "昭和": "showa", "平成": "heisei", "令和": "reiwa"}

// blekksprut.net/gengou v0.1.0 finds the era of a moment in Japan Standard Time (gengou.Offset).
func gengouEra(in Input) func() string {
	t := parse(in.Value).Add(gengou.Offset * time.Second).In(time.FixedZone("JST", gengou.Offset))
	return func() string {
		e, err := gengou.Find(t)
		if err != nil {
			return "error"
		}
		return eraAnswer(gengouEras[e.Name], t.Year()-e.Y+1, fmt.Sprintf("M%02d", int(t.Month())), t.Day())
	}
}

// lgirma/ethiopian-calendar v1.0.2 counts years from the incarnation (era am) only.
func lgirmaEthiopic(in Input) func() string {
	t := parse(in.Value)
	return func() string {
		d := ethcal.ToEthiopian(ethcal.NewDate(t.Year(), int(t.Month()), t.Day()))
		if str(in.Params["calendar"]) == "ethioaa" {
			return eraAnswer("aa", d.Year+5500, fmt.Sprintf("M%02d", d.Month), d.Day)
		}
		return eraAnswer("am", d.Year, fmt.Sprintf("M%02d", d.Month), d.Day)
	}
}

var eraParts = []Part{
	{"佛历与民国纪年", eraInputs("buddhist", "roc"), []Candidate{{Own, ownEra, "own"}}},
	{"日本年号", eraInputs("japanese"), []Candidate{
		{Own, ownEra, "own"},
		{"blekksprut.net/gengou", gengouEra, "gengou"},
	}},
	{"科普特历", eraInputs("coptic"), []Candidate{{Own, ownEra, "own"}}},
	{"埃塞俄比亚历", eraInputs("ethiopic", "ethioaa"), []Candidate{
		{Own, ownEra, "own"},
		{"lgirma/ethiopian-calendar", lgirmaEthiopic, "ethiopian-calendar"},
	}},
	{"印度国定历", eraInputs("indian"), []Candidate{{Own, ownEra, "own"}}},
	{"伊斯兰历（天文纪元表格历）", eraInputs("islamic-tbla"), []Candidate{{Own, ownEra, "own"}}},
}
