// Package goplayground adapts github.com/go-playground/locales v0.14.2: a package per locale generated from CLDR
// with FmtDateFull to FmtDateShort, no patterns; the locales of the format cases it has packages for.
package goplayground

import (
	"time"

	"github.com/go-playground/locales"
	"github.com/go-playground/locales/ar"
	"github.com/go-playground/locales/de"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/es"
	"github.com/go-playground/locales/fr"
	"github.com/go-playground/locales/it"
	"github.com/go-playground/locales/ja"
	"github.com/go-playground/locales/ko"
	"github.com/go-playground/locales/nl"
	"github.com/go-playground/locales/pt"
	"github.com/go-playground/locales/ru"
	"github.com/go-playground/locales/zh"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var byLocale = map[string]func() locales.Translator{
	"ar": ar.New, "de": de.New, "en": en.New, "es": es.New, "fr": fr.New, "it": it.New, "ja": ja.New, "ko": ko.New,
	"nl": nl.New, "pt": pt.New, "ru": ru.New, "zh": zh.New,
}

type formatIn struct {
	tr     locales.Translator
	t      time.Time
	format string
}

func PrepareFormat(k map[string]any) any {
	f := formatIn{t: in.DateTextValue(in.Value(k)), format: in.Param(k, "format")}
	if n, ok := byLocale[in.Param(k, "locale")]; ok {
		f.tr = n()
	}
	return f
}

func Format(v any) any {
	f, _ := v.(formatIn)
	if f.tr == nil {
		return in.Unsupported
	}
	switch f.format {
	case "full":
		return f.tr.FmtDateFull(f.t)
	case "long":
		return f.tr.FmtDateLong(f.t)
	case "medium":
		return f.tr.FmtDateMedium(f.t)
	case "short":
		return f.tr.FmtDateShort(f.t)
	}
	return in.Unsupported
}
