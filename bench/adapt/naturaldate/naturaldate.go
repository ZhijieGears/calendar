package naturaldate

import (
	"time"

	"github.com/tj/go-naturaldate"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareRelative

// Run reads English only: tj/go-naturaldate v1.3.0 has no other language.
var Run = in.EnglishOnly(func(v string, ref time.Time) (time.Time, error) { return naturaldate.Parse(v, ref) })
