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

	DetailBranch    string
	DetailDiff      string
	DetailLabels    string
	DetailReviewers string
	DetailAssignees string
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

	TabDone            string
	EmptyDone          string
	NextReview         string
	NextReReview       string
	NextAssigned       string
	NextFixChecks      string
	NextRebase         string
	NextAddress        string
	NextThreads        string
	NextMerge          string
	NextLanding        string
	NextChecks         string
	NextReviewers      string
	NextStacked        string
	NextMaintainer     string
	NextAuthor         string
	NextDraft          string
	DoneMerged         string
	DoneClosed         string
	TurnReview         string
	TurnFix            string
	TurnMerge          string
	TurnNone           string
	TurnTitle          string
	DetailStack        string
	DetailThreads      string
	DetailCloses       string
	DetailFailing      string
	DetailRecent       string
	DetailBlocked      string
	DetailBehind       string
	DetailLoading      string
	DetailUnavailable  string
	Hidden             string
	Unhidden           string
	HiddenCount        string
	CopiedBranch       string
	ClipboardSent      string
	IssueNoBranch      string
	StateNotSaved      string
	WarnQuota          string
	NotifyMany         string
	HelpCopyBranch     string
	HelpHide           string
	HelpShowHidden     string
	HelpDensity        string
	HelpComplete       string
	HelpTitle          string
	LegendTitle        string
	LegendFilters      string
	LegendNew          string
	LegendChanged      string
	LegendHidden       string
	SortNext           string
	SortUpdated        string
	AgeSec             string // one %d
	HelpGoToTab        string
	NextBlocked        string
	HelpPin            string
	HelpSelect         string
	HelpHandOff        string
	HelpCopyPrompt     string
	IssueNoSelect      string
	NothingToHandOff   string
	CopiedPrompt       string
	AgentFailed        string
	SelectedCount      string
	LegendSelected     string
	Pinned             string
	Unpinned           string
	LegendPinned       string
	DetailQueue        string
	QueuePosition      string
	LanePinned         string
	LaneReview         string
	LaneFix            string
	LaneMerge          string
	LaneWaiting        string
	LaneDraft          string
	StateConflict      string
	CommentCount       string
	CommentOne         string
	DetailByline       string
	HelpNextGroup      string
	HelpPrevGroup      string
	HelpUndo           string
	HelpPalette        string
	HelpFold           string
	NothingToUndo      string
	PalettePlaceholder string
	PaletteTab         string
	PaletteSort        string
	PaletteEmpty       string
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

	DetailBranch:    "branch",
	DetailDiff:      "diff",
	DetailLabels:    "labels",
	DetailReviewers: "reviewers",
	DetailAssignees: "assignees",
	FilesSuffix:     "%d files",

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
	IssueNoChecks:   "an issue has no checks",

	WarnFailed:  "⚠ skipped %s",
	WarnCapped:  "⚠ %s: %d of %d",
	WarnPartial: "⚠ some of %s hidden",

	FilterPlaceholder: "title, repo, author, #number, is:ready, -is:draft",

	HelpUp:             "up",
	HelpDown:           "down",
	HelpTop:            "top",
	HelpBottom:         "bottom",
	HelpPageUp:         "page up",
	HelpPageDown:       "page down",
	HelpNextTab:        "next tab",
	HelpPrevTab:        "previous tab",
	HelpOpen:           "open",
	HelpChecks:         "checks",
	HelpDetail:         "detail",
	HelpDetailUp:       "detail up",
	HelpDetailDown:     "detail down",
	HelpCopy:           "copy URL",
	HelpRefresh:        "refresh",
	HelpSort:           "sort",
	HelpFilter:         "filter",
	HelpClearFilter:    "clear filter",
	HelpHelp:           "help",
	HelpSuspend:        "suspend",
	HelpQuit:           "quit",
	HelpAccept:         "apply",
	HelpCancel:         "cancel",
	SortOldest:         "oldest",
	SortRepo:           "repository",
	TabDone:            "done",
	EmptyDone:          "nothing has landed while prpr was watching, yet",
	NextReview:         "review",
	NextReReview:       "re-review",
	NextAssigned:       "assigned",
	NextFixChecks:      "fix checks",
	NextRebase:         "rebase",
	NextAddress:        "address",
	NextThreads:        "threads",
	NextMerge:          "merge",
	NextLanding:        "landing",
	NextChecks:         "checks…",
	NextReviewers:      "in review",
	NextStacked:        "stacked",
	NextMaintainer:     "ready",
	NextAuthor:         "author",
	NextDraft:          "draft",
	DoneMerged:         "merged",
	DoneClosed:         "closed",
	TurnReview:         "%d to review",
	TurnFix:            "%d to fix",
	TurnMerge:          "%d to merge",
	TurnNone:           "nothing waits on you",
	TurnTitle:          "prpr · %d for you · %d open",
	DetailStack:        "on top of",
	DetailThreads:      "threads",
	DetailCloses:       "closes",
	DetailFailing:      "failing",
	DetailRecent:       "recent comments",
	DetailBlocked:      "a repository rule still blocks the merge",
	DetailBehind:       "behind its base",
	DetailLoading:      "loading…",
	DetailUnavailable:  "the rest could not be loaded",
	Hidden:             "hidden until it is updated · u brings it back",
	Unhidden:           "back on the list",
	HiddenCount:        "%d hidden",
	CopiedBranch:       "branch name copied",
	ClipboardSent:      "sent to the terminal’s clipboard",
	IssueNoBranch:      "an issue has no branch",
	StateNotSaved:      "could not save the hidden list",
	WarnQuota:          "⚠ API quota low until %s",
	NotifyMany:         "%d pull requests need you",
	HelpCopyBranch:     "copy branch",
	HelpHide:           "hide",
	HelpShowHidden:     "show hidden",
	HelpDensity:        "row density",
	HelpComplete:       "complete",
	HelpTitle:          "keys",
	LegendTitle:        "icons",
	LegendFilters:      "filters",
	LegendNew:          "new",
	LegendChanged:      "changed",
	LegendHidden:       "hidden",
	SortNext:           "next move",
	SortUpdated:        "recently updated",
	AgeSec:             "%ds",
	HelpGoToTab:        "go to tab",
	NextBlocked:        "blocked",
	HelpPin:            "pin to the top",
	HelpSelect:         "select for the agent",
	HelpHandOff:        "hand to agent",
	HelpCopyPrompt:     "copy agent prompt",
	IssueNoSelect:      "an issue cannot be selected",
	NothingToHandOff:   "no dependency updates here · m selects any pull request",
	CopiedPrompt:       "agent prompt copied (pull requests: %d)",
	AgentFailed:        "%s could not be started · A copies the prompt",
	SelectedCount:      "%d selected",
	LegendSelected:     "selected",
	Pinned:             "pinned to the top",
	Unpinned:           "unpinned",
	LegendPinned:       "pinned",
	DetailQueue:        "queue",
	QueuePosition:      "number %d",
	LanePinned:         "Pinned",
	LaneReview:         "Review",
	LaneFix:            "Fix",
	LaneMerge:          "Ready to merge",
	LaneWaiting:        "Waiting on others",
	LaneDraft:          "Drafts",
	StateConflict:      "conflict",
	CommentCount:       "%d comments",
	CommentOne:         "1 comment",
	DetailByline:       "%s · opened %s · updated %s",
	HelpNextGroup:      "next section",
	HelpPrevGroup:      "previous section",
	HelpUndo:           "undo hide",
	HelpPalette:        "commands",
	HelpFold:           "fold section, or unfold all",
	NothingToUndo:      "nothing to undo",
	PalettePlaceholder: "run a command, or jump to a pull request",
	PaletteTab:         "go to %s",
	PaletteSort:        "sort by %s",
	PaletteEmpty:       "nothing matched",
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

	DetailBranch:    "ブランチ",
	DetailDiff:      "差分",
	DetailLabels:    "ラベル",
	DetailReviewers: "レビュー依頼",
	DetailAssignees: "担当",
	FilesSuffix:     "%d ファイル",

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
	IssueNoChecks:   "イシューに CI は無いよ",

	WarnFailed:  "⚠ %s は取得失敗",
	WarnCapped:  "⚠ %s は %d/%d 件のみ",
	WarnPartial: "⚠ %s は一部見えない",

	FilterPlaceholder: "タイトル, リポ, 作者, #番号, is:ready, -is:draft",

	HelpUp:             "上へ",
	HelpDown:           "下へ",
	HelpTop:            "先頭",
	HelpBottom:         "末尾",
	HelpPageUp:         "前ページ",
	HelpPageDown:       "次ページ",
	HelpNextTab:        "次のタブ",
	HelpPrevTab:        "前のタブ",
	HelpOpen:           "開く",
	HelpChecks:         "CI",
	HelpDetail:         "詳細",
	HelpDetailUp:       "詳細を上へ",
	HelpDetailDown:     "詳細を下へ",
	HelpCopy:           "URL コピー",
	HelpRefresh:        "更新",
	HelpSort:           "並び順",
	HelpFilter:         "絞り込み",
	HelpClearFilter:    "絞り込み解除",
	HelpHelp:           "ヘルプ",
	HelpSuspend:        "一時停止",
	HelpQuit:           "バイバイ",
	HelpAccept:         "確定",
	HelpCancel:         "やめる",
	SortOldest:         "古い順",
	SortRepo:           "リポジトリ順",
	TabDone:            "完了",
	EmptyDone:          "prpr が見てる間に終わった PR はまだないよ",
	NextReview:         "レビュー",
	NextReReview:       "再レビュー",
	NextAssigned:       "担当",
	NextFixChecks:      "CI 修正",
	NextRebase:         "競合解消",
	NextAddress:        "指摘対応",
	NextThreads:        "未解決",
	NextMerge:          "マージ",
	NextLanding:        "自動待ち",
	NextChecks:         "CI 待ち",
	NextReviewers:      "審査中",
	NextStacked:        "親待ち",
	NextMaintainer:     "準備完了",
	NextAuthor:         "作者待ち",
	NextDraft:          "下書き",
	DoneMerged:         "マージ済",
	DoneClosed:         "クローズ",
	TurnReview:         "レビュー %d",
	TurnFix:            "要対応 %d",
	TurnMerge:          "マージ可 %d",
	TurnNone:           "自分待ちなし",
	TurnTitle:          "prpr · 自分待ち %d · オープン %d",
	DetailStack:        "親 PR",
	DetailThreads:      "未解決",
	DetailCloses:       "閉じる issue",
	DetailFailing:      "失敗した CI",
	DetailRecent:       "最近のコメント",
	DetailBlocked:      "リポジトリのルールでまだマージできない",
	DetailBehind:       "ベースより遅れてる",
	DetailLoading:      "よみこみ中…",
	DetailUnavailable:  "残りは取得できなかった",
	Hidden:             "更新があるまで隠したよ · u で戻す",
	Unhidden:           "一覧に戻したよ",
	HiddenCount:        "非表示 %d",
	CopiedBranch:       "ブランチ名コピーしたよ",
	ClipboardSent:      "端末のクリップボードに送ったよ",
	IssueNoBranch:      "イシューにブランチは無いよ",
	StateNotSaved:      "非表示リストを保存できなかった",
	WarnQuota:          "⚠ API 残量わずか (%s まで)",
	NotifyMany:         "%d 件が自分待ち",
	HelpCopyBranch:     "ブランチ名コピー",
	HelpHide:           "隠す",
	HelpShowHidden:     "非表示を見る",
	HelpDensity:        "行の詰め方",
	HelpComplete:       "補完",
	HelpTitle:          "キー",
	LegendTitle:        "アイコン",
	LegendFilters:      "絞り込み",
	LegendNew:          "新着",
	LegendChanged:      "変化あり",
	LegendHidden:       "非表示",
	SortNext:           "次の一手順",
	SortUpdated:        "更新順",
	AgeSec:             "%d秒",
	HelpGoToTab:        "タブへ移動",
	NextBlocked:        "ルール待ち",
	HelpPin:            "上に固定",
	HelpSelect:         "エージェント用に選択",
	HelpHandOff:        "エージェントに渡す",
	HelpCopyPrompt:     "依頼文をコピー",
	IssueNoSelect:      "イシューは選べないよ",
	NothingToHandOff:   "依存更新の PR が無いよ · m で選べる",
	CopiedPrompt:       "依頼文をコピーしたよ (PR %d 件)",
	AgentFailed:        "%s を起動できなかった · A で依頼文をコピー",
	SelectedCount:      "選択 %d",
	LegendSelected:     "選択中",
	Pinned:             "上に固定したよ",
	Unpinned:           "固定を外したよ",
	LegendPinned:       "固定",
	DetailQueue:        "キュー",
	QueuePosition:      "%d 番目",
	LanePinned:         "固定",
	LaneReview:         "レビューする",
	LaneFix:            "なおす",
	LaneMerge:          "マージできる",
	LaneWaiting:        "相手待ち",
	LaneDraft:          "下書き",
	StateConflict:      "競合",
	CommentCount:       "会話 %d",
	CommentOne:         "会話 1",
	DetailByline:       "%s · 作成 %s · 更新 %s",
	HelpNextGroup:      "次のまとまり",
	HelpPrevGroup:      "前のまとまり",
	HelpUndo:           "隠したのを戻す",
	HelpPalette:        "コマンド",
	HelpFold:           "たたむ / 全部ひらく",
	NothingToUndo:      "戻すものはないよ",
	PalettePlaceholder: "コマンド、または PR へジャンプ",
	PaletteTab:         "%sへ移動",
	PaletteSort:        "並び順: %s",
	PaletteEmpty:       "みつからなかった",
}
