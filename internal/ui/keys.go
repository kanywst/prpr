package ui

import (
	"charm.land/bubbles/v2/key"

	"github.com/kanywst/prpr/internal/gh"
)

// KeyMap is every binding prpr responds to in list mode. The footer and the
// help box are built from it, so they cannot drift from what Update does.
type KeyMap struct {
	Up          key.Binding
	Down        key.Binding
	Top         key.Binding
	Bottom      key.Binding
	PageUp      key.Binding
	PageDown    key.Binding
	NextGroup   key.Binding
	PrevGroup   key.Binding
	Fold        key.Binding
	NextTab     key.Binding
	PrevTab     key.Binding
	Open        key.Binding
	Checks      key.Binding
	Detail      key.Binding
	DetailUp    key.Binding
	DetailDown  key.Binding
	Copy        key.Binding
	CopyBranch  key.Binding
	Hide        key.Binding
	Undo        key.Binding
	ShowHidden  key.Binding
	Pin         key.Binding
	Select      key.Binding
	HandOff     key.Binding
	CopyPrompt  key.Binding
	Density     key.Binding
	Refresh     key.Binding
	Sort        key.Binding
	Filter      key.Binding
	ClearFilter key.Binding
	Palette     key.Binding
	Help        key.Binding
	Suspend     key.Binding
	Quit        key.Binding
}

// DefaultKeyMap returns the stock bindings, with help text in the active
// language.
func DefaultKeyMap(s Strings) KeyMap {
	return KeyMap{
		Up:          key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", s.HelpUp)),
		Down:        key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", s.HelpDown)),
		Top:         key.NewBinding(key.WithKeys("home", "g"), key.WithHelp("g", s.HelpTop)),
		Bottom:      key.NewBinding(key.WithKeys("end", "G"), key.WithHelp("G", s.HelpBottom)),
		PageUp:      key.NewBinding(key.WithKeys("pgup", "ctrl+b"), key.WithHelp("pgup", s.HelpPageUp)),
		PageDown:    key.NewBinding(key.WithKeys("pgdown", "ctrl+f"), key.WithHelp("pgdn", s.HelpPageDown)),
		NextGroup:   key.NewBinding(key.WithKeys("}", "]"), key.WithHelp("]", s.HelpNextGroup)),
		PrevGroup:   key.NewBinding(key.WithKeys("{", "["), key.WithHelp("[", s.HelpPrevGroup)),
		Fold:        key.NewBinding(key.WithKeys("z"), key.WithHelp("z", s.HelpFold)),
		NextTab:     key.NewBinding(key.WithKeys("tab", "right", "l"), key.WithHelp("tab", s.HelpNextTab)),
		PrevTab:     key.NewBinding(key.WithKeys("shift+tab", "left", "h"), key.WithHelp("⇧tab", s.HelpPrevTab)),
		Open:        key.NewBinding(key.WithKeys("enter", "o"), key.WithHelp("⏎", s.HelpOpen)),
		Checks:      key.NewBinding(key.WithKeys("c"), key.WithHelp("c", s.HelpChecks)),
		Detail:      key.NewBinding(key.WithKeys("space", "d"), key.WithHelp("space", s.HelpDetail)),
		DetailUp:    key.NewBinding(key.WithKeys("K", "ctrl+u"), key.WithHelp("K", s.HelpDetailUp)),
		DetailDown:  key.NewBinding(key.WithKeys("J", "ctrl+d"), key.WithHelp("J", s.HelpDetailDown)),
		Copy:        key.NewBinding(key.WithKeys("y"), key.WithHelp("y", s.HelpCopy)),
		CopyBranch:  key.NewBinding(key.WithKeys("b"), key.WithHelp("b", s.HelpCopyBranch)),
		Hide:        key.NewBinding(key.WithKeys("x"), key.WithHelp("x", s.HelpHide)),
		Undo:        key.NewBinding(key.WithKeys("u"), key.WithHelp("u", s.HelpUndo)),
		ShowHidden:  key.NewBinding(key.WithKeys("X"), key.WithHelp("X", s.HelpShowHidden)),
		Pin:         key.NewBinding(key.WithKeys("p"), key.WithHelp("p", s.HelpPin)),
		Select:      key.NewBinding(key.WithKeys("m"), key.WithHelp("m", s.HelpSelect)),
		HandOff:     key.NewBinding(key.WithKeys("a"), key.WithHelp("a", s.HelpHandOff)),
		CopyPrompt:  key.NewBinding(key.WithKeys("A"), key.WithHelp("A", s.HelpCopyPrompt)),
		Density:     key.NewBinding(key.WithKeys("v"), key.WithHelp("v", s.HelpDensity)),
		Refresh:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", s.HelpRefresh)),
		Sort:        key.NewBinding(key.WithKeys("s"), key.WithHelp("s", s.HelpSort)),
		Filter:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", s.HelpFilter)),
		ClearFilter: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", s.HelpClearFilter)),
		Palette:     key.NewBinding(key.WithKeys(":", "ctrl+k"), key.WithHelp(":", s.HelpPalette)),
		Help:        key.NewBinding(key.WithKeys("?"), key.WithHelp("?", s.HelpHelp)),
		Suspend:     key.NewBinding(key.WithKeys("ctrl+z"), key.WithHelp("ctrl+z", s.HelpSuspend)),
		// esc is deliberately not a quit key. It is what clears the filter,
		// and the two collided: accepting a filter with enter and then
		// pressing esc to clear it quit the program instead.
		Quit: key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", s.HelpQuit)),
	}
}

// hints are the bindings the footer names, most useful first for a pull request
// with this next move. The help and quit keys are not among them: the footer
// always keeps room for those.
func (k KeyMap) hints(next gh.Next) []key.Binding {
	rest := []key.Binding{k.Detail, k.Filter, k.Palette, k.Hide, k.Copy, k.NextTab, k.Sort}
	switch next {
	case gh.NextFixChecks, gh.NextChecks:
		return append([]key.Binding{k.Checks, k.Open}, rest...)
	case gh.NextRebase:
		return append([]key.Binding{k.Open, k.CopyBranch}, rest...)
	default:
		return append([]key.Binding{k.Open}, rest...)
	}
}

// groups is every binding, for the help box.
func (k KeyMap) groups() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Top, k.Bottom, k.PageUp, k.PageDown, k.NextGroup, k.PrevGroup, k.Fold, k.NextTab, k.PrevTab},
		{k.Open, k.Checks, k.Copy, k.CopyBranch, k.Pin, k.Hide, k.Undo, k.ShowHidden, k.Select, k.HandOff, k.CopyPrompt},
		{k.Detail, k.DetailUp, k.DetailDown, k.Filter, k.ClearFilter, k.Sort, k.Density},
		{k.Palette, k.Refresh, k.Help, k.Suspend, k.Quit},
	}
}

// FilterKeyMap is the reduced set of bindings active while the filter input
// has focus. Everything else is text, and belongs to the input.
type FilterKeyMap struct {
	Accept   key.Binding
	Cancel   key.Binding
	Complete key.Binding
}

// DefaultFilterKeyMap returns the stock filter-mode bindings.
func DefaultFilterKeyMap(s Strings) FilterKeyMap {
	return FilterKeyMap{
		Accept:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("⏎", s.HelpAccept)),
		Complete: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", s.HelpComplete)),
		Cancel:   key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc", s.HelpCancel)),
	}
}
