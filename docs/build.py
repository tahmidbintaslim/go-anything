"""Builds docs/index.html from index.template.html and proof.json.

proof.json holds real requests recorded from examples/todos/legacy and the real responses
of the fixed and buggy Go ports, as captured by go-anything verify. Run: python3 docs/build.py

The replay demo's first state (first request, fixed port) is also written as static markup,
so it reads without script. The page's script then redraws the same thing.
"""
import html
import json
import pathlib
import re

here = pathlib.Path(__file__).parent
proof = json.loads((here / "proof.json").read_text())
page = (here / "index.template.html").read_text()
assert "__PROOF__" in page

# Same masks as the page's script.
MASKS = [r"[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}",
         r"\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:?\d{2})?"]


def esc(text):
    return html.escape(text, quote=False)


def pretty(response):
    return json.dumps(json.loads(response["body"]), indent=2, sort_keys=True, ensure_ascii=False)


def masked(text, repl):
    for mask in MASKS:
        text = re.sub(mask, repl, text)
    return text


def block(response):
    body = masked(esc(pretty(response)), lambda m: f'<span class="mask">{m[0]}</span>')
    return f'<span class="meta">{response["status"]} · {esc(response["type"])}</span>\n\n{body}'


first = proof[0]
want, got = first["want"], first["go"]["fixed"]
# The static copy draws no mismatch, request body or redirect, so the first recording must have none.
assert masked(pretty(want), "") == masked(pretty(got), "")
assert first["line"] == "GET /api/todos/1"
assert not first["reqBody"] and not want["location"] and not got["location"]
verdict = (f'<span class="dim">$ go-anything verify --target http://localhost:8080</span>\n'
           f'<span class="ok">ok</span>    GET    /api/todos/{{id}}    Go\n\n'
           f'<span class="dim">whole recording: 14/14 fixtures matched, exit 0</span>')
for slot, value in [("__REQLINE__", esc(first["line"])), ("__WANT__", block(want)),
                    ("__GOT__", block(got)), ("__VERDICT__", verdict)]:
    assert slot in page
    page = page.replace(slot, value)
# </ is escaped so recorded bodies can never close the script tag
data = json.dumps(proof, separators=(",", ":")).replace("</", "<\\/")
(here / "index.html").write_text(page.replace("__PROOF__", data))
print("wrote docs/index.html")
