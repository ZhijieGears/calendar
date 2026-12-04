package tz

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func readTar(t *testing.T, path string) map[string][]byte {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	r := tar.NewReader(z)
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return files
		}
		if err != nil {
			t.Fatal(err)
		}
		if files[h.Name], err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
	}
}

// goZoneinfo is the zoneinfo.zip of the Go toolchain, built from the tzdb release that lib/time/update.bash
// names (https://go.googlesource.com/go/+/refs/heads/master/lib/time/update.bash).
func goZoneinfo(t *testing.T) (string, *zip.Reader) {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(strings.TrimSpace(string(out)), "lib", "time")
	script, err := os.ReadFile(filepath.Join(dir, "update.bash"))
	if err != nil {
		t.Fatal(err)
	}
	version := ""
	for _, line := range strings.Split(string(script), "\n") {
		if v, ok := strings.CutPrefix(line, "DATA="); ok {
			version = v
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "zoneinfo.zip"))
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	return version, z
}

func TestSameAsGoZoneinfo(t *testing.T) {
	version, z := goZoneinfo(t)
	src := filepath.Join("..", "..", "tests", "data", "tz", "tzdata"+version+".tar.gz")
	if _, err := os.Stat(src); err != nil {
		t.Fatalf("the Go toolchain carries tzdata %s; put the release at %s: %v", version, src, err)
	}
	db, err := Parse(readTar(t, src))
	if err != nil {
		t.Fatal(err)
	}
	var goNames []string
	for _, f := range z.File {
		goNames = append(goNames, f.Name)
	}
	ours := slices.Concat(db.Zones, keys(db.Links))
	slices.Sort(goNames)
	slices.Sort(ours)
	if !slices.Equal(goNames, ours) {
		t.Errorf("zone names differ: only Go %v, only ours %v", minus(goNames, ours), minus(ours, goNames))
	}
	lo := time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC)
	hi := time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC)
	bad := 0
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		want, err := time.LoadLocationFromTZData(f.Name, data)
		if err != nil {
			t.Fatal(err)
		}
		zone, err := db.Compile(f.Name)
		if err != nil {
			t.Errorf("%s: %v", f.Name, err)
			continue
		}
		tzif, err := zone.TZif()
		if err != nil {
			t.Errorf("%s: %v", f.Name, err)
			continue
		}
		got, err := time.LoadLocationFromTZData(f.Name, tzif)
		if err != nil {
			t.Errorf("%s: %v", f.Name, err)
			continue
		}
		var at []time.Time
		for _, loc := range []*time.Location{want, got} {
			for x := lo; x.Before(hi); {
				at = append(at, x, x.Add(-time.Second))
				_, end := x.In(loc).ZoneBounds()
				if end.IsZero() || !end.After(x) {
					break
				}
				x = end
			}
		}
		for _, x := range at {
			wn, wo := x.In(want).Zone()
			gn, gofs := x.In(got).Zone()
			if wn != gn || wo != gofs || x.In(want).IsDST() != x.In(got).IsDST() {
				if bad < 40 {
					t.Errorf("%s at %s: Go %s %d dst=%v, ours %s %d dst=%v", f.Name, x.UTC().Format(time.RFC3339), wn, wo, x.In(want).IsDST(), gn, gofs, x.In(got).IsDST())
				}
				bad++
				break
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d zones differ", bad)
	}
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func minus(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}
