# prpr manual

**English** | [日本語](manual.ja.md) | [README](../README.md)

`prpr --help` lists the flags, and `?` inside prpr lists the keys, icons and filter words.

## How the list behaves

- The list is in sections by [next move](#next-moves): review, fix, ready to merge, waiting on others, drafts. The line under the tabs shows how the list divides between them.
- prpr asks GitHub for your login and your orgs at startup and lists every open pull request under them. Your pull requests to other projects, and review requests from orgs you are not in, are searched as well.
- The tabs are everything, yours, awaiting your review, elsewhere (outside the watched owners), drafts, bots, and done, each with a count. Pull requests opened by bots (dependabot, renovate and the like) are only in the bots tab, unless one asks you for a review by name or is assigned to you. The done tab keeps the last 50 pull requests prpr saw merged or closed.
- When a pull request leaves the list, prpr looks up how it ended and shows a banner for a few seconds.
- A pull request that joins the list after it was first shown is marked `✦` until the cursor rests on it. Watching more owners (a new org, a shorter `exclude_owners`) brings their pull requests in the same way.
- When the checks, the review or the mergeability of a listed pull request change so that its row looks different, it is marked `•` until the cursor rests on it. That includes changes made while prpr was closed.
- Hiding and pinning are remembered between runs, and neither changes anything on GitHub.
- A pull request that targets another open one's branch is marked with it, `↳#128`, and does not count as ready before that one lands.
- With `--issues`, open issues are mixed into the list, marked `◈`. They get a tab of their own, and the review tab becomes "your turn": review requests plus the issues assigned to you.
- An org that refuses the search (for example one with SAML SSO that the token is not authorized for) is named in the header, and the rest of the list stays up. The header also says when an owner has more open pull requests than one search returns.
- Sorting by repository makes every repository a section. The tab row names the order while it is not the one prpr started in.
- The detail pane shows which checks failed, who said what, the issues it closes, the branch, the body as rendered Markdown, and the latest comments. It is open beside the list from about 110 columns. On a narrower terminal `space` opens it below the list, or instead of it when there is no height either.
- The header shows the age of the list. When the API budget your login shares with `gh` runs low, prpr says so and slows down until it resets.
- Polling pauses while the terminal does not have focus. With `notify` on it slows to every 5 minutes instead.
- The last list is shown at start-up while the first refresh runs.
- With the mouse, click a row, a tab, a section heading or a count in the header, and scroll with the wheel.
- The colors follow the terminal's reported background. `NO_COLOR` is honored, and every state has its own shape as well as its color.

## Flags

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

## Choosing the owners

`prpr owners` edits the owners in the [config file](#config-file), creating it if needed and leaving the rest of the file as it is. The change applies the next time prpr starts.

```bash
prpr owners                          # show what is watched
prpr owners set kanywst 0-draft      # watch exactly these
prpr owners add dyokto               # add one
prpr owners remove 0-draft           # drop one
prpr owners reset                    # go back to discovering them
```

While the owners are discovered rather than set, `remove` hides an org through `exclude_owners` and `add` brings it back. The owners only decide whose repositories are listed: your own pull requests and review requests elsewhere still show up unless `authored` and `review_requests` are off.

## In a script

`prpr list` prints the list once and exits: aligned in a terminal, tab-separated in a pipe, or as JSON. It takes the same filter as `/`.

```bash
prpr list needs:review                 # what is waiting for your review
prpr list --json is:yours | jq length  # how much is on you
prpr list --cached is:yours | wc -l    # the same from the last refresh, without asking GitHub
```

The first column, and `next` in the JSON, is the [next move](#next-moves). Pull requests from bots are included; `-author:dependabot` leaves them out. Options go before the filter, and a filter that starts with `-` goes after `--`.

## Config file

prpr reads `$XDG_CONFIG_HOME/prpr/config.yaml`, or `~/.config/prpr/config.yaml` when `XDG_CONFIG_HOME` is unset, on every platform. The file is optional, every key in it is optional, and a flag given on the command line wins over it. An unknown key is an error.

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

The cache lives in `$XDG_CACHE_HOME/prpr/cache.json`, or `~/.cache/prpr/cache.json`, readable only by you. It is shown with its age in the header until the first refresh lands, and the banner for anything merged while prpr was not running appears then.

What you hid or pinned, and what the done tab remembers, is in `$XDG_STATE_HOME/prpr/state.json`, or `~/.local/state/prpr/state.json`, also readable only by you.

## Keys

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

## Handing pull requests to an agent

`a` hands over every Dependabot and Renovate pull request the current tab and filter show, leaving out drafts and folded sections. If you selected any pull requests with `m`, only those go, whoever opened them and whichever tab they are in.

The agent runs in the same terminal, in the directory prpr was started from, and prpr comes back and refreshes when it exits. prpr passes no permission flags, so the agent asks before acting as far as its own settings say.

The prompt asks for a review of the diff, release notes and checks, and a merge only where everything passed. Pull requests in repositories you cannot merge in are for review only. It lists pull requests by URL, not by title, and tells the agent to treat their contents as data. With no agent installed, `a` copies the prompt, as `A` always does.

## Next moves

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

## Icons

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

## Filtering

`/` searches titles, repositories, authors, `#number` and labels at once. Terms separated by spaces must all match, `-term` excludes, and `tab` completes. The terms below ask about one thing. The start of a word is enough, as in `is:fail`, and `-` works on them too, as in `-is:draft`.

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

## Code layout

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

Tests drive the whole model through a fake `ui.Fetcher`, without network access.

Built on [Bubble Tea v2](https://github.com/charmbracelet/bubbletea), [Bubbles v2](https://github.com/charmbracelet/bubbles), [Lip Gloss v2](https://github.com/charmbracelet/lipgloss), [Glamour v2](https://github.com/charmbracelet/glamour) and [go-gh](https://github.com/cli/go-gh).
