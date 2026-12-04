package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ZhijieGears/calendar/bench/compare"
)

var (
	benchLine = regexp.MustCompile(`^BenchmarkCheck/(\S+)/c(\d+)-\d+\s`)
	memLine   = regexp.MustCompile(`^footprint (\S+) heap_bytes (\d+)$`)
	dateLine  = regexp.MustCompile(`^# commit \S+; (\S+)$`)
	metric    = regexp.MustCompile(`([\d.]+) (ns/value|cpu-ns/value|B/value)`)
)

type key struct {
	part      string
	candidate int
}

type round struct {
	date    string
	samples map[key]map[string][]float64
	heap    map[string]float64
}

type run struct {
	name   string
	rounds []round
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func read(path string) round {
	f, err := os.Open(path)
	if err != nil {
		fail(err)
	}
	defer func() { _ = f.Close() }()
	r := round{samples: map[key]map[string][]float64{}, heap: map[string]float64{}}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if m := benchLine.FindStringSubmatch(line); m != nil {
			c, _ := strconv.Atoi(m[2])
			k := key{m[1], c}
			if r.samples[k] == nil {
				r.samples[k] = map[string][]float64{}
			}
			for _, mm := range metric.FindAllStringSubmatch(line, -1) {
				v, _ := strconv.ParseFloat(mm[1], 64)
				r.samples[k][mm[2]] = append(r.samples[k][mm[2]], v)
			}
		} else if m := memLine.FindStringSubmatch(line); m != nil {
			v, _ := strconv.ParseFloat(m[2], 64)
			r.heap[m[1]] = v
		} else if m := dateLine.FindStringSubmatch(line); m != nil {
			r.date = m[1]
		}
	}
	if err := sc.Err(); err != nil {
		fail(err)
	}
	if r.date == "" {
		fail(fmt.Errorf("%s: no '# commit' line", path))
	}
	return r
}

func median(vs []float64) float64 {
	s := slices.Clone(vs)
	slices.Sort(s)
	return s[len(s)/2]
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: summary results-dir")
		os.Exit(2)
	}
	dirs, err := filepath.Glob(filepath.Join(os.Args[1], "*"))
	if err != nil {
		fail(err)
	}
	var runs []run
	for _, d := range dirs {
		files, _ := filepath.Glob(filepath.Join(d, "round-*.txt"))
		if len(files) == 0 {
			continue
		}
		r := run{name: filepath.Base(d)}
		for _, f := range files {
			r.rounds = append(r.rounds, read(f))
		}
		runs = append(runs, r)
	}
	slices.SortFunc(runs, func(a, b run) int { return strings.Compare(b.rounds[0].date, a.rounds[0].date) })
	fmt.Println("part\tcandidate\tns\tcpu\talloc\tmem\trun")
	for _, p := range compare.Parts {
		for ci, c := range p.Candidates {
			k := key{compare.BenchPart(p.Name), ci}
			i := slices.IndexFunc(runs, func(r run) bool { return r.rounds[0].samples[k] != nil })
			if i < 0 {
				fmt.Printf("%s\t%s\tnot measured\n", p.Name, c.Name)
				continue
			}
			cols := make([][]string, 4)
			for _, r := range runs[i].rounds {
				s := r.samples[k]
				if s == nil {
					fail(fmt.Errorf("run %s: a round lacks %s %s", runs[i].name, p.Name, c.Name))
				}
				base, ok1 := r.heap["baseline"]
				own, ok2 := r.heap[c.Footprint]
				if !ok1 || !ok2 {
					fail(fmt.Errorf("run %s: a round lacks the footprint of %s", runs[i].name, c.Footprint))
				}
				cols[0] = append(cols[0], strconv.FormatFloat(median(s["ns/value"]), 'f', 0, 64))
				cols[1] = append(cols[1], strconv.FormatFloat(median(s["cpu-ns/value"]), 'f', 0, 64))
				cols[2] = append(cols[2], strconv.FormatFloat(median(s["B/value"]), 'f', 0, 64))
				cols[3] = append(cols[3], strconv.FormatFloat(max(0, own-base), 'f', 0, 64))
			}
			row := []string{p.Name, c.Name}
			for _, col := range cols {
				row = append(row, strings.Join(col, ","))
			}
			fmt.Println(strings.Join(append(row, runs[i].name), "\t"))
		}
	}
}
