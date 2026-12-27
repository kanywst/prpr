package ui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/kanywst/prpr/internal/cache"
	"github.com/kanywst/prpr/internal/gh"
)

// fakeFetcher serves canned responses, one page per refresh, so tests can walk
// a model through a sequence of refreshes without touching the network.
type fakeFetcher struct {
	me     string
	orgs   []string
	pages  [][]gh.PR
	calls  int
	states map[string]gh.State
	err    error

	detail   gh.Detail
	detailed []string
}

func (f *fakeFetcher) Viewer(context.Context) (login string, orgs []string, err error) {
	if f.err != nil {
		return "", nil, f.err
	}
	return f.me, f.orgs, nil
}

func (f *fakeFetcher) Search(_ context.Context, scopes []gh.Scope) (gh.Result, error) {
	if f.err != nil {
		return gh.Result{}, f.err
	}
	page := f.pages[min(f.calls, len(f.pages)-1)]
	f.calls++
	res := gh.Result{PRs: page}
	for _, s := range scopes {
		res.Outcomes = append(res.Outcomes, gh.Outcome{Scope: s})
	}
	return res, nil
}

func (f *fakeFetcher) State(_ context.Context, repo string, number int) (gh.State, error) {
	pr := gh.PR{Repo: repo, Number: number}
	if s, ok := f.states[pr.Key()]; ok {
		return s, nil
	}
	return gh.StateOpen, nil
}

func (f *fakeFetcher) Detail(_ context.Context, repo string, number int) (gh.Detail, error) {
	f.detailed = append(f.detailed, gh.PR{Repo: repo, Number: number}.Key())
	return f.detail, f.err
}

// step applies one message and asserts the model type came back intact.
func step(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	got, ok := next.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want ui.Model", next)
	}
	return got, cmd
}

// rest lets the cursor settle on the row it is on, as if the user had paused
// there.
func rest(t *testing.T, m Model) Model {
	t.Helper()
	pr, _ := m.selected()
	m, _ = step(t, m, settleMsg{pr.Key()})
	return m
}

// drain runs a command to completion, flattening batches into a message list.
func drain(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case nil:
		return nil
	case tea.BatchMsg:
		var out []tea.Msg
		for _, c := range msg {
			out = append(out, drain(c)...)
		}
		return out
	default:
		return []tea.Msg{msg}
	}
}

// testModel builds a sized, themed model ready to receive messages.
func testModel(t *testing.T, f Fetcher) Model {
	t.Helper()
	m := New(Config{Fetcher: f, Interval: time.Minute, Timeout: time.Second})
	m.applyTheme(true)
	m, _ = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	return m
}

// samplePRs is a small, deliberately varied fixture.
func samplePRs(now time.Time) []gh.PR {
	return []gh.PR{
		{
			Number: 128, Title: "api: add rate limiter", Repo: "0-draft/api",
			Author: "kanywst", Check: gh.CheckSuccess, Review: gh.ReviewApproved,
			Additions: 142, Deletions: 9, ChangedFiles: 5, Comments: 3,
			HeadRef: "feat/rate-limiter", BaseRef: "main",
			URL: "https://github.com/0-draft/api/pull/128", UpdatedAt: now.Add(-2 * time.Hour),
		},
		{
			Number: 127, Title: "fix: nil deref on empty body", Repo: "0-draft/api",
			Author: "alice", Check: gh.CheckPending, Review: gh.ReviewRequired,
			Reviewers: []string{"kanywst"}, Additions: 8, Deletions: 2,
			URL: "https://github.com/0-draft/api/pull/127", UpdatedAt: now.Add(-5 * time.Hour),
		},
		{
			Number: 12, Title: "docs: update README", Repo: "kanywst/prpr",
			Author: "kanywst", Check: gh.CheckFailure, IsDraft: true,
			Additions: 31, URL: "https://github.com/kanywst/prpr/pull/12",
			UpdatedAt: now.Add(-7 * 24 * time.Hour),
		},
	}
}

func TestInitDiscoversOwners(t *testing.T) {
	f := &fakeFetcher{me: "kanywst", orgs: []string{"0-draft"}, pages: [][]gh.PR{nil}}
	m := testModel(t, f)

	var owners *ownersMsg
	for _, msg := range drain(m.Init()) {
		if o, ok := msg.(ownersMsg); ok {
			owners = &o
		}
	}
	if owners == nil {
		t.Fatal("Init did not produce an ownersMsg")
	}
	// The viewer's own account comes first, then every org they belong to.
	if got, want := owners.owners, []string{"kanywst", "0-draft"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("owners = %v, want %v", got, want)
	}
}

func TestPinnedOwnersSkipDiscovery(t *testing.T) {
	f := &fakeFetcher{me: "kanywst", orgs: []string{"0-draft"}, pages: [][]gh.PR{nil}}
	m := New(Config{Fetcher: f, Owners: []string{"someone-else"}, Interval: time.Minute, Timeout: time.Second})

	var me, fetched bool
	for _, msg := range drain(m.Init()) {
		switch msg := msg.(type) {
		case ownersMsg:
			t.Errorf("pinned owners still ran discovery: %v", msg)
		case meMsg:
			// The login is still resolved, so the identity tabs keep working.
			me = msg.me == "kanywst"
		case prsMsg:
			fetched = true
		}
	}
	if !me {
		t.Error("Init did not resolve the viewer's login")
	}
	// The pinned owners are enough to fetch; the login lookup does not gate it.
	if !fetched {
		t.Error("Init did not fetch the pinned owners")
	}
}

func TestFailedDiscoveryIsRetried(t *testing.T) {
	f := &fakeFetcher{err: errors.New("offline")}
	m := testModel(t, f)

	for _, msg := range drain(m.Init()) {
		m, _ = step(t, m, msg)
	}
	if m.lastErr == nil || len(m.owners) != 0 {
		t.Fatalf("after a failed start: lastErr=%v owners=%v", m.lastErr, m.owners)
	}

	// Once the interval passes, the next refresh retries discovery rather than
	// giving up because there are no owners to fetch.
	f.err = nil
	f.me, f.pages = "kanywst", [][]gh.PR{nil}
	m.now = m.lastFetch.Add(2 * time.Minute)
	if !m.refreshDue() {
		t.Fatal("refreshDue() = false after a failed discovery")
	}
	var found bool
	for _, msg := range drain(m.refreshCmd()) {
		if o, ok := msg.(ownersMsg); ok && o.me == "kanywst" {
			found = true
		}
	}
	if !found {
		t.Error("refresh did not retry owner discovery")
	}
}

func TestTabsPartitionByViewer(t *testing.T) {
	now := time.Now()
	f := &fakeFetcher{me: "kanywst", pages: [][]gh.PR{samplePRs(now)}}
	m := testModel(t, f)
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: samplePRs(now)}, at: now})

	counts := m.counts()
	for _, tt := range []struct {
		tab  tabID
		want int
	}{
		{tabAll, 3},
		{tabMine, 2},      // #128 and #12 are authored by kanywst
		{tabReview, 1},    // #127 requests a review from kanywst
		{tabElsewhere, 0}, // every sample lives under a watched owner
		{tabDraft, 1},     // #12 is a draft
	} {
		if got := counts[tt.tab]; got != tt.want {
			t.Errorf("counts[%v] = %d, want %d", tt.tab, got, tt.want)
		}
	}

	m.tab = tabReview
	m.recompute()
	if len(m.visible) != 1 || m.visible[0].Number != 127 {
		t.Errorf("review tab = %v, want just #127", m.visible)
	}
}

func TestBotsHaveTheirOwnTab(t *testing.T) {
	now := time.Now()
	bump := gh.PR{
		Number: 131, Title: "chore(deps): bump x", Repo: "0-draft/api",
		Author: "dependabot", IsBot: true, IsDraft: true,
		UpdatedAt: now.Add(-time.Hour),
	}
	asked := gh.PR{
		Number: 9, Title: "chore(deps): bump y", Repo: "elsewhere/lib",
		Author: "renovate", IsBot: true, Reviewers: []string{"kanywst"},
		UpdatedAt: now.Add(-2 * time.Hour),
	}
	prs := append(samplePRs(now), bump, asked)

	m := testModel(t, &fakeFetcher{me: "kanywst", pages: [][]gh.PR{prs}})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: prs}, at: now})

	counts := m.counts()
	for _, tt := range []struct {
		tab  tabID
		want int
	}{
		{tabAll, 3},       // the bots stay out of everything
		{tabReview, 2},    // ...but a review asked of you by name is yours
		{tabElsewhere, 0}, // renovate's PR is outside the owners, and still a bot
		{tabDraft, 1},     // dependabot's draft is not counted
		{tabBots, 2},
	} {
		if got := counts[tt.tab]; got != tt.want {
			t.Errorf("counts[%v] = %d, want %d", tt.tab, got, tt.want)
		}
	}
}

func TestFilterNarrowsAndKeepsSelection(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{me: "kanywst", pages: [][]gh.PR{samplePRs(now)}})
	m, _ = step(t, m, ownersMsg{me: "kanywst"})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: samplePRs(now)}, at: now})

	m.cursor = 1 // #127
	m.filter.SetValue("api")
	m.recompute()

	if len(m.visible) != 2 {
		t.Fatalf("filtered to %d PRs, want 2", len(m.visible))
	}
	// The cursor rides along with the pull request it was on.
	if pr, _ := m.selected(); pr.Number != 127 {
		t.Errorf("selection = #%d, want #127", pr.Number)
	}

	m.filter.SetValue("zzz")
	m.recompute()
	if len(m.visible) != 0 {
		t.Errorf("visible = %d, want 0", len(m.visible))
	}
	if _, ok := m.selected(); ok {
		t.Error("selected() returned a PR from an empty list")
	}
}

func TestMergeDetectionProducesFarewell(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	f := &fakeFetcher{
		me:     "kanywst",
		states: map[string]gh.State{"0-draft/api#127": gh.StateMerged},
	}
	m := testModel(t, f)
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst"}})

	// First refresh: no farewells, because there is no previous list to diff.
	m, cmd := step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now})
	if msgs := drain(cmd); len(msgs) != 0 {
		t.Fatalf("first refresh emitted %v, want nothing", msgs)
	}

	// Second refresh with #127 gone: prpr asks GitHub how it ended.
	remaining := []gh.PR{all[0], all[2]}
	m, cmd = step(t, m, prsMsg{res: gh.Result{PRs: remaining}, at: now.Add(time.Minute)})

	msgs := drain(cmd)
	if len(msgs) != 1 {
		t.Fatalf("second refresh emitted %d messages, want 1", len(msgs))
	}
	gone, ok := msgs[0].(goneMsg)
	if !ok {
		t.Fatalf("got %T, want goneMsg", msgs[0])
	}
	if gone.pr.Number != 127 || gone.state != gh.StateMerged {
		t.Fatalf("goneMsg = #%d %s, want #127 MERGED", gone.pr.Number, gone.state)
	}

	m, _ = step(t, m, gone)
	if len(m.farewells) != 1 {
		t.Fatalf("farewells = %d, want 1", len(m.farewells))
	}
	if m.farewells[0].state != gh.StateMerged {
		t.Errorf("farewell state = %s, want MERGED", m.farewells[0].state)
	}
}

func TestFarewellsExpireAndAreCapped(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{})
	m.now = now

	for i := range maxFarewells + 3 {
		m, _ = step(t, m, goneMsg{pr: gh.PR{Repo: "o/r", Number: i}, state: gh.StateMerged})
	}
	if len(m.farewells) != maxFarewells {
		t.Fatalf("farewells = %d, want capped at %d", len(m.farewells), maxFarewells)
	}

	m, _ = step(t, m, tickMsg(now.Add(farewellLife+time.Second)))
	if len(m.farewells) != 0 {
		t.Errorf("farewells = %d after expiry, want 0", len(m.farewells))
	}
}

func TestRefreshPausesWhileUnfocused(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m.owners = []string{"kanywst"}
	m.loading = false
	m.lastFetch = now.Add(-2 * time.Minute) // well past the interval
	m.now = now

	if !m.refreshDue() {
		t.Fatal("refreshDue() = false, want true when the interval has elapsed")
	}

	m, _ = step(t, m, tea.BlurMsg{})
	if m.refreshDue() {
		t.Error("refreshDue() = true while blurred; polling should pause")
	}

	m, _ = step(t, m, tea.FocusMsg{})
	if !m.refreshDue() {
		t.Error("refreshDue() = false after refocus, want true")
	}
}

func TestBrowserFailureDoesNotDisturbARefresh(t *testing.T) {
	// Opening a pull request can fail while a refresh is in flight. That is
	// not a fetch error: the refresh must keep going and the list must not be
	// marked as failed.
	orig := openURL
	openURL = func(string) error { return errors.New("LSOpenURLsWithRole() failed") }
	t.Cleanup(func() { openURL = orig })

	m := testModel(t, &fakeFetcher{})
	m.loading = true
	for _, msg := range drain(m.openCmd("https://github.com/kanywst/prpr/pull/1")) {
		m, _ = step(t, m, msg)
	}
	if !m.loading {
		t.Error("a browser failure ended the refresh in flight")
	}
	if m.lastErr != nil {
		t.Errorf("a browser failure was recorded as a fetch error: %v", m.lastErr)
	}
	if m.flash != m.s.BrowserFailed {
		t.Errorf("flash = %q, want %q", m.flash, m.s.BrowserFailed)
	}
}

func TestChecksKeyOpensTheChecksPage(t *testing.T) {
	var opened []string
	orig := openURL
	openURL = func(u string) error { opened = append(opened, u); return nil }
	t.Cleanup(func() { openURL = orig })

	now := time.Now()
	issue := gh.PR{
		Number: 7, Title: "crash on start", Repo: "0-draft/api", Author: "alice",
		IsIssue: true, URL: "https://github.com/0-draft/api/issues/7", UpdatedAt: now,
	}
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst"})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: append([]gh.PR{issue}, samplePRs(now)...)}, at: now})

	pr, _ := m.selected()
	if !pr.IsIssue {
		t.Fatalf("selected #%d first, want the issue", pr.Number)
	}
	m, cmd := step(t, m, tea.KeyPressMsg{Code: 'c', Text: "c"})
	if msgs := drain(cmd); len(msgs) != 0 || len(opened) != 0 {
		t.Errorf("c on an issue opened %v", opened)
	}
	if m.flash != m.s.IssueNoChecks {
		t.Errorf("flash = %q, want %q", m.flash, m.s.IssueNoChecks)
	}

	m, _ = step(t, m, tea.KeyPressMsg{Code: 'j', Text: "j"})
	pr, _ = m.selected()
	_, cmd = step(t, m, tea.KeyPressMsg{Code: 'c', Text: "c"})
	drain(cmd)
	if want := pr.URL + "/checks"; len(opened) != 1 || opened[0] != want {
		t.Errorf("opened %v, want [%s]", opened, want)
	}
}

func TestErrorDefersRetryByOneInterval(t *testing.T) {
	m := testModel(t, &fakeFetcher{})
	m.owners = []string{"kanywst"}

	m, _ = step(t, m, errMsg{errors.New("boom")})
	if m.loading {
		t.Error("loading stayed true after an error")
	}
	if m.lastErr == nil {
		t.Error("lastErr was not recorded")
	}
	// Without this, a failing endpoint would be retried every tick.
	m.now = time.Now()
	if m.refreshDue() {
		t.Error("refreshDue() = true immediately after an error")
	}
}

func TestCursorStaysInsideTheList(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst"})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: samplePRs(now)}, at: now})

	for range 10 {
		m, _ = step(t, m, tea.KeyPressMsg{Code: 'j', Text: "j"})
	}
	if m.cursor != len(m.visible)-1 {
		t.Errorf("cursor = %d after over-scrolling down, want %d", m.cursor, len(m.visible)-1)
	}

	for range 10 {
		m, _ = step(t, m, tea.KeyPressMsg{Code: 'k', Text: "k"})
	}
	if m.cursor != 0 {
		t.Errorf("cursor = %d after over-scrolling up, want 0", m.cursor)
	}
}

func TestScrollingKeepsCursorVisible(t *testing.T) {
	now := time.Now()
	many := make([]gh.PR, 50)
	for i := range many {
		many[i] = gh.PR{
			Number: i, Title: "pr", Repo: "o/r", Author: "kanywst",
			UpdatedAt: now.Add(-time.Duration(i) * time.Minute),
		}
	}

	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst"})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: many}, at: now})

	rows := m.metrics().rows
	m.cursor = len(many) - 1
	m.clampCursor()

	if m.cursor < m.offset || m.cursor >= m.offset+rows {
		t.Errorf("cursor %d outside the visible window [%d, %d)", m.cursor, m.offset, m.offset+rows)
	}
	if want := len(many) - rows; m.offset != want {
		t.Errorf("offset = %d, want %d", m.offset, want)
	}
}

func TestEscapeClearsTheFilterWithoutQuitting(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst"})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: samplePRs(now)}, at: now})

	// Filter, accept it with enter, then press esc to clear: esc used to be a
	// quit key, so this sequence killed the program instead.
	m, _ = step(t, m, tea.KeyPressMsg{Code: '/', Text: "/"})
	m.filter.SetValue("readme")
	m.recompute()
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mode != modeList {
		t.Fatal("enter did not leave filter mode")
	}

	m, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.quit {
		t.Fatal("esc quit the program")
	}
	if cmd != nil {
		t.Errorf("esc produced a command (%T); it should only clear the filter", cmd())
	}
	if m.filter.Value() != "" {
		t.Errorf("filter = %q after esc, want cleared", m.filter.Value())
	}
	if len(m.visible) != 3 {
		t.Errorf("visible = %d after clearing, want 3", len(m.visible))
	}

	// A second esc, with nothing to clear, must still not quit.
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.quit {
		t.Error("esc on an unfiltered list quit the program")
	}
}

func TestFilterModeRoundTrip(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst"})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: samplePRs(now)}, at: now})

	m, _ = step(t, m, tea.KeyPressMsg{Code: '/', Text: "/"})
	if m.mode != modeFilter {
		t.Fatal("pressing / did not enter filter mode")
	}
	// While filtering, the real terminal cursor is placed in the input.
	if m.cursor2D() == nil {
		t.Error("cursor2D() = nil in filter mode, want a placed cursor")
	}

	m.filter.SetValue("readme")
	m.recompute()
	if len(m.visible) != 1 {
		t.Fatalf("filtered to %d, want 1", len(m.visible))
	}

	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.mode != modeList {
		t.Error("escape did not leave filter mode")
	}
	if m.filter.Value() != "" {
		t.Errorf("filter = %q after escape, want cleared", m.filter.Value())
	}
	if len(m.visible) != 3 {
		t.Errorf("visible = %d after clearing the filter, want 3", len(m.visible))
	}
	if m.cursor2D() != nil {
		t.Error("cursor2D() returned a cursor outside filter mode")
	}
}

func TestFailedScopeCarriesItsPRsOver(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now})

	// 0-draft could not be searched this time; only kanywst/prpr#12 came back.
	res := gh.Result{
		PRs: []gh.PR{all[2]},
		Outcomes: []gh.Outcome{
			{Scope: gh.OwnerScope("kanywst"), Total: 1},
			{Scope: gh.OwnerScope("0-draft"), Err: errors.New("SAML")},
		},
	}
	m, cmd := step(t, m, prsMsg{res: res, at: now.Add(time.Minute)})

	if msgs := drain(cmd); len(msgs) != 0 {
		t.Errorf("a failed scope's PRs were treated as gone: %v", msgs)
	}
	if len(m.prs) != 3 {
		t.Errorf("list has %d PRs, want all 3 kept", len(m.prs))
	}
	if !strings.Contains(m.warning(), "0-draft") {
		t.Errorf("warning = %q, want it to name 0-draft", m.warning())
	}
}

func TestCappedScopeDoesNotWaveAtOpenPRs(t *testing.T) {
	m := testModel(t, &fakeFetcher{})
	pr := gh.PR{Repo: "o/r", Number: 1}

	m, _ = step(t, m, goneMsg{pr: pr, state: gh.StateOpen, capped: true})
	if len(m.farewells) != 0 {
		t.Error("a PR pushed past the page cap got a farewell")
	}
	// A capped PR that really merged still gets its moment.
	m, _ = step(t, m, goneMsg{pr: pr, state: gh.StateMerged, capped: true})
	if len(m.farewells) != 1 {
		t.Error("a merged PR under a capped scope got no farewell")
	}
}

func TestElsewhereTabAndScopes(t *testing.T) {
	now := time.Now()
	m := New(Config{
		Fetcher: &fakeFetcher{}, Interval: time.Minute, Timeout: time.Second,
		Authored: true, ReviewRequests: true,
	})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})

	scopes := m.scopes()
	kinds := make([]gh.ScopeKind, 0, len(scopes))
	for _, s := range scopes {
		kinds = append(kinds, s.Kind)
	}
	want := []gh.ScopeKind{gh.ScopeOwner, gh.ScopeOwner, gh.ScopeAuthor, gh.ScopeReviewRequested}
	if !slices.Equal(kinds, want) {
		t.Errorf("scopes = %v, want %v", kinds, want)
	}

	outside := gh.PR{Repo: "Someone/lib", Number: 4, Author: "kanywst", UpdatedAt: now}
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: append(samplePRs(now), outside)}, at: now})
	m.tab = tabElsewhere
	m.recompute()
	if len(m.visible) != 1 || m.visible[0].Key() != outside.Key() {
		t.Errorf("elsewhere tab = %v, want just %s", m.visible, outside.Key())
	}
}

func TestDiscoveryHonorsExcludeOwners(t *testing.T) {
	f := &fakeFetcher{me: "kanywst", orgs: []string{"0-draft", "Noisy"}, pages: [][]gh.PR{nil}}
	m := New(Config{Fetcher: f, ExcludeOwners: []string{"noisy"}, Interval: time.Minute, Timeout: time.Second})

	for _, msg := range drain(m.discoverOwnersCmd()) {
		o, ok := msg.(ownersMsg)
		if !ok {
			t.Fatalf("got %T, want ownersMsg", msg)
		}
		if !slices.Equal(o.owners, []string{"kanywst", "0-draft"}) {
			t.Errorf("owners = %v, want the excluded org dropped", o.owners)
		}
	}
}

func TestNoScopesDoesNotSpinForever(t *testing.T) {
	m := testModel(t, &fakeFetcher{})
	// Every owner excluded, and the searches outside them turned off.
	m, cmd := step(t, m, ownersMsg{me: "kanywst"})
	if cmd != nil || m.loading || !m.ready {
		t.Fatalf("with no scopes: cmd=%v loading=%v ready=%v, want a settled empty list", cmd != nil, m.loading, m.ready)
	}
}

func TestEmptyRefreshClearsAnEarlierError(t *testing.T) {
	// A start-up that could not reach GitHub records an error. The retry that
	// then settles with nothing to search has succeeded, and must not leave
	// the header saying the refresh failed.
	m := testModel(t, &fakeFetcher{})
	m, _ = step(t, m, errMsg{errors.New("offline")})
	m, _ = step(t, m, ownersMsg{me: "kanywst"})
	if m.lastErr != nil {
		t.Errorf("lastErr = %v after a successful empty refresh, want nil", m.lastErr)
	}
}

func TestSubmittedOutsideReviewLeavesQuietly(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst"}})

	outside := gh.PR{Repo: "someone/lib", Number: 7, Author: "alice", Reviewers: []string{"kanywst"}, UpdatedAt: now}
	outcomes := []gh.Outcome{{Scope: gh.OwnerScope("kanywst")}, {Scope: gh.ReviewRequestedScope("kanywst")}}
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: []gh.PR{outside}, Outcomes: outcomes}, at: now})

	m, cmd := step(t, m, prsMsg{res: gh.Result{Outcomes: outcomes}, at: now.Add(time.Minute)})
	if msgs := drain(cmd); len(msgs) != 0 {
		t.Errorf("a reviewed outside PR was looked up for a farewell: %v", msgs)
	}
	if len(m.prs) != 0 {
		t.Errorf("list = %v, want it gone", m.prs)
	}
}

// stateErrFetcher fails every State lookup.
type stateErrFetcher struct{ fakeFetcher }

func (stateErrFetcher) State(context.Context, string, int) (gh.State, error) {
	return "", errors.New("lookup failed")
}

func TestCappedPRWithFailedLookupStillWaves(t *testing.T) {
	m := testModel(t, &stateErrFetcher{})
	msgs := drain(m.stateCmd(gh.PR{Repo: "o/r", Number: 1}, true, false))
	if len(msgs) != 1 {
		t.Fatalf("got %d messages, want 1", len(msgs))
	}
	m, _ = step(t, m, msgs[0])
	if len(m.farewells) != 1 {
		t.Error("a capped PR whose state lookup failed vanished without a farewell")
	}
}

func TestCappedReviewRequestIsLookedUp(t *testing.T) {
	now := time.Now()
	m := testModel(t, &fakeFetcher{})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst"}})

	outside := gh.PR{Repo: "someone/lib", Number: 7, Author: "alice", Reviewers: []string{"kanywst"}, UpdatedAt: now}
	outcomes := []gh.Outcome{
		{Scope: gh.OwnerScope("kanywst")},
		{Scope: gh.ReviewRequestedScope("kanywst"), Total: gh.SearchLimit + 1},
	}
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: []gh.PR{outside}, Outcomes: outcomes}, at: now})

	// Pushed past the cap of a truncated review-request search: that is not
	// evidence the review was done, so prpr asks rather than dropping it.
	_, cmd := step(t, m, prsMsg{res: gh.Result{Outcomes: outcomes}, at: now.Add(time.Minute)})
	msgs := drain(cmd)
	if len(msgs) != 1 {
		t.Fatalf("got %d messages, want a state lookup", len(msgs))
	}
	if g, ok := msgs[0].(goneMsg); !ok || !g.capped {
		t.Errorf("got %#v, want a capped goneMsg", msgs[0])
	}
}

func TestCachedListShowsAtOnceAndWavesAtWhatMergedMeanwhile(t *testing.T) {
	now := time.Now()
	cached := samplePRs(now)
	var saved []cache.Snapshot
	f := &fakeFetcher{
		me:     "kanywst",
		orgs:   []string{"0-draft"},
		states: map[string]gh.State{"0-draft/api#127": gh.StateMerged},
	}
	m := New(Config{
		Fetcher: f, Interval: time.Minute, Timeout: time.Second, Authored: true,
		Cached: &cache.Snapshot{
			Me: "kanywst", Owners: []string{"kanywst", "0-draft"},
			PRs: cached, At: now.Add(-3 * time.Hour),
		},
		SaveCache: func(s cache.Snapshot) error { saved = append(saved, s); return nil },
	})
	m.applyTheme(true)
	m, _ = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})

	if !m.ready || len(m.visible) != len(cached) {
		t.Fatalf("ready = %v, visible = %d; want the cached list on screen", m.ready, len(m.visible))
	}
	if !strings.Contains(m.statusView(80), "3h") {
		t.Errorf("status %q does not say how old the cache is", m.statusView(80))
	}

	// The cached login is confirmed before anything is searched as it.
	var owners *ownersMsg
	for _, msg := range drain(m.Init()) {
		if o, ok := msg.(ownersMsg); ok {
			owners = &o
		}
	}
	if owners == nil {
		t.Fatal("a cached start did not re-run discovery")
	}
	m, _ = step(t, m, *owners)

	fresh := slices.DeleteFunc(slices.Clone(cached), func(pr gh.PR) bool { return pr.Number == 127 })
	m, cmd := step(t, m, prsMsg{res: gh.Result{PRs: fresh}, at: now})
	for _, msg := range drain(cmd) {
		m, _ = step(t, m, msg)
	}

	if len(m.farewells) != 1 || m.farewells[0].pr.Number != 127 || m.farewells[0].state != gh.StateMerged {
		t.Errorf("farewells = %+v, want #127 merged while prpr was closed", m.farewells)
	}
	if !m.cachedAt.IsZero() {
		t.Error("the list is still marked cached after a refresh landed")
	}
	if len(saved) != 1 || len(saved[0].PRs) != len(fresh) || saved[0].Me != "kanywst" {
		t.Errorf("saved = %+v, want the fresh list", saved)
	}
}

func TestCachedListFromAnotherAccountIsNotWavedAt(t *testing.T) {
	now := time.Now()
	f := &fakeFetcher{me: "kanywst", pages: [][]gh.PR{nil}}
	m := New(Config{
		Fetcher: f, Interval: time.Minute, Timeout: time.Second, Authored: true,
		Cached: &cache.Snapshot{
			Me: "someone-else", Owners: []string{"someone-else"},
			PRs: []gh.PR{{Number: 1, Repo: "someone-else/repo", Author: "someone-else", UpdatedAt: now}},
			At:  now.Add(-time.Hour),
		},
	})

	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst"}})
	if len(m.prs) != 0 {
		t.Fatalf("prs = %v, want the other account's list dropped", m.prs)
	}
	_, cmd := step(t, m, prsMsg{res: gh.Result{}, at: now})
	if msgs := drain(cmd); len(msgs) != 0 {
		t.Errorf("refresh emitted %v, want no farewell lookups", msgs)
	}
}

func TestEmptyDiscoveryReplacesCachedOwners(t *testing.T) {
	// Discovery can legitimately find no owners (the viewer excluded, no
	// orgs). That answer must replace the cached owners, which here belong to
	// another account, rather than leave them searched under the new one.
	now := time.Now()
	m := New(Config{
		Fetcher: &fakeFetcher{me: "kanywst"}, Interval: time.Minute, Timeout: time.Second,
		ExcludeOwners: []string{"kanywst"},
		Cached: &cache.Snapshot{
			Me: "someone-else", Owners: []string{"someone-else", "their-org"},
			PRs: []gh.PR{{Number: 1, Repo: "their-org/repo", Author: "x", UpdatedAt: now}},
			At:  now.Add(-time.Hour),
		},
	})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: nil})
	if len(m.owners) != 0 || len(m.scopes()) != 0 || len(m.prs) != 0 {
		t.Errorf("owners=%v scopes=%v prs=%d, want the other account's owners and list gone",
			m.owners, m.scopes(), len(m.prs))
	}
}

func TestCachedListRespectsPinnedOwners(t *testing.T) {
	now := time.Now()
	m := New(Config{
		Fetcher: &fakeFetcher{me: "kanywst", orgs: []string{"0-draft"}},
		Owners:  []string{"kanywst"}, Interval: time.Minute, Timeout: time.Second,
		Cached: &cache.Snapshot{
			Me: "kanywst", Owners: []string{"kanywst", "0-draft"}, PRs: samplePRs(now), At: now,
		},
	})
	// Only kanywst/prpr#12 is under the pinned owner.
	if len(m.prs) != 1 || m.prs[0].Number != 12 {
		t.Errorf("prs = %v, want only what the pinned owner covers", m.prs)
	}
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	if len(m.owners) != 1 || m.owners[0] != "kanywst" {
		t.Errorf("owners = %v, discovery replaced the pinned owners", m.owners)
	}
}

func TestCachedStartWithPinnedOwnersSurvivesAFailedLookup(t *testing.T) {
	now := time.Now()
	f := &fakeFetcher{err: errors.New("offline")}
	m := New(Config{
		Fetcher: f, Owners: []string{"kanywst"}, Interval: time.Minute, Timeout: time.Second, Authored: true,
		Cached: &cache.Snapshot{Me: "kanywst", Owners: []string{"kanywst"}, PRs: samplePRs(now), At: now},
	})

	msgs := drain(m.refreshCmd())
	if len(msgs) != 1 {
		t.Fatalf("refresh emitted %v, want one ownersMsg", msgs)
	}
	o, ok := msgs[0].(ownersMsg)
	if !ok {
		t.Fatalf("refresh emitted %T, want ownersMsg so the pinned owners are still searched", msgs[0])
	}
	// #128 lives outside the pinned owner and is held only by the author scope.
	before := len(m.prs)
	if before != 2 {
		t.Fatalf("cached prs = %d, want #12 and #128", before)
	}
	m, cmd := step(t, m, o)
	if cmd == nil {
		t.Fatal("the pinned owners' fetch did not go ahead")
	}
	// The failed lookup says nothing about who is logged in: the cached login
	// and list stay, and the next refresh tries confirming again.
	if m.me != "kanywst" || len(m.prs) != before {
		t.Errorf("me = %q, prs = %d; want the cached login and all %d PRs kept", m.me, len(m.prs), before)
	}
	if !m.unverified {
		t.Error("the cached login counts as confirmed after a failed lookup")
	}
}

func TestCachedStartAppliesExcludeOwners(t *testing.T) {
	now := time.Now()
	m := New(Config{
		Fetcher: &fakeFetcher{}, ExcludeOwners: []string{"0-DRAFT"},
		Interval: time.Minute, Timeout: time.Second,
		Cached: &cache.Snapshot{Me: "kanywst", Owners: []string{"kanywst", "0-draft"}, PRs: samplePRs(now), At: now},
	})
	if len(m.owners) != 1 || len(m.prs) != 1 || m.prs[0].Number != 12 {
		t.Errorf("owners = %v, prs = %v; want 0-draft excluded from the cached list", m.owners, m.prs)
	}
}

func TestCachedStartWithNothingToSearchClearsTheCache(t *testing.T) {
	now := time.Now()
	var saved []cache.Snapshot
	m := New(Config{
		Fetcher: &fakeFetcher{}, ExcludeOwners: []string{"kanywst"},
		Interval: time.Minute, Timeout: time.Second,
		Cached:    &cache.Snapshot{Me: "kanywst", Owners: []string{"kanywst"}, PRs: samplePRs(now), At: now},
		SaveCache: func(s cache.Snapshot) error { saved = append(saved, s); return nil },
	})
	m, cmd := step(t, m, ownersMsg{me: "kanywst"})
	drain(cmd)
	if !m.cachedAt.IsZero() {
		t.Error("the cached badge outlived a refresh with nothing to search")
	}
	if len(saved) != 1 || len(saved[0].PRs) != 0 {
		t.Errorf("saved = %+v, want the empty list stored", saved)
	}
}

func TestOldCacheLooksUpOnlyWhatTheBandCanShow(t *testing.T) {
	now := time.Now()
	cached := make([]gh.PR, 0, 10)
	for i := range 10 {
		cached = append(cached, gh.PR{Number: i + 1, Repo: "kanywst/repo", Author: "alice", UpdatedAt: now})
	}
	m := New(Config{
		Fetcher: &fakeFetcher{}, Interval: time.Minute, Timeout: time.Second,
		Cached: &cache.Snapshot{Me: "kanywst", Owners: []string{"kanywst"}, PRs: cached, At: now.Add(-30 * 24 * time.Hour)},
	})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst"}})
	_, cmd := step(t, m, prsMsg{res: gh.Result{Outcomes: []gh.Outcome{{Scope: gh.OwnerScope("kanywst")}}}, at: now})
	var gone int
	for _, msg := range drain(cmd) {
		if _, ok := msg.(goneMsg); ok {
			gone++
		}
	}
	if gone != maxFarewells {
		t.Errorf("looked up %d vanished PRs, want %d", gone, maxFarewells)
	}
}

func TestDropUncoveredLeavesASavedListAlone(t *testing.T) {
	now := time.Now()
	m := New(Config{Fetcher: &fakeFetcher{}, Interval: time.Minute, Timeout: time.Second})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: samplePRs(now)}, at: now})

	// What a queued saveCmd would be encoding.
	shared := m.prs
	want := slices.Clone(shared)
	m.owners = []string{"kanywst"}
	m.dropUncovered()

	if !slices.EqualFunc(shared, want, func(a, b gh.PR) bool { return a.Key() == b.Key() }) {
		t.Errorf("dropUncovered rewrote the previous list in place: %v", shared)
	}
	if len(m.prs) != 1 {
		t.Errorf("prs = %d, want only the kanywst PR", len(m.prs))
	}
}

func TestIssuesJoinTheListWhenAskedFor(t *testing.T) {
	now := time.Now()
	assigned := gh.PR{
		Number: 140, Title: "limiter ignores Retry-After", Repo: "0-draft/api",
		Author: "alice", IsIssue: true, Assignees: []string{"kanywst"}, UpdatedAt: now,
	}
	dashboard := gh.PR{
		Number: 1, Title: "Dependency Dashboard", Repo: "0-draft/api",
		Author: "renovate", IsBot: true, IsIssue: true, UpdatedAt: now,
	}
	prs := append(samplePRs(now), assigned, dashboard)

	m := New(Config{Fetcher: &fakeFetcher{}, Interval: time.Minute, Timeout: time.Second, Issues: true, Authored: true})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: prs}, at: now})

	var issueScopes int
	for _, s := range m.scopes() {
		if s.Issues {
			issueScopes++
		}
	}
	if issueScopes != 3 {
		t.Errorf("issue scopes = %d, want one per PR scope (3)", issueScopes)
	}

	counts := m.counts()
	for _, tt := range []struct {
		tab  tabID
		want int
	}{
		{tabAll, 4},    // the three PRs and the assigned issue
		{tabReview, 2}, // #127's review request and the assigned issue
		{tabIssues, 1}, // the bot's issue goes to the bots tab
		{tabDraft, 1},
		{tabBots, 1},
	} {
		if got := counts[tt.tab]; got != tt.want {
			t.Errorf("counts[%v] = %d, want %d", tt.tab, got, tt.want)
		}
	}
	if !slices.Contains(m.tabs(), tabIssues) || tabReview.label(m.s, true) != m.s.TabYourTurn {
		t.Error("the tab bar does not show the issues tab and your-turn label")
	}
}

func TestIssuesTabHiddenWhenIssuesAreOff(t *testing.T) {
	m := testModel(t, &fakeFetcher{})
	if slices.Contains(m.tabs(), tabIssues) {
		t.Error("the issues tab shows with issues off")
	}
	for _, s := range m.scopes() {
		if s.Issues {
			t.Errorf("issue scope %v searched with issues off", s)
		}
	}
	// Tab cycling skips the hidden tab, both ways.
	seen := map[tabID]bool{}
	tab := tabAll
	for range len(allTabs) {
		seen[tab] = true
		tab = tab.step(m.tabs(), 1)
	}
	if seen[tabIssues] || tabAll.step(m.tabs(), -1) != tabDone {
		t.Errorf("cycling visited %v", seen)
	}
}

// manyPRs returns n pull requests, most recently updated first.
func manyPRs(n int, now time.Time) []gh.PR {
	out := make([]gh.PR, n)
	for i := range out {
		out[i] = gh.PR{
			Number: 1000 - i, Title: fmt.Sprintf("pr %d", i), Repo: "kanywst/prpr",
			Author: "alice", URL: fmt.Sprintf("https://github.com/kanywst/prpr/pull/%d", 1000-i),
			UpdatedAt: now.Add(-time.Duration(i) * time.Minute),
		}
	}
	return out
}

func TestClickBelowTheLastRowSelectsNothing(t *testing.T) {
	// The list is padded below its last whole row. A click there must not
	// select the next pull request down, which is not drawn.
	m := loadedModel(t, 120, 42, manyPRs(30, time.Now()))
	m.cozy = true
	m.applySize()
	mt := m.metrics()
	if mt.listH < mt.rows*mt.rowLines {
		t.Fatalf("setup: listH=%d rows=%d rowLines=%d leaves no padding", mt.listH, mt.rows, mt.rowLines)
	}
	y := m.listTop() + mt.listH - 1
	m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 10, Y: y})
	if m.cursor != 0 || m.offset != 0 {
		t.Errorf("click on the padding moved cursor to %d (offset %d), want it left alone", m.cursor, m.offset)
	}
}

func TestClickInTheSplitDetailPaneKeepsTheSelection(t *testing.T) {
	m := loadedModel(t, 140, 40, manyPRs(5, time.Now()))
	m, _ = step(t, m, tea.KeyPressMsg{Code: 'd', Text: "d"})
	mt := m.metrics()
	if !mt.splitDetail {
		t.Fatal("setup: detail pane is not side by side")
	}
	before := m.detailKey
	x := 2 + mt.listW + 3 + mt.detailW/2
	y := m.listTop() + 2*mt.rowLines
	m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
	if m.cursor != 0 || m.detailKey != before {
		t.Errorf("click in the detail pane moved the selection: cursor=%d detail %q -> %q", m.cursor, before, m.detailKey)
	}

	// A click on the list side still selects.
	m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 4, Y: y})
	if m.cursor != 2 {
		t.Errorf("click on list row 2 left cursor at %d", m.cursor)
	}
}

func TestWithheldPRIsKeptUntilALookupSaysItClosed(t *testing.T) {
	// A partial search (one hit in an org refusing the token) may have
	// withheld any pull request it covers. Those are kept and asked about:
	// one still open stays without a farewell, one that merged leaves with
	// one, and the header says the search was partial.
	now := time.Now()
	merged := gh.PR{Repo: "kanywst/prpr", Number: 1, Author: "kanywst", UpdatedAt: now}
	open := gh.PR{Repo: "kanywst/prpr", Number: 2, Author: "kanywst", UpdatedAt: now.Add(-time.Minute)}
	f := &fakeFetcher{me: "kanywst", states: map[string]gh.State{merged.Key(): gh.StateMerged}}
	m := testModel(t, f)
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: []gh.PR{merged, open}}, at: now})

	partial := []gh.Outcome{{Scope: gh.OwnerScope("kanywst"), Partial: true}}
	m, cmd := step(t, m, prsMsg{res: gh.Result{Outcomes: partial}, at: now.Add(time.Minute)})
	if len(m.prs) != 2 {
		t.Fatalf("prs = %v, want both kept while their fate is unknown", m.prs)
	}
	if !strings.Contains(m.warning(), "kanywst") {
		t.Errorf("warning() = %q, want it to name the partial scope", m.warning())
	}

	for _, msg := range drain(cmd) {
		m, _ = step(t, m, msg)
	}
	if len(m.prs) != 1 || m.prs[0].Key() != open.Key() {
		t.Errorf("prs = %v, want only the still-open one left", m.prs)
	}
	if len(m.farewells) != 1 || m.farewells[0].pr.Key() != merged.Key() {
		t.Errorf("farewells = %v, want one for the merged pull request", m.farewells)
	}
}

func TestOverlappingLookupsWaveAtAWithheldPROnce(t *testing.T) {
	// A second refresh can land before the first lookup returns and ask
	// again. Both answers say merged; only one farewell is due.
	now := time.Now()
	merged := gh.PR{Repo: "kanywst/prpr", Number: 1, Author: "kanywst", UpdatedAt: now}
	f := &fakeFetcher{me: "kanywst", states: map[string]gh.State{merged.Key(): gh.StateMerged}}
	m := testModel(t, f)
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: []gh.PR{merged}}, at: now})

	partial := []gh.Outcome{{Scope: gh.OwnerScope("kanywst"), Partial: true}}
	m, first := step(t, m, prsMsg{res: gh.Result{Outcomes: partial}, at: now.Add(time.Minute)})
	m, second := step(t, m, prsMsg{res: gh.Result{Outcomes: partial}, at: now.Add(2 * time.Minute)})
	for _, msg := range append(drain(first), drain(second)...) {
		m, _ = step(t, m, msg)
	}
	if len(m.farewells) != 1 {
		t.Errorf("got %d farewells, want 1", len(m.farewells))
	}
}

func TestWheelOverTheSeparatorScrollsTheDetailPane(t *testing.T) {
	// The wheel and a click must agree on where the list ends: the first
	// separator column is not the list.
	m := loadedModel(t, 140, 40, manyPRs(5, time.Now()))
	m, _ = step(t, m, tea.KeyPressMsg{Code: 'd', Text: "d"})
	mt := m.metrics()
	if !mt.splitDetail {
		t.Fatal("setup: detail pane is not side by side")
	}
	m, _ = step(t, m, tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: mt.listW + 2, Y: m.listTop()})
	if m.cursor != 0 {
		t.Errorf("wheel on the separator moved the list cursor to %d", m.cursor)
	}
}

func TestArrivalsAreMarkedUntilTheCursorReachesThem(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})

	// The first list has nothing to compare against.
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all[1:]}, at: now})
	if len(m.arrived) != 0 {
		t.Fatalf("arrived = %v after the first refresh, want none", m.arrived)
	}

	// #128 joins at the top, above the cursor, which stays on #127.
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now.Add(time.Minute)})
	if !m.arrived["0-draft/api#128"] || len(m.arrived) != 1 {
		t.Fatalf("arrived = %v, want only #128", m.arrived)
	}
	if !strings.Contains(strings.Join(m.rowView(all[0], false, 80, false), "\n"), arrivedIcon) {
		t.Error("the row of an arrival does not carry the arrival icon")
	}

	// It stays marked across a refresh that still has it.
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now.Add(2 * time.Minute)})
	if !m.arrived["0-draft/api#128"] {
		t.Fatal("the arrival mark did not survive a refresh")
	}

	// Moving onto it clears it.
	m, _ = step(t, m, tea.KeyPressMsg{Code: 'k', Text: "k"})
	if pr, _ := m.selected(); pr.Number != 128 {
		t.Fatalf("cursor on #%d, want #128", pr.Number)
	}
	if !m.arrived["0-draft/api#128"] {
		t.Error("passing over a row already counted as seeing it")
	}
	m = rest(t, m)
	if len(m.arrived) != 0 {
		t.Errorf("arrived = %v after the cursor reached it, want none", m.arrived)
	}
}

func TestChangesAreMarkedUntilTheCursorReachesThem(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now})

	// #127's checks finish. #12's go from failed to errored, which the row
	// shows as the same red, so that is not a change worth a mark.
	next := slices.Clone(all)
	next[1].Check = gh.CheckSuccess
	next[2].Check = gh.CheckError
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now.Add(time.Minute)})
	if !m.changed["0-draft/api#127"] || len(m.changed) != 1 {
		t.Fatalf("changed = %v, want only #127", m.changed)
	}
	if !strings.Contains(strings.Join(m.rowView(next[1], false, 80, false), "\n"), changedIcon) {
		t.Error("the row of a change does not carry the change icon")
	}

	// It stays marked across a refresh that changes nothing more.
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now.Add(2 * time.Minute)})
	if !m.changed["0-draft/api#127"] {
		t.Fatal("the change mark did not survive a refresh")
	}

	// Moving onto it clears it.
	m, _ = step(t, m, tea.KeyPressMsg{Code: 'j', Text: "j"})
	if pr, _ := m.selected(); pr.Number != 127 {
		t.Fatalf("cursor on #%d, want #127", pr.Number)
	}
	m = rest(t, m)
	if len(m.changed) != 0 {
		t.Errorf("changed = %v after the cursor reached it, want none", m.changed)
	}
}

func TestAnArrivalIsNotAlsoAChange(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all[1:]}, at: now})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now.Add(time.Minute)})

	next := slices.Clone(all)
	next[0].Check = gh.CheckFailure
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now.Add(2 * time.Minute)})
	if !m.arrived["0-draft/api#128"] || len(m.changed) != 0 {
		t.Errorf("arrived = %v, changed = %v, want #128 arrived and nothing changed", m.arrived, m.changed)
	}
}

func TestCachedStartMarksWhatChangedMeanwhile(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	m := New(Config{
		Fetcher: &fakeFetcher{me: "kanywst"}, Interval: time.Minute, Timeout: time.Second,
		Owners: []string{"kanywst", "0-draft"},
		Cached: &cache.Snapshot{Me: "kanywst", Owners: []string{"kanywst", "0-draft"}, PRs: all, At: now.Add(-time.Hour)},
	})
	m.applyTheme(true)
	m, _ = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})

	next := slices.Clone(all)
	next[1].Review = gh.ReviewChanges
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now})
	if !m.changed["0-draft/api#127"] || len(m.changed) != 1 {
		t.Errorf("changed = %v, want #127, reviewed while prpr was closed", m.changed)
	}
}

func TestCachedStartMarksWhatArrivedMeanwhile(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	f := &fakeFetcher{me: "kanywst"}
	m := New(Config{
		Fetcher: f, Interval: time.Minute, Timeout: time.Second,
		Owners: []string{"kanywst", "0-draft"},
		Cached: &cache.Snapshot{Me: "kanywst", Owners: []string{"kanywst", "0-draft"}, PRs: all[1:], At: now.Add(-time.Hour)},
	})
	m.applyTheme(true)
	m, _ = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})

	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now})
	if !m.arrived["0-draft/api#128"] || len(m.arrived) != 1 {
		t.Errorf("arrived = %v, want #128, opened while prpr was closed", m.arrived)
	}
}

func TestARecoveredScopeIsNotAnArrival(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	for i := range all {
		all[i].CreatedAt = now.Add(-30 * 24 * time.Hour)
	}
	opened := gh.PR{Number: 129, Title: "new", Repo: "0-draft/api", Author: "alice", CreatedAt: now.Add(30 * time.Second), UpdatedAt: now.Add(30 * time.Second)}

	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})

	// 0-draft refuses the first search, so only kanywst/prpr#12 is shown.
	failed := []gh.Outcome{{Scope: gh.OwnerScope("kanywst")}, {Scope: gh.OwnerScope("0-draft"), Err: errors.New("SAML")}}
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all[2:], Outcomes: failed}, at: now})

	// It answers next time, with a pull request opened in between.
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: append(slices.Clone(all), opened)}, at: now.Add(time.Minute)})
	if !m.arrived[opened.Key()] || len(m.arrived) != 1 {
		t.Errorf("arrived = %v, want only #129: the rest of 0-draft was open all along", m.arrived)
	}
}

func TestSwitchingTabsSeesTheRowItLandsOn(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all[:1]}, at: now})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now.Add(time.Minute)})
	if !m.arrived["0-draft/api#127"] {
		t.Fatalf("arrived = %v, want #127", m.arrived)
	}

	// #127 asks kanywst for a review, so it heads the review tab.
	for m.tab != tabReview {
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	}
	if pr, _ := m.selected(); pr.Number != 127 {
		t.Fatalf("review tab opens on #%d, want #127", pr.Number)
	}
	m = rest(t, m)
	if m.arrived["0-draft/api#127"] {
		t.Error("the row the tab opened on is still marked")
	}
}

func TestAConflictIsAChangeAndSurvivesAnUnknownMergeable(t *testing.T) {
	now := time.Now()
	all := samplePRs(now)
	for i := range all {
		all[i].Mergeable = gh.MergeableClean
	}
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now})

	// #128's base moves under it and it now conflicts.
	next := slices.Clone(all)
	next[0].Mergeable = gh.MergeableConflict
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now.Add(time.Minute)})
	if !m.changed["0-draft/api#128"] || len(m.changed) != 1 {
		t.Fatalf("changed = %v, want only #128", m.changed)
	}
	if !strings.Contains(strings.Join(m.rowView(next[0], false, 80, false), "\n"), conflictIcon) {
		t.Error("the row of a conflicting pull request does not carry the conflict icon")
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: 'g', Text: "g"})
	m, _ = step(t, m, tea.KeyPressMsg{Code: 'j', Text: "j"})
	m, _ = step(t, m, tea.KeyPressMsg{Code: 'k', Text: "k"})
	m = rest(t, m)
	if len(m.changed) != 0 {
		t.Fatalf("changed = %v after the cursor reached it, want none", m.changed)
	}

	// GitHub recomputes and reports every one as unknown for a while: the
	// last known state stands, and nothing is marked.
	unknown := slices.Clone(next)
	for i := range unknown {
		unknown[i].Mergeable = gh.MergeableUnknown
	}
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: unknown}, at: now.Add(2 * time.Minute)})
	if len(m.changed) != 0 {
		t.Errorf("changed = %v after an unknown mergeable, want none", m.changed)
	}
	for _, pr := range m.prs {
		if want := next[slices.IndexFunc(next, func(p gh.PR) bool { return p.Key() == pr.Key() })].Mergeable; pr.Mergeable != want {
			t.Errorf("%s: mergeable %q, want the last known %q", pr.Key(), pr.Mergeable, want)
		}
	}
}

func TestAFirstKnownConflictIsNotAChange(t *testing.T) {
	now := time.Now()
	all := samplePRs(now) // mergeable unknown, as in a cache from before it was read
	m := testModel(t, &fakeFetcher{me: "kanywst"})
	m, _ = step(t, m, ownersMsg{me: "kanywst", owners: []string{"kanywst", "0-draft"}})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: all}, at: now})

	next := slices.Clone(all)
	next[0].Mergeable = gh.MergeableConflict
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now.Add(time.Minute)})
	if len(m.changed) != 0 {
		t.Errorf("changed = %v, want none for a conflict seen for the first time", m.changed)
	}
	if !strings.Contains(strings.Join(m.rowView(m.prs[0], false, 80, false), "\n"), conflictIcon) {
		t.Error("the conflict icon is missing")
	}
}
