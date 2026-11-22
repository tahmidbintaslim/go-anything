# Example: Express todos app → Go, verified

A small but real Express 4 app (JSON API, gzip, cookies, form login, bearer auth,
redirects, binary responses) recorded with `go-anything`, then ported to Go in full.
The Go port passes every recorded fixture:

```
$ go-anything verify --target http://localhost:8080 -H "Authorization: Bearer test" --secret password=hunter2
14/14 fixtures matched
```

- `legacy/app.js`: the original Express app (`cluster.js` runs it on every core).
- `goport/`: the Go port (standard library only) and the recorded fixtures in `goport/.go-anything/`.
- `bench.sh`: the benchmark below. Run it yourself: `./bench.sh 10s 64`.

## Results

Two runs on the same 4-CPU Linux VM, Node v22.23.5, Go 1.27.4, 64 connections, 10 s per
endpoint, no compression. The load generator ran on the same machine, which caps every
server, so compare ratios rather than absolute numbers. Run 2:

| Server | Endpoint | req/s | p50 ms | p99 ms |
|---|---|---|---|---|
| Express (1 process) | GET /api/todos/1 | 7,061 | 8.5 | 19.6 |
| Express (1 process) | GET /api/todos?done=true | 7,051 | 8.7 | 19.7 |
| Express (1 process) | POST /api/todos | 6,053 | 10.2 | 23.1 |
| Express (cluster, 4 workers) | GET /api/todos/1 | 19,978 | 2.4 | 13.9 |
| Express (cluster, 4 workers) | GET /api/todos?done=true | 21,168 | 2.3 | 12.4 |
| Express (cluster, 4 workers) | POST /api/todos | 15,773 | 3.1 | 16.4 |
| **Go port** | GET /api/todos/1 | **57,432** | **0.9** | **4.8** |
| **Go port** | GET /api/todos?done=true | **53,925** | **0.9** | **5.0** |
| **Go port** | POST /api/todos | **51,396** | **0.9** | **6.0** |

| | Express (1 process) | Express (cluster, 4) | Go port |
|---|---|---|---|
| Startup to first response | 113–138 ms | 163–203 ms | 8–11 ms |
| Idle memory (RSS) | 55 MB | 257 MB | 7–8 MB |
| Deployable size | 4.7 MB node_modules + 118 MB Node runtime | same | one 8.7 MB static binary |

Across both runs the Go port served **7–11x** the requests of a single Express process
and **2.6–4.2x** Express clustered across all cores, with p99 latency of 5–6 ms versus
14–40 ms. Express varied by about 30% between runs, the Go port by under 5%.

What these numbers do not show: this app keeps its data in memory. In an app that waits on
a database, the database often dominates and the gap narrows. Measure your own app the
same way: record it, port it, verify it, then run `bench.sh` against both.
