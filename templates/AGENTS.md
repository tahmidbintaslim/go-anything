# Porting this app to Go with go-anything

This is a Go front door. Routes registered in `routes.go` run in Go; every other
request is proxied to the legacy app at `LEGACY_URL` ({{LEGACY_URL}}).
`.go-anything/fixtures/` holds recorded real traffic: each file is one request and
the exact response the legacy app gave.

## The loop

1. Pick ONE route that is not ported yet. Read its fixtures to learn the inputs and
   the exact status, `Content-Type` and body it must return.
2. Port it to Go: register it in `routes.go` with its method (`"GET /api/search"`),
   handler code in its own file.
3. Build and start the front door (the legacy app must be running too):
   `go build -o app . && ./app &`
4. `go-anything verify --target http://localhost:8080 --only /that/route --ported`
   (`--only` matches whole path segments: `/api/todos` covers `/api/todos/1`, `/` is only the root;
   `--ported` fails if the legacy app, not your Go code, answered)
5. Do not start another route until verify exits 0. Then run `go-anything verify`
   with no `--only` to catch regressions in the routes already ported. Its last line,
   `N of M routes answered by Go`, is the progress of the whole port.

## Rules

- Never edit fixtures to make verify pass.
- If a field is truly nondeterministic (ids, timestamps, random tokens), add a
  regex to `masks` or a key to `ignore_json_keys` in `.go-anything/config.json`,
  and say which and why. First confirm it: verify against the legacy app itself
  (`--target {{LEGACY_URL}}`) shows the same mismatch.
- Routes that write (POST/PUT/DELETE) replay in recorded order: reset the legacy
  database to its state at record time before each verify run.
- Secrets in fixtures (auth headers, `password`/`token` fields) read `REDACTED`. A
  `REDACTED` response field matches any value. verify signs in by itself: it replays the
  recorded login and carries the new cookies, CSRF token and access token to later requests,
  also with `--only`. Give it the test password with `--secret password=<test password>`.
  Only a token that no recorded response returned needs `-H "Authorization: Bearer <test token>"`.
- Routes that share state (in-memory data, sessions) must move together: a Go GET cannot see
  what a legacy POST stored unless both use the same database.
- JSON numbers compare by exact value: `1` equals `1.0`, but big integers must match exactly.
- Standard library first. Add a dependency only when it saves real code.
