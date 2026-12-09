package compare

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/calendar/bench/adapt/anytime"
	"github.com/ZhijieGears/calendar/bench/adapt/carbon"
	"github.com/ZhijieGears/calendar/bench/adapt/dateparse"
	"github.com/ZhijieGears/calendar/bench/adapt/dateparser"
	"github.com/ZhijieGears/calendar/bench/adapt/gengou"
	"github.com/ZhijieGears/calendar/bench/adapt/gohijri"
	"github.com/ZhijieGears/calendar/bench/adapt/goical"
	"github.com/ZhijieGears/calendar/bench/adapt/goklc"
	"github.com/ZhijieGears/calendar/bench/adapt/golangical"
	"github.com/ZhijieGears/calendar/bench/adapt/golocales"
	"github.com/ZhijieGears/calendar/bench/adapt/goplayground"
	"github.com/ZhijieGears/calendar/bench/adapt/govcard"
	"github.com/ZhijieGears/calendar/bench/adapt/in"
	"github.com/ZhijieGears/calendar/bench/adapt/isoparse"
	"github.com/ZhijieGears/calendar/bench/adapt/jalaali"
	"github.com/ZhijieGears/calendar/bench/adapt/jodatime"
	"github.com/ZhijieGears/calendar/bench/adapt/lestrrat"
	"github.com/ZhijieGears/calendar/bench/adapt/lgirma"
	"github.com/ZhijieGears/calendar/bench/adapt/lofanmi"
	"github.com/ZhijieGears/calendar/bench/adapt/lunargo"
	"github.com/ZhijieGears/calendar/bench/adapt/monday"
	"github.com/ZhijieGears/calendar/bench/adapt/mshafiee"
	"github.com/ZhijieGears/calendar/bench/adapt/naturaldate"
	"github.com/ZhijieGears/calendar/bench/adapt/now"
	"github.com/ZhijieGears/calendar/bench/adapt/own"
	"github.com/ZhijieGears/calendar/bench/adapt/owndata"
	"github.com/ZhijieGears/calendar/bench/adapt/ptime"
	"github.com/ZhijieGears/calendar/bench/adapt/razor1"
	"github.com/ZhijieGears/calendar/bench/adapt/relvacode"
	"github.com/ZhijieGears/calendar/bench/adapt/rickar"
	"github.com/ZhijieGears/calendar/bench/adapt/rickb777"
	"github.com/ZhijieGears/calendar/bench/adapt/rrulego"
	"github.com/ZhijieGears/calendar/bench/adapt/stdtime"
	"github.com/ZhijieGears/calendar/bench/adapt/stephens"
	"github.com/ZhijieGears/calendar/bench/adapt/synchro"
	"github.com/ZhijieGears/calendar/bench/adapt/timefmt"
	"github.com/ZhijieGears/calendar/bench/adapt/when"
	"github.com/ZhijieGears/calendar/bench/cases"
	"github.com/ZhijieGears/calendar/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

func (p Part) Cases(root string) ([]map[string]any, []string, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any) []bench.Candidate {
	var out []bench.Candidate
	for i, c := range p.Candidates {
		if c.Footprint == "" {
			continue
		}
		b := bench.Candidate{Index: i, Calls: make([]func(), len(cs))}
		for j, k := range cs {
			in := c.Input(k)
			b.Calls[j] = func() { c.Run(in) }
		}
		out = append(out, b)
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any, echo []string) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	return casejson.Matches(c.Run(in), k, p.Input, echo)
}

func Want(want func(k map[string]any) string) func(got any, k map[string]any) bool {
	return func(got any, k map[string]any) bool {
		if w, ok := k["want"].(string); ok {
			return got == w
		}
		return got == want(k)
	}
}

func calendarDate(k map[string]any) string {
	return in.CalendarDate(in.Int(k["year"]), in.Str(k["month_code"]), in.Int(k["day"]))
}

func eraDate(k map[string]any) string {
	return in.EraDate(in.Str(k["era"]), in.Int(k["era_year"]), in.Str(k["month_code"]), in.Int(k["day"]))
}

func field(name string) func(map[string]any) string {
	return func(k map[string]any) string { return in.Str(k[name]) }
}

func dateAndProblems(k map[string]any) string {
	list, _ := k["problems"].([]any)
	problems := make([]string, len(list))
	for i, p := range list {
		problems[i] = in.Str(p)
	}
	return strings.TrimSpace(in.Str(k["date"]) + " " + strings.Join(problems, " "))
}

func period(k map[string]any) string {
	return in.Str(k["start"]) + " " + in.Str(k["end"]) + " " + in.Str(k["label"])
}

func occurrences(k map[string]any) string {
	list, _ := k["occurrences"].([]any)
	occ := make([]string, len(list))
	for i, o := range list {
		occ[i] = in.Str(o)
	}
	more, _ := k["more"].(bool)
	return in.Occurrences(occ, more)
}

func shifts(k map[string]any) string { return strings.ReplaceAll(in.Strs(k["shifts"]), " ", ",") }

func normalValue(k map[string]any) string { return in.NormalText(in.Value(k)) }

func zone(k map[string]any) string { return in.Str(k["instant"]) + " " + in.Str(k["local"]) }

func ownCalendar() Candidate {
	return Candidate{Name: Own, Prepare: own.PrepareCalendar, Run: own.Calendar}
}

func ownEra() Candidate { return Candidate{Name: Own, Prepare: own.PrepareCalendar, Run: own.Era} }

func eraPart(name string, others ...Candidate) Part {
	return Part{Name: name, Check: Want(eraDate), Candidates: append([]Candidate{ownEra()}, others...)}
}

var Parts = []Part{
	{Name: "农历", Check: Want(calendarDate), Candidates: []Candidate{
		{Name: Own, Footprint: "own-chinese", Prepare: own.PrepareCalendar, Run: own.Calendar},
		{Name: "Lofanmi/chinese-calendar-golang", Footprint: "lofanmi", Prepare: lofanmi.Prepare, Run: lofanmi.Lunar},
	}},
	{Name: "朝鲜历", Check: Want(calendarDate), Candidates: []Candidate{
		ownCalendar(),
		{Name: "chunghha/go-klc", Prepare: goklc.Prepare, Run: goklc.Run},
	}},
	{Name: "节气", Check: Want(nil), Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareYear, Run: own.SolarTerms},
		{Name: "6tail/lunar-go", Prepare: lunargo.PrepareYear, Run: lunargo.Terms},
		{Name: "Lofanmi/chinese-calendar-golang", Prepare: lofanmi.PrepareYear, Run: lofanmi.Terms},
	}},
	{Name: "伊斯兰历（乌姆库拉）", Check: Want(calendarDate), Candidates: []Candidate{
		{Name: Own, Footprint: "own-ummalqura", Prepare: own.PrepareCalendar, Run: own.Calendar},
		{Name: "hablullah/go-hijri umm al-qura", Footprint: "gohijri-ummalqura", Prepare: gohijri.Prepare, Run: gohijri.UmmAlQura},
	}},
	{Name: "伊斯兰历（表格历）", Check: Want(calendarDate), Candidates: []Candidate{
		ownCalendar(),
		{Name: "hablullah/go-hijri", Prepare: gohijri.Prepare, Run: gohijri.Civil},
	}},
	{Name: "希伯来历", Check: Want(calendarDate), Candidates: []Candidate{
		ownCalendar(),
		{Name: "dromara/carbon hebrew", Prepare: carbon.Prepare, Run: carbon.Hebrew},
	}},
	{Name: "波斯历", Check: Want(calendarDate), Candidates: []Candidate{
		{Name: Own, Footprint: "own-persian", Prepare: own.PrepareCalendar, Run: own.Calendar},
		{Name: "jalaali/go-jalaali", Footprint: "jalaali", Prepare: jalaali.Prepare, Run: jalaali.Run},
		{Name: "yaa110/go-persian-calendar", Footprint: "ptime", Prepare: ptime.Prepare, Run: ptime.Run},
		{Name: "mshafiee/jalali", Footprint: "mshafiee", Prepare: mshafiee.Prepare, Run: mshafiee.Run},
		{Name: "dromara/carbon persian", Footprint: "carbon-persian", Prepare: carbon.Prepare, Run: carbon.Persian},
	}},
	eraPart("佛历与民国纪年"),
	eraPart("日本年号", Candidate{Name: "blekksprut.net/gengou", Prepare: gengou.PrepareEra, Run: gengou.Era}),
	eraPart("科普特历"),
	eraPart("埃塞俄比亚历", Candidate{Name: "lgirma/ethiopian-calendar", Prepare: lgirma.Prepare, Run: lgirma.Run}),
	eraPart("印度国定历"),
	eraPart("伊斯兰历（天文纪元表格历）"),
	{Name: "自然周期", Check: Want(period), Candidates: []Candidate{
		{Name: Own, Footprint: "own-periods", Prepare: own.PreparePeriod, Run: own.Period},
		{Name: "jinzhu/now", Footprint: "now", Prepare: now.Prepare, Run: now.Run},
	}},
	{Name: "财务期", Check: Want(period), Candidates: []Candidate{
		{Name: Own, Prepare: own.PreparePeriod, Run: own.Period},
	}},
	{Name: "按月与年加减", Check: Want(field("date")), Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareAdd, Run: own.Add},
		{Name: "dromara/carbon", Prepare: carbon.PrepareAdd, Run: carbon.Add},
		{Name: "Go 标准库 time.AddDate", Prepare: stdtime.PrepareAdd, Run: stdtime.Add},
	}},
	{Name: "工作日", Check: Want(field("date")), Candidates: []Candidate{
		{Name: Own, Footprint: "own-workdays", Prepare: own.PrepareAdd, Run: own.Add},
		{Name: "rickar/cal", Footprint: "rickar", Prepare: rickar.Prepare, Run: rickar.Run},
	}},
	{Name: "公共假日", Check: Want(dateAndProblems), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareAdd, Run: owndata.Add},
	}},
	{Name: "交易日", Check: Want(dateAndProblems), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareAdd, Run: owndata.Add},
	}},
	{Name: "时区换算", Check: Want(zone), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareZone, Run: owndata.Zone},
		{Name: "Go 标准库 time", Prepare: stdtime.PrepareZone, Run: stdtime.Zone},
	}},
	{Name: "重复规则展开", Check: Want(occurrences), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareRecurrence, Run: owndata.Recurrence},
		{Name: "teambition/rrule-go", Prepare: rrulego.Prepare, Run: rrulego.Run},
		{Name: "stephens2424/rrule", Prepare: stephens.Prepare, Run: stephens.Run},
	}},
	{Name: "班次日历", Check: Want(shifts), Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareShifts, Run: own.Shifts},
	}},
	{Name: "iCalendar", Check: Want(normalValue), Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareText, Run: own.ICalendar},
		{Name: "arran4/golang-ical", Prepare: golangical.Prepare, Run: golangical.Run},
		{Name: "emersion/go-ical", Prepare: goical.Prepare, Run: goical.Run},
	}},
	{Name: "vCard", Check: Want(normalValue), Candidates: []Candidate{
		{Name: Own, Prepare: own.PrepareText, Run: own.VCard},
		{Name: "emersion/go-vcard", Prepare: govcard.Prepare, Run: govcard.Run},
	}},
	{Name: "相对时间", Check: Want(field("start")), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareRelative, Run: owndata.Relative},
		{Name: "olebedev/when", Prepare: when.Prepare, Run: when.Run},
		{Name: "markusmobius/go-dateparser", Prepare: dateparser.Prepare, Run: dateparser.Run},
		{Name: "tj/go-naturaldate", Prepare: naturaldate.Prepare, Run: naturaldate.Run},
		{Name: "ijt/go-anytime", Prepare: anytime.Prepare, Run: anytime.Run},
	}},
	{Name: "非公历的日期文本（写）", Check: Want(field("text")), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareDateText, Run: owndata.Format},
		{Name: "blekksprut.net/gengou", Prepare: gengou.PrepareText, Run: gengou.Text},
	}},
	{Name: "非公历的日期文本（读）", Check: Want(field("date")), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareDateText, Run: owndata.Parse},
	}},
	{Name: "公历日期文本（写）", Check: Want(field("text")), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareFormatText, Run: owndata.FormatText},
		{Name: "goodsign/monday", Prepare: monday.PrepareFormat, Run: monday.Format},
		{Name: "vjeantet/jodaTime", Prepare: jodatime.PrepareFormat, Run: jodatime.Format},
		{Name: "itchyny/timefmt-go", Prepare: timefmt.PrepareFormat, Run: timefmt.Format},
		{Name: "lestrrat-go/strftime", Prepare: lestrrat.PrepareFormat, Run: lestrrat.Format},
		{Name: "Go 标准库 time", Prepare: stdtime.PrepareFormat, Run: stdtime.Format},
		{Name: "razor-1/cldr", Prepare: razor1.PrepareFormat, Run: razor1.Format},
		{Name: "bep/golocales", Prepare: golocales.PrepareFormat, Run: golocales.Format},
		{Name: "go-playground/locales", Prepare: goplayground.PrepareFormat, Run: goplayground.Format},
	}},
	{Name: "公历日期文本（读）", Check: Want(in.Expected), Candidates: []Candidate{
		{Name: Own, Prepare: owndata.PrepareParseText, Run: owndata.ParseText},
		{Name: "goodsign/monday", Prepare: monday.PrepareParse, Run: monday.Parse},
		{Name: "vjeantet/jodaTime", Prepare: jodatime.PrepareParse, Run: jodatime.Parse},
		{Name: "itchyny/timefmt-go", Prepare: timefmt.PrepareParse, Run: timefmt.Parse},
		{Name: "Go 标准库 time", Prepare: stdtime.PrepareParse, Run: stdtime.Parse},
		{Name: "araddon/dateparse", Prepare: dateparse.PrepareParse, Run: dateparse.Parse},
	}},
	{Name: "ISO 8601 日期与时间（读）", Check: Want(in.Expected), Candidates: []Candidate{
		{Name: Own, Footprint: "own-iso8601", Prepare: owndata.PrepareParseText, Run: owndata.ParseText},
		{Name: "relvacode/iso8601", Prepare: relvacode.Prepare, Run: relvacode.ISO},
		{Name: "Go 标准库 time", Prepare: stdtime.PrepareISO, Run: stdtime.ISO},
		{Name: "Code-Hex/synchro iso8601", Footprint: "synchro", Prepare: synchro.Prepare, Run: synchro.ISO},
		{Name: "bsolomon1124/isoparse", Prepare: isoparse.Prepare, Run: isoparse.ISO},
		{Name: "rickb777/date", Prepare: rickb777.Prepare, Run: rickb777.ISO},
	}},
}
