# Changelog

## Unreleased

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
