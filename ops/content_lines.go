package ops

import "strings"

type property struct {
	name   string
	params map[string]string
	value  string
}

// RFC 5545 section 3.1: a line that begins with a space or a tab continues the line before it.
func unfold(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if len(l) > 0 && (l[0] == ' ' || l[0] == '\t') && len(lines) > 0 {
			lines[len(lines)-1] += l[1:]
			continue
		}
		lines = append(lines, l)
	}
	return lines
}

// RFC 5545 section 3.1: name *(";" param) ":" value, where a parameter value may be quoted.
func parseProperty(line string) (property, bool) {
	p := property{params: map[string]string{}}
	i := strings.IndexAny(line, ";:")
	if i <= 0 {
		return p, false
	}
	p.name = strings.ToUpper(line[:i])
	for line[i] == ';' {
		line = line[i+1:]
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			return p, false
		}
		key := strings.ToUpper(line[:eq])
		rest := line[eq+1:]
		var val string
		if strings.HasPrefix(rest, `"`) {
			end := strings.IndexByte(rest[1:], '"')
			if end < 0 {
				return p, false
			}
			val, rest = rest[1:end+1], rest[end+2:]
		} else {
			end := strings.IndexAny(rest, ";:")
			if end < 0 {
				return p, false
			}
			val, rest = rest[:end], rest[end:]
		}
		p.params[key] = val
		line, i = rest, 0
		if line == "" {
			return p, false
		}
	}
	p.value = line[i+1:]
	return p, true
}
