package ui

import (
	"cmp"
	"image/color"
	"slices"

	"github.com/kanywst/prpr/internal/gh"
)

// nextLabel names a next move in the list. It has to fit nextWidth cells.
func nextLabel(n gh.Next, s Strings) string {
	switch n {
	case gh.NextReview:
		return s.NextReview
	case gh.NextReReview:
		return s.NextReReview
	case gh.NextAssigned:
		return s.NextAssigned
	case gh.NextFixChecks:
		return s.NextFixChecks
	case gh.NextRebase:
		return s.NextRebase
	case gh.NextAddress:
		return s.NextAddress
	case gh.NextThreads:
		return s.NextThreads
	case gh.NextMerge:
		return s.NextMerge
	case gh.NextLanding:
		return s.NextLanding
	case gh.NextChecks:
		return s.NextChecks
	case gh.NextReviewers:
		return s.NextReviewers
	case gh.NextBlocked:
		return s.NextBlocked
	case gh.NextStacked:
		return s.NextStacked
	case gh.NextMaintainer:
		return s.NextMaintainer
	case gh.NextAuthor:
		return s.NextAuthor
	case gh.NextDraft:
		return s.NextDraft
	default:
		return ""
	}
}

// nextColor is the color of the move's lane, or, dimmed, nothing at all when it
// is somebody else's.
func (t Theme) nextColor(n gh.Next) color.Color {
	if !n.Yours() {
		return t.Dim
	}
	return t.laneColor(laneOf(n))
}

// facts is what is known about a pull request beyond its own fields: how it
// relates to the viewer, to the rest of the list, and to the last refresh.
type facts struct {
	me      string
	next    gh.Next
	parent  int // the pull request it is stacked on, or 0
	stale   bool
	arrived bool
	changed bool
}

// facts looks pr up in the model's marks.
func (m Model) facts(pr gh.PR) facts {
	parent := m.stacks[pr.Key()]
	return facts{
		me:      m.me,
		next:    pr.Next(m.me, parent != 0),
		parent:  parent,
		stale:   pr.Stale(m.now),
		arrived: m.arrived[pr.Key()],
		changed: m.changed[pr.Key()],
	}
}

// matches reports whether pr passes the current filter.
func (m Model) matches(pr gh.PR) bool { return matchesQuery(pr, m.filter.Value(), m.facts(pr)) }

// turns counts what waits on the viewer, by what it asks for.
type turns struct{ review, fix, merge int }

func (t turns) total() int { return t.review + t.fix + t.merge }

// onViewer reports whether the header counts pr. What bots opened is left out,
// as it is from the first tab, unless it asks for the viewer by name.
func (m Model) onViewer(pr gh.PR) bool {
	return !m.isHidden(pr) && (!m.viewer().bot(pr) || pr.WaitsOn(m.me))
}

// turns counts the moves that are the viewer's.
func (m Model) turns() turns {
	var out turns
	for _, pr := range m.prs {
		if !m.onViewer(pr) {
			continue
		}
		switch laneOf(m.facts(pr).next) {
		case laneReview:
			out.review++
		case laneFix:
			out.fix++
		case laneMerge:
			out.merge++
		}
	}
	return out
}

// sortByNext puts what waits on the viewer on top. Reviews go longest-waiting
// first, since somebody is held up by each; the rest keeps the order the list
// arrived in.
func (m Model) sortByNext(prs []gh.PR) {
	rank := make(map[string]gh.Next, len(prs))
	for _, pr := range prs {
		rank[pr.Key()] = m.facts(pr).next
	}
	slices.SortStableFunc(prs, func(a, b gh.PR) int {
		ra, rb := rank[a.Key()], rank[b.Key()]
		if ra == rb && (ra == gh.NextReview || ra == gh.NextReReview) {
			return a.CreatedAt.Compare(b.CreatedAt)
		}
		return cmp.Compare(ra, rb)
	})
}
