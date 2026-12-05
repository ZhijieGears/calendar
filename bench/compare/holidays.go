package compare

import (
	"strings"
	"sync"
	"time"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/packs"
)

var (
	holidayPacks = sync.OnceValue(func() map[string]*ops.Holidays {
		out := map[string]*ops.Holidays{}
		for cc, p := range packs.Holidays(root()) {
			h, err := ops.NewHolidays(cc, p)
			if err != nil {
				panic(err)
			}
			out[cc] = h
		}
		return out
	})
	tradingPacks = sync.OnceValue(func() map[string]*ops.Markets {
		out := map[string]*ops.Markets{}
		for cc, p := range packs.Trading(root()) {
			m, err := ops.NewMarkets(cc, p)
			if err != nil {
				panic(err)
			}
			out[cc] = m
		}
		return out
	})
)

func workingDaysOf(p map[string]any) map[string]any {
	w, _ := p["working_days"].(map[string]any)
	return w
}

func byCountry(market bool) func(map[string]any) bool {
	return func(p map[string]any) bool {
		w := workingDaysOf(p)
		return unitIn("business_day")(p) && w["country"] != nil && (w["market"] != nil) == market
	}
}

func dateAnswer(c map[string]any) string {
	var problems []string
	list, _ := c["problems"].([]any)
	for _, p := range list {
		problems = append(problems, str(p))
	}
	return str(c["date"]) + " " + strings.Join(problems, ",")
}

func ownCountryAdd(in Input) func() string {
	req := request[gen.AddRequest](in)
	w := req.WorkingDays.Value
	var d *ops.DaysOff
	if w.Market.Set {
		d = tradingPacks()[w.Country.Value].Market(w.Market.Value)
	} else {
		d = holidayPacks()[w.Country.Value].DaysOff(w.Subdivision.Value)
	}
	days := ops.NewWorkingDays(req.WorkingDays, d)
	return func() string {
		r := ops.AddToDate(&req, days, in.Value)
		date := ""
		if r.Date.Set {
			date = r.Date.Value.Format(time.DateOnly)
		}
		var problems []string
		for _, p := range r.Problems {
			problems = append(problems, string(p))
		}
		return date + " " + strings.Join(problems, ",")
	}
}

var holidayParts = []Part{
	{"公共假日", opInputs("add-to-date.json", byCountry(false), dateAnswer), []Candidate{{Own, ownCountryAdd, "own"}}},
	{"交易日", opInputs("add-to-date.json", byCountry(true), dateAnswer), []Candidate{{Own, ownCountryAdd, "own"}}},
}
