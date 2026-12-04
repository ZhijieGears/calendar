package ops

import (
	"regexp"
	"strings"
	"sync"
)

type lazyRegexp struct {
	expr  string
	needs []string
	once  sync.Once
	re    *regexp.Regexp
}

func lazy(expr string, needs ...string) *lazyRegexp { return &lazyRegexp{expr: expr, needs: needs} }

func (l *lazyRegexp) get() *regexp.Regexp {
	l.once.Do(func() { l.re = regexp.MustCompile(l.expr) })
	return l.re
}

func (l *lazyRegexp) possible(s string) bool {
	if len(l.needs) == 0 {
		return true
	}
	for _, n := range l.needs {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

func (l *lazyRegexp) FindStringSubmatch(s string) []string {
	if !l.possible(s) {
		return nil
	}
	return l.get().FindStringSubmatch(s)
}

func (l *lazyRegexp) MatchString(s string) bool { return l.possible(s) && l.get().MatchString(s) }
