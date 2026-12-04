package compare

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func safe(f func(string) string, v string) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	return f(v)
}

func TestCorrectness(t *testing.T) {
	for _, p := range Parts {
		inputs := p.Inputs()
		for _, c := range p.Candidates {
			var wrong []string
			for _, in := range inputs {
				if got := safe(c.Convert, in.Value); got != in.Want {
					wrong = append(wrong, fmt.Sprintf("%s: %q, want %q", in.Value, got, in.Want))
				}
			}
			t.Logf("CASES\t%s\t%s\t%d/%d\twrong %q", p.Name, c.Name, len(inputs)-len(wrong), len(inputs), first(wrong, 12))
			if c.Name == Own && len(wrong) > 0 {
				t.Errorf("%s: own code is wrong on %d inputs", p.Name, len(wrong))
			}
		}
	}
}

func first(s []string, n int) []string { return s[:min(n, len(s))] }

func cpuTime() time.Duration {
	var u syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func BenchmarkCheck(b *testing.B) {
	var names []string
	for _, n := range strings.Split(os.Getenv("PARTS"), "\n") {
		if n != "" {
			names = append(names, n)
		}
	}
	parts, err := Find(names)
	if err != nil {
		b.Fatal(err)
	}
	for _, p := range parts {
		inputs := p.Inputs()
		values := make([]string, len(inputs))
		for i, in := range inputs {
			values[i] = in.Value
		}
		b.Run(BenchPart(p.Name), func(b *testing.B) { benchPart(b, p, values) })
	}
}

func benchPart(b *testing.B, p Part, values []string) {
	for ci, c := range p.Candidates {
		b.Run(fmt.Sprintf("c%d", ci), func(b *testing.B) {
			var m0, m1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m0)
			cpu0, wall0 := cpuTime(), time.Now()
			n := 0
			for b.Loop() {
				for _, v := range values {
					safe(c.Convert, v)
				}
				n += len(values)
			}
			wall, cpu := time.Since(wall0), cpuTime()-cpu0
			runtime.ReadMemStats(&m1)
			b.ReportMetric(0, "ns/op")
			b.ReportMetric(float64(wall.Nanoseconds())/float64(n), "ns/value")
			b.ReportMetric(float64(cpu.Nanoseconds())/float64(n), "cpu-ns/value")
			b.ReportMetric(float64(m1.TotalAlloc-m0.TotalAlloc)/float64(n), "B/value")
			b.ReportMetric(float64(m1.Mallocs-m0.Mallocs)/float64(n), "allocs/value")
		})
	}
}
