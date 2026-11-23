# go-anything

Move a legacy HTTP app (Node, PHP, Python, Ruby, anything) to Go one route at a time,
and prove each ported route answers exactly like the original.

![go-anything recording an Express app, catching a renamed JSON field, then passing](docs/demo.gif)

```sh
go install github.com/tahmidbintaslim/go-anything@latest
```

[Website](https://tahmidbintaslim.github.io/go-anything/) ·
[Reference](https://tahmidbintaslim.github.io/go-anything/reference.html) ·
[Express example and benchmark](examples/todos) ·
[Ruby example](examples/notes-ruby)

```sh
mkdir goapp && cd goapp
go-anything init   --legacy http://localhost:8000   # Go front door + CLAUDE.md/AGENTS.md/.cursorrules
go-anything record --target http://localhost:8000   # proxy on 127.0.0.1:9000; send real traffic through it
go-anything verify --target http://localhost:8000   # the recording must pass against legacy itself
# port a route in routes.go, build, run on :8080, then:
go-anything verify --target http://localhost:8080 --only /api/search
```

- **record**: a reverse proxy that saves every request/response pair to
  `.go-anything/fixtures/NNNNNN-METHOD-path.json`, numbered in completion order.
- **init**: a Go 1.22 `ServeMux`. Routes you register run in Go, and `/` falls through
  to `httputil.ReverseProxy` to the legacy app. Deploy it in front of the legacy app
  on day one.
- **verify**: replays fixtures in order. It compares status, `compare_headers`, and
  body (JSON compared structurally, with the first differing path reported). It lists
  every failure and exits 1 on any mismatch. Rules live in `.go-anything/config.json`:
  `masks` (regexes, UUID and ISO-timestamp by default), `ignore_json_keys`,
  `compare_headers`.

## Numbers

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

## Coding agents

`init` writes the porting loop into `CLAUDE.md`, `AGENTS.md` and `.cursorrules`. The agent
ports one route, runs `verify`, and moves on only when it exits 0. To install it as a skill:

```sh
claude plugin marketplace add tahmidbintaslim/go-anything   # Claude Code
claude plugin install go-anything@go-anything
codex plugin marketplace add tahmidbintaslim/go-anything    # Codex
```

## Data and network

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
  On replay a `REDACTED` response field matches any value. Give `verify` test values
  for redacted request fields with `--secret password=test-pass` and test credentials
  with `-H "Authorization: Bearer test"` (both repeatable). Secrets in other places (URLs, HTML, custom field
  names) are not caught, so record against staging.
- An absolute `Location` pointing at the app itself is compared as a relative path.
  Hosts inside bodies are compared as-is.

## License

MIT. See [LICENSE](LICENSE).
