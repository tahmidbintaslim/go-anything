"""Builds docs/index.html from index.template.html and proof.json.

proof.json holds real requests recorded from examples/todos/legacy and the real responses
of the fixed and buggy Go ports, as captured by go-anything verify. Run: python3 docs/build.py
"""
import json
import pathlib

here = pathlib.Path(__file__).parent
proof = json.loads((here / "proof.json").read_text())
page = (here / "index.template.html").read_text()
assert "__PROOF__" in page
# </ is escaped so recorded bodies can never close the script tag
data = json.dumps(proof, separators=(",", ":")).replace("</", "<\\/")
(here / "index.html").write_text(page.replace("__PROOF__", data))
print("wrote docs/index.html")
