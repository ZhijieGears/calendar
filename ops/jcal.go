package ops

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"

	"github.com/ZhijieGears/calendar/gen"
)

type valueType struct {
	toJSON func(string) (any, bool)
	toText func(any) (string, bool)
	list   bool
}

var plainType = valueType{
	toJSON: func(s string) (any, bool) { return s, true },
	toText: func(v any) (string, bool) { s, ok := v.(string); return s, ok },
}

func textual(forward func(string) (string, bool), back func(string) string) valueType {
	return valueType{
		toJSON: func(s string) (any, bool) { return forward(s) },
		toText: func(v any) (string, bool) {
			s, ok := v.(string)
			if !ok {
				return "", false
			}
			t := back(s)
			again, ok := forward(t)
			return t, ok && again == s
		},
		list: true,
	}
}

func same(s string) string { return s }

func duration(s string) (string, bool) { return s, reDuration.get().MatchString(s) }

var (
	booleanType = valueType{toJSON: boolJSON, toText: boolText}
	integerType = valueType{
		toJSON: func(s string) (any, bool) { return numberJSON(s, true) },
		toText: func(v any) (string, bool) { return numberText(v, true) },
		list:   true,
	}
	floatType = valueType{
		toJSON: func(s string) (any, bool) { return numberJSON(s, false) },
		toText: func(v any) (string, bool) { return numberText(v, false) },
		list:   true,
	}
	durationType = once[valueType]{build: func() valueType { return textual(duration, same) }}
)

// RFC 7265 section 3.6.9: a period is an array of its start and its end or duration.
var periodType = valueType{
	toJSON: func(s string) (any, bool) {
		a, b, ok := strings.Cut(s, "/")
		if !ok {
			return nil, false
		}
		start, ok1 := icalDateTime(a)
		end, ok2 := duration(b)
		if !strings.Contains(b, "P") {
			end, ok2 = icalDateTime(b)
		}
		return []any{start, end}, ok1 && ok2
	},
	toText: func(v any) (string, bool) {
		pair, ok := v.([]any)
		if !ok || len(pair) != 2 {
			return "", false
		}
		start, ok1 := textual(icalDateTime, basicDateTime).toText(pair[0])
		end, ok2 := durationType.get().toText(pair[1])
		if s, isString := pair[1].(string); isString && !strings.Contains(s, "P") {
			end, ok2 = textual(icalDateTime, basicDateTime).toText(pair[1])
		}
		return start + "/" + end, ok1 && ok2
	},
	list: true,
}

var recurNumbers = once[map[string]bool]{build: func() map[string]bool {
	return map[string]bool{
		"bysecond": true, "byminute": true, "byhour": true, "bymonthday": true, "byyearday": true,
		"byweekno": true, "bymonth": true, "bysetpos": true,
	}
}}

// RFC 7265 section 3.6.10: a recurrence rule is an object of its rule parts.
var recurType = valueType{
	toJSON: func(s string) (any, bool) {
		var out jsonObject
		for _, part := range strings.Split(s, ";") {
			k, v, ok := strings.Cut(part, "=")
			if name, rest := readName(k); !ok || name == "" || rest != "" || v == "" {
				return nil, false
			}
			key := strings.ToLower(k)
			var value any = v
			switch {
			case key == "until":
				value, ok = textual(icalDate, basicDate).toJSON(v)
				if strings.Contains(v, "T") {
					value, ok = textual(icalDateTime, basicDateTime).toJSON(v)
				}
			case key == "count" || key == "interval":
				value, ok = integerType.toJSON(v)
			case recurNumbers.get()[key] || key == "byday":
				var list []any
				for _, item := range strings.Split(v, ",") {
					var x any = item
					if key != "byday" {
						x, ok = integerType.toJSON(item)
					}
					list = append(list, x)
					if !ok {
						return nil, false
					}
				}
				value = list
				if len(list) == 1 {
					value = list[0]
				}
			}
			if !ok {
				return nil, false
			}
			out = append(out, jsonMember{key, value})
		}
		return out, true
	},
	toText: func(v any) (string, bool) {
		o, ok := v.(jsonObject)
		if !ok {
			return "", false
		}
		o = slices.Clone(o)
		// RFC 5545 section 3.3.10: FREQ comes first for compatibility with existing implementations.
		slices.SortStableFunc(o, func(a, b jsonMember) int {
			switch {
			case a.key == "freq" && b.key != "freq":
				return -1
			case b.key == "freq" && a.key != "freq":
				return 1
			}
			return 0
		})
		parts := make([]string, 0, len(o))
		for _, m := range o {
			items, isList := m.value.([]any)
			if !isList {
				items = []any{m.value}
			}
			texts := make([]string, 0, len(items))
			for _, item := range items {
				var t string
				switch {
				case m.key == "until":
					t, ok = textual(icalDateTime, basicDateTime).toText(item)
					if s, _ := item.(string); !strings.Contains(s, "T") {
						t, ok = textual(icalDate, basicDate).toText(item)
					}
				case m.key == "count" || m.key == "interval" || recurNumbers.get()[m.key]:
					t, ok = integerType.toText(item)
				default:
					t, ok = item.(string)
				}
				if !ok || t == "" {
					return "", false
				}
				texts = append(texts, t)
			}
			parts = append(parts, strings.ToUpper(m.key)+"="+strings.Join(texts, ","))
		}
		return strings.Join(parts, ";"), len(parts) > 0
	},
}

type cardFormat struct {
	root        string
	vcard       bool
	defaults    map[string]string
	types       map[string]valueType
	multi       map[string]bool
	structured  map[string]bool
	splitQuoted map[string]bool
}

// RFC 5545 sections 3.7 and 3.8 (and RFC 7986 section 5) give the default value type of each property.
var icalendar = once[*cardFormat]{build: func() *cardFormat {
	return &cardFormat{
		root: "VCALENDAR",
		defaults: map[string]string{
			"CALSCALE": "text", "METHOD": "text", "PRODID": "text", "VERSION": "text", "ATTACH": "uri",
			"CATEGORIES": "text", "CLASS": "text", "COMMENT": "text", "DESCRIPTION": "text", "GEO": "float",
			"LOCATION": "text", "PERCENT-COMPLETE": "integer", "PRIORITY": "integer", "RESOURCES": "text",
			"STATUS": "text", "SUMMARY": "text", "COMPLETED": "date-time", "DTEND": "date-time", "DUE": "date-time",
			"DTSTART": "date-time", "DURATION": "duration", "FREEBUSY": "period", "TRANSP": "text", "TZID": "text",
			"TZNAME": "text", "TZOFFSETFROM": "utc-offset", "TZOFFSETTO": "utc-offset", "TZURL": "uri",
			"ATTENDEE": "cal-address", "CONTACT": "text", "ORGANIZER": "cal-address", "RECURRENCE-ID": "date-time",
			"RELATED-TO": "text", "URL": "uri", "UID": "text", "EXDATE": "date-time", "EXRULE": "recur",
			"RDATE": "date-time", "RRULE": "recur", "ACTION": "text", "REPEAT": "integer", "TRIGGER": "duration",
			"CREATED": "date-time", "DTSTAMP": "date-time", "LAST-MODIFIED": "date-time", "SEQUENCE": "integer",
			"REQUEST-STATUS": "text", "NAME": "text", "REFRESH-INTERVAL": "duration", "SOURCE": "uri",
			"COLOR": "text", "IMAGE": "uri", "CONFERENCE": "uri",
		},
		types: map[string]valueType{
			"binary": plainType, "boolean": booleanType, "cal-address": plainType,
			"date":       textual(icalDate, basicDate),
			"date-time":  textual(icalDateTime, basicDateTime),
			"duration":   durationType.get(),
			"float":      floatType,
			"integer":    integerType,
			"period":     periodType,
			"recur":      recurType,
			"time":       textual(icalTime, basicTime),
			"uri":        plainType,
			"utc-offset": textual(func(s string) (string, bool) { return utcOffset(s, false) }, basicTime),
		},
		multi:      map[string]bool{"CATEGORIES": true, "RESOURCES": true},
		structured: map[string]bool{"GEO": true, "REQUEST-STATUS": true},
	}
}}

// RFC 6350 section 6 gives the default value type of each property.
var vcard = once[*cardFormat]{build: func() *cardFormat {
	return &cardFormat{
		root:  "VCARD",
		vcard: true,
		defaults: map[string]string{
			"SOURCE": "uri", "KIND": "text", "XML": "text", "FN": "text", "N": "text", "NICKNAME": "text",
			"PHOTO": "uri", "BDAY": "date-and-or-time", "ANNIVERSARY": "date-and-or-time", "GENDER": "text",
			"ADR": "text", "TEL": "text", "EMAIL": "text", "IMPP": "uri", "LANG": "language-tag", "TZ": "text",
			"GEO": "uri", "TITLE": "text", "ROLE": "text", "LOGO": "uri", "ORG": "text", "MEMBER": "uri",
			"RELATED": "uri", "CATEGORIES": "text", "NOTE": "text", "PRODID": "text", "REV": "timestamp",
			"SOUND": "uri", "UID": "uri", "CLIENTPIDMAP": "text", "URL": "uri", "VERSION": "text", "KEY": "uri",
			"FBURL": "uri", "CALADRURI": "uri", "CALURI": "uri",
		},
		types: map[string]valueType{
			"uri":              plainType,
			"date":             textual(vcardDate, basicDate),
			"time":             textual(func(s string) (string, bool) { return vcardTime(s, false) }, basicTime),
			"date-time":        textual(vcardDateTime, basicDateTime),
			"date-and-or-time": textual(vcardDateAndOrTime, basicDateTime),
			"timestamp":        textual(vcardTimestamp, basicDateTime),
			"boolean":          booleanType,
			"integer":          integerType,
			"float":            floatType,
			"utc-offset":       textual(func(s string) (string, bool) { return utcOffset(s, true) }, basicTime),
			"language-tag":     textual(func(s string) (string, bool) { return s, reTag.get().MatchString(s) }, same),
		},
		multi:       map[string]bool{"NICKNAME": true, "CATEGORIES": true},
		structured:  map[string]bool{"N": true, "ADR": true, "GENDER": true, "ORG": true, "CLIENTPIDMAP": true},
		splitQuoted: map[string]bool{"TYPE": true, "SORT-AS": true},
	}
}}

func (f *cardFormat) valueType(typ string) valueType {
	if t, ok := f.types[typ]; ok {
		return t
	}
	return plainType
}

func (f *cardFormat) valuesJSON(name, typ, raw string) ([]any, bool) {
	if typ == "unknown" {
		return []any{raw}, true
	}
	vt := f.valueType(typ)
	if f.structured[name] {
		comps := splitUnescaped(raw, ';')
		out := make([]any, len(comps))
		for i, c := range comps {
			switch {
			case typ != "text":
				var ok bool
				if out[i], ok = vt.toJSON(c); !ok {
					return nil, false
				}
			case f.vcard && len(splitUnescaped(c, ',')) > 1:
				var list []any
				for _, s := range splitUnescaped(c, ',') {
					list = append(list, unescapeText(s))
				}
				out[i] = list
			default:
				out[i] = unescapeText(c)
			}
		}
		// RFC 7095 section 3.3.1.3: a structured value of one component is written as that component alone.
		if f.vcard && len(out) == 1 {
			return out, true
		}
		return []any{out}, true
	}
	if typ == "text" {
		if !f.multi[name] {
			return []any{unescapeText(raw)}, true
		}
		var out []any
		for _, s := range splitUnescaped(raw, ',') {
			out = append(out, unescapeText(s))
		}
		return out, true
	}
	parts := []string{raw}
	if vt.list {
		parts = strings.Split(raw, ",")
	}
	out := make([]any, len(parts))
	for i, p := range parts {
		var ok bool
		if out[i], ok = vt.toJSON(p); !ok {
			return nil, false
		}
	}
	return out, true
}

func (f *cardFormat) valuesText(name, typ string, values []any) (string, bool) {
	if typ == "unknown" {
		if len(values) != 1 {
			return "", false
		}
		s, ok := values[0].(string)
		return s, ok
	}
	vt := f.valueType(typ)
	if f.structured[name] {
		if len(values) != 1 {
			return "", false
		}
		comps, isList := values[0].([]any)
		if !isList {
			comps = []any{values[0]}
		}
		texts := make([]string, len(comps))
		for i, c := range comps {
			if typ != "text" {
				var ok bool
				if texts[i], ok = vt.toText(c); !ok {
					return "", false
				}
				continue
			}
			items, isList := c.([]any)
			if !isList {
				items = []any{c}
			}
			subs := make([]string, len(items))
			for j, item := range items {
				s, ok := item.(string)
				if !ok {
					return "", false
				}
				subs[j] = escapeText(s)
			}
			texts[i] = strings.Join(subs, ",")
		}
		return strings.Join(texts, ";"), true
	}
	texts := make([]string, len(values))
	for i, v := range values {
		if typ == "text" {
			s, ok := v.(string)
			if !ok {
				return "", false
			}
			texts[i] = escapeText(s)
			continue
		}
		var ok bool
		if texts[i], ok = vt.toText(v); !ok {
			return "", false
		}
	}
	return strings.Join(texts, ","), true
}

func (f *cardFormat) propertyJSON(p property) ([]any, gen.ValueProblem) {
	typ, ok := f.defaults[p.name]
	if !ok {
		typ = "unknown"
	}
	params := jsonObject{}
	if f.vcard && p.group != "" {
		params = append(params, jsonMember{"group", strings.ToLower(p.group)})
	}
	encoded, hasValue := false, false
	for _, q := range p.params {
		switch {
		case q.name == "VALUE":
			typ, hasValue = strings.ToLower(strings.Join(q.values, ",")), true
			continue
		case q.name == "ENCODING" && strings.EqualFold(strings.Join(q.values, ","), "BASE64"):
			encoded = true
		}
		if len(q.values) == 1 {
			params = append(params, jsonMember{strings.ToLower(q.name), q.values[0]})
			continue
		}
		list := make([]any, len(q.values))
		for i, v := range q.values {
			list[i] = v
		}
		params = append(params, jsonMember{strings.ToLower(q.name), list})
	}
	raw, withEncoding := p.value, slices.Clone(params)
	// RFC 7265 section 3.1: a value that is not BINARY loses its base64 encoding and the ENCODING parameter.
	if encoded && typ != "binary" {
		if b, err := base64.StdEncoding.DecodeString(raw); err == nil {
			raw = string(b)
			params = slices.DeleteFunc(params, func(m jsonMember) bool { return m.key == "encoding" })
		}
	}
	values, ok := f.valuesJSON(p.name, typ, raw)
	if !ok && !f.vcard && typ == "date-time" && !hasValue {
		// RFC 7265 appendix B.1 reads a DATE-TIME property whose values are dates, without VALUE=DATE, as dates.
		typ = "date"
		values, ok = f.valuesJSON(p.name, typ, raw)
	}
	if !ok {
		// RFC 7265 section 5.1 and RFC 7095 section 5.1: a value whose type cannot be read keeps its original text
		// as type unknown, so that it comes back unchanged (RFC 5545 section 4 has TRIGGER:19980403T120000Z
		// without the VALUE=DATE-TIME that section 3.8.6.3 asks for).
		typ, values = "unknown", []any{p.value}
		params = withEncoding
	}
	return append([]any{strings.ToLower(p.name), params, typ}, values...), ""
}

func (f *cardFormat) componentJSON(c *component) (any, gen.ValueProblem) {
	props := []any{}
	order := slices.Clone(c.props)
	if f.vcard {
		// RFC 7095 section 3.3.1.1: version is the first property of a jCard.
		slices.SortStableFunc(order, func(a, b property) int {
			switch {
			case a.name == "VERSION" && b.name != "VERSION":
				return -1
			case b.name == "VERSION" && a.name != "VERSION":
				return 1
			}
			return 0
		})
	}
	for _, p := range order {
		j, problem := f.propertyJSON(p)
		if problem != "" {
			return nil, problem
		}
		props = append(props, j)
	}
	if f.vcard {
		if len(c.children) > 0 {
			return nil, ProblemSyntax
		}
		return []any{"vcard", props}, ""
	}
	comps := []any{}
	for _, child := range c.children {
		j, problem := f.componentJSON(child)
		if problem != "" {
			return nil, problem
		}
		comps = append(comps, j)
	}
	return []any{strings.ToLower(c.name), props, comps}, ""
}

func (f *cardFormat) toJSON(text string) ([][]byte, gen.ValueProblem) {
	if strings.TrimSpace(text) == "" {
		return nil, ProblemEmpty
	}
	top, ok := parseComponents(text, f.splitQuoted)
	if !ok {
		return nil, ProblemSyntax
	}
	out := make([][]byte, 0, len(top))
	for _, c := range top {
		if c.name != f.root {
			return nil, ProblemSyntax
		}
		j, problem := f.componentJSON(c)
		if problem != "" {
			return nil, problem
		}
		b, err := json.Marshal(j)
		if err != nil {
			return nil, ProblemValue
		}
		out = append(out, b)
	}
	return out, ""
}

func (f *cardFormat) propertyText(v any) (property, gen.ValueProblem) {
	a, ok := v.([]any)
	if !ok || len(a) < 4 {
		return property{}, ProblemSyntax
	}
	name, ok1 := a[0].(string)
	params, ok2 := a[1].(jsonObject)
	typ, ok3 := a[2].(string)
	if n, rest := readName(name); !ok1 || !ok2 || !ok3 || n == "" || rest != "" || typ == "" {
		return property{}, ProblemSyntax
	}
	p := property{name: strings.ToUpper(name)}
	def, known := f.defaults[p.name]
	if typ != "unknown" && (!known || def != typ) {
		value := strings.ToUpper(typ)
		if f.vcard {
			value = typ
		}
		p.params = append(p.params, contentParam{"VALUE", []string{value}})
	}
	for _, m := range params {
		if n, rest := readName(m.key); n == "" || rest != "" || strings.EqualFold(m.key, "value") {
			return property{}, ProblemSyntax
		}
		var values []string
		switch v := m.value.(type) {
		case string:
			values = []string{v}
		case []any:
			for _, item := range v {
				s, ok := item.(string)
				if !ok {
					return property{}, ProblemSyntax
				}
				values = append(values, s)
			}
		default:
			return property{}, ProblemSyntax
		}
		if f.vcard && m.key == "group" && len(values) == 1 {
			p.group = values[0]
			continue
		}
		p.params = append(p.params, contentParam{strings.ToUpper(m.key), values})
	}
	text, ok := f.valuesText(p.name, typ, a[3:])
	if !ok {
		return property{}, ProblemValue
	}
	p.value = text
	return p, ""
}

func (f *cardFormat) componentText(v any) (*component, gen.ValueProblem) {
	a, ok := v.([]any)
	want := 3
	if f.vcard {
		want = 2
	}
	if !ok || len(a) != want {
		return nil, ProblemSyntax
	}
	name, ok1 := a[0].(string)
	props, ok2 := a[1].([]any)
	if n, rest := readName(name); !ok1 || !ok2 || n == "" || rest != "" {
		return nil, ProblemSyntax
	}
	c := &component{name: strings.ToUpper(name)}
	for _, pv := range props {
		p, problem := f.propertyText(pv)
		if problem != "" {
			return nil, problem
		}
		c.props = append(c.props, p)
	}
	if f.vcard {
		return c, ""
	}
	comps, ok := a[2].([]any)
	if !ok {
		return nil, ProblemSyntax
	}
	for _, cv := range comps {
		child, problem := f.componentText(cv)
		if problem != "" {
			return nil, problem
		}
		c.children = append(c.children, child)
	}
	return c, ""
}

func (f *cardFormat) toText(objects [][]byte) (string, gen.ValueProblem) {
	if len(objects) == 0 {
		return "", ProblemEmpty
	}
	var b strings.Builder
	for _, raw := range objects {
		v, ok := parseJSON(raw)
		if !ok {
			return "", ProblemSyntax
		}
		c, problem := f.componentText(v)
		if problem != "" {
			return "", problem
		}
		if c.name != f.root {
			return "", ProblemSyntax
		}
		writeComponent(&b, c, f.splitQuoted)
	}
	return b.String(), ""
}
