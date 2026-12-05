package ops

import (
	"strings"
	"unicode/utf8"
)

type contentParam struct {
	name   string
	values []string
}

type property struct {
	group  string
	name   string
	params []contentParam
	value  string
}

func (p property) param(name string) (string, bool) {
	for _, q := range p.params {
		if q.name == name {
			return strings.Join(q.values, ","), true
		}
	}
	return "", false
}

type component struct {
	name     string
	props    []property
	children []*component
}

// RFC 5545 section 3.1 and RFC 6350 section 3.2: a line that begins with a space or a tab continues the line
// before it.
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
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func isNameChar(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-'
}

func readName(s string) (string, string) {
	i := 0
	for i < len(s) && isNameChar(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

// RFC 6868 section 3: ^n is a newline, ^^ a caret and ^' a double quote in a parameter value.
func decodeCaret(s string) string {
	if !strings.Contains(s, "^") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '^' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			case '^':
				b.WriteByte('^')
				i++
				continue
			case '\'':
				b.WriteByte('"')
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

var caretEncoder = once[*strings.Replacer]{build: func() *strings.Replacer { return strings.NewReplacer("^", "^^", "\n", "^n", `"`, "^'") }}

func encodeCaret(s string) string {
	return caretEncoder.get().Replace(s)
}

// parseProperty reads a content line of RFC 5545 section 3.1 and RFC 6350 section 3.3:
// [group "."] name *(";" param) ":" value, where a parameter has one or more comma-separated values, each plain
// or quoted. splitQuoted names parameters whose quoted values are themselves comma-separated lists (the vCard TYPE
// and SORT-AS parameters, RFC 6350 sections 5.6 and 5.9).
func parseProperty(line string, splitQuoted map[string]bool) (property, bool) {
	var p property
	name, rest := readName(line)
	if strings.HasPrefix(rest, ".") {
		p.group = name
		name, rest = readName(rest[1:])
	}
	if name == "" || rest == "" {
		return p, false
	}
	p.name = strings.ToUpper(name)
	for rest[0] == ';' {
		pname, r := readName(rest[1:])
		if pname == "" || !strings.HasPrefix(r, "=") {
			return p, false
		}
		q := contentParam{name: strings.ToUpper(pname)}
		r = r[1:]
		for {
			var v string
			if strings.HasPrefix(r, `"`) {
				end := strings.IndexByte(r[1:], '"')
				if end < 0 {
					return p, false
				}
				v, r = r[1:end+1], r[end+2:]
				if splitQuoted[q.name] {
					for _, part := range strings.Split(v, ",") {
						q.values = append(q.values, decodeCaret(part))
					}
				} else {
					q.values = append(q.values, decodeCaret(v))
				}
			} else {
				end := strings.IndexAny(r, `;:,"`)
				if end < 0 || r[end] == '"' {
					return p, false
				}
				v, r = r[:end], r[end:]
				q.values = append(q.values, decodeCaret(v))
			}
			if !strings.HasPrefix(r, ",") {
				break
			}
			r = r[1:]
		}
		p.params = append(p.params, q)
		if r == "" {
			return p, false
		}
		rest = r
	}
	if rest[0] != ':' {
		return p, false
	}
	p.value = rest[1:]
	return p, true
}

// parseComponents reads BEGIN and END pairs (RFC 5545 section 3.4, RFC 6350 section 6.1); every property belongs
// to a component.
func parseComponents(text string, splitQuoted map[string]bool) ([]*component, bool) {
	var top []*component
	var stack []*component
	for _, l := range unfold(text) {
		p, ok := parseProperty(l, splitQuoted)
		if !ok {
			return nil, false
		}
		switch {
		case p.name == "BEGIN" && len(p.params) == 0 && p.group == "":
			name, rest := readName(p.value)
			if name == "" || rest != "" {
				return nil, false
			}
			c := &component{name: strings.ToUpper(name)}
			if len(stack) == 0 {
				top = append(top, c)
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, c)
			}
			stack = append(stack, c)
		case p.name == "END" && len(p.params) == 0 && p.group == "":
			if len(stack) == 0 || !strings.EqualFold(stack[len(stack)-1].name, p.value) {
				return nil, false
			}
			stack = stack[:len(stack)-1]
		default:
			if len(stack) == 0 {
				return nil, false
			}
			c := stack[len(stack)-1]
			c.props = append(c.props, p)
		}
	}
	return top, len(stack) == 0 && len(top) > 0
}

func needsQuotes(v string) bool { return strings.ContainsAny(v, ";:,") }

// writeLine writes a content line folded at 75 octets without splitting a UTF-8 sequence, with CRLF line ends
// (RFC 5545 section 3.1, RFC 6350 section 3.2).
func writeLine(b *strings.Builder, line string) {
	limit := 75
	for len(line) > limit {
		cut := limit
		for cut > 0 && !utf8.RuneStart(line[cut]) {
			cut--
		}
		b.WriteString(line[:cut])
		b.WriteString("\r\n ")
		line = line[cut:]
		limit = 74
	}
	b.WriteString(line)
	b.WriteString("\r\n")
}

func writeProperty(b *strings.Builder, p property, joinQuoted map[string]bool) {
	var l strings.Builder
	if p.group != "" {
		l.WriteString(strings.ToUpper(p.group))
		l.WriteByte('.')
	}
	l.WriteString(p.name)
	for _, q := range p.params {
		l.WriteByte(';')
		l.WriteString(q.name)
		l.WriteByte('=')
		if joinQuoted[q.name] {
			v := encodeCaret(strings.Join(q.values, ","))
			if strings.ContainsAny(v, ";:") {
				v = `"` + v + `"`
			}
			l.WriteString(v)
			continue
		}
		for i, v := range q.values {
			if i > 0 {
				l.WriteByte(',')
			}
			v = encodeCaret(v)
			if needsQuotes(v) {
				v = `"` + v + `"`
			}
			l.WriteString(v)
		}
	}
	l.WriteByte(':')
	l.WriteString(p.value)
	writeLine(b, l.String())
}

func writeComponent(b *strings.Builder, c *component, joinQuoted map[string]bool) {
	writeLine(b, "BEGIN:"+c.name)
	for _, p := range c.props {
		writeProperty(b, p, joinQuoted)
	}
	for _, child := range c.children {
		writeComponent(b, child, joinQuoted)
	}
	writeLine(b, "END:"+c.name)
}
