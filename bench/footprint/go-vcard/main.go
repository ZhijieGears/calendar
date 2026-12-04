package main

import (
	"bytes"
	"strings"

	"github.com/emersion/go-vcard"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		card, err := vcard.NewDecoder(strings.NewReader("BEGIN:VCARD\r\nVERSION:4.0\r\nFN:A\r\nBDAY:" + strings.ReplaceAll(v, "-", "") + "\r\nEND:VCARD\r\n")).Decode()
		if err == nil {
			var b bytes.Buffer
			_ = vcard.NewEncoder(&b).Encode(card)
		}
	})
}
