package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

// inbox is a model in the order and density prpr starts in, with one pull
// request per kind of move: visible is #6 #5 (review), #4 (fix), #3 (merge),
// #2 (waiting), #1 (draft).
func inbox(t *testing.T, w, h int) Model {
	t.Helper()
	m := loadedModel(t, w, h, movesPRs(time.Now()))
	m.order, m.defaultOrder, m.cozy = sortNext, sortNext, true
	m.recompute()
	m.applySize()
	return m
}

// lineOf is the first line of the screen that has text in it.
func lineOf(t *testing.T, m Model, text string) int {
	t.Helper()
	for i, l := range strings.Split(ansi.Strip(m.render()), "\n") {
		if strings.Contains(l, text) {
			return i
		}
	}
	t.Fatalf("no %q on screen:\n%s", text, ansi.Strip(m.render()))
	return 0
}

func TestSectionsFollowTheNextMove(t *testing.T) {
	m := inbox(t, 100, 40)
	last := 0
	for _, want := range []string{"Review  2", "Fix  1", "Ready to merge  1", "Waiting on others  1", "Drafts  1"} {
		at := lineOf(t, m, want)
		if at <= last {
			t.Errorf("%q is on line %d, want it below line %d", want, at, last)
		}
		last = at
	}
	m.order = sortRepo
	m.recompute()
	lineOf(t, m, "0-draft/api  6")
	m.order = sortUpdated
	m.recompute()
	if out := ansi.Strip(m.render()); strings.Contains(out, "Ready to merge") {
		t.Error("an order by time still has sections")
	}
}

func TestSectionKeysAndClicks(t *testing.T) {
	m := inbox(t, 100, 40)
	at := func(want int) {
		t.Helper()
		if pr, _ := m.selected(); pr.Number != want {
			t.Errorf("the cursor is on #%d, want #%d", pr.Number, want)
		}
	}
	m, _ = press(t, m, "]")
	at(4)
	m, _ = press(t, m, "]")
	at(3)
	m, _ = press(t, m, "[")
	at(4)

	// Both lines of a row are the row.
	y := lineOf(t, m, "change 2")
	for _, dy := range []int{-1, 0} {
		m.cursor = 0
		m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 10, Y: y + dy})
		at(2)
	}
	if m.detailOpen {
		t.Fatal("selecting a row opened the detail pane")
	}
	m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 10, Y: y})
	if !m.detailOpen {
		t.Error("a click on the selected row did not open the detail pane")
	}

	m = inbox(t, 100, 40)
	x := strings.Index(ansi.Strip(m.headerView(m.metrics())), "1 to merge") + margin
	m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: 0})
	at(3)
}

func TestCozyRowLeadsWithTheRepository(t *testing.T) {
	m := inbox(t, 100, 40)
	pr := m.visible[0]
	pr.Repo, pr.Title = "0-draft/engineering-comics", "chore(deps): bump x"
	number := fmt.Sprintf("#%d", pr.Number)
	for w, want := range map[int]string{
		100: "0-draft/engineering-comics " + number,
		36:  "engineering-comics " + number,
	} {
		lines := m.rowView(pr, false, w, true)
		first, second := ansi.Strip(lines[0]), ansi.Strip(lines[1])
		if !strings.Contains(first, want) || w == 36 && strings.Contains(first, "0-draft") {
			t.Errorf("at %d cells the first line is %q, want %q in it", w, first, want)
		}
		if strings.TrimSpace(second) != pr.Title {
			t.Errorf("at %d cells the second line is %q, want the title alone", w, second)
		}
		// The title sits right under the repository.
		before, _, _ := strings.Cut(first, want)
		indent, _, _ := strings.Cut(second, pr.Title)
		if ansi.StringWidth(before) != ansi.StringWidth(indent) {
			t.Errorf("the title is not aligned with the repository:\n%s\n%s", first, second)
		}
	}
}

func TestFoldingASection(t *testing.T) {
	m := inbox(t, 100, 40)
	m, _ = press(t, m, "z")
	if got, want := numbers(m.visible), []int{4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("with reviews folded = %v, want %v", got, want)
	}
	heading := lineOf(t, m, "▸Review  2")
	// A click on the heading opens it again, and folds it.
	for _, want := range []int{6, 4} {
		m, _ = step(t, m, tea.MouseClickMsg{Button: tea.MouseLeft, X: 5, Y: heading})
		if len(m.visible) != want {
			t.Errorf("%d rows after a click on the heading, want %d", len(m.visible), want)
		}
	}
	m, _ = press(t, m, "z")
	if len(m.visible) != 6 {
		t.Errorf("z left %d rows, want everything unfolded", len(m.visible))
	}
	// With every section folded there is still something to click.
	for _, l := range []string{"Review", "Fix", "Ready to merge", "Waiting on others", "Drafts"} {
		m.toggleFold(l)
	}
	lineOf(t, m, "▸Drafts  1")
	assertFits(t, m.render(), 100, 40)
}

func TestTheCursorIsAlwaysDrawn(t *testing.T) {
	now := time.Now()
	prs := make([]gh.PR, 0, 24)
	for i := range 24 {
		p := movesPRs(now)[i%6]
		p.Number, p.Title = 100+i, fmt.Sprintf("title-%d-", i)
		prs = append(prs, p)
	}
	for _, cozy := range []bool{true, false} {
		for _, h := range []int{minHeight, 17, 30} {
			m := loadedModel(t, 80, h, prs)
			m.order, m.cozy = sortNext, cozy
			m.recompute()
			m.applySize()
			for _, k := range []string{"j", "k"} {
				for range 25 {
					pr, _ := m.selected()
					lineOf(t, m, pr.Title)
					if first := m.slots()[m.offset]; first.part != 0 {
						t.Fatalf("the list starts on the lower half of a row")
					}
					m, _ = press(t, m, k)
				}
			}
			assertFits(t, m.render(), 80, h)
		}
	}
}

func TestUndoBringsTheHiddenBack(t *testing.T) {
	m := inbox(t, 100, 40)
	m, _ = press(t, m, "j")
	m, _ = press(t, m, "x")
	if len(m.visible) != 5 || !strings.Contains(ansi.Strip(m.footerView()), m.s.Hidden) {
		t.Fatalf("%d rows and footer %q after hiding", len(m.visible), ansi.Strip(m.footerView()))
	}
	m, _ = press(t, m, "u")
	if pr, _ := m.selected(); len(m.visible) != 6 || pr.Number != 5 {
		t.Errorf("undo left %d rows with the cursor on #%d, want 6 and #5", len(m.visible), pr.Number)
	}
	m, _ = press(t, m, "u")
	if m.flash != m.s.NothingToUndo {
		t.Errorf("a second undo said %q", m.flash)
	}
}

func TestPalette(t *testing.T) {
	typed := func(q string) Model {
		m := inbox(t, 100, 40)
		m, _ = press(t, m, ":")
		for _, r := range q {
			m, _ = press(t, m, string(r))
		}
		assertFits(t, m.render(), 100, 40)
		return m
	}
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}

	m, _ := step(t, typed("go to mine"), enter)
	if m.tab != tabMine || m.mode != modeList {
		t.Errorf("tab %d, mode %d, want mine and the list", m.tab, m.mode)
	}
	m, _ = step(t, typed("sort by old"), enter)
	if m.order != sortOldest {
		t.Errorf("order = %v, want oldest first", m.order)
	}
	m, _ = step(t, typed("change 3"), enter)
	if pr, _ := m.selected(); pr.Number != 3 {
		t.Errorf("the palette went to #%d, want #3", pr.Number)
	}
	m, _ = step(t, typed("zzzz"), enter)
	if m.mode != modeList {
		t.Error("enter on nothing left the palette open")
	}
	// Letters that are keys elsewhere are text in here.
	m = typed("q")
	if m.palette.Value() != "q" || m.quit {
		t.Error("q quit from inside the palette")
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.mode != modeList {
		t.Error("esc did not close the palette")
	}

	for w := minWidth; w <= 120; w += 7 {
		m := loadedModel(t, w, minHeight, movesPRs(time.Now()))
		m, _ = press(t, m, ":")
		for range len(m.entries()) {
			assertFits(t, m.render(), w, minHeight)
			m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
		}
		if m.paletteAt != 0 {
			t.Error("moving past the last entry did not wrap around")
		}
	}
}

func TestThePaletteLeavesAFoldedOrFilteredListToGetThere(t *testing.T) {
	m := inbox(t, 100, 40)
	m, _ = press(t, m, "z") // folds the reviews
	target := m.prs[slices.IndexFunc(m.prs, func(p gh.PR) bool { return p.Number == 6 })]
	m.tab = tabDraft
	m.filter.SetValue("nothing")
	m.recompute()
	m.jumpTo(target)
	if pr, _ := m.selected(); pr.Number != 6 {
		t.Errorf("went to #%d, want #6", pr.Number)
	}
}

func TestThePreviewOpensWhereThereIsRoom(t *testing.T) {
	m := New(Config{Fetcher: &fakeFetcher{me: "kanywst"}, Interval: time.Minute, Timeout: time.Second, Preview: true})
	m, _ = step(t, m, prsMsg{res: gh.Result{PRs: samplePRs(time.Now())}, at: time.Now()})
	size := func(w int) {
		m, _ = step(t, m, tea.WindowSizeMsg{Width: w, Height: 40})
	}
	size(140)
	if !m.detailOpen {
		t.Error("a wide terminal did not open the detail pane")
	}
	size(90)
	if m.detailOpen {
		t.Error("the pane stayed open where it would push the list aside")
	}
	size(140)
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	size(150)
	if m.detailOpen {
		t.Error("a resize reopened the pane the user closed")
	}
}

func TestThePreviewLoadsHoweverItOpened(t *testing.T) {
	f := &fakeFetcher{me: "kanywst"}
	m := loadedModel(t, 90, 40, samplePRs(time.Now()))
	m.fetcher, m.autoDetail = f, true
	for i, w := range []int{140, 90, 140} {
		var cmd tea.Cmd
		m, cmd = step(t, m, tea.WindowSizeMsg{Width: w, Height: 40})
		for _, msg := range drain(cmd) {
			m, cmd = step(t, m, msg)
			drain(cmd)
		}
		if i == 0 && len(f.detailed) != 1 {
			t.Errorf("widening the terminal fetched %v, want the selected one", f.detailed)
		}
	}
}

func TestALeftoverTickDoesNotSpeedUpTheMeter(t *testing.T) {
	m := inbox(t, 100, 40)
	m.loading, m.motion = true, true
	// The spinner takes any number of its very first tick, so start after it.
	m, _ = step(t, m, m.spinner.Tick())
	m.frame = 0
	tick := m.spinner.Tick()
	m, _ = step(t, m, tick)
	m, _ = step(t, m, tick)
	if m.frame != 1 {
		t.Errorf("frame = %d after the same tick twice, want 1", m.frame)
	}
}

func TestTheMeterFillsTheLine(t *testing.T) {
	for _, w := range []int{minWidth, 81, 200} {
		m := inbox(t, w, 30)
		for _, loading := range []bool{false, true} {
			m.loading = loading
			for m.frame = range 60 {
				if got := ansi.StringWidth(m.meterView(m.metrics())); got != m.innerWidth() {
					t.Fatalf("the meter is %d cells, want %d", got, m.innerWidth())
				}
			}
		}
	}
	if got := shares([]int{1, 0, 998, 1}, 10); !slices.Equal(got, []int{1, 0, 8, 1}) {
		t.Errorf("shares = %v, want the small ones to keep a cell", got)
	}
}

func TestPasteGoesToTheOpenInput(t *testing.T) {
	m := inbox(t, 100, 40)
	m, _ = press(t, m, "/")
	m, _ = step(t, m, tea.PasteMsg{Content: "change 3"})
	if m.filter.Value() != "change 3" || len(m.visible) != 1 {
		t.Errorf("pasted %q, %d rows left", m.filter.Value(), len(m.visible))
	}
}

func TestPagingShowsEveryRow(t *testing.T) {
	now := time.Now()
	prs := manyPRs(40, now)
	for i := range prs {
		prs[i].Repo = fmt.Sprintf("o/repo-%02d", i)
	}
	m := loadedModel(t, 100, 30, prs)
	m.order, m.cozy = sortRepo, true
	m.recompute()
	m.applySize()
	for _, k := range []rune{tea.KeyPgDown, tea.KeyPgUp} {
		seen := make(map[int]bool)
		for range 20 {
			slots := m.slots()
			for _, s := range slots[m.offset:min(m.offset+m.metrics().listH, len(slots))] {
				if s.kind == slotRow {
					seen[s.row] = true
				}
			}
			m, _ = step(t, m, tea.KeyPressMsg{Code: k})
		}
		if len(seen) != 40 {
			t.Errorf("paging showed %d rows of 40", len(seen))
		}
	}
	if m.cursor != 0 {
		t.Errorf("paging up ended on row %d", m.cursor)
	}
}

func TestFoldingKeepsTheCursorNearby(t *testing.T) {
	m := inbox(t, 100, 40)
	m, _ = press(t, m, "j") // the second review
	m, _ = press(t, m, "z")
	if pr, _ := m.selected(); pr.Number != 4 {
		t.Errorf("the cursor went to #%d, want #4, right below the folded section", pr.Number)
	}
}

func TestFoldedHeadingsStayReachable(t *testing.T) {
	prs := manyPRs(60, time.Now())
	for i := range prs {
		prs[i].Repo = fmt.Sprintf("o/repo-%02d", i)
	}
	m := loadedModel(t, 100, 24, prs)
	m.order = sortRepo
	m.recompute()
	wheel := func(b tea.MouseButton) {
		for range 150 {
			m, _ = step(t, m, tea.MouseWheelMsg{Button: b, X: 5, Y: 10})
		}
	}
	for i := range 60 {
		if i != 30 {
			m.toggleFold(fmt.Sprintf("o/repo-%02d", i))
		}
	}
	for _, all := range []bool{false, true} {
		if all {
			m.toggleFold("o/repo-30")
		}
		wheel(tea.MouseWheelDown)
		if all {
			lineOf(t, m, "o/repo-59")
		}
		wheel(tea.MouseWheelUp)
		if all {
			lineOf(t, m, "o/repo-00")
		}
		assertFits(t, m.render(), 100, 24)
	}

	m = inbox(t, 100, minHeight)
	for _, l := range []string{"Review", "Fix", "Drafts"} {
		m.toggleFold(l)
	}
	wheel(tea.MouseWheelDown)
	lineOf(t, m, "▸Drafts")
	wheel(tea.MouseWheelUp)
	lineOf(t, m, "▸Review")
}

func TestHeaderCountsLeadToWhatTheyCount(t *testing.T) {
	prs := movesPRs(time.Now())[:4]
	bot := func(n int, reviewers ...string) gh.PR {
		p := prs[2]
		p.Number, p.Author, p.IsBot, p.Reviewers = n, "dependabot", true, reviewers
		return p
	}
	m := loadedModel(t, 100, 40, append(prs, bot(50, "kanywst"), bot(51)))
	m.order = sortNext
	m.recompute()
	for _, c := range []struct {
		tab  tabID
		lane lane
		want int
	}{{tabAll, laneReview, 50}, {tabBots, laneMerge, 3}} {
		m.tab = c.tab
		m.recompute()
		m.jumpLane(c.lane)
		if pr, _ := m.selected(); pr.Number != c.want {
			t.Errorf("lane %d from tab %d led to #%d, want #%d", c.lane, c.tab, pr.Number, c.want)
		}
	}
}

func TestUndoInAFoldedSectionKeepsTheTab(t *testing.T) {
	m := inbox(t, 100, 40)
	m.tab = tabMine
	m.filter.SetValue("change")
	m.recompute()
	m, _ = press(t, m, "x") // #4, the only one to fix
	m.toggleFold("Fix")
	m, _ = press(t, m, "u")
	if pr, _ := m.selected(); pr.Number != 4 || m.tab != tabMine || m.filter.Value() != "change" {
		t.Errorf("undo went to #%d on tab %d with filter %q", pr.Number, m.tab, m.filter.Value())
	}
}

func TestADraftToReviewSaysSo(t *testing.T) {
	pr := gh.PR{Number: 1, Title: "t", Repo: "o/r", Author: "a", IsDraft: true, Reviewers: []string{"kanywst"}}
	m := loadedModel(t, 100, 40, []gh.PR{pr})
	if out := ansi.Strip(strings.Join(m.rowView(pr, false, 80, true), "\n")); !strings.Contains(out, "draft") {
		t.Errorf("no word of it being a draft in:\n%s", out)
	}
}
