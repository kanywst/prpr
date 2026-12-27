package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/kanywst/prpr/internal/gh"
)

// matchesFilter is matchesQuery for a pull request nothing else is known about.
func matchesFilter(pr gh.PR, query string) bool { return matchesQuery(pr, query, facts{}) }

// matchesQuery reports whether a pull request matches a filter query.
//
// Every whitespace-separated term must match, so "kt api" narrows rather than
// widens, and a leading "-" keeps what the term does not match. A plain term
// is looked for, ignoring case, in every field a person is likely to type:
// title, repository, author, number (with or without "#") and labels. A
// qualified one like is:failing or author:alice asks about that alone.
func matchesQuery(pr gh.PR, query string, f facts) bool {
	fields := slices.Concat([]string{pr.Title, pr.Repo, pr.Author, "#" + strconv.Itoa(pr.Number)}, pr.Labels)
	for i := range fields {
		fields[i] = strings.ToLower(fields[i])
	}

	for _, term := range strings.Fields(strings.ToLower(query)) {
		positive, negated := strings.CutPrefix(term, "-")
		if positive == "" || strings.HasSuffix(positive, ":") && isQualifier(positive) {
			// Still being typed. Matching everything keeps the list from
			// blinking empty.
			continue
		}
		if matchesTerm(pr, positive, fields, f) == negated {
			return false
		}
	}
	return true
}

// matchesTerm reports whether one term, stripped of its "-", matches.
func matchesTerm(pr gh.PR, term string, fields []string, f facts) bool {
	if q, value, ok := strings.Cut(term, ":"); ok && matchesQualifier(pr, q, value, f) {
		return true
	}
	// A qualified term falls through to here on purpose: "fix:" is how many a
	// title starts, and a label can be called anything.
	for _, field := range fields {
		if strings.Contains(field, term) {
			return true
		}
	}
	return false
}

// qualifiers are the words that take a value after a colon.
var qualifiers = []string{"is:", "author:", "repo:", "label:", "needs:", "base:", "head:"}

func isQualifier(s string) bool {
	return slices.Contains(qualifiers, s)
}

func matchesQualifier(pr gh.PR, qualifier, value string, f facts) bool {
	has := func(s string) bool { return strings.Contains(strings.ToLower(s), value) }
	switch qualifier {
	case "is":
		return matchesState(pr, value, f)
	case "needs":
		return strings.HasPrefix(needs(f.next), value)
	case "author":
		if value == "@me" {
			return pr.AuthoredBy(f.me)
		}
		return has(pr.Author)
	case "repo":
		return has(pr.Repo)
	case "base":
		return has(pr.BaseRef)
	case "head":
		return has(pr.HeadRef)
	case "label":
		for _, l := range pr.Labels {
			if has(l) {
				return true
			}
		}
	}
	return false
}

// needs names who or what a move waits on, for the needs: filter. Your own
// moves are named for what you would do.
func needs(n gh.Next) string {
	switch n {
	case gh.NextReview, gh.NextReReview:
		return "review"
	case gh.NextFixChecks, gh.NextRebase, gh.NextAddress, gh.NextThreads:
		return "fix"
	case gh.NextMerge:
		return "merge"
	case gh.NextReviewers:
		return "others"
	case gh.NextAuthor:
		return "author"
	case gh.NextMaintainer:
		return "maintainer"
	default:
		return ""
	}
}

// needsWords are the words "needs:" takes.
var needsWords = []string{"review", "fix", "merge", "others", "author", "maintainer"}

// stateFilters are the words "is:" takes. A draft's checks count too.
var stateFilters = []struct {
	word string
	keep func(gh.PR, facts) bool
}{
	{"yours", func(_ gh.PR, f facts) bool { return f.next.Yours() }},
	{"ready", func(_ gh.PR, f facts) bool { return f.next == gh.NextMerge || f.next == gh.NextMaintainer }},
	{"passing", func(p gh.PR, _ facts) bool { return p.Check == gh.CheckSuccess }},
	{"running", func(p gh.PR, _ facts) bool { return p.Check == gh.CheckPending || p.Check == gh.CheckExpected }},
	{"failing", func(p gh.PR, _ facts) bool { return p.Check == gh.CheckFailure || p.Check == gh.CheckError }},
	{"approved", func(p gh.PR, _ facts) bool { return p.Review == gh.ReviewApproved }},
	{"changes", func(p gh.PR, _ facts) bool { return p.Review == gh.ReviewChanges }},
	{"review", func(p gh.PR, _ facts) bool { return p.Review == gh.ReviewRequired }},
	{"conflict", func(p gh.PR, _ facts) bool { return p.Conflicts() }},
	{"draft", func(p gh.PR, _ facts) bool { return p.IsDraft }},
	{"unresolved", func(p gh.PR, _ facts) bool { return p.Threads > 0 }},
	{"landing", func(_ gh.PR, f facts) bool { return f.next == gh.NextLanding }},
	{"stacked", func(_ gh.PR, f facts) bool { return f.parent != 0 }},
	{"stale", func(_ gh.PR, f facts) bool { return f.stale }},
	{"small", func(p gh.PR, _ facts) bool { return !p.IsIssue && p.Changed() <= gh.SmallAt }},
	{"large", func(p gh.PR, _ facts) bool { return p.Changed() >= gh.LargeAt }},
	{"new", func(_ gh.PR, f facts) bool { return f.arrived }},
	{"updated", func(_ gh.PR, f facts) bool { return f.changed }},
}

// matchesState reports whether a pull request is in the state the start of a
// word names. A prefix is enough, so the list narrows while the word is being
// typed.
func matchesState(pr gh.PR, prefix string, f facts) bool {
	for _, s := range stateFilters {
		if strings.HasPrefix(s.word, prefix) && s.keep(pr, f) {
			return true
		}
	}
	return false
}

// completions are the ways to finish the last term of a query, as whole
// terms. A term that is not the start of anything has none.
func completions(query string) []string {
	if query == "" || strings.HasSuffix(query, " ") {
		return nil
	}
	term := query[strings.LastIndex(query, " ")+1:]
	bare, negated := strings.CutPrefix(strings.ToLower(term), "-")
	if bare == "" {
		return nil
	}
	sign := ""
	if negated {
		sign = "-"
	}
	var out []string
	if value, ok := strings.CutPrefix(bare, "is:"); ok {
		for _, s := range stateFilters {
			if strings.HasPrefix(s.word, value) && s.word != value {
				out = append(out, sign+"is:"+s.word)
			}
		}
		return out
	}
	if value, ok := strings.CutPrefix(bare, "needs:"); ok {
		for _, w := range needsWords {
			if strings.HasPrefix(w, value) && w != value {
				out = append(out, sign+"needs:"+w)
			}
		}
		return out
	}
	for _, q := range qualifiers {
		if strings.HasPrefix(q, bare) && q != bare {
			out = append(out, sign+q)
		}
	}
	return out
}

// complete replaces the last term of query with the first completion.
func complete(query string) string {
	options := completions(query)
	if len(options) == 0 {
		return query
	}
	return query[:strings.LastIndex(query, " ")+1] + options[0]
}
