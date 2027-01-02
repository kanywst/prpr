<img src="assets/logo.svg" alt="prpr logo: a bored black frog with its red tongue around a rolled-up sheet of paper" width="150" align="right">

# prpr

[![CI](https://github.com/kanywst/prpr/actions/workflows/ci.yml/badge.svg)](https://github.com/kanywst/prpr/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/kanywst/prpr?sort=semver)](https://github.com/kanywst/prpr/releases/latest) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | **日本語**

prpr は、自分が見られる GitHub の open PR を 1 画面に並べる TUI。自分が動く番のものが上に来る。

![PR 一覧を移動し、詳細ペインで読み、コマンドパレットを使い、絞り込み、タブを切り替え、マージのバナーが出るまでの録画](docs/demo.gif)

対象は自分のアカウントと所属する全 org。ほかの場所で自分が出した PR と、自分宛てのレビュー依頼も拾う。設定もトークンも要らず、`gh` CLI のログインをそのまま使う。

- 一覧は「レビューする / なおす / マージできる / 相手待ち」のように、次に何をするかで分かれる。自分の PR、bot、下書き、完了したものはタブで分けて見られる
- 1 分ごとに更新し、新着と変化に印を付ける。PR がマージされるとバナーが出る
- 詳細ペインに、落ちた CI、レビュー、コメント、本文が出る
- `a` で Claude Code か Codex を起動し、表示中の Dependabot / Renovate の PR を確認して安全なものをマージするよう頼む
- `prpr list` は同じ一覧をテキストか JSON で出す。スクリプト向け
- 表示は英語か日本語。既定は英語

## インストール

まだなら、先に `gh auth login` を実行する。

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

macOS / Linux / Windows のバイナリは [Releases](https://github.com/kanywst/prpr/releases/latest) にある。

## 使い方

```bash
prpr                      # 見られるもの全部
prpr --owner 0-draft      # org をひとつだけ
prpr --issues             # open な issue も
prpr --lang ja            # 日本語 UI
prpr list needs:review    # 自分のレビュー待ちを出力
```

| キー | 動作 |
| --- | --- |
| `↑` / `↓`、`enter` | 移動、ブラウザで開く |
| `tab` | タブ切り替え |
| `space` | 詳細ペイン |
| `/` | 絞り込み |
| `x` / `p` | 更新があるまで隠す / 上に固定 |
| `:` | コマンドパレット |
| `?` | キー・アイコン・絞り込みの一覧 |
| `q` | 終了 |

すべてのフラグ、設定ファイル、キー、アイコン、絞り込みの書き方は[マニュアル](docs/manual.ja.md)にある。

## エージェントに渡す

エージェントは prpr を起動したディレクトリで、同じ端末の中で動く。終了すると prpr に戻って一覧を更新する。prpr は権限に関するフラグを渡さないので、操作前に確認が入るかどうかはエージェント側の設定で決まる。 [依頼の内容](docs/manual.ja.md#エージェントに渡す)はマニュアルにある。

## リリースの検証

アーカイブごとに SPDX 形式の SBOM (`.sbom.json`) が付き、checksums ファイルは release workflow が cosign で keyless 署名している。

```bash
cosign verify-blob \
  --bundle prpr-X.Y.Z-checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/kanywst/prpr/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  prpr-X.Y.Z-checksums.txt
sha256sum --ignore-missing -c prpr-X.Y.Z-checksums.txt
```

## 開発

```bash
make check   # fmt + vet + lint + test
make demo    # VHS で docs/demo.gif を録り直す
make help    # ターゲット一覧
```

`go test ./internal/ui -run TestDumpRender -v` で、端末なしで画面を確認できる。

## ライセンス

[MIT](LICENSE)
