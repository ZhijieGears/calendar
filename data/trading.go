package data

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// TradingColumns: a row per day an exchange (market, its ISO 10383 MIC) is closed (kind closed) or trades for part
// of the day (kind half_day), in the trading-country-<CC> package of its country (launchpad docs/platform/gears.md
// section 3.3); name is the occasion. A market covers the whole years its rows fall in, a row of kind covered (name
// empty) reaching the years without a closed day or half day at either end, as in HolidayColumns.
var TradingColumns = []string{"market", "name", "kind"}

const micList = "ISO10383_MIC.csv"

// notMarkets are the codes vacanza/holidays 0.110 gives that are no exchange's MIC: XECB is the MIC of the ECB
// exchange rates, which vacanza uses for the TARGET2 closing days; ENX names Euronext, whose markets XAMS, XATH,
// XBRU, XDUB, XLIS, XMIL, XOSL and XPAR come one by one; XFED (the Federal Reserve's banking days) and XSIF (SIFMA's
// bond market days) are not in ISO 10383.
var notMarkets = []string{"ENX", "XECB", "XFED", "XSIF"}

// tradingCountries are the countries of the ISO 10383 MICs of vacanza/holidays 0.110's markets; the build fails
// when they come out otherwise.
var tradingCountries = []string{
	"AE", "AR", "AT", "AU", "BE", "BR", "CA", "CH", "CN", "CO", "CZ", "DE", "ES", "FR", "GB", "GR", "HK", "HR", "HU",
	"ID", "IE", "IN", "IT", "JP", "KR", "MX", "NL", "NO", "NZ", "PK", "PL", "PT", "QA", "SA", "SE", "SG", "TR", "TW",
	"US", "ZA",
}

// trading is split by country (launchpad docs/platform/gears.md section 3.3): the closed days and half days of
// vacanza/holidays' financial markets, each in the package of the country ISO 10383 gives its MIC.
var trading = build.Recipe{
	Sources: func(time.Time) map[string]string {
		out := maps.Clone(vacanzaURLs)
		out[micList] = "https://www.iso20022.org/sites/default/files/ISO10383_MIC/ISO10383_MIC.csv"
		return out
	},
	Units: prefixed(datapack.CountryUnit, tradingCountries),
	Unit: func(unit string) build.Package {
		cc := strings.TrimPrefix(unit, datapack.CountryUnit)
		return build.Package{
			License: vacanzaLicense, Attribution: vacanzaAttribution, Files: []string{micList, dateutilWheel, holidaysWheel},
			Build: func(sources *os.Root, recorded []datapack.Source) (datapack.Meta, []datapack.Row, error) {
				rows, err := tradingRows(cc, sources, recorded)
				return datapack.Meta{Columns: TradingColumns, Keys: map[string][]string{"market": {"market"}}}, rows, err
			},
		}
	},
}

// micCountries reads the country of each MIC in use (status ACTIVE or UPDATED) from the ISO 10383 list.
func micCountries(sources *os.Root) (map[string]string, error) {
	b, err := sources.ReadFile(micList)
	if err != nil {
		return nil, err
	}
	recs, err := csv.NewReader(bytes.NewReader(b)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", micList, err)
	}
	if len(recs) == 0 {
		return nil, fmt.Errorf("%s is empty", micList)
	}
	col := map[string]int{}
	for i, h := range recs[0] {
		col[h] = i
	}
	mic, country, status := col["MIC"], col["ISO COUNTRY CODE (ISO 3166)"], col["STATUS"]
	out := map[string]string{}
	for _, r := range recs[1:] {
		if r[status] == "ACTIVE" || r[status] == "UPDATED" {
			out[r[mic]] = r[country]
		}
	}
	return out, nil
}

func tradingRows(cc string, sources *os.Root, recorded []datapack.Source) ([]datapack.Row, error) {
	entries, err := runVacanza(sources, recorded, "markets", len(tradingCountries))
	if err != nil {
		return nil, err
	}
	countries, err := micCountries(sources)
	if err != nil {
		return nil, err
	}
	found := map[string]bool{}
	var rows []datapack.Row
	for _, mic := range slices.Sorted(maps.Keys(entries)) {
		if slices.Contains(notMarkets, mic) {
			continue
		}
		c, ok := countries[mic]
		if !ok {
			return nil, fmt.Errorf("vacanza/holidays market %s is not an ISO 10383 MIC in use: add it to notMarkets with the reason", mic)
		}
		found[c] = true
		if c != cc {
			continue
		}
		var market []datapack.Row
		for _, r := range entries[mic].Rows {
			t, err := time.Parse(time.DateOnly, r[0])
			if err != nil {
				return nil, err
			}
			d := datapack.Day(t)
			market = append(market, datapack.Row{From: d, To: d + 1, Values: map[string]string{"market": mic, "name": r[1], "kind": r[2]}})
		}
		e := entries[mic]
		rows = append(rows, covered(market, e.First, e.Last, map[string]string{"market": mic, "name": "", "kind": "covered"})...)
	}
	if got := slices.Sorted(maps.Keys(found)); !slices.Equal(got, tradingCountries) {
		return nil, fmt.Errorf("the markets are in countries %v: update tradingCountries", got)
	}
	return rows, nil
}
