package compare

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Input struct {
	Value  string
	Params map[string]any
	Want   string
}

func root(parts ...string) string { return filepath.Join(append([]string{"..", ".."}, parts...)...) }

func sourceLines(name string) [][]string {
	f, err := os.Open(root("tests", "sources", name))
	if err != nil {
		panic(err)
	}
	defer func() { _ = f.Close() }()
	var out [][]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := sc.Text(); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, strings.Fields(l))
		}
	}
	return out
}

func answer(year int, code string, day int) string { return fmt.Sprintf("%d %s %d", year, code, day) }

func caseInputs(cal string) []Input {
	b, err := os.ReadFile(root("tests", "cases", "to-calendar-date.json"))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []struct {
			Params    map[string]string `json:"params"`
			Value     string            `json:"value"`
			Valid     bool              `json:"valid"`
			Year      int               `json:"year"`
			MonthCode string            `json:"month_code"`
			Day       int               `json:"day"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	var out []Input
	for _, c := range f.Cases {
		if c.Params["calendar"] == cal && c.Valid {
			out = append(out, Input{Value: c.Value, Want: answer(c.Year, c.MonthCode, c.Day)})
		}
	}
	return out
}

func date(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func monthStarts(rows [][3]string) []Input {
	var out []Input
	for i := 0; i+1 < len(rows); i++ {
		start, next := date(rows[i][0]), date(rows[i+1][0])
		last := next.AddDate(0, 0, -1)
		out = append(out,
			Input{Value: rows[i][0], Want: rows[i][1] + " " + rows[i][2] + " 1"},
			Input{Value: last.Format(time.DateOnly), Want: fmt.Sprintf("%s %s %d", rows[i][1], rows[i][2], int(next.Sub(start).Hours()/24))})
	}
	return out
}

func chineseInputs() []Input {
	var rows [][3]string
	for _, r := range sourceLines("hko-lunar-months.txt") {
		rows = append(rows, [3]string{r[0], r[1], r[2]})
	}
	return append(caseInputs("chinese"), monthStarts(rows)...)
}

func dangiInputs() []Input {
	var rows [][3]string
	for _, r := range sourceLines("icu-dangi-months.txt") {
		rows = append(rows, [3]string{r[0], r[1], r[2]})
	}
	return append(caseInputs("dangi"), monthStarts(rows)...)
}

func ummalquraInputs() []Input {
	var rows [][3]string
	for _, r := range sourceLines("ummalqura-months.txt") {
		var m int
		_, _ = fmt.Sscan(r[2], &m)
		rows = append(rows, [3]string{r[0], r[1], fmt.Sprintf("M%02d", m)})
	}
	return append(caseInputs("islamic-umalqura"), monthStarts(rows)...)
}

func persianInputs() []Input {
	out := caseInputs("persian")
	rows := sourceLines("kabise.txt")
	for i, r := range rows {
		year := strings.TrimRight(r[0], "*")
		out = append(out, Input{Value: r[1], Want: year + " M01 1"})
		if i > 0 {
			prev := strings.TrimRight(rows[i-1][0], "*")
			days := 29
			if strings.HasSuffix(rows[i-1][0], "*") {
				days = 30
			}
			out = append(out, Input{Value: date(r[1]).AddDate(0, 0, -1).Format(time.DateOnly), Want: fmt.Sprintf("%s M12 %d", prev, days)})
		}
	}
	return out
}

func solarTermInputs() []Input {
	var out []Input
	for _, r := range sourceLines("hko-solar-terms.txt") {
		var dates []string
		for _, md := range r[1:] {
			dates = append(dates, r[0]+"-"+md)
		}
		out = append(out, Input{Value: r[0], Want: strings.Join(dates, " ")})
	}
	return out
}

func hebrewInputs() []Input {
	out := caseInputs("hebrew")
	for _, r := range sourceLines("hebcal-dates.txt") {
		out = append(out, Input{Value: r[0], Want: r[1] + " " + r[2] + " " + r[3]})
	}
	return out
}
