package goical

import (
	"bytes"
	"errors"
	"io"
	"strings"

	"github.com/emersion/go-ical"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func Prepare(k map[string]any) any { return in.Value(k) }

func Run(v any) any {
	text, _ := v.(string)
	dec := ical.NewDecoder(strings.NewReader(text))
	var out bytes.Buffer
	for {
		cal, err := dec.Decode()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "error"
		}
		if err := ical.NewEncoder(&out).Encode(cal); err != nil {
			return "error"
		}
	}
	return in.NormalText(out.String())
}
