package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestDeeplyNestedMarkdownDoesNotHang(t *testing.T) {
	m := loadedModel(t, 100, 30, nil)
	for name, body := range map[string]string{
		"quotes":   strings.Repeat(">", 5000) + " hi",
		"lists":    strings.Repeat("- ", 5000) + "hi",
		"emphasis": strings.Repeat("*a _b ", 2000) + strings.Repeat("_ *", 2000),
		"brackets": strings.Repeat("[", 10000) + "hi" + strings.Repeat("](x)", 2000),
		"shallow":  strings.Repeat(">", 6) + strings.Repeat(" - ", 4) + "hi",
	} {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			if out := m.markdown(body, 80); out == "" {
				t.Error("rendered as nothing")
			}
			if took := time.Since(start); took > 3*time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
}

func TestMarkdownEntitiesCannotReachTheTerminal(t *testing.T) {
	m := loadedModel(t, 100, 30, nil)
	for _, body := range []string{
		`a &#27;P@kitty-cmd{"cmd":"launch"}&#27;\ b`,
		"a &#27;]52;c;aGk=&#7; b",
		"a &#27;[2J&#x9b;2J b",
		"a &#8238;x&#8294; b",
		"`&#27;Pq&#27;\\` &amp;#27;[2J",
		"a &#27;Punterminated",
		"[x](https://e.x/&#27;[2J)",
	} {
		out := onlyLinksAndColors(m.markdown(body, 80))
		if strings.ContainsFunc(out, func(r rune) bool {
			return r < 0x20 && r != '\n' || r >= 0x7f && r < 0xa0 || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069
		}) {
			t.Errorf("%q rendered with control characters left: %q", body, out)
		}
	}
}

// onlyLinksAndColors takes the sequences out that are supposed to be there.
func onlyLinksAndColors(s string) string {
	for _, seq := range strings.SplitAfter(s, "m") {
		if i := strings.LastIndex(seq, "\x1b["); i >= 0 && strings.Trim(seq[i+2:], "0123456789;:") == "m" {
			s = strings.Replace(s, seq[i:], "", 1)
		}
	}
	for strings.Contains(s, "\x1b]8;") {
		before, rest, _ := strings.Cut(s, "\x1b]8;")
		end := strings.IndexAny(rest, "\a\x1b")
		if end < 0 {
			return s
		}
		s = before + strings.TrimPrefix(strings.TrimPrefix(rest[end:], "\a"), "\x1b\\")
	}
	return s
}

func TestMarkdownKeepsTextLinksAndShownComments(t *testing.T) {
	m := loadedModel(t, 100, 30, nil)
	out := m.markdown("<!-- secret -->\n**bold** 日本語 👩‍💻 é\n\n```html\n<!-- shown -->\n```\n", 80)
	plain := ansi.Strip(out)
	if strings.Contains(plain, "secret") || !strings.Contains(plain, "<!-- shown -->") {
		t.Errorf("comments are wrong in %q", plain)
	}
	if !strings.Contains(plain, "bold 日本語 👩‍💻 é") {
		t.Errorf("text was lost from %q", plain)
	}
	if out == plain {
		t.Error("the styling is gone")
	}
}
