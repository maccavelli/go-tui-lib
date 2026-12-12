#!/usr/bin/env python3
"""Checks that the Go version pins of this repository agree
(docs/decisions/0033-MADR-raise-go-line-to-1-27-5.md S23, S24).

Pins mode (the default; `make go-pin-check` and CI run it) reads the `go`
line of go.mod and asserts that go.work, the xtermparity xterm.mod and the
frameworks go.mod.tmpl name the same version, that none of those four files
has a `toolchain` line, that every workflow's `go-version-file` is go.work
(a trailing `#` comment is allowed) and that no workflow has a `go-version`
key at all. It reads no prose.

--docs adds the four documentation statements (AGENTS.md "Requires Go" and
its API convention on the toolchain floor, README.md, docs/architecture.md).
It is run by path, never by CI or a make target.

Exit 0 clean, 1 a finding printed as FILE:LINE: CATEGORY (never the text
found), 2 a usage error or an unreadable input. Standard library only
(docs/decisions/0017-MADR-python-repository-scripts.md).
"""

import argparse
import os
import re
import sys

GO_MOD = "go.mod"
PIN_FILES = (
    "go.work",
    "lineedit/testdata/xtermparity/xterm.mod",
    "testdata/frameworks/go.mod.tmpl",
)
WORKFLOWS = ".github/workflows"

GO_LINE = re.compile(r"^go\s+(\S+)\s*$")
TOOLCHAIN_LINE = re.compile(r"^toolchain\b")
VERSION_FILE = re.compile(r"^\s*(?:-\s+)?go-version-file:\s*([^\s#]+)\s*(?:#.*)?$")
VERSION_KEY = re.compile(r"^\s*(?:-\s+)?go-version:")
TOKEN = re.compile(r"(?<![\w.])go ?(\d+\.\d+\.\d+)(?!\w|\.\d)")
VERSION = r"(\d+\.\d+\.\d+)"
# (file, pattern with one group for the version). The pattern is searched
# over the whole text, so a statement may wrap across lines.
DOC_STATEMENTS = (
    ("AGENTS.md", re.compile(r"Requires Go " + VERSION)),
    ("AGENTS.md", re.compile(r"today\s+" + VERSION + r"\s+\(")),
    ("README.md", re.compile(r"\*\*Go " + VERSION + r"\*\* is required")),
    ("docs/architecture.md", re.compile(r"\*\*Go " + VERSION + r"\*\*, with no `toolchain` line")),
)


class InputError(Exception):
    """An input that cannot be read: exit 2."""


def read_lines(root, rel):
    path = os.path.join(root, *rel.split("/"))
    try:
        with open(path, encoding="utf-8", newline="") as f:
            return f.read().splitlines()
    except (OSError, UnicodeDecodeError) as exc:
        raise InputError(f"{rel}: unreadable ({type(exc).__name__})") from exc


def go_line(lines):
    """(line number, version) of the go directive, or None."""
    for n, line in enumerate(lines, 1):
        m = GO_LINE.match(line)
        if m:
            return n, m.group(1)
    return None


def pin_findings(root):
    out = []
    mod = read_lines(root, GO_MOD)
    want = go_line(mod)
    if want is None:
        raise InputError(f"{GO_MOD}: no go line")
    version = want[1]
    for rel, lines in [(GO_MOD, mod)] + [(rel, read_lines(root, rel)) for rel in PIN_FILES]:
        if rel != GO_MOD:
            got = go_line(lines)
            if got is None:
                out.append(f"{rel}:0: go-line")
            elif got[1] != version:
                out.append(f"{rel}:{got[0]}: go-line")
        for n, line in enumerate(lines, 1):
            if TOOLCHAIN_LINE.match(line):
                out.append(f"{rel}:{n}: toolchain-line")
        out += sweep(rel, lines, version, out)
    wf_dir = os.path.join(root, *WORKFLOWS.split("/"))
    try:
        names = sorted(n for n in os.listdir(wf_dir) if n.endswith((".yml", ".yaml")))
    except OSError as exc:
        raise InputError(f"{WORKFLOWS}: unreadable ({type(exc).__name__})") from exc
    for name in names:
        rel = f"{WORKFLOWS}/{name}"
        for n, line in enumerate(read_lines(root, rel), 1):
            if VERSION_KEY.match(line):
                out.append(f"{rel}:{n}: go-version-key")
                continue
            m = VERSION_FILE.match(line)
            if m and m.group(1).strip("'\"") != "go.work":
                out.append(f"{rel}:{n}: go-version-file")
        out += sweep(rel, read_lines(root, rel), version, out)
    return version, out


def sweep(rel, lines, version, reported):
    """A stray version token (`go 1.27.4` or `go1.27.4`, as in a toolchain
    line, GOTOOLCHAIN or GOVERSION) other than the pin, on a line no other
    finding names. A module version such as v1.26.3 has no `go` prefix and
    does not match."""
    out = []
    for n, line in enumerate(lines, 1):
        if f"{rel}:{n}:" in " ".join(r.rsplit(":", 1)[0] + ":" for r in reported):
            continue
        if any(m != version for m in TOKEN.findall(line)):
            out.append(f"{rel}:{n}: stray-version")
    return out


def doc_findings(root, version):
    out = []
    texts = {}
    for rel, pattern in DOC_STATEMENTS:
        if rel not in texts:
            texts[rel] = "\n".join(read_lines(root, rel))
        text = texts[rel]
        m = pattern.search(text)
        if m is None:
            out.append(f"{rel}:0: doc-missing")
        elif m.group(1) != version:
            out.append(f"{rel}:{text.count(chr(10), 0, m.start(1)) + 1}: doc-version")
    return out


def main(argv):
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--root", default=os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    parser.add_argument("--docs", action="store_true", help="also check the four documentation statements")
    try:
        args = parser.parse_args(argv)
    except SystemExit as exc:
        return 2 if exc.code else 0
    try:
        if not os.path.isdir(args.root):
            raise InputError("--root: not a directory")
        version, found = pin_findings(args.root)
        if args.docs:
            found += doc_findings(args.root, version)
    except InputError as exc:
        print(f"check-go-pin: {exc}", file=sys.stderr)
        return 2
    for line in found:
        print(line)
    print(f"check-go-pin: {len(found)} finding(s)")
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
