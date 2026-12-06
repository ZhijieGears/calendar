// Command make writes the vectors the tests compare the Gear's own code with: tests/sources/rrule-go-random.txt,
// random recurrences expanded by teambition/rrule-go v1.8.2 (the reference of the part 重复规则展开). It is run as
// go run ./tests/make <dir> and writes <dir>/sources; gear_test.go checks that the committed files are what it
// writes.
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

// rules is how many recurrences are written: 3000 take about 13 s, nearly all of it rrule-go expanding rules
// without occurrences up to year 9999.
const rules = 3000

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tests/make <dir>")
		os.Exit(2)
	}
	if err := write(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write(dir string) error {
	var b strings.Builder
	b.WriteString("# Random recurrences (a floating DTSTART and an RRULE with COUNT) expanded by teambition/rrule-go v1.8.2\n")
	b.WriteString("# (https://github.com/teambition/rrule-go/tree/v1.8.2), DTSTART counted in COUNT as RFC 5545 section 3.8.5.3\n")
	b.WriteString("# says, occurrences less than 290 years after DTSTART: DTSTART, RRULE, then the occurrences. Written by tests/make.\n")
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // G404: a fixed seed, so that the vectors written are the same each run
	for range rules {
		start, rule := randomRule(r)
		occ, err := viaRRuleGo(start, rule)
		if err != nil {
			return fmt.Errorf("%s %s: rrule-go: %w", start, rule, err)
		}
		fmt.Fprintf(&b, "%s %s %s\n", start, rule, strings.Join(occ, " "))
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.MkdirAll("sources", 0o750); err != nil {
		return err
	}
	return root.WriteFile(filepath.Join("sources", "rrule-go-random.txt"), []byte(b.String()), 0o600)
}

// randomRule gives a floating DTSTART and an RRULE that RFC 5545 section 3.3.10 allows, with COUNT so that every
// rule ends. It leaves out what teambition/rrule-go v1.8.2 (a port of python-dateutil) reads otherwise than RFC
// 5545: a BYDAY with both plain and numbered days (it keeps only days that are both), a sub-daily INTERVAL other
// than 1 (it loops for ever when BYHOUR is out of reach), BYSETPOS with DAILY or a shorter FREQ (it loops until
// year 9999 when the position is out of reach), BYSETPOS with WEEKLY from a DTSTART that is not the week's first
// day (it counts the positions of the first week from DTSTART, RFC 5545 in the whole week), negative BYWEEKNO (it
// does not count week 1 of the next year by its negative number), BYWEEKNO=53 (it counts the weeks of the year
// before from the wrong year's length, so 2027-01-01 is in week 53 of 2026 with WKST=SU), repeated values (it counts each in COUNT), a numbered BYDAY past the fifth
// with YEARLY and BYMONTH (its index goes out of range), and occurrences 290 years or more after DTSTART (it
// stops at DTSTART + 2^63 - 1 ns).
func randomRule(r *rand.Rand) (start, rule string) {
	t := time.Date(1990+r.IntN(40), time.Month(1+r.IntN(12)), 1+r.IntN(28), r.IntN(24), r.IntN(4)*15, 0, 0, time.UTC)
	freqs := []string{"YEARLY", "MONTHLY", "WEEKLY", "DAILY", "HOURLY", "MINUTELY"}
	f := freqs[r.IntN(len(freqs))]
	parts := []string{"FREQ=" + f, fmt.Sprintf("COUNT=%d", 1+r.IntN(30))}
	subDaily := f == "HOURLY" || f == "MINUTELY"
	if !subDaily && r.IntN(2) == 0 {
		parts = append(parts, fmt.Sprintf("INTERVAL=%d", 2+r.IntN(3)))
	}
	ints := func(n, lo, hi int, signed bool) string {
		var s []string
		for range 1 + r.IntN(n) {
			v := lo + r.IntN(hi-lo+1)
			if signed && r.IntN(3) == 0 {
				v = -v
			}
			if !slices.Contains(s, fmt.Sprint(v)) {
				s = append(s, fmt.Sprint(v))
			}
		}
		return strings.Join(s, ",")
	}
	days := []string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}
	weekNo := f == "YEARLY" && r.IntN(5) == 0
	if weekNo {
		parts = append(parts, "BYWEEKNO="+ints(3, 1, 52, false))
	}
	byMonth := r.IntN(3) == 0
	if byMonth {
		parts = append(parts, "BYMONTH="+ints(3, 1, 12, false))
	}
	if f != "WEEKLY" && r.IntN(3) == 0 {
		parts = append(parts, "BYMONTHDAY="+ints(3, 1, 31, true))
	}
	if f == "YEARLY" && r.IntN(4) == 0 {
		parts = append(parts, "BYYEARDAY="+ints(3, 1, 366, true))
	}
	if r.IntN(2) == 0 {
		var s []string
		numbered := (f == "YEARLY" && !weekNo || f == "MONTHLY") && r.IntN(2) == 0
		for range 1 + r.IntN(3) {
			d := days[r.IntN(7)]
			if numbered {
				n := 1 + r.IntN(5)
				if f == "YEARLY" && !byMonth && r.IntN(2) == 0 {
					n = 1 + r.IntN(53)
				}
				if r.IntN(3) == 0 {
					n = -n
				}
				d = fmt.Sprint(n) + d
			}
			if !slices.Contains(s, d) {
				s = append(s, d)
			}
		}
		parts = append(parts, "BYDAY="+strings.Join(s, ","))
	}
	if r.IntN(4) == 0 {
		parts = append(parts, "BYHOUR="+ints(3, 0, 23, false))
	}
	if r.IntN(4) == 0 {
		parts = append(parts, "BYMINUTE="+ints(3, 0, 59, false))
	}
	setPos := (f == "YEARLY" || f == "MONTHLY" || f == "WEEKLY") && strings.Contains(strings.Join(parts, ";"), "BY") && r.IntN(4) == 0
	if setPos {
		parts = append(parts, "BYSETPOS="+ints(2, 1, 10, true))
	}
	wkst := 0
	if r.IntN(3) == 0 {
		wkst = r.IntN(7)
		parts = append(parts, "WKST="+days[wkst])
	}
	if f == "WEEKLY" && setPos {
		// rrule-go v1.8.2 starts its first weekly period at DTSTART, not at the start of its week.
		t = t.AddDate(0, 0, -((int(t.Weekday()) + 6 - wkst) % 7))
	}
	r.Shuffle(len(parts), func(i, j int) { parts[i], parts[j] = parts[j], parts[i] })
	return t.Format("20060102T150405"), strings.Join(parts, ";")
}

// viaRRuleGo expands a rule with rrule-go, DTSTART always first and counted in COUNT (RFC 5545 section 3.8.5.3).
func viaRRuleGo(start, rule string) ([]string, error) {
	dt, err := time.ParseInLocation("20060102T150405", start, time.UTC)
	if err != nil {
		return nil, err
	}
	opt, err := rrule.StrToROptionInLocation(rule, time.UTC)
	if err != nil {
		return nil, err
	}
	opt.Dtstart = dt
	r, err := rrule.NewRRule(*opt)
	if err != nil {
		return nil, err
	}
	out := []string{dt.Format("2006-01-02T15:04:05")}
	if !r.After(dt, true).Equal(dt) {
		if opt.Count == 1 {
			return out, nil
		}
		opt.Count--
		if r, err = rrule.NewRRule(*opt); err != nil {
			return nil, err
		}
	}
	for _, t := range r.All() {
		out = append(out, t.Format("2006-01-02T15:04:05"))
	}
	out = horizon(start, out)
	slices.Sort(out)
	return slices.Compact(out), nil
}

// horizon keeps the occurrences less than 290 years after DTSTART, the span rrule-go v1.8.2 expands.
func horizon(start string, occ []string) []string {
	end := fmt.Sprintf("%04d", atoiPrefix(start)+290)
	i, _ := slices.BinarySearch(occ, end)
	return occ[:i]
}

func atoiPrefix(s string) int {
	n := 0
	for _, c := range s[:4] {
		n = n*10 + int(c-'0')
	}
	return n
}
