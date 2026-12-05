// Command tables turns the published calendar tables into the files under tests/sources and the tables in ops.
//
//	go run ./tables -hko DIR     reads the Hong Kong Observatory conversion tables T1901e.txt to T2100e.txt
//	                            (https://www.hko.gov.hk/en/gts/time/calendar/text/files/T<year>e.txt) and writes
//	                            tests/sources/hko-lunar-months.txt and tests/sources/hko-solar-terms.txt
//	go run ./tables -ummalqura FILE  reads R.H. van Gent's islamcalendar_dat.js
//	                            (https://webspace.science.uu.nl/~gent0113/islam/addfiles/islamcalendar_dat.js)
//	                            and writes tests/sources/ummalqura-months.txt
//	go run ./tables -hebcal DIR  reads Hebcal's holiday lists y1900.json to y2100.json
//	                            (https://www.hebcal.com/hebcal?v=1&cfg=json&year=<year>&maj=on, CC BY 4.0) and writes
//	                            tests/sources/hebcal-dates.txt
//	go run ./tables             writes ops/*_data.go from tests/sources (icu-dangi-months.txt says how it was made)
//	go run ./tables -weekends   writes ops/weekends_data.go from vacanza/holidays 0.110 in data/holidays/sources
//	                            (data.WeekendTable; runs python3 -I like the data build)
//
// Run it from bench/.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/calendar/data"
)

var termNames = []string{
	"Moderate Cold", "Severe Cold", "Spring Commences", "Spring Showers", "Insects Waken", "Vernal Equinox",
	"Bright & Clear", "Corn Rain", "Summer Commences", "Corn Forms", "Corn on Ear", "Summer Solstice",
	"Moderate Heat", "Great Heat", "Autumn Commences", "End of Heat", "White Dew", "Autumnal Equinox",
	"Cold Dew", "Frost", "Winter Commences", "Light Snow", "Heavy Snow", "Winter Solstice",
}

var (
	hkoLine    = regexp.MustCompile(`^(\d{4})/(\d{1,2})/(\d{1,2})\s+(.+?)\s{2,}(?:Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday)\s*(.*?)\s*$`)
	monthStart = regexp.MustCompile(`(?i)^(\d+)(?:st|nd|rd|th) Lunar Month$`)
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func hko(dir string) {
	var months, terms strings.Builder
	defer func() {
		save("hko-lunar-months.txt", months.String())
		save("hko-solar-terms.txt", terms.String())
	}()
	fmt.Fprintln(&months, "# First day of each lunar month, 1901 to 2100: Gregorian date, lunar year, month code.")
	fmt.Fprintln(&months, "# From the Hong Kong Observatory's Gregorian-Lunar Calendar Conversion Tables,")
	fmt.Fprintln(&months, "# https://www.hko.gov.hk/en/gts/time/calendar/text/files/T<year>e.txt")
	fmt.Fprintln(&terms, "# The 24 solar terms of each Gregorian year 1901 to 2100, as MM-DD from 小寒 to 冬至.")
	fmt.Fprintln(&terms, "# From the Hong Kong Observatory's Gregorian-Lunar Calendar Conversion Tables,")
	fmt.Fprintln(&terms, "# https://www.hko.gov.hk/en/gts/time/calendar/text/files/T<year>e.txt")
	lunarYear, last := 1900, 0
	for y := 1901; y <= 2100; y++ {
		b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("T%de.txt", y)))
		if err != nil {
			fail(err)
		}
		var row []string
		for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
			m := hkoLine.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			mo, _ := strconv.Atoi(m[2])
			d, _ := strconv.Atoi(m[3])
			date := fmt.Sprintf("%s-%02d-%02d", m[1], mo, d)
			if mm := monthStart.FindStringSubmatch(m[4]); mm != nil {
				n, _ := strconv.Atoi(mm[1])
				code := fmt.Sprintf("M%02d", n)
				switch {
				case n == 1 && last != 1:
					lunarYear++
				case n == last:
					code += "L"
				}
				last = n
				if lunarYear >= 1901 {
					fmt.Fprintf(&months, "%s %d %s\n", date, lunarYear, code)
				}
			}
			if m[5] != "" {
				if want := termNames[len(row)]; m[5] != want {
					fail(fmt.Errorf("%s: term %q, want %q", date, m[5], want))
				}
				row = append(row, date[5:])
			}
		}
		if len(row) != 24 {
			fail(fmt.Errorf("%d: %d solar terms", y, len(row)))
		}
		fmt.Fprintf(&terms, "%d %s\n", y, strings.Join(row, " "))
	}
}

func ummalqura(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		fail(err)
	}
	s := string(b)
	i := strings.Index(s, "ummalqura_dat")
	j := strings.Index(s[i:], ")")
	nums := regexp.MustCompile(`\d+`).FindAllString(s[i+len("ummalqura_dat"):i+j], -1)
	if len(nums) != 145*12+1 {
		fail(fmt.Errorf("%d month starts, want %d", len(nums), 145*12+1))
	}
	var out strings.Builder
	defer func() { save("ummalqura-months.txt", out.String()) }()
	fmt.Fprintln(&out, "# First day of each month of the Umm al-Qura calendar, 1356 to 1500 AH, and of 1501 AH:")
	fmt.Fprintln(&out, "# Gregorian date, year, month. From R.H. van Gent, The Umm al-Qura Calendar of Saudi Arabia,")
	fmt.Fprintln(&out, "# https://webspace.science.uu.nl/~gent0113/islam/addfiles/islamcalendar_dat.js (Julian day numbers - 2400000)")
	for k, n := range nums {
		v, _ := strconv.Atoi(n)
		t := time.Date(1858, 11, 17, 0, 0, 0, 0, time.UTC).AddDate(0, 0, v-1)
		fmt.Fprintf(&out, "%s %d %d\n", t.Format(time.DateOnly), 1356+k/12, k%12+1)
	}
}

func save(name, body string) {
	if err := os.WriteFile(filepath.Join("..", "tests", "sources", name), []byte(body), 0o644); err != nil {
		fail(err)
	}
}

var hebrewMonthCodes = map[string]string{
	"Tishrei": "M01", "Cheshvan": "M02", "Kislev": "M03", "Tevet": "M04", "Sh'vat": "M05", "Adar I": "M05L",
	"Adar": "M06", "Adar II": "M06", "Nisan": "M07", "Iyyar": "M08", "Sivan": "M09", "Tamuz": "M10", "Av": "M11",
	"Elul": "M12",
}

func hebcal(dir string) {
	seen := map[string]string{}
	for y := 1900; y <= 2100; y++ {
		b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("y%d.json", y)))
		if err != nil {
			fail(err)
		}
		var f struct {
			Items []struct {
				Date  string `json:"date"`
				Hdate string `json:"hdate"`
			} `json:"items"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			fail(err)
		}
		for _, it := range f.Items {
			w := strings.Fields(it.Hdate)
			if len(w) < 3 {
				continue
			}
			code, ok := hebrewMonthCodes[strings.Join(w[1:len(w)-1], " ")]
			if !ok {
				fail(fmt.Errorf("%s: month %q", it.Date, it.Hdate))
			}
			seen[it.Date[:10]] = fmt.Sprintf("%s %s %s", w[len(w)-1], code, w[0])
		}
	}
	dates := make([]string, 0, len(seen))
	for d := range seen {
		dates = append(dates, d)
	}
	slices.Sort(dates)
	var out strings.Builder
	fmt.Fprintln(&out, "# Major Jewish holidays 1900 to 2100: Gregorian date, Hebrew year, month code, day.")
	fmt.Fprintln(&out, "# From Hebcal (https://www.hebcal.com/hebcal?v=1&cfg=json&year=<year>&maj=on), CC BY 4.0.")
	for _, d := range dates {
		fmt.Fprintf(&out, "%s %s\n", d, seen[d])
	}
	save("hebcal-dates.txt", out.String())
}

type record []string

func read(name string) []record {
	f, err := os.Open(filepath.Join("..", "tests", "sources", name))
	if err != nil {
		fail(err)
	}
	defer func() { _ = f.Close() }()
	var out []record
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := sc.Text(); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, strings.Fields(l))
		}
	}
	return out
}

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		fail(err)
	}
	return t
}

func write(name, body string) {
	src := "// Code generated by bench/tables from tests/sources. DO NOT EDIT.\n\npackage ops\n\n" + body
	if err := os.WriteFile(filepath.Join("..", "ops", name), []byte(src), 0o644); err != nil {
		fail(err)
	}
}

func lunarYears(source, name, what string) string {
	months := read(source)
	type year struct {
		start   time.Time
		lengths []int
		leap    int
	}
	var years []*year
	for i, r := range months {
		y, _ := strconv.Atoi(r[1])
		if y > 2100 {
			break
		}
		if y-1901 == len(years) {
			years = append(years, &year{start: day(r[0])})
		}
		cur := years[y-1901]
		if strings.HasSuffix(r[2], "L") {
			cur.leap, _ = strconv.Atoi(r[2][1:3])
		}
		if i+1 < len(months) {
			cur.lengths = append(cur.lengths, int(day(months[i+1][0]).Sub(day(r[0]))/(24*time.Hour)))
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// %s holds the %s years 1901 to 2100: bits 0-12 are the month lengths in order (1: 30 days),\n", name, what)
	b.WriteString("// bits 13-16 the month after which the leap month comes (0: none), bits 17-22 the days from 1 January to\n")
	b.WriteString("// the first day of the year, bits 23-26 the number of months whose length is known.\n")
	fmt.Fprintf(&b, "var %s = [...]uint32{\n", name)
	for i, y := range years {
		var v uint32
		for k, l := range y.lengths {
			if l == 30 {
				v |= 1 << k
			} else if l != 29 {
				fail(fmt.Errorf("%s %d: month of %d days", source, 1901+i, l))
			}
		}
		off := int(y.start.Sub(time.Date(y.start.Year(), 1, 1, 0, 0, 0, 0, time.UTC)) / (24 * time.Hour))
		v |= uint32(y.leap)<<13 | uint32(off)<<17 | uint32(len(y.lengths))<<23
		fmt.Fprintf(&b, "\t%#08x, // %d\n", v, 1901+i)
	}
	b.WriteString("}\n")
	return b.String()
}

func chineseTables() {
	var b strings.Builder
	b.WriteString(lunarYears("hko-lunar-months.txt", "chineseYears", "Chinese lunar"))
	b.WriteString("\n")
	b.WriteString("// solarTermDays holds the day of the month of each solar term, 1901 to 2100, from 小寒 to 冬至.\n")
	b.WriteString("var solarTermDays = [...][24]uint8{\n")
	for _, r := range read("hko-solar-terms.txt") {
		b.WriteString("\t{")
		for k, md := range r[1:] {
			if mo, _ := strconv.Atoi(md[:2]); mo != k/2+1 {
				fail(fmt.Errorf("%s: term %d in month %d", r[0], k, mo))
			}
			if k > 0 {
				b.WriteString(", ")
			}
			b.WriteString(strings.TrimPrefix(md[3:], "0"))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	write("chinese_data.go", b.String())
}

func ummalquraTable() {
	months := read("ummalqura-months.txt")
	var b strings.Builder
	fmt.Fprintf(&b, "const ummalquraStart = %q\n\n", months[0][0])
	b.WriteString("// ummalquraMonths holds the month lengths of the years 1356 to 1500 AH, one string a year and one letter\n")
	b.WriteString("// a month: b 29 days, c 30 days, a 28 days (month 8 of 1364 AH).\n")
	b.WriteString("var ummalquraMonths = [...]string{\n")
	for y := 0; y < 145; y++ {
		var v []byte
		for k := range 12 {
			i := y*12 + k
			n := int(day(months[i+1][0]).Sub(day(months[i][0])) / (24 * time.Hour))
			if n < 28 || n > 30 {
				fail(fmt.Errorf("%s: month of %d days", months[i][0], n))
			}
			v = append(v, byte('a'+n-28))
		}
		fmt.Fprintf(&b, "\t%q, // %d\n", v, 1356+y)
	}
	b.WriteString("}\n")
	write("islamic_data.go", b.String())
}

func persianTable() {
	years := read("kabise.txt")
	var b strings.Builder
	fmt.Fprintf(&b, "const persianStart = %q\n\n", years[0][1])
	b.WriteString("// persianLeap lists the leap years from 1206 AP, one character a year.\n")
	b.WriteString("const persianLeap = \"")
	for i, r := range years {
		y, _ := strconv.Atoi(strings.TrimRight(r[0], "*"))
		if y != 1206+i {
			fail(fmt.Errorf("year %d at line %d", y, i))
		}
		if i+1 < len(years) {
			want := day(r[1]).AddDate(0, 0, 365)
			if strings.HasSuffix(r[0], "*") {
				want = want.AddDate(0, 0, 1)
			}
			if !want.Equal(day(years[i+1][1])) {
				fail(fmt.Errorf("%d: next year starts %s, want %s", y, years[i+1][1], want.Format(time.DateOnly)))
			}
		}
		if strings.HasSuffix(r[0], "*") {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	b.WriteString("\"\n")
	write("persian_data.go", b.String())
}

func main() {
	hkoDir := flag.String("hko", "", "directory of the HKO tables")
	uaq := flag.String("ummalqura", "", "van Gent's islamcalendar_dat.js")
	heb := flag.String("hebcal", "", "directory of Hebcal's holiday lists")
	weekends := flag.Bool("weekends", false, "write ops/weekends_data.go")
	flag.Parse()
	switch {
	case *weekends:
		src, err := data.WeekendTable(filepath.Join("..", "data", "holidays", "sources"))
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(filepath.Join("..", "ops", "weekends_data.go"), []byte(src), 0o644); err != nil {
			fail(err)
		}
	case *hkoDir != "":
		hko(*hkoDir)
	case *uaq != "":
		ummalqura(*uaq)
	case *heb != "":
		hebcal(*heb)
	default:
		chineseTables()
		write("dangi_data.go", lunarYears("icu-dangi-months.txt", "dangiYears", "Korean lunar"))
		ummalquraTable()
		persianTable()
	}
}
