package ui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/kanywst/prpr/internal/gh"
)

// sortOrder is how the visible list is ordered. The zero value is the order
// the fetcher returns: most recently updated first.
type sortOrder int

const (
	sortUpdated sortOrder = iota
	// sortOldest puts the longest-open pull requests on top, which is where
	// the forgotten ones are.
	sortOldest
	// sortRepo groups pull requests by repository, keeping the updated order
	// inside each one.
	sortRepo
	// sortNext puts what waits on the viewer on top. It is what prpr starts
	// in unless the config file says otherwise.
	sortNext
	sortOrders
)

// ParseSort resolves the sort setting of the config file.
func ParseSort(s string) sortOrder {
	switch s {
	case "updated":
		return sortUpdated
	case "oldest":
		return sortOldest
	case "repo":
		return sortRepo
	default:
		return sortNext
	}
}

// next is the order the sort key cycles to.
func (o sortOrder) next() sortOrder { return (o + 1) % sortOrders }

// label names the order for the tab row.
func (o sortOrder) label(s Strings) string {
	switch o {
	case sortOldest:
		return s.SortOldest
	case sortRepo:
		return s.SortRepo
	case sortNext:
		return s.SortNext
	default:
		return s.SortUpdated
	}
}

// sort reorders prs in place, for the orders that need only the pull requests
// themselves; Model.sortByNext does the other. It is stable, so ties keep the updated order
// the list arrived in.
func (o sortOrder) sort(prs []gh.PR) {
	switch o {
	case sortOldest:
		slices.SortStableFunc(prs, func(a, b gh.PR) int {
			// A missing creation time is not old; keep it out of the top.
			if az, bz := a.CreatedAt.IsZero(), b.CreatedAt.IsZero(); az != bz {
				if az {
					return 1
				}
				return -1
			}
			return a.CreatedAt.Compare(b.CreatedAt)
		})
	case sortRepo:
		// Owner and repository names are case-insensitive on GitHub, so
		// Zeta/app belongs after alpha/app.
		slices.SortStableFunc(prs, func(a, b gh.PR) int {
			return cmp.Or(
				cmp.Compare(strings.ToLower(a.Repo), strings.ToLower(b.Repo)),
				cmp.Compare(a.Repo, b.Repo),
			)
		})
	}
}
