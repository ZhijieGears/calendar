package ops

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

type jsonMember struct {
	key   string
	value any
}

// RFC 8259 section 4 leaves the order of object members open; jsonObject keeps it, as parameters and rule parts
// were given.
type jsonObject []jsonMember

func (o jsonObject) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := json.Marshal(m.key)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(m.value)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func decodeOrdered(dec *json.Decoder) (any, bool) {
	t, err := dec.Token()
	if err != nil {
		return nil, false
	}
	switch t := t.(type) {
	case json.Delim:
		switch t {
		case '[':
			out := []any{}
			for dec.More() {
				v, ok := decodeOrdered(dec)
				if !ok {
					return nil, false
				}
				out = append(out, v)
			}
			_, err := dec.Token()
			return out, err == nil
		case '{':
			out := jsonObject{}
			for dec.More() {
				k, err := dec.Token()
				key, isKey := k.(string)
				if err != nil || !isKey {
					return nil, false
				}
				v, ok := decodeOrdered(dec)
				if !ok {
					return nil, false
				}
				out = append(out, jsonMember{key, v})
			}
			_, err := dec.Token()
			return out, err == nil
		}
		return nil, false
	default:
		return t, true
	}
}

func parseJSON(raw []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, ok := decodeOrdered(dec)
	if !ok || dec.More() {
		return nil, false
	}
	return v, true
}

// splitUnescaped splits at sep where it is not escaped by a backslash (RFC 5545 section 3.3.11, RFC 6350
// section 3.4).
func splitUnescaped(s string, sep byte) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case sep:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// RFC 5545 section 3.3.11 and RFC 6350 section 3.4: \\, \;, \, and \n (or \N) in text.
func unescapeText(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n', 'N':
				b.WriteByte('\n')
			default:
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

var textEscaper = once[*strings.Replacer]{build: func() *strings.Replacer {
	return strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`, "\r", "")
}}

func escapeText(s string) string {
	return textEscaper.get().Replace(s)
}

func twoDigits(s string, limit int) bool {
	if len(s) != 2 || s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' {
		return false
	}
	return int(s[0]-'0')*10+int(s[1]-'0') <= limit
}

func validDate(y, m, d string) bool {
	year, ok := digits(y)
	if len(y) != 4 || !ok || !twoDigits(m, 12) || !twoDigits(d, 31) {
		return false
	}
	month, _ := digits(m)
	day, _ := digits(d)
	return month >= 1 && day >= 1 && day <= daysInGregorianMonth(year, month)
}

// RFC 5545 section 3.3.5: seconds go up to 60 for a leap second.
func validTime(h, m, s string) bool {
	return twoDigits(h, 23) && twoDigits(m, 59) && twoDigits(s, 60)
}

var (
	reDuration = once[*regexp.Regexp]{build: func() *regexp.Regexp {
		return regexp.MustCompile(`^[+-]?P(\d+W|\d+D(T(\d+H(\d+M(\d+S)?)?|\d+M(\d+S)?|\d+S))?|T(\d+H(\d+M(\d+S)?)?|\d+M(\d+S)?|\d+S))$`)
	}}
	reFloat   = once[*regexp.Regexp]{build: func() *regexp.Regexp { return regexp.MustCompile(`^[+-]?\d+(\.\d+)?$`) }}
	reInteger = once[*regexp.Regexp]{build: func() *regexp.Regexp { return regexp.MustCompile(`^[+-]?\d+$`) }}
	reTag     = once[*regexp.Regexp]{build: func() *regexp.Regexp { return regexp.MustCompile(`^[A-Za-z0-9-]+$`) }}
)

func numberJSON(s string, integer bool) (any, bool) {
	if integer {
		if !reInteger.get().MatchString(s) {
			return nil, false
		}
		n, err := strconv.ParseInt(s, 10, 32)
		return json.Number(strconv.FormatInt(n, 10)), err == nil
	}
	if !reFloat.get().MatchString(s) {
		return nil, false
	}
	f, err := strconv.ParseFloat(s, 64)
	return json.Number(strconv.FormatFloat(f, 'f', -1, 64)), err == nil
}

func numberText(v any, integer bool) (string, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return "", false
	}
	if integer {
		i, err := n.Int64()
		return strconv.FormatInt(i, 10), err == nil && i >= -1<<31 && i < 1<<31
	}
	f, err := n.Float64()
	return strconv.FormatFloat(f, 'f', -1, 64), err == nil
}

func boolJSON(s string) (any, bool) {
	switch strings.ToUpper(s) {
	case "TRUE":
		return true, true
	case "FALSE":
		return false, true
	}
	return nil, false
}

func boolText(v any) (string, bool) {
	b, ok := v.(bool)
	if !ok {
		return "", false
	}
	if b {
		return "TRUE", true
	}
	return "FALSE", true
}
