---
status: in-progress
date: 2026-12-05
associated-madr: "0031-MADR-reconcile-divergent-api-practices.md"
---
# Implement the reconciliation of the parallel API-practices work with v2

Associated MADR: [0031-MADR-reconcile-divergent-api-practices.md](0031-MADR-reconcile-divergent-api-practices.md)

The owner selected MADR Q1-A, Q2-A, Q3-A, Q3-Z1, Q4-B and Q5-A on
2026-12-05 and requested this plan for review. On 2026-12-05 the owner
approved the completed plan and authorized its P0 commit to `main` in the
approval turn. **The plan is in-progress.** Execution remains limited to the
approved phases and file lists. Each subsequent commit requires its own
explicit current-turn authorization; stop at that boundary and ask. No push,
tag, branch change or publication is authorized.

An independent documentation review on 2026-12-05 fetched `origin` and found
`origin/HEAD` unchanged at `2928c3d`. Both 0031 records and their two index
rows were already staged from authoring. That pre-existing state is baseline
information, not P0 execution or evidence of plan approval.

## Goal

1. The palette and API-practices records distinguish upstream v2 decisions
   from the parallel branch, and state the actual released logger and overlay
   APIs.
2. The API-practices and documentation plans have an explicit,
   non-overlapping ownership map and a current-tree continuation for the
   API-practices work. Old patches and old release criteria
   cannot be mistaken for instructions against v2.
3. A zero `palette.Frecency` has the same externally observable defaults as
   `NewFrecency()`, including persistence, bounds and concurrent use; the
   released `WithLogger(slog.Handler)` signature is unchanged.
4. The existing records check rejects duplicate canonical amendment labels,
   and its tests prove the new rule on broken and valid scratch fixtures.
5. Existing history remains intact; no release or publication occurs. The
   resulting tree, checks and outgoing history are reviewed and recorded.

## Scope

### Baseline

At original planning on 2026-12-05, `HEAD` was `01f42f9`; the locally
recorded `origin/main` was `2928c3d`, and `main` was 11 commits ahead. The
MADR and then this PLAN were initially untracked drafts; `check_records.py`
reads only files named by `git ls-files`, so `--next` still reported `0031`.
That was drafting history, not a durable execution prerequisite.

At independent review later on 2026-12-05, `git fetch origin` exited 0 and
`origin/HEAD` still named `origin/main` at
`2928c3d3a83afae4acf050e8e8b74dfb272a6029`; local `HEAD` remained
`01f42f93c9257a3571ee5e40ade6a3f20d05bd45`, 11 commits ahead. Exactly three
paths had pre-existing staged authoring changes: both 0031 records and
`docs/README.md`, whose index rows name both records. Since staged additions
are returned by `git ls-files`, the record checker then included both 0031
records, reported 69 records with 0 errors, and `--next` reported `0032`.

The existing root `go.mod` uses `/v2`. `palette/recents.go` uses a mutex,
initializes defaults in `NewFrecency`, and assigns to the entries map in
`Record`. `ReadFrom` builds a replacement map before acquiring the mutex,
then replaces and trims it under the mutex. `palette/options.go` keeps a
non-nil supplied `slog.Handler` as a new logger; an untyped nil does not
replace an earlier option. No logger implementation or signature changes.

### Files that may be changed

| Phase | Exact files |
| :--- | :--- |
| P0 | `docs/decisions/0031-MADR-reconcile-divergent-api-practices.md`, this PLAN, `docs/README.md` |
| P1 | `docs/decisions/0008-MADR-command-palette.md`, `docs/decisions/0008-PLAN-command-palette.md`, `docs/decisions/0030-MADR-go-library-api-practices.md`, `docs/decisions/0030-PLAN-go-library-api-practices.md`, `docs/decisions/0027-MADR-keep-docs-accurate-and-current.md`, `docs/decisions/0027-PLAN-keep-docs-accurate-and-current.md`, `docs/README.md`, this PLAN |
| P2 | `palette/recents.go`, `palette/recents_test.go`, this PLAN, `docs/decisions/0030-PLAN-go-library-api-practices.md` |
| P3 | `scripts/check_records.py`, `scripts/check_records_test.py`, this PLAN |
| P4 | this PLAN, `docs/README.md` |

A listed file need not change if the phase's specified verification proves
no change is needed. No other tracked or untracked repository file may be
changed. Read `docs/glossary.md`, `workspace/overlay.go`, both workflows,
`AGENTS.md`, and every other citation without editing them; if a citation
actually needs correction in an unlisted file, stop and prompt for a scoped
deviation before editing it. Do not reinterpret the file list as permission
to alter unrelated user work.

### Explicit exclusions

* No changes to `palette.WithLogger`, no new logger option, public signature,
  dependency, module path, tags or release.
* No implementation of the remaining 0030 examples, `launch` seams or
  broad conformance suite. P1 re-baselines and specifies their continuation;
  executing that continuation requires its own explicit plan approval.
  This preserves Q3-A's work rather than claiming it was completed here.
* No branch creation, checkout, reset, rebase, history rewrite, deletion,
  stash, push, force push, or publication. `origin/main` is a remote-tracking
  reference fetched during the review; execution must recheck it rather than
  assume it still reflects the live remote.
* No new broad semantic documentation checker. P3's check covers the
  narrow canonical-heading rule below, not the truth of prose or code.

## Rules and prerequisites

1. Before P0, run `git status --short --branch`, `git rev-parse HEAD`,
   `git rev-parse origin/HEAD`, and `python -B scripts/check_records.py
   --next`. Require the reviewed commit identities above and exactly the
   three named authoring paths across `git diff --name-only` and `git diff
   --cached --name-only`, with no other staged, unstaged or untracked path.
   While those records remain uncommitted, require `--next` to print `0032`.
   Also inspect the full decisions and reports directories for another 0031
   record. Any mismatch stops execution; ask rather than overwriting work,
   reallocating a number or treating an old untracked-draft state as current.
2. Follow `AGENTS.md`, the 0031 MADR, and the current host's Git and
   pre-add instructions. At every phase boundary inspect full `git diff`
   and `git status`; stage only the named phase files after checks. New
   files must be included when reviewing and checking the phase, not merely
   inferred from a tracked diff.
3. Each phase has a commit boundary. Before staging Go files use the
   repository's pre-add wrapper on every changed Go file. Before every
   commit run the applicable Go, document and script checks against every
   staged file. Stop and obtain the explicit current-turn commit and
   protected-branch authorization required by the Git skill; do not infer
   it from plan approval. Use the configured message hook and
   `git commit --no-edit`; do not author the message. Never push without a
   separate explicit request in that turn.
4. Write logs and negative fixtures outside the repository. Capture each
   command's exit status before inspecting output; read the full output for
   a verdict. Do not use a filter as the command's exit-status gate. Do not
   modify the real tree to plant a defect. Assert every scratch mutation
   landed exactly once and verify the intended test actually ran.
5. A failing check, changed baseline, new required file, changed decision,
   or incorrect step is a deviation: stop, establish whether it predates
   the change, offer real fixes and obtain the owner's choice. Record a
   dated deviation here and amend the MADR if a decision or its factual
   premise changes, before continuing. Do not weaken, skip or remove a
   failing check.
6. The existing full docs check is `make markdownlint check-records
   docs-check disclosure-check`; markdownlint's configuration excludes
   MADR and PLAN files. Manually review those records. At the reviewed
   baseline both drafts are staged additions, so `scripts/check_records.py`
   and its real-repository test case already include them; the successful
   69-record result is evidence about the staged paths and working-tree
   contents. If execution finds them untracked instead, that is a baseline
   mismatch under Rule 1, not a reason to repeat the obsolete scratch
   bootstrap silently.
7. Cross-host verification uses `available-dev-hosts` and the repository's
   `tools.verify remote`, not machine names embedded in committed records.
   Verify the host and toolchain before trusting it. The macOS host is
   local-execution-only under that skill; this Windows session cannot claim
   a macOS run merely by cross-compiling. If a required host or its local
   `verify.json` is unavailable, stop and ask for a real resolution; never
   claim that the missing check passed.

## Implementation Steps

### P0 — Bootstrap the approved records and index

1. Record the owner's approval in this PLAN and change its status to
   `in-progress`. Keep
   [0031-MADR-reconcile-divergent-api-practices.md](0031-MADR-reconcile-divergent-api-practices.md)
   `accepted`. Verify that the existing
   0031 rows in `docs/README.md` name both records; update the PLAN row from
   `proposed` to `in-progress`, keep the MADR row `accepted`, and add no
   duplicate rows. Preserve the MADR and PLAN's distinction between initial
   untracked drafting and the reviewed staged state.
2. Because both records are staged additions at the reviewed baseline, run
   `python -B scripts/check_records.py` directly in the real repository and
   require 69 records with 0 errors. Verify both 0031 rows, their links, the
   shared number and paired `associated-madr`. Then run `make markdownlint
   check-records docs-check disclosure-check` and manually review both
   records, which Markdown lint excludes. No scratch bootstrap is needed for
   the reviewed staged state.
3. Review the complete staged and unstaged diffs. After explicit plan
   approval, stage exactly the three P0 files so the staged content includes
   any reviewed corrections, rerun the full docs checks and the 69-record
   assertion, and review the resulting staged diff in full. Do not stage any
   implementation file or unrelated user work.
4. Commit exactly those three files only with the required explicit commit
   and `main` authorization. If not given, stop and ask. Record the actual
   commit and verification in the next phase's execution entry.

### P1 — Reconcile records and re-baseline the continuation

1. In
   [0008-MADR-command-palette.md](0008-MADR-command-palette.md), retain the
   released upstream headings A5 and A6 unchanged.
   Relabel the parallel headings at the old `:1100–1316` as
   `Parallel A5` through `Parallel A10`; state their source as the parallel
   line of development and that they are historical, not current v2
   authority. Annotate internal references to those parallel labels,
   including the A3 leak-profile, `Params`, and A10 logger annotations;
   leave the upstream A5.1–A5.3 and A6 references intact. Move the stray
   parallel A4 item-2 discussion into a clearly marked parallel A4
   historical section, preserving its text and decision provenance.
2. Add a dated reconciliation amendment with a unique canonical A7 in that
   MADR: current `OverlayClosedMsg` is `struct{}`, the released
   `WithLogger` takes `slog.Handler`, and parallel A7/A10 are not the
   released implementation. Correct the misleading struck-through logger
   annotations without erasing what the parallel branch decided. Describe
   nil handler and option ordering from `palette/options.go:70–75,112–119`;
   do not promise behavior for a typed-nil implementation of the handler
   interface without testing it.
3. Read all of that MADR's citations in
   [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md),
   `docs/glossary.md`, `workspace/overlay.go`, `docs/README.md` and the
   repository's other tracked Markdown and Go files. Keep the existing
   upstream A5/A6 references where they already denote the released
   decisions; annotate the PLAN only if its own text is ambiguous. If another
   file needs an edit, apply Rule 5; do not silently expand scope.
4. Amend
   [0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
   D1, D3 and D7 and its 2026-12-05 merge note: palette is released as v2;
   `WithLogger(slog.Handler)` stays; the zero-value change
   is assigned to P2 of this plan and is not complete until P2's execution
   record proves it; historical measurements and examples retain their
   original baseline. Mark the old logger replacement and pre-v2 release
   assumptions superseded, not retroactively correct.
5. Amend
   [0030-PLAN-go-library-api-practices.md](0030-PLAN-go-library-api-practices.md)
   at its beginning and in its execution record with a current-baseline
   disposition table covering each old Step 1–9 and
   acceptance A1–A12. Preserve old patches and test output, but mark the
   old Step 2–9 patch application, old file paths, `v0.12.0` comparison,
   0008 Step 9 release dependency, and conflicting A7 as historical and
   not executable. Record P2's zero-value ownership and keep this plan's
   results distinct from original branch results. Do not mark 0030
   complete.
6. Produce the current-tree continuation **inside that same 0030 PLAN**, not
   a second plan. Use `GOWORK=off go list ./...` and inspect all current
   public packages, the old D1–D12 decisions, existing examples and tests, 0027
   phases B–F, and `launch`'s `newProgram` and `save` seams. Add a table
   for each decision and old acceptance criterion: current evidence, exact
   remaining work, owning plan or explicit reason already satisfied, and
   verification. Assign overlapping documentation to 0027; give remaining
   0030 behavior, examples, seams and any approved conformance work exact
   paths, ordered steps, test commands and acceptance criteria. The
   continuation must be independently reviewable and is **not authorized
   to execute** by this 0031 plan. If inventory reveals a decision, file or
   implementation that cannot be specified without another owner's choice,
   apply Rule 5 rather than inventing one or pretending the continuation is
   complete.
7. Amend
   [0027-MADR-keep-docs-accurate-and-current.md](0027-MADR-keep-docs-accurate-and-current.md)
   D3 with the owner's explicit, narrow exception for the 0031
   duplicate-amendment rule. It does not authorize that documentation plan to
   add other gates. Amend the ownership notes in
   [0027-PLAN-keep-docs-accurate-and-current.md](0027-PLAN-keep-docs-accurate-and-current.md)
   to point to the 0030 disposition table; preserve its existing phase status
   and owner
   rulings. Update index status text only where factual changes require it.
8. Verify actual `GOWORK=off go doc ./palette WithLogger`, `git show
   v2.1.0:palette/options.go`, and `workspace/overlay.go` against the record
   text. Run `make markdownlint check-records docs-check disclosure-check`,
   and review all changed records and links manually. Record the ownership
   table, checks and any deliberate unchanged citations here. Commit P1's
   changed files after the required explicit authorization.

### P2 — Make the zero `Frecency` usable

1. In a scratch copy of the current tree, add the new tests described in
   step 3 **without changing production code**. Run the named tests with
   `GOWORK=off go test ./palette -run '^TestFrecencyZero' -count=1`; require
   nonzero status, the intended nil-map failure or named default mismatch,
   and evidence that each independently targeted test ran. Because a panic can
   stop later subtests, run the tests separately where necessary. Read the
   full outputs. Do not mutate the working tree for this experiment.
2. In `palette/recents.go`, add a private initialization helper called
   only while `f.mu` is held. If `halfLife <= 0`, use `DefaultHalfLife`; if
   `max < 1`, use `DefaultMaxEntries`; if `entries` is nil, allocate it.
   Call it in `Record` after locking and before using the map, and in
   `ReadFrom` after successful input validation and after locking but before
   replacing entries and trimming. Preserve the existing guarantee that a
   failed read leaves the store unchanged: do not initialize on a failed
   read. `Score` and `WriteTo` already safely read an empty nil map under
   the mutex; once a successful `Record` or `ReadFrom` installs entries, the
   same locked initialization ensures valid defaults. Preserve all nonzero
   constructor options, existing limits and time semantics. Document that
   the zero value is ready to use and safe for concurrent use.
3. Add named tests in `palette/recents_test.go`, each with a name beginning
   `TestFrecencyZero` so P2 step 1 actually selects it, using
   `testing/synctest` for deterministic time. Compare zero and constructed
   stores for:
   empty `Score` and `WriteTo`; empty and overlong IDs; initial record and
   repeated score after one half-life; exactly `DefaultMaxEntries` and one
   beyond, including deterministic tie ordering; valid `ReadFrom` into a
   zero store, including more than the default maximum; failed `ReadFrom`
   leaving pre-existing state unchanged; `WriteTo`/`ReadFrom` round trip;
   subsequent `Record` and score. Verify `WithHalfLife` and
   `WithMaxEntries` still take effect on constructed stores. Include
   concurrent `Record`, `Score`, `WriteTo` and valid `ReadFrom` calls on a
   zero store, with race detection and invariants that do not depend on
   goroutine ordering.
4. In separate scratch copies, prove the new tests fail for three planted
   regressions: no map initialization, zero half-life used for decay, and
   zero maximum used for trim. Assert each mutation anchor and resulting
   source before running the specific named test. Require the intended
   failure and actual test execution for each, not a build error or an
   unrelated panic. Keep full logs outside the repository.
5. Run `GOWORK=off go test ./palette -count=1`, `GOWORK=off go test -race
   ./palette -count=1`, and `make pre-add-check FILES="palette/recents.go
   palette/recents_test.go"`.
   Record exact outputs and mutation failure lines here and in the 0030
   execution record. Commit only the P2 changed files after required
   authorization.

### P3 — Detect duplicate canonical amendment headings

1. Extend `scripts/check_records.py` within `Checker.run` with a check over
   tracked MADR files only. Recognize canonical top-level amendment headings
   of the repository's existing form `### A<number> (` with a positive
   integer; two identical numeric labels in one MADR are an error naming
   the file, duplicate line, first line and label. Scope is deliberately
   this heading form: `#### A1.1`, `### Parallel A5`, ordinary prose,
   headings in fenced code, PLAN headings and identical labels in different
   MADRs do not collide. Do not inspect or reinterpret historical prose.
   Handle backtick and tilde fences with matching delimiter character and
   closing length at least the opening length, so examples inside longer
   fences are not interpreted as headings.
2. Extend `scripts/check_records_test.py` using its existing throwaway Git
   repository harness: a valid single amendment exits 0; two canonical A5
   headings in one MADR exit 1 with the exact duplicate and both locations;
   A5 in two different MADRs is valid; duplicate A5 headings in a PLAN are
   ignored; historical `Parallel A5`, nested A5.1 and ordinary prose are not
   canonical duplicates. Cover backtick and tilde fences, a four-backtick
   fence containing triple backticks, a shorter would-be closing fence that
   must not end the fence, and a longer valid closing fence that does end it.
   Assert the expected exit status and collision locations for each case, not
   merely that a fixture exists. Preserve all existing tests and the
   clean-real-repository case.
3. Prove the **checker** on a scratch repository containing two tracked
   `### A5 (...)` headings: exit 1 and the named collision. Assert the
   fixture has exactly two headings and both are tracked. Change only the
   second heading in the scratch fixture to `### Parallel A5 (...)`, assert
   that edit landed and require exit 0. Then prove the **test harness** by
   running the new test against a scratch copy of the checker with the new
   duplicate check disabled, using the harness's existing `CHECK_RECORDS`
   environment override to name that scratch checker: the run must exit
   nonzero and report that the duplicate case unexpectedly passed. Inspect
   every case's verdict so an unrelated harness failure cannot masquerade as
   the intended proof. Neither experiment touches this worktree. Read both
   logs in full.
4. Run `python -B scripts/check_records_test.py`, `python -B
   scripts/check_ci_filters.py`, and `make markdownlint check-records
   docs-check disclosure-check`. Confirm `.github/workflows/ci.yml` and
   `.github/workflows/docs.yml` already run `make check-records`; no
   workflow change is planned. Record the negative evidence and results in
   this PLAN. Commit P3's changed files after required authorization.

### P4 — Final verification and handoff

1. On Windows, run each command individually and capture complete output:
   `python -B scripts/check_records_test.py`, `python -B
   scripts/check_ci_filters.py`, `make markdownlint check-records docs-check
   disclosure-check`, `GOWORK=off go test ./... -count=1`, `GOWORK=off go
   test -race ./palette ./keymap ./termsvc ./workspace -count=1`, `make
   apicheck`, and
   `make release-check`. Run module checks in the repository's prescribed
   mode; `make release-check` is the authoritative full per-module gate.
   The API check must report zero unapproved incompatibilities against the
   actual latest applicable v2 tag, not the old `v0.12.0` baseline.
2. Use `python -B -m tools.verify remote <configured-linux-host> --label
   0031-linux -- --only race,release-check` for the Linux host, after
   verify-before-trust. The placeholder is a local config key resolved at
   execution, not a literal hostname to commit. For macOS, the
   `available-dev-hosts` skill requires local execution on that host: run
   `python3 -B -m tools.verify gates --label 0031-macos --only
   race,release-check` in a verified scratch copy of the exact phase tree
   and history. Record exact tree identity, versions and complete results.
   Because this Windows session cannot execute locally on that host, hand the
   exact scratch-copy procedure to the owner's macOS session; do not
   substitute SSH or cross-compilation for the required local run. If either
   run is unavailable, stop for a resolution rather than marking it passed.
3. Run `python -B -m tools.verify scan --base origin/main` with configured
   private identifier patterns, and the repository's pre-push disclosure
   guard over the exact outgoing range using the procedure in `AGENTS.md`.
   Do not print real identifiers into committed records. Review all
   outgoing commit contents as well as the net diff, and distinguish local
   upstream from an independently refreshed remote. A disclosure finding
   stops the phase and is reported; do not rewrite published history.
4. Read `git diff origin/main HEAD` and the phase diff in full, verify
   staged and untracked state, and confirm only approved files changed.
   Record all phase commits, full verdicts, scratch negative-test evidence,
   host coverage, the 0030 continuation's approval boundary and any
   deviations. Set this PLAN `complete` and update its index row only when
   every criterion below is met. Commit the close-out after the required
   explicit authorization. Do not push.

## Verification

### Acceptance criteria

* P0–P4 are completed in order, with the phase commits and approval
  boundaries recorded. Each phase contains only its listed files.
* 0008's released A5/A6 references remain unambiguous; the parallel
  material has distinct labels and provenance, and the 0008 and 0030
  decisions describe `WithLogger(slog.Handler)` and `OverlayClosedMsg
  struct{}` accurately. Historical evidence is not presented as a current
  live measurement.
* 0030's old patches and baseline are annotated as historical, every old
  step and A1–A12 criterion has a disposition, and its current continuation
  names the current package inventory, exact scope and test commands. 0027
  owns overlapping documentation once; its exception for this one checker
  is explicit. The continuation is not reported executed.
* `Frecency` zero and constructor values meet P2's operation, persistence,
  bounds, timing and concurrency contracts; nonzero options and failed-read
  semantics remain unchanged. The pre-fix control and each planted
  regression were observed failing for the intended reason; all corrected
  tests pass with race detection.
* The P3 duplicate-heading fixture is rejected, the valid fixture is
  accepted, and the scratch-disabled checker makes the new harness fail.
  The normal records check passes and is run by both existing docs paths.
* The Windows, Linux and macOS commands above pass against the exact tree;
  logs, host/toolchain identities in redacted form, API baseline and negative
  evidence are recorded. No unavailable check is reported as passed.
* The outgoing range and final tree pass the identifier and disclosure
  checks. The tree has no unexpected changes; no push, tag or branch
  operation occurred.

## Rollout and Rollback

The rollout is the five phase commits, P0 through P4, with no publication.
Keep `origin/main` and the pre-existing local history intact. If an approved
change needs reversal, prefer a new corrective commit after explicit owner
authorization; do not reset, restore or discard uncommitted work as a
cleanup or diagnostic. A revert or any other destructive operation needs
specific approval in the turn it is performed. After a future publication,
fix forward; do not rewrite published history without the maintainer's
explicit decision. A release or push is a separate task.

## Execution Record

The pre-existing staged 0031 records and index rows were authoring state, not
evidence of plan approval. The baseline, independently reproduced Windows
test results, direct zero-value control and remaining limitations are in the
associated MADR. Add dated entries during execution, preserving original
steps and recording all deviations and commit identifiers.

### P0 — Bootstrap the approved records and index

*2026-12-05, approval.* The owner approved the completed plan and authorized
its P0 commit to `main` in the approval turn. The MADR remains `accepted`;
this PLAN and its index row move from `proposed` to `in-progress`. No P1–P4
phase has been executed.

*2026-12-05, verification before staging.* Each command exited 0:

* `make markdownlint check-records docs-check disclosure-check`: Markdown
  lint checked 25 files with 0 issues; `check-records` reported 69 records
  and 87 Markdown files with 0 errors; 20 guide excerpts were clean;
  `TestDefaultsInventory` passed; disclosure checked 1,218 tracked files
  with 0 findings. MADR and PLAN files are excluded from Markdown lint and
  were reviewed manually.
* `python -B scripts/check_records_test.py`: 33 passed, 0 failed, including
  the real-repository case.
* `python -B scripts/check_ci_filters.py`: 0 problems.
* `git diff --check`: no findings.

### P1 — Reconcile records and re-baseline the continuation

*2026-12-05, P0 close-out and P1 implementation.* P0 committed as `6d58513`.
P1 relabelled Parallel A4–A10 in 0008-MADR, retained upstream A1–A6, added
canonical A7 with the released logger and overlay contracts, and annotated
the completed 0008 PLAN without changing its historical release quotation.
0030-MADR D1, D3 and D7 now distinguish parallel decisions from current v2
authority. The 0030 PLAN has a disposition for every old Step 1–9 and A1–A12,
a D1–D12 ownership map, and an unapproved C1–C5 current continuation; it
remains `in-progress`. 0027's records contain only the narrow Q4-B exception
and ownership note; its phase status and pause are unchanged.

*Inventory.* `GOWORK=off go list -json ./...` and a read of every public
package's `_test.go` files found 37 public packages: 18 with examples and 19
without. The continuation names all 19 `example_test.go` paths. Current
`launch/run.go` and `launch/restore.go` still contain the two mutable seams.
No `internal/conformance/api_test.go` exists. C1–C5 remain unexecuted.

*API verification.* `GOWORK=off go doc ./palette WithLogger` printed `func
WithLogger(h slog.Handler) Option`; `git show
v2.1.0:palette/options.go` contains the same released signature.
`GOWORK=off go doc ./workspace OverlayClosedMsg` printed `type
OverlayClosedMsg struct{}` and its upstream A6 reference. `make apicheck`
reported `against v2.12.1, 0 incompatible change(s)` and `apicheck: clean`.
`GOWORK=off go test ./... -run '^Example' -count=1` exited 0 for every
existing example; 19 packages still have no example.

*Deliberately unchanged citations.* `docs/glossary.md` retains A5.2 and A6,
`workspace/overlay.go` retains A6, and palette source/tests retain A5.2/A5.3
and A6 because those are the released upstream decisions. The completed 0008
PLAN retains its release-time A1–A6 quotation. Other tracked Markdown and Go
references name A3, upstream A4, A5.2/A5.3 or A6 and need no correction. No
file outside P1's approved list was edited.

*Documentation checks before staging.* Each exited 0: `make markdownlint
check-records docs-check disclosure-check` (25 files linted with 0 issues;
69 records and 87 Markdown files with 0 errors; 20 guide excerpts clean;
`TestDefaultsInventory` passed; 1,218 tracked files with 0 findings);
`python -B scripts/check_records_test.py` (33 passed, 0 failed);
`python -B scripts/check_ci_filters.py` (0 problems); and `git diff --check`
(no findings). The eight P1 files were also reviewed manually because MADR
and PLAN files are excluded from Markdown lint.

### P2 — Make the zero `Frecency` usable

*2026-12-05, P1 close-out and P2 implementation.* P1 committed as `cc8fa68`.
`palette/recents.go` now has a private `initLocked` helper, called only while
`f.mu` is held, which supplies `DefaultHalfLife`, `DefaultMaxEntries` and the
entries map. `Record` calls it before map use; successful `ReadFrom` calls it
after validation and locking but before replacement and trimming. Failed reads
remain unchanged. The type documentation says the zero value is ready to use
and safe for concurrent use. Nonzero constructor options are preserved.

*Pre-fix controls, before production code changed.* Two fixture mistakes were
corrected first: a valid `missing` ID was moved out of the invalid-ID loop,
and the post-read ID became `000-new` so it wins rather than loses the
deterministic trim tie. The corrected empty/invalid-ID and constructor-option
tests passed. `TestFrecencyZeroRecordDefaults`,
`TestFrecencyZeroMaxEntriesAndTieOrder` and `TestFrecencyZeroConcurrent`
each exited 1 with `panic: assignment to entry in nil map` at
`palette/recents.go:119`. `TestFrecencyZeroReadFromAndFailedRead` exited 1:
`zero entries after read = 0; want 500`, followed by zero subsequent scores
where the constructor defaults required nonzero values. These were behavioral
failures, not build errors.

*Final tests.* `GOWORK=off go test ./palette -run '^TestFrecencyZero'
-count=1 -v` ran and passed all six tests: empty and invalid IDs, record
defaults, maximum and tie ordering, valid/failed persistence, constructor
options and concurrent calls. Exactly 500 and 501 entries, deterministic tie
order, half-life decay, round trips, failed-read atomicity and subsequent
record/score behavior all matched `NewFrecency()`.

*Mutation proofs on independent scratch copies.* Each mutation was read back
before its named test ran and produced a behavioral failure:

* no map initialization: `TestFrecencyZeroRecordDefaults` exited 1 with
  `panic: assignment to entry in nil map` at the mutated `recents.go:131`;
* no half-life default: `TestFrecencyZeroRecordDefaults` exited 1 with `zero
  initial score = NaN; want 1`;
* no maximum default: `TestFrecencyZeroMaxEntriesAndTieOrder` exited 1 with
  `entry counts at maximum: zero 0, constructed 500`.

*Final gates.* Each exited 0: `GOWORK=off go test ./palette -count=1`;
`GOWORK=off go test -race ./palette -count=1`; and `make pre-add-check
FILES="palette/recents.go palette/recents_test.go"`, which reported `2
file(s) clean in 1 module(s) (gofmt, golangci-lint, go vet, go test, go mod
tidy, govulncheck)`. No P3 work has been executed.

### P3 — Detect duplicate canonical amendment headings

*2026-12-05, P2 close-out and P3 implementation.* P2 committed as `2d6c26f`.
`Checker.run` now checks tracked MADR files for duplicate canonical `###
A<number> (` labels, with a positive integer, and reports the duplicate and
first line. PLAN headings, `Parallel A5`, nested A5.1, prose and identical
labels in different MADRs are excluded. Backtick and tilde fences match by
delimiter character, and a close must be at least the opening length. The
implementation validates headings, not the truth of record prose.

*Harness evidence.* `python -B scripts/check_records_test.py` reported 41
passed, 0 failed. New cases cover a valid amendment, a duplicate with both
locations, identical labels in two MADRs, PLAN exclusion, parallel/nested/
prose exclusions, four-backtick and four-tilde fences containing shorter
runs, and longer valid closes exposing a real duplicate. `python -B
scripts/check_ci_filters.py` reported 0 problems. Both workflows already run
`make markdownlint check-records docs-check disclosure-check`, so no workflow
file changed.

*Independent checker and disabled-harness proofs.* A scratch Git repository
tracked exactly two `### A5 (...)` headings. The checker exited 1 with
`docs/decisions/0001-MADR-first.md:5: duplicate amendment A5; first at line
3`. Changing only the second to `### Parallel A5 (...)`, after reading the
edit back, produced `check-records: 2 record(s), 3 Markdown file(s), 0
error(s)`. Running the harness with `CHECK_RECORDS` naming a scratch checker
whose duplicate loop was removed exited 1: 37 checks passed and the four
duplicate-detection assertions failed, including `duplicate amendments exit
1: want 1, got 0` and both longer-close cases. This proves the new harness
cases fail when detection is absent.

*Final documentation checks.* `make markdownlint check-records docs-check
disclosure-check` exited 0: 25 files linted with 0 issues, 69 records and 87
Markdown files with 0 errors, 20 guide excerpts clean, defaults inventory
passed, and 1,218 tracked files with 0 findings. No P4 work has been executed.

### P4 — Final verification and handoff

*2026-12-06, Windows checks started; phase not closed.* P3 is `89a6453`.
`HEAD` is `89a645360a7c2d676febe165de92bd042a2a8721`. `origin/HEAD` still
names `origin/main` at `2928c3d3a83afae4acf050e8e8b74dfb272a6029`. The
worktree was clean before this entry. This phase is not complete, this PLAN
stays `in-progress`, and its index row is unchanged. No push, tag or branch
change. No check below that did not exit 0 is treated as passed.

*Windows commands that exited 0.* Each was run on its own. Toolchain:
go1.27.4 windows/amd64, golangci-lint 2.15.0.

* `python -B scripts/check_records_test.py`: 41 passed, 0 failed.
* `python -B scripts/check_ci_filters.py`: 0 problems.
* `make markdownlint check-records docs-check disclosure-check`: 25 files
  linted, 0 issues; 69 records and 87 Markdown files, 0 errors; 20 excerpts
  clean; `TestDefaultsInventory` passed; 1,218 tracked files, 0 findings.
* `GOWORK=off go test ./... -count=1`: every package `ok`.
  `internal/limits` has no test files.
* `GOWORK=off go test -race ./palette ./keymap ./termsvc ./workspace
  -count=1`: all four packages `ok`.
* `make apicheck`: `against v2.12.1, 0 incompatible change(s)` and
  `apicheck: clean`.
* `go test ./... -count=1` with `GOWORK` set to this repository's `go.work`:
  every package `ok`.
* The pieces `scripts/go-precheck.py` runs, each exit 0: `gofmt -l` on the
  tracked Go files printed nothing; golangci-lint for `linux`, `darwin` and
  `windows` reported `0 issues` each; `GOWORK=off go vet ./...`;
  `GOWORK=off go mod tidy -diff`; `GOWORK=off govulncheck ./...` printed
  `No vulnerabilities found.`; `python -B scripts/go-modules.py --check`;
  `python -B scripts/go-examples.py` printed `47 case(s) run`, `20
  excerpt(s) checked` and `examples: clean`.

*`make release-check` did not complete in this session.* The combined
command was started. The session harness stopped it at 600 seconds. Its log
contained only `go-precheck: module . (518 file(s))`. That attempt has no
exit status of 0. A later `go test -json -timeout 240s
./internal/conformance/`, with a fresh build cache, wrote `PASS` and `ok
... 176.574s`, then did not return to the shell before the harness stopped
it at 360 seconds. The required `-count=1` suite had already passed.

*2026-12-06, owner ran the combined gate.* The owner reported that
`make release-check` passed in their own terminal, which is not subject to
this session's 600-second stop. This session did not capture that command's
output or exit status, so the record attributes the pass to the owner and
does not quote a summary line it did not see. A repeat started here was
stopped again at 600 seconds with the same one-line log; that repeat is not
a second pass and does not contradict the owner's report. The Windows
release gate is accepted on the owner's report. Linux and macOS remain open.

*Linux remote and the identifier scan did not run.* The local `verify.json`
that `tools.verify` reads is absent. `python -B -m tools.verify scan --base
origin/main` and `python -B -m tools.verify remote linux --label 0031-linux
-- --only race,release-check` each exited 2 with `no config`. Neither is
passed.

*Disclosure guard.* The repository pre-push guard was run over
`refs/heads/main` from `2928c3d` to `89a6453` against the GitHub origin URL.
It exited 0 with no findings. The portable `make disclosure-check` result is
the 1,218-file pass above.

*macOS was not run.* This session is Windows. The plan requires a local run
on the macOS host and forbids substituting SSH or cross-compilation. That
run has not happened. It is not passed.

*Stopped.* The Windows release gate is the owner's reported pass, recorded
above. P4 stays open until the Linux run and the macOS run each have an
observed result, and the owner authorizes the close-out commit on `main`.
The 0030 C1–C5 continuation remains unapproved and has not been started.
