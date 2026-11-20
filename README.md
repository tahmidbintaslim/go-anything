# go-anything

Move a legacy HTTP app (PHP, Node, Python, Ruby, anything) to Go one route at a time,
and prove each ported route answers exactly like the original.

```sh
go install go-anything@latest   # replace with your module path once published
```

```sh
mkdir goapp && cd goapp
go-anything init   --legacy http://localhost:8000   # Go front door + CLAUDE.md/AGENTS.md/.cursorrules
go-anything record --target http://localhost:8000   # proxy on :9000; send real traffic through it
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

## Limits

- It only proves parity for the traffic you recorded.
- Writes (POST/PUT/DELETE) replay in order, so reset the legacy database before each
  verify run.
- Side effects such as emails, queues and outbound HTTP are not recorded yet.
- `record` replaces `Authorization`, `Cookie`, `Set-Cookie`, `X-Api-Key` and similar
  headers with `REDACTED` (`--keep-secrets` turns this off). Give `verify` test
  credentials with `-H "Authorization: Bearer test"`. Bodies are not redacted, so
  login forms and tokens in JSON land on disk. Record against staging.
