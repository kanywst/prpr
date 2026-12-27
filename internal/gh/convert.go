package gh

import (
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// toPR converts a raw search hit into a PR.
//
// The search endpoint is typed as Issue|PullRequest, so hits that are not pull
// requests come back as zero-valued nodes; those report ok == false. Nullable
// fields (author, reviewDecision, statusCheckRollup) are all handled here so
// the rest of the program can treat PR as fully populated.
func (n searchNode) toPR() (PR, bool) {
	if n.Repository.NameWithOwner == "" || n.Number == 0 {
		return PR{}, false
	}

	pr := PR{
		ID:           n.ID,
		Number:       n.Number,
		Title:        clean(n.Title, false),
		Body:         clean(n.Body, true),
		URL:          n.URL,
		Repo:         n.Repository.NameWithOwner,
		IsIssue:      n.Typename == "Issue",
		IsDraft:      n.IsDraft,
		CreatedAt:    parseTime(n.CreatedAt),
		UpdatedAt:    parseTime(n.UpdatedAt),
		Additions:    n.Additions,
		Deletions:    n.Deletions,
		ChangedFiles: n.ChangedFiles,
		Comments:     n.Comments.TotalCount,
		HeadRef:      clean(n.HeadRefName, false),
		BaseRef:      clean(n.BaseRefName, false),
		Queued:       n.MergeQueueEntry != nil,
		AutoMerge:    n.AutoMergeRequest != nil,
		FromFork:     n.IsCrossRepository,
		FromDefault:  n.Repository.DefaultBranchRef != nil && n.Repository.DefaultBranchRef.Name == n.HeadRefName,
	}

	if n.Author != nil {
		pr.Author = n.Author.Login
		pr.IsBot = n.Author.Typename == "Bot"
	}
	if n.ReviewDecision != nil {
		pr.Review = Review(*n.ReviewDecision)
	}
	switch m := Mergeable(n.Mergeable); m {
	case MergeableClean, MergeableConflict:
		pr.Mergeable = m
	}
	if q := n.MergeQueueEntry; q != nil {
		pr.QueuePosition = q.Position
		pr.QueueFailed = q.State == "UNMERGEABLE"
	}
	if rollup := n.StatusCheckRollup; rollup != nil {
		pr.Check = Check(rollup.State)
		pr.Checks = rollup.Contexts.tally()
	}
	switch n.Repository.ViewerPermission {
	case "ADMIN", "MAINTAIN", "WRITE":
		pr.CanMerge = true
	}
	for _, t := range n.ReviewThreads.Nodes {
		if !t.IsResolved {
			pr.Threads++
		}
	}
	// A review still being written is no verdict yet.
	if r := n.ViewerLatestReview; r != nil && r.State != "PENDING" {
		pr.MyReview = Review(r.State)
		pr.MyReviewStale = r.Commit != nil && n.HeadRefOid != "" && r.Commit.Oid != n.HeadRefOid
	}
	for _, l := range n.Labels.Nodes {
		if l.Name != "" {
			pr.Labels = append(pr.Labels, clean(l.Name, false))
		}
	}
	for _, a := range n.Assignees.Nodes {
		if a.Login != "" {
			pr.Assignees = append(pr.Assignees, a.Login)
		}
	}
	for _, rr := range n.ReviewRequests.Nodes {
		if rr.RequestedReviewer == nil {
			continue
		}
		// A requested reviewer is either a User (login) or a Team, kept as
		// org/team: the slash means a team can never be mistaken for a login
		// that happens to share its slug.
		switch {
		case rr.RequestedReviewer.Login != "":
			pr.Reviewers = append(pr.Reviewers, rr.RequestedReviewer.Login)
		case rr.RequestedReviewer.CombinedSlug != "":
			pr.Reviewers = append(pr.Reviewers, rr.RequestedReviewer.CombinedSlug)
		}
	}

	return pr, true
}

// parseTime accepts GitHub's RFC 3339 timestamps and yields the zero time for
// anything it cannot read, which the UI renders as an unknown age rather than
// failing the whole refresh.
func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// tally sorts the per-state counts into what a reader wants to know. Skipped,
// neutral and stale checks are nobody's concern and are left out, so "3/8"
// moves only with checks that matter.
func (c checkCounts) tally() Checks {
	var out Checks
	for _, group := range [][]stateCount{c.CheckRuns, c.Statuses} {
		for _, s := range group {
			switch s.State {
			case "SUCCESS":
				out.Passed += s.Count
			case "FAILURE", "ERROR", "TIMED_OUT", "STARTUP_FAILURE", "ACTION_REQUIRED",
				"CANCELLED": //nolint:misspell // GitHub spells it this way.
				out.Failed += s.Count
			case "PENDING", "EXPECTED", "QUEUED", "IN_PROGRESS", "WAITING":
				out.Running += s.Count
			}
		}
	}
	return out
}

// clean drops escape sequences and control characters from text strangers
// wrote. Anyone can open a pull request, and its title must not be able to
// recolor or rewrite the terminal it is listed in. Multi-line text keeps its
// newlines and tabs.
func clean(s string, multiline bool) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			if multiline {
				return r
			}
			return ' '
		case r < 0x20, r >= 0x7f && r < 0xa0:
			return -1
		// Bidirectional overrides reorder what surrounds them.
		case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return -1
		default:
			return r
		}
	}, ansi.Strip(s))
}
