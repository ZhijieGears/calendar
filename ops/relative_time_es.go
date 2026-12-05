package ops

import (
	"strings"
)

func wordNumber(s string, words map[string]int, tens map[string]int, joiners []string) (int, bool) {
	if n, ok := digits(s); ok {
		return n, true
	}
	if n, ok := words[s]; ok {
		return n, true
	}
	if n, ok := tens[s]; ok {
		return n, true
	}
	for _, j := range joiners {
		if t, o, ok := strings.Cut(s, j); ok {
			a, ok1 := tens[t]
			b, ok2 := words[o]
			if ok1 && ok2 && b > 0 && b < 10 {
				return a + b, true
			}
		}
	}
	return 0, false
}

var (
	esWords = once[map[string]int]{build: func() map[string]int {
		return map[string]int{
			"cero": 0, "un": 1, "una": 1, "uno": 1, "dos": 2, "tres": 3, "cuatro": 4, "cinco": 5, "seis": 6, "siete": 7,
			"ocho": 8, "nueve": 9, "diez": 10, "once": 11, "doce": 12, "trece": 13, "catorce": 14, "quince": 15,
			"dieciseis": 16, "diecisiete": 17, "dieciocho": 18, "diecinueve": 19, "veinte": 20, "veintiun": 21,
			"veintiuno": 21, "veintiuna": 21, "veintidos": 22, "veintitres": 23, "veinticuatro": 24, "veinticinco": 25,
			"veintiseis": 26, "veintisiete": 27, "veintiocho": 28, "veintinueve": 29,
		}
	}}
	esTens = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"treinta": 30, "cuarenta": 40, "cincuenta": 50, "sesenta": 60, "setenta": 70, "ochenta": 80, "noventa": 90}
	}}
)

func esNumber(s string) (int, bool) {
	return wordNumber(s, esWords.get(), esTens.get(), []string{" y "})
}

const (
	esNum  = `([0-9]+|[a-z]+(?: y [a-z]+)?)`
	esUnit = `(dias?|semanas?|mes|meses|anos?|horas?|minutos?)`
)

const esDayName = `(lunes|martes|miercoles|jueves|viernes|sabado|domingo)`

var (
	esUnits = once[map[string]unit]{build: func() map[string]unit {
		return map[string]unit{"dia": unitDay, "semana": unitWeek, "mes": unitMonth, "ano": unitYear, "hora": unitHour, "minuto": unitMinute}
	}}
	esAfter = []*lazyRegexp{
		{expr: `^(?:dentro de|en) ` + esNum + ` ` + esUnit + `$`, needs: []string{"dentro de ", "en "}},
		{expr: `^` + esNum + ` ` + esUnit + ` (?:despues|mas tarde)$`, needs: []string{"despues", "mas tarde"}},
	}
	esAgo      = &lazyRegexp{expr: `^hace ` + esNum + ` ` + esUnit + `$`, needs: []string{"hace "}}
	esHalfHour = &lazyRegexp{expr: `^(?:dentro de|en) media hora$`, needs: []string{"media hora"}}
	esDays     = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"hoy": 0, "manana": 1, "pasado manana": 2, "ayer": -1, "anteayer": -2, "antes de ayer": -2, "antier": -2}
	}}
	esWeekdays = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"domingo": 0, "lunes": 1, "martes": 2, "miercoles": 3, "jueves": 4, "viernes": 5, "sabado": 6}
	}}
	esDayNames  = []string{"lunes", "martes", "miercoles", "jueves", "viernes", "sabado", "domingo"}
	esBare      = &lazyRegexp{expr: `^(?:el )?` + esDayName + `$`, needs: esDayNames}
	esThis      = &lazyRegexp{expr: `^este ` + esDayName + `$`, needs: esDayNames}
	esComing    = &lazyRegexp{expr: `^(?:el )?(?:proximo ` + esDayName + `|` + esDayName + ` (?:que viene|proximo))$`, needs: esDayNames}
	esPast      = &lazyRegexp{expr: `^(?:el )?` + esDayName + ` pasado$`, needs: esDayNames}
	esOfWeek    = &lazyRegexp{expr: `^(?:el )?` + esDayName + ` de (esta semana|la semana que viene|la proxima semana|la semana pasada)$`, needs: esDayNames}
	esPeriodRe  = &lazyRegexp{expr: `^(?:(?:este|esta) (semana|mes|trimestre|ano|fin de semana)|(?:el|la) (semana|mes|trimestre|ano|fin de semana) (que viene|proxim[oa]|pasad[oa])|(?:el|la) proxim[oa] (semana|mes|trimestre|ano|fin de semana)|(?:el )?(fin de semana))$`, needs: []string{"semana", "mes", "trimestre", "ano"}}
	esMonthPart = &lazyRegexp{expr: `^(?:a )?(principios|mediados|finales|fin|final) de(?:l)? (mes|este mes|mes que viene|proximo mes|mes pasado|ano|este ano|ano que viene|proximo ano|ano pasado)$`, needs: []string{" de"}}
	esTimeRe    = &lazyRegexp{expr: `^(?:a )?(?:las |la )?` + esNum + `(?::([0-9]{2})| y media| y cuarto| menos cuarto)?(?: en punto)?(?: de la (manana|tarde|noche|madrugada))?$`}
	esYears     = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"ano": 0, "este ano": 0, "ano que viene": 1, "proximo ano": 1, "ano pasado": -1}
	}}
	esMonths = once[map[string]int]{build: func() map[string]int {
		return map[string]int{"mes": 0, "este mes": 0, "mes que viene": 1, "proximo mes": 1, "mes pasado": -1}
	}}
)

func singular(u string) string {
	switch u {
	case "mes", "meses":
		return "mes"
	}
	return strings.TrimSuffix(u, "s")
}

func esAmount(c RelativeContext, s string) (span, bool) {
	if esHalfHour.MatchString(s) {
		return c.amount(30, unitMinute), true
	}
	sign, m := 1, []string(nil)
	for _, re := range esAfter {
		if m = re.FindStringSubmatch(s); m != nil {
			break
		}
	}
	if m == nil {
		if m = esAgo.FindStringSubmatch(s); m == nil {
			return span{}, false
		}
		sign = -1
	}
	n, ok := esNumber(m[1])
	u, known := esUnits.get()[singular(m[2])]
	if !ok || !known {
		return span{}, false
	}
	return c.amount(sign*n, u), true
}

func esOffset(word string) int {
	switch {
	case word == "que viene" || strings.HasPrefix(word, "proxim"):
		return 1
	case strings.HasPrefix(word, "pasad"):
		return -1
	}
	return 0
}

func (c RelativeContext) period(kind string, n int) span {
	switch kind {
	case "mes", "month":
		return days(monthOf(c.refDay, n))
	case "trimestre", "quarter":
		return days(quarterOf(c.refDay, n))
	case "ano", "year":
		return days(yearOf(c.refDay, n))
	case "fin de semana", "weekend":
		return c.weekend(n)
	}
	start := c.weekOf(c.refDay, n)
	return days(start, start+6)
}

func esDay(c RelativeContext, s string) (span, bool) {
	if n, ok := esDays.get()[s]; ok {
		return days(c.refDay+n, c.refDay+n), true
	}
	if m := esBare.FindStringSubmatch(s); m != nil {
		return c.weekdayNext(esWeekdays.get()[m[1]], false), true
	}
	if m := esThis.FindStringSubmatch(s); m != nil {
		return c.weekdayIn(esWeekdays.get()[m[1]], 0), true
	}
	if m := esComing.FindStringSubmatch(s); m != nil {
		return c.weekdayNext(esWeekdays.get()[m[1]+m[2]], true), true
	}
	if m := esPast.FindStringSubmatch(s); m != nil {
		return c.weekdayLast(esWeekdays.get()[m[1]]), true
	}
	if m := esOfWeek.FindStringSubmatch(s); m != nil {
		n := map[string]int{"esta semana": 0, "la semana pasada": -1}[m[2]]
		if strings.Contains(m[2], "viene") || strings.Contains(m[2], "proxima") {
			n = 1
		}
		return c.weekdayIn(esWeekdays.get()[m[1]], n), true
	}
	if m := esPeriodRe.FindStringSubmatch(s); m != nil {
		switch {
		case m[1] != "":
			return c.period(m[1], 0), true
		case m[2] != "":
			return c.period(m[2], esOffset(m[3])), true
		case m[4] != "":
			return c.period(m[4], 1), true
		}
		return c.period(m[5], 0), true
	}
	if m := esMonthPart.FindStringSubmatch(s); m != nil {
		part := map[string]int{"principios": 0, "mediados": 1}[m[1]]
		if m[1] == "finales" || m[1] == "fin" || m[1] == "final" {
			part = 2
		}
		if n, ok := esMonths.get()[m[2]]; ok {
			first, last := monthOf(c.refDay, n)
			return monthPart(first, last, part), true
		}
		first, last := yearOf(c.refDay, esYears.get()[m[2]])
		switch part {
		case 0:
			return days(first, first+30), true
		case 2:
			return yearEnd(last), true
		}
	}
	return span{}, false
}

func esTime(s string) (int, int, bool) {
	switch s {
	case "mediodia", "al mediodia", "a mediodia":
		return 12, 0, true
	case "medianoche", "a medianoche", "a la medianoche":
		return 24, 0, true
	}
	m := esTimeRe.FindStringSubmatch(s)
	if m == nil || !strings.HasPrefix(s, "a ") && !strings.HasPrefix(s, "las ") && !strings.HasPrefix(s, "la ") && m[2] == "" && m[3] == "" {
		return 0, 0, false
	}
	h, ok := esNumber(m[1])
	if !ok || h > 24 || m[3] != "" && h > 12 {
		return 0, 0, false
	}
	mi := 0
	switch {
	case m[2] != "":
		mi, _ = digits(m[2])
	case strings.Contains(s, " y media"):
		mi = 30
	case strings.Contains(s, " y cuarto"):
		mi = 15
	case strings.Contains(s, " menos cuarto"):
		h, mi = h-1, 45
	}
	switch m[3] {
	case "tarde":
		if h < 12 {
			h += 12
		}
	case "noche":
		if h == 12 {
			h = 24
		} else if h < 12 && h >= 6 {
			h += 12
		}
	}
	return h, mi, h >= 0
}

func esPoint(c RelativeContext, s string) (span, bool) {
	if d, ok := esDay(c, s); ok {
		return d, true
	}
	if h, mi, ok := esTime(s); ok {
		return c.withTime(days(c.refDay, c.refDay), h, mi)
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			continue
		}
		if h, mi, ok := esTime(s[i+1:]); ok {
			if day, ok := esDay(c, s[:i]); ok {
				return c.withTime(day, h, mi)
			}
		}
	}
	return span{}, false
}

var esGrammar = grammar(func(c RelativeContext, s string) (span, bool) {
	if out, ok := esAmount(c, s); ok {
		return out, true
	}
	for _, p := range []struct {
		prefix   string
		included bool
	}{{"antes del ", false}, {"antes de ", false}, {"para el ", true}, {"para ", true}, {"a mas tardar el ", true}, {"a mas tardar ", true}} {
		if inner, ok := strings.CutPrefix(s, p.prefix); ok {
			if p.prefix == "antes del " || p.prefix == "para el " || p.prefix == "a mas tardar el " {
				inner = "el " + inner
			}
			if x, ok := esPoint(c, inner); ok {
				return c.deadline(x, p.included)
			}
			if x, ok := esPoint(c, "a "+inner); ok {
				return c.deadline(x, p.included)
			}
		}
	}
	return esPoint(c, s)
})
