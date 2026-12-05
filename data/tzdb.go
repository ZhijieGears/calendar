package data

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/calendar/data/tz"
)

// IANA publishes each tzdb release as tzdataYYYYx.tar.gz, the newest also as tzdata-latest.tar.gz; its files
// are in the public domain (the LICENSE file of the release, https://data.iana.org/time-zones/tz-link.html).
var tzdb = build.Recipe{
	License:  "public domain",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		return map[string]string{"tzdata-latest.tar.gz": "https://data.iana.org/time-zones/tzdata-latest.tar.gz"}
	},
	Build: buildTZDB,
}

// TZDBColumns are the columns of the tzdb package: the zone or link name, its TZif data (RFC 8536) and the
// release the data comes from.
var TZDBColumns = []string{"zone", "tzif", "release"}

func buildTZDB(sources *os.Root, recorded []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	if len(recorded) != 1 {
		return datapack.Meta{}, nil, fmt.Errorf("tzdb is built from one tzdata release, the archive records %d", len(recorded))
	}
	b, err := sources.ReadFile(recorded[0].File)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	files, err := untar(b)
	if err != nil {
		return datapack.Meta{}, nil, fmt.Errorf("%s: %w", recorded[0].File, err)
	}
	release := strings.TrimSpace(string(files["version"]))
	if release == "" {
		return datapack.Meta{}, nil, fmt.Errorf("%s has no version file", recorded[0].File)
	}
	db, err := tz.Parse(files)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	names := slices.Concat(db.Zones, keys(db.Links))
	slices.Sort(names)
	rows := make([]datapack.Row, 0, len(names))
	for _, name := range names {
		z, err := db.Compile(name)
		if err != nil {
			return datapack.Meta{}, nil, err
		}
		data, err := z.TZif()
		if err != nil {
			return datapack.Meta{}, nil, fmt.Errorf("%s: %w", name, err)
		}
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
			"zone": name, "tzif": string(data), "release": release,
		}})
	}
	return datapack.Meta{Columns: TZDBColumns, Keys: map[string][]string{"zone": {"zone"}}}, rows, nil
}

func untar(b []byte) (map[string][]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	r := tar.NewReader(z)
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		if files[h.Name], err = io.ReadAll(io.LimitReader(r, 16<<20)); err != nil {
			return nil, err
		}
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func BuildTZDB(dir string) ([]byte, error) {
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
	meta, rows, err := buildTZDB(root, recorded)
	if err != nil {
		return nil, err
	}
	meta.Name, meta.Snapshot = "tzdb", true
	return datapack.Build(meta, rows)
}
