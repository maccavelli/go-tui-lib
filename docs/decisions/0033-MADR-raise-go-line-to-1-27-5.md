---
status: accepted
date: 2026-12-11
decision-makers: the repository owner
consulted: "the coordinator's measurements of 2026-12-11 (go1.27.5 on every dev host; GO-2026-7037, -7038, -7039, -7049, -7051, -7052 in go1.27.4 standard-library packages), re-derived here at a99298d; the Go reference and the actions/setup-go v7.0.0 source, read 2026-12-11; govulncheck v1.9.0 run on this module under go1.27.5 and under the cached go1.27.4; 0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md, read as the model; the missing-case review of 2026-12-11 and the owner's rulings of the same day (Context)"
informed: gobble-cli and magic-cli-remote, the two repositories that require this module
---
# Raise the `go` line to 1.27.5, with no `toolchain` line, for the 2026-12-11 security release

## Context and Problem Statement

A Go security release landed on 2026-12-11. The owner's words, relayed by
the coordinator and quoted verbatim: "i had to update the go version and
toolkits to 1.27.5 due to a CVE vulnerability that just came out. i want
the environment assessed, documentation updated, and stable before we
resume real coding work." The owner's standing ruling for the fleet is
"There is no need for backwards compatibility engineering". The coordinator
measured that every dev host now builds with go1.27.5 and persists
`GOTOOLCHAIN=go1.27.5`, and that installed fleet binaries built with
go1.27.4 reach six standard-library advisories fixed in go1.27.5
(GO-2026-7037, -7038, -7039, -7049, -7051, -7052, in `net/http`,
`net/http/httputil`, `net/http/internal/http2`, `mime/multipart`,
`encoding/json` and `encoding/json/v2`) [coordinator's evidence; not
re-measured here, except where an item below says it was].

This module is a published library, not a program that ships binaries. The
question: how does this repository move off go1.27.4, in which form (the
`go` line or a `toolchain` line), and does the move need a release?

**The owner's rulings of 2026-12-11** (a missing-case review of the
fleet's seven record pairs preceded them; each is a row below):

* On library releases, answering a prompt whose eight recommended items
  included this one: "Accept all eight (Recommended)". Item 2 of the eight
  is: no library tags now (go-llmprovider-sdk, go-tui-lib, acp-go-sdk2 and
  go-mcp-lib); their floors ride their next releases. That closes S17.
* The same answer, item 7: the one-off verification scripts of
  go-tui-lib, go-selfupdate-lib and acp-go-sdk2 "become committed Python
  scripts under the repository's `scripts/` (or `tools/`, by its
  convention), with their plants as tests, built in the PLAN's build phase;
  no bash". That is S23 here.

Everything in this record other than the owner's quoted words is evidence
or the author's text. **Evidence index.** Read or run on 2026-12-11 at
`main`, HEAD `a99298d`, clean tree level with its upstream, unless it says
otherwise.

* **E1, the pins [read].**
  * One module only: `find . -name go.mod` lists `./go.mod`. `go.mod:3` is
    `go 1.27.4`; `go.work:1` is `go 1.27.4` and the file is two
    directives, `go` and `use .`. Neither file has a `toolchain` line.
  * Live pins in files built as modules: `lineedit/testdata/xtermparity/xterm.mod:6`
    (`go 1.27.4`; used by `go run -modfile`) and
    `testdata/frameworks/go.mod.tmpl:3` (`go 1.27.4`; written into a
    temporary module by `scripts/go-examples.py`). Both are changed by 0028
    and are live now.
  * Current statements: `AGENTS.md:14` ("Requires Go 1.27.4"),
    `AGENTS.md:207` (API convention 11, "today 1.27.4", citing
    `0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md`),
    `README.md:179` ("**Go 1.27.4** is required") and
    `docs/architecture.md:18` ("**Go 1.27.4**, with no `toolchain` line").
  * History that carries 1.27.4 and stays: `docs/guides/migrating.md:13`,
    `:18`, `:19`, `:25`, `:30` (the "Migrating to `v2.12.1`" section, which says
    what that release did), `docs/README.md:73` and `:74` (the index
    rows' titles of the 0028 pair) and the 0028 pair itself.
    `git grep -n '1\.27\.4'` outside `docs/decisions/` and `docs/reports/`
    finds exactly these lines and the live and current ones above.
  * Test data that never named 1.27.4 and stays:
    `command/sources_test.go:239` and the `go 1.27.1` literals in
    `scripts/*_test.py`.
* **E2, who reads which directive [read, with the source quoted].**
  * `go.dev/ref/mod`, "toolchain directive": "The toolchain directive
    only has an effect when the module is the main module and the default
    toolchain's version is less than the suggested toolchain's version."
    So a consumer ignores this module's `toolchain` line, while a `go` line
    is a floor the consumer's own `go` line must meet. `go.dev/doc/toolchain`
    says the same: "the go line sets the minimum required Go version
    necessary to use a module or workspace", and the `toolchain` line "sets
    a preferred toolchain that takes precedence over the go line" for the
    module "when working in that module directly". The installed SDK's
    `go doc cmd/go` (`go get` section) points to `go.dev/doc/toolchain` for
    these rules and holds no text of its own on them
    (`$(go env GOROOT)/doc` has no toolchain page and `go help toolchain`
    is not a help topic: both probed).
  * `actions/setup-go` v7.0.0, `b7ad1dad31e06c5925ef5d2fc7ad053ef454303e`,
    `src/installer.ts:645-667` (`parseGoVersionFile`): for a file named
    `go.mod` or `go.work`, unless `GOTOOLCHAIN` is set to `local`, it
    returns the version of a line matching `^toolchain go1.…`; otherwise it
    returns the version of the line matching `^go …`. The README at that
    pin says the same ("If the `toolchain` directive is present, its version
    is used; otherwise, the action falls back to the `go` directive"). So
    CI installs `go.work`'s `toolchain` line if it has one, else its `go`
    line. 0028 E5 showed this in a CI log for the `go` line (run
    44167880653: "Successfully set up Go version 1.27.4").
* **E3, CI [read].** `ci.yml:43` (`modules`), `:73` (`test`, the matrix of
  `ubuntu-24.04`, `macos-15`, `windows-2025`, `ci.yml:62`) and `:114`
  (`gates`) and `docs.yml:39` use `actions/setup-go@b7ad1dad…` with
  `go-version-file: go.work` and `cache-dependency-path: '**/go.sum'`. No
  workflow sets `GOTOOLCHAIN`, `go-version`, a container image or a Go
  matrix (`git grep -n -e go-version -e GOTOOLCHAIN` finds only those four
  lines). There is **no floor job**. The `test` job runs `go test ./...` on
  all three systems and `go test -race -count=1 ./...` where `runner.os !=
  'Windows'` (`ci.yml:79-81`); `gates` runs vet, gofmt, tidy, modernize,
  golangci-lint v2.15.0, govulncheck v1.8.0 (`ci.yml:160-163`), apicheck
  and the examples.
* **E4, tidy and the `toolchain` line [observed in a scratch copy].**
  `git archive HEAD` into a scratch folder. (a) `go 1.27.5` in `go.mod`,
  no `toolchain` line: `GOWORK=off go mod tidy -diff` exit 0. (b) `go
  1.27.4` with `toolchain go1.27.5` in `go.mod`: `GOWORK=off GOFLAGS=-mod=mod
  go mod tidy -diff` exit 0. So a `toolchain` line **above** the `go` line
  is not redundant and tidy keeps it. 0028 E3 showed that one **equal** to
  the `go` line is removed.
* **E5, the module graph [run].** `go list -m all` lists
  `golang.org/x/sys v0.47.0` and neither `golang.org/x/net` nor
  `golang.org/x/crypto`; `go mod why -m golang.org/x/net golang.org/x/crypto`
  answers "main module does not need module" for each. The
  `lineedit/testdata/xtermparity/xterm.mod` requires `golang.org/x/term
  v0.47.0` only. So GO-2026-7051 and -7052 (`golang.org/x/net` below
  v0.64.0) and GO-2026-5932 (`golang.org/x/crypto`) cannot reach this
  module's code.
* **E6, govulncheck [run, both toolchains].** `govulncheck@v1.9.0`,
  database updated 2026-12-11 21:51 UTC.
  * `GOWORK=off govulncheck ./...` under go1.27.5: exit 0, "No
    vulnerabilities found."
  * Under go1.27.4: exit 3, one called standard-library advisory,
    GO-2026-7038 (`encoding/json`, "Found in: encoding/json@go1.27.4",
    "Fixed in: encoding/json@go1.27.5"), with example traces from
    `palette/recents.go`, `command/schema.go`, `keymap/vscode.go`,
    `termcap/caps.go` and `layout/state.go`, and 5 advisories in required
    modules that the code does not call. So CI's govulncheck gate would
    fail on go1.27.4, which is what the move cures. The run used the
    toolchain that is cached on this macOS machine: go1.27.4 is **installed**
    in the module cache and runs as `PATH=<GOMODCACHE>/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin:$PATH
    GOROOT=<that directory> GOTOOLCHAIN=local` (`GOMODCACHE` from `go env
    GOMODCACHE`). `GOTOOLCHAIN=go1.27.4` itself fails "not downloaded"
    only because an empty `golang.org/dl` wrapper at `~/go/bin/go1.27.4`
    shadows it; that wrapper is the owner's to remove, and no check here
    relies on that spelling. An earlier draft of this record said go1.27.4
    was not installed; that was wrong.
* **E7, consumers [read, read-only].** `gobble-cli/go.mod:3` and
  `magic-cli-remote/go.mod:3` say `go 1.27.4`; `:19` and `:15` require
  `github.com/maccavelli/go-tui-lib/v2 v2.12.1`. The latest tag is
  `v2.12.1` (`git tag`; the tag is on origin).
* **E8, what is unreleased [run].** `git diff --stat v2.12.1..HEAD` is 299
  files (the `card` package and glyphs of
  `0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md`, which is
  `in-progress`, and the work of 0026 to 0031). No exported name is
  guaranteed unchanged from `v2.12.1`, so a patch tag on HEAD would not be
  a patch.
* **E9, release and changelog conventions [read].** There is no
  `CHANGELOG.md` (`ls`; `0027-PLAN-keep-docs-accurate-and-current.md` is
  `in-progress` and will start it). Releases are tagged by the owner
  (`docs/guides/releasing.md:12`), carry a "Migrating to" section in
  `docs/guides/migrating.md` and move `README.md:21` ("The current release
  is `v2.12.1`"). `v2.12.1` was a pin-only patch
  (`0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md` A1 and A2).
* **E12, the scripts' convention [read].**
  `0017-MADR-python-repository-scripts.md` (accepted): every script under
  `scripts/` is Python 3, standard library only (`Makefile:18-19`), its
  test is a sibling `scripts/<name>_test.py` that prints `ok` and `FAIL`
  lines and goes on after a failing case (item 3), CI runs the test as
  `python3 scripts/<name>_test.py` in a `gates` step (for example
  `ci.yml:170`, `:178`, `:184`, `:193-194`, `:225-226`), `ci.yml:220`
  compiles `scripts/*.py`, and a document-reading check is also a `make`
  target (`Makefile:126-136`). Tests build throwaway trees in a temporary
  directory and never touch this one
  (`scripts/check_disclosure_test.py:1-10`).
  `scripts/check_ci_filters.py` (`:56`, `:65-76`) lists `DOC_TARGETS`
  (`markdownlint`, `check-records`, `docs-check`, `disclosure-check`) and
  `READERS` of ignored documents; its `READERS` cover Go files and
  `go-examples.py` only, so a new Python reader of `AGENTS.md` and
  `README.md` does not fail it, and a docs-only push (`ci.yml:12-13`,
  `docs.yml:13-15`) would not run a pin check (S24).
* **E10, the gate [read].** `make release-check` runs
  `scripts/go-precheck.py` over every module and file: gofmt,
  golangci-lint (linux, darwin, windows), vet, `go test` (no `-race`),
  `go mod tidy -diff`, govulncheck and apicheck (`Makefile:147-148`;
  `scripts/go-precheck.py:29`). `AGENTS.md` carries no other gate command.
  `-race` is a CI step only (E3).
* **E11, the convention [read].** `AGENTS.md:206-209` (API convention 11):
  the `go` line "moves only by a record" and "to the newest patch of a
  release Go still supports"; `docs/architecture.md:18`: "with no
  `toolchain` line". Earlier pin records: `0016-MADR-go-1-27-2-for-go-2026-6604.md`
  (chose a `go` line, no `toolchain` line, over a `toolchain` line beside a
  lower `go` line) and `0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md`.
  The only other pin-move record, `0029-MADR-move-golangci-lint-to-v2-15-0.md`,
  moved a lint pin through the Makefile, the install hint and CI, with no
  release; its short-record shape is the other model.

## Decision Drivers

* The owner's rulings: move off go1.27.4 for the CVE release; no
  backwards-compatibility engineering.
* API convention 11 (E11): the `go` line moves only by a record, to the
  newest patch.
* One number in the files CI reads, and no line `go mod tidy` removes
  (E2, E4, 0016's driver).
* Every consumer already builds with go1.27.5 (the coordinator's evidence)
  and declares a `go` line it will move itself (E7).
* A library's `go` line is inherited by consumers; its `toolchain` line is
  not (E2).

## Considered Options

* **A. `go 1.27.5` in `go.mod` and `go.work`, no `toolchain` line, and
  every live pin and current statement follows.**
* **B. Keep `go 1.27.4`, add `toolchain go1.27.5` to `go.mod` and
  `go.work`.**
* **C. Change nothing** (go1.27.4 until a later move).

## Decision Outcome

Chosen option: **"A"**, because it is the repository's convention (E11),
CI follows it with no workflow edit (E2, E3), it needs no line tidy might
strip (E4), and the one cost it has, a consumer's `go` line moving from
1.27.4 to 1.27.5, is a cost the owner has ruled not to engineer around and
one both consumers already meet by building with go1.27.5 (E7). Option B is
recorded in full below so the owner can overrule.

The state of every input the change meets:

| # | Input or condition | Status | Outcome and the check that pins it |
| :--- | :--- | :--- | :--- |
| S1 | `go.mod:3` | decided | `go 1.27.5`; no `toolchain` line. `go mod tidy -diff` exit 0 and `go.sum` unchanged (E4a); the pin check (S23) |
| S2 | `go.work:1` | decided | `go 1.27.5`; no `toolchain` line; the pin check (S23) |
| S3 | A `toolchain` line anywhere | decided | None added. The pin check (S23) fails on one (planted); CI reads the `go` line (E2) |
| S4 | `lineedit/testdata/xtermparity/xterm.mod:6` | decided | `go 1.27.5`; the pin check (S23); `make release-check` runs the parity test that uses it |
| S5 | `testdata/frameworks/go.mod.tmpl:3` | decided | `go 1.27.5`; the pin check (S23); `make examples` (inside `release-check`) |
| S6 | Current statements `AGENTS.md:14`, `:207`; `README.md:179`; `docs/architecture.md:18` | decided | Each says 1.27.5. `AGENTS.md:207` cites this record by filename as the one that last moved the line; the pin check (S23) |
| S7 | `docs/guides/migrating.md:13`, `:18`, `:19`, `:25`, `:30` | decided | History of `v2.12.1`; stays. The PLAN's final grep allows this whole file |
| S8 | `command/sources_test.go:239` and the `go 1.27.1` literals in `scripts/*_test.py` | decided | Test data; stay. The pin check (S23) reads no test file |
| S9 | Earlier records and reports (0004, 0016, 0028 and the rest) | decided | Stay. 0028 gains a dated amendment A3 pointing here, as 0028 did for 0004 and 0016; nothing is rewritten |
| S10 | CI `modules`, `test`, `gates` and Docs: the Go each installs | decided | The `setup-go` steps are not edited; each reads `go.work`'s `go` line and installs 1.27.5. Pinned by the owner's push: the logs must say "Successfully set up Go version 1.27.5" in every job (PLAN Phase 4). The `gates` job gains the pin-check step of S24 |
| S11 | Floor job | decided | None exists and none is added (E3) |
| S12 | Ubuntu, macOS and Windows CI | decided | The three `test` entries each install 1.27.5 (S10). The Windows `-race` step is skipped by `ci.yml:80`, unchanged |
| S13 | `golang.org/x/net` below v0.64.0, `golang.org/x/crypto` | out of scope | Not in this module's graph (E5); no `require` moves |
| S14 | govulncheck | decided | `govulncheck ./...` clean under go1.27.5 (E6 measured exit 0); the PLAN re-runs it after the change under `GOTOOLCHAIN=go1.27.5`. Red first (S25): under the cached go1.27.4 it exits 3 with GO-2026-7038 (E6), run before the edit and kept as the baseline |
| S15 | `-race` | decided | `make release-check` has none (E10); the PLAN adds one `go test -race -count=1 ./...` on a Linux host and this macOS machine, as CI does (E3), and never on WSL |
| S16 | Consumers `gobble-cli`, `magic-cli-remote` | out of scope | Read-only; each requires `v2.12.1` (E7) and moves its own pin in its own record. Until a release carries the new floor they need no change |
| S17 | The release | decided | **No tag for this change; the new floor ships with the next release** (`v2.13.0`, 0032-PLAN P6). The owner, 2026-12-11: "Accept all eight (Recommended)", item 2: no library tags now. The PLAN has no release phase and stops before any tag. Pinned by `git tag --list` unchanged at the end of the build, and by S19 |
| S18 | `CHANGELOG.md` | decided | None exists (E9); no entry is made. A release's notes name the floor (S19) |
| S19 | Release notes, migrating section, `README.md:21` | decided | Nothing moves now (S17): no "Migrating to" section, and `README.md:21` still names `v2.12.1`. The release that carries the floor writes them, as `v2.12.1` did. Pinned by the PLAN's final `git diff --stat` naming neither `docs/guides/migrating.md` nor `README.md` line 21 |
| S20 | A dirty tree and the staging rule | decided | The tree is clean at `a99298d`; the build stages the changed files by path; no `git add -A`; files the owner changed are never staged |
| S21 | Rollback | decided | Before a tag, a new revert commit; after a tag, a fix in a new release; no history rewritten |
| S22 | Installed fleet binaries | out of scope | Their advisories are fixed by patch releases of the programs after their own pins land (the owner's ruling, relayed); this library ships no binary, so nothing here fixes or hides them |
| S23 | The verification of the pins | decided | The one-off scratch script becomes a committed script, as the owner ruled ("Accept all eight (Recommended)", item 7): `scripts/check_go_pin.py`, Python 3 standard library, no bash (E12). It has two modes. The default, pins mode, reads the `go` line of `go.mod` and asserts that `go.work`, `xterm.mod` and `go.mod.tmpl` name the same version, that none of the three module files has a `toolchain` line, and that every workflow's `go-version-file` is `go.work`: it reads `go.mod`, `go.work` and CI files only. The flag `--docs` adds the four documentation statements (`AGENTS.md:14`, `:207`, `README.md:179`, `docs/architecture.md:18`); it is run by path in the PLAN (Phase 3 step 1) and is never wired into CI, a make target or `check-records`, by the owner's answer "Gates check pins only (Recommended)", which keeps the standing ruling "No doc checks are added to gates" (coordinator `fleet/rulings.md`, "Docs kept current across the fleet"). Exit 0 clean, 1 a finding printed as FILE:LINE: CATEGORY, 2 a usage error. Its test `scripts/check_go_pin_test.py` builds throwaway trees and holds the plants as cases: the clean tree passes, and each of a wrong `go.mod` line, a wrong `go.work` line, a stray 1.27.4 in `xterm.mod`, an added `toolchain` line, a workflow with another `go-version-file`, and (under `--docs`) a wrong statement fails with its category; the `--docs` cases run on throwaway trees, so the test reads no prose of this repository. Pinned by that test run in PLAN Phase 1, and by the check run on a copy broken on purpose, seen to fail |
| S24 | Where the pin check runs | decided | The owner's answer: "Gates check pins only (Recommended)". `make go-pin-check` (a target beside `check-records`, `Makefile:126`) runs `python3 scripts/check_go_pin.py` in pins mode, which reads `go.mod`, `go.work`, `xterm.mod`, `go.mod.tmpl` and the workflows, no prose; `ci.yml`'s `gates` job gains one step that runs `python3 scripts/check_go_pin_test.py` and `make go-pin-check`, as the `documents` step does for the records scripts (E12). The repository's convention (0017: one sibling `_test.py` and one CI step per script) is met by the one script, the one test and the one step, not split. `--docs` (the four statements) is run by path only: PLAN Phase 3 step 1, never in CI, a make target or `check-records`. The test's `--docs` cases build throwaway trees and read no document of this repository. `ci.yml:220` already compiles every script. Not added to `docs.yml` or `DOC_TARGETS`: that would widen `check_ci_filters.py` and the Docs workflow for a check whose inputs change together with `go.mod`, which always runs full CI. Known gap, recorded and accepted with the answer: the four statements are checked only when the PLAN's step is run by hand, never by CI. Pinned by `actionlint` and `scripts/check_ci_filters.py` passing, and by the first CI run showing both commands |
| S25 | Red first, on go1.27.4 | decided | The cached go1.27.4 runs as `GOTOOLCHAIN=local` on `<GOMODCACHE>/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin/go` (E6), never as `GOTOOLCHAIN=go1.27.4` (it fails "not downloaded" for the wrong reason). Before the edit: `go version` reports go1.27.4 and govulncheck exits 3 with GO-2026-7038 (E6); after the edit, under go1.27.5: exit 0 |
| S26 | The one-off edit script | decided | None. The eight lines are edited with the editor tool, each result read back from `git diff`; the pin check (S23) proves they agree. Nothing is left in a scratch directory |

### S17, the release: ruled, no tag now

**Facts.** No program is fixed by this module's pin: the standard library a
binary carries is the toolchain that built it (E2; the `go` line is only a
floor). The change adds no exported API, so by itself it is a patch (as
`v2.12.1` was). But HEAD is 299 files past `v2.12.1` with a new package
(E8), so a tag on HEAD is a minor release, `v2.13.0`, and is already
planned under 0032-PLAN's P6.

**Ruling.** The owner, 2026-12-11: "Accept all eight (Recommended)", whose
item 2 is: no library tags now; go-tui-lib's floor rides its next release.
So the pin lands on `main` and the next tag (`v2.13.0`, 0032-PLAN P6)
carries it with its "Migrating to" section. Cost, accepted: a consumer
cannot require a version whose floor is 1.27.5 until then; both consumers
build on go1.27.5 already and move their own `go` lines in their own
records (E7), so nothing fails in the meantime; and while `v2.13.0` is
unreleased the published floor stays 1.27.4.

Not chosen, recorded for the owner to overrule: a patch `v2.12.2` from a
release branch off `v2.12.1` (this repository has no release branch
precedent, `apicheck`'s base for the next minor would need checking, and
the branch and tag are the owner's), and an immediate `v2.13.0` on HEAD
(0032-PLAN's P6 is not done and the plan is `in-progress`).

## Consequences

* Good, because the floor, CI, the gates and `govulncheck` all use the
  patched toolchain, with one number to track.
* Good, because nothing in this module's code or `go.sum` changes (E4a).
* Bad, because a consumer on go1.27.4 cannot build a release with the new
  floor; that touches no one the owner runs (E7).
* Bad, because `v2.12.1` keeps declaring `go 1.27.4` until the next release
  (S17, ruled).
* Good, because the pins are held by a committed, tested check that CI runs
  (S23, S24), and the scratch script is gone.
* Bad, because no gate reads the four statements: they are checked only by
  the PLAN's by-path run of `--docs` (S24, the owner's answer "Gates check
  pins only (Recommended)").
* Neutral, because CI has no floor job (S11), and the Windows `-race` step
  stays skipped (S12).

### Confirmation

* `scripts/check_go_pin.py` and its test `scripts/check_go_pin_test.py`
  (S23), committed in the build. The test passes, and its plants (a wrong
  `go.mod` line, a wrong `go.work` line, a stray 1.27.4 in `xterm.mod`,
  an added `toolchain` line, a workflow with another `go-version-file`,
  and under `--docs` a wrong statement) each fail with their category. Seen to fail on a
  copy broken on purpose. `make go-pin-check` (pins only) exits 0 on the
  changed tree, `python3 scripts/check_go_pin.py --docs` run by path exits
  0 on it (Phase 3 step 1),
  and `python3 -m py_compile scripts/*.py` passes (S24).
* Red first (S25): before the edit, the cached go1.27.4 reports go1.27.4
  and `govulncheck ./...` exits 3 with GO-2026-7038.
* `go mod tidy -diff` and `make tidy-check` are clean.
* `govulncheck ./...` under `GOTOOLCHAIN=go1.27.5` exits 0.
* `make release-check` passes on a host `pick-host` names, and the race run
  of S15 passes on a Linux host and this macOS machine.
* CI on the owner's push installs 1.27.5 in every job (S10).

## Pros and Cons of the Options

### A. `go 1.27.5`, no `toolchain` line (chosen)

* Good, because it is the convention (E11) and CI follows with no edit.
* Good, because the module's published floor and its tested toolchain are
  the same number.
* Bad, because it raises every consumer's minimum by one patch (E7: both
  already have it).

### B. `go 1.27.4` with `toolchain go1.27.5`

* Good, because a consumer's minimum stays 1.27.4, which is the only thing
  it buys, and `toolchain` lines are ignored by consumers (E2).
* Good, because CI would still install 1.27.5 if `go.work` carries the
  line too (E2, setup-go reads `toolchain` first), and tidy keeps it (E4b).
* Bad, because it keeps a published floor below the toolchain the module is
  tested and gated on, which is the compatibility engineering the owner
  ruled out, and it needs the line in **two** files, `go.mod` and `go.work`,
  or CI and local builds diverge.
* Bad, because it reverses 0016's and 0028's choice and
  `docs/architecture.md:18`, for no consumer that needs it.

### C. Change nothing

* Good, because nothing moves.
* Bad, because CI would keep installing go1.27.4, and its `govulncheck`
  gate fails on that toolchain: measured, exit 3 with GO-2026-7038 called
  from this module's code (E6). The documents would also say 1.27.4 while
  every host builds 1.27.5.

## More Information

### Not verified

* What setup-go installs for a `go.work` with only a `go` line, at 1.27.5:
  the source and the 0028 log say 1.27.x from the `go` line; the first CI
  run after the push is the check (S10).
* The coordinator's measurements of the hosts and of the installed
  binaries, which this record takes as given.
* That GO-2026-7037, -7039, -7049, -7051 and -7052 are not reached from
  this module under go1.27.4: the run (E6) reports GO-2026-7038 alone as
  called, and the others are not named in its output; the module's graph
  holds neither `golang.org/x/net` nor `golang.org/x/crypto` (E5).

### Relation to earlier records

* [0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md](0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md)
  set the floor at 1.27.4 and the form (a `go` line, no `toolchain` line).
  This record moves the number and keeps the form; it amends 0028, dated,
  and supersedes nothing.
* [0016-MADR-go-1-27-2-for-go-2026-6604.md](0016-MADR-go-1-27-2-for-go-2026-6604.md)
  chose the form first.
* [0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md](0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md)
  holds the next release (S17).

### Links

* [Go modules reference: toolchain directive](https://go.dev/ref/mod#go-mod-file-toolchain).
* [Go toolchains](https://go.dev/doc/toolchain).
* [0033-PLAN-raise-go-line-to-1-27-5.md](0033-PLAN-raise-go-line-to-1-27-5.md).
