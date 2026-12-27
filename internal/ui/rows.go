package ui

import (
	"time"

	"github.com/kanywst/prpr/internal/gh"
	"github.com/kanywst/prpr/internal/state"
)

// Row is one entry of the list for something other than the interface to
// print.
type Row struct {
	PR   gh.PR
	Next gh.Next
	// Parent is the number of the pull request it is stacked on, or 0.
	Parent int
}

// Rows is the list the interface would show the viewer me under a filter
// query, in the order of the next move. Bots are part of it, as nothing else
// would show them, and what the user hid is not.
func Rows(prs []gh.PR, me, query string, st state.State, now time.Time) []Row {
	m := Model{me: me, prs: prs, now: now, hidden: st.Hidden, stacks: gh.Stacks(prs)}
	kept := make([]gh.PR, 0, len(prs))
	for _, pr := range prs {
		if !m.isHidden(pr) && matchesQuery(pr, query, m.facts(pr)) {
			kept = append(kept, pr)
		}
	}
	m.sortByNext(kept)
	out := make([]Row, len(kept))
	for i, pr := range kept {
		f := m.facts(pr)
		out[i] = Row{PR: pr, Next: f.next, Parent: f.parent}
	}
	return out
}
