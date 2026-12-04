package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/ZhijieGears/calendar/bench/compare"
)

func main() {
	parts, err := compare.Find(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	names := []string{"baseline"}
	for _, p := range parts {
		for _, c := range p.Candidates {
			if !slices.Contains(names, c.Footprint) {
				names = append(names, c.Footprint)
			}
		}
	}
	for _, n := range names {
		fmt.Println(n)
	}
}
