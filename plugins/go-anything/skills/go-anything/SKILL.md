---
name: go-anything
description: Port a legacy HTTP server (Node/Express, PHP, Python, Ruby or any stack) to Go one route at a time with recorded parity checks. Use when the user wants to rewrite, migrate or port a web app or API to Go, or to prove a Go handler responds exactly like an existing endpoint.
license: MIT
compatibility: Installing the go-anything CLI with go install requires Go 1.24.7+; use a current, patched Go release. The workflow needs a running copy of the legacy app.
metadata:
  version: "0.2.0"
  homepage: https://github.com/tahmidbintaslim/go-anything
---

# go-anything: port an HTTP app to Go, route by route

go-anything records real traffic from the legacy app, scaffolds a Go front door that
proxies every route not yet ported, and replays the recording against the Go app. A
route is done only when `go-anything verify` exits 0.

## What it runs and touches

- `go install` downloads the CLI from the Go module proxy. Nothing else leaves the machine.
- `record` is a local proxy (127.0.0.1:9000) to the legacy app. It writes request/response
  pairs to `.go-anything/fixtures/`, replacing auth headers, cookies and password/token
  fields with `REDACTED`. Fixtures can still hold personal data from the traffic: record
  against staging or test data, and ask the user before committing fixtures.
- `verify` sends the recorded requests to the target URL you give it.

## Setup (once per project)

1. Check the CLI: `go-anything -h`. If it is missing, ask the user, then run
   `go install github.com/tahmidbintaslim/go-anything@v0.2.0` (binary lands in `$(go env GOPATH)/bin`).
2. Ask the user for the legacy app's URL (for example `http://localhost:8000`) and confirm it is running.
3. In an empty directory for the Go app: `go-anything init --legacy <legacy URL>`.
   This writes `main.go`, `routes.go`, `AGENTS.md`/`CLAUDE.md` and `.go-anything/config.json`,
   and never overwrites existing files.
4. Recording needs real traffic. Start `go-anything record --target <legacy URL>` and ask the
   user to exercise the app through `http://127.0.0.1:9000` (browser, test suite, or curl).
   Stop it with Ctrl-C when the routes to port have been covered.
5. Baseline: `go-anything verify --target <legacy URL>` must pass against the legacy app
   itself. Fix mismatches with masks in `.go-anything/config.json` only after confirming the
   field really changes on every request.

## The porting loop (one route at a time)

1. Pick one unported route. Read its fixtures for inputs, status, `Content-Type` and body.
2. Register it in `routes.go` with its method (`mux.HandleFunc("GET /api/todos/{id}", ...)`),
   handler in its own file. Use `GET /{$}` for the root so other paths still reach legacy.
3. `go build -o app . && ./app &` (front door on :8080; the legacy app must be running).
4. `go-anything verify --target http://localhost:8080 --only /that/route --ported`
   (`--ported` fails if the legacy app, not Go, answered).
5. Start the next route only after exit 0, then run `verify` without `--only` for regressions.

## Rules

- Never edit fixtures to make verify pass.
- Writes (POST/PUT/DELETE) replay in recorded order: reset the legacy app's data to its
  record-time state before each verify run, or failures will be about state, not code.
- Auth: verify replays the recorded login and carries its cookies and tokens; give it the
  password with `--secret password=<test password>`. A token no response returned needs
  `-H "Authorization: Bearer <test token>"`. Ask the user for test credentials; never guess.
- A port that needs data the legacy app holds must read the same database.
- Standard library first.

## Example prompts

- "Port the GET routes of my Express API at localhost:3000 to Go and prove they match."
- "Record my PHP app on :8000 and set up a Go front door so we can migrate it gradually."
- "go-anything verify fails on /api/users; fix the Go handler until it passes."
