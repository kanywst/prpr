# prpr

[![CI](https://github.com/kanywst/prpr/actions/workflows/ci.yml/badge.svg)](https://github.com/kanywst/prpr/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/kanywst/prpr.svg)](https://pkg.go.dev/github.com/kanywst/prpr) [![Go Report Card](https://goreportcard.com/badge/github.com/kanywst/prpr)](https://goreportcard.com/report/github.com/kanywst/prpr) [![Release](https://img.shields.io/github/v/release/kanywst/prpr?sort=semver)](https://github.com/kanywst/prpr/releases/latest) [![Go version](https://img.shields.io/github/go-mod/go-version/kanywst/prpr)](go.mod) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**English** | [日本語](README.ja.md)

**prpr** puts every open GitHub pull request you can see on one screen. Press enter to open one in the browser, and watch it wave goodbye with a 🎉 when it gets merged.

There is nothing to configure. prpr asks GitHub who you are and watches **your own account plus every org you belong to**, along with the pull requests you opened and the reviews you were asked for anywhere else. A [config file](#config-file) is there when you want to change that.

![prpr walking through a list of pull requests, opening the detail pane, filtering, switching tabs, and showing a merge banner](docs/demo.gif)

## What it does

- **Finds its own owners.** Asks GitHub for your login and your orgs at startup, then lists every open pull request under them.
- **Reaches outside them too.** Your pull requests to other people's projects, and review requests from orgs you are not in, are searched as well.
- **Notices merges.** When a pull request leaves the list, prpr looks up how it ended and shows a farewell banner for a few seconds before it fades.
- **Notices arrivals.** A pull request that joins the list after it was first shown, a new review request say, is marked 🆕 until you move the cursor onto it. Widening what is watched (a new org, `exclude_owners` shrinking) brings its pull requests in as arrivals too.
- **Notices changes.** When the checks, the review or the mergeability of a pull request already on the list turn into something the row shows differently (its CI finished, a reviewer approved it, it started to conflict with its base), it is marked 🔔 until you move the cursor onto it. That includes what changed while prpr was closed.
- **Six tabs.** Everything, yours, awaiting your review, elsewhere (outside the watched owners), drafts, and bots, each with a live count. Pull requests opened by bots (dependabot, renovate and the like) live only in the bots tab, unless one asks you for a review by name.
- **Issues too, if you like.** `--issues` (or `issues: true`) mixes open issues into the list, marked 🎫, searched the same way as pull requests. They get an issues tab of their own, and the review tab becomes "your turn": review requests plus the issues assigned to you.
- **Keeps going when an org does not answer.** An org that refuses the search (SAML SSO the token is not authorized for, say) is named in the header, and the rest of the list stays up. When an owner has more open pull requests than one search returns, the header says so too.
- **Filtering.** `/` searches titles, repositories, authors, `#number` and labels at once. Space-separated terms are ANDed. `is:failing` and [the like](#filtering-by-state) match what the icons show, so `is:failing api` is every red pull request with "api" in it.
- **Sorting.** `s` cycles the list between most recently updated (the default), oldest first, and by repository. The tab row names the order while it is not the default.
- **Detail pane.** `d` shows the branch, the diff stat, reviewers and the body. Side by side at 100 columns or wider, full width when narrower.
- **Auto refresh.** Every 60 seconds by default, with a countdown in the header.
- **Starts instantly.** The last list is cached on disk and shown the moment prpr opens, while the first refresh runs. Pull requests merged while it was closed still get their farewell.
- **Stops when you are away.** Polling pauses while the terminal does not have focus.
- **Mouse support.** Click to select, wheel to scroll.
- **Light and dark.** The palette is derived from the terminal's reported background color.
- **English or Japanese.** English by default; `--lang ja` switches the whole interface.
- **Reuses `gh`.** No token to configure.

## Install

prpr borrows the `gh` CLI's stored credentials, so `gh auth login` has to have been run.

Homebrew:

```bash
brew install kanywst/tap/prpr
```

Scoop, on Windows:

```bash
scoop bucket add kanywst https://github.com/kanywst/scoop-bucket
scoop install prpr
```

From source:

```bash
go install github.com/kanywst/prpr@latest
```

Prebuilt binaries for macOS, Linux and Windows are on the [releases page](https://github.com/kanywst/prpr/releases/latest).

Each archive comes with an SPDX SBOM (`.sbom.json`), and the checksums file is signed keylessly with cosign by the release workflow. To check a download:

```bash
cosign verify-blob \
  --bundle prpr-X.Y.Z-checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/kanywst/prpr/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  prpr-X.Y.Z-checksums.txt
sha256sum --ignore-missing -c prpr-X.Y.Z-checksums.txt
```

## Usage

```bash
prpr
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `--owner` | discovered | Owner to watch. Repeatable, and accepts a comma-separated list |
| `--interval` | `1m` | Auto-refresh interval (minimum `5s`) |
| `--timeout` | `20s` | Timeout for a single refresh |
| `--lang` | `en` | Interface language: `en` or `ja` |
| `--issues` | off | List open issues alongside the pull requests |
| `--cache` | on | Show the last list at start-up while the first refresh runs. `--cache=false` turns it off |
| `--config` | see below | Config file to read |
| `--demo` | off | Run against a fixed fixture list instead of GitHub |
| `--version` | | Print the version and exit |

For example:

```bash
# watch a single org
prpr --owner 0-draft

# refresh every 30 seconds
prpr --interval 30s

# Japanese interface
prpr --lang ja
```

### Choosing the owners

`prpr owners` edits the owners in the [config file](#config-file), creating it if needed and leaving the rest of the file as it is. The change applies the next time prpr starts.

```bash
prpr owners                          # show what is watched
prpr owners set kanywst 0-draft      # watch exactly these
prpr owners add dyokto               # add one
prpr owners remove 0-draft           # drop one
prpr owners reset                    # go back to discovering them
```

While the owners are discovered rather than set, `remove` hides an org through `exclude_owners` and `add` brings it back. The owners only decide whose repositories are listed: your own pull requests and review requests elsewhere still show up unless `authored` and `review_requests` are off.

### Config file

prpr reads `$XDG_CONFIG_HOME/prpr/config.yaml`, or `~/.config/prpr/config.yaml` when `XDG_CONFIG_HOME` is unset, on every platform. The file is optional, every key in it is optional, and a flag given on the command line wins over it. An unknown key is an error, so a typo does not silently do nothing.

```yaml
# pin the owners instead of discovering them
owners: [0-draft, kanywst]

# or keep discovery, but drop orgs you do not want to see
exclude_owners: [some-huge-org]

interval: 30s
timeout: 20s
lang: ja

# search your own PRs and your review requests outside the owners (both on by default)
authored: true
review_requests: true

# list open issues too, marked 🎫 (off by default; doubles the searches per refresh)
issues: true

# show the last list at start-up (on by default)
cache: true
```

The cache lives in `$XDG_CACHE_HOME/prpr/cache.json`, or `~/.cache/prpr/cache.json`, readable only by you. It is shown with its age in the header until the first refresh lands, and anything merged while prpr was not running gets its farewell then.

### Keys

| Key | Action |
| --- | --- |
| `↑` / `k`, `↓` / `j` | Move the cursor |
| `g` / `G` | First / last |
| `pgup` / `pgdn` | Page |
| `tab` / `shift+tab` | Switch tabs |
| `enter` / `o` | Open in the browser |
| `c` | Open the pull request's checks page |
| `y` | Copy the URL |
| `d` | Toggle the detail pane |
| `ctrl+u` / `ctrl+d` | Scroll the detail pane |
| `r` | Refresh now |
| `s` | Cycle the sort order: updated / oldest first / repository |
| `/` | Filter |
| `esc` | Clear the filter |
| `?` | Expand the help |
| `ctrl+z` | Suspend |
| `q` / `ctrl+c` | Quit |

### Icons

| Icon | Meaning |
| --- | --- |
| 🟢 / 🟡 / 🔴 / ⚪ | Checks passing / running / failing / none |
| 📝 | Draft |
| 🎫 | Issue (with `--issues`) |
| 🆕 | Joined the list since prpr opened, or since the last run. Cleared once you move the cursor onto it |
| 🔔 | Its check, review or conflict icon changed since it was last shown. Cleared once you move the cursor onto it |
| ✅ / 🔁 / 👀 | Approved / changes requested / review requested |
| 💥 | Conflicts with its base branch |

### Filtering by state

These go in the `/` filter, alone or next to other terms. The start of the word is enough: `is:fail`.

| Term | Keeps |
| --- | --- |
| `is:passing` / `is:running` / `is:failing` | 🟢 / 🟡 / 🔴 |
| `is:approved` / `is:changes` / `is:review` | ✅ / 🔁 / 👀 |
| `is:conflict` | 💥 |
| `is:draft` | 📝 |

A draft shows only 📝, but its checks still count: `is:draft is:failing` is every draft that is red.

## Layout

| Package | Role |
| --- | --- |
| `internal/gh` | The domain type (`PR`) and the GitHub GraphQL adapter |
| `internal/browser` | The one OS-dependent side effect |
| `internal/config` | The optional YAML config file |
| `internal/cache` | The last list, kept on disk for the next start |
| `internal/demo` | The fixture list behind `--demo` |
| `internal/ui` | The Bubble Tea MVU loop, with pure helpers kept apart from state |
| `main.go` | Flag parsing, config precedence and wiring |

`ui.Fetcher` is declared at the point of use, so the whole model is drivable in tests without network access.

Built on [Bubble Tea v2](https://github.com/charmbracelet/bubbletea), [Bubbles v2](https://github.com/charmbracelet/bubbles), [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) and [go-gh](https://github.com/cli/go-gh).

## Development

```bash
make check   # fmt + vet + lint + test
make test    # tests with the race detector
make build   # ./bin/prpr
make demo    # re-record docs/demo.gif with VHS
make help    # list targets
```

To look at the rendered UI without a terminal:

```bash
go test ./internal/ui -run TestDumpRender -v
```

## License

[MIT](LICENSE)
