---
status: accepted
date: 2026-12-05
decision-makers: repository owner
informed: contributors
---
# Reconcile the parallel API-practices work with the released v2 library

## Context and Problem Statement

A parallel implementation of the command palette and an API-practices
assessment were merged with a separately developed, released version of the
same library. The resulting tree retains useful API documentation and one
small error-handling change, but also retains accepted decisions and an
in-progress plan whose premises describe the parallel implementation rather
than the released implementation. The owner asked for an assessment before
publishing the outgoing commits, actionable resolutions, and three options
with a recommendation for each open decision.

The owner selected the recommendations on 2026-12-05 and asked for a plan
for review. This accepts the decisions, not execution. It does not authorize
source changes, implementation record amendments, staging, commits,
publication, release tags, or a rewrite of any branch. The complete
implementation plan must be explicitly approved before execution.

### Baseline and limits

The original investigation was performed on Windows on 2026-12-05 at
`01f42f9`, with a clean worktree. The local `main` was 11 commits ahead of
its locally recorded `origin/main`, `2928c3d`; no network refresh was
performed at that time. An independent review later on 2026-12-05 ran `git
fetch origin` successfully: `origin/HEAD` still resolved to `origin/main` at
`2928c3d3a83afae4acf050e8e8b74dfb272a6029`, and local `HEAD` remained
`01f42f93c9257a3571ee5e40ade6a3f20d05bd45`, 11 commits ahead. The merge has
parents `16b50ba` and `2928c3d`, whose merge base is `e2a904b`. Comparisons
below use that fetched remote-tracking commit, not an unsupported claim about
the remote after the review.

At the review, the only changed paths were pre-existing staged authoring
changes to `docs/README.md` and the two 0031 records. Their staged state is
not execution of the proposed plan. No source, test, script or workflow file
had an uncommitted change.

* `git diff --name-only origin/main HEAD -- palette tools/verify` returned
  no paths. The outgoing history includes a separate palette implementation
  and verification-plan completion, but the **net tree** does not change
  those directories relative to that upstream reference. That does not make
  the historical commits individually empty or establish that their earlier
  evidence is invalid.
* `git diff --stat origin/main HEAD` reported 27 changed paths: mostly two
  large API-practices records, amendments to the palette decision, and Go
  comments, with `keymap/vscode.go` and three test files containing
  behavior or tests. The merge also introduces the recorded upstream history
  to the local branch; it must not be confused with 27 wholly new features.
* The original investigation reported that `GOWORK=off go test ./...
  -count=1`, `go test -race ./keymap ./termsvc ./workspace ./palette
  -count=1`, and `scripts/go-apicheck.py` passed. The independent review
  repeated them with `GOWORK=off` for both test commands: the full suite
  exited 0, all four race-test packages reported `ok`, and `make apicheck`
  printed `apicheck: .: against v2.12.1, 0 incompatible change(s)` and
  `apicheck: clean`. The full suite also exited 0 in an extracted archive of
  the fetched `origin/HEAD`. These are current-tree and remote-baseline
  results, not tests of every outgoing historical commit or every operating
  system. API compatibility is not behavioral compatibility or proof that a
  decision record is true.
* The existing record checker, disclosure checker, guide excerpt check and
  defaults inventory passed before this record was created. At review,
  `make markdownlint check-records docs-check disclosure-check` exited 0:
  Markdown lint checked 25 files with 0 issues, the record checker reported
  69 records and 87 Markdown files with 0 errors, the guide check reported
  20 excerpts clean, the defaults inventory passed, and disclosure checked
  1,218 tracked files with 0 findings. `.markdownlint-cli2.jsonc` lines 7–10
  and 93–130 exclude MADRs and plans, so that pass is not a validation of
  this record or the conflicting records.
* The record checker reads files from `git ls-files`
  (`scripts/check_records.py:10–11,215–223`). During initial drafting the
  0031 files were untracked and `--next` still reported `0031`. At review,
  both records and their index rows were staged, so the checker included
  them and `--next` reported `0032`. The untracked state is drafting history,
  not a current fact or a valid P0 prerequisite.
* `python -B scripts/check_records_test.py` reported 33 passed and 0 failed;
  `python -B scripts/check_ci_filters.py` reported 0 problems. `python -B -m
  tools.verify gates --list` included both `race` and `release-check`, and the
  remote command's help and parser confirm that arguments after `--` pass to
  the host's gates. These checks validate the PLAN's command names and
  existing wiring, not the availability of any remote host.
* The historical verification recorded in
  [0030-PLAN-go-library-api-practices.md](0030-PLAN-go-library-api-practices.md)
  is evidence about its original baseline and original patches. It has not
  been fully independently reproduced on the merged tree. In particular, the review's
  Windows results do not reproduce its historical mutation evidence or
  substitute for macOS or Linux verification, release checks, or a review of
  all historical commits for disclosure.

### Findings

**F1 — The logger decision assumes an API that has already shipped.**
`palette/options.go:112–119` implements `WithLogger(slog.Handler)`, and its
engine receives a `*slog.Logger` built from that handler. `git show
v2.1.0:palette/options.go` confirms that signature was present in the
`v2.1.0` tag; the release and smoke test are recorded in
[0008-PLAN-command-palette.md](0008-PLAN-command-palette.md) lines 1431
and 1594–1605. In contrast,
[0008-MADR-command-palette.md](0008-MADR-command-palette.md) A10, lines
1283–1316, and
[0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
D7, lines 494–499, decide `WithLogger(*slog.Logger)` on the premise that
palette is unreleased. Both cannot describe the current public contract.
Changing the existing parameter type in v2 would break callers, contrary to
`AGENTS.md` API convention 1. A handler is an ordinary `slog` integration
point; different shapes alone do not establish a functional defect. Whether
callers need a distinct logger-taking convenience has not been measured.

**F2 — The two palette histories have been spliced together.** In
[0008-MADR-command-palette.md](0008-MADR-command-palette.md), lines 927 and
1100 each introduce an A5, while lines 996 and 1139 each introduce an A6.
The upstream `v2` A5 specifies the `Search` name and highlight cutting; its A6 specifies `workspace.OverlayClosedMsg struct{}`.
The parallel A6 instead concerns search identity, and its A7 specifies
`OverlayClosedMsg{ID string}`. The current type is an empty struct at
`workspace/overlay.go:119–126`. The parallel A4 discussion also appears
indented after the upstream A6 at that MADR's lines 1034 onward. The completed
[0008-PLAN-command-palette.md](0008-PLAN-command-palette.md) and
`docs/glossary.md` refer to the upstream A5/A6 meanings. A
reader cannot safely infer which duplicate label or allegedly accepted
behavior applies to the released tree.

**F3 — The 0030 plan and some of its decisions no longer match their
baseline.** [0030-PLAN-go-library-api-practices.md](0030-PLAN-go-library-api-practices.md)
is `in-progress` and explicitly requires applying its embedded patches
(`:120–148`). Its amendment at `:3054–3061` says the
parallel palette implementation was dropped, but Step 2 still names
`palette/frecency.go` (`:208–215`) where the current implementation is
`palette/recents.go:55–120`; the Step 6 example patch imports the pre-v2
module at `:1660–1674`. The plan still requires a `v0.12.0` API comparison
and says 0008's release is blocked (`:34–58`, `:150–154`), although
[0008-PLAN-command-palette.md](0008-PLAN-command-palette.md) is complete and
`v2.1.0` has been released. The tag and the v2
module do not invalidate the older record's historical measurements, but
they invalidate treating its fixed file list, patches, counts, release order
and old API baseline as current instructions. The amendment in
[0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
`:727–733` says only its numbering changed; F1 and F2 show that the merge
also changed the facts relevant to decisions D1, D3 and D7.

**F4 — A useful zero-value decision is not implemented by the merged
palette.** [0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
D3 (`:415–426`) says a zero `palette.Frecency` will be usable with
constructor defaults. `palette/recents.go:101–120` instead
allocates its map in `NewFrecency`; `Record` assigns to that map, so a zero
value with a nonempty valid ID reaches an assignment to a nil map. Its
zero `halfLife` and `max` also differ from the constructor's defaults.
The review proved the failure in a scratch test added only to the extracted
`origin/HEAD` copy: `TestReviewZeroFrecencyRecord` declared `var f Frecency`
and called `f.Record("a")`. `GOWORK=off go test ./palette -run
'^TestReviewZeroFrecencyRecord$' -count=1 -v` exited 1 with `panic:
assignment to entry in nil map` at `palette/recents.go:119`. Because the net
`palette` tree is identical at `origin/HEAD` and local `HEAD`, that control
applies to both. No repository file was changed for the experiment. A
compatible zero-value implementation needs to cover every public method,
locking, default limits and persistence, not just initialize the map. An
alternative is an explicit constructor-required contract, but it would
change the existing accepted D3 decision and must be chosen openly.

**F5 — Some outgoing changes remain useful, but not all proposed work is
unique.** `keymap/vscode.go:28–55` now formats an error without a cause
instead of calling `Error` on nil; `keymap/vscode_test.go:244–260` exercises
both an identified location and an empty value. The outgoing comments name
zero-value, concurrency, error and panic contracts in existing APIs; the
`termsvc` and `workspace` zero-value tests pin selected behavior. These
changes survive the merge and the targeted tests passed. Their existence
does not establish that every new comment is complete or that the tests
cover every state and caller.
[0030-PLAN-go-library-api-practices.md](0030-PLAN-go-library-api-practices.md)
Steps 3 and 4 describe Windows tests and mutation evidence on their old
baseline, not a fresh post-merge
cross-platform certification.

[0027-MADR-keep-docs-accurate-and-current.md](0027-MADR-keep-docs-accurate-and-current.md)
and its in-progress PLAN already cover wrong statements, feature
coverage, comments on exported names and an index
([0027-PLAN-keep-docs-accurate-and-current.md](0027-PLAN-keep-docs-accurate-and-current.md)
phases B, C, D and F). Its D3 explicitly chooses no new documentation gate
for that plan.
[0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
D2, D3, D4, D6 and D8, by contrast, propose new
`internal/conformance` checks. The scopes overlap but are not identical:
examples, zero-value behavior and mutable test seams are not automatically
fixed by correcting prose. Ownership and enforcement need a current-tree
inventory rather than two plans independently claiming the same work.

**F6 — Existing checks leave a semantic gap.**
`scripts/check_records.py` checks record placement, names, index entries and
links; its previous successful result did not detect the duplicate A5/A6
or stale API claims. Markdown lint excludes the records. API diff compares
actual exported symbols against the prior tag, not prose against code.
A narrowly scoped mechanical check can detect duplicate amendment labels;
it cannot by itself decide which branch's decision is authoritative, prove
historical facts, or validate arbitrary statements about API behavior.
Any added gate must be proven against deliberately broken scratch fixtures,
not merely observed passing on the current tree.

## Decision Drivers

* Preserve v2 consumers and the module's documented compatibility policy.
* Make the released code, current decisions and future execution instructions
  agree without erasing provenance or attributing a choice to the owner that
  has not been made.
* Deliver useful changes once, with the existing 0027 work and 0030 work
  assigned explicit, non-overlapping responsibility.
* Prefer mechanisms whose maintenance cost and limitations are justified by
  a concrete failure, and prove each new test or gate can fail.
* Preserve locally committed and published work. No history operation or
  publication is implied by choosing a technical resolution.
* Keep release and CI claims bounded to checks actually run on the resulting
  tree and hosts.

## Considered Options

Five primary questions and the related Q3-Z zero-value sub-question are
offered. A complete resolution picks one option for each of the six. Every
option includes repairing the contradictory records; none treats leaving the
contradiction visible but uncorrected as a solution. The detailed trade-offs
and affected areas follow under Pros and Cons.

* **Q1 — Record provenance:** A, preserve upstream A5/A6 and explicitly
  label and reconcile the parallel decisions; B, preserve both histories in
  separately named records; C, produce one reconciled replacement for 0008
  with explicit supersession and preserved historical evidence.
* **Q2 — Logger API:** A, retain the released handler contract and correct
  the decision; B, retain it and add a distinct logger-taking option; C,
  migrate to a logger-taking primary API in a deliberately managed new
  major version.
* **Q3 — API-practices execution:** A, re-baseline 0030 and assign shared
  documentation work to 0027; B, replace its unexecuted work with a new
  plan paired to 0030; C, integrate all remaining work into an amended
  0027 plan and explicitly supersede the remaining 0030 plan.
* **Q3-Z — `Frecency` zero value:** Z1, implement constructor-equivalent
  defaults; Z2, require `NewFrecency` explicitly; Z3, add an explicitly
  initialized replacement type while preserving `Frecency`.
* **Q4 — Recurrence prevention:** A, verify reconciliation by a documented
  one-off audit and existing checks; B, add a narrowly scoped duplicate-label
  record check; C, build the broader API-practices conformance suite after
  re-inventory, including independently justified record validation.
* **Q5 — Outgoing history:** A, preserve the existing merge history and
  deliver corrective commits; B, prepare a new single-change branch from
  upstream with the fully reconciled result; C, prepare a new branch from
  upstream with a small, reviewed sequence of topical commits.

## Decision Outcome

**Chosen options:** **Q1-A, Q2-A, Q3-A, Q3-Z1, Q4-B and Q5-A**, the
owner's selection of the recommendations on 2026-12-05. This retains the
released interface and existing history, preserves the parallel branch's
evidence as historical rather than current authority, re-plans against v2,
and adds a check for the exact record collision found. The owner chose
Q4-B despite 0027's D3; execution must record that exception before adding
the check.

Q3-Z1 implements the useful zero value already chosen for `Frecency`, with
the same externally observable defaults as `NewFrecency()`, after a complete
method and concurrency review. Its alternatives remain recorded below.

### Proposed actions common to all combinations

After decisions and a separately approved plan:

1. Recheck `HEAD`, the upstream reference, dirty state, tags and concurrent
   work. Inventory the exact net diff and outgoing commits; do not assume
   today's upstream reference still represents the remote. Do not use a
   destructive Git command as a diagnostic.
2. Reconcile 0008's upstream and parallel amendments, annotating provenance
   and preserving historical evidence; inspect all affected citations and
   the completed 0008 plan. Ensure the result identifies the actual
   `OverlayClosedMsg` and the released logger API. Amend 0030's affected
   decisions and execution record before any implementation based on them.
3. Measure the current v2 tree and the remaining relevant 0027 and 0030
   tasks, assign one owner per task, and replace or annotate obsolete patches
   and release assumptions. Do not claim that historical Windows, mutation,
   or API-check results were obtained on the new baseline.
4. Preserve the useful surviving nil-error fix and tests unless a new
   independently verified defect requires a different resolution. Evaluate
   the other surviving comments against the actual implementations. Any
   behavior change, including zero-value behavior or a logger option, gets
   focused tests and a scratch-copy negative test proving each new check
   detects its intended failure.
5. Prepare a deterministic implementation plan naming affected files,
   phase boundaries, checks, cross-platform verification, compatibility
   baselines, acceptance criteria and rollback or recovery. Stop for owner
   approval. If later evidence changes scope or contradicts a decision, stop
   and record an approved deviation before continuing.
6. Before any requested publication, re-run the relevant release and
   documentation checks, review the resulting tree **and the exact outgoing
   commit range**, and run the repository's pre-push disclosure process.
   Publication, protected-branch commits, history replacement and tags
   require their own explicit authorization under the applicable rules.

### Consequences

* Good, because a future reader can distinguish released API contracts from
  parallel work and its historical evidence.
* Good, because the recommended logger path introduces no new signature or
  compatibility break merely for stylistic uniformity.
* Bad, because re-inventory, record reconciliation and independent fixture
  proofs take work before the remaining plan can execute.
* Bad, because preserving the merge history retains parallel feature commits
  in history even where their final palette tree matches upstream.
* Neutral, because the owner selected the ownership, zero-value contract,
  check and history direction; execution and publication remain separate
  approvals.

### Confirmation

The implementation plan must specify exact commands and record full outputs
and exit statuses. At minimum, confirmation must establish:

* Each amendment identifier is unambiguous; references in source, records,
  guides and the index point to the intended upstream or parallel history.
  The authoritative description of logger and overlay matches the released
  code, or the approved compatible implementation if it changes.
* Current 0030 and 0027 responsibilities, statuses, file paths, module path,
  public-package inventory and API baseline are accurate. Embedded old
  patches cannot be mistaken for current instructions. Historical test
  results are labeled with their original baseline.
* `make check-records`, `make markdownlint`, `make docs-check` and
  `make disclosure-check` pass, with the Markdown exclusion explicitly
  noted. Any new checker is first run on an isolated fixture with a planted
  collision and must fail for the intended reason, and then pass on a valid
  fixture and the corrected tree. A duplicate-label check does not claim to
  prove prose and code agree.
* `make apicheck` reports zero unapproved incompatible changes against the
  then-current appropriate v2 baseline. Relevant focused tests, full tests,
  race tests and the repository's pre-add/release gates pass on the hosts
  required by the approved plan; any unavailable host is named, not inferred
  from a Windows pass.
* The selected zero-value change is tested against constructor defaults for
  all public operations, including empty/nonempty cases, limits, persistence
  and concurrent use; the negative fixture must demonstrate a pre-fix failure
  or an independently planted defect.
* Q2-A adds no logger option and leaves the released signature unchanged.
  Recorded nil-handler and option-ordering behavior must match the code. If a
  later amendment selects a distinct logger option, it must test nil handling,
  existing handler behavior, logger attributes and grouping, and option
  precedence in both orders.
* `git status` and the reviewed outgoing range contain only the expected
  changes. A decision to publish is separate from this confirmation.

## Pros and Cons of the Options

### Q1-A — Keep upstream identifiers; label and reconcile parallel provenance (recommended)

Keep upstream A5/A6 meanings used by the completed plan and code. Clearly
identify the parallel A5–A10 material as branch-specific historical
amendments with unique identifiers, including the misplaced A4 discussion;
annotate any original internal cross-references and explicitly state which
proposals did not survive the merge. Preserve the original reasoning and
owner's historical choices without presenting them as decisions on the
released implementation. Add an explicit later reconciliation amendment
and check all citations, including `workspace/overlay.go`,
[0008-PLAN-command-palette.md](0008-PLAN-command-palette.md),
`docs/glossary.md`, and `docs/README.md`.

* Good, because existing upstream A5/A6 references keep their meaning and
  the parallel evidence stays accessible.
* Bad, because the annotation and cross-reference audit is detailed; merely
  renaming headings would leave false current claims and misplaced prose.
* Cost: primarily
  [0008-MADR-command-palette.md](0008-MADR-command-palette.md) and its
  citations;
  [0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
  and
  [0030-PLAN-go-library-api-practices.md](0030-PLAN-go-library-api-practices.md)
  amendments and index updates are required by the common actions.

### Q1-B — Separate the parallel history into a named supporting record

Retain upstream 0008 amendments in their original order and preserve the
parallel material verbatim in a clearly labeled record paired with 0008,
with a provenance map and links from both 0008 and 0030. Reconcile decisions
in an explicit later amendment; do not present the supporting record as a
new current decision. Correct any source and index references that point to
the wrong history.

* Good, because each history reads independently and the evidence remains
  reviewable.
* Bad, because readers must follow another record and the move must preserve
  all original context and links.
* Cost: a supporting record, 0008 and 0030 record amendments, index and
  reference audit; report numbering and placement must follow repository
  tooling.

### Q1-C — Supersede with one reconciled palette decision

Write a replacement decision that states the current released palette
contract and explicitly supersedes the affected decisions of 0008, retaining
both original histories as historical records with prominent links to the
replacement. Reconcile 0030 against that replacement and update citations.

* Good, because one current record can describe the resulting API without
  mixing branch timelines.
* Bad, because the replacement is larger, must identify precisely which
  decisions it supersedes, and duplicates substantial correct 0008 material.
* Cost: a separate decision and plan, 0008 and 0030 status annotations,
  index and broad citation review.

### Q2-A — Keep `WithLogger(slog.Handler)` and correct D7 (recommended)

Retain the released method. Amend 0008 A10 and 0030 D7 to explain that
palette accepts a handler while `command.SlogAuditor` accepts a logger;
state their real nil and behavior contracts. A caller with a logger can
supply its handler, including the attributes and group context already
bound into that handler. Do not add another public option without a
measured need.

* Good, because existing consumers keep compiling and no redundant public
  API is added solely to make two names look uniform.
* Bad, because callers use two different shapes; passing a handler is not a
  promise to preserve caller-specific logger wrapper behavior beyond that
  handler's behavior.
* Cost: record corrections and focused contract review; no production API
  change. Existing nil-handler behavior must be described from the code,
  including option ordering, not invented.

### Q2-B — Add a distinct `*slog.Logger` option alongside the handler option

Keep `WithLogger(slog.Handler)` unchanged. Add a differently named option
that accepts `*slog.Logger`, defines nil and precedence semantics, and
retains the supplied logger. Update records, examples and documentation;
test both options and their ordering. Verify the new exported name against
repository naming conventions and API checks.

* Good, because callers can pass a configured logger directly while existing
  handler users remain compatible.
* Bad, because two public options configure the same capability forever
  within v2 and order/typed-nil behavior must be specified and maintained.
* Cost: `palette` options and tests, records, public API documentation and
  examples; a compatible additive API change and release review.

### Q2-C — Migrate the primary logger API in a new major version

Retain the v2 handler contract. In a deliberately authorized new major
version, move the module path and update the logger API to `*slog.Logger`,
with a migration guide, consumer updates, compatibility analysis, full
release checks and tag under a separate release decision and plan.

* Good, because the new major can provide a single chosen logger shape
  without breaking published v2 consumers in place.
* Bad, because a major module migration is a broad cost for a mismatch whose
  practical impact is not established; old v2 users still need support.
* Cost: the entire major-version migration, consumers, release records,
  guides and verification, not just `palette/options.go`.

### Q3-A — Re-baseline 0030; assign overlapping documentation to 0027 (recommended)

Amend 0030's facts, decisions and execution record to distinguish historical
from current evidence. Annotate old patches as superseded, preserve executed
history, and create a fully specified current-tree continuation. Map each
remaining finding to a single owner: 0027 for overlapping documentation,
0030 for independently justified API behavior, examples, test seams and
any approved enforcement. Amend 0027 as necessary rather than silently
changing its scope or its chosen no-check decision. Inventory all current
public packages, not the old count of 15.

* Good, because it retains the original decision and its execution trail
  while avoiding competing plans for the same documentation.
* Bad, because 0030 is large and needs careful annotations and refreshed
  proof; adding enforcement changes the relationship with 0027.
* Cost: 0030 MADR and PLAN, 0027 records where scope changes, 0008 records,
  index, and any later code or tests specifically named in the approved plan.

### Q3-B — Pair 0030 with a new current-baseline continuation plan

Mark the unexecuted portions of the old 0030 plan superseded with a
traceable execution and disposition map. Keep its historical evidence,
amend 0030's changed decisions, and write a second 0030 plan with a
specific slug, current file inventory, phases, proofs and acceptance
criteria. Coordinate explicitly with 0027.

* Good, because a fresh executable plan need not carry obsolete patches
  inline and the original record remains readable.
* Bad, because two plans under one decision require an explicit mapping and
  status discipline to prevent double execution.
* Cost: a second 0030 PLAN, amendments to the old plan and decisions, 0027
  coordination and index updates, followed by the selected implementation.

### Q3-C — Consolidate the remaining work under an amended 0027 plan

Re-inventory each open 0030 item, explicitly amend 0027's decisions and
scope to own it, and supersede the unexecuted 0030 plan with a complete
mapping. Preserve already executed results and carry any independently
chosen behavior changes and enforcement into explicit 0027 amendments.

* Good, because maintainers follow a single current implementation plan.
* Bad, because 0027 was scoped to documentation and explicitly rejected a
  new check; adding API behavior, test seam changes or enforcement would
  expand it and require additional decisions.
* Cost: substantial 0027 MADR/PLAN amendments, 0030 status and decision
  annotations, index changes and the selected implementation.

### Q3-Z — Choose the `Frecency` zero-value contract

* **Z1 — Implement constructor-equivalent defaults (recommended).** Under
  its existing mutex, initialize or derive defaults consistently for every
  public operation, including `Record`, `Score`, `WriteTo`, `ReadFrom` and
  trimming. Compare a zero store with `NewFrecency()` under deterministic
  time-sensitive tests and prove a planted defect is detected. This preserves
  D3's user-facing intent and improves zero-value usability, but changes
  behavior and requires concurrency, bounds and persistence review.
* **Z2 — Require `NewFrecency`.** Amend D3 and document the constructor
  requirement and the actual failure contract consistently; add tests that
  prove the documented supported construction and invariants. This preserves
  the released implementation and avoids an implicit initialization path,
  but withdraws the prior ready-to-use decision and leaves a zero value
  unsuitable for direct use. It is a valid explicit API contract, not a
  claim that the zero value became usable.
* **Z3 — Introduce a new explicitly initialized replacement type while
  preserving `Frecency`.** Design an additive type with ready-to-use zero
  value, migration and deprecation policy, and a way for existing options
  and callers to interoperate without changing the old signatures. Specify
  persistence and concurrency equivalence and test both types. This avoids
  changing existing `Frecency` behavior but adds permanent v2 API surface and
  a substantial migration; its feasibility must be established in its plan.

### Q4-A — One-off semantic audit and existing gates

Independently inventory every affected reference and compare it with its
source or historical commit; record the output and exact baseline in the
approved plan. Prove any scratch audit instrument against planted bad
fixtures. Continue the existing record, documentation, API and test gates
without adding a committed gate.

* Good, because it respects 0027's no-new-check choice and avoids permanent
  maintenance.
* Bad, because a future merge can recreate the collision unless another
  review repeats the audit.
* Cost: a thorough one-off audit, scratch fixtures and review evidence.

### Q4-B — Add a focused duplicate-amendment check (recommended)

Extend the record checker, or add a dedicated repository-native check, to
reject duplicate canonical amendment identifiers within a decision record.
Specify how headings, aliases, historical branch labels and non-amendment
headings are distinguished. Integrate it with the existing records check;
add positive and negative fixtures including both a collision and valid
branch-qualified labels. Prove it fails before trusting it. Continue the
semantic audit separately.

* Good, because the exact collision that survived the current checks becomes
  detectable without claiming to validate arbitrary prose.
* Bad, because it adds a maintained rule and conflicts with the no-new-check
  direction unless the owner explicitly changes or scopes that decision; it
  cannot detect incorrect APIs or misplaced prose on its own.
* Cost: `scripts/check_records.py`, its tests, relevant record amendments,
  and possibly CI or docs only if existing wiring does not already run it;
  the approved plan must verify that wiring.

### Q4-C — Re-inventory and build the broader 0030 conformance suite

After measuring current v2 packages, decide and implement the intended
examples, doc contracts, exported comment and mutable-package-state checks,
with fixtures for genuine violations and legitimate exceptions. Add a
separate record-label check if approved. Keep semantic review for factual
statements and coordinate with 0027's chosen policy.

* Good, because it can enforce several durable API conventions across the
  current library, not just the observed collision.
* Bad, because the old scope and counts are stale; static analysis can miss
  aliases or reject legitimate patterns, and it adds ongoing gate costs.
* Cost: `internal/conformance`, fixtures, potential code/doc corrections,
  records, and possibly CI configuration; substantially larger than Q4-B.

### Q5-A — Preserve the merge and add corrective commits (recommended)

Keep the existing outgoing history intact. Make the approved reconciliation
in new, reviewable commits with the required hooks and checks; audit both
the final diff and every outgoing commit for disclosure and misleading
history. Explain the parallel commits and the merge in the handoff.

* Good, because no local or published history is rewritten and both lines
  of development remain attributable.
* Bad, because the remote history will include the parallel feature commits
  even though the merged palette matches upstream. The original commit
  messages cannot be retroactively made to describe the final merge.
* Cost: corrective commits and a full outgoing-history disclosure review.

### Q5-B — Prepare one reconciled commit on a new branch from upstream

After explicit authorization, preserve the existing branch unchanged and
construct a separate branch from the verified upstream commit containing the
reviewed final corrections and surviving useful changes as one commit. Verify
its complete tree and commit-range diff, tests and disclosure before the
owner decides how to integrate it. No force push or branch deletion is
implied.

* Good, because the outgoing history is compact and the discarded parallel
  feature history need not be published through that branch.
* Bad, because one large commit reduces topical review and constructing a
  faithful replacement needs careful comparison and explicit branch and
  commit authorization.
* Cost: a new branch and reconstruction, full verification, and an owner-led
  integration decision. The original branch remains intact.

### Q5-C — Prepare a topical commit series on a new branch from upstream

After explicit authorization, preserve the existing branch unchanged and
reconstruct the selected surviving changes and approved reconciliation as
separate topical commits on a new branch based on verified upstream. Review
and test each phase and the final tree, then let the owner decide how to
integrate it. Do not assume old cherry-picks apply cleanly across the merge.

* Good, because reviewers see independent topics without publishing the
  parallel palette commits as the main feature history.
* Bad, because replaying or reconstructing the work has more opportunities
  for omission and requires equivalence checks and repeated gates.
* Cost: a new branch, multiple authorized commits, per-phase verification
  and final disclosure review; the existing branch stays intact.

## More Information

### Evidence and related records

* [0008-MADR-command-palette.md](0008-MADR-command-palette.md) and
  [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md): upstream
  palette decisions, release evidence and the parallel amendments.
* [0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
  and [0030-PLAN-go-library-api-practices.md](0030-PLAN-go-library-api-practices.md):
  prior measurements, accepted practices, embedded patches and execution
  record. This proposal does not silently supersede them.
* [0027-MADR-keep-docs-accurate-and-current.md](0027-MADR-keep-docs-accurate-and-current.md)
  and [0027-PLAN-keep-docs-accurate-and-current.md](0027-PLAN-keep-docs-accurate-and-current.md):
  documentation ownership and the explicit no-new-check decision.
* [AGENTS.md](../../AGENTS.md): v2 compatibility, record conventions,
  checks, and required approval before mutating implementation work.
* `palette/options.go:112–119`, `palette/recents.go:55–120`,
  `workspace/overlay.go:119–126`, `keymap/vscode.go:28–55`,
  `keymap/vscode_test.go:244–260`, `scripts/go-apicheck.py:9–26`,
  `scripts/check_records.py:10–11,215–223`, and
  `.markdownlint-cli2.jsonc:7–10,93–130`: current source evidence.

### Owner's decisions

The owner selected Q1-A, Q2-A, Q3-A, Q3-Z1, Q4-B and Q5-A on
2026-12-05. The completed implementation plan and explicit execution
approval remain separate. A push or any history operation also needs its
own explicit authorization when it is to be performed.
