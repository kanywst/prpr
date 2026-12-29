package ui

import (
	"fmt"
	"image/color"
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

// filterPrefix is the room the label of the filter input takes: a pill, and a
// gap.
const filterPrefix = " /  "

// minWidth and minHeight are the smallest terminal prpr will try to draw in.
const (
	minWidth  = 46
	minHeight = 12
)

// headerLines is how many rows sit above the list: the header, the tab bar, and
// the meter.
const headerLines = 3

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
	body := strings.Join([]string{
		m.headerView(mt),
		m.tabsView(mt),
		m.meterView(mt),
		m.bodyView(mt),
	}, "\n")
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

// headerGap separates the parts of the header.
const headerGap = 2

// headerView is the logo, what waits on the viewer, the watched owners, and
// the refresh status.
func (m Model) headerView(mt metrics) string {
	left := m.theme.Logo
	status := m.statusView(mt.innerW - ansi.StringWidth(left) - headerGap)
	room := mt.innerW - ansi.StringWidth(left) - ansi.StringWidth(status) - headerGap

	if turns := m.turnsView(); turns != "" && ansi.StringWidth(turns)+headerGap <= room {
		left += strings.Repeat(" ", headerGap) + turns
		room -= ansi.StringWidth(turns) + headerGap
	}
	if room > 8 && len(m.owners) > 0 {
		left += "  " + m.theme.PartyFade.Render(truncate(strings.Join(m.owners, " · "), room-headerGap))
	}
	return pad(left, mt.innerW-ansi.StringWidth(status)) + status
}

// turnSpan is one count in the header, and where it is within turnsView.
type turnSpan struct {
	lane     lane
	x, width int
	text     string
}

// turnGap separates two counts.
const turnGap = 3

// turnSpans lays out how much of each kind waits on the viewer.
func (m Model) turnSpans() []turnSpan {
	if !m.ready || m.me == "" {
		return nil
	}
	n, x := m.turns(), 0
	var out []turnSpan
	for _, part := range []struct {
		count int
		text  string
		lane  lane
	}{
		{n.review, m.s.TurnReview, laneReview},
		{n.fix, m.s.TurnFix, laneFix},
		{n.merge, m.s.TurnMerge, laneMerge},
	} {
		if part.count == 0 {
			continue
		}
		style := lipgloss.NewStyle().Bold(true).Foreground(m.theme.laneColor(part.lane))
		text := style.Render(fmt.Sprintf(part.text, part.count))
		out = append(out, turnSpan{lane: part.lane, x: x, width: ansi.StringWidth(text), text: text})
		x += ansi.StringWidth(text) + turnGap
	}
	return out
}

// turnsView counts what waits on the viewer.
func (m Model) turnsView() string {
	if !m.ready || m.me == "" {
		return ""
	}
	spans := m.turnSpans()
	if len(spans) == 0 {
		return m.theme.Party.Render("✓ ") + m.theme.Quiet.Render(m.s.TurnNone)
	}
	parts := make([]string, len(spans))
	for i, s := range spans {
		parts[i] = s.text
	}
	return strings.Join(parts, strings.Repeat(" ", turnGap))
}

// statusView is the right side of the header: what prpr is doing right now,
// and how old the list is while it is still the cached one. It fits in width
// cells, dropping the cache age first, so a long warning cannot
// push the header past the frame.
func (m Model) statusView(width int) string {
	status := m.liveStatus(width)
	if !m.cachedAt.IsZero() {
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

// meterView is the divider under the header, and at the same time how the list
// is made up: every lane takes its share of the line, in its color. While a
// refresh runs, a light travels along it.
func (m Model) meterView(mt metrics) string {
	cells := make([]color.Color, 0, mt.innerW)
	if m.tab != tabDone {
		var counts [lanes]int
		for _, pr := range m.prs {
			// Folded sections still count.
			if m.shown(pr) && m.tab.keep(pr, m.viewer()) && m.matches(pr) {
				counts[laneOf(m.facts(pr).next)]++
			}
		}
		for l, n := range shares(counts[:], mt.innerW) {
			c := m.theme.laneColor(lane(l))
			if lane(l) == laneDraft {
				c = m.theme.Line
			}
			for range n {
				cells = append(cells, c)
			}
		}
	}
	for len(cells) < mt.innerW {
		cells = append(cells, m.theme.Line)
	}
	if m.loading && m.motion {
		head := m.frame * cometStep % (mt.innerW + cometLength)
		for i := max(head-cometLength, 0); i < min(head, mt.innerW); i++ {
			cells[i] = m.theme.Text
		}
	}

	var b strings.Builder
	for start := 0; start < len(cells); {
		end := start + 1
		for end < len(cells) && cells[end] == cells[start] {
			end++
		}
		b.WriteString(lipgloss.NewStyle().Foreground(cells[start]).Render(strings.Repeat(ruleGlyph, end-start)))
		start = end
	}
	return b.String()
}

// cometStep and cometLength are how far the light on the meter moves per
// frame, and how long it is.
const (
	cometStep   = 4
	cometLength = 12
)

// shares divides width cells in proportion to counts. Whatever is there at all
// gets at least one, and the rounding lands on the largest.
func shares(counts []int, width int) []int {
	out := make([]int, len(counts))
	total, largest := 0, 0
	for i, n := range counts {
		total += n
		if n > counts[largest] {
			largest = i
		}
	}
	if total == 0 {
		return out
	}
	left := width
	for i, n := range counts {
		if n > 0 {
			out[i] = max(n*width/total, 1)
		}
		left -= out[i]
	}
	out[largest] = max(out[largest]+left, 0)
	return out
}

// tabSpan is one tab as drawn: where it starts within the row, and how wide
// it is, so that a click can be matched to it.
type tabSpan struct {
	id       tabID
	x, width int
	text     string
}

// tabGap separates two tabs.
const tabGap = 1

// tabSpans lays the tabs out in width cells. When they do not all fit, the
// leading ones give way until the active one is on screen: a tab bar that does
// not show where you are is no use.
func (m Model) tabSpans(width int) []tabSpan {
	counts, tabs := m.counts(), m.tabs()
	all := make([]tabSpan, len(tabs))
	active := 0
	for i, id := range tabs {
		label, count := id.label(m.s, m.issues), ""
		if n := counts[id]; n > 0 {
			count = " " + strconv.Itoa(n)
		}
		text := " " + m.theme.TabCount.Render(strconv.Itoa(i+1)+" ") + m.theme.TabIdle.Render(label) + m.theme.TabCount.Render(count) + " "
		if id == m.tab {
			active = i
			text = m.theme.TabActive.Render("▸ " + label + count)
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
// how many pull requests are selected and hidden.
func (m Model) tabMarks(width int) string {
	var marks []string
	if q := m.filter.Value(); q != "" && m.mode != modeFilter {
		marks = append(marks, m.theme.FilterIcon.Render("/ "+truncate(q, 20)))
	}
	// Ahead of the marks that may be cut off: it says what the agent will get.
	if n := len(m.picked()); n > 0 {
		marks = append(marks, m.icon(selectedIcon)+" "+m.theme.Quiet.Render(fmt.Sprintf(m.s.SelectedCount, n)))
	}
	if n := m.hiddenCount(); n > 0 {
		marks = append(marks, m.icon(hiddenIcon)+" "+m.theme.Quiet.Render(fmt.Sprintf(m.s.HiddenCount, n)))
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

// bodyView is the list, the detail pane, or both.
func (m Model) bodyView(mt metrics) string {
	switch {
	case mt.fullDetail:
		return m.detailPane(mt)
	case mt.stackDetail:
		return m.listView(mt) + "\n" + m.detailPane(mt)
	case mt.splitDetail:
		left, right := strings.Split(m.listView(mt), "\n"), strings.Split(m.detailPane(mt), "\n")
		for i := range left {
			left[i] += strings.Repeat(" ", splitGap) + right[i]
		}
		return strings.Join(left, "\n")
	default:
		return m.listView(mt)
	}
}

// detailPane is the detail viewport in a frame that names what it shows and how
// far down it is.
func (m Model) detailPane(mt metrics) string {
	inner, height := mt.paneW(), mt.paneH()
	title, foot, rule := "", "", m.theme.Rule
	var lines []string
	if pr, ok := m.selected(); ok {
		title = " " + m.theme.RepoTag.Render(pr.Repo) + " " +
			lipgloss.NewStyle().Bold(true).Foreground(m.theme.Lavender).Hyperlink(pr.URL).Render(fmt.Sprintf("#%d", pr.Number)) + " "
		if m.detail.TotalLineCount() > m.detail.VisibleLineCount() {
			foot = m.theme.Status.Render(fmt.Sprintf(" J/K %d%% ", int(m.detail.ScrollPercent()*100)))
		}
		lines = strings.Split(m.detail.View(), "\n")
	} else {
		lines = strings.Split(m.centered(inner, height, m.theme.Empty.Render(m.s.NothingSelected)), "\n")
	}
	edge := func(left, text, right string, before int) string {
		text = truncate(text, max(inner+2-before, 0))
		after := inner + 2 - before - ansi.StringWidth(text)
		return rule.Render(left+strings.Repeat("─", before)) + text + rule.Render(strings.Repeat("─", max(after, 0))+right)
	}

	out := make([]string, 0, height+2)
	out = append(out, edge("╭", title, "╮", 1))
	for i := range height {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		out = append(out, rule.Render("│")+" "+pad(truncate(line, inner), inner)+" "+rule.Render("│"))
	}
	out = append(out, edge("╰", foot, "╯", max(inner+1-ansi.StringWidth(foot), 0)))
	return strings.Join(out, "\n")
}

// listView renders the pull request rows, or whatever stands in for them.
func (m Model) listView(mt metrics) string {
	width := mt.listW
	switch {
	case !m.ready && m.lastErr != nil:
		return m.centered(width, mt.listH, m.theme.Error.Render(fmt.Sprintf(m.s.ErrorHint, m.lastErr)))
	case !m.ready:
		return m.centered(width, mt.listH, m.theme.Empty.Render(m.s.Loading))
	case len(m.visible) == 0 && len(m.closed) == 0:
		return m.centered(width, mt.listH, m.theme.Empty.Render(m.emptyMessage()))
	}

	// The rightmost column belongs to the scrollbar, so rows are built one
	// cell narrower than the pane.
	rowWidth := width - 1
	slots := m.slots()
	scroll := m.scrollbar(len(slots), mt.listH)

	lines := make([]string, mt.listH)
	drawn, row := -1, []string(nil)
	for i := range lines {
		if at := m.offset + i; at < len(slots) {
			switch s := slots[at]; s.kind {
			case slotHeading:
				lines[i] = m.headingView(s, rowWidth)
			case slotRow:
				if s.row != drawn {
					drawn, row = s.row, m.rowView(m.visible[s.row], s.row == m.cursor, rowWidth, m.cozy)
				}
				lines[i] = row[s.part]
			}
		}
		// Padded to the full height, so the footer never drifts and the
		// detail pane lines up.
		lines[i] = pad(truncate(lines[i], rowWidth), rowWidth) + scroll[i]
	}
	return strings.Join(lines, "\n")
}

// headingView is the line above a section: its name, how many it holds, and a
// rule to the edge.
func (m Model) headingView(s slot, width int) string {
	name := lipgloss.NewStyle().Bold(true).Foreground(s.group.color).Render(truncate(s.group.name, width/2))
	mark := " "
	if s.folded {
		mark = m.theme.PartyFade.Render("▸")
	}
	text := mark + name + m.theme.PartyFade.Render(fmt.Sprintf("  %d ", s.count))
	return text + m.theme.Rule.Render(strings.Repeat("─", max(width-ansi.StringWidth(text)-1, 0)))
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

// scrollbar renders a one-column indicator of where the viewport sits in a list
// of total lines.
func (m Model) scrollbar(total, height int) []string {
	out := make([]string, height)
	for i := range out {
		out[i] = " "
	}
	if total <= height || height == 0 {
		return out
	}

	thumb := max(height*height/total, 1)
	top := min(m.offset, total-height) * (height - thumb) / (total - height)
	for i := top; i < min(top+thumb, height); i++ {
		out[i] = m.theme.Scrollbar.Render("▐")
	}
	return out
}

// footerView is the filter input while filtering, and otherwise what just
// happened, or what the keys do, and where in the list the cursor is.
func (m Model) footerView() string {
	width := m.innerWidth()
	if m.mode == modeFilter {
		input := m.theme.pill(m.theme.Pink, "/") + " " + m.filter.View()
		hint := m.filterHint(width - filterWidth(width) - ansi.StringWidth(filterPrefix) - 3)
		return truncate(pad(input, width-ansi.StringWidth(hint)), width-ansi.StringWidth(hint)) + hint
	}

	position := ""
	if len(m.visible) > 0 {
		position = m.theme.Quiet.Render(fmt.Sprintf("%d/%d", m.cursor+1, len(m.visible)))
	}
	room := width - ansi.StringWidth(position) - 2
	if m.flash != "" {
		// Down here rather than in the header: this is where the eye goes to
		// see what a key did.
		return pad(truncate(m.theme.pill(m.theme.Lavender, m.flash), room), width-ansi.StringWidth(position)) + position
	}
	// The keys that explain and end the program always stay.
	tail := []string{m.hint(m.keys.Help), m.hint(m.keys.Quit)}
	var next gh.Next
	if pr, ok := m.selected(); ok {
		next = m.facts(pr).next
	}
	var parts []string
	hints := m.keys.hints(next)
	if m.tab == tabBots || len(m.picked()) > 0 {
		hints = append([]key.Binding{m.keys.HandOff, m.keys.Select}, hints...)
	}
	for _, b := range hints {
		more := append(slices.Clone(parts), m.hint(b))
		if ansi.StringWidth(strings.Join(append(slices.Clone(more), tail...), "  ")) > room {
			break
		}
		parts = more
	}
	left := truncate(strings.Join(append(parts, tail...), "  "), room)
	return pad(left, width-ansi.StringWidth(position)) + position
}

// hint renders one key and what it does.
func (m Model) hint(b key.Binding) string {
	return m.theme.Cap.Render(b.Help().Key) + " " + m.theme.Quiet.Render(b.Help().Desc)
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
	return truncate(m.theme.Quiet.Render(fmt.Sprintf("%d/%d", m.counts()[m.tab], m.unfilteredCount())), width)
}

// centered wraps content and places it in the middle of a width x height box.
func (m Model) centered(width, height int, content string) string {
	content = lipgloss.NewStyle().Align(lipgloss.Center).Render(lipgloss.Wrap(content, max(width, 1), ""))
	return lipgloss.Place(max(width, 1), max(height, 1), lipgloss.Center, lipgloss.Center, content)
}
