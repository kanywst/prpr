// Package ui implements prpr's terminal interface: a Bubble Tea program that
// lists the open pull requests across every owner the viewer can see, and
// waves goodbye to each one as it gets merged.
package ui

import (
	"context"
	"maps"
	"slices"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"

	"github.com/kanywst/prpr/internal/cache"
	"github.com/kanywst/prpr/internal/gh"
	"github.com/kanywst/prpr/internal/state"
)

// Fetcher is the slice of GitHub that the UI needs. It is declared here, at
// the point of use, so the UI can be driven by a fake in tests without the gh
// package knowing anything about it.
type Fetcher interface {
	// Viewer returns the authenticated login and the orgs it belongs to.
	Viewer(ctx context.Context) (login string, orgs []string, err error)
	// Search returns every open PR the scopes cover, and how each scope went.
	// It errs only when no scope could be searched at all.
	Search(ctx context.Context, scopes []gh.Scope) (gh.Result, error)
	// State reports how a PR left the open list.
	State(ctx context.Context, repo string, number int) (gh.State, error)
	// Detail reads what the detail pane shows beyond the row.
	Detail(ctx context.Context, repo string, number int) (gh.Detail, error)
}

// Config is the wiring a Model needs to run.
type Config struct {
	// Fetcher is the GitHub data source. Required.
	Fetcher Fetcher
	// Owners pins the list of owners to watch. When empty, prpr discovers
	// them from the authenticated user: their own account plus every org they
	// belong to.
	Owners []string
	// ExcludeOwners drops owners from the discovered list. It has no effect
	// on pinned Owners.
	ExcludeOwners []string
	// Interval is how often the list auto-refreshes.
	Interval time.Duration
	// Timeout bounds a single refresh.
	Timeout time.Duration
	// Lang selects the interface language. The zero value is English.
	Lang Lang
	// Authored adds every open PR the viewer opened, wherever it lives, on
	// top of the watched owners.
	Authored bool
	// ReviewRequests adds every open PR that asks the viewer for a review,
	// wherever it lives, on top of the watched owners.
	ReviewRequests bool
	// TeamReviews adds every open PR that asks one of the viewer's teams for
	// a review.
	TeamReviews bool
	// Issues adds open issues, searched the same way as pull requests, to
	// the list.
	Issues bool
	// Cached is the list the previous run left behind, shown until the first
	// refresh lands. Nil starts from an empty screen.
	Cached *cache.Snapshot
	// SaveCache stores each completed refresh for the next run. Nil turns
	// the cache off.
	SaveCache func(cache.Snapshot) error
	// State is what earlier runs remembered: hidden pull requests, and the
	// ones that recently left the list.
	State state.State
	// SaveState stores the state whenever it changes. Nil forgets it when the
	// program ends.
	SaveState func(state.State) error
	// Sort is the order the list starts in: next, updated, oldest or repo.
	// The zero value is updated.
	Sort string
	// Cozy gives every pull request two lines instead of one.
	Cozy bool
	// Icons is how states are drawn: glyphs, emoji or text. The zero value is
	// glyphs.
	Icons string
	// Preview opens the detail pane by itself whenever there is room for it
	// beside the list.
	Preview bool
	// Still turns the animations off.
	Still bool
	// Notify sends a desktop notification when a pull request becomes the
	// viewer's to act on, and keeps polling, slowly, without focus.
	Notify bool
	// Agent is the command of the coding agent that pull requests are handed
	// to, which gets the prompt as its last argument. Empty copies the prompt
	// to the clipboard instead.
	Agent []string
}

// Tunables that are deliberately not exposed as flags: they are timings the
// UI's feel depends on, not preferences.
const (
	tickInterval    = 250 * time.Millisecond
	farewellLife    = 6 * time.Second
	farewellFade    = 4 * time.Second
	cozyRowLines    = 2
	compactRowLines = 1

	// sideBySideWidth and stackedHeight are where the detail pane stops
	// taking the screen over: wide enough, it goes beside the list; failing
	// that, tall enough, below it.
	sideBySideWidth = 110
	stackedHeight   = 27

	// scrollMargin is how many rows stay visible past the cursor.
	scrollMargin = 3

	// settleDelay is how long the cursor has to rest on a pull request before
	// it counts as seen. Scrolling past one is not seeing it.
	settleDelay = 500 * time.Millisecond

	// awayInterval is how often the list refreshes without focus, when
	// notifications are on, and lowQuotaInterval how often it does while the
	// API budget is nearly spent.
	awayInterval     = 5 * time.Minute
	lowQuotaInterval = 10 * time.Minute
)

// mode is which input the keyboard is currently driving.
type mode int

const (
	modeList mode = iota
	modeFilter
	modePalette
)

// farewell is a pull request that has just left the open list, kept on screen
// for a moment so a merge is something you see happen rather than something
// you notice is missing.
type farewell struct {
	pr    gh.PR
	state gh.State
	born  time.Time
}

// Model is the Bubble Tea model for prpr.
type Model struct {
	fetcher  Fetcher
	interval time.Duration
	timeout  time.Duration

	authored       bool
	reviewRequests bool
	teamReviews    bool
	issues         bool

	// pinnedOwners is non-empty when the user passed --owner, in which case
	// owner discovery is skipped entirely.
	pinnedOwners  []string
	excludeOwners []string
	owners        []string
	me            string

	prs     []gh.PR
	visible []gh.PR
	// folded names the sections drawn as a heading only, replaced rather than
	// mutated. What is in them is kept out of visible, and counted in closed.
	folded map[string]bool
	closed []closedGroup
	// outcomes is how each scope of the last refresh went, for the status
	// line's partial-failure and page-cap warnings.
	outcomes  []gh.Outcome
	farewells []farewell
	// arrived holds the keys of pull requests that joined the list after it
	// was first shown, until the cursor is moved onto them. It is replaced,
	// never mutated in place, because Model is copied on every Update.
	arrived map[string]bool
	// changed holds the keys of pull requests whose check or review glyph
	// changed while they were on the list, until the cursor is moved onto
	// them. Like arrived, it is replaced rather than mutated.
	changed map[string]bool

	// stacks maps a pull request to the one it is stacked on. It is worked
	// out from prs by recompute.
	stacks map[string]int
	// touched is set by the first key, click or wheel turn.
	touched bool

	// hidden maps a pull request the user hid to its update time then. Like
	// arrived, it is replaced rather than mutated.
	hidden     map[string]time.Time
	showHidden bool
	// pinned holds the pull requests the user keeps on top, replaced rather
	// than mutated as well.
	pinned map[string]bool
	// selection holds the pull requests picked for the agent, replaced rather
	// than mutated as well.
	selection map[string]bool
	agent     []string
	// refetch asks for another refresh once the one in flight lands.
	refetch bool
	// done are the pull requests that recently left the list, newest first.
	done      []state.Done
	saveState func(state.State) error
	saves     *saveOrder
	// extras holds what was fetched for the detail pane, and extraKey the
	// pull request being fetched for right now.
	extras   map[string]extra
	extraKey string
	// quota is what is left of the API budget as of the last refresh.
	quota gh.Quota

	cursor int
	offset int
	tab    tabID
	// order is how the visible list is sorted. m.prs itself always stays
	// most recently updated first.
	order, defaultOrder sortOrder
	cozy                bool
	icons               iconSet
	motion              bool
	// frame counts the animation frames of the refresh in flight.
	frame int
	// autoDetail lets the width of the terminal decide whether the detail
	// pane is open, until the user does.
	autoDetail bool
	// lastHidden is the pull request undo brings back.
	lastHidden string
	notify     bool

	mode      mode
	loading   bool
	ready     bool
	focused   bool
	lastErr   error
	lastFetch time.Time
	// cachedAt is when the list on screen was fetched, while it is still the
	// one a previous run left behind. It is zero once a refresh lands.
	cachedAt time.Time
	// unverified is set while me and owners come from the cache: they have
	// to be confirmed by discovery before anything is searched as them.
	unverified bool
	saveCache  func(cache.Snapshot) error
	flash      string
	flashTill  time.Time

	width, height int
	theme         Theme
	s             Strings

	spinner spinner.Model
	filter  textinput.Model
	// palette is the command palette's input, and paletteAt the entry under
	// its cursor.
	palette    textinput.Model
	paletteAt  int
	helpOpen   bool
	helpOffset int
	detail     viewport.Model
	detailOpen bool
	detailKey  string

	keys       KeyMap
	filterKeys FilterKeyMap

	now  time.Time
	quit bool
}

// New builds a Model from cfg. It does no I/O; the first fetch is kicked off
// by Init.
func New(cfg Config) Model {
	s := Catalog(cfg.Lang)

	sp := spinner.New(spinner.WithSpinner(spinner.Spinner{
		Frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		FPS:    time.Second / 12,
	}))

	fi := textinput.New()
	fi.Prompt = ""
	fi.Placeholder = s.FilterPlaceholder
	fi.CharLimit = 80
	// prpr draws the real terminal cursor at the input's position, so the
	// input must not also draw a fake one.
	fi.SetVirtualCursor(false)

	pi := textinput.New()
	pi.Prompt = ""
	pi.Placeholder = s.PalettePlaceholder
	pi.CharLimit = 80

	vp := viewport.New()
	vp.SoftWrap = true
	vp.MouseWheelEnabled = true

	m := Model{
		fetcher:        cfg.Fetcher,
		interval:       cfg.Interval,
		timeout:        cfg.Timeout,
		authored:       cfg.Authored,
		reviewRequests: cfg.ReviewRequests,
		teamReviews:    cfg.TeamReviews,
		issues:         cfg.Issues,
		pinnedOwners:   cfg.Owners,
		excludeOwners:  cfg.ExcludeOwners,
		owners:         cfg.Owners,
		focused:        true,
		loading:        true,
		theme:          NewTheme(true),
		s:              s,
		spinner:        sp,
		filter:         fi,
		palette:        pi,
		detail:         vp,
		keys:           DefaultKeyMap(s),
		filterKeys:     DefaultFilterKeyMap(s),
		saveCache:      cfg.SaveCache,
		now:            time.Now(),
		hidden:         cfg.State.Hidden,
		pinned:         cfg.State.Pinned,
		done:           cfg.State.Done,
		saveState:      cfg.SaveState,
		saves:          &saveOrder{},
		cozy:           cfg.Cozy,
		icons:          ParseIcons(cfg.Icons),
		autoDetail:     cfg.Preview,
		motion:         !cfg.Still,
		notify:         cfg.Notify,
		agent:          cfg.Agent,
	}
	if cfg.Sort != "" {
		m.order = ParseSort(cfg.Sort)
	}
	m.defaultOrder = m.order
	if c := cfg.Cached; c != nil {
		m.me = c.Me
		if len(m.pinnedOwners) == 0 {
			// exclude_owners may have grown since the cache was written.
			m.owners = withoutExcluded(c.Owners, m.excludeOwners)
		}
		m.prs = c.PRs
		m.dropUncovered()
		m.cachedAt = c.At
		m.unverified = true
		m.ready = true
		m.recompute()
	}
	return m
}

// dropUncovered forgets pull requests that no scope of the next refresh would
// return. It matters only for a cached list, fetched for a login, owners or
// settings that may since have changed: whatever falls outside what is now
// watched would otherwise vanish on the first refresh and be waved off as if
// it had closed.
func (m *Model) dropUncovered() {
	scopes := m.scopes()
	// DeleteFunc works in place, and a queued saveCmd may still be encoding
	// the current backing array, so filter a copy.
	m.prs = slices.DeleteFunc(slices.Clone(m.prs), func(pr gh.PR) bool {
		return !slices.ContainsFunc(scopes, func(s gh.Scope) bool { return s.Covers(pr) })
	})
}

// scopes is what the next refresh searches: the watched owners, plus the
// viewer's own pull requests and review requests from anywhere else once the
// viewer's login is known.
func (m Model) scopes() []gh.Scope {
	return gh.Scopes(m.owners, m.me, gh.Wide{
		Authored: m.authored, ReviewRequests: m.reviewRequests, TeamReviews: m.teamReviews, Issues: m.issues,
	})
}

// tabs is the tab bar in order.
func (m Model) tabs() []tabID { return tabsFor(m.issues) }

// viewer is who the tabs sort pull requests for.
func (m Model) viewer() viewer { return viewer{me: m.me, owners: m.owners} }

// selected returns the pull request under the cursor.
func (m Model) selected() (gh.PR, bool) {
	if m.cursor < 0 || m.cursor >= len(m.visible) {
		return gh.PR{}, false
	}
	return m.visible[m.cursor], true
}

// counts returns how many pull requests each tab would show under the current
// filter, so the tab bar can carry a badge.
func (m Model) counts() map[tabID]int {
	out := make(map[tabID]int, len(allTabs))
	for _, pr := range m.prs {
		if !m.shown(pr) || !m.matches(pr) {
			continue
		}
		for _, t := range allTabs {
			if t.keep(pr, m.viewer()) {
				out[t]++
			}
		}
	}
	for _, d := range m.done {
		if m.matches(d.PR) {
			out[tabDone]++
		}
	}
	return out
}

// unfilteredCount is how many rows the current tab would have without the
// filter.
func (m Model) unfilteredCount() int {
	if m.tab == tabDone {
		return len(m.done)
	}
	n := 0
	for _, pr := range m.prs {
		if m.shown(pr) && m.tab.keep(pr, m.viewer()) {
			n++
		}
	}
	return n
}

// isHidden reports whether the user hid pr and nothing has happened to it
// since. Once it is updated it is back, on its own.
func (m Model) isHidden(pr gh.PR) bool {
	at, ok := m.hidden[pr.Key()]
	return ok && !pr.UpdatedAt.After(at)
}

// shown reports whether pr belongs on the list at all.
func (m Model) shown(pr gh.PR) bool { return m.showHidden || !m.isHidden(pr) }

func (m Model) hiddenCount() int {
	n := 0
	for _, pr := range m.prs {
		if m.isHidden(pr) {
			n++
		}
	}
	return n
}

// toggleHidden hides pr, or puts it back.
func (m *Model) toggleHidden(pr gh.PR) {
	hidden := make(map[string]time.Time, len(m.hidden)+1)
	maps.Copy(hidden, m.hidden)
	if m.isHidden(pr) {
		delete(hidden, pr.Key())
		m.setFlash(m.s.Unhidden)
	} else {
		hidden[pr.Key()] = pr.UpdatedAt
		m.lastHidden = pr.Key()
		m.setFlash(m.s.Hidden)
	}
	m.hidden = hidden
}

// togglePinned keeps pr on top of every order, or lets it go again.
func (m *Model) togglePinned(pr gh.PR) {
	if m.pinned[pr.Key()] {
		m.pinned = without(m.pinned, pr.Key())
		m.setFlash(m.s.Unpinned)
		return
	}
	pinned := make(map[string]bool, len(m.pinned)+1)
	maps.Copy(pinned, m.pinned)
	pinned[pr.Key()] = true
	m.pinned = pinned
	m.setFlash(m.s.Pinned)
}

// doneAt returns how and when pr left the list, while the tab that shows
// those is open.
func (m Model) doneAt(pr gh.PR) (state.Done, bool) {
	if m.tab != tabDone {
		return state.Done{}, false
	}
	i := slices.IndexFunc(m.done, func(d state.Done) bool { return d.PR.Key() == pr.Key() })
	if i < 0 {
		return state.Done{}, false
	}
	return m.done[i], true
}

// remember adds a finished pull request to the done tab.
func (m *Model) remember(pr gh.PR, st gh.State) {
	done := make([]state.Done, 0, len(m.done)+1)
	done = append(done, state.Done{PR: pr, State: st, At: m.now})
	for _, d := range m.done {
		if d.PR.Key() != pr.Key() {
			done = append(done, d)
		}
	}
	m.done = done[:min(len(done), state.MaxDone)]
	m.hidden = maps.Clone(m.hidden)
	delete(m.hidden, pr.Key())
	m.pinned = without(m.pinned, pr.Key())
}

// recompute rebuilds the visible slice from the current tab and filter,
// keeping the cursor on the same pull request when it survives. Until the
// first key or click it stays at the top instead: the list is reordered as
// startup learns more, and nobody chose the row that happened to be first.
func (m *Model) recompute() {
	var anchor string
	if pr, ok := m.selected(); ok && m.touched {
		anchor = pr.Key()
	}

	previous := m.cursor
	m.stacks = gh.Stacks(m.prs)

	m.visible = make([]gh.PR, 0, len(m.prs))
	if m.tab == tabDone {
		for _, d := range m.done {
			if m.matches(d.PR) {
				m.visible = append(m.visible, d.PR)
			}
		}
	} else {
		for _, pr := range m.prs {
			if m.shown(pr) && m.tab.keep(pr, m.viewer()) && m.matches(pr) {
				m.visible = append(m.visible, pr)
			}
		}
		if m.order == sortNext {
			m.sortByNext(m.visible)
		} else {
			m.order.sort(m.visible)
		}
		slices.SortStableFunc(m.visible, func(a, b gh.PR) int {
			switch pa, pb := m.pinned[a.Key()], m.pinned[b.Key()]; {
			case pa == pb:
				return 0
			case pa:
				return -1
			default:
				return 1
			}
		})
	}

	m.foldAway()

	// When the selection is gone, its place in the list is the next best
	// thing to stay at.
	m.cursor = previous
	if anchor != "" {
		for i, pr := range m.visible {
			if pr.Key() == anchor {
				m.cursor = i
				break
			}
		}
	}
	m.clampCursor()
	m.syncDetail()
}

// syncDetail refreshes the detail viewport when the selection changes. The
// content is only rebuilt on an actual change so scroll position survives a
// background refresh.
func (m *Model) syncDetail() {
	if !m.detailOpen {
		m.detailKey = ""
		return
	}
	pr, ok := m.selected()
	if !ok {
		m.detailKey = ""
		m.detail.SetContent("")
		return
	}
	if pr.Key() == m.detailKey {
		return
	}
	m.detailKey = pr.Key()
	m.detail.SetContent(m.detailContent(pr))
	m.detail.GotoTop()
}

// refreshDetail lays the detail pane out again for the same selection, keeping
// the scroll position.
func (m *Model) refreshDetail() {
	if pr, ok := m.selected(); ok && m.detailOpen {
		m.detailKey = pr.Key()
		m.detail.SetContent(m.detailContent(pr))
	}
}

// markSeen clears the arrival and change marks on the pull request under the
// cursor. It is called only when the user rests the cursor on it or acts on
// it, so a refresh that happens to land the cursor on a newcomer does not
// swallow it.
func (m *Model) markSeen() {
	pr, ok := m.selected()
	if !ok {
		return
	}
	m.arrived = without(m.arrived, pr.Key())
	m.changed = without(m.changed, pr.Key())
}

// without is marks minus key, cloned only when key was there.
func without(marks map[string]bool, key string) map[string]bool {
	if !marks[key] {
		return marks
	}
	out := maps.Clone(marks)
	delete(out, key)
	return out
}

// setFlash shows a transient one-line message in the status area.
func (m *Model) setFlash(s string) {
	m.flash = s
	m.flashTill = m.now.Add(2 * time.Second)
}

// dropExpiredFarewells removes goodbye banners that have had their moment.
func (m *Model) dropExpiredFarewells() {
	if len(m.farewells) == 0 {
		return
	}
	kept := m.farewells[:0]
	for _, f := range m.farewells {
		if m.now.Sub(f.born) < farewellLife {
			kept = append(kept, f)
		}
	}
	m.farewells = kept
}

// wait is how long to leave between two automatic refreshes right now.
func (m Model) wait() time.Duration {
	wait := m.interval
	if !m.focused {
		wait = max(wait, awayInterval)
	}
	if m.quota.Low() && m.now.Before(m.quota.ResetAt) {
		wait = max(wait, lowQuotaInterval)
	}
	return wait
}

// nextFetchIn is how long until the next automatic refresh. It is negative
// once a refresh is due.
func (m Model) nextFetchIn() time.Duration {
	if m.lastFetch.IsZero() {
		return 0
	}
	return m.wait() - m.now.Sub(m.lastFetch)
}

// metrics is the resolved layout for the current terminal size and state.
type metrics struct {
	innerW int
	// bodyH is every row between the header and the footer, and listH the
	// ones the list gets. The detail pane's size includes its frame.
	bodyH, listH, detailH int
	listW, detailW        int
	// rows is how many pull requests fit when no headings are in the way.
	rows int

	// At most one of these is set, and only with the detail pane open: it is
	// beside the list, below it, or instead of it.
	splitDetail bool
	stackDetail bool
	fullDetail  bool
}

// splitGap is what separates the list from the detail pane beside it.
const splitGap = 1

// paneW and paneH are the room inside the detail pane's frame.
func (mt metrics) paneW() int { return max(mt.detailW-4, 10) }
func (mt metrics) paneH() int { return max(mt.detailH-2, 1) }

// metrics computes the layout. It is a pure function of the model so that
// Update (which clamps scrolling) and View (which draws) can never disagree
// about how many rows fit.
func (m Model) metrics() metrics {
	mt := metrics{innerW: m.innerWidth()}
	mt.bodyH = max(m.height-headerLines-m.footerHeight(), 1)
	mt.listW, mt.listH = mt.innerW, mt.bodyH

	switch {
	case !m.detailOpen:
	case mt.innerW >= sideBySideWidth:
		mt.splitDetail = true
		mt.detailW = mt.innerW * 48 / 100
		mt.listW = mt.innerW - mt.detailW - splitGap
		mt.detailH = mt.bodyH
	case mt.bodyH >= stackedHeight:
		mt.stackDetail = true
		mt.listH = mt.bodyH * 2 / 5
		mt.detailH = mt.bodyH - mt.listH
		mt.detailW = mt.innerW
	default:
		mt.fullDetail = true
		mt.detailH, mt.detailW = mt.bodyH, mt.innerW
		mt.listW = 0
	}
	mt.rows = max(mt.listH/m.rowHeight(), 1)
	return mt
}

// rowHeight is how many lines a row takes.
func (m Model) rowHeight() int {
	if m.cozy {
		return cozyRowLines
	}
	return compactRowLines
}

// innerWidth is the drawable width between the margins.
func (m Model) innerWidth() int { return max(m.width-2*margin, 20) }

// footerHeight is how many rows the footer takes.
func (m Model) footerHeight() int { return 1 }
