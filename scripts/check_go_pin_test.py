#!/usr/bin/env python3
"""Offline tests for check_go_pin.py, on throwaway trees in a temporary
directory, never in this one
(docs/decisions/0033-PLAN-raise-go-line-to-1-27-5.md Phase 1).

Each plant is a case: the clean tree passes, and a wrong go.mod line, a
wrong go.work line, a stray old version in xterm.mod, an added toolchain
line, a workflow with another go-version-file (also with a trailing comment)
and a workflow with a go-version key each fail with their
category on the right FILE:LINE. Under --docs a wrong statement fails the
same way, and without --docs it passes (pins mode reads no prose). The
--docs cases run on throwaway trees, so this test reads no prose of this
repository. CHECK_GO_PIN names the script under test (default
check_go_pin.py beside this file). An error inside a case is reported as
that case's FAIL, and the run goes on (0017-MADR item 3).
"""

import os
import shutil
import subprocess
import sys
import tempfile
import traceback

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SCRIPT = os.environ.get("CHECK_GO_PIN") or os.path.join(ROOT, "scripts", "check_go_pin.py")

GOOD = "1.27.5"
OLD = "1.27.4"

passed = 0
failed = 0


def check(name, want, got):
    global passed, failed
    if want == got:
        print(f"  ok   {name}", flush=True)
        passed += 1
    else:
        print(f"  FAIL {name}: want {want!r}, got {got!r}", flush=True)
        failed += 1


def case(title, fn, *args):
    """Run one case; an exception in it is its FAIL, and the run goes on."""
    global failed
    try:
        fn(*args)
    except Exception:  # noqa: BLE001 - every error is reported, by case
        last = traceback.format_exc().strip().splitlines()[-1]
        print(f"  FAIL {title}: the case stopped: {last}", flush=True)
        failed += 1


def files(**over):
    """The clean tree: name to text. over maps a name to replacement text,
    or None to leave the file out. Line numbers: go.mod 3, go.work 1,
    xterm.mod 6, go.mod.tmpl 3, ci.yml 3, AGENTS.md 2 and 4, README.md 2,
    architecture.md 2."""
    base = {
        "go.mod": f"module example.com/m\n\ngo {GOOD}\n",
        "go.work": f"go {GOOD}\n\nuse .\n",
        "lineedit/testdata/xtermparity/xterm.mod": f"module x\n\nrequire y v1\n\n\ngo {GOOD}\n",
        "testdata/frameworks/go.mod.tmpl": f"module t\n\ngo {GOOD}\n",
        ".github/workflows/ci.yml": (
            "jobs:\n  a:\n    steps:\n      - uses: actions/setup-go@x\n        with:\n"
            "          go-version-file: go.work\n"
        ),
        "AGENTS.md": (
            f"intro. Requires Go {GOOD}.\n"
            "text\n"
            f"11. **The toolchain floor.** The `go` line in each `go.mod`, today\n"
            f"    {GOOD} (`docs/decisions/0033-MADR-x.md`),\n"
            "    moves only by a record.\n"
        ),
        "README.md": f"# R\n- **Go {GOOD}** is required.\n",
        "docs/architecture.md": f"# A\n- **Go {GOOD}**, with no `toolchain` line.\n",
    }
    for name, text in over.items():
        name = name.replace("__", "/").replace("_dot_", ".")
        if text is None:
            base.pop(name, None)
        else:
            base[name] = text
    return base


def build(work, name, tree):
    directory = os.path.join(work, name)
    for rel, text in tree.items():
        path = os.path.join(directory, rel)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8", newline="") as f:
            f.write(text)
    os.makedirs(directory, exist_ok=True)
    return directory


def run(directory, *flags):
    r = subprocess.run([sys.executable, SCRIPT, "--root", directory, *flags], capture_output=True, check=False)
    out = (r.stdout + r.stderr).decode("utf-8", "replace").replace("\r\n", "\n")
    return r.returncode, out


def findings(out):
    return [line for line in out.split("\n") if line and not line.startswith("check-go-pin:")]


def plant(work, name, tree, want, *flags):
    """A broken tree exits 1 with exactly the wanted findings, and the
    output never holds the text found (the old version)."""
    code, out = run(build(work, name, tree), *flags)
    check(f"{name}: exit 1", 1, code)
    check(f"{name}: findings", want, findings(out))
    check(f"{name}: output does not hold the old version", False, OLD in out)


def case1(work):
    # 1. The clean tree passes in both modes.
    d = build(work, "clean", files())
    check("clean, pins mode", (0, []), (lambda r: (r[0], findings(r[1])))(run(d)))
    check("clean, --docs", (0, []), (lambda r: (r[0], findings(r[1])))(run(d, "--docs")))


def case2(work):
    # 2. Each pin plant, by category and FILE:LINE.
    plant(work, "wrong-go-mod", files(go_dot_mod=f"module example.com/m\n\ngo {OLD}\n"),
          ["go.work:1: go-line", "lineedit/testdata/xtermparity/xterm.mod:6: go-line",
           "testdata/frameworks/go.mod.tmpl:3: go-line"])
    plant(work, "wrong-go-work", files(go_dot_work=f"go {OLD}\n\nuse .\n"),
          ["go.work:1: go-line"])
    plant(work, "stray-xterm", files(lineedit__testdata__xtermparity__xterm_dot_mod=f"module x\n\nrequire y v1\n\n\ngo {OLD}\n"),
          ["lineedit/testdata/xtermparity/xterm.mod:6: go-line"])
    plant(work, "wrong-template", files(testdata__frameworks__go_dot_mod_dot_tmpl=f"module t\n\ngo {OLD}\n"),
          ["testdata/frameworks/go.mod.tmpl:3: go-line"])
    plant(work, "toolchain-line", files(go_dot_mod=f"module example.com/m\n\ngo {GOOD}\n\ntoolchain go{GOOD}\n"),
          ["go.mod:5: toolchain-line"])
    plant(work, "toolchain-in-work", files(go_dot_work=f"go {GOOD}\ntoolchain go{GOOD}\n\nuse .\n"),
          ["go.work:2: toolchain-line"])
    plant(work, "other-go-version-file",
          files(**{".github__workflows__ci_dot_yml": (
              "jobs:\n  a:\n    steps:\n      - uses: actions/setup-go@x\n        with:\n"
              "          go-version-file: go.mod\n")}),
          [".github/workflows/ci.yml:6: go-version-file"])


def case3(work):
    # 3. The same pin findings never print the text found.
    code, out = run(build(work, "no-echo", files(go_dot_work=f"go {OLD}\n\nuse .\n")))
    check("no-echo: exit 1", 1, code)
    check("no-echo: output does not hold the old version", False, OLD in out)


def case4(work):
    # 4. --docs: a wrong statement in each of the four fails with its
    #    category and line; without --docs the same tree passes.
    wrong = {
        "AGENTS.md line 1": ("AGENTS.md", files(AGENTS_dot_md=files()["AGENTS.md"].replace(f"Requires Go {GOOD}", f"Requires Go {OLD}")),
                             ["AGENTS.md:1: doc-version"]),
        "AGENTS.md floor": ("AGENTS.md", files(AGENTS_dot_md=files()["AGENTS.md"].replace(f"    {GOOD} (", f"    {OLD} (")),
                            ["AGENTS.md:4: doc-version"]),
        "README.md": ("README.md", files(README_dot_md=f"# R\n- **Go {OLD}** is required.\n"),
                      ["README.md:2: doc-version"]),
        "architecture.md": ("architecture", files(docs__architecture_dot_md=f"# A\n- **Go {OLD}**, with no `toolchain` line.\n"),
                            ["docs/architecture.md:2: doc-version"]),
    }
    for title, (slug, tree, want) in wrong.items():
        name = "docs-" + title.replace(" ", "-").replace(".", "-")
        plant(work, name, tree, want, "--docs")
        code, out = run(build(work, name + "-pins", tree))
        check(f"{name}: pins mode reads no prose", (0, []), (code, findings(out)))
    # A statement that is gone is a finding too.
    plant(work, "docs-missing", files(README_dot_md="# R\n"), ["README.md:0: doc-missing"], "--docs")


def case5(work):
    # 5. Missing inputs and bad usage exit 2.
    code, _ = run(build(work, "no-go-mod", files(go_dot_mod=None)))
    check("missing go.mod: exit 2", 2, code)
    code, _ = run(build(work, "no-go-work", files(go_dot_work=None)))
    check("missing go.work: exit 2", 2, code)
    code, _ = run(build(work, "no-xterm", files(lineedit__testdata__xtermparity__xterm_dot_mod=None)))
    check("missing xterm.mod: exit 2", 2, code)
    code, _ = run(build(work, "no-readme", files(README_dot_md=None)), "--docs")
    check("--docs with a missing README.md: exit 2", 2, code)
    code, _ = run(build(work, "usage", files()), "--nonsense")
    check("an unknown flag: exit 2", 2, code)
    code, _ = run(os.path.join(work, "absent-dir"))
    check("a missing root: exit 2", 2, code)


def case6(work):
    # 6. The sweep: a stray goX.Y.Z token that no other check names, in
    #    both spellings, is caught on its own; module versions are not.
    wf = ("jobs:\n  a:\n    env:\n      GOTOOLCHAIN: go" + OLD + "\n    steps:\n      - uses: actions/setup-go@x\n"
          "        with:\n          go-version-file: go.work\n")
    plant(work, "stray-gotoolchain-env", files(**{".github__workflows__ci_dot_yml": wf}),
          [".github/workflows/ci.yml:4: stray-version"])
    wf2 = "env:\n  GOVERSION=go" + OLD + "\n  X: go " + OLD + "\n"
    plant(work, "stray-spellings", files(**{".github__workflows__ci_dot_yml": wf2 + "  go-version-file: go.work\n"}),
          [".github/workflows/ci.yml:2: stray-version", ".github/workflows/ci.yml:3: stray-version"])
    plant(work, "stray-in-template", files(testdata__frameworks__go_dot_mod_dot_tmpl=f"module t\n\ngo {GOOD}\n// was go{OLD}\n"),
          ["testdata/frameworks/go.mod.tmpl:4: stray-version"])
    # A token followed by a period (a sentence end, a download name).
    tmpl = (f"module t\n\ngo {GOOD}\n// pinned to go{OLD}.\n// was go {OLD}.\n"
            f"// https://go.dev/dl/go{OLD}.linux-amd64.tar.gz\n")
    plant(work, "stray-before-period", files(testdata__frameworks__go_dot_mod_dot_tmpl=tmpl),
          [f"testdata/frameworks/go.mod.tmpl:{n}: stray-version" for n in (4, 5, 6)])
    # Module versions and the pin itself are not strays.
    ok = files(go_dot_mod=f"module example.com/m\n\ngo {GOOD}\n\nrequire (\n\tx.org/y v1.26.3\n\tgolang.org/x/sys v0.47.0\n)\n")
    code, out = run(build(work, "module-versions", ok))
    check("module versions are not strays", (0, []), (code, findings(out)))


def case7(work):
    # 7. A workflow with a go-version key is a finding; a go-version-file
    #    with a trailing comment is read (go.work passes, another file fails).
    head = "jobs:\n  a:\n    steps:\n      - uses: actions/setup-go@x\n        with:\n"
    ci = ".github__workflows__ci_dot_yml"
    plant(work, "go-version-key", files(**{ci: head + "          go-version: '" + OLD + "'\n"}),
          [".github/workflows/ci.yml:6: go-version-key"])
    plant(work, "go-version-key-pin", files(**{ci: head + "          go-version: " + GOOD + "\n"}),
          [".github/workflows/ci.yml:6: go-version-key"])
    plant(work, "version-file-comment", files(**{ci: head + "          go-version-file: go.mod # c\n"}),
          [".github/workflows/ci.yml:6: go-version-file"])
    ok = files(**{ci: head + "          go-version-file: go.work # c\n"})
    code, out = run(build(work, "version-file-comment-ok", ok))
    check("go-version-file go.work with a comment passes", (0, []), (code, findings(out)))


def main():
    work =tempfile.mkdtemp(prefix="check-go-pin-test-")
    try:
        for title, fn in [
            ("1 clean", case1), ("2 pin plants", case2), ("3 no echo", case3),
            ("4 docs plants", case4), ("5 exit 2", case5), ("6 sweep", case6),
            ("7 version key and comment", case7),
        ]:
            print(title, flush=True)
            case(title, fn, work)
    finally:
        shutil.rmtree(work, ignore_errors=True)
    print(f"check_go_pin_test: {passed} passed, {failed} failed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
