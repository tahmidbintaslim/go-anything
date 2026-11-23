# Example: Ruby (WEBrick) notes API → Go, verified

A small Ruby 3.3 API on WEBrick (JSON CRUD, query filters, UUIDs, timestamps, a redirect)
recorded with `go-anything`, then ported to Go in full. The port passes every recorded
request, and so does the Go front door with no routes ported (pure pass-through):

```
ruby vs itself:            14/14 fixtures matched
front door, 0 routes:      14/14 fixtures matched
full Go port:              14/14 fixtures matched
```

- `legacy/server.rb`: the original app. Run it with `bundle install && PORT=8300 ruby server.rb`.
- `goport/`: the scaffold from `go-anything init` plus `notes.go`, and the recorded fixtures in
  `goport/.go-anything/`. Run `go build -o app . && ADDR=127.0.0.1:8080 ./app`, then
  `go-anything verify --target http://127.0.0.1:8080` with the Ruby app running (restart it
  first: writes replay in recorded order).

## What the port had to match

The recording made each of these visible; none of them is in the Ruby source as a feature.

- **Ruby writes `1.0`, Go writes `1`.** verify compares JSON numbers by exact value, so these
  match without a custom encoder.
- **WEBrick's `mount_proc` serves only GET, HEAD and POST.** The app's `DELETE` branch never
  runs: WEBrick answers `DELETE` and `PATCH` with its own HTML 405 page, including the
  server's host. The port reproduces that page.
- **`GET /api/notes/abc` lists all notes**, because the id regex fails and the code falls
  through to the list branch.
- **The redirect has no `Content-Type`.** Go's `net/http` sniffs one by default; the handler
  sets `Header()["Content-Type"] = nil` to match.
- **The redirect body ends with a newline.** verify caught that one byte on the first run.

Testing this app also found two bugs in go-anything itself, both fixed in v0.1.0: bodies
that echo the request's Host (like WEBrick's error page) changed between record and replay,
and the proxies added a sniffed `Content-Type` to legacy responses that had none.
