package tz

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// TZif writes the zone as version 2 TZif data (RFC 8536): an empty version 1 block that holds only the
// first type, then the 64-bit block and the footer. Type 0 is the type before the first transition
// (section 3.2).
func (z *Zone) TZif() ([]byte, error) {
	types := []Type{z.First}
	index := map[Type]int{z.First: 0}
	idx := make([]byte, len(z.Transitions))
	for i, t := range z.Transitions {
		n, ok := index[t.Type]
		if !ok {
			n = len(types)
			index[t.Type] = n
			types = append(types, t.Type)
		}
		if n > 255 {
			return nil, fmt.Errorf("more than 256 local time types")
		}
		idx[i] = byte(n)

	}
	var chars []byte
	abbrAt := map[string]int{}
	for _, t := range types {
		if _, ok := abbrAt[t.Abbr]; !ok {
			abbrAt[t.Abbr] = len(chars)
			chars = append(append(chars, t.Abbr...), 0)
		}
	}
	var b bytes.Buffer
	header := func(counts ...int) error {
		b.WriteString("TZif2")
		b.Write(make([]byte, 15))
		for _, n := range append([]int{0, 0, 0}, counts...) {
			if n < 0 || n > math.MaxUint32 {
				return fmt.Errorf("count %d does not fit TZif", n)
			}
			_ = binary.Write(&b, binary.BigEndian, uint32(n))
		}
		return nil
	}
	ttinfo := func(t Type, abbr int) error {
		if t.Offset < math.MinInt32 || t.Offset > math.MaxInt32 || abbr < 0 || abbr > 255 {
			return fmt.Errorf("type %v does not fit TZif", t)
		}
		_ = binary.Write(&b, binary.BigEndian, int32(t.Offset))
		dst := byte(0)
		if t.IsDST {
			dst = 1
		}
		b.WriteByte(dst)
		b.WriteByte(byte(abbr))
		return nil
	}
	if err := header(0, 1, len(z.First.Abbr)+1); err != nil {
		return nil, err
	}
	if err := ttinfo(z.First, 0); err != nil {
		return nil, err
	}
	b.WriteString(z.First.Abbr)
	b.WriteByte(0)
	if err := header(len(z.Transitions), len(types), len(chars)); err != nil {
		return nil, err
	}
	for _, t := range z.Transitions {
		_ = binary.Write(&b, binary.BigEndian, t.At)
	}
	b.Write(idx)
	for _, t := range types {
		if err := ttinfo(t, abbrAt[t.Abbr]); err != nil {
			return nil, err
		}
	}
	b.Write(chars)
	b.WriteString("\n" + z.Footer + "\n")
	return b.Bytes(), nil
}
