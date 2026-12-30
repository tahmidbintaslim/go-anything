# go-anything plugin

Agent skill for [go-anything](https://github.com/tahmidbintaslim/go-anything), a CLI that moves a
legacy HTTP app (Node, PHP, Python, Ruby or any stack) to Go one route at a time and proves each
ported route responds exactly like the original.

The skill teaches the agent the workflow: install the CLI with `go install`, scaffold a Go front
door with `go-anything init`, record real traffic with `go-anything record`, port one route at a
time, and only move on when `go-anything verify` exits 0.

## Data and network

- The only download is the CLI, fetched by `go install` from the Go module proxy.
- `record` runs a proxy on 127.0.0.1:9000 and writes traffic to `.go-anything/fixtures/` on your
  machine, with auth headers, cookies and password/token fields replaced by `REDACTED`.
- Nothing is collected or sent anywhere else. The plugin has no hooks, MCP servers or binaries.

## Install

Claude Code:

    claude plugin marketplace add tahmidbintaslim/go-anything
    claude plugin install go-anything@go-anything

Codex:

    codex plugin marketplace add tahmidbintaslim/go-anything
    codex plugin add go-anything@go-anything

License: MIT.
