package data

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

var Recipes = map[string]build.Recipe{
	"tzdb":          tzdb,
	"calendar-text": calendarText,
	"holidays":      holidays,
	"trading":       trading,
}

// Packs builds the packages of a table from its archived sources: the table's package, or one per unit of a
// split table, by package name (launchpad docs/platform/gears.md section 3.3).
func Packs(table, dir string) (map[string][]byte, error) {
	r, ok := Recipes[table]
	if !ok {
		return nil, fmt.Errorf("no recipe for %s", table)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	j, err := root.ReadFile("sources.json")
	if err != nil {
		return nil, err
	}
	var recorded []datapack.Source
	if err := json.Unmarshal(j, &recorded); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(dir, "sources.json"), err)
	}
	specs := map[string]build.Package{table: {Build: r.Build}}
	if len(r.Units) > 0 {
		specs = map[string]build.Package{}
		for _, u := range r.Units {
			specs[table+"-"+u] = r.Unit(u)
		}
	}
	out := map[string][]byte{}
	for name, p := range specs {
		meta, rows, err := p.Build(root, recorded)
		if err != nil {
			return nil, err
		}
		meta.Name, meta.Snapshot = name, r.Snapshot
		if out[name], err = datapack.Build(meta, rows); err != nil {
			return nil, err
		}
	}
	return out, nil
}
