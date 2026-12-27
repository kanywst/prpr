package gh

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// decodeNode parses a GraphQL search hit the way the client does, so the tests
// exercise the real JSON shape rather than a hand-built struct.
func decodeNode(t *testing.T, raw string) searchNode {
	t.Helper()
	var n searchNode
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return n
}

func TestToPRFullNode(t *testing.T) {
	n := decodeNode(t, `{
		"number": 128,
		"title": "api: add rate limiter",
		"bodyText": "hello",
		"url": "https://github.com/0-draft/api/pull/128",
		"isDraft": false,
		"createdAt": "2026-09-10T09:00:00Z",
		"updatedAt": "2026-09-12T09:00:00Z",
		"additions": 142,
		"deletions": 9,
		"changedFiles": 5,
		"reviewDecision": "APPROVED",
		"mergeable": "CONFLICTING",
		"headRefName": "feat/rate-limiter",
		"baseRefName": "main",
		"comments": {"totalCount": 3},
		"author": {"login": "kanywst"},
		"repository": {"nameWithOwner": "0-draft/api"},
		"labels": {"nodes": [{"name": "enhancement"}, {"name": ""}]},
		"reviewRequests": {"nodes": [
			{"requestedReviewer": {"__typename": "User", "login": "alice"}},
			{"requestedReviewer": {"__typename": "Team", "combinedSlug": "0-draft/platform"}},
			{"requestedReviewer": null}
		]},
		"statusCheckRollup": {"state": "SUCCESS"}
	}`)

	pr, ok := n.toPR()
	if !ok {
		t.Fatal("toPR returned ok=false for a complete node")
	}

	if got, want := pr.Key(), "0-draft/api#128"; got != want {
		t.Errorf("Key() = %q, want %q", got, want)
	}
	if got, want := pr.Owner(), "0-draft"; got != want {
		t.Errorf("Owner() = %q, want %q", got, want)
	}
	if got, want := pr.Name(), "api"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
	if pr.Check != CheckSuccess {
		t.Errorf("Check = %q, want %q", pr.Check, CheckSuccess)
	}
	if pr.Review != ReviewApproved {
		t.Errorf("Review = %q, want %q", pr.Review, ReviewApproved)
	}
	if got, want := pr.UpdatedAt, time.Date(2026, 9, 12, 9, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("UpdatedAt = %v, want %v", got, want)
	}
	// Empty label names are dropped; users and teams both become reviewers.
	if got, want := len(pr.Labels), 1; got != want {
		t.Errorf("len(Labels) = %d, want %d (%v)", got, want, pr.Labels)
	}
	if got, want := strings.Join(pr.Reviewers, ","), "alice,0-draft/platform"; got != want {
		t.Errorf("Reviewers = %q, want %q", got, want)
	}
}

func TestToPRNullableFields(t *testing.T) {
	// A PR whose author was deleted, in a repo with no review requirement and
	// no CI configured: every optional field comes back null.
	n := decodeNode(t, `{
		"number": 7,
		"title": "chore: tidy",
		"url": "https://github.com/kanywst/x/pull/7",
		"updatedAt": "2026-09-12T09:00:00Z",
		"reviewDecision": null,
		"author": null,
		"repository": {"nameWithOwner": "kanywst/x"},
		"statusCheckRollup": null
	}`)

	pr, ok := n.toPR()
	if !ok {
		t.Fatal("toPR returned ok=false")
	}
	if pr.Author != "" {
		t.Errorf("Author = %q, want empty", pr.Author)
	}
	if pr.Review != ReviewNone {
		t.Errorf("Review = %q, want empty", pr.Review)
	}
	if pr.Check != CheckNone {
		t.Errorf("Check = %q, want empty", pr.Check)
	}
	if !pr.CreatedAt.IsZero() {
		t.Errorf("CreatedAt = %v, want zero", pr.CreatedAt)
	}
}

func TestToPRSkipsNonPullRequests(t *testing.T) {
	// search(type: ISSUE) can return node types that match neither inline
	// fragment, and those arrive zero-valued.
	if _, ok := decodeNode(t, `{}`).toPR(); ok {
		t.Error("toPR accepted an empty node")
	}
	if _, ok := decodeNode(t, `{"number": 1}`).toPR(); ok {
		t.Error("toPR accepted a node with no repository")
	}
}

func TestParseTimeRejectsGarbage(t *testing.T) {
	if got := parseTime("not a time"); !got.IsZero() {
		t.Errorf("parseTime(garbage) = %v, want zero", got)
	}
	if got := parseTime(""); !got.IsZero() {
		t.Errorf("parseTime(\"\") = %v, want zero", got)
	}
}

func TestToPRMarksBots(t *testing.T) {
	for _, tt := range []struct {
		author string
		want   bool
	}{
		{`{"__typename": "Bot", "login": "dependabot"}`, true},
		{`{"__typename": "User", "login": "kanywst"}`, false},
		{`null`, false},
	} {
		n := decodeNode(t, `{"number": 1, "repository": {"nameWithOwner": "o/r"}, "author": `+tt.author+`}`)
		pr, ok := n.toPR()
		if !ok {
			t.Fatalf("toPR(%s) returned ok=false", tt.author)
		}
		if pr.IsBot != tt.want {
			t.Errorf("toPR(%s).IsBot = %v, want %v", tt.author, pr.IsBot, tt.want)
		}
	}
}

func TestToPRReadsIssues(t *testing.T) {
	n := decodeNode(t, `{
		"__typename": "Issue",
		"number": 140,
		"title": "rate limiter ignores Retry-After",
		"repository": {"nameWithOwner": "0-draft/api"},
		"author": {"__typename": "User", "login": "alice"},
		"assignees": {"nodes": [{"login": "kanywst"}, {"login": ""}]}
	}`)
	pr, ok := n.toPR()
	if !ok || !pr.IsIssue {
		t.Fatalf("toPR = %+v, %v; want an issue", pr, ok)
	}
	if len(pr.Assignees) != 1 || !pr.AssignedTo("KANYWST") || pr.AwaitsReviewFrom("kanywst") {
		t.Errorf("assignees = %v: an assigned issue must read as assigned, not as a review", pr.Assignees)
	}
	if !pr.WaitsOn("kanywst") {
		t.Error("WaitsOn is false for the assignee")
	}
}

func TestToPRMergeable(t *testing.T) {
	for raw, want := range map[string]Mergeable{
		`"MERGEABLE"`:   MergeableClean,
		`"CONFLICTING"`: MergeableConflict,
		`"UNKNOWN"`:     MergeableUnknown,
		`null`:          MergeableUnknown,
	} {
		n := decodeNode(t, `{"__typename": "PullRequest", "number": 1, "repository": {"nameWithOwner": "o/r"}, "mergeable": `+raw+`}`)
		pr, ok := n.toPR()
		if !ok {
			t.Fatalf("mergeable %s: toPR returned ok=false", raw)
		}
		if pr.Mergeable != want {
			t.Errorf("mergeable %s: got %q, want %q", raw, pr.Mergeable, want)
		}
		if got := pr.Conflicts(); got != (want == MergeableConflict) {
			t.Errorf("mergeable %s: Conflicts() = %v", raw, got)
		}
	}
}

func TestAnIssueNeverConflicts(t *testing.T) {
	if (PR{IsIssue: true, Mergeable: MergeableConflict}).Conflicts() {
		t.Error("an issue reports a conflict")
	}
}

func TestToPRReadsWhatTheNextMoveNeeds(t *testing.T) {
	n := decodeNode(t, `{
		"__typename": "PullRequest", "number": 1, "headRefOid": "bbb", "isCrossRepository": true,
		"repository": {"nameWithOwner": "o/r", "viewerPermission": "WRITE"},
		"mergeQueueEntry": {"position": 2, "state": "UNMERGEABLE"},
		"autoMergeRequest": {"enabledAt": "2026-09-12T09:00:00Z"},
		"viewerLatestReview": {"state": "CHANGES_REQUESTED", "commit": {"oid": "aaa"}},
		"reviewThreads": {"nodes": [{"isResolved": true}, {"isResolved": false}]},
		"statusCheckRollup": {"state": "FAILURE", "contexts": {
			"checkRunCountsByState": [{"state": "SUCCESS", "count": 3}, {"state": "SKIPPED", "count": 9}, {"state": "TIMED_OUT", "count": 1}],
			"statusContextCountsByState": [{"state": "PENDING", "count": 2}]}}
	}`)
	pr, ok := n.toPR()
	if !ok {
		t.Fatal("toPR returned ok=false")
	}
	if !pr.CanMerge || !pr.FromFork || !pr.AutoMerge || !pr.Queued || !pr.QueueFailed || pr.QueuePosition != 2 {
		t.Errorf("merge state lost: %+v", pr)
	}
	if pr.MyReview != ReviewChanges || !pr.MyReviewStale {
		t.Errorf("my review = %q stale %v, want changes requested on an older commit", pr.MyReview, pr.MyReviewStale)
	}
	if pr.Threads != 1 {
		t.Errorf("Threads = %d, want the 1 unresolved", pr.Threads)
	}
	if want := (Checks{Passed: 3, Failed: 1, Running: 2}); pr.Checks != want || pr.Checks.Total() != 6 {
		t.Errorf("Checks = %+v, want %+v without the skipped ones", pr.Checks, want)
	}
}

func TestStrangersCannotDriveTheTerminal(t *testing.T) {
	n := decodeNode(t, `{"number": 1, "repository": {"nameWithOwner": "o/r"},
		"title": "\u001b[31mred\u001b[0m\u001b]0;pwned\u0007 \u202egnp\u202c\nx", "body": "a\u001b[2J\n\tb\u009b1m",
		"labels": {"nodes": [{"name": "\u001b[1mbug"}]}}`)
	pr, _ := n.toPR()
	if want := "red gnp x"; pr.Title != want {
		t.Errorf("Title = %q, want %q", pr.Title, want)
	}
	if strings.ContainsAny(pr.Body, "\x1b\u009b") || !strings.HasPrefix(pr.Body, "a\n\tb") {
		t.Errorf("Body = %q, want the sequences gone and the lines kept", pr.Body)
	}
	if pr.Labels[0] != "bug" {
		t.Errorf("label = %q, want bug", pr.Labels[0])
	}
}
