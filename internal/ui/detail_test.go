package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/kanywst/prpr/internal/gh"
	"github.com/kanywst/prpr/internal/state"
)

func TestTheDetailLoadsHoweverItGotSelected(t *testing.T) {
	now := time.Now()
	m := loadedModel(t, 160, 40, samplePRs(now))
	m, _ = press(t, m, "d")
	if m.extraKey == "" {
		t.Fatal("opening the pane loads nothing")
	}
	first := m.detailKey
	m, _ = press(t, m, "x")
	if m.detailKey == first {
		t.Fatal("hiding did not move the selection")
	}
	m, _ = step(t, m, shownMsg{key: m.detailKey})
	if m.extraKey != m.detailKey {
		t.Errorf("loading %q, want %q", m.extraKey, m.detailKey)
	}

	// The answer to a question that a refresh has overtaken is asked again.
	m, cmd := step(t, m, extraMsg{key: m.detailKey, extra: extra{updated: now.Add(-99 * time.Hour)}})
	if m.extraKey != m.detailKey || cmd == nil {
		t.Error("an outdated answer left the pane loading with nothing under way")
	}
}

func TestReopeningTheDetailStartsAtTheTop(t *testing.T) {
	prs := samplePRs(time.Now())
	for i := range prs {
		prs[i].Body = strings.Repeat("line\n\n", 200)
	}
	m := loadedModel(t, 160, 40, prs)
	for _, k := range []string{"d", "J", "ctrl+d"} {
		m, _ = press(t, m, k)
	}
	m.detail.SetYOffset(50)
	for _, k := range []string{"d", "j", "d"} {
		m, _ = press(t, m, k)
	}
	if got := m.detail.YOffset(); got != 0 {
		t.Errorf("the next pull request opens scrolled to %d", got)
	}
}

func TestAnOlderStateIsNotSavedOverANewerOne(t *testing.T) {
	var saved []int
	m := New(Config{Fetcher: &fakeFetcher{}, SaveState: func(s state.State) error {
		saved = append(saved, len(s.Done))
		return nil
	}})
	var cmds []tea.Cmd
	for n := 1; n <= 2; n++ {
		m.remember(gh.PR{Repo: "o/r", Number: n}, gh.StateMerged)
		cmds = append(cmds, m.saveStateCmd())
	}
	cmds[1]()
	cmds[0]()
	if len(saved) != 1 || saved[0] != 2 {
		t.Errorf("saved lists of %v, want only the newest one of 2", saved)
	}
}

func TestAMissingMergeStateKeepsTheLastOne(t *testing.T) {
	now := time.Now()
	pr := gh.PR{Repo: "o/r", Number: 1, Author: "kanywst", Check: gh.CheckSuccess, CanMerge: true, UpdatedAt: now, Blocked: true, Settled: true}
	m := loadedModel(t, 100, 30, []gh.PR{pr})
	m.notify = true
	pr.Blocked, pr.Settled = false, false
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: []gh.PR{pr}}, at: now})
	if got := m.facts(m.prs[0]).next; got != gh.NextBlocked {
		t.Errorf("next = %v, want it to stay %v", got, gh.NextBlocked)
	}

	pr.Number = 2
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: []gh.PR{pr}}, at: now})
	if m.surelyYours(m.prs[0]) {
		t.Error("one that may be blocked counts as surely ready")
	}
}
