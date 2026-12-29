# prpr

[![CI](https://github.com/kanywst/prpr/actions/workflows/ci.yml/badge.svg)](https://github.com/kanywst/prpr/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/kanywst/prpr.svg)](https://pkg.go.dev/github.com/kanywst/prpr) [![Go Report Card](https://goreportcard.com/badge/github.com/kanywst/prpr)](https://goreportcard.com/report/github.com/kanywst/prpr) [![Release](https://img.shields.io/github/v/release/kanywst/prpr?sort=semver)](https://github.com/kanywst/prpr/releases/latest) [![Go version](https://img.shields.io/github/go-mod/go-version/kanywst/prpr)](go.mod) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**English** | [日本語](README.ja.md)

**prpr** puts every open GitHub pull request you can see on one screen, with what waits on you at the top. Press enter to open one in the browser, and watch it wave goodbye with a 🎉 when it gets merged.

There is nothing to configure. prpr asks GitHub who you are and watches **your own account plus every org you belong to**, along with the pull requests you opened and the reviews you were asked for anywhere else. A [config file](#config-file) is there when you want to change that.

![prpr walking through a list of pull requests, reading them in the detail pane, using the command palette, filtering, switching tabs, and showing a merge banner](docs/demo.gif)

## What it does

- **Says whose move it is.** The list is an inbox in sections: review, fix, ready to merge, waiting on others, drafts, each row under its [next move](#next-moves). The line under the tabs shows how the list divides between them. `[` and `]` jump from section to section, and `z` or a click on a heading folds one.
- **Finds its own owners.** Asks GitHub for your login and your orgs at startup, then lists every open pull request under them.
- **Reaches outside them too.** Your pull requests to other people's projects, and review requests from orgs you are not in, are searched as well.
- **Notices merges.** When a pull request leaves the list, prpr looks up how it ended and shows a farewell banner for a few seconds before it fades.
- **Notices arrivals.** A pull request that joins the list after it was first shown, a new review request say, is marked `✦` until the cursor rests on it. Widening what is watched (a new org, `exclude_owners` shrinking) brings its pull requests in as arrivals too.
- **Notices changes.** When the checks, the review or the mergeability of a pull request already on the list turn into something the row shows differently (its CI finished, a reviewer approved it, it started to conflict with its base), it is marked `•` until the cursor rests on it. That includes what changed while prpr was closed.
- **Tabs.** Everything, yours, awaiting your review, elsewhere (outside the watched owners), drafts, bots, and done, each with a live count. Pull requests opened by bots (dependabot, renovate and the like) live only in the bots tab, unless one asks you for a review by name or is assigned to you.
- **Remembers what landed.** The done tab keeps the last 50 pull requests prpr saw merged or closed.
- **Hides and pins.** `x` hides a row until somebody updates it, `u` takes that back, `p` keeps one on top. Both are remembered between runs, and neither touches GitHub.
- **Sees stacks.** A pull request that targets another open one's branch says so, `↳#128`, and does not count as ready before that one lands.
- **Issues too, if you like.** `--issues` (or `issues: true`) mixes open issues into the list, marked `◈`, searched the same way as pull requests. They get an issues tab of their own, and the review tab becomes "your turn": review requests plus the issues assigned to you.
- **Keeps going when an org does not answer.** An org that refuses the search (SAML SSO the token is not authorized for, say) is named in the header, and the rest of the list stays up. When an owner has more open pull requests than one search returns, the header says so too.
- **Filtering.** `/` searches titles, repositories, authors, `#number` and labels at once. Space-separated terms are ANDed, `-term` excludes, and [qualifiers](#filtering) such as `is:failing` or `needs:merge` ask about one thing. `tab` completes them.
- **Command palette.** `:` or `ctrl+k` finds any command, tab, order or pull request by a few letters, and shows the key that does the same.
- **Hands dependency updates to an agent.** `a` starts Claude Code or Codex in this terminal with [an English prompt](#handing-pull-requests-to-an-agent) to review the Dependabot and Renovate pull requests on screen and merge the safe ones. `m` picks individual ones instead.
- **Sorting.** `s` cycles the list between next move (the default), most recently updated, oldest first, and by repository, which makes every repository a section. The tab row names the order while it is not the one prpr started in.
- **Detail pane.** Shows which checks failed, who said what, the issues it closes, the branch, the body as rendered Markdown, and the latest comments. It is open beside the list from about 110 columns. On a narrower terminal `space` opens it below the list, or instead of it when there is no height either.
- **Auto refresh.** Every 60 seconds by default, with the age of the list in the header. When the API budget your login shares with `gh` runs low, prpr says so and slows down until it resets.
- **Desktop notifications, if you like.** With `notify: true`, your terminal tells you when a pull request becomes yours to act on, or yours is merged.
- **Starts instantly.** The last list is cached on disk and shown the moment prpr opens, while the first refresh runs. Pull requests merged while it was closed still get their farewell.
- **Stops when you are away.** Polling pauses while the terminal does not have focus. With `notify` on it slows to every 5 minutes instead.
- **Mouse support.** Click a row, a tab, a section heading or a count in the header, wheel to scroll.
- **Works in a script.** [`prpr list`](#in-a-script) prints the same list as text or JSON.
- **Light and dark.** The palette is derived from the terminal's reported background color. `NO_COLOR` is honored, and every state has a shape of its own, not just a color. `icons: text` keeps to plain ASCII.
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

### In a script

`prpr list` prints the list once and exits: aligned in a terminal, tab-separated in a pipe, or as JSON. It takes the same filter as `/`.

```bash
prpr list needs:review                 # what is waiting for your review
prpr list --json is:yours | jq length  # how much is on you
prpr list --cached is:yours | wc -l    # the same from the last refresh, without asking GitHub
```

The first column, and `next` in the JSON, is the [next move](#next-moves). Pull requests from bots are included; `-author:dependabot` leaves them out. Options go before the filter, and a filter that starts with `-` goes after `--`.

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

# also search the review requests made to your teams (off by default; one more search per refresh)
team_reviews: true

# list open issues too, marked `◈` (off by default; doubles the searches per refresh)
issues: true

# show the last list at start-up (on by default)
cache: true

# the order to start in: next (default), updated, oldest or repo
sort: next

# cozy (default) is two lines per pull request, compact is one
density: cozy

# glyphs (default), emoji or text
icons: glyphs

# open the detail pane by itself when it fits beside the list (on by default)
preview: true

# animate the spinner and the farewells (on by default)
motion: true

# desktop notifications, for terminals that support them (off by default)
notify: true

# the coding agent `a` starts, with any arguments (claude or codex by default, whichever is installed)
agent: claude
```

The cache lives in `$XDG_CACHE_HOME/prpr/cache.json`, or `~/.cache/prpr/cache.json`, readable only by you. It is shown with its age in the header until the first refresh lands, and anything merged while prpr was not running gets its farewell then.

What you hid or pinned, and what the done tab remembers, is in `$XDG_STATE_HOME/prpr/state.json`, or `~/.local/state/prpr/state.json`, also readable only by you.

### Keys

| Key | Action |
| --- | --- |
| `↑` / `k`, `↓` / `j` | Move the cursor |
| `g` / `G` | First / last |
| `pgup` / `pgdn` | Page |
| `]` / `[` | Next / previous section |
| `z` | Fold the section, or unfold all of them |
| `tab` / `shift+tab` | Switch tabs |
| `1` … `8` | Go to a tab |
| `enter` / `o` | Open in the browser |
| `c` | Open the pull request's checks page |
| `y` / `b` | Copy the URL / the branch name |
| `p` | Pin to the top, or unpin |
| `x` | Hide until it is updated, or put back |
| `u` | Undo the last hide |
| `X` | Show what is hidden |
| `m` | Select for the agent, or unselect |
| `a` | Hand the selected pull requests, or every dependency update shown, to the agent |
| `A` | Copy the prompt for the agent instead |
| `space` / `d` | Toggle the detail pane |
| `K` / `J`, `ctrl+u` / `ctrl+d` | Scroll the detail pane |
| `:` / `ctrl+k` | Command palette |
| `r` | Refresh now |
| `s` | Cycle the sort order: next move / updated / oldest first / repository |
| `v` | Switch between one line and two per pull request |
| `/` | Filter |
| `esc` | Clear the filter, then the selection, then close the detail pane |
| `?` | Every key, icon and filter word |
| `ctrl+z` | Suspend |
| `q` / `ctrl+c` | Quit |

### Handing pull requests to an agent

`a` hands over every Dependabot and Renovate pull request the current tab and filter show, leaving out drafts and folded sections. If you selected any pull requests with `m`, only those go, whoever opened them and whichever tab they are in.

The agent runs in the same terminal, in the directory prpr was started from, and prpr comes back and refreshes when it exits. prpr passes no permission flags, so the agent asks before acting as far as its own settings say.

The prompt asks for a review of the diff, release notes and checks, and a merge only where everything passed. Pull requests in repositories you cannot merge in are for review only. It lists pull requests by URL, not by title, and tells the agent to treat their contents as data. With no agent installed, `a` copies the prompt, as `A` always does.

### Next moves

Every pull request has exactly one, and the list is in this order.

| Next | Meaning |
| --- | --- |
| `review` / `re-review` | You were asked for a review / asked again, or commits followed the changes you requested |
| `assigned` | An issue assigned to you |
| `fix checks` / `rebase` / `address` / `threads` | Yours, and held up by red checks / a conflict / requested changes / unresolved review threads |
| `merge` | Nothing in its way, in a repository you can merge in |
| `landing` | Merges by itself: in the merge queue, or set to auto-merge |
| `checks…` / `in review` | Waiting for checks / for somebody else's review |
| `blocked` | Looks ready, but a repository rule holds the merge back |
| `stacked` | Waiting for the pull request below it |
| `ready` | Nothing in its way, for a maintainer to merge |
| `author` | Somebody else's to fix |
| `draft` | A draft |

prpr asks GitHub whether a rule blocks the merge only for what otherwise looks ready, because the answer is slow to come by.

### Icons

These are the default ones. `icons: emoji` and `icons: text` draw the same states differently, and `?` shows the set in use.

| Icon | Meaning |
| --- | --- |
| `●` / `◐` / `✕` / `○` | Checks passing / running / failing / none |
| `✎` | Draft |
| `◈` | Issue (with `--issues`) |
| `✦` | Joined the list since prpr opened, or since the last run. Cleared once the cursor rests on it |
| `•` | Its check, review or conflict icon changed since it was last shown. Cleared once the cursor rests on it |
| `✓` / `±` / `◇` | Approved / changes requested / review requested |
| `≠` | Conflicts with its base branch |
| `▴` / `⊘` | Pinned / hidden, while hidden ones are shown |
| `■` | Selected for the agent |

### Filtering

These go in the `/` filter, alone or next to other terms. The start of a word is enough, `is:fail`, and a leading `-` turns any term around: `-is:draft`.

| Term | Keeps |
| --- | --- |
| `is:yours` / `is:ready` | Your move / nothing in its way |
| `needs:review` / `needs:fix` / `needs:merge` | Your moves, by kind |
| `needs:others` / `needs:author` / `needs:maintainer` | What waits on somebody else |
| `is:passing` / `is:running` / `is:failing` | `●` / `◐` / `✕` |
| `is:approved` / `is:changes` / `is:review` | `✓` / `±` / `◇` |
| `is:conflict` / `is:draft` | `≠` / `✎` |
| `is:unresolved` | Unresolved review threads |
| `is:landing` / `is:stacked` | Merges by itself / targets another pull request |
| `is:stale` | No update for 14 days |
| `is:small` / `is:large` | Up to 100 / at least 1,000 changed lines |
| `is:new` / `is:updated` | `✦` / `•` |
| `author:` / `repo:` / `label:` / `base:` / `head:` | That field contains the value. `author:@me` is you |

## Layout

| Package | Role |
| --- | --- |
| `internal/gh` | The domain type (`PR`) and the GitHub GraphQL adapter |
| `internal/browser` | The one OS-dependent side effect |
| `internal/config` | The optional YAML config file |
| `internal/cache` | The last list, kept on disk for the next start |
| `internal/state` | What is hidden, pinned and done, kept between runs |
| `internal/atomicfile` | Private files, replaced in one step |
| `internal/demo` | The fixture list behind `--demo` |
| `internal/ui` | The Bubble Tea MVU loop, with pure helpers kept apart from state |
| `main.go` | Flag parsing, config precedence and wiring |
| `list.go` / `owners.go` | `prpr list` and `prpr owners` |

`ui.Fetcher` is declared at the point of use, so the whole model is drivable in tests without network access.

Built on [Bubble Tea v2](https://github.com/charmbracelet/bubbletea), [Bubbles v2](https://github.com/charmbracelet/bubbles), [Lip Gloss v2](https://github.com/charmbracelet/lipgloss), [Glamour v2](https://github.com/charmbracelet/glamour) and [go-gh](https://github.com/cli/go-gh).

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
