package data

import (
	"archive/zip"
	"bufio"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

// vacanza/holidays (MIT) writes each country's and market's holidays as Python rules; the build expands them into
// date tables with vacanza/expand.py, which python3 -I reads from its standard input in an empty directory, its
// parameters in the environment, on the archived wheels it unpacks first (holidays 0.110 reads its translations from
// files, not from inside a zip).
//
//go:embed vacanza/expand.py
var expandScript []byte

// maxWheelFile bounds a file unpacked from a wheel; the largest in holidays 0.110 is 233103 B.
const maxWheelFile = 64 << 20

const (
	holidaysWheel = "holidays-0.110-py3-none-any.whl"
	dateutilWheel = "python_dateutil-4.0.0-py3-none-any.whl"
)

// vacanzaURLs pins holidays 0.110 and the python-dateutil 4.0.0 it requires (PyPI, holidays 0.110 Requires-Dist
// python-dateutil<5,>=4).
var vacanzaURLs = map[string]string{
	holidaysWheel: "https://files.pythonhosted.org/packages/b8/14/5e5b204e3533d891cf753bcfa220323e336454cad5d2bf8cfe511ea776ec/holidays-0.110-py3-none-any.whl",
	dateutilWheel: "https://files.pythonhosted.org/packages/2f/a9/52b89563d154433d79b51ed1eb4842bf7334cb2696891a7fe135618853d7/python_dateutil-4.0.0-py3-none-any.whl",
}

const (
	vacanzaLicense     = "MIT"
	vacanzaAttribution = "vacanza/holidays 0.110 (https://github.com/vacanza/holidays), MIT License, Copyright (c) Vacanza Team and individual contributors, dr-prodigy 2017-2023, ryanss 2014-2017"
)

type vacanzaEntry struct {
	Code        string
	First, Last int
	Rows        [][]string
	Skipped     []string
	Weekends    map[string][][2]json.RawMessage
}

// vacanzaYears is the last year expanded: the year the wheels were retrieved + 2, the span the maintainer set for
// countries whose holidays follow rules (launchpad docs/platform/gears.md section 3.3: a build gives the same
// packages from the same archived sources).
func vacanzaYears(recorded []datapack.Source) (int, error) {
	last := ""
	for _, s := range recorded {
		if s.File == holidaysWheel || s.File == dateutilWheel {
			last = max(last, s.Retrieved)
		}
	}
	y, err := strconv.Atoi(strings.SplitN(last, "-", 2)[0])
	if err != nil {
		return 0, fmt.Errorf("the vacanza wheels are not recorded in sources.json")
	}
	return y + 2, nil
}

// runVacanza runs expand.py once in a mode for the readers (units) of a build that share it.
var runVacanza = func() func(*os.Root, []datapack.Source, string, int) (map[string]vacanzaEntry, error) {
	var steps shared[map[string]vacanzaEntry]
	return func(sources *os.Root, recorded []datapack.Source, mode string, readers int) (map[string]vacanzaEntry, error) {
		key := mode + " " + sources.Name()
		for _, r := range recorded {
			key += " " + r.SHA256
		}
		return steps.get(key, readers, func() (map[string]vacanzaEntry, error) {
			last, err := vacanzaYears(recorded)
			if err != nil {
				return nil, err
			}
			return expand(sources, mode, last)
		})
	}
}()

func expand(sources *os.Root, mode string, last int) (map[string]vacanzaEntry, error) {
	tmp, err := os.MkdirTemp("", "calendar-vacanza")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	var paths []string
	for _, w := range []string{holidaysWheel, dateutilWheel} {
		dir := filepath.Join(tmp, strings.TrimSuffix(w, ".whl"))
		if err := unzip(sources, w, dir); err != nil {
			return nil, err
		}
		paths = append(paths, dir)
	}
	run := filepath.Join(tmp, "run")
	if err := os.Mkdir(run, 0o700); err != nil {
		return nil, err
	}
	cmd := exec.Command("python3", "-I", "-")
	cmd.Dir, cmd.Stdin = run, bytes.NewReader(expandScript)
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "EXPAND_MODE=" + mode, "EXPAND_LAST=" + strconv.Itoa(last),
		"EXPAND_PATH=" + strings.Join(paths, string(os.PathListSeparator)),
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("python3 -I expand.py %s: %w: %s", mode, err, stderr.String())
	}
	entries := map[string]vacanzaEntry{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var e vacanzaEntry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("expand.py %s: %w", mode, err)
		}
		entries[e.Code] = e
	}
	return entries, sc.Err()
}

// unzip unpacks an archived wheel into dir, every name kept inside it (os.Root, Go 1.24) and each file at most
// maxWheelFile.
func unzip(sources *os.Root, wheel, dir string) error {
	b, err := sources.ReadFile(wheel)
	if err != nil {
		return err
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		if err := root.MkdirAll(filepath.Dir(f.Name), 0o700); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := root.Create(f.Name)
		if err != nil {
			_ = r.Close()
			return err
		}
		var n int64
		n, err = io.CopyN(w, r, maxWheelFile+1)
		if errors.Is(err, io.EOF) {
			err = nil
		}
		if err == nil && n > maxWheelFile {
			err = fmt.Errorf("%s: %s is over %d bytes", wheel, f.Name, maxWheelFile)
		}
		_ = r.Close()
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}
