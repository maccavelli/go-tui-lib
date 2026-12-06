---
status: in-progress
date: 2026-10-19
associated-madr: "0030-MADR-go-library-api-practices.md"
---
# Implement the Go library practices: a runnable example in every package, stated contracts, named errors, one logger shape, no package state, and the checks that keep them

Associated MADR: [0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)

Implements decisions D1–D12, closing the gaps of findings F5–F8, F10, F11
and F12, and writing the departures F1, F2 and F9 measured as rules. F3
and F4 found the library aligned and need no step. F13 and F14 are
constraints every step keeps.

**How this PLAN was proven before it was written.** Every change below was
built in a scratch clone of `879d41e`, outside the tree, step by step, in
the order given here. Each step's patch below is that clone's diff, taken
with `git write-tree` (no commit); `python3 -m tools.verify mutate` ran
every mutation listed, on copies; each example's `// Output:` is what the
example printed; and the four new conformance tests were run both on the
finished clone (they pass) and on an unfixed clone of `879d41e` with only
the new test file added, where they report exactly the 43 gaps the MADR
measured. The results are quoted in each step and summarised under
"Verification". Executing a step means applying its patch and running its
commands; the PLAN leaves no edit to be worked out.

The first full gate run on the finished clone failed one gate,
`modernize`, on two lines of the new examples: `go fix` asked for
`strings.SplitSeq` in `ExamplePicker`, and for `keymap.Default{Keys: q,
Command: id}`, the promoted fields set directly, in `ExampleDispatcher`.
Both were applied, and the patches below carry them; the gates were then
run again (V4).

## Current-baseline reconciliation (2026-12-05, 0031-PLAN P1)

**Authority and approval boundary.** The original PLAN below is preserved as
the parallel line's design and execution record. Its Step 2–9 embedded patches,
`v0.12.0` API baseline, pre-v2 imports, `palette/frecency.go` paths and release
dependencies are historical and **not executable against the merged tree**.
The current baseline is `6d58513` on `main`; fetched `origin/HEAD` is
`2928c3d`; 0008-PLAN is complete and `v2.1.0` released the upstream palette.
The current API implementation is `palette/recents.go` and
`palette.WithLogger(slog.Handler)`. The current API-diff baseline is selected
by `scripts/go-apicheck.py`; the 0031 review reported `against v2.12.1, 0
incompatible change(s)` and P1 verifies it again.

The current inventory, produced with `GOWORK=off go list -json ./...` and a
read of every public package's `_test.go` files, is **37 public packages: 18
with examples and 19 without**. `launch/run.go:14–15` still declares
`newProgram`, and `launch/restore.go:22–24` still declares `save`. No current
release is blocked by this PLAN.

0031-PLAN P2 owns only the `Frecency` zero-value implementation; 0031-PLAN P3
owns only duplicate canonical amendment detection in `check_records.py`.
Overlapping living documentation belongs to 0027-PLAN Phases B–F. The C1–C5
continuation below covers the remaining 0030 decisions and is **specified but
not authorized to execute** by 0031-PLAN. It requires its own explicit
approval, including its file list and phase boundaries.

### Disposition of the original Steps 1–9

| Old step | Current evidence | Disposition and single owner |
| :--- | :--- | :--- |
| 1, records | Committed on the parallel line and renumbered at the merge | Historical, completed. P1 of 0031-PLAN corrects the merge premises; no patch application. |
| 2, palette and fuzzy | The parallel implementation was dropped; upstream `palette` and `fuzzy` have examples and released APIs | Historical, not replayable. 0031-PLAN P2 owns only zero `Frecency`; Q2-A keeps the released logger. No other palette patch survives as work to apply. |
| 3, stateful contracts | Surviving comments and `termsvc`/`workspace` tests; `LoadError` fix and test survive; zero `Frecency` still panics | Executed portions preserved. 0031-PLAN P2 completes `Frecency`; C3 owns the current contract check. |
| 4, errors and method comments | The comment changes survive the merge | Executed, preserved. C4 re-reads the 14 error contracts; 0027-PLAN Phase D owns broader exported-name documentation. |
| 5, launch seams | `newProgram` and `save` remain package variables | Not executed. C2 owns the current option-based refactor and its mutation proofs. |
| 6, examples | Existing examples pass; 19 public packages still have none | Not executed. C1 owns exactly the 19 paths listed below, not the old 15-package inventory. |
| 7, conformance | No `internal/conformance/api_test.go` exists | Not executed. C3 owns the four API checks and planted-source proofs. 0031-PLAN P3's record checker is separate. |
| 8, AGENTS and architecture | Neither current file states the complete old rule set; D7's old logger rule is also obsolete | Not executed. C4 owns technical API rules; 0027-PLAN owns overlapping living-document corrections and index work. |
| 9, close-out | `v0.13.0` and the old release handoff no longer exist | Obsolete as written. C5 closes only the approved current continuation, with then-current API and host gates. |

### Disposition of old acceptance A1–A12

| Criterion | Current disposition and verification |
| :--- | :--- |
| A1, four checks and fixture test | Unmet. C3 adds them and runs `GOWORK=off go test ./internal/conformance/ -count=1`. |
| A2, exactly 43 gaps at `879d41e` | Historical measurement, not a current count. C3 proves each new check on named planted sources and records the current failures independently. |
| A3, examples everywhere | Existing examples pass, but 19 packages lack one. C1 adds them and runs `GOWORK=off go test ./... -run '^Example' -count=1`. |
| A4, 14 type contracts | Surviving Step 3 comments cover the other types; `Frecency` lacks its zero-value statement. 0031-PLAN P2 completes it; C3 verifies all 14. |
| A5, four behavior tests | `TestNotifierZeroValue`, `TestModelZeroValue` and `TestLoadErrorWithoutErr` survive. The old `TestFrecencyZeroValue` is absent; 0031-PLAN P2 supplies the `TestFrecencyZero*` suite and controls. |
| A6, 14 error documents | Surviving Step 4 comments are evidence; C4 re-reads each against its implementation. No inaccurate keyword gate is added. |
| A7, logger parameter | Superseded, not migrated. `GOWORK=off go doc ./palette WithLogger` must show `func WithLogger(h slog.Handler) Option`. |
| A8, launch seams and assignment check | Unmet. C2 removes both variables; C3 adds and proves `TestNoPackageVariableIsAssigned`. |
| A9, `v0.12.0` API comparison | Superseded by the then-current tag selected by `scripts/go-apicheck.py`. P1 records `v2.12.1`; C5 records its own baseline and empty allow-file status. |
| A10, all gates | Historical outputs are not current evidence. 0031-PLAN P4 verifies its own scope; C5 reruns the complete continuation gates. |
| A11, every old mutation killed | The 18 old results remain historical. 0031-PLAN P2/P3 prove their own checks; C1–C4 define and run fresh mutations for every new check. |
| A12, policy documents | Unmet. C4 writes the current D9–D11 rules and records the actual handler/logger exception rather than the superseded D7 rule. |

### Current ownership by decision D1–D12

| Decision | Current evidence and remaining work | Owner and verification |
| :--- | :--- | :--- |
| D1, sequencing | Old pre-release order is obsolete; current phases and owners are these tables | 0031-PLAN P1 records the map; C5 accepts only an approved C1–C4 completion. |
| D2, examples | 19 public packages lack examples | C1 adds the 19 examples and runs every example; C3 enforces presence. |
| D3, zero values | Only `Frecency` behavior and doc remain among the old behavior fixes | 0031-PLAN P2 implements it; C3 checks the 14 contracts. |
| D4, concurrency | Step 3 phrasing survives; `Frecency` is already mutex-protected | C3 checks the statements; 0031-PLAN P2 race-tests the changed store. |
| D5, named errors and panics | Step 4 comments survive; semantic error review cannot be reduced to keywords | C4 re-reads the 14 functions and two panic contracts; no new mechanical semantic gate. |
| D6, exported comments | Three old methods are commented; 0027 has a broader exported-name inventory | 0027-PLAN Phase D owns prose; C3 checks only exported types, functions and methods, including `Error` and `String`. |
| D7, logger | Released and current signature is `WithLogger(slog.Handler)` | Closed by 0031-PLAN Q2-A/P1 documentation. No production change or second option. |
| D8, package state | Both launch variables remain; no general assignment check exists | C2 injects the seams; C3 checks assignments in production and tests. |
| D9, concrete engines and justified interfaces | The signatures remain; the technical rule is not written as one current policy | C4 updates `AGENTS.md` without changing APIs; 0027 reviews only overlapping prose. |
| D10, contexts spanning updates | `palette` retains `opening` and `search` contexts with their cancellation reasons | C4 records the narrow exception in `AGENTS.md`; no engine refactor. |
| D11, rules and checks documented | Current policy is incomplete and must not repeat superseded D7 | C4 updates `AGENTS.md`, `docs/architecture.md`, this PLAN and the index; 0027-PLAN owns its B/C/D/F documents. |
| D12, every check seen to fail | Old mutation results do not prove new code | 0031-PLAN P2/P3 and C1–C4 each keep named negative controls and full logs outside the repository. |

### C1 — Add the 19 missing package examples (not authorized)

**Exact new files:** `ask/asktea/example_test.go`,
`command/example_test.go`, `command/commandtea/example_test.go`,
`glyph/example_test.go`, `inline/example_test.go`,
`inline/inlinetest/example_test.go`, `keymap/example_test.go`,
`keymap/keymaptea/example_test.go`, `layout/example_test.go`,
`lineedit/lineedittea/example_test.go`, `safetext/example_test.go`,
`stream/streamtest/example_test.go`, `termcap/termcaptest/example_test.go`,
`termkey/example_test.go`, `termsvc/example_test.go`,
`termsvc/termsvctea/example_test.go`, `theme/example_test.go`,
`tuitest/example_test.go`, and `when/example_test.go`.

1. For each package, derive one example from its actual public API and existing
   tests. Use an `// Output:` assertion whenever the call can run without a
   terminal or `testing.TB`; otherwise make it compile-only. First run each
   output example with an empty expected output and record the intended
   mismatch; do not write an expectation that was not observed.
2. Run `GOWORK=off go test ./... -run '^Example' -count=1` and the package
   tests. Run `make pre-add-check FILES="<the 19 example files>"`. No
   production file changes are in C1; a defect one exposes is a deviation,
   not something to hide by weakening the example.
3. Record each example name, its initial expected-output failure and the final
   results in this PLAN before its own commit.

### C2 — Replace launch's mutable test seams (not authorized)

**Exact files:** `launch/option.go`, `launch/restore.go`, `launch/run.go`,
`launch/run_test.go`.

1. Add unexported `newProgram` and `save` fields to `options`, default them to
   `tea.NewProgram` and `saveState` in `runWith`, pass `save` into `saveAll`,
   and delete both package variables. Tests inject through `optionFunc`; no
   exported option or API is added.
2. Preserve every existing assertion. Convert `countSaves` to an injected
   option, replace nil-model `newProgram` swaps with an injected failing
   constructor, and ensure every fake-terminal run supplies the fake save.
   Diff the test assertions explicitly so no case silently reaches
   `saveState`.
3. In scratch copies, prove `TestRunNotStarted` and the crash/end tests fail
   when `runWith` ignores `o.save`, and `TestRunNotStarted` fails when it
   ignores `o.newProgram`. Assert each mutation anchor and read full logs.
4. Run `GOWORK=off go test ./launch/... -count=1`, `GOWORK=off go test -race
   ./launch/... -count=1`, and `make pre-add-check FILES="launch/option.go
   launch/restore.go launch/run.go launch/run_test.go"`.

### C3 — Add current API-conformance checks (not authorized)

**Exact files:** a new `internal/conformance/api_test.go`, and the package
comment in `internal/conformance/conformance_test.go`. Standard library only;
no `go.mod` or `go.sum` change.

1. Implement `TestEveryPackageHasAnExample`,
   `TestStatefulTypesStateTheirContracts`,
   `TestEveryExportedNameIsDocumented` and
   `TestNoPackageVariableIsAssigned` over packages listed per module with
   `GOWORK=off`. Use `go/doc.Examples`, parsed comments, and type-checked
   assignment resolution as appropriate. D6 here covers exported types,
   functions and methods; 0027-PLAN's broader field/interface/prose inventory
   is not reimplemented.
2. Add `TestAPIChecksFindEachRule` with valid and invalid planted sources for
   every check, including generic pointer returns, line-broken contract
   phrases, `Error` and `String`, external tests, range assignments, `delete`,
   `clear`, address-taking, and other-package variables. Require exact rule,
   file and line diagnostics, and assert that every named case ran.
3. Before relying on the checks, run them against the current unfixed tree
   and require the intended example, `Frecency` contract and launch-state
   failures. Prove a clean case only after the violating fixtures fail. Run
   each fixture test against a scratch copy with its detector disabled and
   require the intended harness failure.
4. Run `GOWORK=off go test ./internal/conformance/ -count=1`, `GOWORK=off go
   test ./... -count=1`, and `make pre-add-check
   FILES="internal/conformance/api_test.go
   internal/conformance/conformance_test.go"` after C1, C2 and 0031-PLAN P2
   have landed.

### C4 — Write the current technical policy (not authorized)

**Exact files:** `AGENTS.md`, `docs/architecture.md`,
`docs/decisions/0030-MADR-go-library-api-practices.md`, this PLAN, and
`docs/README.md`. Any further 0027 document belongs to that PLAN's own
approved phase and is not edited by C4.

1. In `AGENTS.md`, record the example rule, zero-value and concurrency
   contracts, named-error review, exported-comment rule, no assigned package
   variables, concrete engine parameters, justified interface returns, and
   the narrow context-in-struct exception. State the actual logger decision:
   `command.SlogAuditor` takes `*slog.Logger`; released
   `palette.WithLogger` takes `slog.Handler`; no compatibility-breaking
   unification or redundant option is required.
2. In `docs/architecture.md`, describe the new C3 checks and their limits.
   Do not claim that error meaning, arbitrary prose or historical facts are
   mechanically proven. Update this PLAN and the index only with factual
   execution status.
3. Coordinate with 0027-PLAN rather than duplicating it: Phase B owns wrong
   living statements, Phase C missing feature descriptions, Phase D exported
   comments, and Phase F index currency. C4 changes no phase status there.
4. Run `make markdownlint check-records docs-check disclosure-check` and the
   identifier checks. Review every technical statement against current code,
   then commit C4 separately after the required approval.

### C5 — Close the current continuation (not authorized)

**Exact files:** this PLAN,
`docs/decisions/0030-MADR-go-library-api-practices.md`, and `docs/README.md`.

1. Verify every D1–D12 row and the revised A1–A12 dispositions against the
   resulting tree. Record what was not done and why; do not mark historical
   patches as executed.
2. Run all package and race tests, `make apicheck`, `make release-check`, and
   the required Windows, Linux and macOS verification on the exact close-out
   tree. Record the selected API tag, empty allow-file status, every negative
   control, redacted host/toolchain identities and full verdicts.
3. Set this PLAN `complete` only when C1–C4 and every revised acceptance
   criterion hold. Close-out is a separate commit after its own approval;
   there is no release, tag, branch operation or push.

## Goal

Done means each of these holds, on the development host and on CI:

1. `go test ./internal/conformance/ -count=1` passes with four new tests,
   `TestEveryPackageHasAnExample`, `TestStatefulTypesStateTheirContracts`,
   `TestEveryExportedNameIsDocumented` and `TestNoPackageVariableIsAssigned`,
   and `TestAPIChecksFindEachRule` proves each on planted sources.
2. Every one of the 15 public packages has a runnable example, and
   `go test ./... -run '^Example'` passes.
3. The 14 types a package function returns by pointer say "zero value"
   and "safe for concurrent use" in their doc comments; a zero
   `palette.Frecency`, `termsvc.Notifier` and `workspace.Model` each behave
   as their constructors' values, pinned by tests.
4. The 14 error-returning functions of MADR F8 name their errors, and the
   three undocumented methods have comments.
5. No package-level variable is assigned outside its declaration, tests
   included: `launch`'s two seams are options.
6. `palette.WithLogger` takes a `*slog.Logger`.
7. `make apicheck` reports "against v0.12.0, 0 incompatible change(s)",
   and `scripts/apicheck.allow` is empty.
8. AGENTS.md's API conventions state the rules, and its "Pre-add checks"
   list the new failures.
9. [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md) Step 9 is
   unblocked.

## Scope

### Facts re-read before writing (2026-10-19, at `879d41e`)

| Fact | Source | Step |
| :--- | :--- | :--- |
| `879d41e` is HEAD: the MADR as proposed, over Step 8 (`221ba62`); `v0.12.0` is the newest tag; `palette` and `fuzzy` are in no tag | `git log -1`, `git tag`, `git ls-tree v0.12.0 palette` | all |
| `Frecency`'s options already read a half-life of 0 or less, and a maximum below 1, as the defaults | `palette/frecency.go:66-75`, `:85-90` | 2 |
| `WithLogger(h slog.Handler)`, wrapped by `slog.New` in `newEngine`; `report` skips a nil logger | `palette/options.go:81`; `palette/engine.go:117-123`, `:493-499` | 2 |
| `WithLogger` is called twice in tests, both `WithLogger(slog.NewTextHandler(&log, nil))` | `palette/engine_test.go:389`, `:540` | 2 |
| `Wrap` with no options builds `&Model[M]{M: m}`, and finds the model's methods at call time | `workspace/model.go:51-56`; `Cursor`, `PlainView` and `Keys` at `:110`, `:126`, `:134` | 3 |
| `Notifier`'s `timeout` is read only behind a backend, which only `WithBackend` sets | `termsvc/notify.go:195`, `:281-291` | 3 |
| `LoadError.Error` calls `e.Err.Error()` with no nil check; `TestLoadErrorText` requires every case to unwrap to its error | `keymap/vscode.go:30-47`; `keymap/vscode_test.go:247-261` | 3 |
| The error paths of the 14 functions | MADR F8's table, and `command/dispatch.go:104-137`, `:151-190`; `command/gate.go:110-150`; `command/decode.go:210-232`; `layout/layout.go:298-352`; `layout/size.go:116-170`; `termcap/report.go:63-95`; `termsvc/termsvc.go:58-70` | 4 |
| `newProgram` and `save` are package variables; eight test lines swap them; `runWith` already takes `open` as a parameter; `optionFunc` is `launch`'s own adapter | `launch/run.go:13-14`, `:52`; `launch/restore.go:14-16`; `launch/run_test.go:89-101`, `:137-170`, `:201`, `:243`, `:283-297`; `launch/option.go:22-24` | 5 |
| No test in the repository calls `t.Parallel()` | `grep -rn 't\.Parallel()'` → 0 | 5 |
| `internal/conformance` parses with `go/parser`, type-checks with `go/types` and a source importer, one per module from its directory, and proves its rules on planted sources | `internal/conformance/conformance_test.go:216-247`, `:301-369`, `:589-697` | 7 |
| `go/doc.Examples` finds runnable examples in parsed test files | the standard library, `go doc go/doc Examples` | 7 |

### In scope (the only files any step may touch)

| Step | Paths |
| :--- | :--- |
| 1 | this PLAN (new); `docs/decisions/0030-MADR-go-library-api-practices.md`; `docs/decisions/0008-MADR-command-palette.md`; `docs/decisions/0008-PLAN-command-palette.md`; `docs/README.md` |
| 2 (0008-PLAN Step 8a) | `palette/doc.go`, `engine.go`, `engine_test.go`, `example_test.go` (new), `frecency.go`, `frecency_test.go`, `options.go`, `picker.go`; `fuzzy/example_test.go` (new), `fuzzy/index.go` |
| 3 | `command/registry.go`; `fuzzy/index.go`, `matcher.go`; `keymap/keymap.go`, `matcher.go`, `vscode.go`, `vscode_test.go`; `launch/launchtest/launchtest.go`; `layout/layout.go`; `termcap/prober.go`; `termcap/termcaptest/termcaptest.go`; `termsvc/notify.go`, `zero_test.go` (new); `workspace/model.go`, `zero_test.go` (new) |
| 4 | `command/args.go`, `command.go`, `dispatch.go`, `panic.go`, `result.go`; `keymap/keymap.go`, `vscode.go`; `layout/layout.go`, `size.go`; `termcap/report.go`; `termsvc/termsvc.go` |
| 5 | `launch/option.go`, `restore.go`, `run.go`, `run_test.go` |
| 6 | `example_test.go` (new) in `command`, `glyph`, `keymap`, `layout`, `termcap/termcaptest`, `termsvc`, `theme`, `tuitest`, `when` |
| 7 | `internal/conformance/api_test.go` (new), `internal/conformance/conformance_test.go` |
| 8 | `AGENTS.md`, `docs/architecture.md` |
| 9 | this PLAN, `docs/decisions/0030-MADR-go-library-api-practices.md`, `docs/README.md` |

No module is added and no `go.mod` changes. No exported name is added
except the examples' test functions; `palette.WithLogger`'s parameter
changes, in a package no tag holds.

### Out of scope

* **Narrowing the seven engine parameters, returning concrete types from
  the adapters, and taking the contexts out of `palette`'s engine:**
  rejected by the MADR (option C); D9 and D10 write them down as rules.
* **A usable zero `command.Registry` or `termcap.Prober`:** rejected by
  the MADR ("Alternatives inside A"); both say "not usable".
* **A check that a doc names its errors:** D5 is kept by review, since a
  keyword search was wrong on 68 of 81 functions (MADR F8).
* **Doc comments on exported constants and variables:** not measured, and
  not in D6.
* **0008-PLAN Step 9** (the palette guide, the docs tree, the `v0.13.0`
  release): it stays there, and runs after this PLAN.
* **`scripts/go-examples.py`** (`make examples`), the framework-examples
  gate, which is a different thing from Go's `Example` functions.
* `git push` and tags, which are the owner's.

## Prerequisites

* The MADR is `accepted` (2026-10-19, Step 1 records it).
* 0008-PLAN has run through Step 8, committed as `221ba62`.
* The owner approves this PLAN.

## Rules for every step

0008-PLAN's "Rules for every step" apply, as written there for
`tools/verify`. In short:

1. **Order.** Each step's packages compile, pass their tests and pass the
   gates before the next step starts.
2. **Applying a step.** The step's patch, from this PLAN, is written to a
   scratch file with the agent's file tool, never a shell heredoc, and
   applied with `git apply --check <file>` then `git apply <file>`. Each
   must exit 0; a patch that does not apply is a deviation (Rule 7).
3. **Checks,** with output to a scratch file and the exit status taken
   before any filter: `python3 -m tools.verify gates --label 19s<N>` over
   the step's files, the default list; its `release-check` runs
   `pre-add-check`, golangci-lint, `go mod tidy -diff`, workspace mode,
   the modules check, `make apicheck` and `make examples`.
4. **Mutation proofs.** `python3 -m tools.verify mutate` over the step's
   list, below; every mutation is killed, and the record quotes each
   failure line.
5. **Identifiers.** The identifier scan runs over the step's diff before
   each handoff, as in 0008-PLAN (Rule 5 there).
6. **Commit.** One commit per step, made by the owner with
   `git commit --no-edit`. The agent stages and commits nothing, and stops
   at the end of each step with its evidence in the execution record.
   Pushes and tags are the owner's, on an explicit ask.
7. **Deviations.** Anything a step meets that this PLAN does not cover
   stops the work: the agent offers resolutions, and records the owner's
   choice as a dated entry here, and in the MADR when a decision or fact
   changes, before going on.

## Cross-cutting contracts

* **C1. No incompatible change against `v0.12.0`.** `make apicheck`
  reports 0 at every step, and `scripts/apicheck.allow` stays empty. Step
  2's `WithLogger` change keeps this only because `palette` is in no tag.
* **C2. No new dependency.** `go.mod` and `go.sum` do not change, and the
  new conformance checks use the standard library alone (MADR F14).
* **C3. No test is weakened.** Existing tests change in three places only,
  each forced by a signature or a seam, and each keeps every assertion it
  had: the two `WithLogger` calls wrap their handler in `slog.New` (Step
  2); `TestLoadErrorText` is untouched, and the no-`Err` cases get their
  own test (Step 3); `launch`'s tests pass options where they swapped
  package variables, and assert the same counts and errors (Step 5). **This
  is the contract most at risk:** rewriting `launch`'s tests is where an
  assertion could be dropped to make them pass, and where a missing option
  would let the real `saveState` read a fake terminal's descriptor. Step 5
  lists every changed test line.
* **C4. Every new check is seen to fail** on planted sources, on the
  unfixed tree, and under mutation, before it is relied on (MADR D12).
* **C5. Every stated contract is true.** A "ready to use" zero value is
  pinned by a test; a concurrency statement says what the code does (MADR
  F6).
* **C6. No internal identifier** in committed content.

## Dependency and delivery order

```text
Step 1 records
  └─ Step 2  palette, fuzzy (0008-PLAN Step 8a)
       └─ Steps 3, 4, 5, 6  contracts, errors and comments, launch, examples
            └─ Step 7  conformance checks (fail until 2–6 are in)
                 └─ Step 8  AGENTS.md, architecture.md
                      └─ Step 9  close-out
                           └─ 0008-PLAN Step 9: docs and the v0.13.0 release
```

Steps 3 to 6 touch different lines and pass alone, but run in the order
given, since each patch is the diff from the one before it.

## Implementation Steps

### Step 1: records

* **0030-MADR:** `status: accepted`.
* **This PLAN:** new, `status: proposed`; `in-progress` when the owner
  approves it.
* **0008-MADR A10** (D7, D1.1): `WithLogger(*slog.Logger)`; §4's failure
  bullet and A3 items 7 and 9 struck through and annotated; `date`.
* **0008-PLAN:** the In-scope row for Step 8a; Step 8a, after Step 8;
  Step 9's examples bullet struck and moved, and Step 9 waiting for this
  PLAN; D10 in a new "Step 8a" execution record; `date`.
* **`docs/README.md`:** the 0030-MADR row `accepted`; a 0030-PLAN row
  `proposed`; the 0008-MADR row "A4–A10 accepted".
* **Commands:** `npx --yes markdownlint-cli2@0.23.2 docs/README.md`, and
  the identifier scan over the records' diff.
* **Expected:** markdownlint "0 issues"; the scan finds nothing.
* **Commit:** these records alone, under AGENTS.md's bootstrap exception.

### Step 2: `palette` and `fuzzy` (0008-PLAN Step 8a; D1.1, D2, D3, D4, D5, D7, D10)

Run as 0008-PLAN's Step 8a, and recorded there.

| File | Change |
| :--- | :--- |
| `palette/frecency.go` | the zero value is ready to use: `decayed` reads a zero half-life as `DefaultHalfLife`, `evict` a zero maximum as `DefaultMaxEntries`, `Record` makes the map; the type doc says so (D3); `WriteTo` names its errors (D5) |
| `palette/frecency_test.go` | `TestFrecencyZeroValue`: 501 IDs recorded a minute apart into a zero `Frecency` and `NewFrecency()`, then a half-life; the scores, the written file and a read back agree |
| `palette/picker.go` | "not safe for concurrent use", and "Its zero value is not usable; call NewPicker." (D3, D4) |
| `palette/options.go`, `engine.go`, `doc.go` | `WithLogger(l *slog.Logger)`; the engine keeps `l` (D7, MADR 0008 A10) |
| `palette/engine_test.go` | the two `WithLogger` calls pass `slog.New(...)` of the same handler (C3) |
| `palette/engine.go` | `opening` and `search` say why they keep a context (D10) |
| `fuzzy/index.go` | `NewIndex` and `Update` name their panic beyond `math.MaxInt32` candidates (D5) |
| `palette/example_test.go` | `ExamplePicker`: a workspace, a `Static` provider of themes, `SetQuery("dark")`, the view; a small loop runs the commands as Bubble Tea does |
| `fuzzy/example_test.go` | `ExampleMatcher_Rank`: five file names ranked against "go" |

**The patch:**

````diff
diff --git a/fuzzy/example_test.go b/fuzzy/example_test.go
new file mode 100644
index 0000000..ce62fcf
--- /dev/null
+++ b/fuzzy/example_test.go
@@ -0,0 +1,24 @@
+package fuzzy_test
+
+import (
+	"fmt"
+	"slices"
+
+	"github.com/maccavelli/go-tui-lib/fuzzy"
+)
+
+// ExampleMatcher_Rank ranks file names against a query, best first: the
+// grade decides, then the value within it. A name that does not match is
+// left out.
+func ExampleMatcher_Rank() {
+	files := []string{"README.md", "cmd/root.go", "go.mod", "internal/render.go", "logo.svg"}
+	m := fuzzy.NewMatcher("go")
+	for _, r := range m.Rank(slices.Values(files), func(s string) string { return s }, 0) {
+		fmt.Printf("%-20s %s\n", r.Item, r.Score.Grade)
+	}
+	// Output:
+	// go.mod               exact
+	// cmd/root.go          boundary
+	// internal/render.go   boundary
+	// logo.svg             subsequence
+}
diff --git a/fuzzy/index.go b/fuzzy/index.go
index f9c13cb..26cf5ad 100644
--- a/fuzzy/index.go
+++ b/fuzzy/index.go
@@ -74,6 +74,8 @@ type Index struct {
 }
 
 // NewIndex indexes candidates, which it keeps without copying their text.
+// It panics on more than math.MaxInt32 candidates, since it records each
+// candidate's position as an int32.
 func NewIndex(candidates []string, opts ...IndexOption) *Index {
 	cfg := indexConfig{minOverlap: DefaultMinOverlap, maxCandidates: DefaultMaxCandidates}
 	for _, o := range opts {
@@ -138,7 +140,8 @@ func (ix *Index) At(i int) string { return ix.cands[i] }
 // Update returns a new Index of this one's candidates less those at the
 // indexes in remove, then add, with the same options. This one is left as
 // it was, so a search may go on reading it. The new index is built afresh,
-// in time proportional to its size.
+// in time proportional to its size. Like NewIndex, it panics on more than
+// math.MaxInt32 candidates.
 func (ix *Index) Update(add []string, remove []int) *Index {
 	drop := make(map[int]bool, len(remove))
 	for _, i := range remove {
diff --git a/palette/doc.go b/palette/doc.go
index 3f5bce0..bd93076 100644
--- a/palette/doc.go
+++ b/palette/doc.go
@@ -14,7 +14,7 @@
 // with one ID keep the better score.
 //
 // A provider that returns an error, or panics, is contained: its error goes
-// to the slog.Handler WithLogger gives, never to the screen, which shows
+// to the *slog.Logger WithLogger gives, never to the screen, which shows
 // one muted row naming the provider, and the other providers go on.
 //
 // Optional capabilities are found by type assertion: a Discoverer lists hits
diff --git a/palette/engine.go b/palette/engine.go
index a243881..71746ea 100644
--- a/palette/engine.go
+++ b/palette/engine.go
@@ -42,6 +42,10 @@ type source struct {
 
 // opening is one opening of the palette: the context its providers start
 // and search under, which closing cancels, and what was decided at open.
+// It keeps that context, which the context package advises against,
+// because an opening spans many Update calls and Update takes no
+// context: the palette creates it, and keeps its cancel beside it
+// (docs/decisions/0030-MADR-go-library-api-practices.md D10).
 type opening struct {
 	ctx    context.Context
 	cancel context.CancelFunc
@@ -61,7 +65,8 @@ type startState struct {
 // cancels, and the channel its providers send on. Its messages carry a
 // pointer to it, so a picker takes only its own current search's: the
 // workspace gives every open overlay every message it does not know
-// (docs/decisions/0008-MADR-command-palette.md A6).
+// (docs/decisions/0008-MADR-command-palette.md A6). It keeps its context
+// for the reason opening keeps its own.
 type search struct {
 	ctx      context.Context
 	cancel   context.CancelFunc
@@ -105,7 +110,7 @@ type kept struct {
 // it.
 type engine struct {
 	cfg     config
-	log     *slog.Logger // nil without WithLogger
+	log     *slog.Logger // nil without WithLogger, or with a nil one
 	sources []source
 	open    *opening
 	cur     *search
@@ -115,11 +120,8 @@ type engine struct {
 }
 
 func newEngine(opts ...Option) *engine {
-	e := &engine{cfg: newConfig(opts), ids: map[string]int{}}
-	if e.cfg.logger != nil {
-		e.log = slog.New(e.cfg.logger)
-	}
-	return e
+	cfg := newConfig(opts)
+	return &engine{cfg: cfg, log: cfg.logger, ids: map[string]int{}}
 }
 
 // register adds a provider. A When that does not parse leaves the provider
diff --git a/palette/engine_test.go b/palette/engine_test.go
index fc15e62..1c72e86 100644
--- a/palette/engine_test.go
+++ b/palette/engine_test.go
@@ -386,7 +386,7 @@ func TestBatchBounds(t *testing.T) {
 func TestFailuresContained(t *testing.T) {
 	synctest.Test(t, func(t *testing.T) {
 		var log bytes.Buffer
-		l := newLoop(t, WithLogger(slog.NewTextHandler(&log, nil)))
+		l := newLoop(t, WithLogger(slog.New(slog.NewTextHandler(&log, nil))))
 		l.e.register(words("good", "alpha", "apple"), Availability{})
 		l.e.register(&fake{name: "erring", search: func(context.Context, Input, func(Hit) bool) error {
 			return errors.New("disk on fire")
@@ -537,7 +537,7 @@ deliver:
 func TestAvailability(t *testing.T) {
 	synctest.Test(t, func(t *testing.T) {
 		var log bytes.Buffer
-		l := newLoop(t, WithLogger(slog.NewTextHandler(&log, nil)))
+		l := newLoop(t, WithLogger(slog.New(slog.NewTextHandler(&log, nil))))
 		editor, all, bad := words("editor", "x"), words("all", "x"), words("bad", "x")
 		l.e.register(editor, Availability{When: "editorFocus"})
 		l.e.register(all, Availability{})
diff --git a/palette/example_test.go b/palette/example_test.go
new file mode 100644
index 0000000..a62b616
--- /dev/null
+++ b/palette/example_test.go
@@ -0,0 +1,97 @@
+package palette_test
+
+import (
+	"fmt"
+	"strings"
+	"sync"
+
+	tea "charm.land/bubbletea/v2"
+	"github.com/charmbracelet/colorprofile"
+	"github.com/charmbracelet/x/ansi"
+
+	"github.com/maccavelli/go-tui-lib/glyph"
+	"github.com/maccavelli/go-tui-lib/layout"
+	"github.com/maccavelli/go-tui-lib/palette"
+	"github.com/maccavelli/go-tui-lib/theme"
+	"github.com/maccavelli/go-tui-lib/workspace"
+)
+
+// note is a pane that shows one line.
+type note string
+
+func (n note) Update(tea.Msg) (workspace.Pane, tea.Cmd) { return n, nil }
+func (n note) View(int, int) string                     { return string(n) }
+
+// loop runs commands as Bubble Tea does, each in a goroutine of its own,
+// and hands their messages to the workspace until none is left.
+type loop struct {
+	w    *workspace.Workspace
+	msgs chan tea.Msg
+	wg   sync.WaitGroup
+}
+
+func (l *loop) run(cmd tea.Cmd) {
+	if cmd == nil {
+		return
+	}
+	l.wg.Add(1)
+	go func() { l.msgs <- cmd() }()
+}
+
+// settle delivers messages until every command has returned and its
+// message has been handled.
+func (l *loop) settle() {
+	done := make(chan struct{})
+	go func() { l.wg.Wait(); close(done) }()
+	for {
+		select {
+		case m := <-l.msgs:
+			switch m := m.(type) {
+			case tea.BatchMsg:
+				for _, c := range m {
+					l.run(c)
+				}
+			case nil:
+			default:
+				l.run(l.w.Update(m))
+			}
+			l.wg.Done()
+		case <-done:
+			return
+		}
+	}
+}
+
+// ExamplePicker opens the palette over a workspace, with one provider of
+// themes, and searches it. A program passes every message to the
+// workspace, and Bubble Tea runs the commands; here a small loop does.
+func ExamplePicker() {
+	plain := theme.New(colorprofile.NoTTY, theme.Unknown, glyph.ASCII())
+	w := workspace.New(layout.Pane{ID: "main"}, map[layout.PaneID]workspace.Pane{"main": note("editor")},
+		workspace.WithTheme(plain))
+	w.Update(tea.WindowSizeMsg{Width: 60, Height: 12})
+
+	p := palette.NewPicker(w)
+	p.Register(palette.Static("themes", []palette.Item{
+		{ID: "dark", Text: "Theme: Dark"},
+		{ID: "light", Text: "Theme: Light"},
+		{ID: "solarized", Text: "Theme: Solarized Dark"},
+	}), palette.Availability{})
+
+	l := &loop{w: w, msgs: make(chan tea.Msg, 64)}
+	l.run(p.Open())
+	l.settle()
+	l.run(w.Update(palette.SetQuery("dark")))
+	l.settle()
+	// The selected row is bold and the matched letters underlined;
+	// ansi.Strip leaves the text.
+	for line := range strings.SplitSeq(ansi.Strip(p.View(40, 5)), "\n") {
+		fmt.Println(strings.TrimRight(line, " "))
+	}
+	// Output:
+	// > dark
+	// > Theme: Dark
+	//   Theme: Solarized Dark
+	//
+	//                                   1 of 2
+}
diff --git a/palette/frecency.go b/palette/frecency.go
index 879f1fa..a7078ea 100644
--- a/palette/frecency.go
+++ b/palette/frecency.go
@@ -41,6 +41,9 @@ var ErrRecentsVersion = errors.New("palette: unknown recents version")
 //
 // A Frecency is safe for concurrent use: the picker records on the event
 // loop while a Recents provider reads it from its own goroutine.
+//
+// The zero value is an empty Frecency with the default half-life and
+// maximum, ready to use.
 type Frecency struct {
 	mu       sync.Mutex
 	halfLife time.Duration
@@ -97,7 +100,7 @@ func (f *Frecency) decayed(e frecent, now time.Time) float64 {
 	if dt <= 0 {
 		return e.score
 	}
-	return e.score * math.Exp2(-float64(dt)/float64(f.halfLife))
+	return e.score * math.Exp2(-float64(dt)/float64(cmp.Or(f.halfLife, DefaultHalfLife)))
 }
 
 // Record adds one use of id, now. An empty ID, or one longer than
@@ -109,6 +112,9 @@ func (f *Frecency) Record(id string) {
 	f.mu.Lock()
 	defer f.mu.Unlock()
 	now := time.Now()
+	if f.entries == nil {
+		f.entries = map[string]frecent{}
+	}
 	f.entries[id] = frecent{score: f.decayed(f.entries[id], now) + 1, at: now}
 	f.evict(now)
 }
@@ -128,7 +134,8 @@ func (f *Frecency) Score(id string) float64 {
 // lowest, then the oldest, then the greatest ID first, so the choice is
 // total.
 func (f *Frecency) evict(now time.Time) {
-	if len(f.entries) <= f.max {
+	limit := cmp.Or(f.max, DefaultMaxEntries)
+	if len(f.entries) <= limit {
 		return
 	}
 	ids := slices.SortedFunc(maps.Keys(f.entries), func(a, b string) int {
@@ -141,7 +148,7 @@ func (f *Frecency) evict(now time.Time) {
 		}
 		return cmp.Compare(a, b)
 	})
-	for _, id := range ids[f.max:] {
+	for _, id := range ids[limit:] {
 		delete(f.entries, id)
 	}
 }
@@ -160,7 +167,7 @@ type recentEntry struct {
 }
 
 // WriteTo writes the scores as versioned JSON, by ID, and returns the bytes
-// written.
+// written. Its error is the JSON encoder's, or w's.
 func (f *Frecency) WriteTo(w io.Writer) (int64, error) {
 	f.mu.Lock()
 	file := recentsFile{Version: recentsVersion, Entries: make([]recentEntry, 0, len(f.entries))}
diff --git a/palette/frecency_test.go b/palette/frecency_test.go
index b6611cb..5c6b6ac 100644
--- a/palette/frecency_test.go
+++ b/palette/frecency_test.go
@@ -4,6 +4,7 @@ import (
 	"bytes"
 	"context"
 	"errors"
+	"fmt"
 	"math"
 	"slices"
 	"strings"
@@ -73,6 +74,42 @@ func TestFrecencyEvicts(t *testing.T) {
 	})
 }
 
+// TestFrecencyZeroValue: a zero Frecency records, decays, evicts, writes
+// and reads as NewFrecency() does (docs/decisions/0030-MADR-go-library-api-practices.md D3).
+func TestFrecencyZeroValue(t *testing.T) {
+	synctest.Test(t, func(t *testing.T) {
+		var zero Frecency
+		made := NewFrecency()
+		for i := range DefaultMaxEntries + 1 {
+			id := fmt.Sprintf("id%03d", i)
+			zero.Record(id)
+			made.Record(id)
+			time.Sleep(time.Minute)
+		}
+		time.Sleep(DefaultHalfLife)
+		if z, m := zero.Score("id500"), made.Score("id500"); z != m || m == 0 {
+			t.Errorf("a half-life later, zero scores %v and NewFrecency %v; want the same, not 0", z, m)
+		}
+		var zb, mb bytes.Buffer
+		if _, err := zero.WriteTo(&zb); err != nil {
+			t.Fatal(err)
+		}
+		if _, err := made.WriteTo(&mb); err != nil {
+			t.Fatal(err)
+		}
+		if !bytes.Equal(zb.Bytes(), mb.Bytes()) {
+			t.Errorf("zero wrote a different file from NewFrecency's:\n%.200s\n%.200s", zb.String(), mb.String())
+		}
+		var back Frecency
+		if _, err := back.ReadFrom(bytes.NewReader(zb.Bytes())); err != nil {
+			t.Fatal(err)
+		}
+		if b, m := back.Score("id500"), made.Score("id500"); b != m {
+			t.Errorf("a zero Frecency read back %v; want %v", b, m)
+		}
+	})
+}
+
 // TestFrecencyJSON: a round trip is exact; an unknown member, an unknown
 // version, input over 1 MiB, an ID over 1024 bytes, a duplicate ID and a
 // negative score are refused, and leave the scores as they were.
diff --git a/palette/options.go b/palette/options.go
index a3bdbe8..3e4f21c 100644
--- a/palette/options.go
+++ b/palette/options.go
@@ -49,7 +49,7 @@ func (f optionFunc) apply(c *config) { f(c) }
 
 type config struct {
 	limit       int
-	logger      slog.Handler
+	logger      *slog.Logger
 	grouping    Grouping
 	goos        string
 	placeholder string
@@ -75,10 +75,11 @@ func newConfig(opts []Option) config {
 // DefaultLimit.
 func WithLimit(n int) Option { return optionFunc(func(c *config) { c.limit = n }) }
 
-// WithLogger sends each provider's failure to h, as an error record with
-// the provider's name and the error. Without it a failure is only shown,
+// WithLogger sends each provider's failure to l, as an error record with
+// the provider's name and the error, as command.SlogAuditor takes its
+// logger. A nil l logs nothing: without a logger a failure is only shown,
 // as a row naming the provider.
-func WithLogger(h slog.Handler) Option { return optionFunc(func(c *config) { c.logger = h }) }
+func WithLogger(l *slog.Logger) Option { return optionFunc(func(c *config) { c.logger = l }) }
 
 // WithGrouping sets how results are ordered. The default is ByScore.
 func WithGrouping(g Grouping) Option { return optionFunc(func(c *config) { c.grouping = g }) }
diff --git a/palette/picker.go b/palette/picker.go
index 14c17fb..afd2e22 100644
--- a/palette/picker.go
+++ b/palette/picker.go
@@ -116,8 +116,9 @@ func navigation(id command.ID) bool {
 // method and keymap from the workspace each time it draws, so it follows
 // the terminal's background and a rebuilt keymap while open.
 //
-// A Picker is a workspace.Pane, and runs on the workspace's loop: its
-// methods are called from the program's Update, never concurrently.
+// A Picker is a workspace.Pane, and runs on the workspace's loop. It is not
+// safe for concurrent use: its methods are called from the program's
+// Update. Its zero value is not usable; call NewPicker.
 type Picker struct {
 	w     *workspace.Workspace
 	e     *engine
````

**Commands and expected results:**

```text
go test ./palette/ ./fuzzy/ -count=1
  → ok, both
go test ./palette/ -run ExamplePicker -race -count=50
  → ok (measured: 50 runs, no failure, no race; the loop is not timing-bound)
python3 -m tools.verify mutate <the list below>
  → mutate: 7 killed, 0 survived, 0 errors
python3 -m tools.verify gates --label 19s2 <the step's files>
  → every gate passes
```

**Mutations** (`tools.verify mutate` format):

```json
[
 {
  "name": "S2-1 D3: a zero Frecency's half-life is not defaulted",
  "file": "palette/frecency.go",
  "old": "cmp.Or(f.halfLife, DefaultHalfLife)",
  "new": "f.halfLife",
  "test": [
   "-run",
   "TestFrecencyZeroValue",
   "./palette/"
  ]
 },
 {
  "name": "S2-2 D3: a zero Frecency's map is not made",
  "file": "palette/frecency.go",
  "old": "\tif f.entries == nil {\n\t\tf.entries = map[string]frecent{}\n\t}\n",
  "new": "",
  "test": [
   "-run",
   "TestFrecencyZeroValue",
   "./palette/"
  ]
 },
 {
  "name": "S2-3 D3: a zero Frecency's maximum is not defaulted",
  "file": "palette/frecency.go",
  "old": "\tlimit := cmp.Or(f.max, DefaultMaxEntries)\n",
  "new": "\tlimit := f.max\n",
  "test": [
   "-run",
   "TestFrecencyZeroValue",
   "./palette/"
  ]
 },
 {
  "name": "S2-4 D7: the logger WithLogger gives is dropped",
  "file": "palette/engine.go",
  "old": "log: cfg.logger,",
  "new": "log: nil,",
  "test": [
   "./palette/"
  ]
 },
 {
  "name": "S2-5 D7: a nil logger is written to",
  "file": "palette/engine.go",
  "old": "\tif e.log == nil {\n\t\treturn\n\t}\n\te.log.LogAttrs",
  "new": "\te.log.LogAttrs",
  "test": [
   "./palette/"
  ]
 },
 {
  "name": "S2-6 D2: ExamplePicker sees a Static provider's items",
  "file": "palette/providers.go",
  "old": "return staticProvider{name: name, items: slices.Clone(items)}",
  "new": "return staticProvider{name: name}",
  "test": [
   "-run",
   "ExamplePicker",
   "./palette/"
  ]
 },
 {
  "name": "S2-7 D2: ExampleMatcher_Rank shows the best first",
  "file": "fuzzy/rank.go",
  "old": "\t\tif before(a, b) {\n",
  "new": "\t\tif before(b, a) {\n",
  "test": [
   "-run",
   "ExampleMatcher_Rank",
   "./fuzzy/"
  ]
 }
]
```

Measured on the scratch clone, each killed:

| Mutation | Killed by |
| :--- | :--- |
| S2-1 half-life not defaulted | `TestFrecencyZeroValue`: "a half-life later, zero scores 0 and NewFrecency 0.49996561888149244; want the same, not 0" |
| S2-2 map not made | `TestFrecencyZeroValue`: "panic: assignment to entry in nil map" |
| S2-3 maximum not defaulted | `TestFrecencyZeroValue`: "zero wrote a different file from NewFrecency's" |
| S2-4 the logger is dropped | `TestFailuresContained`: `the log lacks "provider=erring"`; `TestAvailability`: "the log lacks the bad availability" |
| S2-5 a nil logger is written to | a nil-pointer panic, from a test with no logger |
| S2-6 `ExamplePicker` sees no items | `ExamplePicker`: its output differs |
| S2-7 `Rank` ranks worst first | `ExampleMatcher_Rank`: its output differs |

### Step 3: every stateful type states its contract (D3, D4)

| File | Change |
| :--- | :--- |
| `command/registry.go` | "safe for concurrent use" (replacing "safe for use from any goroutine"); not usable, call `NewRegistry` |
| `fuzzy/index.go`, `fuzzy/matcher.go` | not usable, call `NewIndex`, `NewMatcher` |
| `keymap/keymap.go`, `keymap/matcher.go` | not usable, call `New`, `NewDispatcher` |
| `launch/launchtest/launchtest.go` | `Terminal`: "safe for concurrent use" (replacing "safe for use from several goroutines"); `Pipe`: "safe for concurrent use"; both not usable |
| `termcap/prober.go` | not safe for concurrent use; not usable, call `NewProber` |
| `termcap/termcaptest/termcaptest.go` | safe for concurrent use except `SetRunTimeout`, which is called before `Run`; not usable |
| `termsvc/notify.go` | not safe for concurrent use; its commands may run on any goroutine; "The zero value is ready to use, and is NewNotifier() with no options." |
| `workspace/model.go` | not safe for concurrent use; "The zero value hosts the zero M, as Wrap of it does." |
| `layout/layout.go` | `Context`: "Solve makes a Context; its zero value is not usable." |
| `keymap/vscode.go` | `LoadError.Error` with no `Err` returns the place alone, and its doc says so |
| `termsvc/zero_test.go` | `TestNotifierZeroValue`: before the terminal is known, after its caps, after blur and after focus, a zero `Notifier` and `NewNotifier()` give the same `Sequence` and the same `Notify` result |
| `workspace/zero_test.go` | `TestModelZeroValue`: `*Wrap(textinput.Model{})` is deeply equal to the zero `Model[textinput.Model]`; `textinput` has the `SetWidth`, `Focus` and `Cursor` methods `Wrap` looks for |
| `keymap/vscode_test.go` | `TestLoadErrorWithoutErr`: a located `LoadError` and the zero one give `"keymap: k.json:2:3 (/0/key)"` and `"keymap:"` |

**The patch:**

````diff
diff --git a/command/registry.go b/command/registry.go
index 46e1ebe..673cdb2 100644
--- a/command/registry.go
+++ b/command/registry.go
@@ -52,7 +52,8 @@ func (e *codedError) ExitCode() int { return e.code }
 
 // Registry holds commands and runs them. Reads walk an immutable snapshot
 // and take no lock; writes copy it and publish a new one. A Registry is
-// safe for use from any goroutine.
+// safe for concurrent use. Its zero value is not usable; call
+// NewRegistry.
 type Registry struct {
 	mu       sync.Mutex // serialises writers, and Attach and detach
 	snap     atomic.Pointer[snapshot]
diff --git a/fuzzy/index.go b/fuzzy/index.go
index 26cf5ad..afaa20e 100644
--- a/fuzzy/index.go
+++ b/fuzzy/index.go
@@ -63,7 +63,7 @@ func WithMaxCandidates(n int) IndexOption {
 // Matcher's Normalizer is not applied.
 //
 // An Index is immutable and safe for concurrent use; Update makes the next
-// one.
+// one. Its zero value is not usable; call NewIndex.
 type Index struct {
 	cands  []string
 	folded []string // each candidate, case folded rune by rune
diff --git a/fuzzy/matcher.go b/fuzzy/matcher.go
index aee835e..5c48687 100644
--- a/fuzzy/matcher.go
+++ b/fuzzy/matcher.go
@@ -30,7 +30,7 @@ type term struct {
 }
 
 // Matcher is a compiled query. It is immutable after NewMatcher and safe
-// for concurrent use.
+// for concurrent use. Its zero value is not usable; call NewMatcher.
 type Matcher struct {
 	query      string
 	terms      []term
diff --git a/keymap/keymap.go b/keymap/keymap.go
index f5d8728..45f7b31 100644
--- a/keymap/keymap.go
+++ b/keymap/keymap.go
@@ -172,7 +172,8 @@ type Resolved struct {
 }
 
 // Keymap is a built set of bindings. It does not change after New, and is
-// safe for concurrent use; Rebuild gives a new one.
+// safe for concurrent use; Rebuild gives a new one. Its zero value is not
+// usable; call New.
 type Keymap struct {
 	settings  Settings
 	defaults  []Default
diff --git a/keymap/matcher.go b/keymap/matcher.go
index 6fd3892..bdd8df5 100644
--- a/keymap/matcher.go
+++ b/keymap/matcher.go
@@ -34,7 +34,8 @@ type TimeoutMsg struct{ gen uint64 }
 // binding, chords, and leader sequences, with a timeout (MADR §6). It is
 // a state machine driven by Update, with no goroutine: its one timer is
 // the command Update returns, which Bubble Tea runs. It is not safe for
-// concurrent use; the program's Update calls it.
+// concurrent use; the program's Update calls it. Its zero value is not
+// usable; call NewDispatcher.
 type Dispatcher struct {
 	k       *Keymap
 	path    Path       // the path the pending sequence started on
diff --git a/keymap/vscode.go b/keymap/vscode.go
index 2d1e37d..bd69e91 100644
--- a/keymap/vscode.go
+++ b/keymap/vscode.go
@@ -26,7 +26,7 @@ type LoadError struct {
 }
 
 // Error is "keymap: file:line:col (pointer): err", as much of the place as
-// is known.
+// is known. With no Err, it is the place alone.
 func (e *LoadError) Error() string {
 	var b strings.Builder
 	b.WriteString("keymap: ")
@@ -40,6 +40,9 @@ func (e *LoadError) Error() string {
 	if e.Pointer != "" {
 		fmt.Fprintf(&b, " (%s)", e.Pointer)
 	}
+	if e.Err == nil {
+		return strings.TrimSuffix(b.String(), " ")
+	}
 	if b.Len() > len("keymap: ") {
 		b.WriteString(": ")
 	}
diff --git a/keymap/vscode_test.go b/keymap/vscode_test.go
index f08bddf..b0cfef5 100644
--- a/keymap/vscode_test.go
+++ b/keymap/vscode_test.go
@@ -241,6 +241,22 @@ func TestLoadShapes(t *testing.T) {
 	}
 }
 
+// TestLoadErrorWithoutErr: a LoadError with no Err says where, and does
+// not panic (docs/decisions/0030-MADR-go-library-api-practices.md D3).
+func TestLoadErrorWithoutErr(t *testing.T) {
+	for _, c := range []struct {
+		e    LoadError
+		want string
+	}{
+		{LoadError{File: "k.json", Line: 2, Col: 3, Pointer: "/0/key"}, "keymap: k.json:2:3 (/0/key)"},
+		{LoadError{}, "keymap:"},
+	} {
+		if got := c.e.Error(); got != c.want {
+			t.Errorf("Error() = %q; want %q", got, c.want)
+		}
+	}
+}
+
 // TestLoadErrorText: the message names as much of the place as is known,
 // and Unwrap is the error there. A reader's error is a *LoadError naming
 // the file.
diff --git a/launch/launchtest/launchtest.go b/launch/launchtest/launchtest.go
index dc5065e..8560f1b 100644
--- a/launch/launchtest/launchtest.go
+++ b/launch/launchtest/launchtest.go
@@ -30,7 +30,8 @@ import (
 )
 
 // Terminal is a fake terminal stream: a reader and a writer that say they
-// are a terminal, with a size. It is safe for use from several goroutines.
+// are a terminal, with a size. It is safe for concurrent use. Its zero
+// value is not usable; call NewTerminal.
 type Terminal struct {
 	mu     sync.Mutex
 	ready  *sync.Cond // signalled when input arrives or the terminal closes
@@ -105,7 +106,8 @@ func (t *Terminal) Output() string {
 
 // Pipe is a stream that is not a terminal: input to read, as a redirected
 // standard input gives it, and a writer that keeps what is written, as a
-// redirected standard output takes it.
+// redirected standard output takes it. A Pipe is safe for concurrent use.
+// Its zero value is not usable; call NewPipe.
 type Pipe struct {
 	mu  sync.Mutex
 	in  *strings.Reader
diff --git a/layout/layout.go b/layout/layout.go
index 0c78c70..81d6566 100644
--- a/layout/layout.go
+++ b/layout/layout.go
@@ -280,7 +280,7 @@ func (p Plan) All() iter.Seq2[PaneID, Rect] {
 
 // Context carries the state and collects the plan while a tree is
 // arranged. A custom Node uses Place for its leaves and Arrange for its
-// children.
+// children. Solve makes a Context; its zero value is not usable.
 type Context struct {
 	state  State
 	plan   *Plan
diff --git a/termcap/prober.go b/termcap/prober.go
index 6412df4..f1644af 100644
--- a/termcap/prober.go
+++ b/termcap/prober.go
@@ -140,6 +140,9 @@ func WithConsoleHost(f func() (classic, ok bool)) Option {
 // By default it subscribes to mode 2031 once the terminal supports it, so
 // the program must restore the terminal before it exits: quit with Quit,
 // or send Restore's bytes first.
+//
+// A Prober is not safe for concurrent use; the program's Update calls it.
+// Its zero value is not usable; call NewProber.
 type Prober struct {
 	timeout      time.Duration
 	added        []Query
diff --git a/termcap/termcaptest/termcaptest.go b/termcap/termcaptest/termcaptest.go
index 5e2e99c..6fd7d58 100644
--- a/termcap/termcaptest/termcaptest.go
+++ b/termcap/termcaptest/termcaptest.go
@@ -169,7 +169,9 @@ type StopMsg struct{}
 // program to quit after StopMsg, unless SetRunTimeout sets another.
 const DefaultRunTimeout = 10 * time.Second
 
-// Terminal is a scripted fake terminal speaking a Profile.
+// Terminal is a scripted fake terminal speaking a Profile. It is safe for
+// concurrent use, except SetRunTimeout, which is called before Run. Its
+// zero value is not usable; call NewTerminal.
 type Terminal struct {
 	profile Profile
 
diff --git a/termsvc/notify.go b/termsvc/notify.go
index 5d40629..004a2d7 100644
--- a/termsvc/notify.go
+++ b/termsvc/notify.go
@@ -228,6 +228,10 @@ const (
 // termcap.EnvCaps through Update(termcap.CapsMsg{Caps: …}), and writes
 // Sequence's bytes to the terminal itself
 // (docs/decisions/0014-MADR-native-integration-api.md W2).
+//
+// A Notifier is not safe for concurrent use; the program's Update calls
+// it. The commands it returns may run on any goroutine. The zero value is
+// ready to use, and is NewNotifier() with no options.
 type Notifier struct {
 	protocol Protocol
 	policy   Policy
diff --git a/termsvc/zero_test.go b/termsvc/zero_test.go
new file mode 100644
index 0000000..7f9dfdd
--- /dev/null
+++ b/termsvc/zero_test.go
@@ -0,0 +1,38 @@
+package termsvc
+
+import (
+	"reflect"
+	"testing"
+
+	tea "charm.land/bubbletea/v2"
+
+	"github.com/maccavelli/go-tui-lib/termcap"
+)
+
+// TestNotifierZeroValue: a zero Notifier skips, encodes and sends as
+// NewNotifier() does, before it knows the terminal and its focus and after
+// (docs/decisions/0030-MADR-go-library-api-practices.md D3).
+func TestNotifierZeroValue(t *testing.T) {
+	x := Notification{Title: "Done", Body: "3 files", ID: "build"}
+	var zero Notifier
+	made := NewNotifier()
+	for _, msg := range []tea.Msg{
+		nil,
+		termcap.CapsMsg{Caps: caps(termcap.BrandKitty, termcap.NoMux, termcap.Supported)},
+		tea.BlurMsg{},
+		tea.FocusMsg{},
+	} {
+		if msg != nil {
+			zero.Update(msg)
+			made.Update(msg)
+		}
+		zs, zr := zero.Sequence(x)
+		ms, mr := made.Sequence(x)
+		if zs != ms || zr != mr {
+			t.Errorf("after %T: zero's Sequence is %q, %v; NewNotifier's %q, %v", msg, zs, zr, ms, mr)
+		}
+		if z, m := sent(t, zero.Notify(x)), sent(t, made.Notify(x)); !reflect.DeepEqual(z, m) {
+			t.Errorf("after %T: zero's Notify gives %+v; NewNotifier's %+v", msg, z, m)
+		}
+	}
+}
diff --git a/workspace/model.go b/workspace/model.go
index 37c0e04..3f912b7 100644
--- a/workspace/model.go
+++ b/workspace/model.go
@@ -17,6 +17,9 @@ type Bubble[M any] interface {
 // PaneFocusMsg and PaneBlurMsg become calls on the hosted model, found by
 // type assertion or given by an option; every other message reaches the
 // model's own Update.
+//
+// A Model is not safe for concurrent use; the workspace calls it from the
+// program's Update. The zero value hosts the zero M, as Wrap of it does.
 type Model[M Bubble[M]] struct {
 	// M is the hosted model. A program may read and set it between updates.
 	M M
diff --git a/workspace/zero_test.go b/workspace/zero_test.go
new file mode 100644
index 0000000..896fd65
--- /dev/null
+++ b/workspace/zero_test.go
@@ -0,0 +1,18 @@
+package workspace
+
+import (
+	"reflect"
+	"testing"
+
+	"charm.land/bubbles/v2/textinput"
+)
+
+// TestModelZeroValue: a zero Model is the Model Wrap makes of the zero M,
+// for a model with the methods Wrap looks for, too
+// (docs/decisions/0030-MADR-go-library-api-practices.md D3).
+func TestModelZeroValue(t *testing.T) {
+	var zero Model[textinput.Model]
+	if wrapped := *Wrap(textinput.Model{}); !reflect.DeepEqual(wrapped, zero) {
+		t.Errorf("Wrap of the zero textinput.Model is not the zero Model:\n%+v", wrapped)
+	}
+}
````

**Commands and expected results:**

```text
go test ./keymap/ ./termsvc/ ./workspace/ ./command/ ./fuzzy/ ./launch/... ./layout/ ./termcap/... -count=1
  → ok, each
python3 -m tools.verify mutate <the list below>
  → mutate: 3 killed, 0 survived, 0 errors
python3 -m tools.verify gates --label 19s3 <the step's files>
  → every gate passes
```

**Mutations:**

```json
[
 {
  "name": "S3-1 D3: LoadError.Error panics without an Err",
  "file": "keymap/vscode.go",
  "old": "\tif e.Err == nil {\n\t\treturn strings.TrimSuffix(b.String(), \" \")\n\t}\n",
  "new": "",
  "test": [
   "-run",
   "TestLoadErrorWithoutErr",
   "./keymap/"
  ]
 },
 {
  "name": "S3-2 D3: NewNotifier differs from the zero Notifier",
  "file": "termsvc/notify.go",
  "old": "\tn := &Notifier{timeout: defaultBackendTimeout}\n",
  "new": "\tn := &Notifier{timeout: defaultBackendTimeout, policy: Always}\n",
  "test": [
   "-run",
   "TestNotifierZeroValue",
   "./termsvc/"
  ]
 },
 {
  "name": "S3-3 D3: Wrap resolves a method when it is built",
  "file": "workspace/model.go",
  "old": "\tp := &Model[M]{M: m}\n",
  "new": "\tp := &Model[M]{M: m, keys: func(M) []key.Binding { return nil }}\n",
  "test": [
   "-run",
   "TestModelZeroValue",
   "./workspace/"
  ]
 }
]
```

| Mutation | Killed by |
| :--- | :--- |
| S3-1 `LoadError.Error` panics without an `Err` | `TestLoadErrorWithoutErr`: a nil-pointer panic |
| S3-2 `NewNotifier` sets `policy: Always` | `TestNotifierZeroValue`: `after <nil>: zero's Sequence is "", focus-unknown; NewNotifier's "\a", …` |
| S3-3 `Wrap` sets a method when it builds | `TestModelZeroValue`: "Wrap of the zero textinput.Model is not the zero Model" |

The doc statements are checked by Step 7's
`TestStatefulTypesStateTheirContracts`, which on the tree before this step
and Step 2 reports 21 missing phrases (Verification, V2).

### Step 4: every function names its errors, and every method has a comment (D5, D6)

| Function | Its doc now says |
| :--- | :--- |
| `command.ArgsOf` | its error wraps the JSON encoder's |
| `command.Registry.Run` | a request that does not run: `ErrUnknown`, `ErrUnavailable` or `ErrRefused`, wrapped, or an `*ArgError`; a refusal wraps the gate's error, a `*PanicError` when the gate panicked; a request that runs: its handler's error, a `*PanicError` wrapping `ErrPanicked`, or ctx's error before the loop takes a Loop command |
| `command.WriteResult` | the encoder's or `w`'s error, wrapped; an unknown `Format` |
| `keymap.Keymap.Rebuild` | its keymap and error are `New`'s |
| `keymap.ExportVSCode` | the encoder's or `w`'s error, wrapped |
| `layout.Solve` | `ErrBadArea`, `ErrStateVersion` wrapped, `ErrDuplicatePane`, and the first `Arrange` error: `ErrDuplicatePane`, `ErrBadSize` or `ErrBadSplitName`, wrapped |
| `layout`'s sentinel block | "Errors returned by Solve, and by the Arrange methods of this package's nodes", and `ErrStateVersion` |
| `layout.Context.Place`, `Context.Arrange`, `Pane.Arrange`, `Responsive.Arrange`, `Split.Arrange` | each its own error, as its code returns it |
| `termcap.Report` | `w`'s error, or with `WithReportJSON` the encoder's |
| `termsvc.Link` | `ErrScheme` for a scheme it does not link; `url.Parse`'s error |
| `command.ArgError.Error`, `PanicError.Error`, `Scope.String` | a comment (D6) |

`palette.Frecency.WriteTo`, the 14th, is in Step 2.

**The patch:**

````diff
diff --git a/command/args.go b/command/args.go
index 020211c..d016e0b 100644
--- a/command/args.go
+++ b/command/args.go
@@ -20,6 +20,8 @@ type ArgError struct {
 	Reason string
 }
 
+// Error is "command: argument <path>: <reason>", or "command: arguments:
+// <reason>" when Path is empty.
 func (e *ArgError) Error() string {
 	if e.Path == "" {
 		return "command: arguments: " + e.Reason
@@ -97,6 +99,7 @@ func MustNew[A any](id ID, title string, run func(ctx context.Context, inv *Invo
 // ArgsOf encodes a as a request's arguments: deterministic JSON, with a
 // time.Duration in the string form New's schema accepts ("1m30s"). It is
 // how a program's own command line builds Request.Args from its flags.
+// Its error wraps the JSON encoder's, for a value it cannot encode.
 func ArgsOf[A any](a A) (jsontext.Value, error) {
 	b, err := jsonv2.Marshal(a, jsonv2.Deterministic(true), jsonv2.WithMarshalers(durationMarshalers))
 	if err != nil {
diff --git a/command/command.go b/command/command.go
index e3de9a8..2fbba18 100644
--- a/command/command.go
+++ b/command/command.go
@@ -232,6 +232,7 @@ type Scope string
 // Global is the scope of a command that applies everywhere.
 const Global Scope = ""
 
+// String is the scope's name, or "global" for Global.
 func (s Scope) String() string {
 	if s == Global {
 		return "global"
diff --git a/command/dispatch.go b/command/dispatch.go
index 1d689c8..cbb344b 100644
--- a/command/dispatch.go
+++ b/command/dispatch.go
@@ -48,6 +48,14 @@ func (r *Registry) Dispatch(ctx context.Context, req Request) tea.Cmd {
 // sends a LoopMsg and waits until the loop has run it or ctx ends. Its
 // Result.Cmd goes to the program, and the Result Run returns has none.
 // Without WithLoop, a Loop command runs on Run's caller.
+//
+// A request that does not run gives an error wrapping ErrUnknown,
+// ErrUnavailable or ErrRefused, or an *ArgError for arguments that do not
+// fit or are over the limit. A refusal also wraps the gate's own error,
+// which is a *PanicError when the gate panicked. A request that runs gives
+// its handler's error; a *PanicError, wrapping ErrPanicked, when the
+// handler panicked; or ctx's error when ctx ends before the loop takes a
+// Loop command.
 func (r *Registry) Run(ctx context.Context, req Request) (Result, error) {
 	e, inv, d, err := r.admit(ctx, req)
 	if err != nil {
diff --git a/command/panic.go b/command/panic.go
index 05da5ae..e3abb73 100644
--- a/command/panic.go
+++ b/command/panic.go
@@ -17,6 +17,8 @@ type PanicError struct {
 	gate bool // the gate panicked, not the handler
 }
 
+// Error names the command, and whether its gate or its handler panicked.
+// It leaves out Value, which may hold a secret.
 func (e *PanicError) Error() string {
 	if e.gate {
 		return "command: " + string(e.ID) + ": gate panicked"
diff --git a/command/result.go b/command/result.go
index 32e3b79..f7c389d 100644
--- a/command/result.go
+++ b/command/result.go
@@ -52,6 +52,9 @@ func (f *Format) UnmarshalText(b []byte) error {
 // A time.Duration in Result.Value is written in its string form
 // ("1m30s"). Result.Cmd is not run: it is an effect for a Bubble Tea
 // program, and a command line has none to run it.
+//
+// Its error wraps the JSON encoder's, or w's; a Format it does not know
+// is an error too.
 func WriteResult(w io.Writer, res Result, f Format) error {
 	var out string
 	switch f {
diff --git a/keymap/keymap.go b/keymap/keymap.go
index 45f7b31..cb5730a 100644
--- a/keymap/keymap.go
+++ b/keymap/keymap.go
@@ -245,7 +245,7 @@ func cloneBinding(b Binding) Binding {
 
 // Rebuild is the keymap built again from the same defaults and layers with
 // new features and facts, as when a tea.KeyboardEnhancementsMsg or a late
-// probe reply arrives.
+// probe reply arrives. Its keymap and its error are New's.
 func (k *Keymap) Rebuild(f Features, facts KeyFacts) (*Keymap, error) {
 	s := k.settings
 	s.Features, s.Facts = f, facts
diff --git a/keymap/vscode.go b/keymap/vscode.go
index bd69e91..148d858 100644
--- a/keymap/vscode.go
+++ b/keymap/vscode.go
@@ -336,7 +336,8 @@ type vscodeBinding struct {
 // VS Code's spelling and indented with tabs, as VS Code writes the file.
 // LoadVSCode reads back the same bindings, but for their Location and the
 // space in their Args, and a scope named "global", which reads back as
-// command.Global. A <leader> placeholder is written as "<leader>".
+// command.Global. A <leader> placeholder is written as "<leader>". Its
+// error wraps the JSON encoder's, or w's.
 func ExportVSCode(w io.Writer, bindings iter.Seq[Binding]) error {
 	rows := []vscodeBinding{}
 	for b := range bindings {
diff --git a/layout/layout.go b/layout/layout.go
index 81d6566..b41a601 100644
--- a/layout/layout.go
+++ b/layout/layout.go
@@ -101,7 +101,7 @@ type Leaver interface {
 // Pane is a leaf: one pane, placed in the whole area it is given.
 type Pane struct{ ID PaneID }
 
-// Arrange places the pane.
+// Arrange places the pane, and returns Context.Place's error.
 func (p Pane) Arrange(area Rect, ctx *Context) error { return ctx.Place(p.ID, area) }
 
 // Leaves returns the pane's ID.
@@ -184,7 +184,7 @@ type Responsive struct {
 	Else  Node
 }
 
-// Arrange arranges the chosen node.
+// Arrange arranges the chosen node, and returns its error.
 func (r Responsive) Arrange(area Rect, ctx *Context) error {
 	if n := r.choose(area); n != nil {
 		return ctx.Arrange(n, area)
@@ -288,7 +288,9 @@ type Context struct {
 	splits map[string]bool // split names claimed in this solve
 }
 
-// Errors returned by Solve.
+// Errors returned by Solve, and by the Arrange methods of this package's
+// nodes. Solve also returns ErrStateVersion, wrapped, for a State of
+// another version.
 var (
 	ErrDuplicatePane = errors.New("layout: a pane is placed twice")
 	ErrBadArea       = errors.New("layout: the area has a negative size")
@@ -316,7 +318,7 @@ func (c *Context) claimSplit(name string) error {
 }
 
 // Place records pane id at r. A pane hidden by State, or given no cells, is
-// not placed.
+// not placed. A pane placed twice is an error wrapping ErrDuplicatePane.
 func (c *Context) Place(id PaneID, r Rect) error {
 	if _, dup := c.plan.Panes[id]; dup {
 		return fmt.Errorf("%w: %q", ErrDuplicatePane, id)
@@ -329,7 +331,8 @@ func (c *Context) Place(id PaneID, r Rect) error {
 	return nil
 }
 
-// Arrange arranges child n in area, as the i-th child of the current node.
+// Arrange arranges child n in area, as the i-th child of the current node,
+// and returns n's error. A nil n arranges nothing.
 func (c *Context) Arrange(n Node, area Rect) error {
 	if n == nil {
 		return nil
@@ -340,7 +343,11 @@ func (c *Context) Arrange(n Node, area Rect) error {
 // State returns the state Solve was given.
 func (c *Context) State() State { return c.state }
 
-// Solve arranges root in area, applying st.
+// Solve arranges root in area, applying st. It returns ErrBadArea for an
+// area of negative size, an error wrapping ErrStateVersion for a State of
+// another version, ErrDuplicatePane for a pane in the tree twice, and the
+// first error an Arrange returns: from this package's nodes, an error
+// wrapping ErrDuplicatePane, ErrBadSize or ErrBadSplitName.
 func Solve(root Node, area Rect, st State) (Plan, error) {
 	if area.W < 0 || area.H < 0 {
 		return Plan{}, ErrBadArea
diff --git a/layout/size.go b/layout/size.go
index b774391..144ed98 100644
--- a/layout/size.go
+++ b/layout/size.go
@@ -112,7 +112,10 @@ func (s Size) weight() int {
 }
 
 // Arrange divides area among the children that have a visible pane. It
-// first claims the split's name for this solve (see Split).
+// first claims the split's name for this solve (see Split). A name already
+// claimed, or one starting with "/", is an error wrapping ErrBadSplitName;
+// a child's invalid Size, or a negative Gap, one wrapping ErrBadSize; and a
+// child's error is returned as it is.
 func (s Split) Arrange(area Rect, ctx *Context) error {
 	if err := ctx.claimSplit(s.Name); err != nil {
 		return err
diff --git a/termcap/report.go b/termcap/report.go
index 74eecf8..cf4062f 100644
--- a/termcap/report.go
+++ b/termcap/report.go
@@ -59,7 +59,8 @@ var notQueried = map[string]string{
 // its reason token, or the reason a fact was not queried. The findings
 // follow, one per token. The text is ASCII, with no colour, so it can be
 // pasted into an issue. Lines longer than the width wrap under the value
-// column. WithReportJSON writes the same as JSON.
+// column. WithReportJSON writes the same as JSON. Its error is w's, or,
+// with WithReportJSON, the JSON encoder's.
 func Report(w io.Writer, c Caps, o ...ReportOption) error {
 	cfg := reportConfig{width: DefaultReportWidth}
 	for _, f := range o {
diff --git a/termsvc/termsvc.go b/termsvc/termsvc.go
index 96174c7..8d74799 100644
--- a/termsvc/termsvc.go
+++ b/termsvc/termsvc.go
@@ -52,8 +52,9 @@ var linkSchemes = []string{"http", "https", "file", "mailto"}
 
 // Link returns text as an OSC 8 hyperlink to rawURL, with params (such as
 // "id=x") on the opening sequence. It refuses any scheme but http, https,
-// file and mailto, and strips control bytes from the URL, the text and the
-// params. Lip Gloss's Style.Hyperlink is the styling path; Link is the
+// file and mailto with ErrScheme, and a URL that does not parse with
+// url.Parse's error, and strips control bytes from the URL, the text and
+// the params. Lip Gloss's Style.Hyperlink is the styling path; Link is the
 // validating one.
 func Link(rawURL, text string, params ...string) (string, error) {
 	rawURL = strip(rawURL)
````

**Commands and expected results:**

```text
go vet ./command/ ./keymap/ ./layout/ ./termcap/ ./termsvc/   → clean
go test ./command/ ./keymap/ ./layout/ ./termcap/ ./termsvc/ -count=1   → ok, each
python3 -m tools.verify gates --label 19s4 <the step's files>   → every gate passes
```

**Mutations:** none; the step changes comments only. D6's three comments
are checked by Step 7's `TestEveryExportedNameIsDocumented`, whose
mutation S7-4 removes one; D5 has no check (MADR D5), and the record quotes
each new sentence beside the code line it describes.

### Step 5: `launch`'s seams become options (D8.1)

| File | Change |
| :--- | :--- |
| `launch/run.go` | `var newProgram` deleted; `runWith` defaults `o.newProgram` to `tea.NewProgram` and `o.save` to `saveState`, and uses both; `saveAll` takes `save` |
| `launch/restore.go` | `var save` deleted |
| `launch/option.go` | `options` gains `newProgram` and `save`, which a test sets through an `optionFunc` of its own |
| `launch/run_test.go` | `countSaves` becomes `saves.option()`; `failingProgram()` replaces the nil-model swap; each of the five tests passes its options |

C3, line by line: `TestRunPlainWritesNothing` still counts builds (0),
through a `counted` option; `TestRunNotStarted` still expects
`ErrNotStarted` wrapping "InitialModel cannot be nil", and the counts;
`TestRunCrash` and `TestRunEndsAreNotCrashes` still expect 2 and 0
restores; `TestRunOpensAndClosesTTY` passes the counting option in every
case, as `countSaves(t)` replaced the seam in every case before, so no
case reaches the real `saveState`.

**The patch:**

````diff
diff --git a/launch/option.go b/launch/option.go
index 7860007..cdd4e8d 100644
--- a/launch/option.go
+++ b/launch/option.go
@@ -17,6 +17,11 @@ type options struct {
 	onStart   []func(*tea.Program)
 	program   []tea.ProgramOption
 	filter    func(tea.Model, tea.Msg) tea.Msg // on the program's own model
+
+	// A test replaces these, through an optionFunc of its own; Run uses
+	// tea.NewProgram and saveState.
+	newProgram func(tea.Model, ...tea.ProgramOption) *tea.Program
+	save       func(v any) (restore func() error, err error)
 }
 
 type optionFunc func(*options)
diff --git a/launch/restore.go b/launch/restore.go
index 34f98a6..19a08f1 100644
--- a/launch/restore.go
+++ b/launch/restore.go
@@ -11,10 +11,6 @@ type Restorer interface {
 	Restore() string
 }
 
-// save is the saved-state seam: it saves v's terminal state, and returns
-// what puts it back. Tests replace it.
-var save = saveState
-
 // saveState saves the state of a stream with a terminal descriptor, with
 // term.GetState, and does nothing for any other stream.
 func saveState(v any) (restore func() error, err error) {
diff --git a/launch/run.go b/launch/run.go
index be2ebca..17d078b 100644
--- a/launch/run.go
+++ b/launch/run.go
@@ -10,9 +10,6 @@ import (
 	"github.com/charmbracelet/x/term"
 )
 
-// newProgram is the program constructor seam. Tests replace it.
-var newProgram = tea.NewProgram
-
 // Run starts the TUI on the decision's targets, and returns the final model
 // as an M (docs/decisions/0013-MADR-cli-integration-helpers.md §7, A1.1 to
 // A1.4). The program passes its own ctx, typically from
@@ -60,12 +57,18 @@ func runWith[M tea.Model](ctx context.Context, s Streams, d Decision, m M, open
 	for _, f := range opts {
 		f.apply(&o)
 	}
+	if o.newProgram == nil {
+		o.newProgram = tea.NewProgram
+	}
+	if o.save == nil {
+		o.save = saveState
+	}
 
 	t, err := openTargets(s, d, open)
 	if err != nil {
 		return m, fmt.Errorf("%w: %w", ErrNotStarted, err)
 	}
-	restores, err := saveAll(t.in, t.out)
+	restores, err := saveAll(o.save, t.in, t.out)
 	if err != nil {
 		return m, errors.Join(fmt.Errorf("%w: saving the terminal's state: %w", ErrNotStarted, err), t.close())
 	}
@@ -91,7 +94,7 @@ func runWith[M tea.Model](ctx context.Context, s Streams, d Decision, m M, open
 		}))
 	}
 	popts = append(popts, o.program...)
-	p := newProgram(wrapped[M]{inner: m, st: st}, popts...)
+	p := o.newProgram(wrapped[M]{inner: m, st: st}, popts...)
 
 	var detach func()
 	if o.registry != nil {
@@ -238,9 +241,9 @@ func (t *targets) close() error {
 	return nil
 }
 
-// saveAll saves the state of in and out, once each when they are one
-// stream, and returns what puts them back.
-func saveAll(in io.Reader, out io.Writer) ([]func() error, error) {
+// saveAll saves the state of in and out with save, once each when they
+// are one stream, and returns what puts them back.
+func saveAll(save func(any) (func() error, error), in io.Reader, out io.Writer) ([]func() error, error) {
 	streams := []any{in}
 	if any(out) != any(in) {
 		streams = append(streams, out)
diff --git a/launch/run_test.go b/launch/run_test.go
index 5395f2f..aed75e7 100644
--- a/launch/run_test.go
+++ b/launch/run_test.go
@@ -86,19 +86,26 @@ func interactive() Decision {
 		Profile: colorprofile.ASCII, UIProfile: colorprofile.ASCII, Width: 80, Height: 24}
 }
 
-// saves replaces the saved-state seam for one test, and counts its saves
-// and restores.
+// saves counts a run's saves and restores of terminal state, in place of
+// the terminal's own.
 type saves struct{ saved, restored atomic.Int32 }
 
-func countSaves(t *testing.T) *saves {
-	c := &saves{}
-	old := save
-	save = func(any) (func() error, error) {
-		c.saved.Add(1)
-		return func() error { c.restored.Add(1); return nil }, nil
-	}
-	t.Cleanup(func() { save = old })
-	return c
+// option is the option that saves into c.
+func (c *saves) option() Option {
+	return optionFunc(func(o *options) {
+		o.save = func(any) (func() error, error) {
+			c.saved.Add(1)
+			return func() error { c.restored.Add(1); return nil }, nil
+		}
+	})
+}
+
+// failingProgram is a program Bubble Tea fails before Init, as it does
+// for a nil model.
+func failingProgram() Option {
+	return optionFunc(func(o *options) {
+		o.newProgram = func(_ tea.Model, p ...tea.ProgramOption) *tea.Program { return tea.NewProgram(nil, p...) }
+	})
 }
 
 // within runs f, failing t if it takes longer than d.
@@ -136,15 +143,15 @@ func (resetRestorer) Restore() string { return "<RESET>" }
 
 func TestRunPlainWritesNothing(t *testing.T) {
 	var built atomic.Int32
-	old := newProgram
-	newProgram = func(m tea.Model, o ...tea.ProgramOption) *tea.Program {
-		built.Add(1)
-		return old(m, o...)
-	}
-	t.Cleanup(func() { newProgram = old })
+	counted := optionFunc(func(o *options) {
+		o.newProgram = func(m tea.Model, p ...tea.ProgramOption) *tea.Program {
+			built.Add(1)
+			return tea.NewProgram(m, p...)
+		}
+	})
 	in, out, errw := terminal(80, 24), terminal(80, 24), terminal(80, 24)
 	d := Decision{Reason: ReasonCI}
-	got, err := Run(t.Context(), Streams{In: in, Out: out, Err: errw}, d, tm{keys: "start"}, WithRestorer(resetRestorer{}))
+	got, err := Run(t.Context(), Streams{In: in, Out: out, Err: errw}, d, tm{keys: "start"}, WithRestorer(resetRestorer{}), counted)
 	if !errors.Is(err, ErrNotStarted) || !strings.Contains(err.Error(), "launch.ci") {
 		t.Errorf("err = %v; want ErrNotStarted naming the reason", err)
 	}
@@ -160,13 +167,10 @@ func TestRunPlainWritesNothing(t *testing.T) {
 }
 
 func TestRunNotStarted(t *testing.T) {
-	c := countSaves(t)
-	old := newProgram
-	// A program that fails before Init: Bubble Tea refuses a nil model.
-	newProgram = func(_ tea.Model, o ...tea.ProgramOption) *tea.Program { return old(nil, o...) }
-	t.Cleanup(func() { newProgram = old })
+	c := &saves{}
 	out := terminal(80, 24)
-	r := runTM(t, t.Context(), Streams{In: blocking(t), Out: out}, interactive(), tm{keys: "given"}, WithRestorer(resetRestorer{}))
+	r := runTM(t, t.Context(), Streams{In: blocking(t), Out: out}, interactive(), tm{keys: "given"},
+		WithRestorer(resetRestorer{}), c.option(), failingProgram())
 	if !errors.Is(r.err, ErrNotStarted) || !strings.Contains(r.err.Error(), "InitialModel cannot be nil") {
 		t.Errorf("err = %v; want ErrNotStarted wrapping Bubble Tea's", r.err)
 	}
@@ -198,13 +202,13 @@ func TestRunCrash(t *testing.T) {
 		{"a command", tm{initCmd: boom}, "", ""},
 	} {
 		t.Run(c.name, func(t *testing.T) {
-			saved := countSaves(t)
+			saved := &saves{}
 			out := terminal(80, 24)
 			in := blocking(t)
 			if c.input != "" {
 				in = io.MultiReader(strings.NewReader(c.input), blocking(t))
 			}
-			r := runTM(t, t.Context(), Streams{In: in, Out: out}, interactive(), c.m, WithRestorer(resetRestorer{}))
+			r := runTM(t, t.Context(), Streams{In: in, Out: out}, interactive(), c.m, WithRestorer(resetRestorer{}), saved.option())
 			if !errors.Is(r.err, ErrCrashed) || !errors.Is(r.err, tea.ErrProgramPanic) {
 				t.Fatalf("err = %v; want ErrCrashed wrapping tea.ErrProgramPanic", r.err)
 			}
@@ -240,9 +244,9 @@ func TestRunEndsAreNotCrashes(t *testing.T) {
 		{"a passed deadline", deadline, tm{}, context.DeadlineExceeded},
 	} {
 		t.Run(c.name, func(t *testing.T) {
-			saved := countSaves(t)
+			saved := &saves{}
 			out := terminal(80, 24)
-			r := runTM(t, c.ctx, Streams{In: blocking(t), Out: out}, interactive(), c.m, WithRestorer(resetRestorer{}))
+			r := runTM(t, c.ctx, Streams{In: blocking(t), Out: out}, interactive(), c.m, WithRestorer(resetRestorer{}), saved.option())
 			if c.want == nil && r.err != nil || c.want != nil && !errors.Is(r.err, c.want) {
 				t.Fatalf("err = %v, want %v", r.err, c.want)
 			}
@@ -280,11 +284,9 @@ func TestRunOpensAndClosesTTY(t *testing.T) {
 		{name: "the open fails", failOpen: true, wantErr: ErrNotStarted},
 	} {
 		t.Run(c.name, func(t *testing.T) {
-			countSaves(t)
+			opts := []Option{(&saves{}).option()}
 			if c.failNew {
-				old := newProgram
-				newProgram = func(_ tea.Model, o ...tea.ProgramOption) *tea.Program { return old(nil, o...) }
-				t.Cleanup(func() { newProgram = old })
+				opts = append(opts, failingProgram())
 			}
 			ttyIn := terminal(100, 50)
 			ttyOut := ttyIn
@@ -294,7 +296,7 @@ func TestRunOpensAndClosesTTY(t *testing.T) {
 			o := &ttyOpener{in: ttyIn, out: ttyOut, fail: c.failOpen}
 			out := terminal(80, 24)
 			r := within(t, 5*time.Second, func() result {
-				got, err := runWith(t.Context(), Streams{In: pipe(), Out: out}, tty(), c.m, o.open, nil)
+				got, err := runWith(t.Context(), Streams{In: pipe(), Out: out}, tty(), c.m, o.open, opts)
 				return result{got, err}
 			})
 			if c.wantErr == nil && r.err != nil || c.wantErr != nil && !errors.Is(r.err, c.wantErr) {
````

**Commands and expected results:**

```text
go test ./launch/... -count=1   → ok
the agent's search tool, pattern 'newProgram|save\(' over launch/*.go
  → only the options fields, o.newProgram, o.save, saveAll's parameter and
    saveState; no package variable
python3 -m tools.verify mutate <the list below>   → mutate: 2 killed, 0 survived, 0 errors
python3 -m tools.verify gates --label 19s5 <the step's files>   → every gate passes
```

**Mutations:**

```json
[
 {
  "name": "S5-1 D8: Run ignores the save option",
  "file": "launch/run.go",
  "old": "saveAll(o.save, t.in, t.out)",
  "new": "saveAll(saveState, t.in, t.out)",
  "test": [
   "-run",
   "TestRunCrash|TestRunEndsAreNotCrashes|TestRunNotStarted",
   "./launch/"
  ]
 },
 {
  "name": "S5-2 D8: Run ignores the program option",
  "file": "launch/run.go",
  "old": "\tp := o.newProgram(wrapped[M]{inner: m, st: st}, popts...)\n",
  "new": "\tp := tea.NewProgram(wrapped[M]{inner: m, st: st}, popts...)\n",
  "test": [
   "-run",
   "TestRunNotStarted",
   "./launch/"
  ]
 }
]
```

| Mutation | Killed by |
| :--- | :--- |
| S5-1 `Run` ignores the save option | `TestRunNotStarted`: "saved 0, restored 0; want both of In and Out" |
| S5-2 `Run` ignores the program option | `TestRunNotStarted`: "did not return within 5s" |

### Step 6: a runnable example in every public package (D2)

| Package | Example | What it shows |
| :--- | :--- | :--- |
| `command` | `ExampleRegistry_Run` | a command built with `MustNew`, registered, run from JSON, and refused for a missing argument |
| `glyph` | `ExampleFor` | the prompt, focus, ellipsis and corner of the Unicode and the ASCII sets |
| `keymap` | `ExampleDispatcher` | a key and a chord: the chord's first key is held, the second completes it |
| `layout` | `ExampleSolve` | `SidebarRight` in 120 by 30, then with the sidebar hidden |
| `termcap/termcaptest` | `ExampleTerminal` | a fake xterm keeping output and recording a DA1 query |
| `termsvc` | `ExampleLink` | an OSC 8 link, and `ErrScheme` for `javascript:` |
| `theme` | `ExampleNew` | `Styles.Error` under ANSI and with no colour |
| `tuitest` | `ExampleAnnotate`, `ExampleFits` | widths in cells; a line too wide, reported to a printing `T` |
| `when` | `ExampleParse` | an expression true, then false; a syntax error |

Each was first run with an empty `// Output:` and failed, printing the
output now in its comment; that is each example's check seen to fail.
`ExampleSolve` was first written at 80 by 24, where the preset folds the
sidebar below the editor, and moved to 120 by 30 so that it shows what its
comment says.

**The patch:**

````diff
diff --git a/command/example_test.go b/command/example_test.go
new file mode 100644
index 0000000..9045942
--- /dev/null
+++ b/command/example_test.go
@@ -0,0 +1,38 @@
+package command_test
+
+import (
+	"context"
+	"fmt"
+
+	"github.com/maccavelli/go-tui-lib/command"
+)
+
+// greetArgs are greet's arguments, whose JSON Schema SchemaOf derives.
+type greetArgs struct {
+	Name string `json:"name" help:"who to greet"`
+}
+
+// ExampleRegistry_Run registers a command and runs it as a program's own
+// command line would: arguments as JSON, checked against the schema first.
+func ExampleRegistry_Run() {
+	greet := command.MustNew("app.greet", "Greet someone",
+		func(_ context.Context, _ *command.Invocation, a greetArgs) (command.Result, error) {
+			return command.Result{Text: "hello, " + a.Name}, nil
+		}, command.WithDanger(command.ReadOnly))
+	r := command.NewRegistry()
+	if err := r.Register(greet); err != nil {
+		fmt.Println(err)
+		return
+	}
+	res, err := r.Run(context.Background(), command.Request{
+		ID: "app.greet", Origin: command.OriginCLI, Args: []byte(`{"name":"world"}`),
+	})
+	fmt.Println(res.Text, err)
+	_, err = r.Run(context.Background(), command.Request{
+		ID: "app.greet", Origin: command.OriginCLI, Args: []byte(`{}`),
+	})
+	fmt.Println(err)
+	// Output:
+	// hello, world <nil>
+	// command: argument /name: is required
+}
diff --git a/glyph/example_test.go b/glyph/example_test.go
new file mode 100644
index 0000000..ea7c00b
--- /dev/null
+++ b/glyph/example_test.go
@@ -0,0 +1,20 @@
+package glyph_test
+
+import (
+	"fmt"
+
+	"github.com/maccavelli/go-tui-lib/glyph"
+)
+
+// ExampleFor picks the glyph set for the terminal's encoding: every glyph
+// has a Unicode form and an ASCII twin.
+func ExampleFor() {
+	for _, utf8 := range []bool{true, false} {
+		g := glyph.For(utf8)
+		fmt.Printf("utf8=%v: prompt %s, focus %s, ellipsis %s, corner %s\n",
+			utf8, g.Prompt, g.Focus, g.Ellipsis, g.Rounded.TopLeft)
+	}
+	// Output:
+	// utf8=true: prompt ❯, focus ▸, ellipsis …, corner ╭
+	// utf8=false: prompt >, focus >, ellipsis ~, corner +
+}
diff --git a/keymap/example_test.go b/keymap/example_test.go
new file mode 100644
index 0000000..8d823b6
--- /dev/null
+++ b/keymap/example_test.go
@@ -0,0 +1,44 @@
+package keymap_test
+
+import (
+	"fmt"
+
+	tea "charm.land/bubbletea/v2"
+
+	"github.com/maccavelli/go-tui-lib/command"
+	"github.com/maccavelli/go-tui-lib/keymap"
+)
+
+// ExampleDispatcher builds a keymap with a chord, and dispatches keys: the
+// first key of the chord is held, and the second completes it.
+func ExampleDispatcher() {
+	bind := func(keys string, id command.ID) keymap.Default {
+		q, err := keymap.ParseSequence(keys, nil)
+		if err != nil {
+			panic(err)
+		}
+		return keymap.Default{Keys: q, Command: id}
+	}
+	k, err := keymap.New(keymap.Settings{}, []keymap.Default{
+		bind("ctrl+s", "file.save"),
+		bind("ctrl+k ctrl+s", "file.saveAll"),
+	})
+	if err != nil {
+		fmt.Println(err)
+		return
+	}
+	d := keymap.NewDispatcher(k)
+	path := keymap.Path{command.Global}
+	for _, key := range []tea.KeyPressMsg{
+		{Code: 's', Mod: tea.ModCtrl},
+		{Code: 'k', Mod: tea.ModCtrl},
+		{Code: 's', Mod: tea.ModCtrl},
+	} {
+		o, _ := d.Update(key, path, nil)
+		fmt.Printf("%-7s handled=%v command=%q\n", key.String(), o.Handled, o.Command)
+	}
+	// Output:
+	// ctrl+s  handled=true command="file.save"
+	// ctrl+k  handled=true command=""
+	// ctrl+s  handled=true command="file.saveAll"
+}
diff --git a/layout/example_test.go b/layout/example_test.go
new file mode 100644
index 0000000..11943e6
--- /dev/null
+++ b/layout/example_test.go
@@ -0,0 +1,28 @@
+package layout_test
+
+import (
+	"fmt"
+
+	"github.com/maccavelli/go-tui-lib/layout"
+)
+
+// ExampleSolve arranges a main pane and a sidebar in a 120 by 30 area, then
+// again with the sidebar hidden.
+func ExampleSolve() {
+	root := layout.SidebarRight("editor", "files")
+	area := layout.Rect{W: 120, H: 30}
+	for _, st := range []layout.State{{}, {Hidden: []layout.PaneID{"files"}}} {
+		plan, err := layout.Solve(root, area, st)
+		if err != nil {
+			fmt.Println(err)
+			return
+		}
+		for _, id := range plan.Order {
+			fmt.Printf("%s %+v; ", id, plan.Panes[id])
+		}
+		fmt.Println("hidden", plan.Hidden)
+	}
+	// Output:
+	// editor {X:0 Y:0 W:84 H:30}; files {X:85 Y:0 W:35 H:30}; hidden []
+	// editor {X:0 Y:0 W:120 H:30}; hidden [files]
+}
diff --git a/termcap/termcaptest/example_test.go b/termcap/termcaptest/example_test.go
new file mode 100644
index 0000000..3ed4b1d
--- /dev/null
+++ b/termcap/termcaptest/example_test.go
@@ -0,0 +1,21 @@
+package termcaptest_test
+
+import (
+	"fmt"
+
+	"github.com/maccavelli/go-tui-lib/termcap/termcaptest"
+)
+
+// ExampleTerminal writes text and a primary device attributes query to a
+// fake xterm, which keeps the output and records the query; the answer it
+// queues reaches the program under Run.
+func ExampleTerminal() {
+	t := termcaptest.NewTerminal(termcaptest.XTerm())
+	if _, err := t.Write([]byte("hello\x1b[c")); err != nil {
+		fmt.Println(err)
+		return
+	}
+	fmt.Printf("%q %q\n", t.Output(), t.Sequences())
+	// Output:
+	// "hello\x1b[c" ["\x1b[c"]
+}
diff --git a/termsvc/example_test.go b/termsvc/example_test.go
new file mode 100644
index 0000000..6fc8ca2
--- /dev/null
+++ b/termsvc/example_test.go
@@ -0,0 +1,19 @@
+package termsvc_test
+
+import (
+	"fmt"
+
+	"github.com/maccavelli/go-tui-lib/termsvc"
+)
+
+// ExampleLink makes an OSC 8 hyperlink, and refuses a scheme it does not
+// link.
+func ExampleLink() {
+	s, err := termsvc.Link("https://example.com/docs", "the docs")
+	fmt.Printf("%q %v\n", s, err)
+	_, err = termsvc.Link("javascript:alert(1)", "x")
+	fmt.Println(err)
+	// Output:
+	// "\x1b]8;;https://example.com/docs\athe docs\x1b]8;;\a" <nil>
+	// termsvc: link scheme not allowed
+}
diff --git a/theme/example_test.go b/theme/example_test.go
new file mode 100644
index 0000000..1fbdc33
--- /dev/null
+++ b/theme/example_test.go
@@ -0,0 +1,23 @@
+package theme_test
+
+import (
+	"fmt"
+
+	"github.com/charmbracelet/colorprofile"
+
+	"github.com/maccavelli/go-tui-lib/glyph"
+	"github.com/maccavelli/go-tui-lib/theme"
+)
+
+// ExampleNew builds a theme for a terminal profile, and renders with its
+// styles: under ANSI the colour is an escape sequence, and with no colour
+// the text is plain.
+func ExampleNew() {
+	for _, p := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.NoTTY} {
+		t := theme.New(p, theme.Dark, glyph.ASCII())
+		fmt.Printf("%v: %q\n", p, t.Styles.Error.Render("failed"))
+	}
+	// Output:
+	// ANSI: "\x1b[91mfailed\x1b[m"
+	// NoTTY: "failed"
+}
diff --git a/tuitest/example_test.go b/tuitest/example_test.go
new file mode 100644
index 0000000..1a09374
--- /dev/null
+++ b/tuitest/example_test.go
@@ -0,0 +1,33 @@
+package tuitest_test
+
+import (
+	"fmt"
+
+	"github.com/charmbracelet/x/ansi"
+
+	"github.com/maccavelli/go-tui-lib/tuitest"
+)
+
+// printT is a tuitest.T that prints what a test would report.
+type printT struct{}
+
+func (printT) Helper()                           {}
+func (printT) Errorf(format string, args ...any) { fmt.Printf("error: "+format+"\n", args...) }
+func (printT) Fatalf(format string, args ...any) { fmt.Printf("fatal: "+format+"\n", args...) }
+
+// ExampleAnnotate puts each line's width in cells in front of it, as a
+// golden file stores a view.
+func ExampleAnnotate() {
+	fmt.Print(tuitest.Annotate("ok\n日本"))
+	// Output:
+	//   2|ok
+	//   4|日本
+}
+
+// ExampleFits reports each line wider than the width, as a test with a
+// *testing.T would fail.
+func ExampleFits() {
+	tuitest.Fits(printT{}, "fits\nthis line is too wide", 10, ansi.WcWidth)
+	// Output:
+	// error: tuitest: line 2 is 21 cells wide, over 10: "this line is too wide"
+}
diff --git a/when/example_test.go b/when/example_test.go
new file mode 100644
index 0000000..3ca7ae5
--- /dev/null
+++ b/when/example_test.go
@@ -0,0 +1,28 @@
+package when_test
+
+import (
+	"fmt"
+
+	"github.com/maccavelli/go-tui-lib/when"
+)
+
+// ExampleParse compiles a when-clause and evaluates it in two contexts.
+func ExampleParse() {
+	e, err := when.Parse("focusedPane == 'editor' && !zoomed")
+	if err != nil {
+		fmt.Println(err)
+		return
+	}
+	for _, c := range []when.Map{
+		{"focusedPane": when.StringValue("editor"), "zoomed": when.BoolValue(false)},
+		{"focusedPane": when.StringValue("editor"), "zoomed": when.BoolValue(true)},
+	} {
+		fmt.Println(e.Eval(c))
+	}
+	_, err = when.Parse("focusedPane ==")
+	fmt.Println(err)
+	// Output:
+	// true
+	// false
+	// when: a comparison without a value at offset 14
+}
````

**Commands and expected results:**

```text
go test ./... -run '^Example' -count=1   → ok in every package with an example
LC_ALL=C go test ./glyph/ ./tuitest/ -run '^Example' -count=1   → ok
python3 -m tools.verify gates --label 19s6 <the step's files>   → every gate passes
```

**Mutations:** the next step's S7-1 removes `glyph`'s example, which
`TestEveryPackageHasAnExample` reports.

### Step 7: the conformance checks (D2, D3, D4, D6, D8.2, D12)

`internal/conformance/api_test.go`, new, and two sentences of the package
doc in `conformance_test.go`:

| Test | Fails when |
| :--- | :--- |
| `TestEveryPackageHasAnExample` | a public package's test files hold no runnable example (`go/doc.Examples`) |
| `TestStatefulTypesStateTheirContracts` | an exported struct type that an exported package-level function returns as `*T`, generic or not, lacks "zero value" or "safe for concurrent use" in its doc, read across line breaks |
| `TestEveryExportedNameIsDocumented` | an exported type, function, or method of an exported type has no doc comment, `Error` and `String` included; a type in a grouped declaration takes the group's comment |
| `TestNoPackageVariableIsAssigned` | a function in a package's non-test files, in-package test files or external test package assigns, increments, ranges into, deletes from, clears or takes the address of a package-level variable of the module, by its own name or another package's |
| `TestAPIChecksFindEachRule` | a check does not report what nine planted sources plant, exactly |

**The patch:**

````diff
diff --git a/internal/conformance/api_test.go b/internal/conformance/api_test.go
new file mode 100644
index 0000000..0ba0502
--- /dev/null
+++ b/internal/conformance/api_test.go
@@ -0,0 +1,568 @@
+package conformance
+
+import (
+	"go/ast"
+	"go/doc"
+	"go/parser"
+	"go/token"
+	"go/types"
+	"path/filepath"
+	"runtime"
+	"slices"
+	"strconv"
+	"strings"
+	"testing"
+)
+
+// The API checks of docs/decisions/0030-MADR-go-library-api-practices.md:
+// every public package has an example (D2); every type a package function
+// returns by pointer states its zero value and whether it is safe for
+// concurrent use (D3, D4); every exported type, function and method has a
+// doc comment (D6); and no package variable is assigned outside its
+// declaration, in tests too (D8). Each check is a function over parsed
+// files, so that TestAPIChecksFindEachRule proves it on planted sources.
+
+// pkgFiles is one package of a module, as go list sees it for this host.
+type pkgFiles struct {
+	dir, rel, importPath string
+	modDir, module       string   // its module's directory and path
+	goFiles              []string // non-test files, by full path
+	testFiles            []string // in-package test files
+	xTestFiles           []string // the external test package's files
+}
+
+// public reports whether the package is outside every internal directory.
+func (p pkgFiles) public() bool {
+	return !slices.Contains(strings.Split(p.rel, "/"), "internal")
+}
+
+// packages lists every package of every module under root.
+func packages(t *testing.T, root string) []pkgFiles {
+	t.Helper()
+	var out []pkgFiles
+	for _, dir := range modules(t, root) {
+		module := modulePath(t, dir)
+		lines := goList(t, dir, "{{.Dir}}\t{{.ImportPath}}\t{{join .GoFiles \"|\"}}\t{{join .TestGoFiles \"|\"}}\t{{join .XTestGoFiles \"|\"}}")
+		for _, line := range lines {
+			parts := strings.Split(line, "\t")
+			if len(parts) != 5 {
+				t.Fatalf("go list printed %q", line)
+			}
+			rel, err := filepath.Rel(root, parts[0])
+			if err != nil {
+				t.Fatal(err)
+			}
+			full := func(s string) []string {
+				var out []string
+				for _, name := range strings.FieldsFunc(s, func(r rune) bool { return r == '|' }) {
+					out = append(out, filepath.Join(parts[0], name))
+				}
+				return out
+			}
+			out = append(out, pkgFiles{
+				dir: parts[0], rel: filepath.ToSlash(rel), importPath: parts[1],
+				modDir: dir, module: module,
+				goFiles: full(parts[2]), testFiles: full(parts[3]), xTestFiles: full(parts[4]),
+			})
+		}
+	}
+	if len(out) == 0 {
+		t.Fatal("go list found no package")
+	}
+	return out
+}
+
+// parseAll parses names with their comments.
+func parseAll(t *testing.T, fset *token.FileSet, names []string) []*ast.File {
+	t.Helper()
+	var files []*ast.File
+	for _, name := range names {
+		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments|parser.SkipObjectResolution)
+		if err != nil {
+			t.Fatal(err)
+		}
+		files = append(files, f)
+	}
+	return files
+}
+
+// flat is a doc comment's text on one line, so a phrase a line break
+// splits is found.
+func flat(g *ast.CommentGroup) string {
+	if g == nil {
+		return ""
+	}
+	return strings.Join(strings.Fields(g.Text()), " ")
+}
+
+// hasExample reports whether the test files declare a runnable example.
+func hasExample(files []*ast.File) bool {
+	return len(doc.Examples(files...)) > 0
+}
+
+// typeDocs maps each struct type the files declare to its doc comment: its
+// own, or its declaration's when that declares it alone.
+func typeDocs(files []*ast.File) map[string]*ast.CommentGroup {
+	out := map[string]*ast.CommentGroup{}
+	for _, f := range files {
+		for _, d := range f.Decls {
+			g, ok := d.(*ast.GenDecl)
+			if !ok || g.Tok != token.TYPE {
+				continue
+			}
+			for _, s := range g.Specs {
+				ts := s.(*ast.TypeSpec)
+				if _, ok := ts.Type.(*ast.StructType); !ok {
+					continue
+				}
+				doc := ts.Doc
+				if doc == nil && len(g.Specs) == 1 {
+					doc = g.Doc
+				}
+				out[ts.Name.Name] = doc
+			}
+		}
+	}
+	return out
+}
+
+// baseName is the type name in *T, *T[A] or *T[A, B], or "".
+func baseName(e ast.Expr) string {
+	star, ok := e.(*ast.StarExpr)
+	if !ok {
+		return ""
+	}
+	x := star.X
+	switch v := x.(type) {
+	case *ast.IndexExpr:
+		x = v.X
+	case *ast.IndexListExpr:
+		x = v.X
+	}
+	if id, ok := x.(*ast.Ident); ok {
+		return id.Name
+	}
+	return ""
+}
+
+// contractBreaches returns, for each exported struct type an exported
+// package-level function returns as *T, each phrase its doc lacks.
+func contractBreaches(fset *token.FileSet, files []*ast.File) []violation {
+	docs := typeDocs(files)
+	stateful := map[string]token.Pos{}
+	for _, f := range files {
+		for _, d := range f.Decls {
+			fd, ok := d.(*ast.FuncDecl)
+			if !ok || fd.Recv != nil || !fd.Name.IsExported() || fd.Type.Results == nil || len(fd.Type.Results.List) == 0 {
+				continue
+			}
+			name := baseName(fd.Type.Results.List[0].Type)
+			if _, isStruct := docs[name]; isStruct && ast.IsExported(name) {
+				if _, seen := stateful[name]; !seen {
+					stateful[name] = fd.Pos()
+				}
+			}
+		}
+	}
+	var out []violation
+	for name, pos := range stateful {
+		text := flat(docs[name])
+		for _, phrase := range []string{"zero value", "safe for concurrent use"} {
+			if !strings.Contains(text, phrase) {
+				out = append(out, violation{fset.Position(pos), name + " does not say " + strconv.Quote(phrase)})
+			}
+		}
+	}
+	return out
+}
+
+// receiverName is a method's receiver type name, generic or not.
+func receiverName(fd *ast.FuncDecl) string {
+	x := fd.Recv.List[0].Type
+	if s, ok := x.(*ast.StarExpr); ok {
+		x = s.X
+	}
+	switch v := x.(type) {
+	case *ast.IndexExpr:
+		x = v.X
+	case *ast.IndexListExpr:
+		x = v.X
+	}
+	if id, ok := x.(*ast.Ident); ok {
+		return id.Name
+	}
+	return ""
+}
+
+// undocumented returns every exported type, function and method of an
+// exported type that has no doc comment. A type in a grouped declaration
+// takes the group's comment, as godoc shows it.
+func undocumented(fset *token.FileSet, files []*ast.File) []violation {
+	var out []violation
+	for _, f := range files {
+		for _, d := range f.Decls {
+			switch d := d.(type) {
+			case *ast.FuncDecl:
+				if !d.Name.IsExported() || d.Doc != nil {
+					continue
+				}
+				if d.Recv != nil && !ast.IsExported(receiverName(d)) {
+					continue
+				}
+				name := d.Name.Name
+				if d.Recv != nil {
+					name = receiverName(d) + "." + name
+				}
+				out = append(out, violation{fset.Position(d.Pos()), name + " has no doc comment"})
+			case *ast.GenDecl:
+				if d.Tok != token.TYPE {
+					continue
+				}
+				for _, s := range d.Specs {
+					ts := s.(*ast.TypeSpec)
+					if ts.Name.IsExported() && ts.Doc == nil && d.Doc == nil {
+						out = append(out, violation{fset.Position(ts.Pos()), ts.Name.Name + " has no doc comment"})
+					}
+				}
+			}
+		}
+	}
+	return out
+}
+
+// packageVar is the package-level variable of this module that e writes
+// through, or nil: e itself, a field or element of it, or what it points
+// to, or another package's, by its qualified name.
+func packageVar(info *types.Info, module string, e ast.Expr) *types.Var {
+	for {
+		switch v := e.(type) {
+		case *ast.ParenExpr:
+			e = v.X
+		case *ast.IndexExpr:
+			e = v.X
+		case *ast.StarExpr:
+			e = v.X
+		case *ast.SelectorExpr:
+			if id, ok := v.X.(*ast.Ident); ok {
+				if _, isPkg := info.Uses[id].(*types.PkgName); isPkg {
+					e = v.Sel
+					continue
+				}
+			}
+			e = v.X
+		case *ast.Ident:
+			o, ok := info.Uses[v].(*types.Var)
+			if !ok || o.Pkg() == nil || o.Parent() != o.Pkg().Scope() {
+				return nil
+			}
+			if p := o.Pkg().Path(); p != module && !strings.HasPrefix(p, module+"/") {
+				return nil
+			}
+			return o
+		default:
+			return nil
+		}
+	}
+}
+
+// assignments returns every write to a package-level variable of module
+// outside its declaration: an assignment, ++ or --, a range that assigns
+// it, delete or clear of it, and taking its address.
+func assignments(fset *token.FileSet, files []*ast.File, info *types.Info, module string) []violation {
+	var out []violation
+	report := func(n ast.Node, e ast.Expr, verb string) {
+		if v := packageVar(info, module, e); v != nil {
+			out = append(out, violation{fset.Position(n.Pos()), verb + " the package variable " + v.Name()})
+		}
+	}
+	for _, f := range files {
+		ast.Inspect(f, func(n ast.Node) bool {
+			switch v := n.(type) {
+			case *ast.AssignStmt:
+				if v.Tok != token.DEFINE {
+					for _, l := range v.Lhs {
+						report(v, l, "assigns")
+					}
+				}
+			case *ast.IncDecStmt:
+				report(v, v.X, "assigns")
+			case *ast.RangeStmt:
+				if v.Tok == token.ASSIGN {
+					for _, e := range []ast.Expr{v.Key, v.Value} {
+						if e != nil {
+							report(v, e, "assigns")
+						}
+					}
+				}
+			case *ast.CallExpr:
+				if id, ok := v.Fun.(*ast.Ident); ok && len(v.Args) > 0 {
+					if _, builtin := info.Uses[id].(*types.Builtin); builtin && (id.Name == "delete" || id.Name == "clear") {
+						report(v, v.Args[0], "assigns")
+					}
+				}
+			case *ast.UnaryExpr:
+				if v.Op == token.AND {
+					report(v, v.X, "takes the address of")
+				}
+			}
+			return true
+		})
+	}
+	return out
+}
+
+func TestEveryPackageHasAnExample(t *testing.T) {
+	fset := token.NewFileSet()
+	n := 0
+	for _, p := range packages(t, repoRoot(t)) {
+		if !p.public() || len(p.goFiles) == 0 {
+			continue
+		}
+		n++
+		if !hasExample(parseAll(t, fset, slices.Concat(p.testFiles, p.xTestFiles))) {
+			t.Errorf("%s has no example (docs/decisions/0030-MADR-go-library-api-practices.md D2)", p.rel)
+		}
+	}
+	if n == 0 {
+		t.Fatal("no public package")
+	}
+}
+
+func TestStatefulTypesStateTheirContracts(t *testing.T) {
+	root := repoRoot(t)
+	fset := token.NewFileSet()
+	for _, p := range packages(t, root) {
+		if !p.public() {
+			continue
+		}
+		for _, v := range contractBreaches(fset, parseAll(t, fset, p.goFiles)) {
+			r, _ := filepath.Rel(root, v.pos.Filename)
+			t.Errorf("%s:%d %s (docs/decisions/0030-MADR-go-library-api-practices.md D3, D4)", filepath.ToSlash(r), v.pos.Line, v.rule)
+		}
+	}
+}
+
+func TestEveryExportedNameIsDocumented(t *testing.T) {
+	root := repoRoot(t)
+	fset := token.NewFileSet()
+	for _, p := range packages(t, root) {
+		if !p.public() {
+			continue
+		}
+		for _, v := range undocumented(fset, parseAll(t, fset, p.goFiles)) {
+			r, _ := filepath.Rel(root, v.pos.Filename)
+			t.Errorf("%s:%d %s (docs/decisions/0030-MADR-go-library-api-practices.md D6)", filepath.ToSlash(r), v.pos.Line, v.rule)
+		}
+	}
+}
+
+// TestNoPackageVariableIsAssigned type-checks each package with its
+// in-package test files, and its external test package, and fails on any
+// write to a package variable outside its declaration. Each module is read
+// from its own directory with one importer, as scanModule reads it.
+func TestNoPackageVariableIsAssigned(t *testing.T) {
+	root := repoRoot(t)
+	byModule := map[string][]pkgFiles{}
+	var order []string
+	for _, p := range packages(t, root) {
+		if _, ok := byModule[p.modDir]; !ok {
+			order = append(order, p.modDir)
+		}
+		byModule[p.modDir] = append(byModule[p.modDir], p)
+	}
+	n := 0
+	for _, dir := range order {
+		rel, err := filepath.Rel(root, dir)
+		if err != nil {
+			t.Fatal(err)
+		}
+		t.Run(filepath.ToSlash(rel), func(t *testing.T) {
+			t.Chdir(dir)
+			fset := token.NewFileSet()
+			imp := sourceImporter(fset)
+			check := func(p pkgFiles, importPath string, names []string) {
+				if len(names) == 0 {
+					return
+				}
+				n++
+				files, info, _ := typeCheck(t, fset, imp, importPath, names, nil)
+				for _, v := range assignments(fset, files, info, p.module) {
+					r, _ := filepath.Rel(root, v.pos.Filename)
+					t.Errorf("%s:%d %s (docs/decisions/0030-MADR-go-library-api-practices.md D8)", filepath.ToSlash(r), v.pos.Line, v.rule)
+				}
+			}
+			for _, p := range byModule[dir] {
+				check(p, p.importPath, slices.Concat(p.goFiles, p.testFiles))
+				check(p, p.importPath+"_test", p.xTestFiles)
+			}
+		})
+	}
+	if n == 0 {
+		t.Fatal("no package was checked")
+	}
+}
+
+// TestAPIChecksFindEachRule runs each check on planted sources, typed as a
+// package in this directory, as TestScanFindsEachRule does. Nothing is
+// written to the tree.
+func TestAPIChecksFindEachRule(t *testing.T) {
+	_, self, _, ok := runtime.Caller(0)
+	if !ok {
+		t.Fatal("no caller")
+	}
+	dir := filepath.Dir(self)
+	cases := []struct {
+		name  string
+		src   string
+		check func(fset *token.FileSet, files []*ast.File, info *types.Info) []violation
+		want  map[string]int
+	}{
+		{"a stateful type that says nothing", `
+// A is a thing.
+type A struct{}
+
+// NewA makes an A.
+func NewA() *A { return &A{} }`, contracts, map[string]int{
+			`A does not say "zero value"`: 1, `A does not say "safe for concurrent use"`: 1}},
+		{"a generic stateful type, and a phrase across a line break", `
+// G is a thing. It is not safe for
+// concurrent use.
+type G[T any] struct{ v T }
+
+// Wrap makes a G.
+func Wrap[T any](v T) *G[T] { return &G[T]{v} }`, contracts, map[string]int{`G does not say "zero value"`: 1}},
+		{"types that state both, or are not returned by pointer", `
+// A is a thing. Its zero value is ready to use. It is safe for concurrent use.
+type A struct{}
+
+// B is returned by value.
+type B struct{}
+
+// C is returned by a method only.
+type C struct{}
+
+// NewA makes an A.
+func NewA() *A { return &A{} }
+
+// NewB makes a B.
+func NewB() B { return B{} }
+
+// Next makes a C.
+func (A) Next() *C { return &C{} }`, contracts, map[string]int{}},
+		{"undocumented names, Error and String included", `
+type T struct{}
+func F() {}
+func (T) Error() string { return "" }
+func (*T) String() string { return "" }
+type u struct{}
+func (u) Exported() {}
+func unexported() {}
+// D is documented.
+type D struct{}
+// M is documented.
+func (D) M() {}
+type (
+	// G1 is documented in its group.
+	G1 int
+	G2 int
+)`, docs, map[string]int{
+			"T has no doc comment": 1, "F has no doc comment": 1, "T.Error has no doc comment": 1,
+			"T.String has no doc comment": 1, "G2 has no doc comment": 1}},
+		{"a grouped declaration's own comment covers its types", `
+// The kinds.
+type (
+	K1 int
+	K2 int
+)`, docs, map[string]int{}},
+		{"writes to package variables", `
+var a int
+var m = map[string]int{}
+var s struct{ f int }
+var p = &a
+func f() {
+	a = 1
+	a++
+	m["x"] = 1
+	delete(m, "x")
+	clear(m)
+	s.f = 2
+	*p = 3
+	q := &a
+	_ = q
+	for a = range 3 {
+	}
+}
+func g() {
+	b := 1
+	b = 2
+	_ = b
+	var local int
+	local = 3
+	_ = local
+	_ = a + m["x"] + s.f
+}`, writes, map[string]int{
+			"assigns the package variable a": 3, "assigns the package variable m": 3, "assigns the package variable s": 1,
+			"assigns the package variable p": 1, "takes the address of the package variable a": 2}},
+		{"a write through another package's name", `
+import "github.com/maccavelli/go-tui-lib/command"
+func f() { command.ErrUnknown = nil; _ = command.ErrRefused }`, writes, map[string]int{
+			"assigns the package variable ErrUnknown": 1}},
+		{"an example", `
+import "fmt"
+func ExampleF() { fmt.Println(1) }`, examples, map[string]int{}},
+		{"no example", `
+func TestF() {}
+func Example(int) {}`, examples, map[string]int{"no example": 1}},
+	}
+	fset := token.NewFileSet()
+	imp := sourceImporter(fset)
+	for i, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			name := filepath.Join(dir, "planted_api"+strconv.Itoa(i)+".go")
+			src := "package planted\n" + c.src + "\n"
+			f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
+			if err != nil {
+				t.Fatal(err)
+			}
+			info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
+			conf := types.Config{Importer: imp}
+			if _, err := conf.Check("example.com/planted_api"+strconv.Itoa(i), fset, []*ast.File{f}, info); err != nil {
+				t.Fatalf("type-checking: %v", err)
+			}
+			got := map[string]int{}
+			for _, v := range c.check(fset, []*ast.File{f}, info) {
+				got[v.rule]++
+			}
+			if len(got) != len(c.want) {
+				t.Errorf("found %v, want %v", got, c.want)
+			}
+			for rule, n := range c.want {
+				if got[rule] != n {
+					t.Errorf("%q found %d times, want %d (all: %v)", rule, got[rule], n, got)
+				}
+			}
+		})
+	}
+}
+
+// The checks in TestAPIChecksFindEachRule's form. A planted package's
+// variables are in "example.com/planted_api…", and command's in this
+// module, so writes counts both.
+func contracts(fset *token.FileSet, files []*ast.File, _ *types.Info) []violation {
+	return contractBreaches(fset, files)
+}
+
+func docs(fset *token.FileSet, files []*ast.File, _ *types.Info) []violation {
+	return undocumented(fset, files)
+}
+
+func writes(fset *token.FileSet, files []*ast.File, info *types.Info) []violation {
+	return slices.Concat(assignments(fset, files, info, "example.com"), assignments(fset, files, info, "github.com/maccavelli/go-tui-lib"))
+}
+
+func examples(fset *token.FileSet, files []*ast.File, _ *types.Info) []violation {
+	if hasExample(files) {
+		return nil
+	}
+	return []violation{{fset.Position(files[0].Pos()), "no example"}}
+}
diff --git a/internal/conformance/conformance_test.go b/internal/conformance/conformance_test.go
index 3d74c28..b9f8005 100644
--- a/internal/conformance/conformance_test.go
+++ b/internal/conformance/conformance_test.go
@@ -8,12 +8,16 @@
 // allowed lists a file. And no two public packages export a type of the
 // same name, unless docs/glossary.md says the clash is deliberate (W0.3);
 // and every package's documentation ends with its stability line (W0.6).
+// api_test.go adds the API checks of
+// docs/decisions/0030-MADR-go-library-api-practices.md: examples, doc
+// comments, stated zero values and concurrency, and package state.
 //
 // The scan type-checks each package with go/types and the source importer,
 // and resolves every identifier to the object it denotes. A renamed or dot
 // import, a function value or a method value names the same object, so none
 // of them hides a use, and a local name that merely matches a rule is not a
-// use. Test files are not scanned.
+// use. Test files are not scanned, except by TestNoPackageVariableIsAssigned,
+// which reads a package's in-package and external test files too.
 //
 // Each module is scanned in its own context, from its own directory: the
 // source importer resolves imports with go list in the working directory,
````

**Commands and expected results:**

```text
go test ./internal/conformance/ -count=1 -v -run 'TestAPIChecksFindEachRule|TestEveryPackageHasAnExample|TestStatefulTypesStateTheirContracts|TestEveryExportedNameIsDocumented|TestNoPackageVariableIsAssigned'
  → each PASS; the nine planted cases PASS
    (measured: TestNoPackageVariableIsAssigned 20 s, the others under 4 s)
python3 -m tools.verify mutate <the list below>   → mutate: 6 killed, 0 survived, 0 errors
python3 -m tools.verify gates --label 19s7 <the step's files>   → every gate passes
```

**Seen to fail on the unfixed tree** (V1 under Verification): with only
`api_test.go` added to `879d41e`, the four tests report 43 findings, which
are the MADR's measurements exactly.

**Mutations:**

```json
[
 {
  "name": "S7-1 D2: a package loses its example",
  "file": "glyph/example_test.go",
  "old": "func ExampleFor() {",
  "new": "func exampleFor() {",
  "extra": [
   {
    "file": "glyph/example_test.go",
    "old": "// ExampleFor picks",
    "new": "// exampleFor picks"
   }
  ],
  "test": [
   "-run",
   "TestEveryPackageHasAnExample",
   "./internal/conformance/"
  ]
 },
 {
  "name": "S7-2 D3: a stateful type stops stating its zero value",
  "file": "termcap/prober.go",
  "old": "// Its zero value is not usable; call NewProber.\n",
  "new": "",
  "test": [
   "-run",
   "TestStatefulTypesStateTheirContracts",
   "./internal/conformance/"
  ]
 },
 {
  "name": "S7-3 D4: a stateful type stops stating its concurrency",
  "file": "termsvc/notify.go",
  "old": "// A Notifier is not safe for concurrent use; the program's Update calls\n// it. ",
  "new": "// ",
  "test": [
   "-run",
   "TestStatefulTypesStateTheirContracts",
   "./internal/conformance/"
  ]
 },
 {
  "name": "S7-4 D6: an exported method loses its comment",
  "file": "command/command.go",
  "old": "// String is the scope's name, or \"global\" for Global.\n",
  "new": "",
  "test": [
   "-run",
   "TestEveryExportedNameIsDocumented",
   "./internal/conformance/"
  ]
 },
 {
  "name": "S7-5 D8: library code writes a package variable",
  "file": "launch/run.go",
  "old": "\tif o.save == nil {\n",
  "new": "\truns++\n\tif o.save == nil {\n",
  "extra": [
   {
    "file": "launch/run.go",
    "old": "// runWith is Run, with open as the controlling terminal.\n",
    "new": "var runs int\n\n// runWith is Run, with open as the controlling terminal.\n"
   }
  ],
  "test": [
   "-run",
   "TestNoPackageVariableIsAssigned",
   "./internal/conformance/"
  ]
 },
 {
  "name": "S7-6 D8: a test swaps a package variable",
  "file": "launch/run_test.go",
  "old": "\tvar built atomic.Int32\n",
  "new": "\tvar built atomic.Int32\n\tdefaultTimeout = time.Second\n",
  "extra": [
   {
    "file": "launch/run_test.go",
    "old": "// failingProgram is a program",
    "new": "var defaultTimeout time.Duration\n\n// failingProgram is a program"
   }
  ],
  "test": [
   "-run",
   "TestNoPackageVariableIsAssigned",
   "./internal/conformance/"
  ]
 }
]
```

| Mutation | Killed by |
| :--- | :--- |
| S7-1 a package loses its example | "glyph has no example" |
| S7-2 a type stops stating its zero value | `termcap/prober.go:205 Prober does not say "zero value"` |
| S7-3 a type stops stating its concurrency | `termsvc/notify.go:248 Notifier does not say "safe for concurrent use"` |
| S7-4 a method loses its comment | `command/command.go:235 Scope.String has no doc comment` |
| S7-5 library code writes a package variable | `launch/run.go:65 assigns the package variable runs` |
| S7-6 a test swaps a package variable | `launch/run_test.go:148 assigns the package variable defaultTimeout` |

### Step 8: AGENTS.md and the architecture page (D9, D10, D11)

* **AGENTS.md, "API conventions":** rule 6 names errors (D5); rule 9
  becomes "The environment and package state" (D8); new rules 12 Stateful
  types (D3, D4), 13 Examples and doc comments (D2, D6), 14 Logging (D7),
  15 Parameters and results (D9), 16 Contexts (D10). "Pre-add checks"
  lists the new conformance failures.
* **`docs/architecture.md`:** the tree's `internal/conformance` line, and
  a bullet naming `api_test.go`'s tests.
* No name is added to `docs/glossary.md`: no exported type is added.

**The patch:**

````diff
diff --git a/AGENTS.md b/AGENTS.md
index b7361bb..3ba5a9a 100644
--- a/AGENTS.md
+++ b/AGENTS.md
@@ -162,15 +162,23 @@ needs an exception says so.
    `Type(N)`. `internal/conformance` fails on an enum whose tokens do not
    round-trip.
 6. **Errors.** Sentinels are `Err…` values. A typed error has `Unwrap` when
-   it wraps another. An error that ends a CLI has `ExitCode() int`.
+   it wraps another. An error that ends a CLI has `ExitCode() int`. A
+   function's doc names the sentinels and typed errors it returns, and
+   the errors it passes through from a reader, writer, handler or
+   context (`docs/decisions/0030-MADR-go-library-api-practices.md` D5).
 7. **Hooks.** A hook is an interface, with a `…Func` adapter.
 8. **Constructors.** `NewX` builds an `X`. `MustNewX`, which panics, exists
    only where a failure is a programming error.
-9. **The environment.** Library code reads the environment only through a
-   `termcap.Env` the program gives it. It never reads the process's
-   environment, never exits and never starts a process. `internal/conformance`
-   enforces this. Its one allowed use is `tuitest`'s `TUITEST_UPDATE`
-   switch, since `tuitest` runs only under `go test`.
+9. **The environment and package state.** Library code reads the
+   environment only through a `termcap.Env` the program gives it. It
+   never reads the process's environment, never exits and never starts a
+   process. `internal/conformance` enforces this. Its one allowed use is
+   `tuitest`'s `TUITEST_UPDATE` switch, since `tuitest` runs only under
+   `go test`. No package-level variable is assigned outside its
+   declaration, in tests too: a dependency a test replaces is an
+   unexported option or parameter, and `internal/conformance` fails on
+   an assignment (`docs/decisions/0030-MADR-go-library-api-practices.md`
+   D8).
 10. **Stability lines.** Each package's documentation ends with its
     stability line, as its last paragraph, in the file that holds the
     package comment:
@@ -190,6 +198,36 @@ needs an exception says so.
     moves only by a record. It moves to the newest patch of a
     release Go still supports, and the record names the features that need
     it.
+12. **Stateful types.** A type that a package-level function returns by
+    pointer says in its doc comment what its zero value is ("The zero
+    value is …", or "Its zero value is not usable; call NewX.") and
+    whether it is "safe for concurrent use" or "not safe for concurrent
+    use", in those words, as the standard library says them.
+    `internal/conformance` fails on one that does not
+    (`docs/decisions/0030-MADR-go-library-api-practices.md` D3, D4).
+13. **Examples and doc comments.** Every public package has a runnable
+    `Example`, with an `// Output:` comment unless its call needs a
+    terminal or a `testing.TB`. Every exported type, function and method
+    has a doc comment, `Error` and `String` included, which revive's
+    `exported` rule does not require. `internal/conformance` fails on
+    either (0030-MADR D2, D6).
+14. **Logging.** A package that logs takes a `*slog.Logger` from the
+    program, and a nil one logs nothing (0030-MADR D7).
+15. **Parameters and results.** A parameter that is one of this
+    library's own engines (`*command.Registry`, `*workspace.Workspace`,
+    `*keymap.Keymap`) is that concrete type: an interface in its place
+    would be a new exported name, and an incompatible change once
+    released. What a caller implements is an interface (rule 7). A
+    function returns an interface only when the interface is what the
+    caller uses and the implementation is unexported, is the package's
+    `…Func` adapter, or varies with the arguments; when an interface's
+    own signature requires it; or for an option (rule 4) or a `tea.Msg`.
+    Otherwise it returns the concrete type (0030-MADR D9).
+16. **Contexts.** A `context.Context` is a function's first parameter,
+    which revive's `context-as-argument` rule checks, and is never kept in
+    a struct, except one that scopes an operation spanning many `Update`
+    calls, created and cancelled by the package itself, with its
+    `cancel` beside it; that struct's comment says so (0030-MADR D10).
 
 ## MADR and PLAN before mutating work
 
@@ -342,7 +380,13 @@ It also fails when:
 - two public packages export a type of the same name that
   [docs/glossary.md](docs/glossary.md) does not allow;
 - a package's documentation does not end with its stability line ("API
-  conventions").
+  conventions");
+- a public package has no example, or an exported type, function or
+  method has no doc comment;
+- a type a package function returns by pointer does not state its zero
+  value and whether it is safe for concurrent use;
+- a package-level variable is assigned outside its declaration, in its
+  package's tests too.
 
 `make apicheck` and `make examples` run the API diff gate and the examples
 gate alone.
diff --git a/docs/architecture.md b/docs/architecture.md
index 1abf3bb..90d8ae6 100644
--- a/docs/architecture.md
+++ b/docs/architecture.md
@@ -197,8 +197,9 @@ internal/cells/             the reused frame buffer, an ultraviolet importer
 internal/termevent/         pass-through events, the other ultraviolet importer
 internal/conformance/       the conformance scan: terminal ownership,
                             environment, exit and spawn, type names,
-                            stability lines, opaque options, enum text
-                            (tests only)
+                            stability lines, opaque options, enum text,
+                            examples, doc comments, stated contracts,
+                            package state (tests only)
 tuitest/internal/clash/     proves tuitest's -update flag does not clash (tests only)
 testdata/frameworks/        the framework examples: programs on flag, Cobra,
                             Kong and urfave/cli, built in a module of their
@@ -293,6 +294,14 @@ docs/
   - `TestEveryPackageStatesStability` fails when a package's
     documentation does not end with its stability line (AGENTS.md, "API
     conventions").
+  - `api_test.go` holds the API checks of
+    [0030-MADR](decisions/0030-MADR-go-library-api-practices.md):
+    `TestEveryPackageHasAnExample`, `TestEveryExportedNameIsDocumented`,
+    `TestStatefulTypesStateTheirContracts` (a type a package function
+    returns by pointer says "zero value" and "safe for concurrent
+    use"), and `TestNoPackageVariableIsAssigned`, the one check that
+    type-checks test files too. `TestAPIChecksFindEachRule` proves each
+    on planted sources.
   - It reads each package's files for the host's `GOOS`; CI's three
     operating systems cover the rest.
 - **`make fuzz`** fuzzes, in every module, each fuzz target of every
````

**Commands and expected results:**

```text
npx --yes markdownlint-cli2@0.23.2 AGENTS.md docs/architecture.md   → 0 issues
python3 -m tools.verify gates --label 19s8 --only markdownlint   → passes
```

### Step 9: close-out

* This PLAN: `status: complete`, and its execution record complete.
* `docs/README.md`: the 0030-MADR row "accepted; built", the 0030-PLAN row
  "complete".
* Hand back to [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md)
  Step 9, whose release notes list this PLAN's changes (its D10).
* **Commands:** markdownlint over `docs/README.md`; the identifier scan
  over the whole PLAN's diff.
* **Expected:** 0 issues; nothing found.

## Verification

* **V1. The checks fail on the unfixed tree.** A clone of `879d41e` with
  only Step 7's `api_test.go` added: the four repository tests report 43
  findings: 11 packages with no example; 3 undocumented methods; the 8
  writes in `launch/run_test.go`; 13 types without "zero value"; 8 without
  "safe for concurrent use". These are MADR F10, F11, F5 and F6.
* **V2. They pass on the finished tree,** as in Step 7.
* **V3. Each step applies and passes alone.** Each patch, applied in order
  to a fresh clone of `879d41e`: `git apply --check` and `git apply` exit
  0, `gofmt -l .` prints nothing, `go vet ./...` and
  `go test -count=1 ./...` exit 0. Measured on 2026-10-19 on the Windows host, every step: all five
  exit 0; `go test ./...` took 66 s to 93 s a step.
* **V4. Every gate on the finished tree.** Measured on 2026-10-19 on the Windows host,
  on the tree after Step 8, through `python3 -m tools.verify gates` over
  the PLAN's Go files, the default list: "gates: 19 passed, 0 failed, 0
  skipped in 1081s"; `release-check` "259 file(s) clean in 1 module(s)
  (gofmt, golangci-lint, go vet, go test, go mod tidy, govulncheck,
  apicheck, examples)" (594s), `race` 141s, `shuffle` 179s, `lc-all-c`
  89s, `vuln` "No vulnerabilities found", `modernize` clean.
  `scripts/go-apicheck.py` alone: "against v0.12.0, 0 incompatible
  change(s)". The 18 mutations, run again on that tree: "7 killed", "3
  killed", "2 killed", "6 killed", each with 0 survived; the failure lines
  quoted in each step are from that run.
* **V5. 18 mutations, all killed:** 7 in Step 2, 3 in Step 3, 2 in Step
  5, 6 in Step 7.
* **V6. On the macOS and Linux hosts, and the identifier scan:** run by
  `python3 -m tools.verify remote` and `scan`, which need the local
  `verify.json` this Windows host does not have, as for 0008-PLAN Steps 5
  to 8. They are run before the owner's push.

### Acceptance criteria

| # | Criterion | MADR |
| :--- | :--- | :--- |
| A1 | The four new conformance tests and `TestAPIChecksFindEachRule` pass | Confirmation, line 1; D2–D4, D6, D8 |
| A2 | The same tests report the 43 measured gaps on `879d41e` | D12 |
| A3 | `go test ./... -run '^Example'` passes in every public package | Confirmation, line 2; D2 |
| A4 | `go doc` of each of the 14 types shows "zero value" and "safe for concurrent use" | Confirmation, line 3; D3, D4 |
| A5 | `TestFrecencyZeroValue`, `TestNotifierZeroValue`, `TestModelZeroValue` and `TestLoadErrorWithoutErr` pass | D3 |
| A6 | The 14 functions' docs name their errors, as Step 4's table says | D5 |
| A7 | `palette.WithLogger` takes a `*slog.Logger`; `go doc ./palette WithLogger` shows it | D7 |
| A8 | No `var newProgram` or `var save` in `launch`; `TestNoPackageVariableIsAssigned` passes | D8 |
| A9 | `make apicheck`: "against v0.12.0, 0 incompatible change(s)"; `scripts/apicheck.allow` empty | Confirmation, line 4; F13 |
| A10 | `make pre-add-check`, `make lint`, `make release-check` clean; every gate passes | Confirmation, line 5 |
| A11 | Every mutation is killed | Confirmation, line 6; D12 |
| A12 | AGENTS.md states rules 6, 9 and 12–16 as Step 8 gives them | D9–D11 |

**The criterion most likely to be dropped under pressure is A2:** it means
running the new tests against an old tree, which nothing in CI does, and
without it a check that passes because it reads nothing would look the same
as one that works.

## Rollout and Rollback

* **Rollout.** The owner commits each step, then 0008-PLAN Step 9 releases
  this PLAN's changes with the palette in `v0.13.0`.
* **Rollback.** Before the push, each step is one local commit. After it,
  a patch release fixes forward. The only behaviour changes are a zero
  `Frecency` that works and a `LoadError.Error` that does not panic, and
  the only signature change is in `palette`, which no earlier tag holds.

## Deferred (named, so they are not mistaken for oversights)

* **The macOS and Linux gate runs and the identifier scan** (V6): they
  need the local `verify.json`, and run before the push.
* **A check for error docs:** D5 is kept by review; a later record may
  find a reliable form.
* **Doc comments on exported constants and variables:** a later record,
  after measuring them.

## Execution Record

### Step 1: records

*2026-10-19.* The owner committed the records as `d73284c` (the MADR
accepted, this PLAN, 0008-MADR A10, 0008-PLAN's Step 8a and D10, the
index) and approved this PLAN ("committed, proceed"). This PLAN is
`in-progress`, and its `docs/README.md` row says so; both edits go with
Step 2's commit.

### Step 2: `palette` and `fuzzy` (0008-PLAN Step 8a)

*2026-10-19.* Recorded in
[0008-PLAN-command-palette.md](0008-PLAN-command-palette.md), Execution
Record, Step 8a: the patch applied cleanly; the tests and 50 `-race` runs
of `ExamplePicker` pass; "mutate: 7 killed, 0 survived, 0 errors"; "gates:
19 passed, 0 failed, 0 skipped in 796s"; apicheck "against v0.12.0, 0
incompatible change(s)". No deviation.

### Step 3: every stateful type states its contract

*2026-10-19.* The owner committed Step 2 as `e7b31ea` ("committed,
proceed"). No deviation.

#### What was built

The step's patch, from this PLAN, applied to `e7b31ea` with
`git apply --check` and `git apply`, both exit 0; `gofmt -l` over the
eight packages printed nothing. The 13 files and 2 new tests are the
step's table, unchanged: `Registry`, `Index`, `Matcher`, `Keymap`,
`Dispatcher`, both `launchtest` types, `Prober`, `termcaptest.Terminal`,
`Notifier` and `Model` state their zero value and concurrency;
`layout.Context` says `Solve` makes it; `LoadError.Error` with no `Err`
returns the place alone.

#### Tests

* `go test ./keymap/ ./termsvc/ ./workspace/ ./command/ ./fuzzy/
  ./launch/... ./layout/ ./termcap/... -count=1`: ok, each of the ten
  packages.
* `TestLoadErrorWithoutErr`, `TestNotifierZeroValue` and
  `TestModelZeroValue`: PASS, run by name.

#### Mutations

"mutate: 3 killed, 0 survived, 0 errors".

| Mutation | Killed by |
| :--- | :--- |
| S3-1 `LoadError.Error` panics without an `Err` | `TestLoadErrorWithoutErr`: a nil-pointer panic at `keymap/vscode_test.go:254` |
| S3-2 `NewNotifier` sets `policy: Always` | `TestNotifierZeroValue`: `after <nil>: zero's Sequence is "", focus-unknown; NewNotifier's "\a", …`, and the same after the caps and after focus |
| S3-3 `Wrap` sets a method when it builds | `TestModelZeroValue`: "Wrap of the zero textinput.Model is not the zero Model" |

#### Gates

* **The Windows host,** `--label 19s3` over the step's 15 Go files: "gates:
  19 passed, 0 failed, 0 skipped in 657s"; `release-check` "261 file(s)
  clean in 1 module(s)" (283s), `race` 104s, `shuffle` 129s, `lc-all-c`
  65s. apicheck alone: "against v0.12.0, 0 incompatible change(s)".
* **The macOS host, the Linux host and the identifier scan: not yet run**
  (V6). The diff was searched for the local account name, real-machine
  paths and the mail domains: none.

### Step 4: every function names its errors, and every method has a comment

*2026-10-19.* The owner committed Step 3 as `5605b98` ("committed,
proceed"). No deviation.

#### What was built

The step's patch, from this PLAN, applied to `5605b98` with
`git apply --check` and `git apply`, both exit 0; `gofmt -l` over the five
packages printed nothing. It changes comments only, in the step's 11
files. Each new sentence was read against the code it describes:

| Comment | The code |
| :--- | :--- |
| `ArgError.Error`: "command: argument <path>: <reason>", or "command: arguments: <reason>" | `command/args.go:27`, `:29` |
| `ArgsOf`: wraps the JSON encoder's | `command/args.go:106` `fmt.Errorf("command: arguments: %w", err)` |
| `Scope.String`: the name, or "global" for Global | `command/command.go:237`–`240` |
| `Run`: `ErrUnknown`, `ErrUnavailable`, `ErrRefused`, or an `*ArgError` | `command/dispatch.go:163`, `:179`, `:182`, `:185`; `command/registry.go:90`; `command/decode.go:219`, `:230`, and every `check` return |
| `Run`: a refusal wraps the gate's error, a `*PanicError` when it panicked | `command/gate.go:140`; `command/panic.go:49` |
| `Run`: the handler's error, or a `*PanicError` wrapping `ErrPanicked` | `command/panic.go:39`, `:42`, `:30` |
| `Run`: ctx's error before the loop takes a Loop command | `command/dispatch.go:123`, `:143` |
| `PanicError.Error`: names the command, gate or handler, leaves out Value | `command/panic.go:23`–`26` |
| `WriteResult`: wraps the encoder's or w's; an unknown Format | `command/result.go:64`, `:73`, `:80`; `:77` |
| `Rebuild`: New's keymap and error | `keymap/keymap.go:252` |
| `ExportVSCode`: wraps the encoder's or w's | `keymap/vscode.go:354`, `:357` |
| `Pane.Arrange`: Place's error | `layout/layout.go:105` |
| `Responsive.Arrange`: the chosen node's error | `layout/layout.go:190` |
| `Context.Place`: wraps `ErrDuplicatePane` | `layout/layout.go:324` |
| `Context.Arrange`: n's error; nil arranges nothing | `layout/layout.go:337`–`340` |
| `Solve`: `ErrBadArea`, `ErrStateVersion` wrapped, `ErrDuplicatePane`, the first Arrange error | `layout/layout.go:353`, `:356` (`layout/state.go:38`), `:362`, `:368` |
| `Split.Arrange`: `ErrBadSplitName`; `ErrBadSize` for a Size or a Gap; a child's as it is | `layout/layout.go:309`, `:311`; `layout/size.go:86`–`94`, `:133`, `:156` |
| `Report`: w's, or with `WithReportJSON` the encoder's | `termcap/report.go:76`, `:79`, `:95` |
| `Link`: `ErrScheme`; `url.Parse`'s error | `termsvc/termsvc.go:66`; `:63` |

#### Tests

* `go vet ./command/ ./keymap/ ./layout/ ./termcap/ ./termsvc/`: clean.
* `go test` over the same five packages, `-count=1`: ok, each.

#### Mutations

None, as planned: the step changes comments only. D6's three comments are
checked by Step 7's `TestEveryExportedNameIsDocumented` and its mutation
S7-4.

#### Gates

* **The Windows host,** `--label 19s4` over the step's 11 Go files: "gates:
  19 passed, 0 failed, 0 skipped in 714s"; `release-check` "263 file(s)
  clean in 1 module(s)" (334s), `race` 104s, `shuffle` 134s, `lc-all-c`
  64s, `vuln` "No vulnerabilities found". apicheck alone: "against
  v0.12.0, 0 incompatible change(s)".
* **The macOS host, the Linux host and the identifier scan: not yet run**
  (V6). The diff was searched for the local account name, real-machine
  paths and the mail domains: none.

## Amendment 2026-12-05: renumbered from 0019

This PLAN was written as 0019 and became 0030 at the merge, because upstream
had taken 0019 for the docs-only-CI record. Its numbering aside, the record
below is unchanged. The parallel palette implementation it served was dropped
at that merge in favour of upstream's, so the palette rows here describe work
that is no longer in the tree; the `fuzzy`, `termsvc` and `workspace` items,
and the zero-value tests, survive.

### Reconciliation under 0031-PLAN P1, 2026-12-05

The current-baseline reconciliation at the beginning of this PLAN disposes of
every original Step 1–9 and A1–A12 criterion and assigns D1–D12 to one current
owner. Steps 1, 3 and 4 retain their executed history; Step 2 is evidence
about the dropped parallel implementation only. Old Step 2–9 patches,
`v0.12.0` comparisons, `palette/frecency.go` paths, pre-v2 imports and the
0008 Step 9 release dependency are historical, not executable instructions.

0031-PLAN P2 owns the current `palette/recents.go` zero-value behavior and
records its evidence here after P2. 0031-PLAN P3's duplicate-amendment checker
is a separate narrow exception, not the old broad conformance Step 7. The
C1–C5 continuation is fully specified above but remains unexecuted and
unapproved; this PLAN remains `in-progress`, not `complete`.

### 0031-PLAN P2: the current zero `Frecency`, 2026-12-05

`palette/recents.go` now initializes constructor defaults under `f.mu` in
`Record` and successful `ReadFrom`; invalid reads do not mutate the store. Its
type documentation states the ready zero value and concurrent-use contract.
Six `TestFrecencyZero*` tests cover empty/invalid operations, decay, exact and
excess limits, tie ordering, persistence, failed reads, options and
concurrency, and all pass.

The pre-fix controls failed as intended: record/maximum/concurrent tests hit
`panic: assignment to entry in nil map`, while the read test reported `zero
entries after read = 0; want 500`. Independent mutations also failed for
their intended reasons: no map initialization produced the same nil-map
panic; no half-life default produced `zero initial score = NaN; want 1`; no
maximum default produced `entry counts at maximum: zero 0, constructed 500`.
`GOWORK=off go test ./palette -count=1`, the same command with `-race`, and
`make pre-add-check FILES="palette/recents.go palette/recents_test.go"` all
exited 0; pre-add reported two files clean in one module.

This completes D3's current `Frecency` behavior and the revised A5
`Frecency` portion. C1–C5 remain separate, unapproved work; this PLAN stays
`in-progress`.
