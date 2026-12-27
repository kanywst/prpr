package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

// ruleGlyph draws the horizontal dividers. It is the heavy box-drawing line
// rather than the light one: the light glyph is missing from enough terminal
// fonts that the divider silently rendered as a blank row.
const ruleGlyph = "━"

// filterPrefix labels the filter input line.
const filterPrefix = "🔍 "

// minWidth and minHeight are the smallest terminal prpr will try to draw in.
const (
	minWidth  = 46
	minHeight = 12
)

// headerLines is how many rows sit above the list: the header, the tab bar,
// the rule, and the column names.
const headerLines = 4

// View renders the whole program. Terminal-level settings (alt screen, mouse,
// focus reporting, window title, cursor) are declared here rather than at
// program construction, which is how Bubble Tea v2 wants them expressed.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.ReportFocus = true
	v.WindowTitle = m.windowTitle()
	v.Cursor = m.cursor2D()
	return v
}

// windowTitle keeps what waits on you, and the open count, visible even when prpr is in a background
// tab.
func (m Model) windowTitle() string {
	if !m.ready {
		return "prpr"
	}
	if n := m.turns().total(); n > 0 {
		return fmt.Sprintf(m.s.TurnTitle, n, len(m.prs))
	}
	return fmt.Sprintf(m.s.OpenCount, len(m.prs))
}

// cursor2D places the real terminal cursor inside the filter input, and hides
// it everywhere else.
func (m Model) cursor2D() *tea.Cursor {
	if m.mode != modeFilter {
		return nil
	}
	c := m.filter.Cursor()
	if c == nil {
		return nil
	}
	c.X = m.filterCursorX()
	// The margin, then the filter's own label.
	c.X += margin + ansi.StringWidth(filterPrefix)
	c.Y += m.height - 1
	return c
}

// filterCursorX is the cell the cursor sits on within the filter input.
//
// textinput places its cursor by rune count and ignores how far its text has
// scrolled, which puts the cursor short by one cell per wide rune (CJK, emoji)
// and off the text once it scrolls. Its scroll offset is private, so recover
// it from what the input draws: the leftmost start from which the value reads
// as the drawn text. For anything but long runs of one repeated character
// that start is unique. The input has no prompt of its own.
func (m Model) filterCursorX() int {
	runes := []rune(m.filter.Value())
	pos := min(m.filter.Position(), len(runes))
	// The drawn window can end right at the cursor, leaving the character
	// it is in front of undrawn, so match the whole drawn text rather than
	// what follows the cursor. Trailing spaces are padding.
	drawn := strings.TrimRight(ansi.Strip(m.filter.View()), " ")
	for k := 0; k <= pos; k++ {
		x := ansi.StringWidth(string(runes[k:pos]))
		if x > m.filter.Width() || !strings.HasPrefix(string(runes[k:]), drawn) {
			continue
		}
		return x
	}
	return min(ansi.StringWidth(string(runes[:pos])), m.filter.Width())
}

// margin is the blank column on either side of everything.
const margin = 1

// render draws the screen.
func (m Model) render() string {
	if m.width < minWidth || m.height < minHeight {
		return m.tooSmallView()
	}

	mt := m.metrics()
	columnNames := ""
	if !m.cozy && !mt.fullDetail && len(m.visible) > 0 {
		columnNames = m.headerRow(mt.listW - 1)
	}
	body := strings.Join([]string{
		m.headerView(mt),
		m.tabsView(mt),
		m.ruleView(mt),
	}, "\n")
	if mt.splitDetail {
		// The detail pane starts level with the column names.
		body += "\n" + m.splitView(mt, columnNames)
	} else {
		body += "\n" + columnNames + "\n" + m.bodyView(mt)
	}
	body += "\n" + m.footerView()

	lines := strings.Split(body, "\n")
	for i := range lines {
		lines[i] = strings.Repeat(" ", margin) + lines[i]
	}
	return m.withOverlays(strings.Join(lines, "\n"))
}

// tooSmallView is what a terminal too small for the layout gets.
func (m Model) tooSmallView() string {
	msg := m.theme.Empty.Render(m.s.TooSmall)
	return lipgloss.Place(max(m.width, 1), max(m.height, 1), lipgloss.Center, lipgloss.Center, msg)
}

// headerView is the logo, what waits on the viewer, the watched owners, and
// the refresh status.
func (m Model) headerView(mt metrics) string {
	left := m.theme.Logo.Render("🌸 prpr")
	status := m.statusView(mt.innerW - ansi.StringWidth(left) - 2)
	room := mt.innerW - ansi.StringWidth(left) - ansi.StringWidth(status) - 2

	if turns := m.turnsView(); turns != "" && ansi.StringWidth(turns)+2 <= room {
		left += "  " + turns
		room -= ansi.StringWidth(turns) + 2
	}
	if room > 8 && len(m.owners) > 0 {
		left += "  " + m.theme.PartyFade.Render(truncate(strings.Join(m.owners, " · "), room-2))
	}
	return pad(left, mt.innerW-ansi.StringWidth(status)) + status
}

// turnsView counts what waits on the viewer.
func (m Model) turnsView() string {
	if !m.ready || m.me == "" {
		return ""
	}
	n := m.turns()
	if n.total() == 0 {
		return m.theme.Owners.Render("✨ " + m.s.TurnNone)
	}
	var parts []string
	for _, part := range []struct {
		count int
		text  string
		next  gh.Next
	}{
		{n.review, m.s.TurnReview, gh.NextReview},
		{n.fix, m.s.TurnFix, gh.NextFixChecks},
		{n.merge, m.s.TurnMerge, gh.NextMerge},
	} {
		if part.count > 0 {
			style := lipgloss.NewStyle().Bold(true).Foreground(m.theme.nextColor(part.next))
			parts = append(parts, style.Render(fmt.Sprintf(part.text, part.count)))
		}
	}
	return strings.Join(parts, m.theme.TabDivider.Render(" · "))
}

// statusView is the right side of the header: what prpr is doing right now,
// and how old the list is while it is still the cached one. It fits in width
// cells, dropping the cache age first, so a long notice or warning cannot
// push the header past the frame.
func (m Model) statusView(width int) string {
	status := m.liveStatus(width)
	if !m.cachedAt.IsZero() && m.flash == "" {
		cached := m.theme.StatusWarm.Render(fmt.Sprintf(m.s.Cached, humanAge(m.now.Sub(m.cachedAt), m.s)))
		if both := cached + "  " + status; ansi.StringWidth(both) <= width {
			return both
		}
	}
	return truncate(status, width)
}

// liveStatus is what prpr is doing right now, in at most width cells where it
// can choose what to give up.
func (m Model) liveStatus(width int) string {
	switch {
	case m.flash != "":
		return m.theme.Status.Render("✨ " + m.flash)
	case m.loading && !m.motion:
		return m.theme.Status.Render("⟳" + m.s.Collecting)
	case m.loading:
		return m.spinner.View() + m.theme.Status.Render(m.s.Collecting)
	case m.lastErr != nil:
		return m.theme.Error.Render(m.s.Failed)
	case !m.focused:
		return m.theme.StatusWarm.Render(m.s.Paused)
	case m.lastFetch.IsZero():
		return m.theme.Status.Render("⟳ …")
	default:
		countdown := m.theme.Status.Render("⟳ " + m.freshness())
		if warn := m.warning(); warn != "" {
			// The warning gives way before the countdown does.
			room := min(maxWarningWidth, width-ansi.StringWidth(countdown)-2)
			if room < 2 {
				return countdown
			}
			return m.theme.StatusWarm.Render(truncate(warn, room)) + "  " + countdown
		}
		return countdown
	}
}

// freshness is how old the list is. It moves in steps of ten seconds: a number
// that changes every second is the one thing on a still screen the eye cannot
// leave alone.
func (m Model) freshness() string {
	age := m.now.Sub(m.lastFetch)
	if age >= time.Minute {
		return fmt.Sprintf(m.s.AgeAgo, humanAge(age, m.s))
	}
	if tens := int(age.Seconds()) / 10 * 10; tens > 0 {
		return fmt.Sprintf(m.s.AgeAgo, fmt.Sprintf(m.s.AgeSec, tens))
	}
	return m.s.AgeNow
}

// maxWarningWidth keeps a long list of failed scopes from pushing the owner
// list out of the header entirely.
const maxWarningWidth = 36

// failed reports whether the last refresh's search of this scope failed.
func (m Model) failed(kind gh.ScopeKind, login string, issues bool) bool {
	return slices.ContainsFunc(m.outcomes, func(o gh.Outcome) bool {
		return o.Err != nil && o.Scope == gh.Scope{Kind: kind, Login: login, Issues: issues}
	})
}

// warning describes what the last refresh could not see: scopes that failed,
// or failing that, scopes that hit the page cap. Failures come first because
// they hide whole owners, where a cap only hides the oldest pull requests.
func (m Model) warning() string {
	var failed, partial []string
	var capped *gh.Outcome
	for i, o := range m.outcomes {
		switch {
		case o.Partial:
			partial = append(partial, o.Scope.String())
		case o.Err != nil && o.Scope.Issues && m.failed(o.Scope.Kind, o.Scope.Login, false):
			// An org refusing the token fails both its searches; naming it
			// once is enough.
		case o.Err != nil:
			failed = append(failed, o.Scope.String())
		case o.Truncated() && capped == nil:
			capped = &m.outcomes[i]
		}
	}
	switch {
	case m.quota.Low() && m.now.Before(m.quota.ResetAt):
		return fmt.Sprintf(m.s.WarnQuota, m.quota.ResetAt.Local().Format("15:04"))
	case len(failed) > 0:
		return fmt.Sprintf(m.s.WarnFailed, strings.Join(failed, ", "))
	case len(partial) > 0:
		return fmt.Sprintf(m.s.WarnPartial, strings.Join(partial, ", "))
	case capped != nil:
		return fmt.Sprintf(m.s.WarnCapped, capped.Scope, gh.SearchLimit, capped.Total)
	default:
		return ""
	}
}

// ruleView is the horizontal divider under the header.
func (m Model) ruleView(mt metrics) string {
	return m.theme.Rule.Render(strings.Repeat(ruleGlyph, mt.innerW))
}

// tabSpan is one tab as drawn: where it starts within the row, and how wide
// it is, so that a click can be matched to it.
type tabSpan struct {
	id       tabID
	x, width int
	text     string
}

// tabGap separates two tabs.
const tabGap = 2

// tabSpans lays the tabs out in width cells. When they do not all fit, the
// leading ones give way until the active one is on screen: a tab bar that does
// not show where you are is no use.
func (m Model) tabSpans(width int) []tabSpan {
	counts, tabs := m.counts(), m.tabs()
	all := make([]tabSpan, len(tabs))
	active := 0
	for i, id := range tabs {
		label, count := id.label(m.s, m.issues), fmt.Sprintf(" %d", counts[id])
		text := m.theme.TabCount.Render(strconv.Itoa(i+1)+" ") + m.theme.TabIdle.Render(label) + m.theme.TabCount.Render(count)
		if id == m.tab {
			active = i
			text = m.theme.TabActive.Render("▸ "+label) + m.theme.TabSelected.Render(count)
		}
		all[i] = tabSpan{id: id, text: text, width: ansi.StringWidth(text)}
	}
	first := 0
	for first < active && spansWidth(all[first:active+1]) > width {
		first++
	}
	x := 0
	out := all[first:first]
	for _, s := range all[first:] {
		if len(out) > 0 && x+s.width > width {
			break
		}
		s.x = x
		x += s.width + tabGap
		out = append(out, s)
	}
	return out
}

func spansWidth(spans []tabSpan) int {
	w := -tabGap
	for _, s := range spans {
		w += s.width + tabGap
	}
	return w
}

// tabMarks is the right end of the tab row: the order, the active filter, and
// how many pull requests are hidden.
func (m Model) tabMarks(width int) string {
	var marks []string
	if q := m.filter.Value(); q != "" && m.mode != modeFilter {
		marks = append(marks, m.theme.FilterIcon.Render("🔍 "+truncate(q, 20)))
	}
	if n := m.hiddenCount(); n > 0 {
		marks = append(marks, m.theme.Owners.Render(hiddenIcon+" "+fmt.Sprintf(m.s.HiddenCount, n)))
	}
	if m.order != m.defaultOrder {
		marks = append(marks, m.theme.FilterIcon.Render("↕ "+m.order.label(m.s)))
	}
	// The marks give way to the tabs: they take at most half the row.
	return truncate(strings.Join(marks, "  "), width/2)
}

// tabsRoom is how much of the tab row the tabs themselves get.
func (m Model) tabsRoom(mt metrics) int {
	if w := ansi.StringWidth(m.tabMarks(mt.innerW)); w > 0 {
		return mt.innerW - w - 1
	}
	return mt.innerW
}

// tabsView is the tab bar, with a live count per tab.
func (m Model) tabsView(mt metrics) string {
	room := m.tabsRoom(mt)
	spans := m.tabSpans(room)
	parts := make([]string, len(spans))
	for i, s := range spans {
		parts[i] = s.text
	}
	left := truncate(strings.Join(parts, strings.Repeat(" ", tabGap)), room)
	if len(spans) < len(m.tabs()) && ansi.StringWidth(left)+2 <= room {
		left += m.theme.TabCount.Render(" …")
	}
	right := m.tabMarks(mt.innerW)
	return pad(left, mt.innerW-ansi.StringWidth(right)) + right
}

// splitView is the list with the detail pane beside it.
func (m Model) splitView(mt metrics, columnNames string) string {
	left := strings.Split(pad(columnNames, mt.listW)+"\n"+m.listView(mt, mt.listW), "\n")
	right := strings.Split(m.detailPane(mt.detailH, mt.detailW), "\n")
	for i := range left {
		line := ""
		if i < len(right) {
			line = right[i]
		}
		left[i] = pad(left[i], mt.listW) + " " + m.theme.Rule.Render("│") + " " + line
	}
	return strings.Join(left, "\n")
}

// bodyView is the list, the detail pane, or one above the other.
func (m Model) bodyView(mt metrics) string {
	switch {
	case mt.fullDetail:
		return m.detailPane(mt.detailH, mt.innerW)
	case mt.stackDetail:
		return m.listView(mt, mt.innerW) + "\n" + m.ruleView(mt) + "\n" + m.detailPane(mt.detailH, mt.innerW)
	default:
		return m.listView(mt, mt.innerW)
	}
}

// detailPane renders the scrollable detail viewport.
func (m Model) detailPane(height, width int) string {
	if _, ok := m.selected(); !ok {
		return m.centered(width, height, m.theme.Empty.Render(m.s.NothingSelected))
	}
	return m.detail.View()
}

// listView renders the pull request rows, or whatever stands in for them.
func (m Model) listView(mt metrics, width int) string {
	switch {
	case !m.ready && m.lastErr != nil:
		return m.centered(width, mt.listH, m.theme.Error.Render(fmt.Sprintf(m.s.ErrorHint, m.lastErr)))
	case !m.ready:
		return m.centered(width, mt.listH, m.theme.Empty.Render(m.s.Loading))
	case len(m.visible) == 0:
		return m.centered(width, mt.listH, m.theme.Empty.Render(m.emptyMessage()))
	}

	// The rightmost column belongs to the scrollbar, so rows are built one
	// cell narrower than the pane.
	rowWidth := width - 1

	lines := make([]string, 0, mt.listH)
	end := min(m.offset+mt.rows, len(m.visible))
	for i := m.offset; i < end; i++ {
		lines = append(lines, m.rowView(m.visible[i], i == m.cursor, rowWidth, m.cozy)...)
		if m.cozy && i < end-1 {
			lines = append(lines, "")
		}
	}

	// Pad to the full list height so the footer never drifts, and so a split
	// layout lines up with the detail pane.
	for len(lines) < mt.listH {
		lines = append(lines, "")
	}
	lines = lines[:mt.listH]

	scroll := m.scrollbar(mt, len(lines))
	for i := range lines {
		lines[i] = pad(truncate(lines[i], rowWidth), rowWidth) + scroll[i]
	}
	return strings.Join(lines, "\n")
}

// emptyMessage is what an empty tab says, which depends on why it is empty.
func (m Model) emptyMessage() string {
	if m.filter.Value() != "" {
		return m.s.EmptyFilter
	}
	switch m.tab {
	case tabMine:
		return m.s.EmptyMine
	case tabReview:
		if m.issues {
			return m.s.EmptyYourTurn
		}
		return m.s.EmptyReview
	case tabIssues:
		return m.s.EmptyIssues
	case tabElsewhere:
		return m.s.EmptyElsewhere
	case tabDraft:
		return m.s.EmptyDraft
	case tabBots:
		return m.s.EmptyBots
	case tabDone:
		return m.s.EmptyDone
	default:
		return m.s.EmptyAll
	}
}

// scrollbar renders a one-column indicator of where the viewport sits.
func (m Model) scrollbar(mt metrics, height int) []string {
	out := make([]string, height)
	for i := range out {
		out[i] = " "
	}
	if len(m.visible) <= mt.rows || height == 0 {
		return out
	}

	thumb := max(height*mt.rows/len(m.visible), 1)
	span := max(len(m.visible)-mt.rows, 1)
	top := m.offset * (height - thumb) / span
	for i := top; i < min(top+thumb, height); i++ {
		out[i] = m.theme.Scrollbar.Render("▐")
	}
	return out
}

// footerView is the filter input while filtering, and otherwise what the keys
// do and where in the list the cursor is.
func (m Model) footerView() string {
	width := m.innerWidth()
	if m.mode == modeFilter {
		input := m.theme.FilterIcon.Render(filterPrefix) + m.filter.View()
		hint := m.filterHint(width - filterWidth(width) - ansi.StringWidth(filterPrefix) - 2)
		return truncate(pad(input, width-ansi.StringWidth(hint)), width-ansi.StringWidth(hint)) + hint
	}

	position := ""
	if len(m.visible) > 0 {
		position = m.theme.Owners.Render(fmt.Sprintf("%d/%d", m.cursor+1, len(m.visible)))
	}
	room := width - ansi.StringWidth(position) - 2
	// The two keys that explain and end the program always stay.
	tail := []string{m.hint(m.keys.Help), m.hint(m.keys.Quit)}
	var parts []string
	for _, b := range m.keys.hints() {
		next := append(slices.Clone(parts), m.hint(b))
		if ansi.StringWidth(strings.Join(append(slices.Clone(next), tail...), "  ")) > room {
			break
		}
		parts = next
	}
	left := truncate(strings.Join(append(parts, tail...), "  "), room)
	return pad(left, width-ansi.StringWidth(position)) + position
}

// hint renders one key and what it does.
func (m Model) hint(b key.Binding) string {
	return m.theme.Key.Render(b.Help().Key) + " " + m.theme.Owners.Render(b.Help().Desc)
}

// filterWidth is how much of the footer the filter input gets, leaving the
// rest to the hint.
func filterWidth(width int) int { return max(width*3/5-ansi.StringWidth(filterPrefix), 10) }

// filterHint is what the last word could become, or failing that, how much the
// filter lets through.
func (m Model) filterHint(width int) string {
	if options := completions(m.filter.Value()); len(options) > 0 {
		return truncate(m.theme.Key.Render("⇥ "+options[0])+
			m.theme.PartyFade.Render(" "+strings.Join(options[1:], " ")), width)
	}
	return truncate(m.theme.Owners.Render(fmt.Sprintf("%d/%d", len(m.visible), m.unfilteredCount())), width)
}

// centered wraps content and places it in the middle of a width x height box.
func (m Model) centered(width, height int, content string) string {
	content = lipgloss.NewStyle().Align(lipgloss.Center).Render(lipgloss.Wrap(content, max(width, 1), ""))
	return lipgloss.Place(max(width, 1), max(height, 1), lipgloss.Center, lipgloss.Center, content)
}
