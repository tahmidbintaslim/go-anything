#!/usr/bin/env bash
# Benchmarks the legacy Express app against its verified Go port.
# Needs: node, go, hey (go install github.com/rakyll/hey@v0.1.4).
# Load generator and server share the machine, so absolute numbers are a floor;
# compare the ratios. Usage: ./bench.sh [duration] [concurrency]
set -euo pipefail
cd "$(dirname "$0")"
DUR=${1:-10s} C=${2:-64} PORT=8200 URL=http://127.0.0.1:8200
(cd goport && go build -o /tmp/todos-go .)
(cd legacy && [ -d node_modules ] || npm ci --silent 2>/dev/null || npm install --silent)

rss_mb() { # resident memory of a process and its children, in MB
  local pids; pids=$(pgrep -P "$1" | tr '\n' ' ')
  ps -o rss= -p "$1" $pids | awk '{s+=$1} END {printf "%.0f", s/1024}'
}
now_ms() { perl -MTime::HiRes=time -e 'printf "%d", time*1000'; } # date +%N is GNU-only
wait_up() { local t0; t0=$(now_ms); until curl -fs "$URL/api/todos/1" >/dev/null; do sleep 0.01; done; echo $(( $(now_ms) - t0 )); }
CPUS=$(getconf _NPROCESSORS_ONLN)
run() { # name, endpoint label, hey args...
  local out; out=$(hey -z "$DUR" -c "$C" -disable-compression "${@:3}")
  printf "| %s | %s | %s | %s | %s |\n" "$1" "$2" \
    "$(awk '/Requests\/sec/ {printf "%.0f", $2}' <<<"$out")" \
    "$(awk '/ 50% in/ {printf "%.2f", $3*1000}' <<<"$out")" \
    "$(awk '/ 99% in/ {printf "%.2f", $3*1000}' <<<"$out")"
}
bench() { # name, start command
  local name=$1; shift
  "$@" >/dev/null 2>&1 & local pid=$!
  local start_ms; start_ms=$(wait_up)
  local idle; idle=$(rss_mb $pid)
  hey -z 2s -c "$C" "$URL/api/todos/1" >/dev/null # warm up (JIT, pools)
  run "$name" "GET /api/todos/1" "$URL/api/todos/1"
  run "$name" "GET /api/todos?done=true" "$URL/api/todos?done=true"
  run "$name" "POST /api/todos" -m POST -T application/json -d '{"title":"bench"}' "$URL/api/todos"
  echo "| $name | startup ${start_ms} ms, idle RSS ${idle} MB, RSS after load $(rss_mb $pid) MB | | | |"
  pkill -P $pid 2>/dev/null || true; kill $pid; wait $pid 2>/dev/null || true; sleep 0.5
}

echo "$(uname -sm), ${CPUS} CPUs, node $(node -v), $(go version | awk '{print $3}'), ${DUR} per run, ${C} connections"
echo
echo "| Server | Endpoint | req/s | p50 ms | p99 ms |"
echo "|---|---|---|---|---|"
bench "Express (1 process)" env PORT=$PORT node legacy/app.js
bench "Express (cluster, ${CPUS} workers)" env PORT=$PORT node legacy/cluster.js
bench "Go port" env ADDR=127.0.0.1:$PORT /tmp/todos-go
