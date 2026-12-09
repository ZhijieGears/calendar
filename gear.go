package calendar

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"strings"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	zones    func() (zones, error)
	texts    *ops.CalendarTexts
	holidays func() (holidays, error)
	markets  func() (markets, error)
}

// zones, holidays and markets carry datapack.ErrMissing when their package is not installed: an operation that needs
// it answers gear.data_missing, the others work (launchpad docs/platform/gears.md section 3.3).
type zones struct {
	z       *ops.TimeZones
	missing error
}

type holidays struct {
	h       *ops.Holidays
	missing error
}

type markets struct {
	m       *ops.Markets
	missing error
}

var _ gen.Handler = (*Gear)(nil)

// New builds the Gear on the data installed in dataDir. Its load units (launchpad docs/platform/performance.md section
// 2) are the data packages, read where they are mapped, the time zones read from tzdb, and the tables of ops.Units;
// nothing is built at package initialization.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	data, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	g := &Gear{texts: ops.NewCalendarTexts(data.Get)}
	g.zones = gearkit.Unit(units, "tzdb", func() (zones, error) {
		p, err := data.Get("tzdb")
		if errors.Is(err, datapack.ErrMissing) {
			return zones{missing: err}, nil
		}
		if err != nil {
			return zones{}, err
		}
		return zones{z: ops.NewTimeZones(p)}, nil
	})
	g.holidays = gearkit.Unit(units, "holidays", func() (holidays, error) {
		p, err := data.Get("holidays")
		if errors.Is(err, datapack.ErrMissing) {
			return holidays{missing: err}, nil
		}
		return holidays{h: ops.NewHolidays(p)}, err
	})
	g.markets = gearkit.Unit(units, "trading", func() (markets, error) {
		p, err := data.Get("trading")
		if errors.Is(err, datapack.ErrMissing) {
			return markets{missing: err}, nil
		}
		return markets{m: ops.NewMarkets(p)}, err
	})
	for _, u := range ops.Units() {
		gearkit.Unit(units, u.Name, func() (struct{}, error) {
			u.Load()
			return struct{}{}, nil
		})
	}
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}

// invalid makes err an invalid request (gear.invalid_request, 400), for what the contract describes but does not
// check: ogen v1.27.0 reports the errors of an ogenerrors.Error with its code.
func invalid(err error) error { return &ogenerrors.DecodeRequestError{Err: err} }

func (g *Gear) timeZones() (*ops.TimeZones, error) {
	z, err := g.zones()
	if err != nil {
		return nil, err
	}
	if z.missing != nil {
		return nil, z.missing
	}
	return z.z, nil
}

// workingDays reads the holidays of the country a request names, or the closed days of its market
// (contract/openapi.yaml 0.13.0 WorkingDays.country and market).
func (g *Gear) workingDays(o gen.OptWorkingDays) (ops.WorkingDays, error) {
	w := o.Value
	switch {
	case !o.Set || !w.Country.Set && !w.Subdivision.Set && !w.Market.Set:
		return ops.NewWorkingDays(o, nil), nil
	case !w.Country.Set:
		return ops.WorkingDays{}, invalid(errors.New("working_days.subdivision or market without working_days.country"))
	case w.Market.Set:
		return g.marketDays(o)
	}
	cc := w.Country.Value
	if sub := w.Subdivision; sub.Set && !validSubdivision(cc, sub.Value) {
		return ops.WorkingDays{}, invalid(fmt.Errorf("%q is not an ISO 3166-2 code of %s", sub.Value, cc))
	}
	h, err := g.holidays()
	if err != nil {
		return ops.WorkingDays{}, err
	}
	if h.missing != nil {
		return ops.WorkingDays{}, h.missing
	}
	days, err := h.h.Country(cc)
	if err != nil {
		return ops.WorkingDays{}, err
	}
	if days == nil {
		return ops.WorkingDays{}, invalid(fmt.Errorf("the holidays package has no country %q", cc))
	}
	return ops.NewWorkingDays(o, days.DaysOff(w.Subdivision.Value)), nil
}

func (g *Gear) marketDays(o gen.OptWorkingDays) (ops.WorkingDays, error) {
	cc, mic := o.Value.Country.Value, o.Value.Market.Value
	if o.Value.Subdivision.Set {
		return ops.WorkingDays{}, invalid(errors.New("working_days.market with working_days.subdivision"))
	}
	m, err := g.markets()
	if err != nil {
		return ops.WorkingDays{}, err
	}
	if m.missing != nil {
		return ops.WorkingDays{}, m.missing
	}
	d, err := m.m.Market(cc, mic)
	if err != nil {
		return ops.WorkingDays{}, err
	}
	if d == nil {
		return ops.WorkingDays{}, invalid(fmt.Errorf("the trading package has no market %q in %s", mic, cc))
	}
	return ops.NewWorkingDays(o, d), nil
}

// validSubdivision checks the form of an ISO 3166-2 code: the country, a hyphen and 1 to 3 letters or digits.
func validSubdivision(cc, code string) bool {
	rest, ok := strings.CutPrefix(code, cc+"-")
	return ok && len(rest) >= 1 && len(rest) <= 3 && !strings.ContainsFunc(rest, func(r rune) bool {
		return (r < 'A' || r > 'Z') && (r < '0' || r > '9')
	})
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
	w, err := g.workingDays(req.WorkingDays)
	if err != nil {
		return nil, err
	}
	return &gen.AddToDateOK{Results: each(req.Values, func(v string) gen.DateResult { return ops.AddToDate(req, w, v) })}, nil
}

func (g *Gear) CountBetween(_ context.Context, req *gen.BetweenRequest) (*gen.CountBetweenOK, error) {
	w, err := g.workingDays(req.WorkingDays)
	if err != nil {
		return nil, err
	}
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

func (g *Gear) textContext(cal gen.Calendar, locale gen.TextLocale) (ops.TextContext, error) {
	if !ops.ValidLocale(string(locale)) {
		return ops.TextContext{}, invalid(fmt.Errorf("locale %q is not a BCP 47 language tag", locale))
	}
	return g.texts.Context(cal, string(locale))
}

func (g *Gear) FormatCalendarDate(_ context.Context, req *gen.FormatCalendarDateRequest) (*gen.FormatCalendarDateOK, error) {
	x, err := g.textContext(req.Calendar, req.Locale)
	if err != nil {
		return nil, err
	}
	out := &gen.FormatCalendarDateOK{Locale: x.Locale(), Results: each(req.Values, func(v string) gen.CalendarTextResult {
		return ops.FormatCalendarDate(x, req.Style, v)
	})}
	return out, nil
}

func (g *Gear) ParseCalendarDate(_ context.Context, req *gen.ParseCalendarDateRequest) (*gen.ParseCalendarDateOK, error) {
	x, err := g.textContext(req.Calendar, req.Locale)
	if err != nil {
		return nil, err
	}
	out := &gen.ParseCalendarDateOK{Locale: x.Locale(), Results: each(req.Values, func(v string) gen.ParsedCalendarDate {
		return ops.ParseCalendarDate(x, v)
	})}
	return out, nil
}

func (g *Gear) dateTextFormats(locale gen.OptTextLocale, formats []gen.DateTextFormat, reading bool) (ops.DateTextFormats, error) {
	if locale.Set && !ops.ValidLocale(string(locale.Value)) {
		return ops.DateTextFormats{}, invalid(fmt.Errorf("locale %q is not a BCP 47 language tag", locale.Value))
	}
	texts := make([]string, len(formats))
	for i, f := range formats {
		texts[i] = string(f)
	}
	x, err := g.texts.DateTextFormats(string(locale.Value), locale.Set, texts, reading)
	if ops.IsFormatError(err) {
		return x, invalid(err)
	}
	return x, err
}

func (g *Gear) FormatDateText(_ context.Context, req *gen.FormatDateTextRequest) (*gen.FormatDateTextOK, error) {
	x, err := g.dateTextFormats(req.Locale, []gen.DateTextFormat{req.Format}, false)
	if err != nil {
		return nil, err
	}
	out := &gen.FormatDateTextOK{Results: each(req.Values, func(v string) gen.DateTextResult { return ops.FormatDateText(x, v) })}
	if l := x.Locale(); l != "" {
		out.Locale = gen.NewOptString(l)
	}
	return out, nil
}

func (g *Gear) ParseDateText(_ context.Context, req *gen.ParseDateTextRequest) (*gen.ParseDateTextOK, error) {
	x, err := g.dateTextFormats(req.Locale, req.Formats, true)
	if err != nil {
		return nil, err
	}
	out := &gen.ParseDateTextOK{Results: each(req.Values, func(v string) gen.ParsedDateText {
		return ops.ParseDateText(x, req.TwoDigitYearStart.Value, v)
	})}
	if l := x.Locale(); l != "" {
		out.Locale = gen.NewOptString(l)
	}
	return out, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}
