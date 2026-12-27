// Package gh wraps the handful of GitHub GraphQL calls prpr needs, reusing
// whatever credentials the gh CLI already stores.
package gh

import (
	"fmt"
	"strings"
	"time"
)

// Check is the rolled-up CI state of a pull request's head commit.
type Check string

// Rolled-up check states, as reported by statusCheckRollup.
const (
	CheckNone     Check = ""
	CheckSuccess  Check = "SUCCESS"
	CheckPending  Check = "PENDING"
	CheckFailure  Check = "FAILURE"
	CheckError    Check = "ERROR"
	CheckExpected Check = "EXPECTED"
)

// Review is the aggregate review decision of a pull request.
type Review string

// Review decisions, as reported by reviewDecision. A PR in a repo without
// review requirements reports no decision at all.
const (
	ReviewNone     Review = ""
	ReviewApproved Review = "APPROVED"
	ReviewChanges  Review = "CHANGES_REQUESTED"
	ReviewRequired Review = "REVIEW_REQUIRED"
	// ReviewCommented only ever describes one person's review, never the
	// aggregate decision.
	ReviewCommented Review = "COMMENTED"
)

// Mergeable is whether a pull request merges cleanly into its base.
type Mergeable string

// Mergeable states, as reported by mergeable. GitHub works the answer out in
// the background, so a pull request whose base just moved reports UNKNOWN
// until it has; that is kept as MergeableUnknown rather than read as clean.
const (
	MergeableUnknown  Mergeable = ""
	MergeableClean    Mergeable = "MERGEABLE"
	MergeableConflict Mergeable = "CONFLICTING"
)

// State is how a pull request left the open list.
type State string

// Pull request states.
const (
	StateOpen   State = "OPEN"
	StateMerged State = "MERGED"
	StateClosed State = "CLOSED"
)

// PR is one open pull request, as prpr cares about it, or an open issue when
// IsIssue is set. Issues ride in the same type because the list, the tabs and
// the farewells treat both alike; the fields only a pull request has (draft,
// diff, branches, checks, review) are simply left empty on an issue.
type PR struct {
	// ID is GitHub's node ID, for looking the same item up again.
	ID     string
	Number int
	Title  string
	Body   string
	URL    string
	Repo   string // "owner/name"
	Author string
	// IsBot is set when the author is a GitHub App (dependabot, renovate,
	// github-actions and the like) rather than a person.
	IsBot        bool
	IsIssue      bool
	IsDraft      bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Additions    int
	Deletions    int
	ChangedFiles int
	Comments     int
	HeadRef      string
	BaseRef      string
	Check        Check
	Review       Review
	Mergeable    Mergeable
	// Checks counts the individual checks behind Check.
	Checks Checks
	// Threads is how many review threads are still unresolved, among the
	// first threadPage of them.
	Threads int
	// Queued and AutoMerge say the pull request lands by itself: it is in a
	// merge queue, or merges once its requirements are met.
	Queued    bool
	AutoMerge bool
	// QueuePosition is its place in the merge queue, from 1, and QueueFailed
	// is set when the queue found that it cannot merge.
	QueuePosition int
	QueueFailed   bool
	// Blocked is set when GitHub says something the row does not show, such
	// as a branch protection rule, still holds the merge back. It is only
	// looked up for pull requests that otherwise look ready.
	Blocked bool
	// Settled is set once GitHub has answered whether it is Blocked. An
	// answer can be missing, and that must not read as a no.
	Settled bool
	// TeamReview is set when one of the viewer's teams was asked for a
	// review. It is only known when team requests are searched for.
	TeamReview bool
	// CanMerge is whether the viewer may push to the repository, and so may
	// merge what is ready there.
	CanMerge bool
	// FromFork is set when the head branch lives in another repository, where
	// a matching branch name says nothing about a stack.
	FromFork bool
	// FromDefault is set when the head is the default branch of its
	// repository, which is a merge back and not something to stack on.
	FromDefault bool
	// MyReview is the verdict of the viewer's own latest review, and
	// MyReviewStale is set when commits were pushed after it.
	MyReview      Review
	MyReviewStale bool
	Reviewers     []string
	Assignees     []string
	Labels        []string
}

// Checks is how many of a pull request's checks ended which way.
type Checks struct {
	Passed  int
	Failed  int
	Running int
}

// Total is every check that counts: skipped and neutral ones do not.
func (c Checks) Total() int { return c.Passed + c.Failed + c.Running }

// Changed is how many lines the pull request touches.
func (p PR) Changed() int { return p.Additions + p.Deletions }

// Conflicts reports whether the pull request no longer merges cleanly into
// its base.
func (p PR) Conflicts() bool {
	return !p.IsIssue && p.Mergeable == MergeableConflict
}

// Key uniquely identifies a pull request across repositories.
func (p PR) Key() string { return fmt.Sprintf("%s#%d", p.Repo, p.Number) }

// Owner is the "owner" half of Repo.
func (p PR) Owner() string {
	owner, _, _ := strings.Cut(p.Repo, "/")
	return owner
}

// Name is the "name" half of Repo.
func (p PR) Name() string {
	_, name, _ := strings.Cut(p.Repo, "/")
	return name
}

// AuthoredBy reports whether login opened the pull request.
func (p PR) AuthoredBy(login string) bool {
	return login != "" && strings.EqualFold(p.Author, login)
}

// Mine reports whether the pull request is login's to see through: they opened
// it, or an agent opened it and they are the person assigned to it.
func (p PR) Mine(login string) bool {
	return p.AuthoredBy(login) || p.IsBot && !p.IsIssue && containsLogin(p.Assignees, login)
}

// AwaitsReviewFrom reports whether login has been asked to review.
func (p PR) AwaitsReviewFrom(login string) bool {
	return !p.IsIssue && containsLogin(p.Reviewers, login)
}

// AssignedTo reports whether an issue is assigned to login.
func (p PR) AssignedTo(login string) bool {
	return p.IsIssue && containsLogin(p.Assignees, login)
}

// WaitsOn reports whether the next move is login's: a review asked of them, or
// of their team, on a pull request, or an issue assigned to them. Their own
// pull request asking their own team waits on the rest of it.
func (p PR) WaitsOn(login string) bool {
	return p.AwaitsReviewFrom(login) || p.TeamReview && !p.Mine(login) || p.AssignedTo(login)
}

func containsLogin(logins []string, login string) bool {
	if login == "" {
		return false
	}
	for _, l := range logins {
		if strings.EqualFold(l, login) {
			return true
		}
	}
	return false
}
