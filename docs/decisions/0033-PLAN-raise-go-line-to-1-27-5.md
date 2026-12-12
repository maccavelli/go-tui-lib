---
status: complete
date: 2026-12-11
associated-madr: "0033-MADR-raise-go-line-to-1-27-5.md"
---
# Implement the `go 1.27.5` move

Associated MADR: [0033-MADR-raise-go-line-to-1-27-5.md](0033-MADR-raise-go-line-to-1-27-5.md)
(option A; the state table rows S1 to S26 are cited by number, all decided
or out of scope, none open). The owner approved this plan to execute on
2026-12-11 ("Approve all, in waves (Recommended)"; see the execution record),
and the MADR is accepted. It has no
predecessor in another repository: go-tui-lib's pin depends on no other
record of the 2026-12-11 program, and the build order lets it run in the
wave with the other libraries.

## Goal

* `go.mod` and `go.work` say `go 1.27.5`, with no `toolchain` line, and
  every live pin and current statement agrees (S1 to S6).
* The pins' agreement is held by a committed, tested Python check that CI
  runs in pins mode; the four statements are checked by its `--docs` mode,
  run by path (S23, S24; "Gates check pins only (Recommended)"), not a
  scratch script.
* The gates pass, `govulncheck ./...` under go1.27.5 exits 0 (red under
  go1.27.4 first, S25), and a race run passes on a Linux host and this macOS
  machine (S14, S15).
* The owner's push is the last check: CI installs 1.27.5 in every job (S10).
* No release: the owner ruled "Accept all eight (Recommended)", item 2, no
  library tags now (S17). The plan stops before any tag.

## Scope

### In scope: the files and lines (numbers at `a99298d`; Phase 0 re-grounds them)

| File | Line | Change | Row |
| :--- | :--- | :--- | :--- |
| `go.mod` | 3 | `go 1.27.4` becomes `go 1.27.5` | S1 |
| `go.work` | 1 | `go 1.27.4` becomes `go 1.27.5` | S2 |
| `lineedit/testdata/xtermparity/xterm.mod` | 6 | `go 1.27.4` becomes `go 1.27.5` | S4 |
| `testdata/frameworks/go.mod.tmpl` | 3 | `go 1.27.4` becomes `go 1.27.5` | S5 |
| `AGENTS.md` | 14 | "Requires Go 1.27.4" becomes "Requires Go 1.27.5" | S6 |
| `AGENTS.md` | 207 | "today 1.27.4 (0028-MADR…)" becomes "today 1.27.5 (0033-MADR-raise-go-line-to-1-27-5.md)" | S6 |
| `README.md` | 179 | "Go 1.27.4" becomes "Go 1.27.5" | S6 |
| `docs/architecture.md` | 18 | "Go 1.27.4" becomes "Go 1.27.5" | S6 |
| `docs/decisions/0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md` | end | dated amendment A3 pointing here | S9 |
| `scripts/check_go_pin.py` | new | the pin check: pins mode default, `--docs` for the four statements | S23 |
| `scripts/check_go_pin_test.py` | new | its test, the plants as cases | S23 |
| `Makefile` | beside `check-records` (`:126`) | target `go-pin-check` (pins mode only), in `.PHONY` and help as the neighbours are | S24 |
| `.github/workflows/ci.yml` | `gates` job, after the `documents` step (`:193-196`) | one step running `python3 scripts/check_go_pin_test.py` and `make go-pin-check`; never `--docs` | S24 |
| `docs/README.md` | records table | rows for this pair (written in the records stage); status cells as they move | |

No release phase and no `README.md:21`, `docs/guides/migrating.md` or
changelog edit (S17, S18, S19).

### Out of scope

* `docs/guides/migrating.md:13`, `:18`, `:19`, `:25`, `:30` (S7); every
  earlier record and report (S9); `command/sources_test.go:239` and
  `scripts/*_test.py` literals (S8).
* The `setup-go` steps of the workflows and `docs.yml` (S10, S11, S12): they
  read `go.work`. Only the one new `gates` step of S24 is added.
* `golang.org/x/net` and `golang.org/x/crypto` (S13); the consumers (S16);
  the installed fleet binaries (S22); `CHANGELOG.md` (S18).
* The tag, the push, and any branch or worktree: the owner's.

## Implementation Steps

### Phase 0. Re-ground and take the red baseline (read-only)

Exit criterion: every cited line below is read at HEAD, the baseline is
recorded, or a deviation is raised and the phase stops.

1. `git status --porcelain` is empty or lists only files this plan does not
   touch; note any, and never stage them (S20). Record HEAD.
2. Re-read `go.mod:3`, `go.work:1`, `xterm.mod:6`, `go.mod.tmpl:3`,
   `AGENTS.md:14` and `:207`, `README.md:179`, `docs/architecture.md:18`,
   `Makefile:126` and `ci.yml:193-196`; `git grep -n '1\.27\.4'` outside
   `docs/decisions/` and `docs/reports/` finds only the lines of MADR E1
   (with `migrating.md:19`); `find . -name go.mod -o -name go.work` finds the
   two files; `git grep -n -e go-version -e GOTOOLCHAIN -- .github` finds only
   the four `go-version-file: go.work` lines.
3. `go version` is go1.27.5 and `go env GOTOOLCHAIN` is `go1.27.5`.
4. **Red first (S25).** With `T=$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64`,
   run `GOTOOLCHAIN=local $T/bin/go version` (expects go1.27.4) and
   `PATH=$T/bin:$PATH GOROOT=$T GOTOOLCHAIN=local GOWORK=off govulncheck ./...`
   to a scratch file: expect exit 3 and GO-2026-7038 (MADR E6). If it exits
   0 the baseline is not red: stop and raise it. Never use
   `GOTOOLCHAIN=go1.27.4`; it fails "not downloaded" for the wrong reason
   (E6).
5. Re-read the setup-go source lines of MADR E2 only if the pinned action
   SHA at `ci.yml:41`, `:71`, `:112` and `docs.yml:37` has changed.
6. The owner has accepted the MADR and said `proceed`.

### Phase 1. The check, test first

Exit criterion: `scripts/check_go_pin_test.py` passes and every plant is
seen to fail; no repository file other than the new scripts, the Makefile
target and the CI step has changed yet.

1. Write `scripts/check_go_pin_test.py` first, in the repository's harness
   shape (E12; `scripts/check_disclosure_test.py` is the model): throwaway
   trees in a temporary directory, an error inside a case reported as that
   case's FAIL, the run goes on. Cases: the clean tree (every pin 1.27.5)
   exits 0; a wrong `go.mod` line, a wrong `go.work` line, a stray 1.27.4
   in `xterm.mod`, an added `toolchain go1.27.5` line, and a workflow with
   `go-version-file: go.mod` each exit 1 with the right category on the
   right FILE:LINE; under `--docs`, a wrong statement in each of the four
   does the same, and without `--docs` that wrong statement exits 0 (pins
   mode reads no prose); a missing file exits 2. Run it before the script exists: every case FAILs.
2. Write `scripts/check_go_pin.py` (S23): Python 3.12, standard library,
   `--root DIR`, `--docs` (the four statements, off by default), exit 0, 1, 2, findings as FILE:LINE: CATEGORY and never the
   text found. Run the test until it passes.
3. **Seen to fail (the AGENTS.md rule).** On a copy in a scratch folder
   (`git archive HEAD`, never this tree), set every pin to 1.27.5 by hand,
   run the script (exit 0), then break one pin at a time by hand and run it
   again (exit 1). Record the exit code and first output line of each run,
   and say in the execution record that the plants ran.
4. Add the Makefile target `go-pin-check` (S24) and the `gates` step in
   `ci.yml` (S24). `python3 -m py_compile scripts/check_go_pin*.py` exits 0;
   `actionlint` and `python3 scripts/check_ci_filters.py` pass (`go run
   github.com/rhysd/actionlint/cmd/actionlint@v1.7.12`, as `ci.yml:221`).

### Phase 2. The change

Exit criterion: `git diff --stat` names exactly the files of the table
(tracked changes) and `go.sum` is untouched.

1. Edit the eight lines of the table with the editor tool (S26): no script,
   each old string checked to occur once, and each result read back from
   `git diff`.
2. `go mod tidy` in the one module (`GOWORK=off`): `go.mod` and `go.sum`
   change only by the `go` line. Then `go mod tidy -diff` exits 0.
3. Amendment A3 to 0028-MADR, dated, pointing here; nothing rewritten (S9).
4. Docs in the same phase: the four statements (S6) are the docs. No
   changelog entry (S18); no migrating section (S19).

### Phase 3. Checks and gates

Exit criterion: no blocker; every row S1 to S16 and S20 to S26 checked by
the named check; the plants caught.

1. `make go-pin-check` exits 0 on the changed tree (S1 to S6, pins only);
   `python3 scripts/check_go_pin.py --docs` exits 0, run by path here and
   nowhere else (S6, S24; "Gates check pins only (Recommended)");
   `python3 scripts/check_go_pin_test.py` exits 0.
2. `make tidy-check`; `gofmt -l .` empty; `make vet`; `make docs-check`;
   `make disclosure-check`; `make check-records`; `make markdownlint`;
   `python3 -m py_compile scripts/*.py`.
3. `GOWORK=off GOTOOLCHAIN=go1.27.5 govulncheck ./...`: exit 0, "No
   vulnerabilities found." (the green half of S25).
4. `make release-check` (heavy; it holds no `-race`, E10) on the host
   `~/.agents/skills/available-dev-hosts/scripts/pick-host` prints, through
   `~/.agents/skills/available-dev-hosts/scripts/run-on-host`; or on this
   machine through `~/.agents/skills/available-dev-hosts/scripts/run-heavy --
   make release-check`. One heavy run per host at a time.
5. The race run (heavy): `go test -race -count=1 ./...` through
   `run-on-host --need linux --race` on the Linux machine, and through
   `run-heavy --` on this macOS machine, one at a time per host. Never on
   WSL; Windows has no `-race` in CI (`ci.yml:80`), so none is run there.
6. Cross builds: `GOOS=linux CGO_ENABLED=0 go build ./...` and
   `GOOS=windows CGO_ENABLED=0 go build ./...`.
7. `git grep -n '1\.27\.4'` outside records and reports finds only
   `docs/guides/migrating.md` (S7), the `docs/README.md` titles, and the
   test data of the pin check: `scripts/check_go_pin.py:109` (a docstring)
   and `scripts/check_go_pin_test.py:29` (`OLD = "1.27.4"`);
   `git tag --list` is unchanged; `git diff --stat` shows no edit to
   `README.md:21` or `docs/guides/migrating.md` (S17, S19).
8. Exit status is taken before any filter; long output goes to a scratch
   file; logs and exit codes are recorded in the execution record.

### Phase 4. Staging and the owner's push

1. Stage the changed and recorded files by path (S20); show `git diff
   --cached --stat`. The commit message comes from the hook
   (`git commit --no-edit`); the owner commits and pushes. No tag.
2. **CI on the owner's push is the final check.** In the `modules`, three
   `test`, `gates` and Docs logs: `go-version-file: go.work`, "Successfully
   set up Go version 1.27.5", `go version go1.27.5` on linux/amd64,
   darwin/arm64 and windows/amd64, "0 issues." from the linters, "No
   vulnerabilities found." from govulncheck, and in `gates` the new step
   showing the test and `make go-pin-check` pass. **If CI picks a different
   Go** (1.27.4 or anything else): stop; do not edit the workflow or add a
   `toolchain` line to compensate; record the log line, then amend the pair
   (the likely cause is a `toolchain` line or `GOTOOLCHAIN=local`, per
   MADR E2) and re-approve.

## Verification

* Rows S1 to S6, S23: `scripts/check_go_pin_test.py`, `make go-pin-check` and
  `python3 scripts/check_go_pin.py --docs` (by path),
  `go mod tidy -diff`, `git diff`.
* S10 to S12, S24: the CI logs of Phase 4.
* S14, S15, S25: the baseline and the govulncheck runs, and the race runs.
* S17, S19: no tag, no release line moved (Phase 3 step 7).
* The plants: every case of Phase 1 step 1 fails before the script exists or
  on its broken input; a check never seen to fail is not counted.

## Rollout and Rollback

* Before a tag, revert with a new commit; no history is rewritten.
* After a tag, fix in a new release.
* No tag is made by this plan (S17). A consumer is affected only when it
  takes the release that next carries the floor; both already build on
  go1.27.5.

## Execution Record

Pass 1, 2026-12-11. The MADR is `accepted` and this plan `in-progress` on the
owner's "Approve all, in waves (Recommended)". Nothing is committed, pushed or
tagged.

* **Phase 0.** Tree clean apart from the staged pair and index rows; HEAD
  `a99298d`. Every cited line read at HEAD as the MADR says; `git grep -n
  '1\.27\.4'` outside records and reports found only the E1 lines. `go
  version` go1.27.5, `go env GOTOOLCHAIN` go1.27.5. Red baseline: the cached
  go1.27.4 under `GOTOOLCHAIN=local` printed "go version go1.27.4
  darwin/arm64"; `govulncheck ./...` under it exited 3 and named GO-2026-7038
  ("Found in: encoding/json@go1.27.4").
* **Phase 1.** `scripts/check_go_pin_test.py` was written first: with no
  script, 31 cases FAILed and the 7 exit-2 cases passed only because the
  interpreter's own failure is exit 2. After `scripts/check_go_pin.py`, 38
  passed. On a scratch copy of HEAD (`git archive`), with every pin set by
  hand to 1.27.5 the script exited 0, and breaking each of the eight pins in
  turn exited 1 with `FILE:LINE: go-line` or `doc-version` on the right line
  (for example `AGENTS.md:207: doc-version`); an added `toolchain` line
  exited 1 (`go.mod:4: toolchain-line`) and a workflow with `go-version-file:
  go.mod` exited 1 (`docs.yml:39: go-version-file`). `make go-pin-check` and
  the `gates` step "go pins" were added; `py_compile`, `actionlint` v1.7.12
  and `check_ci_filters.py` exit 0.
* **Amendment during the build (coordinator's review of a sibling
  repository, 2026-12-11).** Pins mode gained a sweep: any `go X.Y.Z` or
  `goX.Y.Z` token (a `toolchain` line, `GOTOOLCHAIN`, `GOVERSION`, a
  comment) other than the pin, in the four module files and every workflow,
  is `stray-version` unless another finding names its line; module versions
  such as `v1.26.3` do not match. Three plants only the sweep can catch
  (`GOTOOLCHAIN: go1.27.4` in a workflow, two spellings, a `go1.27.4`
  comment in `go.mod.tmpl`) and a module-versions negative case were added.
  Red first: with the sweep condition disabled on a scratch copy the test
  reported 6 FAILs (the three plants, each with its exit and findings lines
  "want ... got []"); with it, 45 passed, 0 failed.
* **Amendment, sweep lookahead (coordinator's review of a second
  repository, 2026-12-11).** The sweep's lookahead is `(?!\w|\.\d)`, so a
  token followed by a period (`go1.27.4.`, `go 1.26.11.`,
  `go1.27.4.linux-amd64.tar.gz`) is caught; `v1.26.3` stays unmatched. Plant
  `stray-before-period` (three lines). Red first: with the old lookahead
  `(?![\w.])` on a scratch copy it failed (want three findings, got none; 45
  passed, 2 FAIL lines); with the new one 47 passed, 0 failed, and the real
  tree is clean in `--docs` mode.
* **Phase 2.** The eight lines edited with the editor tool; `GOWORK=off go
  mod tidy` and `go mod tidy -diff` exit 0, `go.sum` untouched. Amendment A3
  added to 0028-MADR.
* **Phase 3.** `make go-pin-check`, `python3 scripts/check_go_pin.py --docs`
  (by path), `make tidy-check`, `make vet`, `make docs-check`, `make
  disclosure-check`, `make check-records`, `make markdownlint`, `gofmt -l .`
  and `py_compile scripts/*.py` all exit 0. `GOWORK=off GOTOOLCHAIN=go1.27.5
  govulncheck ./...` exit 0, "No vulnerabilities found.". Cross builds for
  linux and windows exit 0. The release gate on the Linux machine (WSL)
  passed: "543 file(s) clean in 1 module(s) (gofmt, golangci-lint, go vet,
  go test, go mod tidy, govulncheck, apicheck, examples)", exit 0. The race
  run on this macOS machine passed (48 packages ok, exit 0).
  The Linux race run (`run-on-host --need linux --race`, served by the
  native Linux machine, not WSL) passed: 48 packages ok, status 0. `git tag
  --list` is unchanged; no edit to `README.md:21` or `docs/guides/migrating.md`.
  The sweep amendments above were made after the release gate and the race
  runs; they touch only `scripts/check_go_pin*.py`, which no Go gate reads, and
  the final run of the pin test, `make go-pin-check`, `--docs`, records and
  markdown checks followed them.
* **Phase 4.** Staged by path; the owner commits and pushes. CI on the push is
  the final check (not run here).
* **Deviation, 2026-12-11.** `make release-check` on the WSL distro failed
  127 ("make: command not found"; that host has no make). The recipe's own
  command, `python3 ./scripts/go-precheck.py` (`Makefile:147-148`), was run
  there instead, with the same gates. The Linux machine lacking `make` is the
  owner's to fix. The owner, 2026-12-11: "make is now installed on the 26.04
  wsl". Pass 2 reran `run-on-host --need linux -- make release-check`: it
  landed on the WSL distro (Ubuntu-26.04), printed `go-precheck: module .
  (543 file(s))` and then exited 1 after 297 s with no gate output. The rerun
  has not passed; open, reported to the coordinator. A separate `make
  --version` run through the same command landed on the native Linux machine
  (GNU Make 4.4.1), so `make` on the WSL distro is not itself shown.
  Resolved 2026-12-11 by the coordinator, by the step's other route (Phase 3
  step 4: "on this machine through `run-heavy -- make release-check`"):
  `run-heavy -- make -C <this repository> release-check` on this macOS machine
  over the staged tree printed `go-precheck: 543 file(s) clean in 1 module(s)
  (gofmt, golangci-lint, go vet, go test, go mod tidy, govulncheck, apicheck,
  examples).`, status 0, 170 s. So the tree passes the gate; the WSL distro's
  silent exit 1 is a host matter (its output after the module line did not come
  back), recorded in the coordinator's follow-ups, not this record's.
* **Pass 2, 2026-12-11.** Review fixes. (1) The `make release-check`
  deviation above is updated; the WSL rerun did not pass, and the step's
  other route, on this macOS machine, did (see the deviation's resolution). (2) Pins mode
  reports any `go-version:` key in a workflow (`go-version-key`) and reads a
  `go-version-file:` value before a trailing `#` comment; plants
  `go-version-key`, `go-version-key-pin`, `version-file-comment` and a
  negative `go-version-file: go.work # c`. Red first: the pass-1 script (from
  the index) on the new test reported 6 FAIL lines (want exit 1 and the
  finding, got exit 0 and none), 67 passed; the new script 73 passed, 0
  failed. (3) Plan header wording corrected. (4) Phase 3 step 7 lists the
  pin check's test data. (5) `plant` now asserts the output never holds the
  old version. `make go-pin-check`, `--docs` (by path), `check_ci_filters.py`,
  `actionlint`, `make check-records`, `make markdownlint` and `py_compile
  scripts/*.py` exit 0.
* **Deviation, 2026-12-11 (CI `modernize` failure folded in).** CI run
  48913191388 on `ab8bda8` failed in the `gates` job, step "vet, gofmt, tidy,
  modernize, lint": `make modernize` (`Makefile:81`, `go fix -diff`) printed
  rewrites in the `card` package and ended "go fix has suggestions for module .,
  GOOS=windows", exit 2. It predates this record: CI has failed at that step
  since `14e6568` (2026-12-09; runs 48224018592, 48321436459, 48570216438), the
  `card` package from `0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md`
  Phase 6; the tests passed on all three OSes. It blocks this record's CI-green
  exit. The owner, 2026-12-11: "Fold it into 0033". Reproduced first: `make
  modernize` on this macOS machine exit 2, the same four files for each of
  linux, darwin and windows. Applied with `go fix ./...` per GOOS (the same
  analyzers as the target's `-diff`); only the four named files changed:
  `card/card.go` (`strings.Split` loop to `strings.SplitSeq`), `card/glyphs.go`
  (`NumField`/`Field(i)` loop to `v.Fields()`), `card/review_test.go` and
  `card/typed_test.go` (`strings.Split` loops to `strings.SplitSeq`, three
  sites); 6 insertions, 6 deletions. After: `make modernize` exit 0 (all three
  GOOS), `gofmt -l .` empty, `make lint` exit 0, `go test -count=1 ./...` exit 0
  under `run-heavy`, `go test -race -count=1 ./...` through `run-on-host --need
  linux --race` exit 0 (48 packages ok), and `run-heavy -- make release-check`
  on this macOS machine exit 0 ("543 file(s) clean in 1 module(s) (gofmt,
  golangci-lint, go vet, go test, go mod tidy, govulncheck, apicheck,
  examples)"). The macOS race run was not repeated: the change is
  behaviour-preserving and the PLAN's earlier macOS race run passed. The
  coordinator then ran it on the changed tree, 2026-12-11: `run-heavy --
  go test -race -count=1 ./...` (`GOWORK=off`) on this macOS machine, status 0,
  149 s, 48 packages `ok`, no `FAIL` and no data race. Phase 3 step 5 is met
  on both hosts.
* **CI on the owner's push, 2026-12-11.** The owner committed the modernize
  fix as `31b4ab2a` and pushed it. CI run 48921225341 on `31b4ab2a` ended
  `success`: `modules`, `test` on `ubuntu-24.04`, `macos-15` and
  `windows-2025`, and `gates` passed; each setup step printed "Successfully
  set up Go version 1.27.5"; `gates`' govulncheck printed "No vulnerabilities
  found."; its "go pins" step printed `check_go_pin_test: 73 passed, 0 failed`
  and `check-go-pin: 0 finding(s)`. The first CI run on `ab8bda8` (48913191388)
  had failed only `gates`' modernize step, the failure since `14e6568` fixed
  above. Every exit criterion is met; this PLAN is `complete`. No tag (S17).
