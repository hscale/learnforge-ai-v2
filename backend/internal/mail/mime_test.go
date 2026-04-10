package mail

import (
	"strings"
	"testing"
)

func TestNormalizeAddress(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Alice <alice@Example.com>", "alice@example.com"},
		{"  BOB@example.COM  ", "bob@example.com"},
		{"<carol@x.io>", "carol@x.io"},
		{"not an email", ""},
		{"", ""},
	}
	for _, c := range cases {
		got := NormalizeAddress(c.in)
		if got != c.want {
			t.Errorf("NormalizeAddress(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDomainOf(t *testing.T) {
	if got := DomainOf("alice@acme.test"); got != "acme.test" {
		t.Errorf("DomainOf acme: got %q", got)
	}
	if got := DomainOf("noat"); got != "" {
		t.Errorf("DomainOf noat: got %q", got)
	}
	if got := DomainOf("trailing@"); got != "" {
		t.Errorf("DomainOf trailing: got %q", got)
	}
}

func TestParseReferences(t *testing.T) {
	raw := "<a@x>  <b@y>   <c@z>"
	refs := ParseReferences(raw)
	if len(refs) != 3 || refs[0] != "<a@x>" || refs[2] != "<c@z>" {
		t.Errorf("ParseReferences: %v", refs)
	}
	if got := ParseReferences(""); got != nil {
		t.Errorf("empty: %v", got)
	}
}

func TestSnippet(t *testing.T) {
	body := "hello\n\nworld\t  of\tmail"
	got := Snippet(body, 100)
	if got != "hello world of mail" {
		t.Errorf("Snippet: %q", got)
	}
	if got := Snippet("abcdefghij", 5); got != "abcde" {
		t.Errorf("Snippet trunc: %q", got)
	}
}

func TestSanitizeHTMLStripsScripts(t *testing.T) {
	in := `<p>Hi<script>alert(1)</script><a href="https://ok.test" onclick="bad()">link</a></p>`
	out := SanitizeHTML(in)
	if strings.Contains(out, "<script") || strings.Contains(out, "onclick") {
		t.Errorf("sanitizer leaked scripts: %q", out)
	}
	if !strings.Contains(out, "link") {
		t.Errorf("sanitizer dropped link text: %q", out)
	}
}

func TestStripHTML(t *testing.T) {
	in := "<p>Hello <b>world</b></p>"
	out := StripHTML(in)
	if out != "Hello world" {
		t.Errorf("StripHTML: %q", out)
	}
}

func TestSanitizeFilename(t *testing.T) {
	cases := []struct{ in, want string }{
		{"report.pdf", "report.pdf"},
		{"../../etc/passwd", "____etc_passwd"},
		{"a/b\\c", "a_b_c"},
		{"", "file"},
	}
	for _, c := range cases {
		if got := SanitizeFilename(c.in); got != c.want {
			t.Errorf("SanitizeFilename(%q) = %q want %q", c.in, got, c.want)
		}
	}
}

func TestAsStringSlice(t *testing.T) {
	in := []interface{}{"a@x", "b@y"}
	got := AsStringSlice(in)
	if len(got) != 2 || got[0] != "a@x" {
		t.Errorf("AsStringSlice: %v", got)
	}
	if got := AsStringSlice("alice@acme.test, bob@acme.test"); len(got) != 2 {
		t.Errorf("AsStringSlice string fallback: %v", got)
	}
}
