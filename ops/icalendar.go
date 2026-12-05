package ops

import (
	"github.com/go-faster/jx"

	"github.com/ZhijieGears/calendar/gen"
)

func raws(objects [][]byte) []jx.Raw {
	out := make([]jx.Raw, len(objects))
	for i, b := range objects {
		out[i] = b
	}
	return out
}

func bytesOf(objects []jx.Raw) [][]byte {
	out := make([][]byte, len(objects))
	for i, r := range objects {
		out[i] = r
	}
	return out
}

func ParseICalendar(v string) gen.JCalResult {
	r := gen.JCalResult{Value: v, Problems: []gen.ValueProblem{}}
	objects, p := icalendar.get().toJSON(v)
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	r.Valid, r.Jcal = true, raws(objects)
	return r
}

func ParseVCard(v string) gen.JCardResult {
	r := gen.JCardResult{Value: v, Problems: []gen.ValueProblem{}}
	objects, p := vcard.get().toJSON(v)
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	r.Valid, r.Jcard = true, raws(objects)
	return r
}

func generate(f *cardFormat, v []jx.Raw) gen.TextResult {
	r := gen.TextResult{Value: v, Problems: []gen.ValueProblem{}}
	text, p := f.toText(bytesOf(v))
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	r.Valid, r.Text = true, gen.NewOptString(text)
	return r
}

func GenerateICalendar(v []jx.Raw) gen.TextResult { return generate(icalendar.get(), v) }

func GenerateVCard(v []jx.Raw) gen.TextResult { return generate(vcard.get(), v) }
