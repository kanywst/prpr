package gh

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Detail is what the detail pane shows beyond the row: too much to read for
// every pull request on every refresh, so it is fetched for the selected one.
type Detail struct {
	// Failing are the checks that failed.
	Failing []FailedCheck
	// Verdicts are the reviews that count, one per reviewer.
	Verdicts []Verdict
	// Closes are the issues that merging it closes.
	Closes []LinkedIssue
	// Blocked is set when GitHub says a repository rule still holds the merge
	// back, and Behind when the branch has to catch up with its base first.
	Blocked bool
	Behind  bool
	// Recent are the last few comments, oldest first.
	Recent []Comment
}

// FailedCheck is one red check and where to read about it.
type FailedCheck struct{ Name, URL string }

// Verdict is one reviewer's standing opinion.
type Verdict struct {
	Login string
	State Review
}

// LinkedIssue is an issue a pull request closes.
type LinkedIssue struct {
	Number int
	Title  string
}

// Comment is one remark in the conversation.
type Comment struct {
	Author string
	Body   string
	At     time.Time
}

const detailQuery = `
query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issueOrPullRequest(number: $number) {
      ... on Issue {
        comments(last: 3) { nodes { bodyText createdAt author { login } } }
      }
      ... on PullRequest {
        mergeStateStatus
        comments(last: 3) { nodes { bodyText createdAt author { login } } }
        latestOpinionatedReviews(first: 20) { nodes { state author { login } } }
        closingIssuesReferences(first: 5) { nodes { number title } }
        commits(last: 1) { nodes { commit { statusCheckRollup {
          contexts(first: 100) { nodes {
            ... on CheckRun { name conclusion detailsUrl }
            ... on StatusContext { context state targetUrl }
          } }
        } } } }
      }
    }
  }
}`

type detailResponse struct {
	Repository struct {
		Item struct {
			MergeStateStatus string `json:"mergeStateStatus"`
			Comments         struct {
				Nodes []struct {
					BodyText  string  `json:"bodyText"`
					CreatedAt string  `json:"createdAt"`
					Author    *author `json:"author"`
				} `json:"nodes"`
			} `json:"comments"`
			Reviews struct {
				Nodes []struct {
					State  string  `json:"state"`
					Author *author `json:"author"`
				} `json:"nodes"`
			} `json:"latestOpinionatedReviews"`
			Closing struct {
				Nodes []struct {
					Number int    `json:"number"`
					Title  string `json:"title"`
				} `json:"nodes"`
			} `json:"closingIssuesReferences"`
			Commits struct {
				Nodes []struct {
					Commit struct {
						Rollup *struct {
							Contexts struct {
								Nodes []checkContext `json:"nodes"`
							} `json:"contexts"`
						} `json:"statusCheckRollup"`
					} `json:"commit"`
				} `json:"nodes"`
			} `json:"commits"`
		} `json:"issueOrPullRequest"`
	} `json:"repository"`
}

type author struct {
	Login string `json:"login"`
}

// name is the login, or "?" for an account that has been deleted.
func (a *author) name() string {
	if a == nil || a.Login == "" {
		return "?"
	}
	return a.Login
}

// checkContext is a check run or a commit status, whichever fields are set.
type checkContext struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
	DetailsURL string `json:"detailsUrl"`
	Context    string `json:"context"`
	State      string `json:"state"`
	TargetURL  string `json:"targetUrl"`
}

// failed reports whether the check is red, under the same reading as the
// counts on the row.
func (c checkContext) failed() bool {
	state := c.Conclusion
	if state == "" {
		state = c.State
	}
	return checkCounts{CheckRuns: []stateCount{{State: state, Count: 1}}}.tally().Failed > 0
}

// Detail reads what the detail pane shows beyond the row.
func (c *Client) Detail(ctx context.Context, repo string, number int) (Detail, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok {
		return Detail{}, fmt.Errorf("repository is not in owner/name form: %q", repo)
	}
	var resp detailResponse
	vars := map[string]any{"owner": owner, "name": name, "number": number}
	if err := c.gql.DoWithContext(ctx, detailQuery, vars, &resp); err != nil {
		return Detail{}, fmt.Errorf("could not read %s#%d: %w", repo, number, err)
	}

	item := resp.Repository.Item
	out := Detail{
		Blocked: item.MergeStateStatus == "BLOCKED",
		Behind:  item.MergeStateStatus == "BEHIND",
	}
	for _, n := range item.Comments.Nodes {
		out.Recent = append(out.Recent, Comment{
			Author: n.Author.name(), Body: clean(n.BodyText, true), At: parseTime(n.CreatedAt),
		})
	}
	for _, n := range item.Reviews.Nodes {
		out.Verdicts = append(out.Verdicts, Verdict{Login: n.Author.name(), State: Review(n.State)})
	}
	for _, n := range item.Closing.Nodes {
		out.Closes = append(out.Closes, LinkedIssue{Number: n.Number, Title: clean(n.Title, false)})
	}
	if len(item.Commits.Nodes) > 0 {
		if rollup := item.Commits.Nodes[0].Commit.Rollup; rollup != nil {
			for _, n := range rollup.Contexts.Nodes {
				if !n.failed() {
					continue
				}
				f := FailedCheck{Name: clean(n.Name, false), URL: n.DetailsURL}
				if n.Context != "" {
					f = FailedCheck{Name: clean(n.Context, false), URL: n.TargetURL}
				}
				out.Failing = append(out.Failing, f)
			}
		}
	}
	return out, nil
}
