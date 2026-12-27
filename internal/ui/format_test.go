package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/kanywst/prpr/internal/gh"
)

func TestHumanAge(t *testing.T) {
	en := Catalog(LangEN)
	tests := []struct {
		in   time.Duration
		want string
	}{
		{-time.Hour, "just now"}, // a clock skewed into the future reads as now
		{30 * time.Second, "just now"},
		{90 * time.Second, "1m"},
		{59 * time.Minute, "59m"},
		{3 * time.Hour, "3h"},
		{47 * time.Hour, "1d"},
		{6 * 24 * time.Hour, "6d"},
		{10 * 24 * time.Hour, "1w"},
		{60 * 24 * time.Hour, "2mo"},
	}
	for _, tt := range tests {
		if got := humanAge(tt.in, en); got != tt.want {
			t.Errorf("humanAge(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}

	if got := humanAge(3*time.Hour, Catalog(LangJA)); got != "3時間" {
		t.Errorf("humanAge in Japanese = %q, want %q", got, "3時間")
	}
}

func TestADraftStillShowsItsChecks(t *testing.T) {
	pr := gh.PR{IsDraft: true, Check: gh.CheckFailure, Review: gh.ReviewRequired}
	if got, want := kindIcon(pr), "🔴"+draftIcon; got != want {
		t.Errorf("kindIcon(red draft) = %q, want %q", got, want)
	}
}

func TestEveryIconSetCoversEveryState(t *testing.T) {
	for _, c := range []gh.Check{gh.CheckNone, gh.CheckSuccess, gh.CheckPending, gh.CheckFailure} {
		for _, r := range []gh.Review{gh.ReviewApproved, gh.ReviewChanges, gh.ReviewRequired} {
			for _, set := range []iconSet{iconGlyphs, iconEmoji, iconText} {
				for i, icon := range stateIcons(gh.PR{Check: c, Review: r, Mergeable: gh.MergeableConflict}) {
					if got := set.draw(icon); got == "" || ansi.StringWidth(got) >= set.width() {
						t.Errorf("icon %d of set %d for %q/%q = %q", i, set, c, r, got)
					}
				}
			}
		}
	}
}

func TestReviewIconEmptyWhenNoDecision(t *testing.T) {
	if got := reviewIcon(gh.ReviewNone); got != "" {
		t.Errorf("reviewIcon(none) = %q, want empty", got)
	}
	if got := reviewIcon(gh.ReviewApproved); got != "✅" {
		t.Errorf("reviewIcon(approved) = %q, want ✅", got)
	}
}

func TestMatchesFilter(t *testing.T) {
	pr := gh.PR{
		Number: 128,
		Title:  "api: add Rate Limiter",
		Repo:   "0-draft/api",
		Author: "kanywst",
		Labels: []string{"enhancement"},
	}

	tests := []struct {
		query string
		want  bool
	}{
		{"", true},
		{"   ", true},
		{"rate", true},
		{"RATE", true},
		{"0-draft", true},
		{"kanywst", true},
		{"#128", true},
		{"128", true},
		{"enhancement", true},
		{"kanywst rate", true},  // every term must match
		{"kanywst nope", false}, // ...so one miss rejects
		{"nothing here", false},
	}
	for _, tt := range tests {
		if got := matchesFilter(pr, tt.query); got != tt.want {
			t.Errorf("matchesFilter(%q) = %v, want %v", tt.query, got, tt.want)
		}
	}
}

func TestMatchesFilterByState(t *testing.T) {
	failing := gh.PR{Title: "fix api", Check: gh.CheckFailure, Review: gh.ReviewChanges}
	errored := gh.PR{Check: gh.CheckError}
	running := gh.PR{Check: gh.CheckPending, Review: gh.ReviewRequired}
	expected := gh.PR{Check: gh.CheckExpected}
	ready := gh.PR{Check: gh.CheckSuccess, Review: gh.ReviewApproved}
	conflicting := gh.PR{Mergeable: gh.MergeableConflict, IsDraft: true}
	bare := gh.PR{Title: "this is: failing"}

	tests := []struct {
		query string
		pr    gh.PR
		want  bool
	}{
		{"is:failing", failing, true},
		{"is:failing", errored, true},
		{"is:failing", running, false},
		{"is:failing", bare, false},
		{"IS:Failing", failing, true},
		{"is:running", running, true},
		{"is:running", expected, true},
		{"is:running", ready, false},
		{"is:passing", ready, true},
		{"is:passing", failing, false},
		{"is:approved", ready, true},
		{"is:approved", running, false},
		{"is:changes", failing, true},
		{"is:changes", ready, false},
		{"is:review", running, true},
		{"is:review", ready, false},
		{"is:conflict", conflicting, true},
		{"is:conflict", ready, false},
		{"is:draft", conflicting, true},
		{"is:draft", ready, false},
		// Half-typed words already narrow.
		{"is:", bare, true},
		{"is:fail", failing, true},
		{"is:fail", ready, false},
		// Terms are ANDed, with each other and with plain text.
		{"is:failing api", failing, true},
		{"is:failing readme", failing, false},
		{"is:passing is:approved", ready, true},
		{"is:passing is:draft", ready, false},
		{"is:draft is:failing", gh.PR{IsDraft: true, Check: gh.CheckFailure}, true},
		// A word that names no state matches nothing, rather than everything.
		{"is:nonsense", ready, false},
		// Labels are free text, so one that looks like a state is still found.
		{"is:wontfix", gh.PR{Labels: []string{"is:wontfix"}}, true},
	}
	for _, tt := range tests {
		if got := matchesFilter(tt.pr, tt.query); got != tt.want {
			t.Errorf("matchesFilter(%+v, %q) = %v, want %v", tt.pr, tt.query, got, tt.want)
		}
	}
}

func TestTruncateRespectsDisplayWidth(t *testing.T) {
	if got := truncate("hello", 0); got != "" {
		t.Errorf("truncate(width 0) = %q, want empty", got)
	}
	if got := truncate("hello", 10); got != "hello" {
		t.Errorf("truncate of a short string = %q, want unchanged", got)
	}
	// Wide runes count as two cells, so the result must be measured, not counted.
	got := truncate("こんにちは世界", 6)
	if w := ansi.StringWidth(got); w > 6 {
		t.Errorf("truncate produced width %d, want <= 6 (%q)", w, got)
	}
}

func TestPadReachesExactWidth(t *testing.T) {
	if w := ansi.StringWidth(pad("abc", 10)); w != 10 {
		t.Errorf("pad width = %d, want 10", w)
	}
	// Padding never truncates: an over-long string comes back untouched.
	if got := pad("abcdefghijk", 3); got != "abcdefghijk" {
		t.Errorf("pad shortened a long string: %q", got)
	}
}

func TestStateWord(t *testing.T) {
	en := Catalog(LangEN)
	if icon, _ := stateWord(gh.StateMerged, en); icon != "🎉" {
		t.Errorf("merged icon = %q, want 🎉", icon)
	}
	if icon, _ := stateWord(gh.StateClosed, en); icon != "🌙" {
		t.Errorf("closed icon = %q, want 🌙", icon)
	}
}

func TestKindIconShowsAConflict(t *testing.T) {
	pr := gh.PR{Check: gh.CheckSuccess, Review: gh.ReviewApproved}
	if got := kindIcon(pr); strings.Contains(got, conflictIcon) {
		t.Errorf("kindIcon(clean) = %q, carries the conflict icon", got)
	}
	pr.Mergeable = gh.MergeableConflict
	if got, want := kindIcon(pr), "🟢✅"+conflictIcon; got != want {
		t.Errorf("kindIcon(conflict) = %q, want %q", got, want)
	}
	pr.IsDraft = true
	if got, want := kindIcon(pr), "🟢📝"+conflictIcon; got != want {
		t.Errorf("kindIcon(draft conflict) = %q, want %q", got, want)
	}
}
