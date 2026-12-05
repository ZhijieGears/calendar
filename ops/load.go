package ops

import "sync"

// once builds a value on its first use: nothing is built at package init (launchpad docs/platform/performance.md
// section 2), and a unit's loader calls get to build it at start-up.
type once[T any] struct {
	build func() T
	done  sync.Once
	v     T
}

func (o *once[T]) get() T {
	o.done.Do(func() { o.v = o.build() })
	return o.v
}
