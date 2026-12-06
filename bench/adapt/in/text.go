package in

import (
	"slices"
	"strings"
)

// The candidates are compared on a round trip: text read into each one's model and written back, then both sides
// brought to one form (unfolded, names in upper case, parameters merged and sorted without quotes or VALUE, the
// properties of each component sorted), so that only what is kept or lost counts. RFC 6350 section 5 allows a
// parameter to repeat with one value each (TYPE=work;TYPE=voice) as well as one list (TYPE=work,voice).

func splitOutsideQuotes(s string, sep byte) []string {
	var out []string
	quoted, start := false, 0
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '"':
			quoted = !quoted
		case s[i] == sep && !quoted:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

func normalLine(l string) string {
	quoted, colon := false, -1
	for i := 0; i < len(l) && colon < 0; i++ {
		switch {
		case l[i] == '"':
			quoted = !quoted
		case l[i] == ':' && !quoted:
			colon = i
		}
	}
	if colon < 0 {
		return l
	}
	head := splitOutsideQuotes(l[:colon], ';')
	merged := map[string][]string{}
	for _, p := range head[1:] {
		k, v, _ := strings.Cut(p, "=")
		if strings.EqualFold(k, "VALUE") {
			continue
		}
		for _, x := range splitOutsideQuotes(v, ',') {
			merged[strings.ToUpper(k)] = append(merged[strings.ToUpper(k)], strings.Split(strings.Trim(x, `"`), ",")...)
		}
	}
	var params []string
	for k, vals := range merged {
		slices.Sort(vals)
		params = append(params, k+"="+strings.Join(vals, ","))
	}
	slices.Sort(params)
	value := strings.ReplaceAll(l[colon+1:], `\N`, `\n`)
	return strings.Join(append([]string{strings.ToUpper(head[0])}, params...), ";") + ":" + value
}

func NormalText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if len(l) > 0 && (l[0] == ' ' || l[0] == '\t') && len(lines) > 0 {
			lines[len(lines)-1] += l[1:]
		} else if l != "" {
			lines = append(lines, l)
		}
	}
	type block struct{ lines []string }
	var out strings.Builder
	var stack []*block
	for _, l := range lines {
		n := normalLine(l)
		switch {
		case strings.HasPrefix(n, "BEGIN:"):
			out.WriteString(n + "\n")
			stack = append(stack, &block{})
		case strings.HasPrefix(n, "END:") && len(stack) > 0:
			b := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			slices.Sort(b.lines)
			out.WriteString(strings.Join(b.lines, "\n") + "\n" + n + "\n")
		case len(stack) > 0:
			b := stack[len(stack)-1]
			b.lines = append(b.lines, n)
		}
	}
	return out.String()
}
