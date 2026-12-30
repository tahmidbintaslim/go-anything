#!/usr/bin/env bash
# Benchmarks the real json-server against its verified Go port. Run ./check.sh first.
# Needs: node, npm, go, hey (go install github.com/rakyll/hey@v0.1.4).
# The load generator shares the machine, so compare the ratios, not the absolute numbers.
# Each cell is the median of 3 rounds. Usage: ./bench.sh [duration] [connections]
set -euo pipefail
cd "$(dirname "$0")"
DUR=${1:-3s} C=${2:-50} PORT=8410 URL=http://127.0.0.1:8410
work=$(mktemp -d) pid=
trap 'kill $pid 2>/dev/null || true; rm -rf "$work"' EXIT
[ -d legacy/node_modules ] || (cd legacy && npm ci --ignore-scripts --silent)
(cd goport && go build -trimpath -ldflags '-s -w' -o "$work/json-server-go" .)
node -e '
const db = JSON.parse(require("fs").readFileSync("db.json")), words = "slow fast blue river stone paper light".split(" ")
db.items = Array.from({length: 1000}, (_, i) => ({id: i + 1, title: words[i % 7] + " " + words[i % 5], views: i * 37 % 1000, postId: i % 5 + 1}))
db.log = []
console.log(JSON.stringify(db, null, 2))' >"$work/seed.json"

now_ms() { perl -MTime::HiRes=time -e 'printf "%d", time*1000'; }
rss_mb() { ps -o rss= -p "$pid" | awk '{printf "%.0f", $1/1024}'; }
median() { sort -n | awk '{v[NR]=$1} END {print v[int((NR+1)/2)]}'; }
start() { # node|go|go1, prints nothing; sets pid and began
  cp "$work/seed.json" "$work/db.json"
  began=$(now_ms)
  case $1 in
    node) node legacy/node_modules/json-server/lib/cli/bin.js "$work/db.json" --quiet --host 127.0.0.1 --port $PORT </dev/null >/dev/null 2>&1 & ;;
    go) "$work/json-server-go" --host 127.0.0.1 --port $PORT "$work/db.json" >/dev/null 2>&1 & ;;
    go1) GOMAXPROCS=1 "$work/json-server-go" --host 127.0.0.1 --port $PORT "$work/db.json" >/dev/null 2>&1 & ;;
  esac
  pid=$!
  until curl -fs -o /dev/null "$URL/posts/1"; do sleep 0.005; done
}
stop() { kill "$pid"; wait "$pid" 2>/dev/null || true; }
load() { hey -c "$C" -disable-compression "$@" >"$work/out"; grep -q 'Status code' "$work/out" && ! grep -qE '\[[45][0-9]{2}\].*responses|Error distribution' "$work/out" || { cat "$work/out" >&2; exit 1; }; }

names=("GET /posts/1" "GET /posts?_embed=comments" "GET /items?views_gte=500&_sort=views&_limit=20" "POST /log")
echo "$(uname -sm), $(getconf _NPROCESSORS_ONLN) CPUs, node $(node -v), $(go version | awk '{print $3}'), $DUR per run, $C connections"
for who in node go go1; do
  for round in 1 2 3; do
    start $who; echo $(($(now_ms) - began)) >>"$work/$who.start"; (rss_mb; echo) >>"$work/$who.idle"
    load -z 1s "$URL/posts/1" # warm up
    for i in 0 1 2; do
      load -z "$DUR" "$URL${names[i]#GET }"
      awk '/Requests\/sec/ {print $2}' "$work/out" >>"$work/$who.$i"; awk '/ 99% in/ {print $3*1000}' "$work/out" >>"$work/$who.$i.p99"
    done
    load -n 2000 -m POST -T application/json -d '{"title":"bench"}' "$URL/log"
    awk '/Requests\/sec/ {print $2}' "$work/out" >>"$work/$who.3"; awk '/ 99% in/ {print $3*1000}' "$work/out" >>"$work/$who.3.p99"
    (rss_mb; echo) >>"$work/$who.rss"
    stop
  done
done
cell() { [ -f "$work/$1" ] && grep . "$work/$1" | median; }
echo; echo "| Request | json-server req/s (p99 ms) | Go port req/s (p99 ms) | Go port on one core req/s (p99 ms) |"; echo "|---|---|---|---|"
for i in 0 1 2 3; do
  printf '| `%s` |' "${names[i]}"
  for who in node go go1; do printf ' %.0f (%.1f) |' "$(cell $who.$i)" "$(cell $who.$i.p99)"; done; echo
done
for f in start:"First answer, ms" idle:"Memory at rest, MB" rss:"Memory after load, MB"; do
  printf '| %s |' "${f#*:}"; for who in node go go1; do printf ' %s |' "$(cell $who.${f%%:*})"; done; echo
done
echo "| On disk, MB | $(du -sm legacy/node_modules | cut -f1) + Node.js | $(du -m "$work/json-server-go" | cut -f1) | same file |"
