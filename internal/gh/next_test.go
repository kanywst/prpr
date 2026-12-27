package gh

import (
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	const me = "kanywst"
	mine := func(change func(*PR)) PR {
		p := PR{Repo: "0-draft/api", Number: 1, Author: me, Check: CheckSuccess, Mergeable: MergeableClean, CanMerge: true}
		change(&p)
		return p
	}
	theirs := func(change func(*PR)) PR {
		p := mine(change)
		p.Author = "alice"
		return p
	}
	tests := []struct {
		name    string
		pr      PR
		stacked bool
		want    Next
	}{
		{"ready", mine(func(*PR) {}), false, NextMerge},
		{"ready, no checks", mine(func(p *PR) { p.Check = CheckNone }), false, NextMerge},
		{"ready elsewhere", mine(func(p *PR) { p.CanMerge = false }), false, NextMaintainer},
		{"ready, but a rule says no", mine(func(p *PR) { p.Blocked = true }), false, NextBlocked},
		{"stacked", mine(func(*PR) {}), true, NextStacked},
		{"red", mine(func(p *PR) { p.Check = CheckError }), false, NextFixChecks},
		{"red and conflicting", mine(func(p *PR) { p.Check, p.Mergeable = CheckFailure, MergeableConflict }), false, NextFixChecks},
		{"conflicting", mine(func(p *PR) { p.Mergeable = MergeableConflict }), false, NextRebase},
		{"changes requested", mine(func(p *PR) { p.Review = ReviewChanges }), false, NextAddress},
		{"open threads", mine(func(p *PR) { p.Review, p.Threads = ReviewApproved, 2 }), false, NextThreads},
		{"running", mine(func(p *PR) { p.Check = CheckPending }), false, NextChecks},
		{"needs a review", mine(func(p *PR) { p.Review = ReviewRequired }), false, NextReviewers},
		{"asked for a review nobody requires", mine(func(p *PR) { p.Reviewers = []string{"alice"} }), false, NextReviewers},
		{"red draft", mine(func(p *PR) { p.IsDraft, p.Check = true, CheckFailure }), false, NextDraft},
		{"queued", mine(func(p *PR) { p.Queued, p.Check = true, CheckPending }), false, NextLanding},
		{"thrown out by the queue", mine(func(p *PR) { p.Queued, p.QueueFailed = true, true }), false, NextRebase},
		{"auto-merge", mine(func(p *PR) { p.AutoMerge, p.Check = true, CheckPending }), false, NextLanding},
		{"auto-merge that cannot", mine(func(p *PR) { p.AutoMerge, p.Check = true, CheckFailure }), false, NextFixChecks},

		{"theirs, ready", theirs(func(*PR) {}), false, NextMerge},
		{"theirs, red", theirs(func(p *PR) { p.Check = CheckFailure }), false, NextAuthor},
		{"theirs, open threads", theirs(func(p *PR) { p.Review, p.Threads = ReviewApproved, 2 }), false, NextMerge},
		{"asks me", theirs(func(p *PR) { p.Reviewers = []string{"Kanywst"} }), false, NextReview},
		{"asks me, though a draft", theirs(func(p *PR) { p.Reviewers, p.IsDraft = []string{me}, true }), false, NextReview},
		{"asks my team", theirs(func(p *PR) { p.TeamReview = true }), false, NextReview},
		{"asks me again", theirs(func(p *PR) { p.Reviewers, p.MyReview = []string{me}, ReviewApproved }), false, NextReReview},
		{"pushed after I asked for changes", theirs(func(p *PR) {
			p.Review, p.MyReview, p.MyReviewStale = ReviewChanges, ReviewChanges, true
		}), false, NextReReview},
		{"still what I asked changes to", theirs(func(p *PR) { p.Review, p.MyReview = ReviewChanges, ReviewChanges }), false, NextAuthor},

		{"an agent's, assigned to me", theirs(func(p *PR) {
			p.IsBot, p.Assignees, p.Check = true, []string{me}, CheckFailure
		}), false, NextFixChecks},
		{"my issue", PR{IsIssue: true, Assignees: []string{me}}, false, NextAssigned},
		{"an issue", PR{IsIssue: true, Author: me}, false, NextNone},
	}
	for _, tt := range tests {
		if got := tt.pr.Next(me, tt.stacked); got != tt.want {
			t.Errorf("%s: Next = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestEveryMoveHasAName(t *testing.T) {
	seen := map[string]bool{}
	for n := NextReview; n <= NextDraft; n++ {
		if n.String() == "" || seen[n.String()] {
			t.Errorf("move %d is named %q, want a name of its own", int(n), n)
		}
		seen[n.String()] = true
	}
}

func TestStacks(t *testing.T) {
	prs := []PR{
		{Repo: "o/a", Number: 1, HeadRef: "one", BaseRef: "main"},
		{Repo: "o/a", Number: 2, HeadRef: "two", BaseRef: "one"},
		// The same branch name in another repository is another branch.
		{Repo: "o/b", Number: 3, HeadRef: "three", BaseRef: "one"},
		// A fork's branch called main is not what everything targets.
		{Repo: "o/a", Number: 4, HeadRef: "main", BaseRef: "main", FromFork: true},
		{Repo: "o/a", Number: 5, IsIssue: true},
	}
	got := Stacks(prs)
	if len(got) != 1 || got["o/a#2"] != 1 {
		t.Errorf("Stacks = %v, want only #2 on #1", got)
	}
}

func TestStale(t *testing.T) {
	now := time.Now()
	if (PR{UpdatedAt: now.Add(-StaleAfter + time.Hour)}).Stale(now) || !(PR{UpdatedAt: now.Add(-StaleAfter)}).Stale(now) {
		t.Error("staleness does not start at StaleAfter")
	}
	if (PR{}).Stale(now) {
		t.Error("an unknown update time reads as stale")
	}
}

func TestNextLeavesTheRightPersonWaiting(t *testing.T) {
	ready := PR{Repo: "o/r", Number: 1, Author: "me", Check: CheckSuccess, CanMerge: true}

	own := ready
	own.TeamReview, own.Check = true, CheckFailure
	if got := own.Next("me", false); got != NextFixChecks {
		t.Errorf("own pull request asking the own team is %v, want %v", got, NextFixChecks)
	}

	asked := ready
	asked.Author, asked.MyReview = "alice", ReviewChanges
	if got := asked.Next("me", false); got != NextAuthor {
		t.Errorf("one the viewer requested changes on is %v, want %v", got, NextAuthor)
	}
}

func TestStacksIgnoresLongLivedBranches(t *testing.T) {
	prs := []PR{
		{Repo: "o/r", Number: 1, HeadRef: "trunk-ish", BaseRef: "develop", FromDefault: true},
		{Repo: "o/r", Number: 2, HeadRef: "fix", BaseRef: "trunk-ish"},
		{Repo: "o/r", Number: 3, HeadRef: "develop", BaseRef: "trunk-ish"},
		{Repo: "o/r", Number: 4, HeadRef: "feat", BaseRef: "develop"},
		{Repo: "o/r", Number: 5, HeadRef: "feat-2", BaseRef: "feat"},
	}
	got := Stacks(prs)
	if len(got) != 1 || got["o/r#5"] != 4 {
		t.Errorf("Stacks = %v, want only #5 on #4", got)
	}
}
