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
	nextWidth    = 11
	ageWidth     = 5
	diffWidth    = 12
)

// columns is the resolved width of every column of the compact list, gap
// included. A width of 0 means the column is not shown. Only the title
// stretches.
type columns struct {
	num, next, title, author, diff, repo int
	// fullRepo is set when there is room for owner/name rather than name.
	fullRepo bool
}

// columnsFor fits the columns into width cells, dropping the least telling
// ones first as it narrows. Columns are only as wide as what is in them.
func (m Model) columnsFor(width int) columns {
	c := columns{fullRepo: width >= 100, next: nextWidth}
	for _, pr := range m.visible {
		c.num = max(c.num, len(fmt.Sprintf("#%d", pr.Number)))
		c.author = max(c.author, ansi.StringWidth(pr.Author))
		c.repo = max(c.repo, ansi.StringWidth(repoLabel(pr, c.fullRepo)))
	}
	c.num = max(c.num, 4) + 1
	if width < 60 {
		c.repo = 0
	} else {
		limit := 14
		if c.fullRepo {
			limit = 26
		}
		c.repo = min(c.repo, limit) + 1
	}
	if width < 96 {
		c.author = 0
	} else {
		c.author = min(c.author, 14) + 1
	}
	if width >= 112 {
		c.diff = diffWidth
	}
	fixed := pointerWidth + (1+iconSlots)*m.icons.width() + ageWidth +
		c.num + c.next + c.author + c.diff + c.repo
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

// mark is what the row carries in front of its state: that it is selected,
// hidden, new, changed or pinned.
func (m Model) mark(pr gh.PR) string {
	switch {
	case m.selection[pr.Key()] && m.tab != tabDone:
		return selectedIcon
	case m.isHidden(pr):
		return hiddenIcon
	case m.arrived[pr.Key()]:
		return arrivedIcon
	case m.changed[pr.Key()]:
		return changedIcon
	case m.pinned[pr.Key()]:
		return pinnedIcon
	default:
		return ""
	}
}

// iconColor is what an icon is drawn in when it is not an emoji, which brings
// colors of its own.
func (t Theme) iconColor(icon string) color.Color {
	switch icon {
	case "🟢", "✅":
		return t.Mint
	case "🔴", "🔁", conflictIcon:
		return t.Rose
	case "🟡", "👀", changedIcon:
		return t.Peach
	case arrivedIcon, issueIcon:
		return t.Sky
	case pinnedIcon, selectedIcon:
		return t.Pink
	default:
		return t.Dim
	}
}

// icon renders one icon of the current set in its color.
func (m Model) icon(icon string) string {
	return lipgloss.NewStyle().Foreground(m.theme.iconColor(icon)).Render(m.icons.draw(icon))
}

// look is how one row is dressed: its background, and the styles that depend
// on whether the cursor is on it.
type look struct {
	bg                         color.Color
	title, quiet, bar, next    lipgloss.Style
	pointer, nextText, ageText string
	age                        lipgloss.Style
}

func (m Model) lookOf(pr gh.PR, f facts, selected bool) look {
	t := m.theme
	fg := func(col color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(col) }

	k := look{title: fg(t.Text), quiet: fg(t.Dim), pointer: " "}
	if f.arrived || f.changed {
		k.title = k.title.Bold(true)
	}
	if m.isHidden(pr) {
		k.title = fg(t.Subtle)
	}
	k.next, k.nextText = fg(t.nextColor(f.next)), nextLabel(f.next, m.s)
	bar := t.laneColor(laneOf(f.next))
	if selected {
		k.bg, k.pointer = t.Selected, "▌"
		k.title, k.quiet = fg(t.Text).Bold(true), fg(t.Subtle)
		if !f.next.Yours() {
			k.next = k.quiet
		}
	}
	if f.next.Yours() {
		k.next = k.next.Bold(true)
	}
	k.age = k.quiet
	at := pr.UpdatedAt
	if done, ok := m.doneAt(pr); ok {
		at = done.At
		k.next, k.nextText, bar = fg(t.Mint), m.s.DoneMerged, t.Mint
		if done.State == gh.StateClosed {
			k.next, k.nextText, bar = k.quiet, m.s.DoneClosed, t.Pink
		}
	} else if f.stale {
		k.age = fg(t.Peach)
	}
	if !selected {
		k.bar = k.quiet
	} else {
		k.bar = fg(bar)
	}
	if !at.IsZero() {
		k.ageText = shortAge(m.now.Sub(at))
	}
	return k
}

// rowView renders one pull request, as one line or, in the cozy density, two.
func (m Model) rowView(pr gh.PR, selected bool, width int, cozy bool) []string {
	f := m.facts(pr)
	k := m.lookOf(pr, f, selected)
	if cozy {
		return []string{m.cozyMeta(pr, f, k, width), m.cozyTitle(pr, k, width)}
	}
	return []string{m.compactRow(pr, f, k, width)}
}

// compactRow is a pull request on one line, in columns.
func (m Model) compactRow(pr gh.PR, f facts, k look, width int) string {
	t, c := m.theme, m.columnsFor(width)
	fg := func(col color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(col) }

	l := line{bg: k.bg}
	l.cell(k.bar, k.pointer, pointerWidth)
	m.addIcon(&l, m.mark(pr))
	for _, icon := range stateIcons(pr) {
		m.addIcon(&l, icon)
	}
	number := fmt.Sprintf("#%d", pr.Number)
	l.add(fg(t.Lavender).Hyperlink(pr.URL), number)
	l.add(k.quiet, strings.Repeat(" ", max(c.num-len(number), 0)))
	l.cell(k.next, k.nextText, c.next)

	titleWidth := c.title
	if up := stackLabel(f) + " "; f.parent != 0 && ansi.StringWidth(up)*2 < titleWidth {
		l.add(k.quiet, up)
		titleWidth -= ansi.StringWidth(up)
	}
	l.cell(k.title, pr.Title, titleWidth)
	l.cell(k.quiet, pr.Author, c.author)
	if c.diff > 0 {
		plus, minus := diffCounts(pr)
		l.right(fg(t.Mint), plus, c.diff/2-1)
		l.right(fg(t.Rose), minus, c.diff/2)
		l.add(k.quiet, " ")
	}
	l.cell(fg(t.Sky), repoLabel(pr, c.fullRepo), c.repo)
	l.right(k.age, k.ageText, ageWidth)
	return l.b.String()
}

// cozyMeta is the first line: the repository, which is what tells apart rows
// that are titled alike, who opened it, then whatever is special about it, in
// words. Against the right edge are the next move, unless the heading above has
// already said it, and the age.
func (m Model) cozyMeta(pr gh.PR, f facts, k look, width int) string {
	t := m.theme
	fg := func(col color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(col) }

	next := k.nextText
	if m.order == sortNext && m.grouped() && !m.pinned[pr.Key()] {
		switch f.next {
		case gh.NextReview, gh.NextMerge, gh.NextDraft:
			next = ""
		}
	}
	indent := 2 * m.icons.width()
	room := width - pointerWidth - indent - ansi.StringWidth(next) - ageWidth - 2

	// Color is kept for what stands in the way; the rest is there to be found,
	// not to be looked at.
	where := line{bg: k.bg}
	number := fmt.Sprintf("#%d", pr.Number)
	name := fg(t.Sky).Bold(true)
	if m.isHidden(pr) {
		name = k.quiet
	}
	// The owner recedes, and goes first when there is no room for it.
	if ansi.StringWidth(pr.Repo+" "+number) <= room {
		where.add(k.quiet, strings.TrimSuffix(pr.Repo, pr.Name()))
	}
	where.add(name, pr.Name())
	where.add(k.quiet, " ")
	where.add(k.quiet.Hyperlink(pr.URL), number)
	left := truncate(where.b.String(), room)
	// What does not fit whole is left out, not cut.
	add := func(style lipgloss.Style, text string) {
		if text == "" || ansi.StringWidth(left)+3+ansi.StringWidth(text) > room {
			return
		}
		part := line{bg: k.bg}
		part.add(k.quiet, " · ")
		part.add(style, text)
		left += part.b.String()
	}
	if pr.Conflicts() {
		add(fg(t.Rose), m.s.StateConflict)
	}
	switch {
	case pr.IsDraft && f.next != gh.NextDraft:
		add(k.quiet, m.s.CheckDraft)
	case pr.IsDraft:
	case pr.Review == gh.ReviewApproved:
		add(fg(t.Mint), m.s.ReviewApproved)
	case pr.Review == gh.ReviewChanges:
		add(fg(t.Rose), m.s.ReviewChanges)
	}
	if f.parent != 0 {
		add(k.quiet, stackLabel(f))
	}
	if !pr.AuthoredBy(m.me) {
		add(k.quiet, pr.Author)
	}
	if plus, minus := diffCounts(pr); plus != "" {
		add(k.quiet, plus+" "+minus)
	}
	switch {
	case pr.Comments == 1:
		add(k.quiet, m.s.CommentOne)
	case pr.Comments > 1:
		add(k.quiet, fmt.Sprintf(m.s.CommentCount, pr.Comments))
	}

	l := line{bg: k.bg}
	l.cell(k.bar, k.pointer, pointerWidth)
	m.addIcon(&l, m.mark(pr))
	m.addIcon(&l, stateIcons(pr)[0])
	l.b.WriteString(left)
	l.add(k.quiet, strings.Repeat(" ", max(room-ansi.StringWidth(left), 0)+1))
	l.add(k.next, next)
	l.right(k.age, k.ageText, ageWidth)
	l.add(k.quiet, " ")
	return l.b.String()
}

// cozyTitle is the second line of the cozy density, which the title has to
// itself.
func (m Model) cozyTitle(pr gh.PR, k look, width int) string {
	indent := 2 * m.icons.width()
	l := line{bg: k.bg}
	l.cell(k.bar, k.pointer, pointerWidth)
	l.add(k.quiet, strings.Repeat(" ", indent))
	l.cell(k.title, pr.Title, width-pointerWidth-indent)
	return l.b.String()
}

// stackLabel names the pull request this one is stacked on.
func stackLabel(f facts) string { return fmt.Sprintf("↳#%d", f.parent) }

// diffCounts is the added and removed lines, or nothing for an issue.
func diffCounts(pr gh.PR) (plus, minus string) {
	if pr.IsIssue {
		return "", ""
	}
	return "+" + compact(pr.Additions), "−" + compact(pr.Deletions)
}

// addIcon puts an icon in a column of its own, so that a missing one leaves a
// gap instead of pulling everything after it to the left.
func (m Model) addIcon(l *line, icon string) {
	l.cell(lipgloss.NewStyle().Foreground(m.theme.iconColor(icon)), m.icons.draw(icon), m.icons.width())
}
