package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

// overlay draws box over screen with its top left corner at x, y.
func overlay(screen, box string, x, y int) string {
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(screen),
		lipgloss.NewLayer(box).X(max(x, 0)).Y(max(y, 0)).Z(1),
	).Render()
}

// withOverlays puts whatever is floating on top of the rendered screen: the
// goodbyes in the bottom right corner, and the palette or the help box in the
// middle.
//
// The goodbyes float so that the list does not jump down when one appears and
// back up when it leaves, moving every row under the pointer.
func (m Model) withOverlays(screen string) string {
	if band := m.farewellView(); band != "" {
		screen = overlay(screen, band, m.width-lipgloss.Width(band)-1, m.height-1-m.footerHeight()-lipgloss.Height(band))
	}
	if m.mode == modePalette {
		box := m.paletteView()
		screen = overlay(screen, box, (m.width-lipgloss.Width(box))/2, max((m.height-lipgloss.Height(box))/3, 0))
	}
	if m.helpOpen {
		box := m.helpView()
		screen = overlay(screen, box, (m.width-lipgloss.Width(box))/2, (m.height-lipgloss.Height(box))/2)
	}
	return screen
}

// farewellView is the goodbye box: pull requests that just left the list. A
// short terminal shows only the newest that fit.
func (m Model) farewellView() string {
	room := m.metrics().bodyH - 2
	if len(m.farewells) == 0 || room < 1 {
		return ""
	}
	sparkles := []string{"✨", "🌟", "💫", "⭐"}
	frame := sparkles[0]
	if m.motion {
		frame = sparkles[int(m.now.UnixNano()/int64(300*time.Millisecond))%len(sparkles)]
	}

	shown := m.farewells[max(len(m.farewells)-room, 0):]
	lines := make([]string, 0, len(shown))
	for _, f := range shown {
		icon, word := stateWord(f.state, m.s)
		style := m.theme.Party
		if m.now.Sub(f.born) > farewellFade {
			style = m.theme.PartyFade
		}
		text := fmt.Sprintf("%s %s %s#%d %s %s", frame, icon, f.pr.Name(), f.pr.Number,
			truncate(f.pr.Title, max(m.width/3, 10)), word)
		lines = append(lines, style.Render(truncate(text, m.width-6)))
	}
	return m.theme.Box.BorderForeground(m.theme.Mint).Render(strings.Join(lines, "\n"))
}

// helpLines is everything the help box has to say: every key, then what the
// glyphs mean and what the filter understands.
func (m Model) helpLines(width int) []string {
	t := m.theme
	entry := func(name, desc string, w int) string {
		return t.Key.Render(pad(name, w)) + t.Quiet.Render(desc)
	}
	heading := func(s string) string { return t.Heading.Render(s) }

	keys := []string{heading(m.s.HelpTitle)}
	for i, group := range m.keys.groups() {
		if i > 0 {
			keys = append(keys, "")
		}
		for _, b := range group {
			keys = append(keys, binding(b, entry))
		}
	}
	keys = append(keys, entry(fmt.Sprintf("1-%d", len(m.tabs())), m.s.HelpGoToTab, 9))

	glyph := func(icon, desc string) string {
		return pad(m.icon(icon), 5) + t.Quiet.Render(desc)
	}
	legend := []string{
		heading(m.s.LegendTitle),
		glyph("🟢", m.s.CheckPass), glyph("🟡", m.s.CheckRun), glyph("🔴", m.s.CheckFail), glyph("⚪", m.s.CheckNone),
		glyph("✅", m.s.ReviewApproved), glyph("🔁", m.s.ReviewChanges), glyph("👀", m.s.ReviewRequired),
		glyph(draftIcon, m.s.CheckDraft), glyph(issueIcon, m.s.IssueWord), glyph(conflictIcon, m.s.Conflicting),
		glyph(arrivedIcon, m.s.LegendNew), glyph(changedIcon, m.s.LegendChanged), glyph(pinnedIcon, m.s.LegendPinned), glyph(hiddenIcon, m.s.LegendHidden), glyph(selectedIcon, m.s.LegendSelected),
		"", heading(m.s.LegendFilters),
	}
	words := make([]string, len(stateFilters))
	for i, f := range stateFilters {
		words[i] = f.word
	}
	filters := "is: " + strings.Join(words, " ") +
		"\nneeds: " + strings.Join(needsWords, " ") + "\nauthor: repo: label: base: head:  -term"
	wrapAt := width
	if width >= helpTwoColumns {
		wrapAt = width/2 - 2
	}
	legend = slices.Concat(legend, strings.Split(t.Quiet.Render(lipgloss.Wrap(filters, wrapAt, "")), "\n"))

	if width < helpTwoColumns {
		return slices.Concat(keys, []string{""}, legend)
	}
	out := make([]string, max(len(keys), len(legend)))
	for i := range out {
		var left, right string
		if i < len(keys) {
			left = keys[i]
		}
		if i < len(legend) {
			right = legend[i]
		}
		out[i] = pad(left, width/2) + right
	}
	return out
}

// helpTwoColumns is the inner width from which the help box puts the legend
// beside the keys instead of below them.
const helpTwoColumns = 68

// binding renders one key binding as a help entry.
func binding(b key.Binding, entry func(name, desc string, w int) string) string {
	return entry(b.Help().Key, b.Help().Desc, 9)
}

// helpSize is the inner size of the help box.
func (m Model) helpSize() (width, height int) {
	return min(m.width-6, 84), m.height - 4
}

// helpView is the help box, scrolled to helpOffset when it does not fit.
func (m Model) helpView() string {
	width, height := m.helpSize()
	lines := m.helpLines(width)
	if len(lines) > height {
		offset := min(m.helpOffset, len(lines)-height)
		more := m.theme.Empty.Render(fmt.Sprintf("%d-%d/%d", offset+1, offset+height, len(lines)))
		lines = append([]string{}, lines[offset:offset+height]...)
		last := truncate(lines[height-1], width-ansi.StringWidth(more)-1)
		lines[height-1] = pad(last, width-ansi.StringWidth(more)) + more
	}
	for i := range lines {
		lines[i] = pad(truncate(lines[i], width), width)
	}
	return m.theme.Box.Render(strings.Join(lines, "\n"))
}

// scrollHelp moves the help box by delta lines, inside its bounds.
func (m *Model) scrollHelp(delta int) {
	width, height := m.helpSize()
	m.helpOffset = min(max(m.helpOffset+delta, 0), max(len(m.helpLines(width))-height, 0))
}

// notification is the desktop notification for pull requests that became the
// viewer's to act on, as a title and a body.
func (m Model) notification(prs []gh.PR) (title, body string) {
	if len(prs) == 1 {
		return fmt.Sprintf("%s: %s#%d", nextLabel(m.facts(prs[0]).next, m.s), prs[0].Repo, prs[0].Number), prs[0].Title
	}
	titles := make([]string, len(prs))
	for i, pr := range prs {
		titles[i] = fmt.Sprintf("%s#%d", pr.Name(), pr.Number)
	}
	return fmt.Sprintf(m.s.NotifyMany, len(prs)), strings.Join(titles, ", ")
}
