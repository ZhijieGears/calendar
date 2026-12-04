package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func contentLineExamples(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "tests", "sources", name))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, block := range strings.Split(string(b), "\n\n") {
		if block = strings.TrimSpace(block); block != "" && !strings.HasPrefix(block, "#") {
			out = append(out, strings.ReplaceAll(block, "\n", "\r\n"))
		}
	}
	return out
}

// RFC 6350 section 5.4 prints "PHOTO;ALTID=1;data:image/jp2;base64,...": a semicolon where the colon belongs, so
// "data:image/jp2" is a parameter without "=", outside the param rule of section 3.3.
const notContentLine = "PHOTO;ALTID=1;data:image/jp2;base64,..."

func TestRFCExamplesRoundTrip(t *testing.T) {
	for _, c := range []struct {
		file, begin, end string
		parse            func(string) ([]string, bool)
	}{
		{"rfc5545-content-lines.txt", "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\n", "END:VEVENT\r\nEND:VCALENDAR\r\n", func(s string) ([]string, bool) {
			r := ParseICalendar(s)
			g := GenerateICalendar(r.Jcal)
			again := ParseICalendar(g.Text.Value)
			return []string{rawString(r.Jcal), rawString(again.Jcal)}, r.Valid && g.Valid && again.Valid
		}},
		{"rfc6350-content-lines.txt", "BEGIN:VCARD\r\nVERSION:4.0\r\n", "END:VCARD\r\n", func(s string) ([]string, bool) {
			r := ParseVCard(s)
			g := GenerateVCard(r.Jcard)
			again := ParseVCard(g.Text.Value)
			return []string{rawString(r.Jcard), rawString(again.Jcard)}, r.Valid && g.Valid && again.Valid
		}},
	} {
		for _, line := range contentLineExamples(t, c.file) {
			got, ok := c.parse(c.begin + line + "\r\n" + c.end)
			if line == notContentLine {
				if ok {
					t.Errorf("%s: %q is read although it has no colon before its value", c.file, line)
				}
				continue
			}
			if !ok || got[0] != got[1] {
				t.Errorf("%s: %q does not survive parse, generate and parse: %v", c.file, line, got)
			}
		}
	}
}

func rawString[T ~[]byte](list []T) string {
	var b strings.Builder
	for _, r := range list {
		b.Write(r)
	}
	return b.String()
}
