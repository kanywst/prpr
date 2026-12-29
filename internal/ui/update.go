package ui

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

// maxFarewells caps the goodbye band so a batch merge cannot swallow the list.
const maxFarewells = 4

// Init starts owner discovery, the animation ticker, and the background color
// query that decides the palette.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor, tickCmd(), m.refreshCmd()}
	if m.motion {
		cmds = append(cmds, m.spinner.Tick)
	}
	return tea.Batch(cmds...)
}

// Update handles a single message, and sees to it that whatever the detail pane
// ends up showing gets loaded, however it came to be selected.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	was := m.detailKey
	next, cmd := m.handle(msg)
	if m, ok := next.(Model); ok && m.detailOpen && m.detailKey != "" && m.detailKey != was {
		cmd = tea.Batch(cmd, shownCmd(m.detailKey))
	}
	return next, cmd
}

func (m Model) handle(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.autoDetail {
			m.detailOpen = m.innerWidth() >= sideBySideWidth
			m.syncDetail()
		}
		m.applySize()
		return m, nil

	case tea.BackgroundColorMsg:
		m.applyTheme(msg.IsDark())
		return m, nil

	case tea.FocusMsg:
		// Polling pauses while the terminal is in the background; catch up as
		// soon as it comes back.
		m.focused = true
		return m, nil

	case tea.BlurMsg:
		m.focused = false
		return m, nil

	case spinner.TickMsg:
		// The animation runs only while there is something to wait for.
		if !m.loading || !m.motion {
			return m, nil
		}
		var cmd tea.Cmd
		if m.spinner, cmd = m.spinner.Update(msg); cmd != nil {
			// A tick left over from an earlier refresh is turned down.
			m.frame++
		}
		return m, cmd

	case tickMsg:
		return m.handleTick(time.Time(msg))

	case ownersMsg:
		// A pinned-owner start could not confirm the cached login. Keep the
		// cached list and login as they are, search the pinned owners anyway,
		// and try confirming again on the next refresh.
		if msg.me == "" && len(m.pinnedOwners) > 0 {
			return m.startRefresh(m.fetchCmd())
		}
		m.me = msg.me
		// Discovery also runs for pinned owners when the cache needs its
		// login confirmed, and must not replace the owners that were asked
		// for. Otherwise its answer replaces the cached owners even when it
		// is empty: exclude_owners can drop them all, and the cached list may
		// belong to another account.
		if len(m.pinnedOwners) == 0 {
			m.owners = msg.owners
		}
		m.unverified = false
		m.dropUncovered()
		m.recompute()
		return m.startRefresh(m.fetchCmd())

	case meMsg:
		if msg.me != "" {
			m.me = msg.me
			m.recompute()
		}
		return m, nil

	case prsMsg:
		return m.handlePRs(msg)

	case goneMsg:
		return m.handleGone(msg)

	case errMsg:
		m.loading = false
		m.lastErr = msg.err
		// Space the retry out by a full interval instead of hammering a
		// failing endpoint every tick.
		m.lastFetch = time.Now()
		// The retry comes after the agent, so it is all that was asked for.
		m.refetch = false
		return m, nil

	case settleMsg:
		if pr, ok := m.selected(); !ok || pr.Key() != msg.key {
			return m, nil
		}
		m.markSeen()
		return m.loadDetail()

	case shownMsg:
		if pr, ok := m.selected(); !ok || pr.Key() != msg.key {
			return m, nil
		}
		return m.loadDetail()

	case extraMsg:
		return m.handleExtra(msg)

	case agentMsg:
		return m.handleAgent(msg)

	case noticeMsg:
		m.setFlash(msg.text)
		return m, nil

	case tea.KeyPressMsg:
		m.touched = true
		return m.handleKey(msg)

	case tea.PasteMsg:
		m.touched = true
		switch m.mode {
		case modeFilter:
			return m.typeInFilter(msg)
		case modePalette:
			return m.typeInPalette(msg)
		}
		return m, nil

	case tea.MouseWheelMsg:
		m.touched = true
		return m.handleWheel(msg)

	case tea.MouseClickMsg:
		m.touched = true
		return m.handleClick(msg)
	}

	return m, nil
}

// handleTick advances animations and fires the automatic refresh when due.
func (m Model) handleTick(now time.Time) (tea.Model, tea.Cmd) {
	m.now = now
	m.dropExpiredFarewells()
	if m.flash != "" && m.now.After(m.flashTill) {
		m.flash = ""
	}

	if !m.refreshDue() {
		return m, tickCmd()
	}
	m, cmd := m.startRefresh(m.refreshCmd())
	return m, tea.Batch(tickCmd(), cmd)
}

// startRefresh marks a refresh as in flight, unless there is nothing to run:
// with every owner excluded and the authored and review-request searches off,
// there are no scopes, and waiting on a fetch that never started would leave
// the spinner going forever. That case settles as an empty, finished refresh.
func (m Model) startRefresh(cmd tea.Cmd) (Model, tea.Cmd) {
	if cmd == nil {
		m.loading = false
		m.ready = true
		m.lastErr = nil
		m.lastFetch = m.now
		m.cachedAt = time.Time{}
		return m, m.saveCmd(nil, m.now)
	}
	if !m.loading && m.motion {
		m.frame = 0
		cmd = tea.Batch(cmd, m.spinner.Tick)
	}
	m.loading = true
	return m, cmd
}

// refreshDue reports whether the automatic refresh should fire now.
func (m Model) refreshDue() bool {
	switch {
	case m.loading, !m.focused && !m.notify, m.lastFetch.IsZero():
		return false
	default:
		return m.nextFetchIn() <= 0
	}
}

// handlePRs installs a completed refresh and asks about anything that
// disappeared since the previous one.
//
// A pull request missing from the refresh is not necessarily gone: a scope
// that covers it may have failed, in which case it is carried over from the
// previous list, or it may have been pushed past a scope's page cap, in which
// case it only earns a farewell if it really did close. One held only by the
// review-request search just means the review was done, and leaves quietly.
//
// The previous list may be the cached one from the last run, in which case
// whatever was merged while prpr was not running gets its farewell now. Only
// as many are looked up as the farewell band can show: a cache from weeks ago
// would otherwise fire a lookup for every pull request closed since.
func (m Model) handlePRs(msg prsMsg) (tea.Model, tea.Cmd) {
	prs := slices.Clone(msg.res.PRs)
	lookups := len(m.prs)
	if !m.cachedAt.IsZero() {
		lookups = maxFarewells
	}

	var cmds []tea.Cmd
	fresh := make(map[string]bool, len(prs))
	for _, pr := range prs {
		fresh[pr.Key()] = true
	}
	carried := false
	for _, old := range m.prs {
		switch {
		case fresh[old.Key()]:
		case msg.res.Unsure(old):
			prs = append(prs, old)
			carried = true
		case msg.res.Withheld(old):
			// Kept, but asked about: a partial answer can repeat on every
			// refresh, and carrying without asking would keep a merged pull
			// request on the list for good.
			prs = append(prs, old)
			carried = true
			if len(cmds) < lookups {
				cmds = append(cmds, m.stateCmd(old, false, true))
			}
		case msg.res.ReviewOnly(old) && !msg.res.Capped(old):
		case len(cmds) < lookups:
			cmds = append(cmds, m.stateCmd(old, msg.res.Capped(old), false))
		}
	}
	if carried {
		gh.SortPRs(prs)
	}
	prs = m.keepMergeable(prs)
	m.keepBlocked(prs)
	yours := m.yours()
	first := !m.ready
	m.arrived = m.arrivals(prs)
	m.changed = m.changes(prs)

	m.loading = false
	m.ready = true
	m.lastErr = nil
	m.lastFetch = msg.at
	m.cachedAt = time.Time{}
	m.prs = prs
	m.outcomes = msg.res.Outcomes
	m.quota = msg.res.Quota
	m.recompute()
	m.applySize()

	cmds = append(cmds, m.saveCmd(prs, msg.at))
	if !first {
		cmds = append(cmds, m.notifyCmd(yours))
	}
	m, load := m.loadDetail()
	cmds = append(cmds, load)
	if m.refetch {
		m.refetch = false
		var again tea.Cmd
		m, again = m.startRefresh(m.refreshCmd())
		cmds = append(cmds, again)
	}
	return m, tea.Batch(cmds...)
}

// yours is the keys of everything that is the viewer's move right now.
func (m Model) yours() map[string]bool {
	out := make(map[string]bool)
	for _, pr := range m.prs {
		if m.surelyYours(pr) {
			out[pr.Key()] = true
		}
	}
	return out
}

// surelyYours reports whether pr is the viewer's move and that is settled. One
// that only looks ready, because GitHub has not said whether a rule blocks it,
// is not worth an interruption until it has.
func (m Model) surelyYours(pr gh.PR) bool {
	next := m.facts(pr).next
	return next.Yours() && (next != gh.NextMerge || pr.Settled)
}

// notifyCmd tells the desktop about pull requests that have become the
// viewer's to act on since before was taken. What bots opened stays quiet
// unless it asks for the viewer.
func (m Model) notifyCmd(before map[string]bool) tea.Cmd {
	if !m.notify {
		return nil
	}
	var fresh []gh.PR
	for _, pr := range m.prs {
		if before[pr.Key()] || m.isHidden(pr) || m.viewer().bot(pr) && !pr.WaitsOn(m.me) || !m.surelyYours(pr) {
			continue
		}
		fresh = append(fresh, pr)
	}
	if len(fresh) == 0 {
		return nil
	}
	title, body := m.notification(fresh)
	return tea.SendNotification(tea.Notification{Title: title, Body: body, OnlyWhenUnfocused: true})
}

// loadDetail fetches the rest of the selected pull request when the detail
// pane is open and what it has is missing or out of date.
func (m Model) loadDetail() (Model, tea.Cmd) {
	pr, ok := m.selected()
	if !ok || !m.detailOpen || m.extraKey == pr.Key() {
		return m, nil
	}
	if e, ok := m.extraFor(pr); ok && e.err == nil {
		return m, nil
	}
	m.extraKey = pr.Key()
	return m, m.extraCmd(pr)
}

// handleExtra installs what loadDetail asked for.
func (m Model) handleExtra(msg extraMsg) (tea.Model, tea.Cmd) {
	if m.extraKey == msg.key {
		m.extraKey = ""
	}
	extras := maps.Clone(m.extras)
	if extras == nil || len(extras) >= maxExtras {
		extras = make(map[string]extra)
	}
	extras[msg.key] = msg.extra
	m.extras = extras
	if pr, ok := m.selected(); ok && pr.Key() == msg.key {
		m.refreshDetail()
		// A refresh may have changed the pull request while this was on its
		// way, in which case it has to be asked for again.
		if _, fits := m.extraFor(pr); !fits {
			return m.loadDetail()
		}
	}
	return m, nil
}

// maxExtras bounds how many fetched details are kept.
const maxExtras = 100

// arrivals is the arrival marks for the list a refresh is about to install:
// those still unseen, plus whatever the list on screen did not have. The very
// first list, with nothing cached before it, has nothing to compare against,
// so none of it counts as arrived.
//
// Missing from the list on screen is not the same as new: a scope that failed,
// came back partial or hit the page cap last time may simply not have shown a
// pull request that was open all along. Under such a scope only one opened
// since that list was fetched counts.
func (m Model) arrivals(prs []gh.PR) map[string]bool {
	if !m.ready {
		return nil
	}
	had := make(map[string]bool, len(m.prs))
	for _, pr := range m.prs {
		had[pr.Key()] = true
	}
	prev := gh.Result{Outcomes: m.outcomes}
	since := m.lastFetch
	if !m.cachedAt.IsZero() {
		since = m.cachedAt
	}
	out := make(map[string]bool)
	for _, pr := range prs {
		k := pr.Key()
		switch {
		case m.arrived[k]:
		case had[k]:
			continue
		case prev.Unsure(pr) || prev.Withheld(pr) || prev.Capped(pr):
			if !pr.CreatedAt.After(since) {
				continue
			}
		}
		out[k] = true
	}
	return out
}

// changes is the change marks for the list a refresh is about to install:
// those still unseen, plus every pull request whose check or review glyph
// differs from the one on screen. An arrival is not also a change, and the
// very first list, like for arrivals, has nothing to compare against.
//
// The glyph is compared rather than the raw state so that a change the row
// cannot show (EXPECTED to PENDING, say) does not mark it. A mergeable state
// seen for the first time does not mark it either.
func (m Model) changes(prs []gh.PR) map[string]bool {
	if !m.ready {
		return nil
	}
	had := make(map[string]gh.PR, len(m.prs))
	for _, pr := range m.prs {
		had[pr.Key()] = pr
	}
	out := make(map[string]bool)
	for _, pr := range prs {
		k := pr.Key()
		if m.arrived[k] {
			continue
		}
		was, ok := had[k]
		if ok && was.Mergeable == gh.MergeableUnknown {
			// Never known before (a cache written before prpr read it, or
			// GitHub still working it out): learning it is not a change.
			pr.Mergeable = gh.MergeableUnknown
		}
		if m.changed[k] || ok && kindIcon(was) != kindIcon(pr) {
			out[k] = true
		}
	}
	return out
}

// keepMergeable fills in the last known mergeable state of every pull request
// GitHub reported as unknown. It goes unknown for a while after the base
// moves, and reading that as clean would make a conflict blink off and back
// on, marking the row 🔔 each time it returned.
func (m Model) keepMergeable(prs []gh.PR) []gh.PR {
	was := make(map[string]gh.Mergeable, len(m.prs))
	for _, pr := range m.prs {
		if pr.Mergeable != gh.MergeableUnknown {
			was[pr.Key()] = pr.Mergeable
		}
	}
	for i, pr := range prs {
		if v, ok := was[pr.Key()]; ok && pr.Mergeable == gh.MergeableUnknown {
			prs[i].Mergeable = v
		}
	}
	return prs
}

// keepBlocked fills in, in place, the last known answer to whether a rule
// blocks the merge wherever this refresh did not get one.
func (m Model) keepBlocked(prs []gh.PR) {
	was := make(map[string]bool, len(m.prs))
	for _, pr := range m.prs {
		if pr.Settled {
			was[pr.Key()] = pr.Blocked
		}
	}
	for i, pr := range prs {
		if blocked, ok := was[pr.Key()]; ok && !pr.Settled {
			prs[i].Blocked, prs[i].Settled = blocked, true
		}
	}
}

// handleGone turns a vanished pull request into a goodbye banner.
func (m Model) handleGone(msg goneMsg) (tea.Model, tea.Cmd) {
	if (msg.capped || msg.carried) && msg.state == gh.StateOpen {
		return m, nil
	}
	var save tea.Cmd
	if msg.carried {
		// A refresh that landed before this lookup returned asked again, and
		// the earlier answer has already taken it off the list.
		if !slices.ContainsFunc(m.prs, func(p gh.PR) bool { return p.Key() == msg.pr.Key() }) {
			return m, nil
		}
		// It was kept on the list while its fate was unknown; now it is known.
		m.prs = slices.DeleteFunc(slices.Clone(m.prs), func(p gh.PR) bool { return p.Key() == msg.pr.Key() })
		m.recompute()
		save = m.saveCmd(m.prs, m.lastFetch)
	}
	var remember, notify tea.Cmd
	if msg.state == gh.StateMerged || msg.state == gh.StateClosed {
		m.remember(msg.pr, msg.state)
		remember = m.saveStateCmd()
		if m.tab == tabDone {
			m.recompute()
		}
		if m.notify && msg.state == gh.StateMerged && msg.pr.Mine(m.me) {
			notify = tea.SendNotification(tea.Notification{
				Title: "🎉 " + msg.pr.Key(), Body: msg.pr.Title, OnlyWhenUnfocused: true,
			})
		}
	}
	m.farewells = append(slices.Clone(m.farewells), farewell{pr: msg.pr, state: msg.state, born: m.now})
	if len(m.farewells) > maxFarewells {
		m.farewells = m.farewells[len(m.farewells)-maxFarewells:]
	}
	return m, tea.Batch(save, remember, notify)
}

// handleKey dispatches a key press to whichever mode has the keyboard.
func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeFilter:
		return m.handleFilterKey(msg)
	case modePalette:
		return m.handlePaletteKey(msg)
	default:
		return m.handleListKey(msg)
	}
}

// handleFilterKey drives the filter input. Everything that is not an explicit
// accept or cancel is text, and belongs to the input.
func (m Model) handleFilterKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.filterKeys.Cancel):
		m.mode = modeList
		m.filter.Blur()
		m.filter.SetValue("")
		m.recompute()
		m.applySize()
		return m, nil

	case key.Matches(msg, m.filterKeys.Complete):
		m.filter.SetValue(complete(m.filter.Value()))
		m.filter.CursorEnd()
		m.recompute()
		return m, nil

	case key.Matches(msg, m.filterKeys.Accept):
		m.mode = modeList
		m.filter.Blur()
		m.applySize()
		return m, nil
	}

	return m.typeInFilter(msg)
}

// typeInFilter hands text to the filter input, and narrows the list with it.
func (m Model) typeInFilter(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.recompute()
	return m, cmd
}

// handleListKey drives the list. The palette runs its commands through here as
// well, by the name of their key.
func (m Model) handleListKey(msg fmt.Stringer) (tea.Model, tea.Cmd) {
	if m.helpOpen {
		return m.handleHelpKey(msg)
	}
	switch {
	case key.Matches(msg, m.keys.Quit):
		m.quit = true
		return m, tea.Quit

	case key.Matches(msg, m.keys.Suspend):
		return m, tea.Suspend

	case key.Matches(msg, m.keys.Up):
		m.cursor--
		cmd := m.moved()
		return m, cmd

	case key.Matches(msg, m.keys.Down):
		m.cursor++
		cmd := m.moved()
		return m, cmd

	case key.Matches(msg, m.keys.Top):
		m.cursor = 0
		cmd := m.moved()
		return m, cmd

	case key.Matches(msg, m.keys.Bottom):
		m.cursor = len(m.visible) - 1
		cmd := m.moved()
		return m, cmd

	case key.Matches(msg, m.keys.PageUp):
		m.page(-1)
		cmd := m.moved()
		return m, cmd

	case key.Matches(msg, m.keys.PageDown):
		m.page(1)
		cmd := m.moved()
		return m, cmd

	case key.Matches(msg, m.keys.NextGroup, m.keys.PrevGroup):
		m.jumpGroup(m.jumpKey(msg))
		cmd := m.moved()
		return m, cmd

	case key.Matches(msg, m.keys.NextTab):
		cmd := m.switchTab(m.tab.step(m.tabs(), 1))
		return m, cmd

	case key.Matches(msg, m.keys.PrevTab):
		cmd := m.switchTab(m.tab.step(m.tabs(), -1))
		return m, cmd

	case key.Matches(msg, m.keys.Open):
		if pr, ok := m.selected(); ok {
			m.markSeen()
			return m, m.openCmd(pr.URL)
		}

	case key.Matches(msg, m.keys.Checks):
		if pr, ok := m.selected(); ok {
			m.markSeen()
			if pr.IsIssue {
				m.setFlash(m.s.IssueNoChecks)
				return m, nil
			}
			return m, m.openCmd(pr.URL + "/checks")
		}

	case key.Matches(msg, m.keys.Copy):
		if pr, ok := m.selected(); ok {
			m.markSeen()
			return m, m.copyTextCmd(pr.URL, m.s.CopiedURL)
		}

	case key.Matches(msg, m.keys.CopyBranch):
		if pr, ok := m.selected(); ok {
			m.markSeen()
			if pr.HeadRef == "" {
				m.setFlash(m.s.IssueNoBranch)
				return m, nil
			}
			return m, m.copyTextCmd(pr.HeadRef, m.s.CopiedBranch)
		}

	case key.Matches(msg, m.keys.Hide):
		if pr, ok := m.selected(); ok && m.tab != tabDone {
			m.toggleHidden(pr)
			m.recompute()
			return m, m.saveStateCmd()
		}

	case key.Matches(msg, m.keys.Fold):
		m.foldKey()

	case key.Matches(msg, m.keys.Undo):
		return m.undoHide()

	case key.Matches(msg, m.keys.Palette):
		return m.openPalette()

	case key.Matches(msg, m.keys.Pin):
		if pr, ok := m.selected(); ok && m.tab != tabDone {
			m.togglePinned(pr)
			m.recompute()
			return m, m.saveStateCmd()
		}

	case key.Matches(msg, m.keys.Select):
		return m.toggleSelected()

	case key.Matches(msg, m.keys.HandOff):
		return m.handOff(false)

	case key.Matches(msg, m.keys.CopyPrompt):
		return m.handOff(true)

	case key.Matches(msg, m.keys.ShowHidden):
		m.showHidden = !m.showHidden
		m.recompute()

	case key.Matches(msg, m.keys.Density):
		m.cozy = !m.cozy
		m.applySize()

	case key.Matches(msg, m.keys.Detail):
		m.detailOpen, m.autoDetail = !m.detailOpen, false
		// In this order: applySize keeps the scroll position, which belongs
		// to whatever was read last.
		m.syncDetail()
		m.applySize()
		return m.loadDetail()

	case key.Matches(msg, m.keys.DetailUp):
		m.detail.ScrollUp(max(m.detail.Height()/3, 1))

	case key.Matches(msg, m.keys.DetailDown):
		m.detail.ScrollDown(max(m.detail.Height()/3, 1))

	case key.Matches(msg, m.keys.Refresh):
		if !m.loading {
			return m.startRefresh(m.refreshCmd())
		}

	case key.Matches(msg, m.keys.Sort):
		m.order = m.order.next()
		m.recompute()

	case key.Matches(msg, m.keys.Filter):
		m.mode = modeFilter
		m.applySize()
		return m, m.filter.Focus()

	case key.Matches(msg, m.keys.ClearFilter):
		// With nothing left to close this is a deliberate no-op rather than a
		// quit: esc is the key people press to back out of something, and
		// having it exit the program is a footgun.
		switch {
		case m.filter.Value() != "":
			m.filter.SetValue("")
			m.recompute()
			m.applySize()
		case len(m.picked()) > 0:
			m.selection = nil
		case m.detailOpen:
			m.detailOpen, m.autoDetail = false, false
			m.applySize()
		}

	case key.Matches(msg, m.keys.Help):
		m.helpOpen, m.helpOffset = true, 0

	default:
		// The digits go straight to a tab, as numbered in the tab bar.
		if n, err := strconv.Atoi(msg.String()); err == nil && n >= 1 && n <= len(m.tabs()) {
			cmd := m.switchTab(m.tabs()[n-1])
			return m, cmd
		}
	}

	return m, nil
}

// handleHelpKey drives the help box: it scrolls, and anything that would close
// something closes it.
func (m Model) handleHelpKey(msg fmt.Stringer) (tea.Model, tea.Cmd) {
	switch {
	case msg.String() == "ctrl+c":
		m.quit = true
		return m, tea.Quit
	case key.Matches(msg, m.keys.Help, m.keys.ClearFilter, m.keys.Quit):
		m.helpOpen = false
	case key.Matches(msg, m.keys.Up):
		m.scrollHelp(-1)
	case key.Matches(msg, m.keys.Down):
		m.scrollHelp(1)
	case key.Matches(msg, m.keys.PageUp, m.keys.DetailUp):
		m.scrollHelp(-10)
	case key.Matches(msg, m.keys.PageDown, m.keys.DetailDown):
		m.scrollHelp(10)
	}
	return m, nil
}

// moved settles everything after the user moved the cursor. The pull request
// it landed on counts as seen once the cursor has rested there.
func (m *Model) moved() tea.Cmd {
	m.clampCursor()
	m.syncDetail()
	pr, ok := m.selected()
	if !ok {
		return nil
	}
	return settleCmd(pr.Key())
}

// switchTab shows another tab.
func (m *Model) switchTab(t tabID) tea.Cmd {
	if t != m.tab {
		m.tab = t
		m.cursor, m.offset = 0, 0
		m.recompute()
	}
	return m.moved()
}

// handleWheel scrolls the detail pane when the pointer is over it, and the
// list otherwise.
func (m Model) handleWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	mt := m.metrics()
	mouse := msg.Mouse()
	if m.helpOpen {
		switch mouse.Button {
		case tea.MouseWheelUp:
			m.scrollHelp(-3)
		case tea.MouseWheelDown:
			m.scrollHelp(3)
		}
		return m, nil
	}
	if m.mode == modePalette {
		switch mouse.Button {
		case tea.MouseWheelUp:
			m.movePalette(-1)
		case tea.MouseWheelDown:
			m.movePalette(1)
		}
		return m, nil
	}
	overDetail := mt.overDetail(mouse.X, mouse.Y)

	switch mouse.Button {
	case tea.MouseWheelUp:
		if overDetail {
			m.detail.ScrollUp(3)
			return m, nil
		}
		m.cursor--
		if len(m.visible) == 0 {
			m.offset--
		}
	case tea.MouseWheelDown:
		if overDetail {
			m.detail.ScrollDown(3)
			return m, nil
		}
		m.cursor++
		if len(m.visible) == 0 {
			m.offset++
		}
	default:
		return m, nil
	}
	cmd := m.moved()
	return m, cmd
}

// overDetail reports whether a screen position is on the detail pane or the
// line that sets it off. The wheel and a click must agree on where the list
// ends.
func (mt metrics) overDetail(x, y int) bool {
	switch {
	case mt.splitDetail:
		return x >= margin+mt.listW
	case mt.stackDetail:
		return y >= headerLines+mt.listH
	default:
		return mt.fullDetail
	}
}

// handleClick follows a click on a count in the header or on a tab, moves the
// cursor to the clicked row, or, on the row it is already on, toggles the
// detail pane.
func (m Model) handleClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft {
		return m, nil
	}
	mt := m.metrics()
	switch {
	case m.helpOpen:
		m.helpOpen = false
		return m, nil
	case m.mode == modePalette:
		m.closePalette()
		return m, nil
	case mouse.Y == 0:
		if m.turnsView() == "" || !strings.Contains(m.headerView(mt), m.turnsView()) {
			return m, nil // too narrow to be drawn
		}
		left := margin + ansi.StringWidth(m.theme.Logo) + headerGap
		for _, s := range m.turnSpans() {
			if x := mouse.X - left; x >= s.x && x < s.x+s.width {
				m.jumpLane(s.lane)
				cmd := m.moved()
				return m, cmd
			}
		}
		return m, nil
	case mouse.Y == tabRow:
		for _, s := range m.tabSpans(m.tabsRoom(mt)) {
			if x := mouse.X - margin; x >= s.x && x < s.x+s.width {
				cmd := m.switchTab(s.id)
				return m, cmd
			}
		}
		return m, nil
	case mt.overDetail(mouse.X, mouse.Y):
		return m, nil
	}

	row, slots := mouse.Y-m.listTop(), m.slots()
	if row < 0 || row >= mt.listH || m.offset+row >= len(slots) {
		return m, nil
	}
	switch s := slots[m.offset+row]; s.kind {
	case slotHeading:
		m.toggleFold(s.group.name)
		return m, nil
	case slotBlank:
		return m, nil
	}
	if at := slots[m.offset+row].row; at != m.cursor {
		m.cursor = at
		cmd := m.moved()
		return m, cmd
	}
	if m.mode != modeList {
		return m, nil
	}
	return m.handleListKey(stroke(m.keys.Detail.Keys()[0]))
}

// tabRow is the terminal row of the tab bar.
const tabRow = 1

// listTop is the terminal row the first list entry is drawn on.
func (m Model) listTop() int { return headerLines }

// applyTheme rebuilds every style for the detected background and pushes the
// palette into the bubbles that own their own styling.
func (m *Model) applyTheme(dark bool) {
	m.theme = NewTheme(dark)
	m.filter.SetStyles(textinput.DefaultStyles(dark))
	m.spinner.Style = m.theme.Spinner
	palette := textinput.DefaultStyles(dark)
	palette.Cursor.Blink = false
	palette.Cursor.Color = m.theme.Pink
	m.palette.SetStyles(palette)
	m.refreshDetail()
}

// applySize propagates the current layout into the child bubbles and re-clamps
// scrolling. It must run after anything that changes the layout.
func (m *Model) applySize() {
	mt := m.metrics()
	m.filter.SetWidth(filterWidth(mt.innerW))
	m.palette.SetWidth(m.paletteWidth() - 4)
	if m.detailOpen {
		m.detail.SetWidth(mt.paneW())
		m.detail.SetHeight(mt.paneH())
		// Detail content is wrapped to the pane width, so a resize needs a
		// rebuild rather than just a reflow.
		m.refreshDetail()
	}
	m.clampCursor()
}
