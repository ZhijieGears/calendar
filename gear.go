package calendar

import (
	"context"
	_ "embed"
	"net/http"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	tables *datapack.Set
	zones  *ops.TimeZones
	texts  *ops.CalendarTexts
}

var _ gen.Handler = (*Gear)(nil)

func New(dataDir string) (*Gear, error) {
	s, err := datapack.Load(dataDir, Manifest)
	if err != nil {
		return nil, err
	}
	g := &Gear{tables: s}
	if p, err := s.Get("tzdb"); err == nil {
		g.zones = ops.NewTimeZones(p)
	}
	if p, err := s.Get("calendar-text"); err == nil {
		if g.texts, err = ops.NewCalendarTexts(p); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func Open(dataDir string) (http.Handler, error) {
	g, err := New(dataDir)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func (g *Gear) timeZones() (*ops.TimeZones, error) {
	if g.zones == nil {
		_, err := g.tables.Get("tzdb")
		return nil, err
	}
	return g.zones, nil
}

func each[V, R any](values []V, f func(V) R) []R {
	out := make([]R, len(values))
	for i, v := range values {
		out[i] = f(v)
	}
	return out
}

func (g *Gear) ToCalendarDate(_ context.Context, req *gen.ToCalendarDateRequest) (*gen.ToCalendarDateOK, error) {
	return &gen.ToCalendarDateOK{Results: each(req.Values, func(v string) gen.CalendarDateResult {
		return ops.ToCalendarDate(req.Calendar, v)
	})}, nil
}

func (g *Gear) FromCalendarDate(_ context.Context, req *gen.FromCalendarDateRequest) (*gen.FromCalendarDateOK, error) {
	return &gen.FromCalendarDateOK{Results: each(req.Values, func(v gen.CalendarDate) gen.GregorianDateResult {
		return ops.FromCalendarDate(req.Calendar, v)
	})}, nil
}

func (g *Gear) SolarTerms(_ context.Context, req *gen.SolarTermsRequest) (*gen.SolarTermsOK, error) {
	return &gen.SolarTermsOK{Results: each(req.Values, ops.SolarTerms)}, nil
}

func (g *Gear) PeriodOf(_ context.Context, req *gen.PeriodRequest) (*gen.PeriodOfOK, error) {
	rules := ops.NewPeriodRules(req)
	return &gen.PeriodOfOK{Results: each(req.Values, func(v string) gen.PeriodResult { return ops.PeriodOf(rules, v) })}, nil
}

func (g *Gear) AddToDate(_ context.Context, req *gen.AddRequest) (*gen.AddToDateOK, error) {
	w := ops.NewWorkingDays(req.WorkingDays)
	return &gen.AddToDateOK{Results: each(req.Values, func(v string) gen.DateResult { return ops.AddToDate(req, w, v) })}, nil
}

func (g *Gear) CountBetween(_ context.Context, req *gen.BetweenRequest) (*gen.CountBetweenOK, error) {
	w := ops.NewWorkingDays(req.WorkingDays)
	return &gen.CountBetweenOK{Results: each(req.Values, func(v gen.DateRange) gen.CountResult {
		return ops.CountBetween(req.Unit, w, v)
	})}, nil
}

func (g *Gear) ExpandRecurrence(_ context.Context, req *gen.RecurrenceRequest) (*gen.ExpandRecurrenceOK, error) {
	zones, err := g.timeZones()
	if err != nil {
		return nil, err
	}
	return &gen.ExpandRecurrenceOK{Results: each(req.Values, func(v gen.Recurrence) gen.RecurrenceResult {
		return ops.ExpandRecurrence(zones, v)
	})}, nil
}

func (g *Gear) ExpandShifts(_ context.Context, req *gen.ShiftRequest) (*gen.ExpandShiftsOK, error) {
	return &gen.ExpandShiftsOK{Results: each(req.Values, ops.ExpandShifts)}, nil
}

func (g *Gear) ParseICalendar(_ context.Context, req *gen.TextRequest) (*gen.ParseICalendarOK, error) {
	return &gen.ParseICalendarOK{Results: each(req.Values, ops.ParseICalendar)}, nil
}

func (g *Gear) GenerateICalendar(_ context.Context, req *gen.JCalRequest) (*gen.GenerateICalendarOK, error) {
	return &gen.GenerateICalendarOK{Results: each(req.Values, ops.GenerateICalendar)}, nil
}

func (g *Gear) ParseVCard(_ context.Context, req *gen.TextRequest) (*gen.ParseVCardOK, error) {
	return &gen.ParseVCardOK{Results: each(req.Values, ops.ParseVCard)}, nil
}

func (g *Gear) GenerateVCard(_ context.Context, req *gen.JCalRequest) (*gen.GenerateVCardOK, error) {
	return &gen.GenerateVCardOK{Results: each(req.Values, ops.GenerateVCard)}, nil
}

func (g *Gear) ResolveRelativeTime(_ context.Context, req *gen.RelativeTimeRequest) (*gen.ResolveRelativeTimeOK, error) {
	zones, err := g.timeZones()
	if err != nil {
		return nil, err
	}
	c := ops.NewRelativeContext(req, zones)
	return &gen.ResolveRelativeTimeOK{Results: each(req.Values, func(v string) gen.RelativeTimeResult { return ops.ResolveRelativeTime(c, v) })}, nil
}

func (g *Gear) ConvertTimeZone(_ context.Context, req *gen.ConvertTimeZoneRequest) (*gen.ConvertTimeZoneOK, error) {
	zones, err := g.timeZones()
	if err != nil {
		return nil, err
	}
	c := ops.NewZoneConversion(zones, req)
	return &gen.ConvertTimeZoneOK{Release: zones.Release(), Results: each(req.Values, func(v string) gen.ConvertTimeZoneResult {
		return ops.ConvertTimeZone(c, v)
	})}, nil
}

func (g *Gear) calendarTexts() (*ops.CalendarTexts, error) {
	if g.texts == nil {
		_, err := g.tables.Get("calendar-text")
		return nil, err
	}
	return g.texts, nil
}

func (g *Gear) FormatCalendarDate(_ context.Context, req *gen.FormatCalendarDateRequest) (*gen.FormatCalendarDateOK, error) {
	texts, err := g.calendarTexts()
	if err != nil {
		return nil, err
	}
	x, err := texts.Context(req.Calendar, string(req.Locale))
	if err != nil {
		return nil, err
	}
	out := &gen.FormatCalendarDateOK{Locale: x.Locale(), Results: each(req.Values, func(v string) gen.CalendarTextResult {
		return ops.FormatCalendarDate(x, req.Style, v)
	})}
	return out, nil
}

func (g *Gear) ParseCalendarDate(_ context.Context, req *gen.ParseCalendarDateRequest) (*gen.ParseCalendarDateOK, error) {
	texts, err := g.calendarTexts()
	if err != nil {
		return nil, err
	}
	x, err := texts.Context(req.Calendar, string(req.Locale))
	if err != nil {
		return nil, err
	}
	out := &gen.ParseCalendarDateOK{Locale: x.Locale(), Results: each(req.Values, func(v string) gen.ParsedCalendarDate {
		return ops.ParseCalendarDate(x, v)
	})}
	return out, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
