package gh

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
)

// SearchLimit caps how many PRs a single scope contributes. GitHub's search
// API refuses anything above 100 per page, and a dashboard past this size has
// stopped being a dashboard anyway.
const SearchLimit = 60

// Client talks to the GitHub GraphQL API as the logged-in gh user.
type Client struct {
	gql *api.GraphQLClient
}

// New builds a client from the gh CLI's stored credentials.
func New() (*Client, error) {
	c, err := api.DefaultGraphQLClient()
	if err != nil {
		return nil, fmt.Errorf("could not read the gh CLI credentials (has gh auth login been run?): %w", err)
	}
	return &Client{gql: c}, nil
}

const viewerQuery = `
query($after: String) {
  viewer {
    login
    organizations(first: 100, after: $after) {
      nodes { login }
      pageInfo { hasNextPage endCursor }
    }
  }
}`

type viewerResponse struct {
	Viewer struct {
		Login         string `json:"login"`
		Organizations struct {
			Nodes []struct {
				Login string `json:"login"`
			} `json:"nodes"`
			PageInfo struct {
				HasNextPage bool   `json:"hasNextPage"`
				EndCursor   string `json:"endCursor"`
			} `json:"pageInfo"`
		} `json:"organizations"`
	} `json:"viewer"`
}

// maxOrgPages bounds organization discovery, 100 per page, so a cursor that
// never ends cannot spin forever.
const maxOrgPages = 20

// Viewer returns the authenticated login together with every organization it
// belongs to. prpr uses this to discover which owners to watch, so the tool
// works for anyone who runs it without per-user configuration.
func (c *Client) Viewer(ctx context.Context) (login string, orgs []string, err error) {
	vars := map[string]any{"after": nil}
	for range maxOrgPages {
		var resp viewerResponse
		if err := c.gql.DoWithContext(ctx, viewerQuery, vars, &resp); err != nil {
			return "", nil, fmt.Errorf("could not resolve the logged-in user: %w", err)
		}
		login = resp.Viewer.Login
		for _, n := range resp.Viewer.Organizations.Nodes {
			orgs = append(orgs, n.Login)
		}
		page := resp.Viewer.Organizations.PageInfo
		if !page.HasNextPage || page.EndCursor == "" {
			break
		}
		vars["after"] = page.EndCursor
	}
	sort.Strings(orgs)
	return login, orgs, nil
}

// threadPage is how many review threads are read per pull request. GitHub has
// no count of the unresolved ones, so they are counted here.
const threadPage = 30

// searchQuery takes the fields of one kind of hit. Pull requests and issues
// are searched separately, and asking an issue search for pull request fields
// would cost as many API points as if it had found some.
//
// mergeStateStatus is left out on purpose: GitHub works it out per pull
// request while the search waits, which made a page of 60 take half again as
// long. Detail reads it for the one that is selected.
func searchQuery(fields string) string {
	return `
query($q: String!, $limit: Int!) {
  rateLimit { remaining resetAt }
  search(query: $q, type: ISSUE, first: $limit) {
    issueCount
    nodes {
      __typename
      ` + fields + `
    }
  }
}`
}

var issueSearch = searchQuery(`... on Issue {
        id
        number
        title
        body
        url
        createdAt
        updatedAt
        comments { totalCount }
        author { __typename login }
        repository { nameWithOwner }
        labels(first: 10) { nodes { name } }
        assignees(first: 10) { nodes { login } }
      }`)

var pullSearch = searchQuery(fmt.Sprintf(`... on PullRequest {
        id
        number
        title
        body
        url
        isDraft
        createdAt
        updatedAt
        additions
        deletions
        changedFiles
        reviewDecision
        mergeable
        headRefName
        headRefOid
        baseRefName
        isCrossRepository
        mergeQueueEntry { position state }
        assignees(first: 10) { nodes { login } }
        autoMergeRequest { enabledAt }
        viewerLatestReview { state commit { oid } }
        comments { totalCount }
        author { __typename login }
        repository { nameWithOwner viewerPermission defaultBranchRef { name } }
        labels(first: 10) { nodes { name } }
        reviewThreads(first: %d) { nodes { isResolved } }
        reviewRequests(first: 100) {
          nodes {
            requestedReviewer {
              __typename
              ... on User { login }
              ... on Team { combinedSlug }
            }
          }
        }
        statusCheckRollup {
          state
          contexts(first: 1) {
            checkRunCountsByState { state count }
            statusContextCountsByState { state count }
          }
        }
      }`, threadPage))

// Quota is what is left of the hourly GraphQL budget, which prpr shares with
// everything else that uses the same login. The zero value means unknown.
type Quota struct {
	Remaining int
	ResetAt   time.Time
}

// Low reports whether so little is left that prpr should stop spending it on
// automatic refreshes.
func (q Quota) Low() bool { return !q.ResetAt.IsZero() && q.Remaining < lowQuota }

// lowQuota leaves a tenth of the usual 5,000 an hour to the gh CLI and
// whatever else shares the login.
const lowQuota = 500

type rateLimit struct {
	Remaining int    `json:"remaining"`
	ResetAt   string `json:"resetAt"`
}

type stateCount struct {
	State string `json:"state"`
	Count int    `json:"count"`
}

type checkCounts struct {
	CheckRuns []stateCount `json:"checkRunCountsByState"`
	Statuses  []stateCount `json:"statusContextCountsByState"`
}

type searchResponse struct {
	RateLimit *rateLimit `json:"rateLimit"`
	Search    struct {
		IssueCount int          `json:"issueCount"`
		Nodes      []searchNode `json:"nodes"`
	} `json:"search"`
}

type searchNode struct {
	ID           string `json:"id"`
	Typename     string `json:"__typename"`
	Number       int    `json:"number"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	URL          string `json:"url"`
	IsDraft      bool   `json:"isDraft"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
	Additions    int    `json:"additions"`
	Deletions    int    `json:"deletions"`
	ChangedFiles int    `json:"changedFiles"`
	HeadRefName  string `json:"headRefName"`
	HeadRefOid   string `json:"headRefOid"`
	BaseRefName  string `json:"baseRefName"`

	IsCrossRepository bool      `json:"isCrossRepository"`
	AutoMergeRequest  *struct{} `json:"autoMergeRequest"`
	// mergeQueueEntry is null outside a merge queue.
	MergeQueueEntry *struct {
		Position int    `json:"position"`
		State    string `json:"state"`
	} `json:"mergeQueueEntry"`
	// viewerLatestReview is null until the viewer has reviewed.
	ViewerLatestReview *struct {
		State  string `json:"state"`
		Commit *struct {
			Oid string `json:"oid"`
		} `json:"commit"`
	} `json:"viewerLatestReview"`
	ReviewThreads struct {
		Nodes []struct {
			IsResolved bool `json:"isResolved"`
		} `json:"nodes"`
	} `json:"reviewThreads"`
	// reviewDecision is null in repositories without review requirements.
	ReviewDecision *string `json:"reviewDecision"`
	// mergeable is MERGEABLE, CONFLICTING or UNKNOWN.
	Mergeable string `json:"mergeable"`
	Comments  struct {
		TotalCount int `json:"totalCount"`
	} `json:"comments"`
	// author is null when the account has been deleted.
	Author *struct {
		Typename string `json:"__typename"`
		Login    string `json:"login"`
	} `json:"author"`
	Repository struct {
		NameWithOwner    string `json:"nameWithOwner"`
		ViewerPermission string `json:"viewerPermission"`
		// defaultBranchRef is null in an empty repository.
		DefaultBranchRef *struct {
			Name string `json:"name"`
		} `json:"defaultBranchRef"`
	} `json:"repository"`
	Labels struct {
		Nodes []struct {
			Name string `json:"name"`
		} `json:"nodes"`
	} `json:"labels"`
	Assignees struct {
		Nodes []struct {
			Login string `json:"login"`
		} `json:"nodes"`
	} `json:"assignees"`
	ReviewRequests struct {
		Nodes []struct {
			RequestedReviewer *struct {
				Typename     string `json:"__typename"`
				Login        string `json:"login"`
				CombinedSlug string `json:"combinedSlug"`
			} `json:"requestedReviewer"`
		} `json:"nodes"`
	} `json:"reviewRequests"`
	// statusCheckRollup is null without any checks.
	StatusCheckRollup *struct {
		State    string      `json:"state"`
		Contexts checkCounts `json:"contexts"`
	} `json:"statusCheckRollup"`
}

// searchConcurrency bounds how many scope searches are in flight at once:
// enough that a handful of orgs does not add up to a slow refresh, few enough
// to stay clear of GitHub's secondary rate limits on search.
const searchConcurrency = 4

// Search runs every scope and returns the union of what they found, most
// recently updated first.
//
// Scopes are searched separately rather than OR-ed into one query: per-scope
// semantics are unambiguous, and one scope failing (an org that enforces SAML
// SSO the token is not authorized for, say) costs only that scope's pull
// requests instead of the whole refresh. The error is non-nil only when every
// scope failed, since then there is nothing to show at all.
func (c *Client) Search(ctx context.Context, scopes []Scope) (Result, error) {
	type answer struct {
		prs     []PR
		outcome Outcome
		quota   Quota
	}
	answers := make([]answer, len(scopes))

	var wg sync.WaitGroup
	sem := make(chan struct{}, searchConcurrency)
	for i, scope := range scopes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			prs, total, partial, quota, err := c.search(ctx, scope)
			answers[i] = answer{prs: prs, quota: quota, outcome: Outcome{Scope: scope, Err: err, Total: total, Partial: partial}}
		}()
	}
	wg.Wait()

	res := Result{Outcomes: make([]Outcome, 0, len(scopes))}
	seen := make(map[string]int)
	var errs []error
	for _, a := range answers {
		res.Outcomes = append(res.Outcomes, a.outcome)
		// The searches run side by side; the last one GitHub answered is the
		// one that saw the least left.
		if !a.quota.ResetAt.IsZero() && (res.Quota.ResetAt.IsZero() || a.quota.Remaining < res.Quota.Remaining) {
			res.Quota = a.quota
		}
		if a.outcome.Err != nil {
			errs = append(errs, a.outcome.Err)
			continue
		}
		for _, pr := range a.prs {
			// Only the team search knows whose team it is.
			pr.TeamReview = a.outcome.Scope.Kind == ScopeTeamReview
			if i, ok := seen[pr.Key()]; ok {
				res.PRs[i].TeamReview = res.PRs[i].TeamReview || pr.TeamReview
				continue
			}
			seen[pr.Key()] = len(res.PRs)
			res.PRs = append(res.PRs, pr)
		}
	}
	if len(scopes) > 0 && len(errs) == len(scopes) {
		return Result{}, errors.Join(errs...)
	}

	c.findBlocked(ctx, res.PRs)
	SortPRs(res.PRs)
	return res, nil
}

const blockedQuery = `
query($ids: [ID!]!) {
  nodes(ids: $ids) {
    ... on PullRequest { id mergeStateStatus }
  }
}`

// maxBlockedLookups is how many IDs GitHub takes in one nodes query.
const maxBlockedLookups = 100

// findBlocked marks the pull requests that look ready to merge but are not.
//
// What the search returns cannot tell: a repository rule can hold a clean,
// green, approved pull request back, and in some projects holds back every
// one. mergeStateStatus knows, but is too slow to ask for on the whole list,
// so it is asked for the few it would change the answer for. Those it gives no
// answer for are left unsettled.
func (c *Client) findBlocked(ctx context.Context, prs []PR) {
	index := make(map[string]int)
	var ids []string
	for i, pr := range prs {
		if pr.ID != "" && pr.looksReady() && len(ids) < maxBlockedLookups {
			index[pr.ID] = i
			ids = append(ids, pr.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	var resp struct {
		Nodes []struct {
			ID               string `json:"id"`
			MergeStateStatus string `json:"mergeStateStatus"`
		} `json:"nodes"`
	}
	// An error can still come with the nodes that were readable.
	_ = c.gql.DoWithContext(ctx, blockedQuery, map[string]any{"ids": ids}, &resp)
	for _, n := range resp.Nodes {
		if i, ok := index[n.ID]; ok && n.MergeStateStatus != "" && n.MergeStateStatus != "UNKNOWN" {
			prs[i].Settled = true
			prs[i].Blocked = n.MergeStateStatus == "BLOCKED" || n.MergeStateStatus == "BEHIND"
		}
	}
}

// search runs a single scope, returning its pull requests, how many matched
// in total, and whether some of the matches were withheld.
//
// GitHub answers a search that hits a pull request the token may not read (in
// an org enforcing SAML SSO, say) with the readable nodes, a null in place of
// each unreadable one, and an error pointing at it. That is a partial answer,
// not a failed one: keep what was readable.
func (c *Client) search(ctx context.Context, scope Scope) (prs []PR, total int, partial bool, quota Quota, err error) {
	vars := map[string]any{"q": scope.query(), "limit": SearchLimit}
	query := pullSearch
	if scope.Issues {
		query = issueSearch
	}
	var resp searchResponse
	if err := c.gql.DoWithContext(ctx, query, vars, &resp); err != nil {
		if !nodeErrorsOnly(err) {
			return nil, 0, false, Quota{}, fmt.Errorf("pull request search for %s failed: %w", scope, err)
		}
		partial = true
	}
	prs = make([]PR, 0, len(resp.Search.Nodes))
	for _, n := range resp.Search.Nodes {
		if pr, ok := n.toPR(); ok {
			prs = append(prs, pr)
		}
	}
	if r := resp.RateLimit; r != nil {
		quota = Quota{Remaining: r.Remaining, ResetAt: parseTime(r.ResetAt)}
	}
	return prs, resp.Search.IssueCount, partial, quota, nil
}

// nodeErrorsOnly reports whether err is a GraphQL error response in which
// every error is about a single search result node, leaving the rest of the
// data intact.
func nodeErrorsOnly(err error) bool {
	var gerr *api.GraphQLError
	if !errors.As(err, &gerr) || len(gerr.Errors) == 0 {
		return false
	}
	for _, e := range gerr.Errors {
		if len(e.Path) < 3 || e.Path[0] != "search" || e.Path[1] != "nodes" {
			return false
		}
	}
	return true
}

// SortPRs orders pull requests most-recently-updated first, falling back to
// the key so the order is stable for equal timestamps.
func SortPRs(prs []PR) {
	sort.SliceStable(prs, func(i, j int) bool {
		if prs[i].UpdatedAt.Equal(prs[j].UpdatedAt) {
			return prs[i].Key() < prs[j].Key()
		}
		return prs[i].UpdatedAt.After(prs[j].UpdatedAt)
	})
}

const stateQuery = `
query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issueOrPullRequest(number: $number) {
      ... on Issue { state }
      ... on PullRequest { state }
    }
  }
}`

type stateResponse struct {
	Repository struct {
		IssueOrPullRequest struct {
			State string `json:"state"`
		} `json:"issueOrPullRequest"`
	} `json:"repository"`
}

// State reports how a pull request or issue left the open list: merged,
// closed, or still open (which happens when it was only edited into a state
// the search query no longer matches). Issues and pull requests share one
// number space per repository, so the number alone says which it is.
func (c *Client) State(ctx context.Context, repo string, number int) (State, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok {
		return "", fmt.Errorf("repository is not in owner/name form: %q", repo)
	}
	vars := map[string]any{"owner": owner, "name": name, "number": number}
	var resp stateResponse
	if err := c.gql.DoWithContext(ctx, stateQuery, vars, &resp); err != nil {
		return "", fmt.Errorf("could not read the state of %s#%d: %w", repo, number, err)
	}
	return State(resp.Repository.IssueOrPullRequest.State), nil
}
