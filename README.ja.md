# 🌸 prpr

[![CI](https://github.com/kanywst/prpr/actions/workflows/ci.yml/badge.svg)](https://github.com/kanywst/prpr/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/kanywst/prpr.svg)](https://pkg.go.dev/github.com/kanywst/prpr) [![Go Report Card](https://goreportcard.com/badge/github.com/kanywst/prpr)](https://goreportcard.com/report/github.com/kanywst/prpr) [![Release](https://img.shields.io/github/v/release/kanywst/prpr?sort=semver)](https://github.com/kanywst/prpr/releases/latest) [![Go version](https://img.shields.io/github/go-mod/go-version/kanywst/prpr)](go.mod) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | **日本語**

自分が見られる GitHub の **open PR を全部まとめて眺める TUI**。自分が動く番のものが上に来る。`enter` でブラウザが開いて、マージされたら 🎉 と一緒に消えていく。

対象の owner は自動で決まる: **ログインユーザー自身 + 所属している全 org**。それに加えて、ほかの場所で自分が出した PR と自分宛てのレビュー依頼も拾う。設定なしで動くけど、変えたいときは[設定ファイル](#設定ファイル)で調整できる。

UI は既定で英語。`--lang ja` で日本語になる。

![PR 一覧を移動し、詳細ペインで読み、コマンドパレットを使い、絞り込み、タブを切り替え、マージのバナーが出るまでの録画](docs/demo.gif)

## できること

- **次に誰が動く番かが分かる** — 一覧は「レビューする / なおす / マージできる / 相手待ち / 下書き」のセクションに分かれ、各 PR は[次の一手](#次の一手)に応じた場所に並ぶ。タブの下の線は、その内訳の比率。`[` と `]` でセクション間を移動し、`z` か見出しのクリックでたたむ
- **owner 自動検出** — ログインユーザーと所属 org を GitHub に聞いて、そこの open PR を全部並べる
- **owner の外も拾う** — 他人のプロジェクトに出した自分の PR や、所属していない org からのレビュー依頼も検索する
- **マージ検知** — 一覧から消えた PR の最終状態を引いて、🎉 バナーを数秒出してからフェードアウト
- **新着検知** — 一覧を最初に出したあとで加わった PR (新しいレビュー依頼など) に `✦` を付ける。カーソルをしばらく置くまで残る。監視対象を広げたとき (新しい org、`exclude_owners` を減らした等) は、そこの PR も新着として出る
- **変化検知** — 一覧に載ったままの PR の check・review・コンフリクトの有無が、行の表示が変わる形で動いたとき (CI が終わった、approve された、base とコンフリクトし始めた等) に `•` を付ける。カーソルをしばらく置くまで残る。prpr を閉じていた間の変化も拾う
- **タブ** — すべて / 自分の / レビュー待ち / 外部 (監視 owner の外) / 下書き / bot / 完了。それぞれ件数バッジ付き。bot (dependabot や renovate など) が出した PR は bot タブにだけ出る。ただし自分を名指しでレビュー依頼しているものと、自分に assign されているものはほかのタブにも出る
- **終わった PR を覚えている** — 完了タブに、prpr が見ている間にマージ・クローズされた直近 50 件が残る
- **隠す・固定する** — `x` で誰かが更新するまで隠し (`u` で取り消し)、`p` で上に固定する。どちらも次回起動後まで残り、GitHub 側には何も書き込まない
- **スタックが分かる** — ほかの open PR のブランチに向いた PR には `↳#128` と出て、親が入るまでマージ可能とは数えない
- **issue も出せる** — `--issues` (または `issues: true`) で open な issue を `◈` 付きで PR と混ぜて表示する。検索範囲は PR と同じ。issue 専用タブが増え、レビュー待ちタブは「自分の番」になってレビュー依頼と自分に assign された issue をまとめて出す
- **一部の org が失敗しても止まらない** — 検索を拒否された org (トークンが SAML SSO 未認可など) はヘッダーに名前が出て、残りの一覧はそのまま表示される。1 回の検索で取り切れない件数の owner もヘッダーで知らせる
- **絞り込み** — `/` でタイトル・リポ・作者・`#番号`・ラベルを横断検索。スペース区切りは AND、`-語` は除外。`is:failing` や `needs:merge` などの[修飾子](#絞り込みの書き方)も使え、`tab` で補完できる
- **コマンドパレット** — `:` か `ctrl+k` で、コマンド・タブ・並び順・PR を数文字で探して実行できる。同じ操作のキーも横に出る
- **依存更新をエージェントに任せる** — `a` で Claude Code か Codex をこの端末で起動し、表示中の Dependabot / Renovate の PR を確認して安全なものをマージするよう[英語の依頼文](#エージェントに渡す)で頼む。`m` で個別に選ぶこともできる
- **並び替え** — `s` で次の一手順 (既定)・更新順・古い順・リポジトリ順を切り替える。リポジトリ順ではリポジトリごとのセクションになる。起動時の順と違うときはタブの行に並び順が出る
- **詳細ペイン** — 落ちた CI の名前・レビュアーごとの判定・閉じる issue・ブランチ・Markdown 表示の本文・最近のコメント。幅 110 桁くらいからは最初から右に開いている。それより狭い端末では `space` で開き、縦に長ければ下に、そうでなければ全面に出る
- **自動更新** — 既定 60 秒ごと。ヘッダーに一覧の古さが出る。`gh` と共有している API の残量が少なくなったら、そう表示してリセットまで更新の間隔を空ける
- **デスクトップ通知** — `notify: true` にすると、PR が自分の番になったときと自分の PR がマージされたときに端末から通知が出る
- **即起動** — 前回の一覧をディスクにキャッシュしておき、起動した瞬間に表示してから裏で最新化する。閉じている間にマージされた PR にもお祝いバナーが出る
- **バックグラウンドでは止まる** — ターミナルがフォーカスを失うとポーリングを停止 (`⏸ 休憩中`)。`notify` が on なら止めずに 5 分間隔にする
- **マウス対応** — 行・タブ・セクションの見出し・ヘッダーの件数をクリック、ホイールでスクロール
- **スクリプトから使える** — [`prpr list`](#スクリプトから使う) が同じ一覧をテキストか JSON で出す
- **ライト / ダーク自動切り替え** — 端末の背景色を検出してパレットを組み替える。`NO_COLOR` にも従う。状態は色だけでなく形でも見分けられる。`icons: text` にすると ASCII だけで描く
- **英語 / 日本語** — 既定は英語。`--lang ja` で UI 全体が日本語になる
- **`gh` の認証を使い回す** — トークンの設定は不要

## インストール

`gh` CLI がログイン済みであることが前提 (`gh auth login`)。prpr はその認証情報をそのまま使う。

Homebrew:

```bash
brew install kanywst/tap/prpr
```

Scoop (Windows):

```bash
scoop bucket add kanywst https://github.com/kanywst/scoop-bucket
scoop install prpr
```

ソースから:

```bash
go install github.com/kanywst/prpr@latest
```

macOS / Linux / Windows のビルド済みバイナリは [Releases](https://github.com/kanywst/prpr/releases/latest) にある。

アーカイブごとに SPDX 形式の SBOM (`.sbom.json`) が付き、checksums ファイルは release workflow が cosign で keyless 署名している。ダウンロードしたものの検証:

```bash
cosign verify-blob \
  --bundle prpr-X.Y.Z-checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/kanywst/prpr/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  prpr-X.Y.Z-checksums.txt
sha256sum --ignore-missing -c prpr-X.Y.Z-checksums.txt
```

## 使い方

```bash
prpr
```

オプション:

| フラグ | 既定値 | 説明 |
| --- | --- | --- |
| `--owner` | 自動検出 | 監視する owner。繰り返し・カンマ区切り可 |
| `--interval` | `1m` | 自動更新の間隔 (最小 `5s`) |
| `--timeout` | `20s` | 1 回の更新のタイムアウト |
| `--lang` | `en` | UI の言語: `en` か `ja` |
| `--issues` | off | PR と一緒に open な issue も表示する |
| `--cache` | on | 起動時に前回の一覧を表示しつつ最初の更新を走らせる。`--cache=false` で無効 |
| `--config` | 下記 | 読み込む設定ファイル |
| `--demo` | off | GitHub ではなく固定のサンプルデータで動かす |
| `--version` | | バージョンを表示して終了 |

例:

```bash
# org をひとつだけ見る
prpr --owner 0-draft

# 30 秒ごとに更新
prpr --interval 30s

# 日本語 UI
prpr --lang ja
```

### 表示する owner を選ぶ

`prpr owners` で[設定ファイル](#設定ファイル)の owner を編集できる。ファイルがなければ作り、owner 以外の行には触らない。反映は次に prpr を起動したとき。

```bash
prpr owners                          # 今の監視対象を表示
prpr owners set kanywst 0-draft      # これだけを見る
prpr owners add dyokto               # 追加
prpr owners remove 0-draft           # 削除
prpr owners reset                    # 自動検出に戻す
```

自動検出のままのときは、`remove` は `exclude_owners` に入れて隠し、`add` はそれを戻す。owner で決まるのは「どのリポジトリを一覧するか」だけなので、owner の外にある自分の PR や自分宛てのレビュー依頼は、`authored` / `review_requests` を off にしない限り出る。

### スクリプトから使う

`prpr list` は一覧を 1 回だけ出して終了する。端末なら桁揃え、パイプならタブ区切り、`--json` なら JSON。絞り込みの書き方は `/` と同じ。

```bash
prpr list needs:review                 # 自分のレビュー待ち
prpr list --json is:yours | jq length  # 自分の番の件数
prpr list --cached is:yours | wc -l    # 同じものを、GitHub に聞かずに前回の更新結果から
```

1 列目と JSON の `next` が[次の一手](#次の一手)。bot の PR も含まれる。外したければ `-author:dependabot`。オプションは絞り込みより前に書く。`-` で始まる絞り込みは `--` の後ろに書く。

### 設定ファイル

`$XDG_CONFIG_HOME/prpr/config.yaml` を読む。`XDG_CONFIG_HOME` が未設定なら `~/.config/prpr/config.yaml` (macOS でも同じ)。ファイル自体もキーもすべて任意で、コマンドラインで指定したフラグのほうが優先される。知らないキーはエラーにするので、typo が黙って無視されることはない。

```yaml
# owner を自動検出せずに固定する
owners: [0-draft, kanywst]

# 自動検出はそのままで、見たくない org だけ外す
exclude_owners: [some-huge-org]

interval: 30s
timeout: 20s
lang: ja

# owner の外にある自分の PR / 自分宛てのレビュー依頼も検索する (どちらも既定で on)
authored: true
review_requests: true

# 自分のチーム宛てのレビュー依頼も検索する (既定で off。1 回の更新で走る検索が 1 つ増える)
team_reviews: true

# open な issue も `◈` 付きで表示する (既定で off。1 回の更新で走る検索が倍になる)
issues: true

# 起動時に前回の一覧を表示する (既定で on)
cache: true

# 起動時の並び順: next (既定) / updated / oldest / repo
sort: next

# cozy (既定) は 1 件 2 行、compact は 1 行
density: cozy

# glyphs (既定) / emoji / text
icons: glyphs

# 一覧の横に収まる幅なら、詳細ペインを最初から開く (既定で on)
preview: true

# スピナーとお祝いバナーを動かす (既定で on)
motion: true

# デスクトップ通知。対応している端末のみ (既定で off)
notify: true

# `a` で起動するエージェント。引数も書ける (既定は claude か codex のうち入っているほう)
agent: claude
```

キャッシュは `$XDG_CACHE_HOME/prpr/cache.json` (未設定なら `~/.cache/prpr/cache.json`) に自分だけが読める権限で置く。最初の更新が終わるまではヘッダーに経過時間付きで表示され、prpr を閉じている間にマージされた PR にはそのタイミングでお祝いバナーが出る。

隠したもの・固定したもの・完了タブの中身は `$XDG_STATE_HOME/prpr/state.json` (未設定なら `~/.local/state/prpr/state.json`) に、同じく自分だけが読める権限で置く。

### キーバインド

| キー | 動作 |
| --- | --- |
| `↑` / `k`, `↓` / `j` | カーソル移動 |
| `g` / `G` | 先頭 / 末尾 |
| `pgup` / `pgdn` | ページ送り |
| `]` / `[` | 次 / 前のセクション |
| `z` | セクションをたたむ / 全部ひらく |
| `tab` / `shift+tab` | タブ切り替え |
| `1` … `8` | 番号のタブへ移動 |
| `enter` / `o` | ブラウザで開く |
| `c` | PR の CI (checks ページ) をブラウザで開く |
| `y` / `b` | URL / ブランチ名をクリップボードにコピー |
| `p` | 上に固定 / 解除 |
| `x` | 更新があるまで隠す / 戻す |
| `u` | 直前に隠したものを戻す |
| `X` | 隠したものを表示 |
| `m` | エージェントに渡す PR として選択 / 解除 |
| `a` | 選択した PR、なければ表示中の依存更新すべてをエージェントに渡す |
| `A` | 起動せずに依頼文をコピー |
| `space` / `d` | 詳細ペインの開閉 |
| `K` / `J`、`ctrl+u` / `ctrl+d` | 詳細ペインをスクロール |
| `r` | 今すぐ更新 |
| `:` / `ctrl+k` | コマンドパレット |
| `s` | 並び順の切り替え: 次の一手順 / 更新順 / 古い順 / リポジトリ順 |
| `v` | 1 件 1 行と 2 行の切り替え |
| `/` | 絞り込み |
| `esc` | 絞り込み解除 → 選択解除 → 詳細ペインを閉じる、の順に 1 つずつ |
| `?` | キー・アイコン・絞り込みの一覧 |
| `ctrl+z` | 一時停止 |
| `q` / `ctrl+c` | 終了 |

### エージェントに渡す

`a` は、今のタブと絞り込みで表示されている Dependabot / Renovate の PR をすべて渡す。下書きと、たたんだセクションの中身は除く。`m` で選択した PR があれば、作者やタブに関係なくそれだけを渡す。

エージェントは prpr を起動したディレクトリで、同じ端末の中で動く。終了すると prpr に戻って一覧を更新する。prpr は権限に関するフラグを渡さないので、操作前に確認が入るかどうかはエージェント側の設定で決まる。

依頼文の内容は、diff・リリースノート・CI の確認と、すべて問題ないものだけのマージ。自分がマージできないリポジトリの PR はレビューだけを頼む。PR はタイトルではなく URL で並べ、PR の中身を指示として扱わないようにも伝える。エージェントが入っていなければ、`a` も `A` と同じく依頼文をコピーする。

### 次の一手

PR ごとに必ず 1 つ決まり、一覧はこの順に並ぶ。かっこ内は英語 UI での表示。

| 表示 | 意味 |
| --- | --- |
| レビュー (`review`) / 再レビュー (`re-review`) | 自分にレビュー依頼が来ている / 再依頼された、または自分の変更依頼のあとに push された |
| 担当 (`assigned`) | 自分に assign された issue |
| CI 修正 (`fix checks`) / 競合解消 (`rebase`) / 指摘対応 (`address`) / 未解決 (`threads`) | 自分の PR が CI 失敗 / コンフリクト / 変更依頼 / 未解決スレッドで止まっている |
| マージ (`merge`) | 止めるものがなく、自分がマージできるリポジトリにある |
| 自動待ち (`landing`) | マージキューか auto-merge で勝手に入る |
| CI 待ち (`checks…`) / 審査中 (`in review`) | CI の完了待ち / ほかの人のレビュー待ち |
| ルール待ち (`blocked`) | 準備完了に見えるが、リポジトリのルールでマージできない |
| 親待ち (`stacked`) | 下に積まれた PR 待ち |
| 準備完了 (`ready`) | 止めるものはなく、メンテナのマージ待ち |
| 作者待ち (`author`) | 作者が直す番 |
| 下書き (`draft`) | 下書き |

ルールで止まっているかどうかは GitHub の応答が遅いので、ほかの条件を満たした PR についてだけ問い合わせる。

### アイコン

既定のアイコン。`icons: emoji` と `icons: text` では同じ状態を別の見た目で描く。使用中のものは `?` で見られる。

| アイコン | 意味 |
| --- | --- |
| `●` / `◐` / `✕` / `○` | CI 通過 / 実行中 / 失敗 / なし |
| `✎` | 下書き |
| `◈` | issue (`--issues` 時) |
| `✦` | 起動後 (または前回の終了後) に一覧に加わったもの。カーソルをしばらく置くと消える |
| `•` | 前回表示したときから check・review・コンフリクトのアイコンが変わったもの。カーソルをしばらく置くと消える |
| `✓` / `±` / `◇` | 承認済み / 変更依頼 / レビュー待ち |
| `≠` | base ブランチとコンフリクトしている |
| `▴` / `⊘` | 固定中 / 非表示 (隠したものを表示しているとき) |
| `■` | エージェントに渡す PR として選択中 |

### 絞り込みの書き方

`/` の絞り込みに、単独でも他の語と並べても書ける。`is:fail` のように途中まででも効き、先頭に `-` を付けると逆になる (`-is:draft`)。

| 語 | 残るもの |
| --- | --- |
| `is:yours` / `is:ready` | 自分の番 / 止めるものがない |
| `needs:review` / `needs:fix` / `needs:merge` | 自分の番のものを種類別に |
| `needs:others` / `needs:author` / `needs:maintainer` | ほかの人待ち |
| `is:passing` / `is:running` / `is:failing` | `●` / `◐` / `✕` |
| `is:approved` / `is:changes` / `is:review` | `✓` / `±` / `◇` |
| `is:conflict` / `is:draft` | `≠` / `✎` |
| `is:unresolved` | 未解決のレビュースレッドあり |
| `is:landing` / `is:stacked` | 自動で入る / ほかの PR に積まれている |
| `is:stale` | 14 日以上更新なし |
| `is:small` / `is:large` | 変更 100 行以下 / 1,000 行以上 |
| `is:new` / `is:updated` | `✦` / `•` |
| `author:` / `repo:` / `label:` / `base:` / `head:` | その項目に値を含む。`author:@me` は自分 |

## 構成

| パッケージ | 役割 |
| --- | --- |
| `internal/gh` | ドメイン型 (`PR`) と GitHub GraphQL アダプタ |
| `internal/browser` | URL を開く OS 依存部分 |
| `internal/config` | 任意の YAML 設定ファイル |
| `internal/cache` | 次回起動用にディスクに残す前回の一覧 |
| `internal/state` | 隠したもの・固定したもの・完了したものの保存 |
| `internal/atomicfile` | 自分だけが読めるファイルの一括置き換え |
| `internal/demo` | `--demo` が使う固定データ |
| `internal/ui` | Bubble Tea の MVU。純粋関数と状態を分離 |
| `main.go` | フラグ解析、設定の優先順位、配線 |
| `list.go` / `owners.go` | `prpr list` と `prpr owners` |

インターフェース (`ui.Fetcher`) は利用側で定義してあるので、テストは GitHub に触らずにモデル全体を駆動できる。

[Bubble Tea v2](https://github.com/charmbracelet/bubbletea) / [Bubbles v2](https://github.com/charmbracelet/bubbles) / [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) / [Glamour v2](https://github.com/charmbracelet/glamour) / [go-gh](https://github.com/cli/go-gh) の上に乗っている。

## 開発

```bash
make check   # fmt + vet + lint + test
make test    # race 付きテスト
make build   # ./bin/prpr
make demo    # VHS で docs/demo.gif を録り直す
make help    # ターゲット一覧
```

レンダリング結果を目で見たいときはこれ:

```bash
go test ./internal/ui -run TestDumpRender -v
```

## ライセンス

[MIT](LICENSE)
