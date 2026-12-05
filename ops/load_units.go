package ops

// Unit is a load unit of the Gear's own tables (launchpad docs/platform/performance.md section 2): Load builds
// them at start-up, or on first use when the unit is lazy.
type Unit struct {
	Name string
	Load func()
}

func Units() []Unit {
	return []Unit{
		{"calendars", func() {
			calendars.get()
			japaneseEras.get()
			ummalquraYearStarts.get()
			persianYearStarts.get()
		}},
		{"date-text", func() {
			styleIndex.get()
			nameWidths.get()
			eraWidths.get()
			hebrewLetterValues.get()
			hebrewSpecial.get()
			numeralTables.get()
		}},
		{"working-days", func() { weekdays.get() }},
		{"time-zones", func() { firstMoment.get(); lastMoment.get() }},
		{"icalendar", func() { icalendar.get(); cardValues() }},
		{"vcard", func() { vcard.get(); cardValues() }},
		{"relative-time-zh", func() {
			grammars.get()
			zhDigits.get()
			zhUnits.get()
			zhDays.get()
			zhWeekdays.get()
			zhYears.get()
			zhShorthand.get()
			compile(zhAmountRe, zhWeekdayRe, zhWeekRe, zhMonthPart, zhYearPart, zhTimeRe, zhClockRe)
		}},
		{"relative-time-es", func() {
			grammars.get()
			esWords.get()
			esTens.get()
			esUnits.get()
			esDays.get()
			esWeekdays.get()
			esYears.get()
			esMonths.get()
			compile(esAfter...)
			compile(esAgo, esHalfHour, esBare, esThis, esComing, esPast, esOfWeek, esPeriodRe, esMonthPart, esTimeRe)
		}},
		{"relative-time-en", func() {
			grammars.get()
			enWords.get()
			enTens.get()
			enUnits.get()
			enDays.get()
			enWeekdays.get()
			enShorthand.get()
			compile(enAfter...)
			compile(enAgo, enHalfHour, enWeekdayRe, enPeriodRe, enPartRe, enTimeRe)
		}},
	}
}

func compile(res ...*lazyRegexp) {
	for _, re := range res {
		re.get()
	}
}

func cardValues() {
	durationType.get()
	recurNumbers.get()
	textEscaper.get()
	caretEncoder.get()
	reDuration.get()
	reFloat.get()
	reInteger.get()
	reTag.get()
}
