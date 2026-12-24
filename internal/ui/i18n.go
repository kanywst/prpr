package ui

import "strings"

// Lang selects the interface language.
type Lang string

// Supported languages. English is the default: prpr is published where most
// readers do not read Japanese, and the Japanese interface is opt-in.
const (
	LangEN Lang = "en"
	LangJA Lang = "ja"
)

// ParseLang resolves a --lang value. The bool reports whether the value was
// recognized; the Lang is English either way, so a caller that chooses to
// carry on has something usable.
//
// prpr itself does not carry on: main treats an unrecognized value as a fatal
// flag error, because silently running in a language the user did not ask for
// is worse than refusing to start.
func ParseLang(s string) (Lang, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "en", "en-us", "en_us", "english":
		return LangEN, true
	case "ja", "jp", "ja-jp", "ja_jp", "japanese", "日本語":
		return LangJA, true
	default:
		return LangEN, false
	}
}

// Strings is every piece of text the interface can show. Keeping it as one
// flat struct rather than a map means a missing translation is a compile
// error instead of an empty label at runtime.
type Strings struct {
	TabAll       string
	TabMine      string
	TabReview    string
	TabElsewhere string
	TabDraft     string
	TabBots      string
	TabIssues    string
	TabYourTurn  string

	Collecting string
	Failed     string
	Paused     string
	OpenCount  string // one %d
	Cached     string // one %s: how old the cached list is

	AgeNow   string
	AgeMin   string // one %d
	AgeHour  string // one %d
	AgeDay   string // one %d
	AgeWeek  string // one %d
	AgeMonth string // one %d
	AgeAgo   string // one %s

	FarewellMerged  string
	FarewellClosed  string
	FarewellDropped string

	EmptyAll        string
	EmptyMine       string
	EmptyReview     string
	EmptyElsewhere  string
	EmptyDraft      string
	EmptyBots       string
	EmptyIssues     string
	EmptyYourTurn   string
	EmptyFilter     string
	ErrorHint       string // one %s: the error
	TooSmall        string
	NothingSelected string
	Loading         string

	DetailState     string
	DetailAuthor    string
	DetailUpdated   string
	DetailCreated   string
	DetailBranch    string
	DetailDiff      string
	DetailComments  string
	DetailLabels    string
	DetailReviewers string
	DetailAssignees string
	DetailURL       string
	FilesSuffix     string // one %d

	CheckDraft string
	CheckPass  string
	CheckRun   string
	CheckFail  string
	CheckNone  string
	IssueWord  string

	ReviewApproved string
	ReviewChanges  string
	ReviewRequired string
	Conflicting    string

	OpenedInBrowser string
	BrowserFailed   string
	CopiedURL       string
	ClipboardFailed string
	IssueNoChecks   string

	WarnFailed string // one %s: the scopes that could not be searched
	WarnCapped string // %s: the scope, %d: how many it returned, %d: how many matched
	// WarnPartial takes one %s: the scopes that withheld some of their matches.
	WarnPartial string

	FilterPlaceholder string

	HelpUp          string
	HelpDown        string
	HelpTop         string
	HelpBottom      string
	HelpPageUp      string
	HelpPageDown    string
	HelpNextTab     string
	HelpPrevTab     string
	HelpOpen        string
	HelpChecks      string
	HelpDetail      string
	HelpDetailUp    string
	HelpDetailDown  string
	HelpCopy        string
	HelpRefresh     string
	HelpSort        string
	HelpFilter      string
	HelpClearFilter string
	HelpHelp        string
	HelpSuspend     string
	HelpQuit        string
	HelpAccept      string
	HelpCancel      string

	// SortOldest and SortRepo name the non-default list orders in the tab
	// row. The default, most recently updated first, has no label.
	SortOldest string
	SortRepo   string
}

// Catalog returns the strings for a language.
func Catalog(l Lang) Strings {
	if l == LangJA {
		return japanese
	}
	return english
}

var english = Strings{
	TabAll:       "all",
	TabMine:      "mine",
	TabReview:    "to review",
	TabElsewhere: "elsewhere",
	TabDraft:     "drafts",
	TabBots:      "bots",
	TabIssues:    "issues",
	TabYourTurn:  "your turn",

	Collecting: " collecting…",
	Failed:     "😿 failed",
	Paused:     "⏸ paused",
	OpenCount:  "prpr · %d open",
	Cached:     "📦 cached %s",

	AgeNow:   "just now",
	AgeMin:   "%dm",
	AgeHour:  "%dh",
	AgeDay:   "%dd",
	AgeWeek:  "%dw",
	AgeMonth: "%dmo",
	AgeAgo:   "%s ago",

	FarewellMerged:  "merged! nice one 🎊",
	FarewellClosed:  "closed",
	FarewellDropped: "left the list",

	EmptyAll:        "✨ no open pull requests — nice work ✨",
	EmptyMine:       "✨ nothing of yours is open ✨",
	EmptyReview:     "✨ your review queue is empty ✨",
	EmptyElsewhere:  "✨ nothing open outside your owners ✨",
	EmptyDraft:      "✨ no drafts ✨",
	EmptyBots:       "✨ no bot pull requests ✨",
	EmptyIssues:     "✨ no open issues ✨",
	EmptyYourTurn:   "✨ nothing is waiting on you ✨",
	EmptyFilter:     "🔍 nothing matched\n\nesc clears the filter",
	ErrorHint:       "😿 %s\n\nr to try again",
	TooSmall:        "🌸 a little too small…\ngive me some more room",
	NothingSelected: "nothing selected",
	Loading:         "fetching pull requests…",

	DetailState:     "state",
	DetailAuthor:    "author",
	DetailUpdated:   "updated",
	DetailCreated:   "created",
	DetailBranch:    "branch",
	DetailDiff:      "diff",
	DetailComments:  "comments",
	DetailLabels:    "labels",
	DetailReviewers: "reviewers",
	DetailAssignees: "assignees",
	DetailURL:       "url",
	FilesSuffix:     "(%d files)",

	CheckDraft: "draft",
	CheckPass:  "checks passing",
	CheckRun:   "checks running",
	CheckFail:  "checks failing",
	CheckNone:  "no checks",
	IssueWord:  "issue",

	ReviewApproved: "approved",
	ReviewChanges:  "changes requested",
	ReviewRequired: "review requested",
	Conflicting:    "conflicts with the base",

	OpenedInBrowser: "opened in the browser",
	BrowserFailed:   "the browser could not be opened",
	CopiedURL:       "URL copied",
	ClipboardFailed: "the clipboard was not available",
	IssueNoChecks:   "an issue has no checks",

	WarnFailed:  "⚠ skipped %s",
	WarnCapped:  "⚠ %s: %d of %d",
	WarnPartial: "⚠ some of %s hidden",

	FilterPlaceholder: "title / repo / author / #number / is:failing",

	HelpUp:          "up",
	HelpDown:        "down",
	HelpTop:         "top",
	HelpBottom:      "bottom",
	HelpPageUp:      "page up",
	HelpPageDown:    "page down",
	HelpNextTab:     "next tab",
	HelpPrevTab:     "previous tab",
	HelpOpen:        "open in browser",
	HelpChecks:      "open checks",
	HelpDetail:      "detail",
	HelpDetailUp:    "detail up",
	HelpDetailDown:  "detail down",
	HelpCopy:        "copy URL",
	HelpRefresh:     "refresh",
	HelpSort:        "sort",
	HelpFilter:      "filter",
	HelpClearFilter: "clear filter",
	HelpHelp:        "help",
	HelpSuspend:     "suspend",
	HelpQuit:        "quit",
	HelpAccept:      "apply",
	HelpCancel:      "cancel",
	SortOldest:      "oldest first",
	SortRepo:        "by repository",
}

var japanese = Strings{
	TabAll:       "すべて",
	TabMine:      "自分の",
	TabReview:    "レビュー待ち",
	TabElsewhere: "外部",
	TabDraft:     "下書き",
	TabBots:      "bot",
	TabIssues:    "issue",
	TabYourTurn:  "自分の番",

	Collecting: " あつめてる…",
	Failed:     "😿 しっぱい",
	Paused:     "⏸ 休憩中",
	OpenCount:  "prpr · オープン %d 件",
	Cached:     "📦 キャッシュ %s",

	AgeNow:   "いま",
	AgeMin:   "%d分",
	AgeHour:  "%d時間",
	AgeDay:   "%d日",
	AgeWeek:  "%d週間",
	AgeMonth: "%dヶ月",
	AgeAgo:   "%s前",

	FarewellMerged:  "マージされたよ〜 おめでとう!",
	FarewellClosed:  "クローズされたよ",
	FarewellDropped: "一覧から外れたよ",

	EmptyAll:        "✨ PR ないよ〜 おつかれさま ✨",
	EmptyMine:       "✨ 自分の PR はないよ〜 ✨",
	EmptyReview:     "✨ レビュー待ちゼロ! えらい ✨",
	EmptyElsewhere:  "✨ 外部の PR はないよ ✨",
	EmptyDraft:      "✨ 下書きはないよ ✨",
	EmptyBots:       "✨ bot の PR はないよ ✨",
	EmptyIssues:     "✨ issue はないよ ✨",
	EmptyYourTurn:   "✨ 自分待ちのものはないよ! えらい ✨",
	EmptyFilter:     "🔍 みつからなかった\n\nesc で絞り込み解除",
	ErrorHint:       "😿 %s\n\nr でもう一回",
	TooSmall:        "🌸 ちいさすぎるかも…\nもうすこし広げてね",
	NothingSelected: "えらばれてないよ",
	Loading:         "PR あつめてるよ…",

	DetailState:     "状態",
	DetailAuthor:    "作者",
	DetailUpdated:   "更新",
	DetailCreated:   "作成",
	DetailBranch:    "ブランチ",
	DetailDiff:      "差分",
	DetailComments:  "コメント",
	DetailLabels:    "ラベル",
	DetailReviewers: "レビュー依頼",
	DetailAssignees: "担当",
	DetailURL:       "URL",
	FilesSuffix:     "(%d ファイル)",

	CheckDraft: "下書き",
	CheckPass:  "CI 通過",
	CheckRun:   "CI 実行中",
	CheckFail:  "CI 失敗",
	CheckNone:  "CI なし",
	IssueWord:  "イシュー",

	ReviewApproved: "承認済み",
	ReviewChanges:  "変更依頼",
	ReviewRequired: "レビュー待ち",
	Conflicting:    "コンフリクトあり",

	OpenedInBrowser: "ブラウザで開いたよ",
	BrowserFailed:   "ブラウザを開けなかった",
	CopiedURL:       "URL コピーしたよ",
	ClipboardFailed: "クリップボードが使えなかった",
	IssueNoChecks:   "イシューに CI は無いよ",

	WarnFailed:  "⚠ %s は取得失敗",
	WarnCapped:  "⚠ %s は %d/%d 件のみ",
	WarnPartial: "⚠ %s は一部見えない",

	FilterPlaceholder: "タイトル / リポ / 作者 / #番号 / is:failing",

	HelpUp:          "上へ",
	HelpDown:        "下へ",
	HelpTop:         "先頭",
	HelpBottom:      "末尾",
	HelpPageUp:      "前ページ",
	HelpPageDown:    "次ページ",
	HelpNextTab:     "次のタブ",
	HelpPrevTab:     "前のタブ",
	HelpOpen:        "ブラウザで開く",
	HelpChecks:      "CI を開く",
	HelpDetail:      "詳細",
	HelpDetailUp:    "詳細を上へ",
	HelpDetailDown:  "詳細を下へ",
	HelpCopy:        "URL コピー",
	HelpRefresh:     "更新",
	HelpSort:        "並び順",
	HelpFilter:      "絞り込み",
	HelpClearFilter: "絞り込み解除",
	HelpHelp:        "ヘルプ",
	HelpSuspend:     "一時停止",
	HelpQuit:        "バイバイ",
	HelpAccept:      "確定",
	HelpCancel:      "やめる",
	SortOldest:      "古い順",
	SortRepo:        "リポジトリ順",
}
