package gh

import "time"

// Next is what has to happen to a pull request before it can leave the list,
// and with that, whose move it is. The values are in the order the list puts
// them: what waits on you first, what waits on nobody last.
type Next int

// Next moves.
const (
	// NextReview is a review asked of the viewer.
	NextReview Next = iota
	// NextReReview is a review asked of the viewer again, or commits pushed
	// after the viewer requested changes.
	NextReReview
	// NextAssigned is an issue assigned to the viewer.
	NextAssigned
	// NextFixChecks, NextRebase, NextAddress and NextThreads are the viewer's
	// own pull request held up by red checks, a conflict, requested changes,
	// or review threads nobody resolved.
	NextFixChecks
	NextRebase
	NextAddress
	NextThreads
	// NextMerge is a pull request with nothing left in its way, which the
	// viewer may merge.
	NextMerge
	// NextLanding is a pull request that merges by itself: queued, or set to
	// auto-merge.
	NextLanding
	// NextChecks is waiting on checks that are still running.
	NextChecks
	// NextReviewers is waiting on somebody else's review.
	NextReviewers
	// NextBlocked looks ready, but a rule of the repository holds it back.
	NextBlocked
	// NextStacked is waiting on the pull request it is stacked on.
	NextStacked
	// NextMaintainer is ready, in a repository the viewer cannot merge in.
	NextMaintainer
	// NextAuthor is waiting on its author, who is not the viewer.
	NextAuthor
	// NextNone is an issue nobody asked the viewer to look at.
	NextNone
	// NextDraft is not ready for anyone yet.
	NextDraft
)

// nextNames are the names scripts see. They are part of the output format of
// prpr list, so they stay as they are whatever the interface calls a move.
var nextNames = [...]string{
	NextReview: "review", NextReReview: "re-review", NextAssigned: "assigned",
	NextFixChecks: "fix-checks", NextRebase: "rebase", NextAddress: "address-review", NextThreads: "resolve-threads",
	NextMerge: "merge", NextLanding: "landing", NextChecks: "wait-checks", NextReviewers: "wait-review",
	NextBlocked: "blocked", NextStacked: "stacked", NextMaintainer: "wait-maintainer", NextAuthor: "wait-author",
	NextNone: "none", NextDraft: "draft",
}

// String is the name of the move.
func (n Next) String() string { return nextNames[n] }

// Yours reports whether the move is the viewer's.
func (n Next) Yours() bool { return n <= NextMerge }

// Next works out the next move on a pull request for the viewer me. stacked
// says it targets the branch of another open pull request.
//
// The first rule that fits decides, so everything has exactly one next move.
func (p PR) Next(me string, stacked bool) Next {
	mine := p.Mine(me)
	switch {
	case p.IsIssue && p.AssignedTo(me):
		return NextAssigned
	case p.IsIssue:
		return NextNone
	case p.WaitsOn(me) && p.MyReview != ReviewNone:
		return NextReReview
	case p.WaitsOn(me):
		return NextReview
	case p.IsDraft:
		return NextDraft
	case !mine && p.MyReview == ReviewChanges && p.MyReviewStale:
		return NextReReview
	case p.Queued && !p.QueueFailed:
		return NextLanding
	case !mine && p.MyReview == ReviewChanges:
		// Without review requirements GitHub gives no decision, and the
		// changes the viewer asked for would go unnoticed below.
		return NextAuthor
	}

	if move, held := p.heldUp(); held {
		if mine {
			return move
		}
		return NextAuthor
	}

	switch {
	case p.AutoMerge:
		return NextLanding
	case p.Check == CheckPending || p.Check == CheckExpected:
		return NextChecks
	case p.Review == ReviewRequired, p.Review == ReviewNone && len(p.Reviewers) > 0:
		return NextReviewers
	case mine && p.Threads > 0:
		return NextThreads
	case stacked:
		return NextStacked
	case p.Blocked:
		return NextBlocked
	case p.CanMerge:
		return NextMerge
	default:
		return NextMaintainer
	}
}

// heldUp is what only the author can clear, worst first.
func (p PR) heldUp() (Next, bool) {
	switch {
	case p.Check == CheckFailure || p.Check == CheckError:
		return NextFixChecks, true
	case p.Conflicts(), p.QueueFailed:
		return NextRebase, true
	case p.Review == ReviewChanges:
		return NextAddress, true
	default:
		return NextNone, false
	}
}

// looksReady reports whether nothing on the row holds the merge back, for
// somebody who may merge it. Only then is Blocked worth looking up.
func (p PR) looksReady() bool {
	_, held := p.heldUp()
	waiting := p.Check == CheckPending || p.Check == CheckExpected ||
		p.Review == ReviewRequired || p.Review == ReviewNone && len(p.Reviewers) > 0
	return p.CanMerge && !p.IsIssue && !p.IsDraft && !p.Queued && !p.AutoMerge && !held && !waiting
}

// StaleAfter is how long a pull request goes without an update before it
// counts as stale.
const StaleAfter = 14 * 24 * time.Hour

// Stale reports whether nobody has touched the pull request for a while.
func (p PR) Stale(now time.Time) bool {
	return !p.UpdatedAt.IsZero() && now.Sub(p.UpdatedAt) >= StaleAfter
}

// A pull request of up to SmallAt changed lines is a quick review, and one of
// LargeAt or more is too much for a single sitting. Both numbers are from
// Google's code review guide.
const (
	SmallAt = 100
	LargeAt = 1000
)

// longLived are branches that usually outlive the pull requests opened from
// them. An open pull request that merges one back or releases it says nothing
// about the work targeting it.
var longLived = map[string]bool{
	"main": true, "master": true, "trunk": true, "develop": true, "development": true,
	"dev": true, "staging": true, "next": true, "release": true, "production": true,
}

// Stacks maps the key of every pull request that targets another open one's
// branch to the number of that one.
func Stacks(prs []PR) map[string]int {
	type branch struct{ repo, ref string }
	heads := make(map[branch]int, len(prs))
	for _, p := range prs {
		if !p.IsIssue && !p.FromFork && p.HeadRef != "" && !p.FromDefault && !longLived[p.HeadRef] {
			heads[branch{p.Repo, p.HeadRef}] = p.Number
		}
	}
	out := make(map[string]int)
	for _, p := range prs {
		if p.IsIssue {
			continue
		}
		if parent, ok := heads[branch{p.Repo, p.BaseRef}]; ok && parent != p.Number {
			out[p.Key()] = parent
		}
	}
	return out
}
