package govcard

import (
	"bytes"
	"errors"
	"io"
	"strings"

	"github.com/emersion/go-vcard"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func Prepare(k map[string]any) any { return in.Value(k) }

func Run(v any) any {
	text, _ := v.(string)
	dec := vcard.NewDecoder(strings.NewReader(text))
	var out bytes.Buffer
	for {
		card, err := dec.Decode()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "error"
		}
		if err := vcard.NewEncoder(&out).Encode(card); err != nil {
			return "error"
		}
	}
	return in.NormalText(out.String())
}
