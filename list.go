package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/term"

	"github.com/kanywst/prpr/internal/cache"
	"github.com/kanywst/prpr/internal/config"
	"github.com/kanywst/prpr/internal/gh"
	"github.com/kanywst/prpr/internal/state"
	"github.com/kanywst/prpr/internal/ui"
)

// listed is one line of prpr list --json. Scripts read it, so fields are
// added, never renamed.
type listed struct {
	Next      string    `json:"next"`
	Yours     bool      `json:"yours"`
	Repo      string    `json:"repo"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	URL       string    `json:"url"`
	Issue     bool      `json:"issue"`
	Draft     bool      `json:"draft"`
	Checks    string    `json:"checks"`
	Review    string    `json:"review"`
	Conflict  bool      `json:"conflict"`
	StackedOn int       `json:"stacked_on,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// runList prints the list once, for a script or a status bar.
func runList(out, warn io.Writer, cfg config.Config, demoMode bool, args []string) error {
	fs := flag.NewFlagSet("prpr list", flag.ContinueOnError)
	fs.SetOutput(warn)
	asJSON := fs.Bool("json", false, "print JSON")
	cached := fs.Bool("cached", false, "print the last list prpr saw instead of asking GitHub")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var (
		prs []gh.PR
		me  string
		st  state.State
		err error
	)
	switch {
	case *cached && demoMode:
		return errors.New("--demo keeps no cache, so --cached has nothing to print")
	case *cached:
		prs, me, err = cachedList()
	default:
		prs, me, err = fetchList(warn, cfg, demoMode)
	}
	if err != nil {
		return err
	}
	if !demoMode {
		path, err := state.Path()
		if err != nil {
			return err
		}
		if st, err = state.Load(path); err != nil {
			return err
		}
	}

	rows := ui.Rows(prs, me, strings.Join(fs.Args(), " "), st, time.Now())
	if *asJSON {
		return printJSON(out, rows)
	}
	return printTable(out, rows)
}

// cachedList is the list the last run left behind.
func cachedList() (prs []gh.PR, me string, err error) {
	path, err := cache.Path()
	if err != nil {
		return nil, "", err
	}
	snap, ok := cache.Load(path)
	if !ok {
		return nil, "", errors.New("there is no cached list yet; run prpr once, or drop --cached")
	}
	return snap.PRs, snap.Me, nil
}

// fetchList runs one refresh. A scope that failed is named on warn and leaves
// the rest standing, as it does in the interface.
func fetchList(warn io.Writer, cfg config.Config, demoMode bool) (prs []gh.PR, me string, err error) {
	fetcher, err := newFetcher(demoMode)
	if err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	me, orgs, err := fetcher.Viewer(ctx)
	if err != nil {
		return nil, "", err
	}
	owners := cfg.Owners
	if len(owners) == 0 {
		owners = ui.DiscoveredOwners(me, orgs, cfg.ExcludeOwners)
	}
	scopes := gh.Scopes(owners, me, gh.Wide{
		Authored: cfg.Authored, ReviewRequests: cfg.ReviewRequests, TeamReviews: cfg.TeamReviews, Issues: cfg.Issues,
	})
	if len(scopes) == 0 {
		return nil, me, nil
	}
	res, err := fetcher.Search(ctx, scopes)
	if err != nil {
		return nil, "", err
	}
	for _, o := range res.Outcomes {
		switch {
		case o.Err != nil:
			fmt.Fprintf(warn, "prpr: skipped %s: %v\n", o.Scope, o.Err)
		case o.Partial:
			fmt.Fprintf(warn, "prpr: some of %s could not be read\n", o.Scope)
		case o.Truncated():
			fmt.Fprintf(warn, "prpr: %s has %d open, of which %d are listed\n", o.Scope, o.Total, gh.SearchLimit)
		}
	}
	return res.PRs, me, nil
}

func printJSON(out io.Writer, rows []ui.Row) error {
	list := make([]listed, len(rows))
	for i, r := range rows {
		list[i] = listed{
			Next: r.Next.String(), Yours: r.Next.Yours(),
			Repo: r.PR.Repo, Number: r.PR.Number, Title: r.PR.Title, Author: r.PR.Author, URL: r.PR.URL,
			Issue: r.PR.IsIssue, Draft: r.PR.IsDraft,
			Checks: strings.ToLower(string(r.PR.Check)), Review: strings.ToLower(string(r.PR.Review)),
			Conflict: r.PR.Conflicts(), StackedOn: r.Parent,
			CreatedAt: r.PR.CreatedAt, UpdatedAt: r.PR.UpdatedAt,
		}
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}

// printTable lines the columns up in a terminal, and separates them by tabs
// anywhere else.
func printTable(out io.Writer, rows []ui.Row) error {
	t := term.FromEnv()
	width, _, err := t.Size()
	if err != nil {
		width = 80
	}
	table := tableprinter.New(out, t.IsTerminalOutput(), width)
	for _, r := range rows {
		table.AddField(r.Next.String(), tableprinter.WithTruncate(nil))
		table.AddField(r.PR.Key(), tableprinter.WithTruncate(nil))
		table.AddField(r.PR.Title)
		table.AddField(r.PR.Author)
		if !t.IsTerminalOutput() {
			table.AddField(r.PR.URL)
		}
		table.EndRow()
	}
	return table.Render()
}
