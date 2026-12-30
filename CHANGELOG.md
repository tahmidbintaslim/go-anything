# Changelog

## Unreleased

- New example: json-server 0.17.4 ported to Go, 174 of 174 recorded requests answered the same, with
  before and after measurements.
- Website: new home page built around that result, buttons that open Claude Code, Claude Desktop,
  Codex or Cursor with the setup request typed in, a separate install page, and Rust Anything in the comparison.
- Docs: the Codex setup was missing its second command, `codex plugin add go-anything@go-anything`.

## 0.2.0

- `demo`: see the whole loop on a built-in app with one command, no setup.
- `verify` signs in like a browser: cookies, CSRF tokens and access tokens from the replayed login are
  carried to later requests, so Django, Laravel, Rails and similar apps replay without hand-made headers.
- `verify` prints one line per route, every JSON difference instead of the first, and
  `N of M routes answered by Go`. `--ported` fails when the legacy app answered instead of Go.
- `record` prints each request as it is saved and a summary at the end; `--skip` leaves out paths such
  as assets. Redirects, cookies and `Origin` headers keep the browser inside the recording proxy.
- Password confirmations, CSRF tokens and multipart form fields are redacted too.
- `init`'s front door marks each response `X-Go-Anything: go` or `legacy`.
- `version`, and `help` exits 0.
- Website: new home page with a live route board, the loop step by step, a comparison with Keploy,
  Diffy and GoReplay, and setup commands to copy.
- Website: only the selected install method shows; tables fit phone screens; accent colours pass
  4.5:1 contrast.
- `record`: a `103 Early Hints` (or other 1xx) before the real response no longer becomes the
  recorded status.
- Community files: security policy, contributing guide, code of conduct, issue forms and a pull
  request template.
- Tests for `init`, `verify`'s flags and exit error, config loading and appending recordings;
  loading a config no longer changes the built-in defaults in the same process.

## 0.1.0

First release.

- `record`: a reverse proxy on 127.0.0.1:9000 that saves every request and response as a numbered
  fixture (files 0600, folder 0700). Secrets in headers and JSON/form bodies become `REDACTED`.
  The legacy app sees its own Host, and responses pass through unchanged.
- `init`: a Go 1.22 front door. Routes you register run in Go; everything else is reverse-proxied
  to the legacy app. Writes `CLAUDE.md`, `AGENTS.md` and `.cursorrules` with the porting loop.
- `verify`: replays fixtures in order and compares status, headers and bodies. JSON is compared
  structurally with numbers by exact value; ids and timestamps are masked; a recorded `REDACTED`
  matches any value. `--only`, `-H` and `--secret`. Exits 1 on any mismatch.
- Claude Code and Codex plugin with the go-anything skill.
- Examples: an Express 4 app and a Ruby WEBrick app, each ported in full and verified 14/14.
