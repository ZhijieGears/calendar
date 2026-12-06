package anytime

import (
	"time"

	"github.com/ijt/go-anytime"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareRelative

// Run reads English only: ijt/go-anytime v1.9.2 has no other language.
var Run = in.EnglishOnly(func(v string, ref time.Time) (time.Time, error) { return anytime.Parse(v, ref) })
