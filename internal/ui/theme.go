package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

// Theme holds every color and style the UI draws with, resolved once per
// background-color change so rendering never has to branch on light/dark.
type Theme struct {
	Dark bool

	Pink     color.Color
	Lavender color.Color
	Mint     color.Color
	Sky      color.Color
	Peach    color.Color
	Rose     color.Color
	Text     color.Color
	Subtle   color.Color
	Dim      color.Color
	// Ink is text on top of one of the colors above.
	Ink color.Color
	// Line draws rules and separators, which carry no text and may recede
	// further than anything that has to be read.
	Line color.Color
	// Selected is the background of the row under the cursor, and of anything
	// else raised a little off the page: key caps, labels.
	Selected color.Color

	// Logo is the program's name, drawn once since it never changes.
	Logo       string
	Spinner    lipgloss.Style
	Quiet      lipgloss.Style
	Status     lipgloss.Style
	StatusWarm lipgloss.Style
	Rule       lipgloss.Style

	TabActive lipgloss.Style
	TabIdle   lipgloss.Style
	TabCount  lipgloss.Style

	TitleOn lipgloss.Style
	RepoTag lipgloss.Style

	Party     lipgloss.Style
	PartyFade lipgloss.Style

	Empty      lipgloss.Style
	Error      lipgloss.Style
	Detail     lipgloss.Style
	DetailKey  lipgloss.Style
	DetailBody lipgloss.Style
	Heading    lipgloss.Style
	Scrollbar  lipgloss.Style
	FilterIcon lipgloss.Style
	Key        lipgloss.Style
	Cap        lipgloss.Style
	Box        lipgloss.Style
}

// NewTheme builds the palette for a light or dark terminal background.
//
// Every color is picked as a light/dark pair rather than a single value: the
// pastels that glow on a dark terminal turn into unreadable highlighter on a
// white one.
func NewTheme(dark bool) Theme {
	pick := lipgloss.LightDark(dark)

	t := Theme{
		Dark:     dark,
		Pink:     pick(lipgloss.Color("#C22870"), lipgloss.Color("#FF6FB5")),
		Lavender: pick(lipgloss.Color("#7C4DBF"), lipgloss.Color("#B794F6")),
		Mint:     pick(lipgloss.Color("#0A7A54"), lipgloss.Color("#5BE9B9")),
		Sky:      pick(lipgloss.Color("#0A6E90"), lipgloss.Color("#6FD3FF")),
		Peach:    pick(lipgloss.Color("#A85508"), lipgloss.Color("#FFB86C")),
		Rose:     pick(lipgloss.Color("#D01F41"), lipgloss.Color("#FF5C7A")),
		Text:     pick(lipgloss.Color("#1F2033"), lipgloss.Color("#E6E6F0")),
		Subtle:   pick(lipgloss.Color("#5C5C7A"), lipgloss.Color("#A6A6C0")),
		Dim:      pick(lipgloss.Color("#6B6B88"), lipgloss.Color("#9090AE")),
		Ink:      pick(lipgloss.Color("#FFFFFF"), lipgloss.Color("#16161F")),
		Line:     pick(lipgloss.Color("#C9C9DA"), lipgloss.Color("#4A4A63")),
		Selected: pick(lipgloss.Color("#F3E6F0"), lipgloss.Color("#332C48")),
	}

	base := lipgloss.NewStyle()

	t.Logo = t.gradient(" prpr ", t.Pink, t.Lavender)
	t.Spinner = base.Foreground(t.Pink)
	t.Quiet = base.Foreground(t.Subtle)
	t.Status = base.Foreground(t.Dim)
	t.StatusWarm = base.Foreground(t.Peach)
	t.Rule = base.Foreground(t.Line)

	t.TabActive = base.Bold(true).Foreground(t.Pink).Background(t.Selected).Padding(0, 1)
	t.TabIdle = base.Foreground(t.Subtle)
	t.TabCount = base.Foreground(t.Dim)

	t.TitleOn = base.Bold(true).Foreground(t.Text)
	t.RepoTag = base.Foreground(t.Sky)

	t.Party = base.Bold(true).Foreground(t.Mint)
	t.PartyFade = base.Foreground(t.Dim)

	t.Empty = base.Foreground(t.Subtle)
	t.Error = base.Foreground(t.Rose)
	t.Detail = base.Foreground(t.Text)
	t.DetailKey = base.Foreground(t.Dim)
	t.DetailBody = base.Foreground(t.Subtle)
	t.Heading = base.Bold(true).Foreground(t.Lavender)
	t.Scrollbar = base.Foreground(t.Dim)
	t.FilterIcon = base.Foreground(t.Pink)
	t.Key = base.Foreground(t.Lavender)
	t.Cap = base.Foreground(t.Lavender).Background(t.Selected).Padding(0, 1)
	t.Box = base.Border(lipgloss.RoundedBorder()).BorderForeground(t.Pink).Padding(0, 1)

	return t
}

// pill is text on a block of color.
func (t Theme) pill(c color.Color, text string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(t.Ink).Background(c).Render(" " + text + " ")
}

// tag is a pill that does not ask for attention.
func (t Theme) tag(text string) string {
	return lipgloss.NewStyle().Foreground(t.Subtle).Background(t.Selected).Render(" " + text + " ")
}

// gradient is text on a background running from one color to another.
func (t Theme) gradient(text string, from, to color.Color) string {
	runes := []rune(text)
	var b strings.Builder
	for i, c := range lipgloss.Blend1D(len(runes), from, to) {
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(t.Ink).Background(c).Render(string(runes[i])))
	}
	return b.String()
}
