package ui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

// Widths of the columns that do not depend on the list.
const (
	pointerWidth = 2
	markWidth    = 3 // 🆕, 🔔 or 🙈, and a gap
	iconWidth    = 3 // one state glyph and a gap
	nextWidth    = 11
	ageWidth     = 5
	diffWidth    = 12
	msgsWidth    = 5
)

// columns is the resolved width of every column of the list, gap included. A
// width of 0 means the column is not shown. Only the title stretches.
type columns struct {
	num, next, title, author, diff, msgs, repo int
	// fullRepo is set when there is room for owner/name rather than name.
	fullRepo bool
}

// columnsFor fits the columns into width cells, dropping the least telling
// ones first as it narrows. Columns are only as wide as what is in them.
func (m Model) columnsFor(width int) columns {
	c := columns{fullRepo: width >= 100}
	for _, pr := range m.visible {
		c.num = max(c.num, len(fmt.Sprintf("#%d", pr.Number)))
		c.author = max(c.author, ansi.StringWidth(pr.Author))
		c.repo = max(c.repo, ansi.StringWidth(repoLabel(pr, c.fullRepo)))
	}
	c.num = max(c.num, 4) + 1
	c.next = nextWidth
	if width < 60 {
		c.repo = 0
	} else {
		limit := 14
		if c.fullRepo {
			limit = 26
		}
		c.repo = min(max(c.repo, ansi.StringWidth(m.s.ColRepo)), limit) + 1
	}
	if width < 96 {
		c.author = 0
	} else {
		c.author = min(max(c.author, ansi.StringWidth(m.s.ColAuthor)), 14) + 1
	}
	if width >= 112 {
		c.diff, c.msgs = diffWidth, msgsWidth
	}
	fixed := pointerWidth + markWidth + iconSlots*iconWidth + ageWidth +
		c.num + c.next + c.author + c.diff + c.msgs + c.repo
	c.title = max(width-fixed, 4)
	return c
}

// repoLabel is the repository as the list names it.
func repoLabel(pr gh.PR, full bool) string {
	if full {
		return pr.Repo
	}
	return pr.Name()
}

// line builds one line of the list out of colored cells. Every cell, gaps
// included, carries the background itself: a background put around cells that
// are already styled ends at the first one's reset.
type line struct {
	b  strings.Builder
	bg color.Color
}

func (l *line) add(style lipgloss.Style, text string) {
	if text == "" {
		return
	}
	if l.bg != nil {
		style = style.Background(l.bg)
	}
	l.b.WriteString(style.Render(text))
}

// cell adds text cut and padded to exactly width cells, the last one blank.
func (l *line) cell(style lipgloss.Style, text string, width int) {
	if width <= 0 {
		return
	}
	l.add(style, pad(truncate(text, width-1), width))
}

// right is cell with the text against the right edge.
func (l *line) right(style lipgloss.Style, text string, width int) {
	if width <= 0 {
		return
	}
	text = truncate(text, width)
	l.add(style, strings.Repeat(" ", width-ansi.StringWidth(text))+text)
}

// headerRow names the columns.
func (m Model) headerRow(width int) string {
	c, dim := m.columnsFor(width), lipgloss.NewStyle().Foreground(m.theme.Dim)
	var l line
	l.add(dim, strings.Repeat(" ", pointerWidth+markWidth+iconSlots*iconWidth))
	l.cell(dim, "#", c.num)
	l.cell(dim, m.s.ColNext, c.next)
	l.cell(dim, m.s.ColTitle, c.title)
	l.cell(dim, m.s.ColAuthor, c.author)
	l.right(dim, m.s.ColDiff, c.diff-1)
	if c.diff > 0 {
		l.add(dim, " ")
	}
	l.right(dim, m.s.ColComments, c.msgs-1)
	if c.msgs > 0 {
		l.add(dim, " ")
	}
	l.cell(dim, m.s.ColRepo, c.repo)
	l.right(dim, m.s.ColAge, ageWidth)
	return l.b.String()
}

// mark is what the row carries in front of its state: that it is hidden, new,
// changed or pinned.
func (m Model) mark(pr gh.PR) string {
	icon := ""
	switch {
	case m.isHidden(pr):
		icon = hiddenIcon
	case m.arrived[pr.Key()]:
		icon = arrivedIcon
	case m.changed[pr.Key()]:
		icon = changedIcon
	case m.pinned[pr.Key()]:
		icon = pinnedIcon
	}
	if m.textIcons {
		return textIcons[icon]
	}
	return icon
}

// iconColor colors the text glyphs like the emoji they stand in for; emoji
// ignore it.
func (t Theme) iconColor(icon string) color.Color {
	switch icon {
	case "✓", "ok":
		return t.Mint
	case "✗", "ch", "!":
		return t.Rose
	case "~", "rv", "*":
		return t.Peach
	case "+":
		return t.Sky
	default:
		return t.Dim
	}
}

// rowView renders one pull request, as one line or, in the cozy density, two.
func (m Model) rowView(pr gh.PR, selected bool, width int, cozy bool) []string {
	t, c, f := m.theme, m.columnsFor(width), m.facts(pr)
	fg := func(col color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(col) }

	var bg color.Color
	title, quiet, pointer := fg(t.Text), fg(t.Dim), " "
	if selected {
		bg = t.Selected
		title, quiet, pointer = fg(t.Pink).Bold(true), fg(t.Subtle), "▸"
	}
	if m.isHidden(pr) && !selected {
		title = fg(t.Dim)
	}
	ageStyle := quiet
	next, nextStyle := nextLabel(f.next, m.s), fg(t.nextColor(f.next))
	at := pr.UpdatedAt
	if done, ok := m.doneAt(pr); ok {
		at = done.At
		next, nextStyle = m.s.DoneMerged, fg(t.Mint)
		if done.State == gh.StateClosed {
			next, nextStyle = m.s.DoneClosed, quiet
		}
	} else if f.stale {
		ageStyle = fg(t.Peach)
	}
	if selected && !f.next.Yours() {
		nextStyle = quiet
	}
	if f.next.Yours() {
		nextStyle = nextStyle.Bold(true)
	}

	l := line{bg: bg}
	l.cell(fg(t.Pink).Bold(true), pointer, pointerWidth)
	m.addIcon(&l, m.mark(pr), markWidth)
	for _, icon := range stateIcons(pr, m.textIcons) {
		m.addIcon(&l, icon, iconWidth)
	}
	number := fmt.Sprintf("#%d", pr.Number)
	l.add(fg(t.Lavender).Hyperlink(pr.URL), number)
	l.add(quiet, strings.Repeat(" ", max(c.num-len(number), 0)))
	l.cell(nextStyle, next, c.next)

	titleWidth := c.title
	if cozy {
		// The columns after the title move to the second line.
		titleWidth += c.author + c.diff + c.msgs + c.repo + ageWidth
	}
	if f.parent != 0 {
		up := fmt.Sprintf("↳#%d ", f.parent)
		if w := ansi.StringWidth(up); w*2 < titleWidth {
			l.add(quiet, up)
			titleWidth -= w
		}
	}
	l.cell(title, pr.Title, titleWidth)

	plus, minus := "+"+compact(pr.Additions), "-"+compact(pr.Deletions)
	comments := ""
	if pr.Comments > 0 {
		comments = compact(pr.Comments)
	}
	age := ""
	if !at.IsZero() {
		age = shortAge(m.now.Sub(at))
		if cozy {
			age = humanAge(m.now.Sub(at), m.s)
		}
	}

	if cozy {
		return []string{l.b.String(), m.secondLine(pr, bg, quiet, width, age, plus, minus)}
	}

	l.cell(quiet, pr.Author, c.author)
	if c.diff > 0 {
		if pr.IsIssue {
			plus, minus = "", ""
		}
		l.right(fg(t.Mint), plus, c.diff/2-1)
		l.right(fg(t.Rose), minus, c.diff/2)
		l.add(quiet, " ")
	}
	if c.msgs > 0 {
		l.right(quiet, comments, c.msgs-1)
		l.add(quiet, " ")
	}
	l.cell(fg(t.Sky), repoLabel(pr, c.fullRepo), c.repo)
	l.right(ageStyle, age, ageWidth)
	return []string{l.b.String()}
}

// addIcon puts a glyph in a column of its own, so that a missing one leaves a
// gap instead of pulling everything after it to the left.
func (m Model) addIcon(l *line, icon string, width int) {
	l.cell(lipgloss.NewStyle().Foreground(m.theme.iconColor(icon)), icon, width)
}

// secondLine is what the cozy density puts under the title.
func (m Model) secondLine(pr gh.PR, bg color.Color, quiet lipgloss.Style, width int, age, plus, minus string) string {
	t := m.theme
	author := pr.Author
	if author == "" {
		author = "?"
	}
	repo := truncate(pr.Repo, max(width/3, 10))
	room := width - ansi.StringWidth(repo)

	l := line{bg: bg}
	parts := line{bg: bg}
	parts.add(quiet, strings.Repeat(" ", pointerWidth+markWidth)+"👤 "+author)
	if age != "" {
		parts.add(quiet, "  ⏱ "+age)
	}
	if !pr.IsIssue {
		parts.add(quiet, "  📈 ")
		parts.add(lipgloss.NewStyle().Foreground(t.Mint), plus)
		parts.add(quiet, "/")
		parts.add(lipgloss.NewStyle().Foreground(t.Rose), minus)
	}
	parts.add(quiet, fmt.Sprintf("  💬 %d", pr.Comments))
	left := truncate(parts.b.String(), room-1)
	l.b.WriteString(left)
	l.add(quiet, strings.Repeat(" ", max(room-ansi.StringWidth(left), 0)))
	l.add(lipgloss.NewStyle().Foreground(t.Sky), repo)
	return l.b.String()
}
