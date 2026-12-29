package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

// humanAge renders a duration the way a person would say it out loud.
func humanAge(d time.Duration, s Strings) string {
	switch {
	case d < time.Minute:
		return s.AgeNow
	case d < time.Hour:
		return fmt.Sprintf(s.AgeMin, int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(s.AgeHour, int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf(s.AgeDay, int(d.Hours()/24))
	case d < 35*24*time.Hour:
		return fmt.Sprintf(s.AgeWeek, int(d.Hours()/24/7))
	default:
		return fmt.Sprintf(s.AgeMonth, int(d.Hours()/24/30))
	}
}

// shortAge is humanAge in at most five cells, for the age column. The units
// are the same in every language: a translated one does not fit.
func shortAge(d time.Duration) string {
	if d < time.Minute {
		return "now"
	}
	return humanAge(d, english)
}

// issueIcon marks an issue in the list, where a pull request shows its check
// and review state instead. It is deliberately not one of the colored circles
// those use, so an issue never reads as a check result.
const issueIcon = "🎫"

// arrivedIcon marks a pull request that joined the list since it was first
// shown, the counterpart of the farewell a merged one gets.
const arrivedIcon = "🆕"

// changedIcon marks a pull request whose check or review state changed while
// it was on the list: its CI finished, say, or a reviewer approved it.
const changedIcon = "🔔"

// hiddenIcon marks a pull request the user hid, while hidden ones are shown.
const hiddenIcon = "🙈"

// pinnedIcon marks a pull request the user keeps on top.
const pinnedIcon = "📌"

// selectedIcon marks a pull request picked for the coding agent.
const selectedIcon = "🎯"

// conflictIcon marks a pull request that no longer merges cleanly into its
// base, which the check and review glyphs alone would not tell you.
const conflictIcon = "💥"

// draftIcon marks a draft, in the place a review decision would take: nobody
// has been asked to decide yet.
const draftIcon = "📝"

// kindIcon is the glyphs at the head of a row run together: the ticket for an
// issue, and the check, review and conflict state for a pull request. The row
// spreads the same glyphs over columns; this is what a change is judged by.
func kindIcon(pr gh.PR) string {
	return strings.Join(slices.DeleteFunc(stateIcons(pr), func(s string) bool { return s == "" }), "")
}

// iconSlots is how many state columns stateIcons fills.
const iconSlots = 3

// stateIcons is the check, review and conflict glyph of a row, "" where there
// is nothing to say. The emoji names the state; iconSet.draw decides how it
// looks.
func stateIcons(pr gh.PR) []string {
	if pr.IsIssue {
		return []string{issueIcon, "", ""}
	}
	review := reviewIcon(pr.Review)
	if pr.IsDraft {
		review = draftIcon
	}
	return []string{checkIcon(pr.Check), review, mergeIcon(pr)}
}

// iconSet is how the state icons are drawn. In the code every icon goes by its
// emoji, whatever the set.
type iconSet int

const (
	// iconGlyphs are one-cell symbols, told apart by shape as well as color.
	iconGlyphs iconSet = iota
	iconEmoji
	// iconText is plain ASCII, for fonts that lack the symbols.
	iconText
)

// ParseIcons resolves the icons setting of the config file.
func ParseIcons(s string) iconSet {
	switch s {
	case "emoji":
		return iconEmoji
	case "text":
		return iconText
	default:
		return iconGlyphs
	}
}

// width is the column an icon of the set takes, gap included.
func (s iconSet) width() int {
	if s == iconGlyphs {
		return 2
	}
	return 3
}

// draw is the set's version of an icon.
func (s iconSet) draw(icon string) string {
	switch s {
	case iconEmoji:
		return icon
	case iconText:
		return textIcons[icon]
	default:
		return glyphIcons[icon]
	}
}

var glyphIcons = map[string]string{
	"🟢": "●", "🟡": "◐", "🔴": "✕", "⚪": "○",
	"✅": "✓", "🔁": "±", "👀": "◇", draftIcon: "✎",
	conflictIcon: "≠", issueIcon: "◈",
	arrivedIcon: "✦", changedIcon: "•", hiddenIcon: "⊘", pinnedIcon: "▴", selectedIcon: "■",
}

var textIcons = map[string]string{
	"🟢": "v", "🟡": "~", "🔴": "x", "⚪": "-",
	"✅": "ok", "🔁": "ch", "👀": "rv", draftIcon: "dr",
	conflictIcon: "!", issueIcon: "i",
	arrivedIcon: "+", changedIcon: "*", hiddenIcon: "h", pinnedIcon: "^", selectedIcon: "#",
}

// mergeIcon is the conflict glyph, or "" for a pull request that merges
// cleanly or whose state GitHub has not worked out yet.
func mergeIcon(pr gh.PR) string {
	if pr.Conflicts() {
		return conflictIcon
	}
	return ""
}

// checkIcon maps a rolled-up CI state to a single glyph.
func checkIcon(c gh.Check) string {
	switch c {
	case gh.CheckSuccess:
		return "🟢"
	case gh.CheckPending, gh.CheckExpected:
		return "🟡"
	case gh.CheckFailure, gh.CheckError:
		return "🔴"
	default:
		return "⚪"
	}
}

// checkWord spells out a rolled-up CI state.
func checkWord(c gh.Check, s Strings) string {
	switch c {
	case gh.CheckSuccess:
		return s.CheckPass
	case gh.CheckPending, gh.CheckExpected:
		return s.CheckRun
	case gh.CheckFailure, gh.CheckError:
		return s.CheckFail
	default:
		return s.CheckNone
	}
}

// reviewIcon maps a review decision to a glyph, or "" when the repository has
// no review requirement at all.
func reviewIcon(r gh.Review) string {
	switch r {
	case gh.ReviewApproved:
		return "✅"
	case gh.ReviewChanges:
		return "🔁"
	case gh.ReviewRequired:
		return "👀"
	case gh.ReviewNone:
		return ""
	default:
		return ""
	}
}

// reviewWord spells out a review decision.
func reviewWord(r gh.Review, s Strings) string {
	switch r {
	case gh.ReviewApproved:
		return s.ReviewApproved
	case gh.ReviewChanges:
		return s.ReviewChanges
	case gh.ReviewRequired:
		return s.ReviewRequired
	default:
		return ""
	}
}

// stateWord describes how a pull request left the list, for the farewell band.
func stateWord(st gh.State, s Strings) (icon, word string) {
	switch st {
	case gh.StateMerged:
		return "🎉", s.FarewellMerged
	case gh.StateClosed:
		return "🌙", s.FarewellClosed
	case gh.StateOpen:
		return "👋", s.FarewellDropped
	default:
		return "👋", s.FarewellDropped
	}
}

// truncate shortens s to width display cells, appending an ellipsis when it
// had to cut. It is ANSI- and wide-rune-aware.
func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	return ansi.Truncate(s, width, "…")
}

// pad right-pads s with spaces to width display cells, leaving longer strings
// untouched.
func pad(s string, width int) string {
	gap := width - ansi.StringWidth(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(" ", gap)
}

// compact shortens a count to at most four cells: 942, 1.2k, 21k, 1.4M.
func compact(n int) string {
	switch {
	case n < 1000:
		return strconv.Itoa(n)
	case n < 9950:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	case n < 999_500:
		return fmt.Sprintf("%.0fk", float64(n)/1000)
	default:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
}
