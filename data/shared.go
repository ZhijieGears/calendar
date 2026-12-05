package data

import "sync"

// shared runs a build step once for the units of one build that read it, keyed by the archived sources, and lets
// the result go once all of them have it: a process that builds packages (the tests, bench/footprint) does not keep
// the rows of a whole table, 16 MB for calendar-text (bench/results/2026-12-05-f98aabd).
type shared[T any] struct {
	mu    sync.Mutex
	steps map[string]*sharedStep[T]
}

type sharedStep[T any] struct {
	v    T
	left int
}

func (s *shared[T]) get(key string, readers int, run func() (T, error)) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.steps[key]
	if st == nil {
		v, err := run()
		if err != nil {
			return v, err
		}
		st = &sharedStep[T]{v: v, left: readers}
		if s.steps == nil {
			s.steps = map[string]*sharedStep[T]{}
		}
		s.steps[key] = st
	}
	if st.left--; st.left <= 0 {
		delete(s.steps, key)
	}
	return st.v, nil
}
