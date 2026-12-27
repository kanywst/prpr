package ui

import (
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
	"github.com/kanywst/prpr/internal/state"
)

func press(t *testing.T, m Model, k string) (Model, tea.Cmd) {
	t.Helper()
	code, _ := utf8.DecodeRuneInString(k)
	return step(t, m, tea.KeyPressMsg{Code: code, Text: k})
}

// movesPRs has one pull request per kind of move, least urgent first.
func movesPRs(now time.Time) []gh.PR {
	pr := func(n int, author string, change func(*gh.PR)) gh.PR {
		p := gh.PR{
			Number: n, Title: fmt.Sprintf("change %d", n), Repo: "0-draft/api", Author: author,
			Check: gh.CheckSuccess, Mergeable: gh.MergeableClean, CanMerge: true,
			HeadRef: fmt.Sprintf("b%d", n), BaseRef: "main",
			UpdatedAt: now.Add(-time.Duration(n) * time.Minute), CreatedAt: now.Add(-time.Duration(n) * time.Hour),
			URL: fmt.Sprintf("https://github.com/0-draft/api/pull/%d", n),
		}
		change(&p)
		return p
	}
	return []gh.PR{
		pr(1, "kanywst", func(p *gh.PR) { p.IsDraft = true }),
		pr(2, "alice", func(p *gh.PR) { p.Check = gh.CheckFailure }),
		pr(3, "kanywst", func(*gh.PR) {}),
		pr(4, "kanywst", func(p *gh.PR) { p.Mergeable = gh.MergeableConflict }),
		pr(5, "alice", func(p *gh.PR) { p.Reviewers = []string{"kanywst"} }),
		pr(6, "bob", func(p *gh.PR) { p.Reviewers = []string{"kanywst"} }),
	}
}

func TestNextMoveOrder(t *testing.T) {
	m := loadedModel(t, 120, 40, movesPRs(time.Now()))
	m.order = sortNext
	m.recompute()
	// Reviews first, the longest-waiting on top, then what is mine to repair,
	// to merge, somebody else's, and the draft.
	if got, want := numbers(m.visible), []int{6, 5, 4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
	header := ansi.Strip(m.headerView(m.metrics()))
	for _, want := range []string{"2 to review", "1 to fix", "1 to merge"} {
		if !strings.Contains(header, want) {
			t.Errorf("header %q does not say %q", header, want)
		}
	}
	if !strings.Contains(m.windowTitle(), "4 for you") {
		t.Errorf("window title = %q, want what waits on the viewer in it", m.windowTitle())
	}
}

func TestColumnsLineUp(t *testing.T) {
	now := time.Now()
	prs := movesPRs(now)
	prs[2].Number, prs[2].Title = 12345, "日本語のタイトル "+strings.Repeat("長い", 60)
	prs[4].Repo = "0-draft/" + strings.Repeat("long", 20)
	for _, lang := range []Lang{LangEN, LangJA} {
		for w := minWidth - 2; w <= 200; w += 3 {
			m := loadedModel(t, 120, 40, prs)
			m.s = Catalog(lang)
			m.pinned = map[string]bool{prs[0].Key(): true}
			if got := ansi.StringWidth(m.headerRow(w)); got != w {
				t.Fatalf("%s header is %d cells, want %d", lang, got, w)
			}
			for i, pr := range m.visible {
				for _, text := range []bool{false, true} {
					m.textIcons = text
					for _, cozy := range []bool{false, true} {
						for _, l := range m.rowView(pr, i == 0, w, cozy) {
							if got := ansi.StringWidth(l); got != w {
								t.Fatalf("%s row #%d (cozy %v) is %d cells, want %d: %q", lang, pr.Number, cozy, got, w, ansi.Strip(l))
							}
						}
					}
				}
			}
		}
	}
}

func TestATallerTerminalNeverShowsFewerRows(t *testing.T) {
	last := 0
	for h := minHeight; h <= 60; h++ {
		m := loadedModel(t, 80, h, manyPRs(60, time.Now()))
		rows := m.metrics().rows
		if rows < last {
			t.Fatalf("height %d shows %d rows, height %d showed %d", h, rows, h-1, last)
		}
		last = rows
	}
	if m := loadedModel(t, 80, 24, manyPRs(60, time.Now())); m.metrics().rows < 18 {
		t.Errorf("80x24 shows %d rows, want most of the screen", m.metrics().rows)
	}
}

func TestTheActiveTabIsAlwaysOnScreen(t *testing.T) {
	for _, lang := range []Lang{LangEN, LangJA} {
		for w := minWidth; w <= 140; w += 5 {
			m := loadedModel(t, w, 24, samplePRs(time.Now()))
			m.s, m.issues = Catalog(lang), true
			for _, tab := range m.tabs() {
				m.tab = tab
				m.recompute()
				out := m.render()
				assertFits(t, out, w, 24)
				if row := ansi.Strip(strings.Split(out, "\n")[tabRow]); !strings.Contains(row, "▸ "+tab.label(m.s, true)) {
					t.Fatalf("%s width %d: tab %q is not in %q", lang, w, tab.label(m.s, true), row)
				}
			}
		}
	}
}

func TestTabsByNumberAndClick(t *testing.T) {
	m := loadedModel(t, 120, 40, samplePRs(time.Now()))
	m, _ = press(t, m, "3")
	if m.tab != tabReview {
		t.Fatalf("3 opened tab %d, want the third", m.tab)
	}
	m, _ = press(t, m, "9")
	if m.tab != tabReview {
		t.Error("a digit past the last tab moved somewhere")
	}
	row := ansi.Strip(strings.Split(m.render(), "\n")[tabRow])
	before, _, ok := strings.Cut(row, "mine")
	if !ok {
		t.Fatalf("no mine tab in %q", row)
	}
	x := ansi.StringWidth(before)
	m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: tabRow})
	if m.tab != tabMine {
		t.Errorf("a click on mine opened tab %d", m.tab)
	}
}

func TestHidingLastsUntilAnUpdate(t *testing.T) {
	now := time.Now()
	prs := samplePRs(now)
	m := loadedModel(t, 120, 40, prs)
	var saved state.State
	m.saveState = func(s state.State) error { saved = s; return nil }

	m, cmd := press(t, m, "x")
	drain(cmd)
	if got := numbers(m.visible); !slices.Equal(got, []int{127, 12}) {
		t.Fatalf("after hiding #128 the list is %v", got)
	}
	if _, ok := saved.Hidden["0-draft/api#128"]; !ok {
		t.Error("what was hidden was not saved")
	}
	if out := ansi.Strip(m.render()); !strings.Contains(out, "1 hidden") {
		t.Error("nothing on screen says that something is hidden")
	}
	if m.counts()[tabAll] != 2 {
		t.Errorf("the tab counts %d, want what it shows", m.counts()[tabAll])
	}

	// A refresh that brings nothing new leaves it hidden.
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: prs}, at: now})
	if len(m.visible) != 2 {
		t.Fatal("a refresh brought it back")
	}
	shown, _ := press(t, m, "X")
	if len(shown.visible) != 3 {
		t.Error("X did not show the hidden one")
	}
	next := slices.Clone(prs)
	next[0].UpdatedAt = now
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now})
	if len(m.visible) != 3 {
		t.Error("an updated pull request stayed hidden")
	}
}

func TestPinnedStayOnTop(t *testing.T) {
	m := loadedModel(t, 120, 40, samplePRs(time.Now()))
	m, _ = press(t, m, "G")
	m, _ = press(t, m, "p")
	for range sortOrders {
		if m.visible[0].Number != 12 {
			t.Errorf("order %v puts #%d on top, want the pinned #12", m.order, m.visible[0].Number)
		}
		m, _ = press(t, m, "s")
	}
	if pr, _ := m.selected(); pr.Number != 12 {
		t.Errorf("the cursor went to #%d", pr.Number)
	}
	m, _ = press(t, m, "p")
	if len(m.pinned) != 0 {
		t.Error("a second p did not unpin it")
	}
}

func TestTheDoneTabRemembers(t *testing.T) {
	m := loadedModel(t, 120, 40, samplePRs(time.Now()))
	var saved state.State
	m.saveState = func(s state.State) error { saved = s; return nil }
	gone := gh.PR{Number: 99, Repo: "0-draft/api", Title: "landed", Author: "kanywst"}
	m, cmd := step(t, m, goneMsg{pr: gone, state: gh.StateMerged})
	drain(cmd)
	// One nobody can account for is not known to be done.
	m, _ = step(t, m, goneMsg{pr: gh.PR{Number: 98, Repo: "0-draft/api"}, state: gh.StateOpen})
	if len(saved.Done) != 1 || len(m.done) != 1 {
		t.Fatalf("saved %d, kept %d, want 1 each", len(saved.Done), len(m.done))
	}

	m.tab = tabDone
	m.recompute()
	m.farewells = nil
	out := ansi.Strip(m.render())
	if !strings.Contains(out, "landed") || !strings.Contains(out, "merged") {
		t.Errorf("the done tab does not show it:\n%s", out)
	}
	m, _ = press(t, m, "x")
	if len(m.hidden) != 0 {
		t.Error("something finished can be hidden")
	}
	for i := range 2 * state.MaxDone {
		m.remember(gh.PR{Number: i, Repo: "o/r"}, gh.StateClosed)
	}
	if len(m.done) != state.MaxDone {
		t.Errorf("remembers %d, want at most %d", len(m.done), state.MaxDone)
	}
}

func TestDetailLoadsOnceTheCursorRests(t *testing.T) {
	now := time.Now()
	f := &fakeFetcher{me: "kanywst", detail: gh.Detail{
		Failing:  []gh.FailedCheck{{Name: "unit tests", URL: "https://ci/1"}},
		Verdicts: []gh.Verdict{{Login: "alice", State: gh.ReviewApproved}},
	}}
	m := loadedModel(t, 140, 40, samplePRs(now))
	m.fetcher = f
	m, _ = press(t, m, "j")
	m = rest(t, m)
	if len(f.detailed) != 0 {
		t.Fatal("detail was fetched with the pane closed")
	}
	m, cmd := press(t, m, "d")
	if out := ansi.Strip(m.render()); !strings.Contains(out, m.s.DetailLoading) {
		t.Error("the pane does not say it is loading")
	}
	for _, msg := range drain(cmd) {
		m, _ = step(t, m, msg)
	}
	out := ansi.Strip(m.render())
	if !strings.Contains(out, "unit tests") || !strings.Contains(out, "✅ alice") || strings.Contains(out, m.s.DetailLoading) {
		t.Errorf("the pane lacks what was fetched:\n%s", out)
	}
	// Coming back to it does not ask again; an update does.
	if _, cmd := step(t, m, settleMsg{"0-draft/api#127"}); cmd != nil {
		t.Error("fetched again for nothing")
	}
	next := samplePRs(now)
	next[1].UpdatedAt = now
	_, cmd = step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now})
	drain(cmd)
	if len(f.detailed) != 2 {
		t.Errorf("fetched %v, want it once more after the update", f.detailed)
	}
}

func TestAFailedDetailSaysSo(t *testing.T) {
	m := loadedModel(t, 140, 40, samplePRs(time.Now()))
	m.fetcher = &fakeFetcher{err: errors.New("no")}
	m, cmd := press(t, m, "d")
	for _, msg := range drain(cmd) {
		m, _ = step(t, m, msg)
	}
	if out := ansi.Strip(m.render()); !strings.Contains(out, m.s.DetailUnavailable) || !strings.Contains(out, "feat/rate-limiter") {
		t.Errorf("want the notice next to what is known:\n%s", out)
	}
}

func TestDetailLayouts(t *testing.T) {
	for _, tt := range []struct {
		w, h                int
		split, stack, whole bool
	}{{140, 30, true, false, false}, {100, 40, false, true, false}, {80, 24, false, false, true}} {
		m := loadedModel(t, tt.w, tt.h, manyPRs(60, time.Now()))
		m, _ = press(t, m, "d")
		mt := m.metrics()
		if mt.splitDetail != tt.split || mt.stackDetail != tt.stack || mt.fullDetail != tt.whole {
			t.Errorf("%dx%d: beside %v below %v whole %v", tt.w, tt.h, mt.splitDetail, mt.stackDetail, mt.fullDetail)
		}
		out := m.render()
		assertFits(t, out, tt.w, tt.h)
		if got := len(strings.Split(out, "\n")); got != tt.h {
			t.Errorf("%dx%d: rendered %d lines", tt.w, tt.h, got)
		}
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.detailOpen {
			t.Error("esc did not close the pane")
		}
	}
}

func TestMarkdownBody(t *testing.T) {
	m := loadedModel(t, 140, 40, nil)
	out := ansi.Strip(m.markdown("<!-- describe\nyour change -->\n# Why\n\n**bold** and ![x](https://tracker/pixel.png)", 60))
	if strings.Contains(out, "describe") || strings.Contains(out, "**") || !strings.Contains(out, "Why") {
		t.Errorf("markdown = %q", out)
	}
	if m.markdown("<!-- only a template -->", 60) != "" {
		t.Error("an empty body rendered as something")
	}
	for _, l := range strings.Split(m.markdown(strings.Repeat("word ", 200), 40), "\n") {
		if ansi.StringWidth(l) > 40 {
			t.Fatalf("line of %d cells in a pane of 40", ansi.StringWidth(l))
		}
	}
}

func TestHelpNamesEveryKeyAtAnySize(t *testing.T) {
	keys := reflect.ValueOf(DefaultKeyMap(english)).NumField()
	n := 0
	for _, g := range DefaultKeyMap(english).groups() {
		n += len(g)
	}
	if n != keys {
		t.Errorf("the help lists %d bindings of %d", n, keys)
	}
	for _, size := range []struct{ w, h int }{{minWidth, minHeight}, {80, 24}, {140, 50}} {
		m := loadedModel(t, size.w, size.h, manyPRs(5, time.Now()))
		m, _ = press(t, m, "?")
		seen := ""
		for range 100 {
			out := m.render()
			assertFits(t, out, size.w, size.h)
			seen += ansi.Strip(out)
			m, _ = press(t, m, "j")
		}
		for _, want := range []string{"suspend", "quit", "checks failing", "needs:"} {
			if !strings.Contains(seen, want) {
				t.Errorf("%dx%d: scrolling through the help never shows %q", size.w, size.h, want)
			}
		}
		m, cmd := press(t, m, "q")
		if m.helpOpen || cmd != nil {
			t.Error("q in the help box should close it, not the program")
		}
	}
}

func TestTheFooterAlwaysHasHelpAndQuit(t *testing.T) {
	for w := minWidth; w <= 160; w++ {
		m := loadedModel(t, w, 24, manyPRs(5, time.Now()))
		if out := ansi.Strip(m.footerView()); !strings.Contains(out, "? help") || !strings.Contains(out, "q quit") || !strings.HasSuffix(out, "1/5") {
			t.Fatalf("width %d: footer = %q", w, out)
		}
	}
}

func TestNotifiesWhatBecameYours(t *testing.T) {
	now := time.Now()
	prs := movesPRs(now)
	m := loadedModel(t, 120, 40, prs)
	next := slices.Clone(prs)
	next[1].Reviewers = []string{"kanywst"} // #2 now asks for a review
	next[2].Title = "still ready"           // #3 was the viewer's move already

	notified := func(m Model) string {
		_, cmd := step(t, m, prsMsg{res: gh.Result{PRs: next}, at: now})
		for _, msg := range drain(cmd) {
			if s := fmt.Sprintf("%+v", msg); strings.Contains(s, "OnlyWhenUnfocused:true") {
				return s
			}
		}
		return ""
	}
	if got := notified(m); got != "" {
		t.Errorf("notified without being asked to: %s", got)
	}
	m.notify = true
	if got := notified(m); !strings.Contains(got, "review: 0-draft/api#2") || strings.Contains(got, "ready") {
		t.Errorf("notification = %s, want #2 alone", got)
	}
}

func TestPollingAwayAndOnALowQuota(t *testing.T) {
	m := loadedModel(t, 120, 40, samplePRs(time.Now()))
	m.interval = time.Minute
	due := func(after time.Duration) bool {
		m.now = m.lastFetch.Add(after)
		return m.refreshDue()
	}
	if !due(time.Minute) {
		t.Fatal("no refresh after an interval")
	}
	m.focused = false
	if due(time.Hour) {
		t.Error("polls without focus though notifications are off")
	}
	m.notify = true
	if due(time.Minute) || !due(awayInterval) {
		t.Error("without focus it should poll at awayInterval")
	}
	m.focused = true
	m.quota = gh.Quota{Remaining: 10, ResetAt: m.lastFetch.Add(30 * time.Minute)}
	if due(time.Minute) || !due(lowQuotaInterval) {
		t.Error("a low quota should slow the polling down")
	}
	m.now = m.lastFetch
	if !strings.Contains(m.warning(), "quota") {
		t.Errorf("warning = %q, want the quota", m.warning())
	}
	if !due(31 * time.Minute) {
		t.Error("still slowed down after the reset")
	}
}

func TestCopyFallsBackToTheTerminal(t *testing.T) {
	t.Setenv("SSH_TTY", "")
	m := loadedModel(t, 120, 40, samplePRs(time.Now()))
	system := writeClipboard
	defer func() { writeClipboard = system }()
	var got string
	writeClipboard = func(s string) error { got = s; return nil }
	_, cmd := press(t, m, "b")
	if msgs := drain(cmd); got != "feat/rate-limiter" || len(msgs) != 1 || msgs[0] != (noticeMsg{m.s.CopiedBranch}) {
		t.Errorf("b copied %q and reported %v", got, msgs)
	}
	writeClipboard = func(string) error { return os.ErrNotExist }
	_, cmd = press(t, m, "y")
	msgs := drain(cmd)
	if len(msgs) != 2 || !slices.Contains(msgs, tea.Msg(noticeMsg{m.s.ClipboardSent})) {
		t.Errorf("without a clipboard y gave %v, want the terminal asked and a notice", msgs)
	}
}

func TestTheCursorKeepsItsPlaceWhenItsRowLeaves(t *testing.T) {
	now := time.Now()
	prs := manyPRs(10, now)
	m := loadedModel(t, 120, 40, prs)
	m.cursor = 5
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: slices.Delete(slices.Clone(prs), 5, 6)}, at: now})
	if m.cursor != 5 {
		t.Errorf("cursor = %d, want it to stay at 5", m.cursor)
	}
}

func TestScrollMargin(t *testing.T) {
	m := loadedModel(t, 80, 24, manyPRs(60, time.Now()))
	rows := m.metrics().rows
	for range 30 {
		m, _ = press(t, m, "j")
	}
	if below := m.offset + rows - 1 - m.cursor; below != scrollMargin {
		t.Errorf("%d rows below the cursor, want %d", below, scrollMargin)
	}
}

func TestQueries(t *testing.T) {
	pr := gh.PR{
		Number: 1, Title: "feat: retry", Repo: "0-draft/api", Author: "kanywst", Labels: []string{"good first issue"},
		HeadRef: "feat/retry", BaseRef: "release/1", Check: gh.CheckFailure, Additions: 1200,
	}
	f := facts{me: "kanywst", next: gh.NextFixChecks, parent: 7, stale: true, arrived: true}
	for query, want := range map[string]bool{
		"-api": false, "-worker": true, "-is:failing": false, "-is:draft": true, "-": true, "-is:": true,
		"author:kany": true, "author:@me": true, "author:alice": false, "author:": true, "-author:@me": false,
		"repo:api": true, "repo:feat": false, "label:good": true, "base:release": true, "head:retry": true, "head:main": false,
		"is:yours": true, "is:ready": false, "is:stacked": true, "is:stale": true, "is:new": true, "is:updated": false,
		"is:large": true, "is:small": false, "is:unresolved": false,
		"needs:fix": true, "needs:me": false, "needs:merge": false,
		// A title that merely looks qualified is still found.
		"feat:": true,
	} {
		if got := matchesQuery(pr, query, f); got != want {
			t.Errorf("%q = %v, want %v", query, got, want)
		}
	}
}

func TestCompletion(t *testing.T) {
	for in, want := range map[string]string{
		"is:fa": "is:failing", "api -is:dr": "api -is:draft", "au": "author:", "needs:m": "needs:merge",
		"zzz": "zzz", "": "", "is:draft ": "is:draft ", "is:draft": "is:draft",
	} {
		if got := complete(in); got != want {
			t.Errorf("complete(%q) = %q, want %q", in, got, want)
		}
	}
	m := loadedModel(t, 80, 24, samplePRs(time.Now()))
	m, _ = press(t, m, "/")
	for _, r := range "is:fai" {
		m, _ = press(t, m, string(r))
	}
	if out := ansi.Strip(m.footerView()); !strings.Contains(out, "⇥ is:failing") {
		t.Errorf("footer %q does not offer the completion", out)
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.filter.Value() != "is:failing" || len(m.visible) != 1 {
		t.Errorf("tab gave %q with %d rows", m.filter.Value(), len(m.visible))
	}
}

func TestTextIsReadable(t *testing.T) {
	lum := func(c interface{ RGBA() (r, g, b, a uint32) }) float64 {
		r, g, b, _ := c.RGBA()
		lin := func(v uint32) float64 {
			x := float64(v) / 0xffff
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
	}
	contrast := func(a, b float64) float64 { return (max(a, b) + 0.05) / (min(a, b) + 0.05) }
	for _, dark := range []bool{true, false} {
		th := NewTheme(dark)
		bg := 1.0
		if dark {
			bg = 0.013 // #1E1E2E, lighter than most dark backgrounds
		}
		for name, c := range map[string]interface{ RGBA() (r, g, b, a uint32) }{
			"Pink": th.Pink, "Lavender": th.Lavender, "Mint": th.Mint, "Sky": th.Sky, "Peach": th.Peach,
			"Rose": th.Rose, "Text": th.Text, "Subtle": th.Subtle, "Dim": th.Dim,
		} {
			if got := contrast(lum(c), bg); got < 4.5 {
				t.Errorf("dark=%v: %s has contrast %.2f, want 4.5", dark, name, got)
			}
			if name == "Dim" {
				continue // never on the selected row
			}
			if got := contrast(lum(c), lum(th.Selected)); got < 4 {
				t.Errorf("dark=%v: %s on the selected row has contrast %.2f, want 4", dark, name, got)
			}
		}
	}
}

func TestRows(t *testing.T) {
	now := time.Now()
	prs := movesPRs(now)
	st := state.State{Hidden: map[string]time.Time{prs[4].Key(): now}}
	rows := Rows(prs, "kanywst", "-is:draft", st, now)
	got := make([]string, len(rows))
	for i, r := range rows {
		got[i] = fmt.Sprintf("%d:%s", r.PR.Number, r.Next)
	}
	if want := []string{"6:review", "4:rebase", "3:merge", "2:wait-author"}; !slices.Equal(got, want) {
		t.Errorf("Rows = %v, want %v", got, want)
	}
}

func TestTheCursorStaysOnTopUntilTheFirstKey(t *testing.T) {
	now := time.Now()
	old := gh.PR{Repo: "o/r", Number: 1, Author: "alice", UpdatedAt: now}
	asked := gh.PR{Repo: "o/r", Number: 2, Author: "alice", UpdatedAt: now, Reviewers: []string{"kanywst"}}
	top := func(m Model) int {
		pr, _ := m.selected()
		return pr.Number
	}

	idle := loadedModel(t, 100, 30, []gh.PR{old})
	idle.order = sortNext
	idle, _ = step(t, idle, prsMsg{res: gh.Result{PRs: []gh.PR{old, asked}}, at: now})
	if got := top(idle); got != 2 {
		t.Errorf("untouched, the cursor is on #%d, want the new first row #2", got)
	}

	used := loadedModel(t, 100, 30, []gh.PR{old})
	used.order = sortNext
	used, _ = press(t, used, "k")
	used, _ = step(t, used, prsMsg{res: gh.Result{PRs: []gh.PR{old, asked}}, at: now})
	if got := top(used); got != 1 {
		t.Errorf("after a key, the cursor is on #%d, want it to stay on #1", got)
	}
}
