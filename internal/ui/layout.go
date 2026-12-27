package ui

import (
	"image/color"
	"maps"
	"slices"

	"github.com/kanywst/prpr/internal/gh"
)

// lane is a section of the list: pull requests that ask the same kind of thing
// of the viewer.
type lane int

const (
	laneReview lane = iota
	laneFix
	laneMerge
	laneWaiting
	laneDraft
	lanes
)

// laneOf is the section a move belongs to. The moves are ordered so that every
// lane is one unbroken run of the list.
func laneOf(n gh.Next) lane {
	switch n {
	case gh.NextReview, gh.NextReReview, gh.NextAssigned:
		return laneReview
	case gh.NextFixChecks, gh.NextRebase, gh.NextAddress, gh.NextThreads:
		return laneFix
	case gh.NextMerge:
		return laneMerge
	case gh.NextDraft:
		return laneDraft
	default:
		return laneWaiting
	}
}

func (l lane) label(s Strings) string {
	switch l {
	case laneReview:
		return s.LaneReview
	case laneFix:
		return s.LaneFix
	case laneMerge:
		return s.LaneMerge
	case laneDraft:
		return s.LaneDraft
	default:
		return s.LaneWaiting
	}
}

// laneColor is what a lane is drawn in, wherever it shows up: its heading, its
// share of the meter, and the bar on the selected row.
func (t Theme) laneColor(l lane) color.Color {
	switch l {
	case laneReview:
		return t.Peach
	case laneFix:
		return t.Rose
	case laneMerge:
		return t.Mint
	case laneWaiting:
		return t.Lavender
	default:
		return t.Dim
	}
}

// group is the section of the list a pull request is drawn in.
type group struct {
	name  string
	color color.Color
}

// grouped reports whether the list is drawn in sections. The orders by time
// run across every section, and the done tab has none.
func (m Model) grouped() bool {
	return m.tab != tabDone && (m.order == sortNext || m.order == sortRepo)
}

func (m Model) groupOf(pr gh.PR) group {
	switch {
	case m.pinned[pr.Key()]:
		return group{m.s.LanePinned, m.theme.Pink}
	case m.order == sortRepo:
		return group{pr.Repo, m.theme.Sky}
	default:
		l := laneOf(m.facts(pr).next)
		return group{l.label(m.s), m.theme.laneColor(l)}
	}
}

// slotKind is what a line of the list holds.
type slotKind int

const (
	slotBlank slotKind = iota
	slotHeading
	slotRow
)

// slot is one terminal line of the whole list, drawn or scrolled off. Drawing,
// scrolling and clicking all go through the same slots, so they cannot disagree
// about what is where.
type slot struct {
	kind slotKind
	// row is the index into visible, and for a heading that of the first pull
	// request under it. part is which line of the row this is.
	row, part int
	group     group
	count     int
	folded    bool
}

// closedGroup is a folded section, and the index into visible it comes before.
type closedGroup struct {
	group group
	count int
	at    int
}

// foldAway takes the pull requests of folded sections out of the visible list.
func (m *Model) foldAway() {
	m.closed = nil
	if len(m.folded) == 0 || !m.grouped() {
		return
	}
	open := make([]gh.PR, 0, len(m.visible))
	for _, pr := range m.visible {
		g := m.groupOf(pr)
		if !m.folded[g.name] {
			open = append(open, pr)
			continue
		}
		if n := len(m.closed); n == 0 || m.closed[n-1].group.name != g.name {
			m.closed = append(m.closed, closedGroup{group: g, at: len(open)})
		}
		m.closed[len(m.closed)-1].count++
	}
	m.visible = open
}

// toggleFold folds a section, or unfolds it. A cursor inside the folded one
// moves to what comes after it, or to the last row when nothing does.
func (m *Model) toggleFold(name string) {
	pr, ok := m.selected()
	inside := ok && !m.folded[name] && m.groupOf(pr).name == name
	if m.folded[name] {
		m.folded = without(m.folded, name)
	} else {
		folded := make(map[string]bool, len(m.folded)+1)
		maps.Copy(folded, m.folded)
		folded[name] = true
		m.folded = folded
	}
	m.recompute()
	for _, c := range m.closed {
		if inside && c.group.name == name {
			m.cursor = c.at
			m.clampCursor()
			m.syncDetail()
		}
	}
}

// foldKey folds the section the cursor is in. The cursor cannot rest on a
// folded one, so with anything folded the same key opens everything again.
func (m *Model) foldKey() {
	if !m.grouped() {
		return
	}
	if len(m.closed) > 0 {
		m.folded = nil
		m.recompute()
		return
	}
	if pr, ok := m.selected(); ok {
		m.toggleFold(m.groupOf(pr).name)
	}
}

// slots lays the visible list out, one entry per line.
func (m Model) slots() []slot {
	height := m.rowHeight()
	out := make([]slot, 0, len(m.visible)*height+2*int(lanes))
	grouped, heading, closed := m.grouped(), -1, m.closed
	gap := func() {
		if len(out) > 0 {
			out = append(out, slot{kind: slotBlank})
		}
	}
	// shut draws the folded sections that come before row i.
	shut := func(i int) {
		for len(closed) > 0 && closed[0].at <= i {
			gap()
			out = append(out, slot{kind: slotHeading, row: i, group: closed[0].group, count: closed[0].count, folded: true})
			closed = closed[1:]
			heading = -1
		}
	}
	for i, pr := range m.visible {
		shut(i)
		if grouped {
			if g := m.groupOf(pr); heading < 0 || out[heading].group.name != g.name {
				gap()
				heading = len(out)
				out = append(out, slot{kind: slotHeading, row: i, group: g})
			}
			out[heading].count++
		}
		for part := range height {
			out = append(out, slot{kind: slotRow, row: i, part: part})
		}
	}
	shut(len(m.visible))
	return out
}

// clampCursor keeps the cursor and the scroll offset inside the list. The
// offset counts lines, not pull requests.
func (m *Model) clampCursor() {
	if len(m.visible) == 0 {
		// Folded headings can still fill more than the screen.
		m.cursor = 0
		m.offset = min(max(m.offset, 0), max(len(m.closed)*2-1-m.metrics().listH, 0))
		return
	}
	m.cursor = min(max(m.cursor, 0), len(m.visible)-1)

	slots, height := m.slots(), m.metrics().listH
	first := 0
	for i, s := range slots {
		if s.kind == slotRow && s.row == m.cursor {
			first = i
			break
		}
	}
	last := first + m.rowHeight() - 1
	if first > 0 && slots[first-1].kind == slotHeading && !slots[first-1].folded {
		// The first of a section brings its heading along.
		first--
	}
	around := max(min(scrollMargin*m.rowHeight(), (height-(last-first+1))/2), 0)
	m.offset = min(m.offset, first-around)
	m.offset = max(m.offset, last-height+1+around)
	switch {
	case m.cursor == 0 && last < height:
		// Folded headings above the first row, or below the last, can only be
		// reached from there.
		m.offset = 0
	case m.cursor == len(m.visible)-1 && len(slots)-first <= height:
		m.offset = len(slots)
	}
	m.offset = min(max(m.offset, 0), max(len(slots)-height, 0))
	// Never start on the lower half of a row, or on a gap. The cursor's own
	// first line stops this before it gets past it.
	for m.offset < first && (slots[m.offset].kind == slotBlank || slots[m.offset].part > 0) {
		m.offset++
	}
}

// jumpGroup moves the cursor to the first row of the section delta away. Going
// back from the middle of one goes to its top first.
func (m *Model) jumpGroup(delta int) {
	var tops []int
	for _, s := range m.slots() {
		if s.kind == slotHeading && !s.folded {
			tops = append(tops, s.row)
		}
	}
	if len(tops) == 0 {
		tops = []int{0, len(m.visible) - 1}
	}
	if delta > 0 {
		for _, top := range tops {
			if top > m.cursor {
				m.cursor = top
				return
			}
		}
		return
	}
	for i := len(tops) - 1; i >= 0; i-- {
		if tops[i] < m.cursor {
			m.cursor = tops[i]
			return
		}
	}
}

// page moves the cursor a screenful, in lines: headings take their share of the
// screen as well.
func (m *Model) page(delta int) {
	slots := m.slots()
	at := 0
	for i, s := range slots {
		if s.kind == slotRow && s.row == m.cursor {
			at = i
			break
		}
	}
	target := min(max(at+delta*(m.metrics().listH-m.rowHeight()), 0), len(slots))
	to := m.cursor + delta
	for i, s := range slots {
		if s.kind != slotRow {
			continue
		}
		if delta > 0 && i <= target {
			to = max(to, s.row)
		}
		if delta < 0 && i >= target {
			to = min(to, s.row)
		}
	}
	m.cursor = to
}

// jumpLane goes to the first pull request of a lane that the header counts.
func (m *Model) jumpLane(l lane) {
	wanted := func(pr gh.PR) bool { return m.onViewer(pr) && laneOf(m.facts(pr).next) == l }
	if m.tab != tabDone {
		if i := slices.IndexFunc(m.visible, wanted); i >= 0 {
			m.cursor = i
			return
		}
	}
	prs := slices.Clone(m.prs)
	m.sortByNext(prs)
	if i := slices.IndexFunc(prs, wanted); i >= 0 {
		m.jumpTo(prs[i])
	}
}

// jumpTo puts the cursor on pr, unfolding, and then leaving the tab and the
// filter, only when that is what it takes.
func (m *Model) jumpTo(pr gh.PR) {
	find := func() bool {
		i := slices.IndexFunc(m.visible, func(p gh.PR) bool { return p.Key() == pr.Key() })
		if i >= 0 {
			m.cursor = i
		}
		return i >= 0
	}
	if m.tab != tabDone {
		if find() {
			return
		}
		m.folded = nil
		m.recompute()
		if find() {
			return
		}
	}
	m.tab, m.cursor, m.offset, m.folded = tabAll, 0, 0, nil
	if m.viewer().bot(pr) {
		m.tab = tabBots
	}
	m.filter.SetValue("")
	m.recompute()
	find()
}
