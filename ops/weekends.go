package ops

import (
	"slices"
	"strconv"
	"strings"
)

type weekendPeriod struct{ from, mask int }

const saturdaySunday = 1<<6 | 1

// weekendOf gives the weekend of a country (ISO 3166-1) or subdivision (ISO 3166-2) over the years from
// weekendTable (data.WeekendTable): saturday and sunday when it has no line.
func weekendOf(key string) []weekendPeriod {
	i := strings.Index(weekendTable, "\n"+key+" ")
	if i < 0 {
		return []weekendPeriod{{minDay, saturdaySunday}}
	}
	line := weekendTable[i+len(key)+2:]
	line = line[:strings.IndexByte(line, '\n')]
	var out []weekendPeriod
	for _, f := range strings.Fields(line) {
		day, mask, _ := strings.Cut(f, ":")
		d, err1 := strconv.Atoi(day)
		m, err2 := strconv.Atoi(mask)
		if err1 != nil || err2 != nil {
			panic("weekendTable: " + line)
		}
		out = append(out, weekendPeriod{d, m})
	}
	return out
}

// weekendSubdivisions are the subdivisions (ISO 3166-2) of a country with a weekend of their own in weekendTable.
func weekendSubdivisions(country string) []string {
	var out []string
	for rest := weekendTable; ; {
		i := strings.Index(rest, "\n"+country+"-")
		if i < 0 {
			return out
		}
		rest = rest[i+1:]
		out = append(out, rest[:strings.IndexByte(rest, ' ')])
	}
}

// withWeekend sets the weekend of the last period as d's weekend and turns the earlier periods, in the years d
// covers, into days off (weekend then, not now, and no make-up working day) and working days (weekend now, not then,
// and no day off), as vacanza/holidays 0.110 is_weekend gives each day (data.WeekendTable).
func (d *DaysOff) withWeekend(periods []weekendPeriod) {
	now := periods[len(periods)-1].mask
	d.weekend = now
	for i, p := range periods[:len(periods)-1] {
		from := p.from
		if i == 0 {
			from = d.first
		}
		for day := max(from, d.first); day <= min(periods[i+1].from-1, d.last); day++ {
			bit := 1 << weekday(day)
			_, on := slices.BinarySearch(d.on, day)
			_, off := slices.BinarySearch(d.off, day)
			switch {
			case p.mask&bit != 0 && now&bit == 0 && !on:
				d.weekendOff = append(d.weekendOff, day)
			case p.mask&bit == 0 && now&bit != 0 && !off:
				d.weekendOn = append(d.weekendOn, day)
			}
		}
	}
}
