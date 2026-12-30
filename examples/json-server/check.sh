#!/usr/bin/env bash
# Records the real json-server answering requests.txt, then replays the recording against
# json-server itself and against the Go port. Needs: node, npm, go, curl.
set -euo pipefail
cd "$(dirname "$0")"
root=$(cd ../.. && pwd) work=$(mktemp -d) pid=
trap 'kill $pid 2>/dev/null || true; rm -rf "$work"' EXIT
[ -d legacy/node_modules ] || (cd legacy && npm ci --ignore-scripts --silent)
# npm dates files at install time; a fixed date keeps their ETag the same on every machine.
TZ=UTC touch -t 198510260815 legacy/node_modules/json-server/public/*
(cd "$root" && go build -o "$work/go-anything" .)
(cd goport && go build -o "$work/json-server-go" .)

up() { until curl -s -o /dev/null "http://127.0.0.1:$1/"; do sleep 0.05; done; }
start() { # node|go, always on fresh data
  [ -z "$pid" ] || { kill "$pid"; wait "$pid" 2>/dev/null || true; }
  cp db.json "$work/db.json"
  case $1 in
    node) node legacy/node_modules/json-server/lib/cli/bin.js "$work/db.json" --quiet --host 127.0.0.1 --port 8400 </dev/null 2>/dev/null & ;;
    go) "$work/json-server-go" --host 127.0.0.1 --port 8400 "$work/db.json" & ;;
  esac
  pid=$!
  up 8400
}
send() { # one line of requests.txt
  local line=$1 method path type body headers=() part
  IFS='|' read -ra part <<<"$line"
  read -r method path type body <<<"${part[0]}"
  for h in "${part[@]:1}"; do headers+=(-H "$(sed 's/^ *//; s/ *$//' <<<"$h")"); done
  [ "$type" = json ] && headers+=(-H 'Content-Type: application/json' --data-binary "$body")
  [ "$type" = form ] && headers+=(--data-binary "$body")
  [ "$method" = HEAD ] && headers+=(-I) || headers+=(-X "$method")
  curl -gsS -o /dev/null -H 'User-Agent: requests.txt' "${headers[@]}" "http://127.0.0.1:9000$path"
}

# A crash in json-server answers 500 with its own Node stack trace: compare status and first line.
errors() {
  local at=http://127.0.0.1:8400 out=(curl -gsS -w '\n%{http_code}\n')
  "${out[@]}" -H 'Content-Type: application/json' -d '{"id":2,"title":"Taken"}' $at/posts | sed -n '1p;$p'
  "${out[@]}" "$at/posts?title_like=[" | sed -n '1s/: Unterminated.*//;1p;$p' # V8's own wording, not json-server's
  "${out[@]}" "$at/posts?_expand=user" | sed -n '1p;$p'
}

start node
"$work/go-anything" record --target http://127.0.0.1:8400 --dir "$work/fixtures" 2>"$work/record.log" & rec=$!
until curl -s -o /dev/null http://127.0.0.1:9000/style.css; do sleep 0.05; done
rm -f "$work"/fixtures/*.json # the readiness probe above
while IFS= read -r line; do [[ -z $line || $line == \#* ]] || send "$line"; done <requests.txt
kill -INT $rec; wait $rec || true

verify() { "$work/go-anything" verify --target http://127.0.0.1:8400 --dir "$work/fixtures" --config config.json "$@"; }
start node; echo "json-server against its own recording:"; verify | tail -1
cp "$work/db.json" "$work/db-node.json"
errors >"$work/errors-node"
start go; echo "Go port:"; verify --ported
cmp "$work/db-node.json" "$work/db.json" && echo "db.json on disk is byte-identical after all writes"
errors | diff "$work/errors-node" - && echo "same 3 errors: $(grep -c ^500 "$work/errors-node") answers with status 500"
