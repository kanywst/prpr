package ui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

// entry is one line of the command palette: something to do, or a pull request
// to go to.
type entry struct {
	title string
	// hint is the key that does the same, or whatever else belongs on the
	// right.
	hint string
	run  func(Model) (tea.Model, tea.Cmd)
}

// stroke is a key press by name, for running a binding without the keyboard.
type stroke string

func (s stroke) String() string { return string(s) }

// commands is everything the palette can do, before anything is typed.
func (m Model) commands() []entry {
	k := m.keys
	var out []entry
	for _, b := range []key.Binding{
		k.Open, k.Checks, k.Copy, k.CopyBranch, k.Select, k.HandOff, k.CopyPrompt, k.Pin, k.Hide, k.Undo, k.Detail,
		k.Filter, k.Refresh, k.Density, k.ShowHidden, k.Fold, k.NextGroup, k.PrevGroup,
		k.Help, k.Suspend, k.Quit,
	} {
		out = append(out, entry{title: b.Help().Desc, hint: b.Help().Key, run: func(m Model) (tea.Model, tea.Cmd) {
			return m.handleListKey(stroke(b.Keys()[0]))
		}})
	}
	for i, t := range m.tabs() {
		out = append(out, entry{
			title: fmt.Sprintf(m.s.PaletteTab, t.label(m.s, m.issues)), hint: fmt.Sprint(i + 1),
			run: func(m Model) (tea.Model, tea.Cmd) {
				cmd := m.switchTab(t)
				return m, cmd
			},
		})
	}
	for _, o := range []sortOrder{sortNext, sortUpdated, sortOldest, sortRepo} {
		out = append(out, entry{
			title: fmt.Sprintf(m.s.PaletteSort, o.label(m.s)),
			run: func(m Model) (tea.Model, tea.Cmd) {
				m.order = o
				m.recompute()
				return m, nil
			},
		})
	}
	return out
}

// entries is what the palette lists for the current query: the commands that
// match, the closest first, then the pull requests.
func (m Model) entries() []entry {
	query := strings.ToLower(strings.TrimSpace(m.palette.Value()))
	if query == "" {
		return m.commands()
	}
	type scored struct {
		entry
		score int
	}
	var found []scored
	for _, e := range m.commands() {
		if score, ok := closeness(strings.ToLower(e.title), query); ok {
			found = append(found, scored{e, score})
		}
	}
	slices.SortStableFunc(found, func(a, b scored) int { return a.score - b.score })
	out := make([]entry, 0, len(found))
	for _, f := range found {
		out = append(out, f.entry)
	}
	for _, pr := range m.prs {
		if !m.shown(pr) || !matchesQuery(pr, query, m.facts(pr)) {
			continue
		}
		out = append(out, entry{
			title: fmt.Sprintf("#%d %s", pr.Number, pr.Title), hint: pr.Name(),
			run: func(m Model) (tea.Model, tea.Cmd) {
				m.jumpTo(pr)
				cmd := m.moved()
				return m, cmd
			},
		})
	}
	return out
}

// closeness reports whether text matches query, and how well: 0 for the start
// of a word, 1 for anywhere, 2 for its letters in order.
func closeness(text, query string) (int, bool) {
	if at := strings.Index(text, query); at >= 0 {
		if at == 0 || strings.Contains(text, " "+query) {
			return 0, true
		}
		return 1, true
	}
	rest := []rune(strings.ReplaceAll(query, " ", ""))
	for _, r := range text {
		if len(rest) > 0 && r == rest[0] {
			rest = rest[1:]
		}
	}
	return 2, len(rest) == 0
}

// openPalette shows the palette, empty.
func (m Model) openPalette() (tea.Model, tea.Cmd) {
	m.mode, m.paletteAt = modePalette, 0
	m.palette.SetValue("")
	m.palette.SetWidth(m.paletteWidth() - 4)
	return m, m.palette.Focus()
}

func (m *Model) closePalette() {
	m.mode = modeList
	m.palette.Blur()
}

// handlePaletteKey drives the palette. What is not a command to it is text.
func (m Model) handlePaletteKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	entries := m.entries()
	switch msg.String() {
	case "esc", "ctrl+c", "ctrl+k":
		m.closePalette()
		return m, nil
	case "enter":
		m.closePalette()
		if m.paletteAt < len(entries) {
			return entries[m.paletteAt].run(m)
		}
		return m, nil
	case "up", "ctrl+p", "shift+tab":
		m.movePalette(-1)
		return m, nil
	case "down", "ctrl+n", "tab":
		m.movePalette(1)
		return m, nil
	}
	return m.typeInPalette(msg)
}

// typeInPalette hands text to the input, and goes back to the best match when
// it changed the query.
func (m Model) typeInPalette(msg tea.Msg) (tea.Model, tea.Cmd) {
	before := m.palette.Value()
	var cmd tea.Cmd
	m.palette, cmd = m.palette.Update(msg)
	if m.palette.Value() != before {
		m.paletteAt = 0
	}
	return m, cmd
}

// movePalette moves the palette's cursor, around the ends.
func (m *Model) movePalette(delta int) {
	if n := len(m.entries()); n > 0 {
		m.paletteAt = (m.paletteAt + delta + n) % n
	}
}

// paletteWidth is the width inside the palette's frame.
func (m Model) paletteWidth() int { return min(m.width-8, 64) }

// paletteRows is how many entries show at once. It does not depend on how many
// there are, so the box keeps its size while the query is typed.
func (m Model) paletteRows() int { return min(max(m.height-8, 3), 10) }

// paletteView is the palette: the input, and what matches.
func (m Model) paletteView() string {
	width, rows, t := m.paletteWidth(), m.paletteRows(), m.theme
	entries := m.entries()
	lines := []string{
		t.FilterIcon.Bold(true).Render("❯ ") + truncate(m.palette.View(), width-2),
		t.Rule.Render(strings.Repeat("─", width)),
	}
	first := min(max(m.paletteAt-rows+1, 0), max(len(entries)-rows, 0))
	for i := first; i < min(first+rows, len(entries)); i++ {
		lines = append(lines, m.entryView(entries[i], i == m.paletteAt, width))
	}
	if len(entries) == 0 {
		lines = append(lines, t.Empty.Render(m.s.PaletteEmpty))
	}
	for len(lines) < rows+2 {
		lines = append(lines, "")
	}
	for i := range lines {
		lines[i] = pad(truncate(lines[i], width), width)
	}
	return t.Box.Render(strings.Join(lines, "\n"))
}

func (m Model) entryView(e entry, selected bool, width int) string {
	t := m.theme
	bar, title, hint := t.Quiet, t.Detail, t.PartyFade
	l, pointer := line{}, " "
	if selected {
		l.bg, pointer = t.Selected, "▌"
		bar, title, hint = t.FilterIcon, t.TitleOn, t.Key
	}
	right := truncate(e.hint, width/3)
	l.cell(bar, pointer, 2)
	l.cell(title, e.title, width-2-ansi.StringWidth(right)-1)
	l.add(hint, right+" ")
	return l.b.String()
}

// jumpKey reports which way a key moves between sections, if it does.
func (m Model) jumpKey(msg fmt.Stringer) int {
	switch {
	case key.Matches(msg, m.keys.NextGroup):
		return 1
	case key.Matches(msg, m.keys.PrevGroup):
		return -1
	default:
		return 0
	}
}

// undoHide puts back what was hidden last.
func (m Model) undoHide() (tea.Model, tea.Cmd) {
	i := slices.IndexFunc(m.prs, func(pr gh.PR) bool { return pr.Key() == m.lastHidden })
	if i < 0 || !m.isHidden(m.prs[i]) {
		m.setFlash(m.s.NothingToUndo)
		return m, nil
	}
	pr := m.prs[i]
	m.toggleHidden(pr)
	m.lastHidden = ""
	m.recompute()
	m.jumpTo(pr)
	cmd := m.moved()
	return m, tea.Batch(cmd, m.saveStateCmd())
}
