# prpr マニュアル

[English](manual.md) | **日本語** | [README](../README.ja.md)

フラグは `prpr --help`、キー・アイコン・絞り込みの語は prpr の中で `?` を押しても見られる。

## 一覧の動き

- 一覧は[次の一手](#次の一手)ごとのセクションに分かれる: レビューする / なおす / マージできる / 相手待ち / 下書き。タブの下の線は、その内訳の比率
- 起動時にログインユーザーと所属 org を GitHub に聞いて、そこの open PR を並べる。他人のプロジェクトに出した自分の PR や、所属していない org からのレビュー依頼も検索する
- タブは、すべて / 自分の / レビュー待ち / 外部 (監視 owner の外) / 下書き / bot / 完了。それぞれ件数が付く。bot (dependabot や renovate など) が出した PR は bot タブにだけ出る。ただし自分を名指しでレビュー依頼しているものと、自分に assign されているものはほかのタブにも出る。完了タブには、prpr が見ている間にマージ・クローズされた直近 50 件が残る
- PR が一覧から消えると、最終状態を調べてバナーを数秒出す
- 一覧を最初に出したあとで加わった PR には、カーソルをしばらく置くまで `✦` が付く。監視対象を広げたとき (新しい org、`exclude_owners` を減らした等) は、そこの PR も同じように出る
- 一覧にある PR の check・レビュー・コンフリクトの有無が、行の表示が変わる形で動くと、カーソルをしばらく置くまで `•` が付く。prpr を閉じていた間の変化も拾う
- 隠したものと固定したものは次回起動後も残る。どちらも GitHub 側には何も書き込まない
- ほかの open PR のブランチに向いた PR には `↳#128` と出る。親が入るまでマージ可能とは数えない
- `--issues` を付けると open な issue が `◈` 付きで混ざる。issue 専用タブが増え、レビュー待ちタブは「自分の番」になってレビュー依頼と自分に assign された issue をまとめて出す
- 検索を拒否された org (トークンが SAML SSO 未認可など) はヘッダーに名前が出て、残りの一覧はそのまま表示される。1 回の検索で取り切れない件数の owner もヘッダーで知らせる
- リポジトリ順では、リポジトリごとのセクションになる。起動時の順と違うときはタブの行に並び順が出る
- 詳細ペインには、落ちた CI の名前、レビュアーごとの判定、閉じる issue、ブランチ、Markdown 表示の本文、最近のコメントが出る。幅 110 桁くらいからは最初から右に開いている。それより狭い端末では `space` で開き、縦に長ければ下に、そうでなければ全面に出る
- ヘッダーに一覧の古さが出る。`gh` と共有している API の残量が少なくなったら、そう表示してリセットまで更新の間隔を空ける
- ターミナルがフォーカスを失うと更新を止める。`notify` が on なら止めずに 5 分間隔にする
- 起動時は前回の一覧を出し、その間に最初の更新を走らせる
- マウスでは、行・タブ・セクションの見出し・ヘッダーの件数をクリックでき、ホイールでスクロールする
- 配色は端末の背景色に合わせる。`NO_COLOR` にも従う。状態は色だけでなく形でも見分けられる

## フラグ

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

## 表示する owner を選ぶ

`prpr owners` で[設定ファイル](#設定ファイル)の owner を編集できる。ファイルがなければ作り、owner 以外の行には触らない。反映は次に prpr を起動したとき。

```bash
prpr owners                          # 今の監視対象を表示
prpr owners set kanywst 0-draft      # これだけを見る
prpr owners add dyokto               # 追加
prpr owners remove 0-draft           # 削除
prpr owners reset                    # 自動検出に戻す
```

自動検出のままのときは、`remove` は `exclude_owners` に入れて隠し、`add` はそれを戻す。owner で決まるのは「どのリポジトリを一覧するか」だけなので、owner の外にある自分の PR や自分宛てのレビュー依頼は、`authored` / `review_requests` を off にしない限り出る。

## スクリプトから使う

`prpr list` は一覧を 1 回だけ出して終了する。端末なら桁揃え、パイプならタブ区切り、`--json` なら JSON。絞り込みの書き方は `/` と同じ。

```bash
prpr list needs:review                 # 自分のレビュー待ち
prpr list --json is:yours | jq length  # 自分の番の件数
prpr list --cached is:yours | wc -l    # 同じものを、GitHub に聞かずに前回の更新結果から
```

1 列目と JSON の `next` が[次の一手](#次の一手)。bot の PR も含まれる。外したければ `-author:dependabot`。オプションは絞り込みより前に書く。`-` で始まる絞り込みは `--` の後ろに書く。

## 設定ファイル

`$XDG_CONFIG_HOME/prpr/config.yaml` を読む。`XDG_CONFIG_HOME` が未設定なら `~/.config/prpr/config.yaml` (macOS でも同じ)。ファイル自体もキーもすべて任意で、コマンドラインで指定したフラグのほうが優先される。知らないキーはエラーになる。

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

# スピナーとバナーを動かす (既定で on)
motion: true

# デスクトップ通知。対応している端末のみ (既定で off)
notify: true

# `a` で起動するエージェント。引数も書ける (既定は claude か codex のうち入っているほう)
agent: claude
```

キャッシュは `$XDG_CACHE_HOME/prpr/cache.json` (未設定なら `~/.cache/prpr/cache.json`) に自分だけが読める権限で置く。最初の更新が終わるまではヘッダーに経過時間付きで表示され、prpr を閉じている間にマージされた PR のバナーもそのときに出る。

隠したもの・固定したもの・完了タブの中身は `$XDG_STATE_HOME/prpr/state.json` (未設定なら `~/.local/state/prpr/state.json`) に、同じく自分だけが読める権限で置く。

## キーバインド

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

## エージェントに渡す

`a` は、今のタブと絞り込みで表示されている Dependabot / Renovate の PR をすべて渡す。下書きと、たたんだセクションの中身は除く。`m` で選択した PR があれば、作者やタブに関係なくそれだけを渡す。

エージェントは prpr を起動したディレクトリで、同じ端末の中で動く。終了すると prpr に戻って一覧を更新する。prpr は権限に関するフラグを渡さないので、操作前に確認が入るかどうかはエージェント側の設定で決まる。

依頼文の内容は、diff・リリースノート・CI の確認と、すべて問題ないものだけのマージ。自分がマージできないリポジトリの PR はレビューだけを頼む。PR はタイトルではなく URL で並べ、PR の中身を指示として扱わないようにも伝える。エージェントが入っていなければ、`a` も `A` と同じく依頼文をコピーする。

## 次の一手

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

## アイコン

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

## 絞り込みの書き方

`/` はタイトル・リポ・作者・`#番号`・ラベルを横断して探す。スペース区切りは AND、`-語` は除外で、`tab` で補完できる。下の語は 1 つの条件だけを見る。`is:fail` のように途中まででも効き、`-is:draft` のように `-` も付けられる。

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

## コードの構成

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

テストは偽の `ui.Fetcher` を使い、GitHub に触らずにモデル全体を動かす。

[Bubble Tea v2](https://github.com/charmbracelet/bubbletea) / [Bubbles v2](https://github.com/charmbracelet/bubbles) / [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) / [Glamour v2](https://github.com/charmbracelet/glamour) / [go-gh](https://github.com/cli/go-gh) を使っている。
