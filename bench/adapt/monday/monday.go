// Package monday adapts github.com/goodsign/monday v1.0.3: Go time layouts with the month and day names of 47
// locales.
package monday

import (
	"strings"
	"time"

	"github.com/goodsign/monday"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

// locale gives the locale of goodsign/monday v1.0.3 (monday.ListLocales) for a BCP 47 tag: the tag itself, or the
// language's main country.
func locale(tag string) (monday.Locale, bool) {
	tag = strings.ReplaceAll(tag, "-", "_")
	main := map[string]string{
		"en": "en_US", "da": "da_DK", "nl": "nl_NL", "fi": "fi_FI", "fr": "fr_FR", "de": "de_DE", "hu": "hu_HU",
		"it": "it_IT", "nb": "nb_NO", "pl": "pl_PL", "pt": "pt_PT", "ro": "ro_RO", "ru": "ru_RU", "es": "es_ES",
		"ca": "ca_ES", "sv": "sv_SE", "tr": "tr_TR", "uk": "uk_UA", "bg": "bg_BG", "zh": "zh_CN", "ko": "ko_KR",
		"ja": "ja_JP", "el": "el_GR", "id": "id_ID", "cs": "cs_CZ", "sl": "sl_SI", "lt": "lt_LT", "et": "et_EE",
		"hr": "hr_HR", "lv": "lv_LV", "sk": "sk_SK", "th": "th_TH", "uz": "uz_UZ", "kk": "kk_KZ",
	}
	if m, ok := main[tag]; ok {
		tag = m
	}
	for _, l := range monday.ListLocales() {
		if string(l) == tag {
			return l, true
		}
	}
	return "", false
}

func has(tag string) bool {
	_, ok := locale(tag)
	return ok
}

type formatIn struct {
	in.FormatIn
	l monday.Locale
}

func PrepareFormat(k map[string]any) any {
	f, _ := in.PrepareFormat(k, has, in.GoLayout).(in.FormatIn)
	l, _ := locale(in.Param(k, "locale"))
	return formatIn{f, l}
}

func Format(v any) any {
	f, _ := v.(formatIn)
	if !f.OK {
		return in.Unsupported
	}
	return monday.Format(f.T, f.Layout, f.l)
}

type parseIn struct {
	in.ParseIn
	l monday.Locale
}

func PrepareParse(k map[string]any) any {
	p, _ := in.PrepareParse(k, has, in.GoLayout).(in.ParseIn)
	l, _ := locale(in.Param(k, "locale"))
	return parseIn{p, l}
}

func Parse(v any) any {
	p, _ := v.(parseIn)
	if !p.OK {
		return in.Unsupported
	}
	t, err := monday.ParseInLocation(p.Layout, p.Value, time.UTC, p.l)
	if err != nil {
		return "error"
	}
	return in.Reading(t, p.Date, p.Clock, p.Offset, p.Frac)
}
