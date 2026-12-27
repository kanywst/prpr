package ui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"

	"github.com/kanywst/prpr/internal/gh"
)

// detailKeyWidth is the column the names of the fields take. It fits the
// longest one in either language.
const detailKeyWidth = 13

// extra is what was fetched for the detail pane, and the state of the pull
// request it was fetched for.
type extra struct {
	detail  gh.Detail
	err     error
	updated time.Time
	check   gh.Check
}

// extraFor returns the fetched detail of pr, when it still describes it.
func (m Model) extraFor(pr gh.PR) (extra, bool) {
	e, ok := m.extras[pr.Key()]
	return e, ok && e.updated.Equal(pr.UpdatedAt) && e.check == pr.Check
}

// ago is a point in time as a sentence would put it.
func (m Model) ago(at time.Time) string {
	// "just now" already says when; "just now ago" does not read.
	if d := m.now.Sub(at); d >= time.Minute {
		return fmt.Sprintf(m.s.AgeAgo, humanAge(d, m.s))
	}
	return m.s.AgeNow
}

// detailContent builds the text shown in the detail viewport.
func (m Model) detailContent(pr gh.PR) string {
	width := max(m.metrics().detailW, 20)
	t, f := m.theme, m.facts(pr)

	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", t.RepoTag.Render(pr.Repo),
		lipgloss.NewStyle().Foreground(t.Lavender).Hyperlink(pr.URL).Render(fmt.Sprintf("#%d", pr.Number)))
	b.WriteString(t.TitleOn.Render(lipgloss.Wrap(pr.Title, width, "")) + "\n\n")

	row := func(key, value string) {
		if value == "" {
			return
		}
		// The values line up, and one that wraps stays in its column.
		value = lipgloss.Wrap(value, max(width-detailKeyWidth, 10), "")
		value = strings.ReplaceAll(value, "\n", "\n"+strings.Repeat(" ", detailKeyWidth))
		fmt.Fprintf(&b, "%s%s\n", t.DetailKey.Render(pad(key, detailKeyWidth)), t.Detail.Render(value))
	}

	extra, loaded := m.extraFor(pr)
	loaded = loaded && extra.err == nil
	if done, ok := m.doneAt(pr); ok {
		icon, _ := stateWord(done.State, m.s)
		word := m.s.DoneMerged
		if done.State == gh.StateClosed {
			word = m.s.DoneClosed
		}
		row(m.s.DetailState, icon+" "+word+" "+m.ago(done.At))
	} else {
		next := nextLabel(f.next, m.s)
		switch {
		case f.next == gh.NextBlocked, loaded && extra.detail.Blocked && f.next == gh.NextMerge:
			next += " (" + m.s.DetailBlocked + ")"
		case loaded && extra.detail.Behind:
			next += " (" + m.s.DetailBehind + ")"
		}
		row(m.s.DetailNext, next)
		row(m.s.DetailState, m.stateLine(pr))
	}
	if loaded {
		for _, c := range extra.detail.Failing {
			row(m.s.DetailFailing, lipgloss.NewStyle().Hyperlink(httpsOnly(c.URL)).Render(c.Name))
		}
	}
	if pr.QueuePosition > 0 {
		row(m.s.DetailQueue, fmt.Sprintf(m.s.QueuePosition, pr.QueuePosition))
	}
	if f.parent != 0 {
		row(m.s.DetailStack, fmt.Sprintf("#%d", f.parent))
	}
	if pr.Threads > 0 {
		row(m.s.DetailThreads, strconv.Itoa(pr.Threads))
	}
	row(m.s.DetailAuthor, pr.Author)
	row(m.s.DetailUpdated, m.ago(pr.UpdatedAt))
	row(m.s.DetailCreated, m.ago(pr.CreatedAt))
	if !pr.IsIssue {
		row(m.s.DetailBranch, pr.HeadRef+" → "+pr.BaseRef)
		row(m.s.DetailDiff, fmt.Sprintf("+%d / -%d  %s",
			pr.Additions, pr.Deletions, fmt.Sprintf(m.s.FilesSuffix, pr.ChangedFiles)))
	}
	row(m.s.DetailComments, strconv.Itoa(pr.Comments))
	row(m.s.DetailLabels, strings.Join(pr.Labels, ", "))
	row(m.s.DetailReviewers, m.reviewersLine(pr, extra.detail.Verdicts))
	row(m.s.DetailAssignees, strings.Join(pr.Assignees, ", "))
	if loaded {
		for _, i := range extra.detail.Closes {
			row(m.s.DetailCloses, fmt.Sprintf("#%d %s", i.Number, i.Title))
		}
	}
	row(m.s.DetailURL, pr.URL)
	switch {
	case extra.err != nil:
		b.WriteString(t.StatusWarm.Render(m.s.DetailUnavailable) + "\n")
	case !loaded:
		b.WriteString(t.Empty.Render(m.s.DetailLoading) + "\n")
	}

	rule := "\n" + t.Rule.Render(strings.Repeat(ruleGlyph, width)) + "\n\n"
	if body := m.markdown(pr.Body, width); body != "" {
		b.WriteString(rule + body + "\n")
	}
	if loaded && len(extra.detail.Recent) > 0 {
		b.WriteString(rule + t.DetailKey.Render(m.s.DetailRecent) + "\n")
		for _, c := range extra.detail.Recent {
			// Bots write essays. The pane is for seeing who said what lately.
			said := truncate(strings.Join(strings.Fields(c.Body), " "), 3*width)
			fmt.Fprintf(&b, "\n%s %s\n%s\n", t.RepoTag.Render(c.Author),
				t.Empty.Render(m.ago(c.At)), t.DetailBody.Render(lipgloss.Wrap(said, width, "")))
		}
	}
	return b.String()
}

// stateLine spells the row's glyphs out.
func (m Model) stateLine(pr gh.PR) string {
	if pr.IsIssue {
		return issueIcon + " " + m.s.IssueWord
	}
	checks := checkIcon(pr.Check) + " " + checkWord(pr.Check, m.s)
	if n := pr.Checks.Total(); n > 0 {
		checks += fmt.Sprintf(" (%d/%d)", pr.Checks.Passed, n)
	}
	parts := []string{checks}
	if pr.IsDraft {
		parts = append(parts, draftIcon+" "+m.s.CheckDraft)
	}
	if r := reviewIcon(pr.Review); r != "" {
		parts = append(parts, r+" "+reviewWord(pr.Review, m.s))
	}
	if c := mergeIcon(pr); c != "" {
		parts = append(parts, c+" "+m.s.Conflicting)
	}
	return strings.Join(parts, "   ")
}

// reviewersLine names everyone with a say: those who gave a verdict, with it,
// and those still being waited for.
func (m Model) reviewersLine(pr gh.PR, verdicts []gh.Verdict) string {
	out := make([]string, 0, len(verdicts)+len(pr.Reviewers))
	waiting := make(map[string]bool, len(pr.Reviewers))
	for _, r := range pr.Reviewers {
		waiting[strings.ToLower(r)] = true
	}
	for _, v := range verdicts {
		// Someone asked again is waited for, whatever they said before.
		if icon := reviewIcon(v.State); icon != "" && !waiting[strings.ToLower(v.Login)] {
			out = append(out, icon+" "+v.Login)
		}
	}
	for _, r := range pr.Reviewers {
		out = append(out, "👀 "+r)
	}
	return strings.Join(out, "  ")
}

// httpsOnly drops a link that is not to the web. A commit status can carry
// any URL its creator likes.
func httpsOnly(url string) string {
	if strings.HasPrefix(url, "https://") {
		return ansi.Strip(url)
	}
	return ""
}

// comments matches the instructions pull request templates leave behind, and,
// so that they are skipped over, code blocks and spans that may show some.
var comments = regexp.MustCompile("(?ms)^ {0,3}(?:```.*?(?:\n {0,3}```|\\z)|~~~.*?(?:\n {0,3}~~~|\\z))|`[^`\n]+`|<!--.*?-->")

func stripComments(body string) string {
	return comments.ReplaceAllStringFunc(body, func(match string) string {
		if strings.HasPrefix(match, "<!--") {
			return ""
		}
		return match
	})
}

// maxBody bounds how much of a body is rendered. Generated changelogs run to
// tens of thousands of lines, and laying one out would stall the interface.
const maxBody = 20_000

// maxNesting is how deep quotes, lists and the like may go. The time glamour
// takes explodes with the depth, so a line of a hundred ">" would hang prpr.
const maxNesting = 16

// tooDeep reports whether body nests deeper than glamour can be trusted with.
func tooDeep(body string) bool {
	depth, deepest := 0, 0
	doc := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.DefinitionList)).
		Parser().Parse(text.NewReader([]byte(body)))
	_ = ast.Walk(doc, func(_ ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			depth--
			return ast.WalkContinue, nil
		}
		depth++
		deepest = max(deepest, depth)
		if deepest > maxNesting {
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return deepest > maxNesting
}

// markdown renders a body for the detail pane. Anything the renderer refuses
// is shown as it was written.
func (m Model) markdown(body string, width int) string {
	body = strings.TrimSpace(stripComments(body))
	if body == "" {
		return ""
	}
	if runes := []rune(body); len(runes) > maxBody {
		body = string(runes[:maxBody]) + "\n\n…"
	}
	if !tooDeep(body) {
		if out, err := m.glamour(body, width); err == nil {
			return out
		}
	}
	return m.theme.DetailBody.Render(lipgloss.Wrap(body, width, ""))
}

func (m Model) glamour(body string, width int) (string, error) {
	style := styles.LightStyleConfig
	if m.theme.Dark {
		style = styles.DarkStyleConfig
	}
	var none uint
	style.Document.Margin = &none
	style.Document.BlockPrefix, style.Document.BlockSuffix = "", ""
	r, err := glamour.NewTermRenderer(glamour.WithStyles(style), glamour.WithWordWrap(width))
	if err != nil {
		return "", err
	}
	out, err := r.Render(body)
	return strings.Trim(onlyStyling(out), "\n"), err
}

// onlyStyling drops every escape sequence but colors and links, and every
// control character but the newline. The body was cleaned when it was fetched,
// but Markdown decodes entities, so "&#27;" is an escape character again by now.
func onlyStyling(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r >= 0x7f && r < 0xa0, r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return -1
		default:
			return r
		}
	}, s)

	var b strings.Builder
	var state byte
	for s != "" {
		seq, width, n, next := ansi.DecodeSequence(s, state, nil)
		switch {
		case width > 0, seq == "\n", sgr.MatchString(seq), link.MatchString(seq):
			b.WriteString(seq)
		case seq != "" && seq[0] >= 0x80:
			// Zero-width characters are text as well.
			b.WriteString(seq)
		}
		s, state = s[n:], next
	}
	return b.String()
}

var (
	sgr  = regexp.MustCompile(`^\x1b\[[0-9;:]*m$`)
	link = regexp.MustCompile(`^\x1b\]8;[^\x00-\x1f]*(\x07|\x1b\\)$`)
)
