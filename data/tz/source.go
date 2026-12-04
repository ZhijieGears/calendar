// Package tz compiles the IANA time zone database (https://www.iana.org/time-zones) from its source
// files into TZif data (RFC 8536), as zic does (https://data.iana.org/time-zones/tz-link.html, zic.8).
package tz

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// Files are the data files that "make posix_only" reads (the Makefile of the tzdata release: TDATA is
// PRIMARY_YDATA, etcetera, factory and backward), followed by backzone; zone.tab selects the backzone
// zones as PACKRATDATA=backzone PACKRATLIST=zone.tab does, the settings Go uses
// (https://go.googlesource.com/go/+/refs/heads/master/lib/time/update.bash).
var Files = []string{
	"africa", "antarctica", "asia", "australasia", "europe", "northamerica", "southamerica",
	"etcetera", "factory", "backward", "backzone",
}

type rule struct {
	from, to int
	month    int
	day      daySpec
	at       int
	atStd    bool
	atUT     bool
	save     int
	isDST    bool
	letters  string
}

type daySpec struct {
	kind    byte
	day     int
	weekday int
}

type zoneLine struct {
	stdoff    int
	ruleName  string
	save      int
	saveIsDST bool
	format    string
	hasUntil  bool
	untilYear int
	until     rule
}

type zone struct {
	name  string
	lines []zoneLine
}

type Database struct {
	Zones []string
	zones map[string]*zone
	rules map[string][]rule
	Links map[string]string
	// linkTarget keeps every Link line read, also those a later Zone or Link replaced, as the linktarget
	// array of ziguard.awk does; its cut_link_chains_short follows them, so that Africa/Asmera, which
	// backward links to Africa/Nairobi as Africa/Asmara, stays on Africa/Nairobi when backzone makes
	// Africa/Asmara a zone (ziguard.awk of tzdata 2026c, https://data.iana.org/time-zones/releases/tzdata2026c.tar.gz).
	linkTarget map[string]string
}

const maxYear = 1 << 30

// Parse reads the files in the order of Files. The packrat selection follows ziguard.awk of the release
// for DATAFORM=main: a "#PACKRATLIST zone.tab" prefix in backzone is removed; a backzone Zone not listed
// in the third column of zone.tab, and the non-Rule lines after it up to the next Zone, are left out; a
// later Zone or Link of a name replaces an earlier Link of it (ziguard.awk of tzdata 2026c, https://data.iana.org/time-zones/releases/tzdata2026c.tar.gz).
func Parse(files map[string][]byte) (*Database, error) {
	listed := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(files["zone.tab"]))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) >= 3 && !strings.HasPrefix(f[0], "#") {
			listed[f[2]] = true
		}
	}
	db := &Database{zones: map[string]*zone{}, rules: map[string][]rule{}, Links: map[string]string{}, linkTarget: map[string]string{}}
	for _, file := range Files {
		b, ok := files[file]
		if !ok {
			return nil, fmt.Errorf("tzdata: no file %s", file)
		}
		if err := db.parseFile(file, b, file == "backzone", listed); err != nil {
			return nil, err
		}
	}
	for name, target := range db.Links {
		for seen := map[string]bool{name: true}; db.linkTarget[target] != "" && !seen[target]; {
			seen[target] = true
			target = db.linkTarget[target]
		}
		if _, ok := db.zones[target]; !ok {
			return nil, fmt.Errorf("tzdata: link %s leads to %s, which is no zone", name, target)
		}
		db.Links[name] = target
	}
	for _, z := range db.zones {
		for _, l := range z.lines {
			if _, ok := db.rules[l.ruleName]; l.ruleName != "" && !ok {
				return nil, fmt.Errorf("tzdata: zone %s uses rules %s, which are not defined", z.name, l.ruleName)
			}
		}
	}
	return db, nil
}

func (db *Database) parseFile(file string, b []byte, packrat bool, listed map[string]bool) error {
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var cur *zone
	ignored := false
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if packrat {
			line, _ = strings.CutPrefix(line, "#PACKRATLIST zone.tab ")
		}
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		where := fmt.Sprintf("%s:%d", file, n)
		continuation := line[0] == ' ' || line[0] == '\t'
		if !continuation && f[0] == "Zone" && packrat {
			ignored = len(f) > 1 && !listed[f[1]]
		}
		if ignored && (continuation || f[0] != "Rule") {
			continue
		}
		var err error
		switch {
		case continuation:
			if cur == nil {
				return fmt.Errorf("%s: continuation line without a zone", where)
			}
			err = cur.addLine(f)
		case f[0] == "Rule":
			cur = nil
			err = db.addRule(f)
		case f[0] == "Zone":
			if len(f) < 5 {
				return fmt.Errorf("%s: short Zone line", where)
			}
			if _, dup := db.zones[f[1]]; dup {
				return fmt.Errorf("%s: zone %s defined twice", where, f[1])
			}
			delete(db.Links, f[1])
			cur = &zone{name: f[1]}
			db.zones[f[1]] = cur
			db.Zones = append(db.Zones, f[1])
			err = cur.addLine(f[2:])
		case f[0] == "Link":
			cur = nil
			if len(f) != 3 {
				return fmt.Errorf("%s: Link needs a target and a name", where)
			}
			if _, ok := db.zones[f[2]]; ok {
				return fmt.Errorf("%s: link %s is also a zone", where, f[2])
			}
			db.Links[f[2]] = f[1]
			db.linkTarget[f[2]] = f[1]
		default:
			return fmt.Errorf("%s: unknown line %q", where, f[0])
		}
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		if cur != nil && !cur.lines[len(cur.lines)-1].hasUntil {
			cur = nil
		}
	}
	return sc.Err()
}

func (z *zone) addLine(f []string) error {
	if len(f) < 3 {
		return fmt.Errorf("zone %s: short line", z.name)
	}
	stdoff, err := parseHMS(f[0])
	if err != nil {
		return err
	}
	l := zoneLine{stdoff: stdoff, format: f[2]}
	switch {
	case f[1] == "-":
	case f[1][0] == '-' || f[1][0] >= '0' && f[1][0] <= '9':
		if l.save, l.saveIsDST, err = parseSave(f[1]); err != nil {
			return err
		}
	default:
		l.ruleName = f[1]
	}
	if len(f) > 3 {
		l.hasUntil = true
		if l.untilYear, err = parseYear(f[3], 0); err != nil {
			return err
		}
		l.until = rule{month: 1, day: daySpec{kind: '=', day: 1}}
		if len(f) > 4 {
			if l.until.month, err = parseMonth(f[4]); err != nil {
				return err
			}
		}
		if len(f) > 5 {
			if l.until.day, err = parseDay(f[5]); err != nil {
				return err
			}
		}
		if len(f) > 6 {
			if l.until.at, l.until.atStd, l.until.atUT, err = parseAt(f[6]); err != nil {
				return err
			}
		}
	}
	z.lines = append(z.lines, l)
	return nil
}

func (db *Database) addRule(f []string) error {
	if len(f) != 10 {
		return fmt.Errorf("rule line has %d fields, want 10", len(f))
	}
	from, err := parseYear(f[2], 0)
	if err != nil {
		return err
	}
	r := rule{from: from}
	switch {
	case strings.HasPrefix("only", f[3]) && f[3] != "":
		r.to = from
	default:
		if r.to, err = parseYear(f[3], maxYear); err != nil {
			return err
		}
	}
	if f[4] != "-" {
		return fmt.Errorf("rule type %q is obsolete", f[4])
	}
	if r.month, err = parseMonth(f[5]); err != nil {
		return err
	}
	if r.day, err = parseDay(f[6]); err != nil {
		return err
	}
	if r.at, r.atStd, r.atUT, err = parseAt(f[7]); err != nil {
		return err
	}
	if r.save, r.isDST, err = parseSave(f[8]); err != nil {
		return err
	}
	if f[9] != "-" {
		r.letters = f[9]
	}
	db.rules[f[1]] = append(db.rules[f[1]], r)
	return nil
}

func parseYear(s string, max int) (int, error) {
	switch {
	case s != "" && strings.HasPrefix("maximum", s) && max != 0:
		return max, nil
	case s != "" && strings.HasPrefix("minimum", s):
		return -maxYear, nil
	}
	var y int
	if _, err := fmt.Sscanf(s, "%d", &y); err != nil || fmt.Sprint(y) != s {
		return 0, fmt.Errorf("bad year %q", s)
	}
	return y, nil
}

var months = []string{"january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december"}

var weekdays = []string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}

func lookupWord(s string, words []string) (int, bool) {
	s = strings.ToLower(s)
	for i, w := range words {
		if s != "" && strings.HasPrefix(w, s) {
			return i, true
		}
	}
	return 0, false
}

func parseMonth(s string) (int, error) {
	if m, ok := lookupWord(s, months); ok {
		return m + 1, nil
	}
	return 0, fmt.Errorf("bad month %q", s)
}

func parseDay(s string) (daySpec, error) {
	if rest, ok := strings.CutPrefix(s, "last"); ok {
		if wd, ok := lookupWord(rest, weekdays); ok {
			return daySpec{kind: 'l', weekday: wd}, nil
		}
		return daySpec{}, fmt.Errorf("bad day %q", s)
	}
	for _, op := range []string{">=", "<="} {
		if w, d, ok := strings.Cut(s, op); ok {
			wd, ok := lookupWord(w, weekdays)
			var n int
			if _, err := fmt.Sscanf(d, "%d", &n); err != nil || !ok {
				return daySpec{}, fmt.Errorf("bad day %q", s)
			}
			return daySpec{kind: op[0], day: n, weekday: wd}, nil
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 31 {
		return daySpec{}, fmt.Errorf("bad day %q", s)
	}
	return daySpec{kind: '=', day: n}, nil
}

// parseHMS reads [-]h[:mm[:ss]], the form of STDOFF, AT and SAVE in zic.8 (zic.c of tzcode 2026c, https://data.iana.org/time-zones/releases/tzcode2026c.tar.gz).
func parseHMS(s string) (int, error) {
	sign := 1
	if rest, ok := strings.CutPrefix(s, "-"); ok {
		sign, s = -1, rest
	}
	if s == "" {
		return 0, fmt.Errorf("bad time %q", s)
	}
	total := 0
	parts := strings.Split(s, ":")
	if len(parts) > 3 {
		return 0, fmt.Errorf("bad time %q", s)
	}
	for i, p := range parts {
		var n int
		if _, err := fmt.Sscanf(p, "%d", &n); err != nil || n < 0 || i > 0 && (len(p) != 2 || n > 59) {
			return 0, fmt.Errorf("bad time %q", s)
		}
		total = total*60 + n
	}
	for range 3 - len(parts) {
		total *= 60
	}
	return sign * total, nil
}

func parseAt(s string) (at int, std, ut bool, err error) {
	switch s[len(s)-1] {
	case 'w':
		s = s[:len(s)-1]
	case 's':
		s, std = s[:len(s)-1], true
	case 'u', 'g', 'z':
		s, std, ut = s[:len(s)-1], true, true
	}
	at, err = parseHMS(s)
	return at, std, ut, err
}

func parseSave(s string) (int, bool, error) {
	explicit, isDST := false, false
	switch s[len(s)-1] {
	case 's':
		s, explicit = s[:len(s)-1], true
	case 'd':
		s, explicit, isDST = s[:len(s)-1], true, true
	}
	save, err := parseHMS(s)
	if !explicit {
		isDST = save != 0
	}
	return save, isDST, err
}
