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
			text := truncate(strings.Join(strings.Fields(c.Body), " "), 3*width)
			fmt.Fprintf(&b, "\n%s %s\n%s\n", t.RepoTag.Render(c.Author),
				t.Empty.Render(m.ago(c.At)), t.DetailBody.Render(lipgloss.Wrap(text, width, "")))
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

// htmlComment matches the instructions pull request templates leave behind.
var htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

// maxBody bounds how much of a body is rendered. Generated changelogs run to
// tens of thousands of lines, and laying one out would stall the interface.
const maxBody = 20_000

// markdown renders a body for the detail pane. Anything the renderer refuses
// is shown as it was written.
func (m Model) markdown(body string, width int) string {
	body = strings.TrimSpace(htmlComment.ReplaceAllString(body, ""))
	if body == "" {
		return ""
	}
	if runes := []rune(body); len(runes) > maxBody {
		body = string(runes[:maxBody]) + "\n\n…"
	}
	style := styles.LightStyleConfig
	if m.theme.Dark {
		style = styles.DarkStyleConfig
	}
	var none uint
	style.Document.Margin = &none
	style.Document.BlockPrefix, style.Document.BlockSuffix = "", ""
	r, err := glamour.NewTermRenderer(glamour.WithStyles(style), glamour.WithWordWrap(width))
	if err == nil {
		var out string
		if out, err = r.Render(body); err == nil {
			return strings.Trim(out, "\n")
		}
	}
	return m.theme.DetailBody.Render(lipgloss.Wrap(body, width, ""))
}
