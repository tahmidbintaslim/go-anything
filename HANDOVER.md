# Handover

State of go-anything on 2026-12-29 (launched on Product Hunt Dec 22): what exists, where it lives, how to run it, and what is still open.

## Where things live

| What | Where |
|---|---|
| Code | this repo, `main` branch |
| Website | https://go-anything.tahmid.space (Vercel project `go-anything`, serves `docs/` as static files, no build step; every PR gets a preview). GitHub Pages at tahmidbintaslim.github.io/go-anything still builds from `main` → `/docs`, but the canonical URL is the tahmid.space domain |
| Design system (Figma) | https://www.figma.com/design/4ohb0KGKafA8zLxF13kSQ4 |
| Design system (code) | `DESIGN.md` (rules and rationale), `.impeccable/design.json` (tokens), CSS `:root` in `docs/index.html` |
| Product brief | `PRODUCT.md` |
| Agent docs | `docs/llms.txt`, `templates/AGENTS.md`, Claude Code plugin in `plugins/go-anything` |
| Product Hunt | launch id 1348905, live since Dec 22 |
| Launch kit | `marketing/product-hunt-launch-kit.md` (day plan, social drafts, reply notes) |
| Architecture diagram | `docs/architecture.svg`, editable source `docs/architecture.excalidraw` |
| Maintainer guide for agents | `AGENTS.md` / `CLAUDE.md` |

## Product

A Go CLI with three commands, plus `demo` (the whole loop on a built-in app) and `version`:

- `record`: reverse proxy on 127.0.0.1:9000 that saves redacted request/response fixtures.
- `init`: writes a Go front door (Go 1.22 starter) that serves ported routes and proxies the rest to the legacy app, plus `CLAUDE.md`, `AGENTS.md` and `.cursorrules`.
- `verify`: replays the fixtures against the Go app. It signs in with the recorded login, prints one line per route and how many routes Go answers, and exits 0 when every fixture matches.

Building from source needs Go 1.24.7+. `go.mod` pins `toolchain go1.27.5`, which fixes GO-2026-7051 and GO-2026-7052.

## Day-to-day

```sh
go vet ./... && go test -race ./...
GOTOOLCHAIN=$(go env GOVERSION) go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

CI (`.github/workflows/ci.yml`) runs the same steps on every push and PR.

### Website

Edit `docs/index.html` directly; there is no build step. Vercel (and Pages) deploy on merge to `main`.
The numbers on the home page come from `examples/json-server`; the release version in `docs/install.html`
changes with each release.

Other pages:

- `docs/install.html`
- `docs/reference.html`
- `docs/privacy.html`
- `docs/llms.txt`

Social and icon assets:

- `docs/og.png`
- `docs/icon.svg` and `docs/icon.png`
- `docs/demo.gif`

The last QA pass covered 1440, 1024, 768 and 375px widths:

- axe-core reports 0 violations.
- There are no console errors, no broken links and no horizontal overflow.

### Releases

`.github/workflows/release.yml` runs on a `v*` tag, or manually with a version input. It tests and runs govulncheck, then publishes archives and `checksums.txt`.

- Latest release: `v0.2.0`. The website and README use `demo`, which `v0.1.0` does not have.
- For the next one, move the `## Unreleased` entries in `CHANGELOG.md` under the new version, write `.github/release-notes/<tag>.md`, then tag:

```sh
git tag <tag> && git push origin <tag>
```

## Design system

Dark only. The fonts are Geist and Geist Mono.

| Token | CSS | Value |
|---|---|---|
| bg/ground | `--bg` | #0A0B0D |
| bg/raised | `--bg-1` | #101216 |
| bg/raised-hover | `--bg-2` | #15181D |
| border/hairline | `--line` | #FFFFFF at 8% |
| border/strong | `--line-2` | #FFFFFF at 14% |
| text/ink | `--ink` | #EDEEF0 |
| text/ink-2 | `--ink-2` | #A3A9B2 |
| text/ink-3 | `--ink-3` | #828994 |
| accent/go | `--go` | #00ADD8 |
| accent/go-ink | `--go-ink` | #5FD0EE |
| accent/legacy | `--legacy` | #E3A63E |
| status/ok | `--ok` | #4CC38A |
| status/bad | `--bad` | #F2705E |

Radius:

- sm is 8px (buttons).
- md is 12px.
- lg is 14px (windows).
- full is 999px (badges).

Ease is `cubic-bezier(.16,1,.3,1)`.

The Figma file mirrors these as variables in the `go-anything` collection, with WEB code syntax such as `var(--go)`. It has four pages:

- **Cover**
- **Foundations**: swatches bound to variables, the type ramp (9 text styles), radii.
- **Components**: Button (Solid/Ghost), Route Badge (Go/Express), Tab (Selected/Default), Code Panel.
- **Website**: an empty placeholder for page captures.

When a token changes, update `docs/index.html`, `docs/install.html`, `DESIGN.md`, `.impeccable/design.json` and the Figma variable together.

## Launch

### Product Hunt (launch 1348905)

- **Launched Tue Dec 22, 2026.** Categories: LLM Developer Tools, AI Coding Agents, Testing and QA.
- Result as of Dec 23: 1 upvote, #728 for the day. Holiday-week traffic was light, and three sibling launches ran the same week (Cueframe Dec 18, UML Studio Dec 20, Sorbet UI Dec 21).
- The listing stays up and can still be edited (`update_launch`), but every change is public.
- What can still help:
  - The planned Show HN, X and r/golang posts (drafts are in the launch kit).
  - The directory listings below.
  - A January post once people are back from the holidays.

### Directories

go-anything is **not an MCP server**. List it as a CLI plus a Claude Code plugin/skill, not under MCP servers, unless a category for agent tools or plugins exists.

| Directory | Listing type | Notes |
|---|---|---|
| mcpmarket.com | Agent skill / Claude Code plugin | needs the owner's login (seller dashboard) |
| mcpservers.org/submit | only if it accepts skills/plugins; otherwise skip | needs the owner's login |

Listing copy:

- **Name:** go-anything
- **Tagline (60 chars):** Port any web app to Go, one proven route at a time
- **Short description:**

  > Record your app's real traffic, put a Go front door in front of it, and let your coding agent port routes one by one. `go-anything verify` replays the recording and passes only when the Go version answers exactly like the original. MIT, no telemetry, recordings stay on your machine.

- **Install:** `go install github.com/tahmidbintaslim/go-anything@latest`
- **Links:**
  - Repo: https://github.com/tahmidbintaslim/go-anything
  - Site: https://tahmidbintaslim.github.io/go-anything/
  - Agent docs: https://tahmidbintaslim.github.io/go-anything/llms.txt
- **Tags:** go, golang, migration, coding-agents, claude-code, testing, http

## Open items

1. Review open PRs:
   - #14: CLI tests and keeping config defaults intact.
   - #16: rebuilds the site from the approved v2 design. If it merges, update the token table above, `DESIGN.md`, `.impeccable/design.json` and the Figma variables to match.
2. Cut `v0.1.1` (see Releases).
3. Submit the directory listings. Both need the owner's login.
4. Post the follow-ups from the launch kit (Show HN, X, r/golang). Nothing has been posted from this repo.
5. Name overlap: go-anything.com and github.com/boracomet/go-anything are an unrelated project with the same name. Differentiate it in copy, or decide on a rename.
6. Regenerate the demo video if needed. The 38.8s MP4 and the screenshot and video scripts were in a temporary workspace and were never committed.
