<img src="assets/logo.svg" alt="prpr logo: a bored black frog with its red tongue around a rolled-up sheet of paper" width="150" align="right">

# prpr

[![CI](https://github.com/kanywst/prpr/actions/workflows/ci.yml/badge.svg)](https://github.com/kanywst/prpr/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/kanywst/prpr?sort=semver)](https://github.com/kanywst/prpr/releases/latest) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**English** | [日本語](README.ja.md)

prpr is a terminal dashboard that lists every open GitHub pull request you can see, with the ones waiting on you at the top.

![prpr walking through a list of pull requests, reading them in the detail pane, using the command palette, filtering, switching tabs, and showing a merge banner](docs/demo.gif)

It covers your own account and every org you belong to, plus the pull requests you opened and the reviews you were asked for anywhere else. It needs no configuration and no token of its own: it uses the login of the `gh` CLI.

- The list is grouped by what has to happen next: review, fix, merge, wait. Tabs split off your own pull requests, bots, drafts and finished ones.
- It refreshes every minute, marks what is new or has changed, and shows a banner when a pull request is merged.
- The detail pane shows failed checks, reviews, comments and the description.
- `a` starts Claude Code or Codex to review the Dependabot and Renovate pull requests on screen and merge the safe ones.
- `prpr list` prints the same list as text or JSON, for scripts.
- The interface is in English or Japanese.

## Install

Run `gh auth login` first if you have not.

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

Binaries for macOS, Linux and Windows are on the [releases page](https://github.com/kanywst/prpr/releases/latest).

## Use

```bash
prpr                      # everything you can see
prpr --owner 0-draft      # one org
prpr --issues             # open issues as well
prpr --lang ja            # Japanese interface
prpr list needs:review    # print what is waiting for your review
```

| Key | Action |
| --- | --- |
| `↑` / `↓`, `enter` | Move, open in the browser |
| `tab` | Switch tabs |
| `space` | Detail pane |
| `/` | Filter |
| `x` / `p` | Hide until it is updated / pin to the top |
| `:` | Command palette |
| `?` | Every key, icon and filter word |
| `q` | Quit |

The [manual](docs/manual.md) has all flags, the config file, every key, the icons and the filter syntax.

## Handing pull requests to an agent

The agent runs in the same terminal, in the directory prpr was started from, and prpr comes back and refreshes when it exits. prpr passes no permission flags, so the agent asks before acting as far as its own settings say. [What it is asked to do](docs/manual.md#handing-pull-requests-to-an-agent) is in the manual.

## Verifying a release

Each archive has an SPDX SBOM (`.sbom.json`), and the release workflow signs the checksums file with keyless cosign.

```bash
cosign verify-blob \
  --bundle prpr-X.Y.Z-checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/kanywst/prpr/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  prpr-X.Y.Z-checksums.txt
sha256sum --ignore-missing -c prpr-X.Y.Z-checksums.txt
```

## Development

```bash
make check   # fmt, vet, lint and test
make demo    # re-record docs/demo.gif with VHS
make help    # list targets
```

`go test ./internal/ui -run TestDumpRender -v` prints the rendered interface without a terminal.

## License

[MIT](LICENSE)
