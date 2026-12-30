<p align="center">
  <a href="https://go-anything.tahmid.space/">
    <img src="docs/icon.png" width="120" height="120" alt="go-anything">
  </a>
</p>

<h1 align="center">go-anything</h1>

<p align="center"><b>Move a legacy HTTP app to Go one route at a time, and prove each ported route answers exactly like the original. Free and open source, runs on your machine, no account.</b></p>

<p align="center">
  <a href="https://go-anything.tahmid.space/"><strong>Website</strong></a> ·
  <a href="https://go-anything.tahmid.space/reference.html">Reference</a> ·
  <a href="https://www.producthunt.com/posts/go-anything">Product Hunt</a> ·
  <a href="https://tahmid.space">More by Tahmid Rafi</a>
</p>

<p align="center">
<a href="https://github.com/tahmidbintaslim/go-anything/releases/latest"><img src="https://img.shields.io/github/v/release/tahmidbintaslim/go-anything?style=flat&colorA=111111&colorB=00718F&label=release" alt="Latest release"></a>
<a href="https://github.com/tahmidbintaslim/go-anything/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/tahmidbintaslim/go-anything/ci.yml?branch=main&style=flat&colorA=111111&label=ci" alt="CI"></a>
<a href="https://pkg.go.dev/github.com/tahmidbintaslim/go-anything"><img src="https://img.shields.io/badge/go-reference-111111?style=flat&colorA=111111&colorB=00718F" alt="Go reference"></a>
<a href="https://github.com/tahmidbintaslim/go-anything/stargazers"><img src="https://img.shields.io/github/stars/tahmidbintaslim/go-anything?style=flat&colorA=111111&colorB=00718F&label=stars" alt="GitHub stars"></a>
<a href="#license"><img src="https://img.shields.io/badge/license-MIT-111111?style=flat&colorA=111111&colorB=00718F" alt="MIT license"></a>
</p>

> go-anything has no translator inside. You, or your coding agent, write the Go. go-anything records
> what the old app answers, puts a Go front door in front of it, and only calls a route done when
> every recorded request gets the same answer from Go.

<p align="center">
  <img src="docs/demo.gif" width="880" alt="go-anything demo: records a small app, catches a port that renamed a JSON field, then passes the fixed one">
</p>

**Contents:** [Why](#why) · [Install](#install) · [Try it](#try-it) · [Results](#results) · [Compared with](#compared-with-other-tools) · [Numbers](#numbers) · [How it works](#how-it-works) · [Coding agents](#coding-agents) · [Security and privacy](#security-and-privacy) · [Limits](#limits) · [License](#license)

## Why

Coding agents made rewriting cheap. The hard part is the question after: does the Go version
answer the same? Same status, same headers, same JSON, same edge cases.

- **Done means same answers, not "it compiles".** `verify` exits 0 only when every recorded
  request matches, and names the field path of every mismatch.
- **One route at a time.** The Go front door serves the routes you ported and proxies the rest to
  the old app, so you can deploy it on day one and switch the old app off when the last route passes.
- **Runs on your machine.** One static binary, standard library only, no telemetry, no account.
- **Checked on real stacks.** Express, PHP, Python and Ruby apps recorded and ported. See [Results](#results).

## Install

Paste this into your coding agent:

```text
Install go-anything with go install github.com/tahmidbintaslim/go-anything@latest. Record my app's traffic with go-anything record, run go-anything init, then port routes to Go one at a time until go-anything verify exits 0.
```

Or install it yourself:

```sh
go install github.com/tahmidbintaslim/go-anything@latest
```

Installing the CLI from source requires Go 1.24.7 or newer. Use a current, patched Go release.
The starter project created by `init` still targets Go 1.22.

No Go? Download the archive for macOS, Linux or Windows (Intel or ARM) from the
[latest release](https://github.com/tahmidbintaslim/go-anything/releases/latest), check it against `checksums.txt`, and put `go-anything` on
your `PATH`.

**Agents:** read [llms.txt](https://go-anything.tahmid.space/llms.txt) for the install steps, every command and the porting loop.

If your shell can't find `go-anything` after `go install`, add `$(go env GOPATH)/bin` to your `PATH`.

## Try it

See the whole loop first, on a small app built into the CLI. It records the app, catches a port with
a renamed JSON field, then passes the fixed one. Nothing to install or configure:

```sh
go run github.com/tahmidbintaslim/go-anything@latest demo
```

Then on your own app, running on port 8000 here:

```sh
mkdir goapp && cd goapp
go-anything init   --legacy http://localhost:8000   # Go front door + CLAUDE.md/AGENTS.md/.cursorrules
go-anything record --target http://localhost:8000   # now use your app at http://127.0.0.1:9000, Ctrl-C when done
go-anything verify --target http://localhost:8000   # the recording must pass against legacy itself
# port a route in routes.go, build, run on :8080, then:
go-anything verify --target http://localhost:8080 --only /api/search --ported
```

`verify` prints one line per route, every difference in the ones that fail, and how far the port is:

```text
FAIL GET /api/todos/1  (000004-GET-api-todos-1)
  body.completed: unexpected (got false)
  body.done: missing (expected false)

ok    GET    /api/todos         2/2    Go
FAIL  GET    /api/todos/{id}    1/4    Go
ok    GET    /me                1/1    legacy
...
11/14 fixtures matched
6 of 9 routes answered by Go
```

[Website](https://go-anything.tahmid.space/) · [Reference](https://go-anything.tahmid.space/reference.html) ·
[Install](https://go-anything.tahmid.space/install.html) ·
[json-server before and after](examples/json-server) · [Express example and benchmark](examples/todos) · [Ruby example](examples/notes-ruby)

## Results

Each row was run end to end: record live traffic, replay it against the original, then against a
Go port where one exists.

| Legacy stack | Result | What was covered |
|---|---|---|
| [Node 22, Express 4](examples/todos) | 14/14 ported | Full Go port: JSON, gzip, cookies, form login, bearer auth, redirects, binary, a 2^53 integer |
| [json-server 0.17.4](examples/json-server) | 174/174 ported | The whole npm package as a Go port, 48 routes; the saved `db.json` is byte for byte the same |
| Django | 10/10 replayed | Form login with a CSRF token and session cookie, pages behind the login, form posts |
| PHP 8.3, built-in server | 204/204 replayed | 200 requests recorded at 50 at a time with none lost; random ids, `date('c')`, `10.0` floats; one mask for session ids |
| Python 3.13, http.server | 3/3 ported | Record, verify against itself, then a Go port of the search route |
| Claude Code, headless | 3 routes ported | Given only the generated CLAUDE.md, it ported three routes to a passing verify without touching the recordings |
| [Ruby 3.3, WEBrick](examples/notes-ruby) | 14/14 ported | Full Go port, plus the front door passing all 14 through untouched; Ruby's `1.0` floats, WEBrick's HTML 405 page, a redirect with no `Content-Type` |

## Compared with other tools

| | go-anything | [Keploy](https://github.com/keploy/keploy) | [Diffy](https://github.com/opendiffy/diffy) | [GoReplay](https://github.com/probelabs/goreplay) |
|---|---|---|---|---|
| Made for | Porting an app to Go, one route at a time | Regression tests from recorded traffic | Comparing two versions of a service on live requests | Replaying live traffic for load tests and shadowing |
| How it listens | A proxy on your machine | eBPF on Linux, user-space hooks on macOS and Windows | A proxy in front of three running copies | Packet capture on the network interface |
| Compares answers | With the recording | With the recording | New version against two copies of the old one | Only with middleware you write |
| Runs the port next to the old app | Yes, `init` writes the front door | No | No | No |
| Fields that change every run | UUIDs and timestamps masked, you add the rest | Found by replaying once | Found by comparing the two old copies | Up to your middleware |
| Fakes the database | No | Yes | No | No |
| Licence | MIT | Apache 2.0 | CC BY-NC-ND 4.0 | LGPL 3.0, paid Pro version |

[Rust Anything](https://github.com/erkamyaman/rust-anything) is the closest tool: it ports apps, libraries
and command line tools to Rust and checks them against the original. It is MIT with a paid Pro version.
Pick it when you want Rust, or when you are porting something other than a web app or API.

Pick Keploy to keep your stack and test without a live database, Diffy when you can run three copies
on real traffic, GoReplay to put production load on a test server. Read from each project's docs on
30 December 2026.

## Numbers

[`examples/json-server`](examples/json-server) is a real npm package, json-server 0.17.4, ported to Go.
Both versions answer all 174 recorded requests the same way. Measured on one 4-CPU machine, 50 connections:

| | json-server | Go port |
|---|---|---|
| Read one record, req/s | 6,353 | **57,237** |
| Filter and sort 1,000 records, req/s | 866 | **8,205** |
| Save a record, req/s | 1,128 | 1,353 |
| Memory after load | 182 MB | **17 MB** |
| First answer after start | 169 ms | **14 ms** |

Saving barely gains, because both rewrite the whole file each time; on one core the Go port is slower
at it (862 req/s).

[`examples/todos`](examples/todos) is an Express 4 app ported in full to Go and verified
on all 14 recorded requests, then load-tested on the same 4-CPU machine:

| | Express, 1 process | Express, cluster of 4 | Go port |
|---|---|---|---|
| `GET /api/todos/1` req/s | 7,061 | 19,978 | **57,432** |
| p99 latency | 19.6 ms | 13.9 ms | **4.8 ms** |
| Idle memory | 55 MB | 257 MB | **8 MB** |
| Startup | 113 ms | 163 ms | **11 ms** |

Across all endpoints and two runs, Go served 7.6–14.7x one Express process and 2.5–4.2x a
full cluster (4.4–13.1x and 3.1–5.1x on a MacBook Pro). The app keeps
data in memory, so an app that waits on a database will see a smaller gap. Run
[`bench.sh`](examples/todos/bench.sh) to reproduce, then measure your own app the same way.

## How it works

- **record**: a reverse proxy that saves every request/response pair to
  `.go-anything/fixtures/NNNNNN-METHOD-path.json`, numbered in completion order.
- **init**: a Go 1.22 `ServeMux`. Routes you register run in Go, and `/` falls through
  to `httputil.ReverseProxy` to the legacy app. Deploy it in front of the legacy app
  on day one.
- **verify**: replays fixtures in order. It compares status, `compare_headers`, and
  body (JSON compared structurally, with every differing path reported). It signs in with
  the recorded login and carries cookies, CSRF tokens and access tokens to later requests, and
  exits 1 on any mismatch. Rules live in `.go-anything/config.json`:
  `masks` (regexes, UUID and ISO-timestamp by default), `ignore_json_keys`,
  `compare_headers`.

## Architecture

![go-anything architecture: record, init, verify and the Go front door](docs/architecture.svg)

Source: [`docs/architecture.excalidraw`](docs/architecture.excalidraw) (open it at [excalidraw.com](https://excalidraw.com)).

## Coding agents

`init` writes the porting loop into `CLAUDE.md`, `AGENTS.md` and `.cursorrules`. The agent
ports one route, runs `verify`, and moves on only when it exits 0. To install it as a skill:

```sh
claude plugin marketplace add tahmidbintaslim/go-anything   # Claude Code
claude plugin install go-anything@go-anything
codex plugin marketplace add tahmidbintaslim/go-anything    # Codex
codex plugin add go-anything@go-anything
```

## Security and privacy

- `record` listens on 127.0.0.1:9000 and writes traffic to `.go-anything/fixtures/` on
  your machine (files mode 0600). Fixtures can contain personal data from the traffic you
  send through it; review them before committing.
- `verify` sends recorded requests only to the `--target` you give it.
- No telemetry. The only network access besides your own apps is `go install` fetching
  the module.

## Limits

- It only proves parity for the traffic you recorded.
- Writes (POST/PUT/DELETE) replay in order, so reset the legacy database before each
  verify run.
- Side effects such as emails, queues and outbound HTTP are not recorded yet.
- `record` replaces secrets with `REDACTED`: `Authorization`, `Cookie`, `Set-Cookie`,
  `X-Api-Key` and similar headers, plus `password`, `token`, `access_token`, `api_key`,
  `secret` and similar fields in JSON and form bodies (`--keep-secrets` turns this off).
  On replay a `REDACTED` response field matches any value. Give `verify` the test password
  with `--secret password=test-pass`; cookies and tokens the login returns are carried on for you.
  A token no response returned goes in `-H "Authorization: Bearer test"` (both repeatable). Secrets in other places (URLs, HTML, custom field
  names) are not caught, so record against staging.
- An absolute `Location` pointing at the app itself is compared as a relative path.
  Hosts inside bodies are compared as-is, and absolute links in a page lead the browser out of the
  recording proxy (`record` warns when it sees one).
- One signed-in user per recording. For two users, record each into its own `--dir`.
- WebSocket traffic is not compared.

## Support

<p align="center">
  <a href="https://buymeacoffee.com/09071998"><img src="https://img.shields.io/badge/Buy_me_a_coffee-%E2%98%95-FFDD00?style=for-the-badge&logo=buymeacoffee&logoColor=black" alt="Buy me a coffee"></a>
</p>

## License

Licensed under [MIT](./LICENSE). Ports and generated code in your repository are yours.

Unless you explicitly state otherwise, any contribution you intentionally submit for inclusion in
go-anything is licensed under MIT, without any additional terms or conditions.

## Community

Bugs and requests in [issues](https://github.com/tahmidbintaslim/go-anything/issues). Want to help? Read [CONTRIBUTING.md](./CONTRIBUTING.md).
Security problems go through [SECURITY.md](./SECURITY.md), and everyone follows the
[code of conduct](./CODE_OF_CONDUCT.md).

---

<sub>Built by <a href="https://tahmid.space">Tahmid Rafi</a>. Other projects: <a href="https://tapas.tahmid.space">Tapas UI</a> · <a href="https://sorbet.tahmid.space">Sorbet UI</a> · <a href="https://umlstudio.tahmid.space">UML Studio</a> · <a href="https://github.com/tahmidbintaslim">all repos</a></sub>
