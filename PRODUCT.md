# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

delegated: static HTML/CSS with no framework, no build step, served by Vercel from `docs/`.

## Users

The primary audience is developers who drive coding agents (Claude Code, Codex, Cursor) and have a legacy HTTP app (Express, PHP, Python, Ruby) they want moved to Go. They hand the porting work to the agent. They need a check the agent cannot fake, so "done" means "answers the same" and not "it compiles".

Secondary audiences:
- The agents themselves, which read `llms.txt` and the generated CLAUDE.md, AGENTS.md and .cursorrules files.
- Tech leads judging migration risk.

## Product Purpose

go-anything is a Go CLI with three commands:
- `record` saves real request/response pairs from the legacy app.
- `init` scaffolds a Go front door: ported routes run in Go and everything else is reverse-proxied to the old app.
- `verify` replays the recording against the Go port and exits 1 on any difference, naming the field path.

Success means a route is ported only when `verify` exits 0. The old app is switched off when the last route passes.

## Positioning

go-anything ports whole web apps, live: the Go front door ships on day one, proxies unported routes, and every ported route is proven against real recorded traffic. It is also the smallest tool for the job: one standard-library binary and three commands, with no runtimes or bridges to install.

A different, more mature project shares the name: go-anything.com, github.com/boracomet/go-anything. It ports functions and libraries across many languages. This product must never borrow its look, copy or claims. Its open question is whether to rename before launch.

## Operating Context

- Install: `go install github.com/tahmidbintaslim/go-anything@latest`, or release archives for macOS, Linux and Windows.
- A paste-into-agent prompt is the primary install path.
- `init` writes the porting loop into CLAUDE.md, AGENTS.md and .cursorrules.
- It is also a skill for Claude Code and Codex.
- Configuration lives in `.go-anything/config.json`: masks, `ignore_json_keys`, `compare_headers`.

## Capabilities and Constraints

- Parity is proven only for recorded traffic.
- Writes replay in order, so reset the database before each run.
- Side effects (email, queues, outbound HTTP) are not recorded.
- Secrets are redacted on record.
- No telemetry, no account, MIT license.
- The product is not an MCP server.

## Brand Commitments

- The name is go-anything, in lower case. The icon is in `docs/icon.svg` and `docs/icon.png`.
- The voice is plain, specific and unhyped: numbers with their caveats attached.
- It follows the conventions of erkamyaman/rust-anything (README structure, community files).
- The website is a category-standard developer-tool site (chosen over bolder directions), held to the craft of Linear, Vercel and Bun.

## Evidence on Hand

- Results table (README):
  - Express: 14/14 ported
  - PHP: 204/204 replayed
  - Python: 3/3 ported
  - Claude Code headless: 3 routes ported
  - Ruby: 14/14 ported
- Benchmark (`examples/todos/bench.sh`, 4-CPU machine): Go served 57,432 req/s against 7,061 for one Express process and 19,978 for a cluster of 4. p99 latency was 4.8 ms against 19.6 ms. Idle memory was 8 MB against 55 MB. Startup was 11 ms against 113 ms. The caveat is that data is held in memory, so a database-bound app sees a smaller gap.
- json-server 0.17.4, a real npm package, ported to Go (`examples/json-server`): 174/174 recorded requests answered the same across 48 routes; reads 57,237 req/s against 6,353, memory after load 17 MB against 182 MB, saves nearly equal.
- `docs/demo.gif`.
- No testimonials, users, customers, stars or press exist. Do not fabricate any.

## Product Principles

1. Prove, don't claim: every number links to how to reproduce it.
2. The agent writes Go; go-anything decides when it is done.
3. Ship on day one: the old app keeps serving everything that has not been ported.
4. Smallest thing that works: stdlib only, three commands.

## Accessibility & Inclusion

WCAG AA contrast, keyboard-reachable controls, and respect for `prefers-reduced-motion`.
