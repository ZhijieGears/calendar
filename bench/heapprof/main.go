// Go 1.27: package initialisation runs before main, so full sampling is turned on from outside:
// GODEBUG=memprofilerate=1.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

func main() {
	for _, c := range []gen.Calendar{
		gen.CalendarChinese, gen.CalendarHebrew, gen.CalendarIslamicUmalqura,
		gen.CalendarIslamicCivil, gen.CalendarPersian,
	} {
		ops.ToCalendarDate(c, "2026-01-01")
	}
	ops.SolarTerms(2026)
	runtime.GC()
	runtime.GC()
	f, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	err = pprof.Lookup("heap").WriteTo(f, 0)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
