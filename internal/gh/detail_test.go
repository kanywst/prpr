package gh

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
)

// answer replies to every request with what it returns for the query.
type answer func(query string) string

func (f answer) RoundTrip(req *http.Request) (*http.Response, error) {
	var body struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(f(body.Query))),
		Request:    req,
	}, nil
}

func answering(t *testing.T, f answer) *Client {
	t.Helper()
	gql, err := api.NewGraphQLClient(api.ClientOptions{Host: "github.com", AuthToken: "test", Transport: f})
	if err != nil {
		t.Fatal(err)
	}
	return &Client{gql: gql}
}

func TestDetail(t *testing.T) {
	c := answering(t, func(string) string {
		return `{"data":{"repository":{"issueOrPullRequest":{
			"mergeStateStatus": "BLOCKED",
			"comments": {"nodes": [{"bodyText": "hi", "createdAt": "2026-09-12T09:00:00Z", "author": null}]},
			"latestOpinionatedReviews": {"nodes": [{"state": "APPROVED", "author": {"login": "alice"}}]},
			"closingIssuesReferences": {"nodes": [{"number": 7, "title": "bug"}]},
			"commits": {"nodes": [{"commit": {"statusCheckRollup": {"contexts": {"nodes": [
				{"name": "lint", "conclusion": "SUCCESS"},
				{"name": "skipped", "conclusion": "SKIPPED"},
				{"name": "running", "conclusion": null},
				{"name": "test", "conclusion": "FAILURE", "detailsUrl": "https://ci/1"},
				{"context": "cla", "state": "ERROR", "targetUrl": "https://ci/2"}
			]}}}}]}
		}}}}`
	})
	d, err := c.Detail(context.Background(), "o/r", 1)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Blocked || d.Behind {
		t.Errorf("Blocked=%v Behind=%v, want blocked only", d.Blocked, d.Behind)
	}
	if len(d.Failing) != 2 || d.Failing[0] != (FailedCheck{"test", "https://ci/1"}) || d.Failing[1] != (FailedCheck{"cla", "https://ci/2"}) {
		t.Errorf("Failing = %v, want the check run and the status that failed", d.Failing)
	}
	if len(d.Verdicts) != 1 || d.Verdicts[0] != (Verdict{"alice", ReviewApproved}) {
		t.Errorf("Verdicts = %v", d.Verdicts)
	}
	if len(d.Recent) != 1 || d.Recent[0].Author != "?" {
		t.Errorf("Recent = %v, want one comment by a deleted account", d.Recent)
	}
	if len(d.Closes) != 1 || d.Closes[0].Number != 7 {
		t.Errorf("Closes = %v", d.Closes)
	}
	if _, err := c.Detail(context.Background(), "nonsense", 1); err == nil {
		t.Error("a repository without an owner was accepted")
	}
}

func TestSearchAsksWhetherReadyMeansReady(t *testing.T) {
	node := func(id, extra string) string {
		return `{"__typename":"PullRequest","id":"` + id + `","number":` + id[1:] + `,"repository":{"nameWithOwner":"o/r","viewerPermission":"ADMIN"},"mergeable":"MERGEABLE"` + extra + `}`
	}
	var asked string
	c := answering(t, func(q string) string {
		if strings.Contains(q, "nodes(ids") {
			asked = q
			return `{"data":{"nodes":[{"id":"P1","mergeStateStatus":"BLOCKED"},{"id":"P2","mergeStateStatus":"CLEAN"},null]}}`
		}
		return `{"data":{"rateLimit":{"remaining":42,"resetAt":"2026-09-12T09:00:00Z"},"search":{"issueCount":3,"nodes":[` +
			strings.Join([]string{node("P1", ""), node("P2", ""), node("P3", `,"isDraft":true`)}, ",") + `]}}}`
	})
	res, err := c.Search(context.Background(), []Scope{OwnerScope("o"), TeamReviewScope("me")})
	if err != nil {
		t.Fatal(err)
	}
	if asked == "" {
		t.Fatal("nothing was looked up")
	}
	if len(res.PRs) != 3 {
		t.Fatalf("got %d pull requests, want 3 once each", len(res.PRs))
	}
	for _, pr := range res.PRs {
		if want := pr.Number == 1; pr.Blocked != want {
			t.Errorf("#%d Blocked = %v, want %v", pr.Number, pr.Blocked, want)
		}
		if want := pr.Number <= 2; pr.Settled != want {
			t.Errorf("#%d Settled = %v, want %v", pr.Number, pr.Settled, want)
		}
		if !pr.TeamReview {
			t.Errorf("#%d was found by the team search too, and lost that", pr.Number)
		}
	}
	if !res.Quota.Low() {
		t.Errorf("Quota = %+v, want it to read as low", res.Quota)
	}
}

func TestScopes(t *testing.T) {
	got := Scopes([]string{"o"}, "me", Wide{Authored: true, ReviewRequests: true, TeamReviews: true, Issues: true})
	want := []Scope{
		OwnerScope("o"), AuthorScope("me"), ReviewRequestedScope("me"),
		OwnerScope("o").ForIssues(), AuthorScope("me").ForIssues(), ReviewRequestedScope("me").ForIssues(),
		TeamReviewScope("me"),
	}
	if len(got) != len(want) {
		t.Fatalf("Scopes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("scope %d = %v, want %v", i, got[i], want[i])
		}
	}
	if got := Scopes([]string{"o"}, "", Wide{Authored: true, TeamReviews: true}); len(got) != 1 {
		t.Errorf("Scopes without a login = %v, want the owner alone", got)
	}
}
