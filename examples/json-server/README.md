# Example: json-server → Go, verified against the real package

[json-server](https://github.com/typicode/json-server) 0.17.4 turns one JSON file into a REST API. npm
counts about 300,000 downloads of the package a week (22 to 28 December 2026). `goport/` is the same
server in Go, standard library only, checked with go-anything against the original, unmodified package.

| Check | Result |
|---|---|
| Recorded requests that match, headers and `ETag` included | 174 of 174, on 48 routes |
| The database file on disk after all the writes | byte-identical |
| Requests that crash json-server | same status and message, 3 of 3 |

An `ETag` here is a hash of the body, so matching it means the JSON is the same byte for byte.

## Numbers

`./bench.sh`, 30 December 2026: 4 CPUs, Linux, Node 22.24, Go 1.27.5, 50 connections, median of 3 rounds.
The load generator runs on the same machine.

| | json-server | Go port | Go port on one core |
|---|---|---|---|
| `GET /posts/1`, requests a second | 6,353 | 57,237 | 46,964 |
| `GET /posts?_embed=comments` | 4,570 | 40,906 | 30,096 |
| Filter and sort 1,000 records | 866 | 8,205 | 2,510 |
| `POST /log`, saves the whole file each time | 1,128 | 1,353 | 862 |
| First answer after start | 169 ms | 14 ms | 13 ms |
| Memory at rest | 68 MB | 9 MB | 9 MB |
| Memory after load | 182 MB | 17 MB | 15 MB |
| On disk | 13 MB and Node.js | one 7 MB file | |

Read these with care:

- **Writes barely gain.** Both servers rewrite the whole file on every change, and that is most of the work.
  On one core the port is slower than Node.
- json-server runs on one core and keeps its data in memory, so it can't be spread over more processes.
- json-server waits 1 ms on purpose in some of its middleware. The port doesn't, which helps it most
  when few clients are connected.

## Run it

```sh
./check.sh   # records json-server, replays against it, then against the port
./bench.sh   # needs hey: go install github.com/rakyll/hey@v0.1.4
cd goport && go build -o json-server-go . && ./json-server-go --port 3000 ../db.json
```

`requests.txt` holds the requests. Add a line, run `./check.sh`, and see whether the port agrees.

## What the port had to match

None of these are in json-server's documentation:

- `?views_gte=10` compares text with a number the way JavaScript does, so `?views_gte=` matches too.
- A name no record has, such as `?colour=red`, is not a filter. You get every record.
- `/posts/1/comments` works for a post that doesn't exist, and for a parent that doesn't exist.
- `DELETE /users/1` also deletes records that point at a missing parent, even when it answers 404.
- `1e21` is saved as `1e+21`, `10.0` as `10`, and keys that look like numbers move to the front.

## What is left out

- `--watch`, `--routes`, `--middlewares`, `--static`, `--read-only`, `--id`, `--foreignKeySuffix`,
  `--delay`, snapshots, and `.js` or remote data files.
- Brotli. Go's standard library has gzip only.
- The order of a list sorted by a field that mixes numbers and text can differ. JavaScript has no
  consistent order for those.
- `_like` patterns with lookaround or backreferences, which Go's `regexp` doesn't have.

`goport/public/` is json-server's home page, MIT licensed; see `goport/LICENSE-json-server`. The plural
rules in `plural.go` come from [pluralize](https://github.com/plurals/pluralize), also MIT.
