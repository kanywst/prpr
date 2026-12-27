# 🌸 prpr

[![CI](https://github.com/kanywst/prpr/actions/workflows/ci.yml/badge.svg)](https://github.com/kanywst/prpr/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/kanywst/prpr.svg)](https://pkg.go.dev/github.com/kanywst/prpr) [![Go Report Card](https://goreportcard.com/badge/github.com/kanywst/prpr)](https://goreportcard.com/report/github.com/kanywst/prpr) [![Release](https://img.shields.io/github/v/release/kanywst/prpr?sort=semver)](https://github.com/kanywst/prpr/releases/latest) [![Go version](https://img.shields.io/github/go-mod/go-version/kanywst/prpr)](go.mod) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | **日本語**

自分が見られる GitHub の **open PR を全部まとめて眺める TUI**。`enter` でブラウザが開いて、マージされたら 🎉 と一緒に消えていく。

対象の owner は自動で決まる: **ログインユーザー自身 + 所属している全 org**。それに加えて、ほかの場所で自分が出した PR と自分宛てのレビュー依頼も拾う。設定なしで動くけど、変えたいときは[設定ファイル](#設定ファイル)で調整できる。

UI は既定で英語。`--lang ja` で日本語になる。

![PR 一覧を移動し、詳細ペインを開き、絞り込み、タブを切り替え、マージのバナーが出るまでの録画](docs/demo.gif)

## できること

- **owner 自動検出** — ログインユーザーと所属 org を GitHub に聞いて、そこの open PR を全部並べる
- **owner の外も拾う** — 他人のプロジェクトに出した自分の PR や、所属していない org からのレビュー依頼も検索する
- **マージ検知** — 一覧から消えた PR の最終状態を引いて、🎉 バナーを数秒出してからフェードアウト
- **新着検知** — 一覧を最初に出したあとで加わった PR (新しいレビュー依頼など) に 🆕 を付ける。カーソルを合わせるまで残る。監視対象を広げたとき (新しい org、`exclude_owners` を減らした等) は、そこの PR も新着として出る
- **変化検知** — 一覧に載ったままの PR の check・review・コンフリクトの有無が、行の表示が変わる形で動いたとき (CI が終わった、approve された、base とコンフリクトし始めた等) に 🔔 を付ける。カーソルを合わせるまで残る。prpr を閉じていた間の変化も拾う
- **6 つのタブ** — すべて / 自分の / レビュー待ち / 外部 (監視 owner の外) / 下書き / bot。それぞれ件数バッジ付き。bot (dependabot や renovate など) が出した PR は bot タブにだけ出る。ただし自分を名指しでレビュー依頼しているものはレビュー待ちにも出る
- **issue も出せる** — `--issues` (または `issues: true`) で open な issue を 🎫 付きで PR と混ぜて表示する。検索範囲は PR と同じ。issue 専用タブが増え、レビュー待ちタブは「自分の番」になってレビュー依頼と自分に assign された issue をまとめて出す
- **一部の org が失敗しても止まらない** — 検索を拒否された org (トークンが SAML SSO 未認可など) はヘッダーに名前が出て、残りの一覧はそのまま表示される。1 回の検索で取り切れない件数の owner もヘッダーで知らせる
- **絞り込み** — `/` でタイトル・リポ・作者・`#番号`・ラベルを横断検索。スペース区切りは AND。`is:failing` などで[アイコンの状態](#状態で絞り込む)でも絞れる (`is:failing api` なら "api" を含む 🔴 だけ)
- **並び替え** — `s` で更新順 (既定)・古い順・リポジトリ順を切り替える。既定以外のときはタブの行に並び順が出る
- **詳細ペイン** — `d` でブランチ・差分・レビュアー・本文。幅 100 桁以上なら左右分割、狭ければ全面
- **自動更新** — 既定 60 秒ごと。ヘッダーに次の更新までのカウントダウンが出る
- **即起動** — 前回の一覧をディスクにキャッシュしておき、起動した瞬間に表示してから裏で最新化する。閉じている間にマージされた PR にもお祝いバナーが出る
- **バックグラウンドでは止まる** — ターミナルがフォーカスを失うとポーリングを停止 (`⏸ 休憩中`)
- **マウス対応** — クリックで選択、ホイールでスクロール
- **ライト / ダーク自動切り替え** — 端末の背景色を検出してパレットを組み替える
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

# open な issue も 🎫 付きで表示する (既定で off。1 回の更新で走る検索が倍になる)
issues: true

# 起動時に前回の一覧を表示する (既定で on)
cache: true
```

キャッシュは `$XDG_CACHE_HOME/prpr/cache.json` (未設定なら `~/.cache/prpr/cache.json`) に自分だけが読める権限で置く。最初の更新が終わるまではヘッダーに経過時間付きで表示され、prpr を閉じている間にマージされた PR にはそのタイミングでお祝いバナーが出る。

### キーバインド

| キー | 動作 |
| --- | --- |
| `↑` / `k`, `↓` / `j` | カーソル移動 |
| `g` / `G` | 先頭 / 末尾 |
| `pgup` / `pgdn` | ページ送り |
| `tab` / `shift+tab` | タブ切り替え |
| `enter` / `o` | ブラウザで開く |
| `c` | PR の CI (checks ページ) をブラウザで開く |
| `y` | URL をクリップボードにコピー |
| `d` | 詳細ペインの開閉 |
| `ctrl+u` / `ctrl+d` | 詳細ペインをスクロール |
| `r` | 今すぐ更新 |
| `s` | 並び順の切り替え: 更新順 / 古い順 / リポジトリ順 |
| `/` | 絞り込み |
| `esc` | 絞り込み解除 |
| `?` | ヘルプの詳細表示 |
| `ctrl+z` | 一時停止 |
| `q` / `ctrl+c` | 終了 |

### アイコン

| アイコン | 意味 |
| --- | --- |
| 🟢 / 🟡 / 🔴 / ⚪ | CI 通過 / 実行中 / 失敗 / なし |
| 📝 | 下書き |
| 🎫 | issue (`--issues` 時) |
| 🆕 | 起動後 (または前回の終了後) に一覧に加わったもの。カーソルを合わせると消える |
| 🔔 | 前回表示したときから check・review・コンフリクトのアイコンが変わったもの。カーソルを合わせると消える |
| ✅ / 🔁 / 👀 | 承認済み / 変更依頼 / レビュー待ち |
| 💥 | base ブランチとコンフリクトしている |

### 状態で絞り込む

`/` の絞り込みに、単独でも他の語と並べても書ける。`is:fail` のように途中まででも効く。

| 語 | 残るもの |
| --- | --- |
| `is:passing` / `is:running` / `is:failing` | 🟢 / 🟡 / 🔴 |
| `is:approved` / `is:changes` / `is:review` | ✅ / 🔁 / 👀 |
| `is:conflict` | 💥 |
| `is:draft` | 📝 |

下書きは 📝 しか出ないが、チェックの状態でも絞れる。`is:draft is:failing` は落ちている下書き。

## 構成

| パッケージ | 役割 |
| --- | --- |
| `internal/gh` | ドメイン型 (`PR`) と GitHub GraphQL アダプタ |
| `internal/browser` | URL を開く OS 依存部分 |
| `internal/config` | 任意の YAML 設定ファイル |
| `internal/cache` | 次回起動用にディスクに残す前回の一覧 |
| `internal/demo` | `--demo` が使う固定データ |
| `internal/ui` | Bubble Tea の MVU。純粋関数と状態を分離 |
| `main.go` | フラグ解析、設定の優先順位、配線 |

インターフェース (`ui.Fetcher`) は利用側で定義してあるので、テストは GitHub に触らずにモデル全体を駆動できる。

[Bubble Tea v2](https://github.com/charmbracelet/bubbletea) / [Bubbles v2](https://github.com/charmbracelet/bubbles) / [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) / [go-gh](https://github.com/cli/go-gh) の上に乗っている。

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
