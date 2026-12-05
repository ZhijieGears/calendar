package tzpack

import (
	"os"
	"path/filepath"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/calendar/data"
	"github.com/ZhijieGears/calendar/ops"
)

func Open(root string) *ops.TimeZones {
	b, err := data.BuildTZDB(filepath.Join(root, "tests", "data", "tz"))
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "tzpack")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tzdb.gpk"), b, 0o600); err != nil {
		panic(err)
	}
	p, err := datapack.Open(dir, "tzdb.gpk")
	if err != nil {
		panic(err)
	}
	_ = os.RemoveAll(dir)
	return ops.NewTimeZones(p)
}
