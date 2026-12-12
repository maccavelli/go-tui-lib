---
status: in-progress
date: 2026-12-08
associated-madr: "0032-MADR-interactive-prompt-cards-for-line-mode-clis.md"
---
# Implement interactive prompt cards for line-mode CLIs: the `card` package, its glyphs, its typed form and its release

Associated MADR: [0032-MADR-interactive-prompt-cards-for-line-mode-clis.md](0032-MADR-interactive-prompt-cards-for-line-mode-clis.md)

*(2026-12-08: drafted while the MADR is `proposed` with Q1 and Q2 open.
Nothing here runs until the owner rules them, accepts the MADR, approves
this PLAN and says to proceed. Where a step depends on a ruling it names
the recommended option; P0 rewrites it to the option ruled.)*

*(2026-12-08: the owner ruled Q1, Q2 and the review's eleven findings, the
MADR's A1. "Amendment A1", at the end, changes the phases it names; the
steps above are annotated there, not rewritten, and where they differ the
amendment holds. No ruling is outstanding; the MADR stays `proposed` until
the owner accepts it, and nothing runs before the owner approves this PLAN
and says to proceed.)*

*(2026-12-08, record pass 3: a delta review of A1 found two blockers and
nine loose ends, a failure of the record, since a third pass is one. The
owner's ruling, quoted: "Apply, confirm, accept (Recommended)". They are
the MADR's A2, and "Amendment A2", at the end, changes the phases it
names; where it differs from what is above, it holds. The MADR stays
`proposed`.)*

*(2026-12-08: the delta review approved A2, and the owner ruled "Accept
both (Recommended)": the MADR (with gobble-cli's 0086) is `accepted`, and
this PLAN is approved. It is not started, so its status stays `proposed`,
as 0026-PLAN's does while it waits; it turns `in-progress` when P0 runs.
**Nothing is built, and no phase runs, until the owner says "proceed"** (or
"execute the plan", or "do phase N"). P0's step 2 (the MADR `accepted`) and
step 3 (the glossary's reservation of D1's names, with step 6's line
separating "prompt card" from "tool card") were done on the acceptance, by
the glossary's rule that an accepted record's names are reserved; P0
checks them and quotes `python3 -m tools.verify names`, which reported
"names: 12 planned name(s), clean" before the reservation.)*

## Goal

`card` exists as a Charm-free core holding `Card`, `Typed` and `Dots`, with
`glyph.Set.Recommended` (and `Join`, unless 0026 built it), as the MADR's
D1 to D10 describe; `ask` is unchanged; every decided row of the MADR's
state table has its test, seen failing on its plant; and a minor release
of `v2` is tagged by the owner, so that gobble-cli's 0086-PLAN P7 can move
its requirement to it.

Done means every item under Verification holds, CI is green on the pushed
tree and on the tag, and the tag's smoke test passes from the proxy.

## Scope

### Facts re-read at P0 (cited at `3275745`)

Each is re-read at the tree P0 starts on; one that has changed is a
deviation, recorded before any phase runs.

| Fact | Phase |
| :--- | :--- |
| `ask.Asker`'s fields and input path (`ask/asker.go:35-58`, `:122-181`); ctrl+c outside the keymap (`:146`); paste only into a reason (`:132-136`) | P3, P4 |
| `ask`'s `words`, `flow`, `pieces` are unexported (`ask/layout.go:79-201`) and used only in `ask` | P2 |
| `matches`: a key's text with no modifier but shift and the locks (`ask/question.go:41-50`) | P4 |
| `ask.DefaultReasonLimit` is 2048 (`ask/options.go:15`) | P4 |
| `internal/lineinput.Line`: `New`, `Insert`, `Do`, `View` (`internal/lineinput/lineinput.go:73`, `:126`, `:233`, `:364`) | P4 |
| `lineedit.ComposerScope` (`lineedit/keys.go:40`) and `WithHeader` (`lineedit/options.go:62`) | P3, P4 |
| `pick`'s exported IDs, scope and `DefaultRules` (`pick/keys.go:14-64`) | P4 |
| `inline.WithHeight` windows around the cursor's row (`inline/options.go:55-58`) | P4 |
| `glyph.Set` has no `Recommended` and no `Join` (`glyph/glyph.go:43-70`); `Focus`, `Ellipsis`, the states (`:118-126`, `:151-159`) | P1 |
| `cores` (`internal/conformance/charmfree_test.go:18-43`), `sharedNames` (`conformance_test.go:473`), depguard's `charmfree` rule (`.golangci.yml`) | P3 |
| `keymap.ParseSequence` accepts `?`, `shift+tab` and `esc` (`keymap/notation_test.go:116`; `termkey/decode_test.go`) | P4 |
| 0026-PLAN Step 2's `Join` (`0026-PLAN-agent-widgets.md:167-171`) and its release rule (`:99-101`) | P1, P6 |
| `v2.12.1` is the latest tag | P6 |
| 0030's conformance tests as built at the base (`TestStatefulTypesStateTheirContracts`, `TestEveryPackageHasAnExample`, `TestEveryExportedNameIsDocumented`); a test not yet built is named in the execution record, not built here | P3 to P6 |

### In scope

| Phase | Files | What |
| :--- | :--- | :--- |
| P0 | `docs/decisions/0032-*`, `docs/README.md`, `docs/glossary.md` | the rulings, the MADR accepted, the names reserved, the facts re-read |
| P1 | `glyph/` | `Recommended`; `Join` if absent |
| P2 | `internal/textwrap/` (new), `ask/layout.go` | the wrapping moved; `ask` byte for byte |
| P3 | `card/` (new), `internal/conformance/charmfree_test.go`, `.golangci.yml` | content, validation, layout, `View`, `Paint`, the words |
| P4 | `card/` | the engine: keys, fields, events, `Show`, `Update`, `Cancel`, the region |
| P5 | `card/` | `Typed` and `Dots` |
| P6 | `docs/guides/line-mode.md`, `docs/guides/defaults.md`, `docs/architecture.md`, `README.md`, `CHANGELOG.md` if present, `card/example_test.go`, `card/testdata/fuzz/` | the documents, the examples, the fuzz corpus, the release |

### Out of scope

* The MADR's X1 to X6.
* gobble-cli: its P7, its pins and its records (its 0086-PLAN Amendment A).
* Any tag or push. Each is the owner's, asked for in the same turn.

## Prerequisites

* The owner has ruled Q1 and Q2, accepted the MADR, and approved this PLAN.
  A ruling other than a recommendation amends the MADR's decision and this
  PLAN's steps before P1.
* The tree is clean at the base, or what is not this PLAN's is named.

## Rules for every phase

1. **Stay inside the phase's files.** Anything else found is a deviation:
   stop, amend the pair, ask.
2. **Every test is seen failing on its plant** before it is committed, on a
   scratch clone (go-shared's `scripts/plant.py`, at `e4deec5`, the runner
   used since P1; not `python3 -m tools.verify mutate`, which counts a
   compile error as a kill) or a scratch export of the commit before the
   phase; the working tree is never dirtied for it. The failure line is
   quoted in the execution record. (Amended 2026-12-10, A6.)
3. **Goldens** are `tuitest.Golden` over `tuitest.Matrix{Widths: []int{24,
   60, 100}}`, written with `-tuitest.update` and read in full before they
   are committed; each test also checks every row with `tuitest.Fits`.
4. **Line forms** are tested on `inlinetest.Screen`, raw and `Cooked`, each
   drawing split at `?2026l` checked frame by frame.
5. **Heavy runs queue.** Before `go test ./...` over the module, any `-race`
   run, fuzzing (`scripts/go-fuzz.py`), `make test`, `make lint`,
   `make pre-add-check` without `FILES`, `make release-check` and
   `python3 -m tools.verify gates`, run `pick-host` (the
   `available-dev-hosts` skill), then the run on that host through
   `run-on-host`, or on the session host through `run-heavy -- <command>`;
   one heavy run per host at a time. `go test ./card/`, `./ask/`, `./glyph/`
   or `./internal/textwrap/` alone may run on the session host. The Windows
   runs go to the Windows host through `run-on-host`.
6. **Names.** A type name outside the MADR's D1 list is checked with
   `python3 -m tools.verify names` before it is written; a clash is a
   deviation.
7. **Defaults.** Each default a phase adds is listed in
   `docs/guides/defaults.md` with its control in the same phase, and
   `TestDefaultsInventory` resolves it.
8. **Documents with the code** (0027-MADR D1, D5): a doc comment on every
   exported name added, in the phase that adds it.
9. **Exit criterion of every phase:** no blocker from `code-reviewer`; every
   row the phase owns has its test, green; every plant caught. A third
   build pass on one phase is a deviation: stop and ask.
10. **Pre-add and commit.** `make pre-add-check FILES="…"` over the phase's
    Go files, and `make markdownlint check-records docs-check
    disclosure-check` over its documents; then `git commit --no-edit` at the
    phase's end, once the owner has said to.

## Implementation Steps

### P0. Records and the re-read

1. Re-read every fact in "Facts re-read at P0" at the base; quote each
   changed one as a deviation.
2. Record the owner's rulings on Q1 and Q2 as dated notes under each in the
   MADR; turn their rows (L9, K17, Q1, Q2) into decided rows with tests and
   plants; under Q1's option 1, `WithDetailRows` and `DefaultDetailRows`
   join D4 and D9; under Q2's option 1, `WithArmDelay` joins D5. Set the
   MADR `accepted`; this PLAN `in-progress`; their index rows.
3. `docs/glossary.md`, "Reserved by accepted records": `card`'s `Card`,
   `CardEvent`, `CardEventKind`, `Content`, `Offer`, `Grid`, `GridRow`,
   `Field`, `Selection`, `Paint` and `Typed`, with the MADR's D1. Run
   `python3 -m tools.verify names` over them; quote its line.
4. Records only. Exit: `make check-records` and `make markdownlint` clean.

### P1. The glyphs

* `glyph.Set` gains `Recommended` (`★`; ASCII `*`). If `Join` is absent, it
  gains `Join` (`·`; ASCII `-`) as 0026-PLAN Step 2 names it, and the
  execution record says so for 0026-PLAN's re-read. The legacy tier gives
  the ASCII form.

| Row | Test | Plant |
| :--- | :--- | :--- |
| A4 | `glyph`'s table test extended: each new glyph one cell by `ansi.StringWidth` in each tier; every `ASCII()` form ASCII; `Set` comparable | PA4: `Recommended` as `★` in `ASCII()` |

* `make apicheck`: 0 incompatible changes (fields added).

### P2. The shared wrapping

* `ask`'s `words`, `flow`, `pieces` and `token` move to
  `internal/textwrap`, with its stability line `// Stability: internal.`;
  `ask/layout.go` calls them. No other change to `ask`.

| Row | Test | Plant |
| :--- | :--- | :--- |
| E5 | `ask`'s goldens, `FuzzLayout` over its corpus, and `go test ./ask/...`, unchanged; `internal/textwrap`'s own table test of the wrap rules | PE5: the moved `flow` drops the hang on a continuation row |

* `internal/textwrap` joins `cores`.

### P3. Content, layout and look

* `card/doc.go` (package comment, stability line), `content.go`
  (`Content`, `Offer`, `Grid`, `GridRow`, `Field` by `internal/enum`,
  `ErrContent`, validation), `layout.go` (the parts of D4 as a function of
  the content, the state, the width, the method, the glyphs and the
  `Paint`), `messages.go` (`Messages()` and the IDs), `options.go` (the
  options that bear on the layout: `WithMethod`, `WithGlyphs`, `WithPaint`,
  `WithRules`, `WithCatalog`, `WithHeader`, `WithSubjectRows`,
  `WithoutFrame`, `WithoutEcho`; the constants `MinFrameWidth`,
  `DefaultSubjectRows`). `card` joins `cores` and depguard's `charmfree`.

| Row | Test | Plant |
| :--- | :--- | :--- |
| V1 | `TestCardLayout/decision` | PV1 |
| V2, V3, V4, V5, V6, V7, V11 | `TestNewCard/no_choices`, `…/two_layouts`, `…/duplicate_id`, `…/empty_offer`, `…/two_recommended`, `…/unknown_default`, `…/grid_shape` | PV2, PV3, PV4, PV5, PV6, PV7, PV11 |
| V10 | `TestCardLayout/grid_missing` | PV10 |
| V12 | `TestCardLayout/long` | PV12 |
| V13 | `TestCardLayout/subject_bound` | PV13 |
| V14, V15 | `TestCardClean`, `TestCardClean/sgr` | PV14, PV15 |
| V16, V17 | `TestCardLayout/position`, `…/no_title` | PV16, PV17 |
| L1, L2, L3 | `TestCardLayout/decision`, `…/permission_grid`, `…/permission_list` | PL1, PL2, PL3 |
| L5, L6, L8 | `TestCardLayout/frameless_narrow`, `…/zero_width`, `…/frameless` | PL5, PL6, PL8 |
| L10 | `TestCardLayout/header` | PL10 |
| A1, A2, A3 | the no-colour and colour goldens; `TestCardLayout/no_sgr`, `…/ascii_only` | PA1, PA2, PA3 |
| A5 | `TestCardLayout/wide` | PA5 |
| A8 | `TestCardCatalog` | PA8 |
| E2 | `TestCoresAreCharmFree`, `TestNoPackageOwnsTheTerminal` | PE2 |

### P4. The engine

* `card/card.go` (`Card`, `NewCard`, `Resize`, `Show`, `Update`,
  `HandleInput`, `Timeout`, `HandleTimeout`, `Cancel`, `NextEvent`,
  `View`), `event.go` (`CardEvent`, `CardEventKind` by `internal/enum`,
  `Selection`), `keys.go` (the command IDs, `CardScope`, `FieldScope`,
  `DefaultRules`), `field.go` (the field on `internal/lineinput`), and the
  options `WithRegion`, `WithKeymap`, `WithTextLimit`, `WithoutDigits`,
  `DefaultTextLimit`; Q2's ruling here.

| Row | Test | Plant |
| :--- | :--- | :--- |
| V8, V9 | `TestCardKeys/default_highlight`, `…/more_than_nine` | PV8, PV9 |
| V10 | `TestCardKeys/missing_cell_digit` | PV10 |
| K1 to K9 | `TestCardKeys/list_moves`, `…/grid_moves`, `…/digits`, `…/enter`, `…/tab_events`, `…/tab_single`, `…/details`, `…/escape`, `…/ctrl_c`, `…/ctrl_c_in_field` | PK1 to PK9 |
| K10 | `TestCardEngine/host_cancel` | PK10 |
| K11 to K14 | `TestCardKeys/ignored`, `…/keymap`, `…/without_digits`, `…/sequence_wait` | PK11 to PK14 |
| K15, K16 | `TestCardEngine/no_timeout`, `…/input_before_resize` | PK15, PK16 |
| K17 | as Q2 is ruled (option 1: `TestCardKeys/arm_delay`) | as ruled |
| F1 to F9, F11 | `TestCardField/other_open`, `…/reason_open`, `…/other_submit`, `…/other_empty`, `…/reason_skip`, `…/back`, `…/digits_are_text`, `…/edit`, `…/tab_keeps_text`, `…/paste`, `…/limit` | PF1 to PF9, PF11 |
| F10 | `TestCardKeys/paste_never_picks` | PF10 |
| L4 | `TestCardResize/stack_unstack` | PL4 |
| L7 | `TestCardScreen/reflow` | PL7 |
| L9 | as Q1 is ruled (option 1: `TestCardLayout/details_bound`) | as ruled |
| L11, L12, L13 | `TestCardEngine/show_switch`, `…/update`, `…/echo` | PL11, PL12, PL13 |
| L14 | `TestCardBytes/move` | PL14 |
| L15 | `TestCardScreen/height` | PL15 |
| A6 | `TestCardKeys/windows_bytes`; `go test ./card/ ./glyph/ ./ask/` on the Windows host through `run-on-host`, its last line quoted | PA6 |
| E1 | the conformance enum test; `TestCardEngine/events` | PE1 |
| E3 | the 0030 conformance tests as built | PE3 |

### P5. The typed form and the dots

* `card/typed.go` (`Typed`, `NewTyped`, `Start`, `HandleLine`, `Cancel`,
  `NextEvent`), `dots.go` (`Dots`).

| Row | Test | Plant |
| :--- | :--- | :--- |
| T1 to T8 | `TestTyped/list`, `…/number`, `…/field_line`, `…/invalid`, `…/empty_never_default`, `…/details`, `…/field_empty`, `…/eof`, `…/more_than_nine`, `…/long_line` | PT1 to PT8 |
| A7 | held by `TestCardLayout/frameless` and `TestTyped/list` | PL8, PT1 |
| B1 | `TestDots` | PB1 |

### P6. Documents, examples, fuzzing and the release

1. `card/example_test.go`: `ExampleCard` (a permission card on a buffer:
   ~~`Resize`~~ `Show(width, now)` (A2), a key, the events drained, the `Selection` printed) and
   `ExampleTyped`, each with `// Output:`.
2. `FuzzCard` and `FuzzTyped`, run through `scripts/go-fuzz.py` on the host
   `pick-host` names (heavy); their seed corpus under `card/testdata/fuzz/`.
3. `docs/guides/line-mode.md`, "Show prompt cards": the host loop with one
   region and several cards, the keys, the fields, `Typed` for no terminal
   and for a screen reader, bracketed paste as the host's (X4), and the
   type-ahead advice of Q2's ruling; its Go blocks as `// guide:` regions of
   the examples. `docs/guides/defaults.md`, a `## card` section: method,
   glyphs, region, keys and scopes, digits, frame, echo, text limit, subject
   rows, details rows (Q1), arm delay (Q2), catalogue, rules (a floor),
   paint, header, what cancels, what Esc does. `docs/architecture.md` and
   `README.md` gain `card`. `CHANGELOG.md`'s `Unreleased` gains a line, if
   0027-PLAN has started the file; otherwise the release notes carry it.
4. `make release-check` on the host `pick-host` names (heavy), with
   `make apicheck` at 0 incompatible changes against the latest tag.
5. The owner tags the next free minor; the smoke test fetches it through
   the proxy in a scratch module that imports `card`.

| Row | Test | Plant |
| :--- | :--- | :--- |
| E4 | `FuzzCard`, `FuzzTyped` | PE4 |
| G1 | `TestDefaultsInventory` | PG1 |
| G2 | `make examples` (the excerpt check) | PG2 |
| G3 | `make apicheck`: 0 incompatible | the gate's own |
| E3 | `TestEveryPackageHasAnExample`, if built at the base | PE3 |

## Verification

* Every decided row of the MADR's state table maps to the test the phase
  tables name, one to one; the rows with no test are O1, O2, R1, G4 and
  X1 to X6 (scope), O3 and G3 (the release gate), R2 (the names check) and
  A7 (held by two other rows' tests).
* Each plant's failure line quoted in the execution record, by phase and
  pass.
* `go test ./card/ ./ask/ ./glyph/ ./internal/textwrap/` green on macOS,
  Linux and Windows; `TestCoresAreCharmFree` with `card` and
  `internal/textwrap` listed, on all three.
* `ask`'s goldens unchanged (`git diff --stat` over `ask/testdata` empty).
* `make apicheck`: 0 incompatible changes.
* `code-reviewer` within two passes per phase.
* The identifier scan of the diff (`python3 -m tools.verify scan`) and the
  pre-push disclosure guard over the outgoing commits before the owner is
  asked to push.

## Rollout and Rollback

* **Rollout:** one minor release; gobble-cli's 0086-PLAN P7 moves its
  requirement after it. A program that does not import `card` sees only two
  new `glyph.Set` fields.
* **Rollback before the tag:** revert the phase's commits; nothing outside
  this PLAN depends on them.
* **After the tag:** nothing is removed or retyped within `v2` (AGENTS.md,
  API rule 1). A wrong API is fixed by an addition and a `// Deprecated:`
  mark, under a later record; this is why `code-reviewer` reads the API
  before P6's tag.

## Amendment A1, 2026-12-08: the MADR's A1

The MADR's A1 records the owner's rulings of 2026-12-08 on Q1, Q2 and the
independent review's eleven findings (A1.1 to A1.11), amends 19 rows,
decides K17, L9, Q1 and Q2, and adds 21 rows: 120 rows, 114 decided, 6 out
of scope, 0 open. The phases change as follows.

### P0, amended

* **Files added:** `docs/decisions/0026-PLAN-agent-widgets.md`, records
  only.
* Step 2 no longer waits on Q1 and Q2: their rulings are the MADR's A1.10
  and A1.11. It checks that A1's rows are in the MADR's table and sets the
  MADR `accepted` once the owner accepts it.
* **Step 5, added (A1.8):** a dated note in 0026-PLAN, under its front
  matter, correcting its stale tag names: its lines 99 and 107 name
  `v2.12.0` as the latest tag and the base of Steps 2 to 9, and `v2.12.1`
  is tagged; its own rule then names the base and the release at its
  approval. Nothing else in 0026 changes.
* **Step 6, added:** the glossary's line separating "prompt card" from
  0026's "tool card", with step 3's reservation.
* **Facts added to the re-read:** `ask/asker.go:111-117`, `:170`, `:248`,
  `:330-333` (A1.1, A1.9); `safetext/rules.go:26-27`, `:62-75` (A1.3,
  A1.5); `keymap/normalize.go:35` (K7); 0026-PLAN lines 95-101 and 107
  (A1.8).

### P1, amended

`glyph.Set` also gains `Footnote` (`†`; ASCII ~~`^`~~ `+`, A2). Row A4 as amended,
plant PA4.

### P3, amended

* **Files:** `content.go` gains `Content.Diff`, the raw-ID rule and the
  empty-`ID` missing cell; `layout.go` the per-field cleaning, the notes
  under the grid, the filled glyph fields, the hint's numbers and the
  details' bound; `options.go` gains `WithDetailRows` and
  `DefaultDetailRows`.

| Row | Test | Plant |
| :--- | :--- | :--- |
| V4, V5, V10, V14, V15 (amended) | as the MADR's A1 names | PV4, PV5, PV10, PV14, PV15 |
| V18, V19 | `TestCardClean/body_payload`, `…/details_rules` | PV18, PV19 |
| C1, C2, C3 | `TestCardLayout/cell_note`, `…/cell_recommended`, `…/notes_stack` | PC1, PC2, PC3 |
| A9 | `TestCardLayout/empty_glyphs` | PA9 |
| A1, A7 (amended) | the no-colour goldens with a partial `glyph.Set`; `TestCardLayout/frameless` | PA1, PA7 |
| K20 | `TestCardLayout/hint_numbers` | PK20 |
| L9 | `TestCardLayout/details_bound` | PL9 |
| I2 | `TestCardLayout/empty_id_missing` | PI2 |

### P4, amended

* **Files:** `card.go` gains ~~`Show(width)`~~ `Show(width, now)` (A2), `Hide`, `Finish` and
  `CancelWith`, and the shown state of A1.1; `options.go` gains
  `WithArmDelay`.

| Row | Test | Plant |
| :--- | :--- | :--- |
| K3 (amended) | `TestCardKeys/digit_is_enter`, in place of `…/digits` | PK3 |
| K7 (amended) | `TestCardKeys/details`, `…/details_kitty` | PK7, PK7b |
| K10, L11, L12 (amended) | as the MADR's A1 names | PK10, PL11, PL12 |
| K17 | `TestCardKeys/arm_delay` | PK17 |
| K18, K19 | `TestCardKeys/stacked_left_right`, `…/up_from_extra` | PK18, PK19 |
| L4 (amended) | `TestCardResize/stack_unstack`, with the details shown | PL4, PL4b |
| L14 (amended) | `TestCardBytes/move`, `…/typing` | PL14, PL14b |
| H1, H2 | `TestCardEngine/hidden_is_silent`, `…/show_width` | PH1, PH2 |
| N1 to N5 | `TestCardEngine/finish_shown`, `…/finish_unknown_id`, `…/cancel_with_echo`, `…/approve_all_siblings`, `…/settled_by_rule` | PN1 to PN5 |
| I1 | `TestCardEngine/raw_ids` | PI1 |

### P5, amended

| Row | Test | Plant |
| :--- | :--- | :--- |
| T1 (amended) | `TestTyped/list`, goldens also at 24 cells | PT1 |
| T9, T10, T11 | `TestTyped/navigation_words`, `…/trim_and_zeros`, `…/field_cleaned` | PT9, PT10, PT11 |
| A7 (amended) | `TestTyped/screen_reader` | PA7 |

### P6, amended

* **Step 4a, added (A1.8), before step 5's tag:** list the packages and
  exported names `v2.12.1..HEAD` adds (`go list ./...` at both, and
  `make apicheck`'s report); any `diffview`, `agentui` or
  `agentui/agentuitea` package, or a `glyph.Set` field of 0026's other
  than `Join`, stops the phase and is put to the owner. The report is
  quoted in the execution record.
* `docs/guides/defaults.md`'s `## card` section also lists
  `WithDetailRows` (12) and `WithArmDelay` (0), and the cleaning floors of
  A1.3; the guide's section also covers `Show`, `Hide`, `Finish` and
  `CancelWith`, and the advice to print a long details block above the
  region.

| Row | Test | Plant |
| :--- | :--- | :--- |
| E4 (amended) | `FuzzCard`, `FuzzTyped` | PE4 |
| O3 (amended) | `make apicheck` on the scratch copy | PO3 |
| G3 (amended) | `make apicheck`; step 4a's check | PG3 |

### Verification, amended

The rows with no test are now O1, O2, R1, G4 and X1 to X6 (scope) and R2
(the names check). O3, G3 and A7 have tests and plants of their own.

## Amendment A2, 2026-12-08: the MADR's A2 (record pass 3)

The owner's ruling: "Apply, confirm, accept (Recommended)". The MADR's A2
amends H1, H2, K16, K17, L11, A4, A9, K20 and T9, and adds W1, V20, N6, N7,
H3, T12 and U1: 127 rows, 121 decided, 6 out of scope, 0 open.

### P0, amended

The re-read gains `inline/region.go:210`, `internal/sanitize/sanitize.go:134`,
`glyph/glyph.go:161` and gobble-cli `internal/cli/permission.go:87`.

### P1, amended

| Row | Test | Plant |
| :--- | :--- | :--- |
| A4 (A2) | `glyph`'s table test: ASCII `Footnote` `+`; `Footnote`, `Control` and `Recommended` differ in each tier | PA4b |

### P3, amended

* `content.go`: `Subject`'s doc says the text approved goes in `Body`.
  `layout.go`: a `Diff` details line's tabs expanded to stops of 8 after
  cleaning; an empty glyph field filled from the matching tier.

| Row | Test | Plant |
| :--- | :--- | :--- |
| V20 | `TestCardClean/diff_tabs` | PV20 |
| U1 | `TestCardClean/approval_text_in_body` | PU1 |
| A9 (A2) | `TestCardLayout/empty_glyphs`, with `glyph.ASCII()`'s `Focus` emptied | PA9b |
| K20 (A2) | `TestCardLayout/hint_numbers` | PK20 |

### P4, amended

* `card.go`: `Show(width int, now time.Time)`; a hidden card's `Timeout`
  and `HandleTimeout`; input before the first `Show` ignored; `Finish`'s
  two refusals.

| Row | Test | Plant |
| :--- | :--- | :--- |
| W1 | `TestCardEngine/show_now` | PW1 |
| H1 (A2) | `TestCardEngine/hidden_is_silent` | PH1, PH1b |
| H2, L11 (A2) | `TestCardEngine/show_width`, `…/show_switch` | PH2, PL11 |
| H3 | `TestCardEngine/hide_leaves_rows` | PH3 |
| K16 (A2) | `TestCardEngine/input_before_show`, in place of `…/input_before_resize` | PK16b |
| K17 (A2) | `TestCardKeys/arm_delay`, counted from `Show`'s `now` | PK17 |
| N6, N7 | `TestCardEngine/finish_required_empty`, `…/finish_text_without_field` | PN6, PN7 |

### P5, amended

| Row | Test | Plant |
| :--- | :--- | :--- |
| T9 (A2) | `TestTyped/navigation_words` | PT9 |
| T12 | `TestTyped/words_in_field_are_text` | PT12 |

### P6, amended

* `ExampleCard` calls `Show(width, now)`.
* The guide's "Show prompt cards" also says: `Hide` leaves the card's rows
  on the screen, and the host clears them with the region's `Clear` or
  replaces them with another card's `Show` (H3); the text being approved
  goes in `Body`, and `Subject` is a short label (U1).

## Amendment A3, 2026-12-08: the MADR's A3 (the P3 review)

The owner's rulings on the code review of P3's first pass, quoted, each the
recommendation: R1 "Approve as a dated deviation (Recommended)"; R2 "Source
lines left out (Recommended)"; R3 "Show them visibly in diffs
(Recommended)"; R4 "Reset per row + safe schemes (Recommended)". The MADR's
A3 decides them as rows S1 to S9 (136 rows, 0 open). They change P3 as
follows; P4 and later are unchanged except where named.

### P3, amended

* **Files added to P3 (R1, a dated deviation):** `docs/architecture.md`,
  `docs/guides/defaults.md` and `internal/conformance/enums_test.go`, with
  the reasons the execution record gives. `internal/textwrap/textwrap.go`
  (and its test) change too: `Pieces` treats an escape sequence as one unit
  of no width (S6); `ask`'s goldens and tests stay byte-identical.
* **Behaviour:** the details' count line counts source lines (S2); a diff's
  details are cleaned by `Strict` with `Escape` (S3); a row with kept SGR or
  an open link ends it, and kept links default to `http`, `https` and
  `mailto` (S4, S5); kept sequences are not split (S6); a blank label is
  empty (S7); the floor is tested (S8); text being approved is broken by
  cluster with no space dropped (S9).

| Row | Test | Plant |
| :--- | :--- | :--- |
| S2 | `TestCardLayout/details_count` | PS2 |
| S3 | `TestCardClean/diff_visible`, `…/details_rules` | PS3, PS3b |
| S4, S5 | `TestCardClean/sgr_reset`, `…/link_schemes` | PS4, PS4b, PS5 |
| S6 | `TestCardLayout/sgr_wrap`; `TestPieces/sgr_whole`, `…/osc8_whole` | PS6a, PS6b, PS6c |
| S7 | `TestNewCard/empty_offer_blank_label` | PS7 |
| S8 | `TestCardClean/floor` | PS8 |
| S9 | `TestCardClean/approval_spaces` | PS9 |
| S4 (amended), S10 | `TestCardClean/rows_closed`, `…/break_space`; `glyph`'s `TestCardGlyphs` | PS4c, PS4d, PS10a, PS10b, PS10c |
| S11 | `TestCardClean/break_glyph_edge` | PS11a, PS11b |
| S11 (amended) | `TestCardClean/break_glyph_escaped` | PS11c |
| S12 | `TestCardField/no_colour` | PF12, PF12b, PF12c |
| S13 | `TestCardEngine/show_after_other_width`, `TestCardScreen/reflow_while_hidden` | PW2 |

### P4, a note

The open field's text (`state.text`, drawn by `fieldRow`) is drawn as it is:
P4's field cleans what it inserts (typed text and a paste) before the layout
draws it, as D7 and A1.3 say.

## Amendment A4, 2026-12-10: the MADR's A4 (the P5 review)

The owner's rulings on the code review of P5's first pass, quoted by option
label: "Approve as dated deviation (Recommended)"; "A separate Ask method";
"An option for no echo (Recommended)"; "Ratify the narrowing
(Recommended)"; "Also test on the Screen". The MADR's A4 decides them as
rows T13 to T17 and amends T1, T2, T9 and A8 (145 rows, 0 open). They change
P5 as follows; the other phases are unchanged.

### P5, a dated deviation (2026-12-10)

Files outside P5's list, approved: `card/messages.go` (six catalogue IDs and
their English defaults: D8 and A1.7 put these words in the catalogue and no
existing ID fits), `card/card_test.go` (the `TestCardCatalog` table, which
fails the test unless it holds every word; and, with this amendment, a
`Typed` driven through it), and comment edits in `card/doc.go` and
`card/content.go`. The review's fixes add two more comment edits,
`card/options.go` (what `Option` configures) and `card/event.go` (what
`CardSkip` says), and `card/options.go` also takes the new option's
definition. P5's list is these six files and its own.

### P5, amended

* **Names added to D1's list:** the method `Typed.Ask(width int)` and the
  option `WithInputNotEchoed()` (A4.2, A4.3), both checked with
  `python3 -m tools.verify names`.
* **Files:** `card/typed.go`, `card/dots.go`, `card/typed_test.go`, and the
  six above.
* **Behaviour:** `Ask` re-asks a live `Typed` (T13); with
  `WithInputNotEchoed` a line read is answered by `\n` first (T14); every
  written line fits the width (T16); next and prev only where
  `Content.Count > 1` (T9).

| Row | Test | Plant |
| :--- | :--- | :--- |
| T1 (amended) | `TestTyped/stacked_grid` | PT1e, PT1f |
| T2 (amended) | `TestTyped/number` | PT2d |
| T9 (amended) | `TestTyped/navigation_words` | PT9c, PT9e |
| A8 (amended) | `TestCardCatalog` | PA8a, PA8b, PA8c, PA8d, PA8e |
| T13 | `TestTyped/ask` | PT13, PT13b, PT13c |
| T14 | `TestTyped/no_echo` | PT14, PT14b |
| T15 | `TestTyped/screen` | PT15 |
| T16 | `TestTyped/fits` | PT16, PT16b, PT16c |
| T17 | `TestTyped/start_after_cancel` | PT17 |

* **Rule 4, as ruled:** `TestTyped/screen` writes `Typed`'s output to an
  `inlinetest.Screen`, `Cooked` as written and raw with `\r\n` line ends.
  P6's guide says a `Typed`'s host writes the bytes where a terminal's
  output processing ends the line, or its own `\r\n`.

## Amendment A5, 2026-12-10: the MADR's A5 (P5, third pass)

The owner's rulings on the two questions the MADR's A4 left open, quoted by
option label: "Send it, as the Card does (Recommended)" and "Leave the empty
word out (Recommended)". The MADR's A5 decides them as rows T18 and T19 and
amends T4 and T9 (147 rows, 0 open). They change P5 as follows; the other
phases are unchanged.

### P5 pass 3: a deviation, approved by the owner's rulings (2026-12-10)

Rule 9 makes a third build pass on one phase a deviation. The owner approved
it through the two rulings above, and it builds exactly those two and nothing
else. The files are P5's own and the six A4 approved; no further file is
touched.

### P5, A5 amended

* **Names added:** none (no exported name changes; `CardDetails` is D6's).
* **Files:** `card/typed.go`, `card/typed_test.go`, and, as comments only,
  `card/event.go`, `card/doc.go` and `card/messages.go`; `docs/guides/defaults.md`
  with the code.
* **Behaviour:** `Typed` sends `CardDetails{Shown: true}` before the write of
  the details when `?` is answered with them, and none when the card has none
  or a field is open (T18); a word the catalogue maps to the empty string is
  left out of the prompt and does not act (T19).

| Row | Test | Plant |
| :--- | :--- | :--- |
| T4 (amended) | `TestTyped/details`, `TestTyped/details_event` | PT4, PT18, PT18b, PT18c, PT18d |
| T9 (amended) | `TestTyped/navigation_words`, `TestTyped/empty_word` | PT9c, PT9e, PT19, PT19b |
| T18 | `TestTyped/details_event` | PT18, PT18b, PT18c, PT18d |
| T19 | `TestTyped/empty_word` | PT19, PT19b |

## Amendment A6, 2026-12-10: the MADR's A6 (P5, fourth pass)

The owner's rulings on the delta review of P5's passes 2 and 3, quoted by
option label: "Line break if a prompt is open (Recommended)" ("Typed
remembers that its last write left a prompt open (cleared when a line is
read) and writes '\n' first when Ask or a redraw follows.") and "Pass 4, then
confirm (Recommended)" ("A fresh builder fixes the Ask case and all three
Minors (spaces count as empty, within your ruling), names go-shared's
plant.py in PLAN rule 2 (the runner used since P1), then a short delta
confirmation."). The MADR's A6 decides them: T13, T15, T16 and T19 are
amended, no row is added (147 rows, 0 open). They change P5 as follows; the
other phases are unchanged.

### P5 pass 4: past the pass budget, a failure of the record, approved by the owner

Rule 9 makes a third build pass on one phase a deviation; this is the fourth,
and the budget is spent: a failure of this record, which the owner has been
told. The owner approved the pass through "Pass 4, then confirm
(Recommended)", quoted above. It builds exactly the MADR's A6 and nothing
else. The files are P5's own and the six A4 approved; no further file is
touched.

### Rule 2, amended: the plant runner

Rule 2's "(`python3 -m tools.verify mutate`)" is replaced by go-shared's
`scripts/plant.py` (at `e4deec5`), the runner used since P1 (the execution
record's P1, P2 and later entries quote its output). `tools.verify mutate`
is a different and looser runner: it counts any non-zero `go test` exit,
a compile error included, as a kill, and imports nothing from go-shared;
`plant.py` clones the tree shared into a scratch directory, requires a green
baseline, and calls a plant caught only when one of the row's own tests fails
and every failure is the row's or its own tests'. A plant is run by
`plant.py` on a scratch clone, the working tree never dirtied, and the first
failure line is quoted. Where a plant's own-test list is widened to the tests
its mutant also breaks, the execution record says so.

### P5, A6 amended

* **Names added:** none (no exported name changes).
* **Files:** `card/typed.go`, `card/typed_test.go`, and, as comments only,
  `card/options.go`; `docs/guides/defaults.md` with the code. No golden
  changes.
* **Behaviour:** `Typed` writes `\n` first when `Ask` follows a write that
  left a prompt open and no line has been read since (T13); the screen test
  draws it (T15); a catalogue word of only spaces counts as empty (T19); the
  space a prompt ends in is written only where the last row has a cell left
  (T16).

| Row | Test | Plant |
| :--- | :--- | :--- |
| T13 (amended) | `TestTyped/ask` | PT13, PT13b, PT13c, PT13d, PT13e |
| T15 (amended) | `TestTyped/screen` | PT15, PT15b |
| T16 (amended) | `TestTyped/fits` | PT16, PT16b, PT16c, PT16d |
| T19 (amended) | `TestTyped/empty_word` | PT19, PT19b, PT19c |

## Follow-ups

Found by the confirmation of A2 (2026-12-08); none is a row, and none is in
this PLAN's scope unless the owner pulls it in.

* **The legacy tier's fill:** A2.5 fills an empty glyph field from
  `glyph.ASCII()` or `glyph.Unicode()`; once theme v2 fills `TierLegacy`'s
  own set, an empty field of a legacy set should come from that tier.
* **A9 has no mixed-set test:** a set with some Unicode and some ASCII
  fields, and an empty one, is filled from `glyph.Unicode()` by A2.5's rule,
  and no test pins that case.
* **ASCII `Footnote` `+` equals ASCII `Done` and the ASCII frame's
  corners** (`glyph/glyph.go:142`, `:158`); A2.8 holds it apart only from
  `Control` and `Recommended`.

## Execution record

### 2026-12-08, P0 (records and the re-read), pass 1

* **Base:** `e67ce57` (the accepted 0032 records); `3275745` is the tree
  the facts were cited at. `git diff --stat 3275745 HEAD` outside `docs/`
  is empty, so no cited line has moved. Spot-checked at HEAD:
  `ask/asker.go:35-58` (`Asker`), `:111-117` (`Resize`), `:132-136`
  (paste only into a reason), `:146` (ctrl+c); `inline/region.go:210`
  (`Resize(width, now)`); `glyph/glyph.go:161` (`Control` `^`); no
  `Recommended`, `Join` or `Footnote` in `glyph.Set`; `card` and
  `internal/textwrap` absent from `cores`; `v2.12.1` the latest tag
  (`git tag`); 0026-PLAN still names `v2.12.0` (corrected by the note
  below). `internal/sanitize/sanitize.go:134` is now `HasControl`, the
  neighbour of the flattening the MADR's A2.2 cites; no decision changes.
  gobble-cli `internal/cli/permission.go:87` still builds the title from
  the command's `FullTitle`. No deviation.
* **Step 2 (rulings, MADR accepted):** done at acceptance, before this
  build: Q1 and Q2 ruled in the MADR's A1.10 and A1.11, A1's and A2's
  rows are in the state table, the MADR is `accepted`. Skipped here. This
  PLAN's status is now `in-progress`, with its index row.
* **Step 3 and step 6 (glossary):** done at acceptance: the `card` row of
  "Reserved by accepted records" and the line separating "prompt card" from
  "tool card". Skipped here. `python3 -m tools.verify names` over the
  twelve D1 names (a scratch JSON file of `card` and the names): "names:
  12 planned name(s), clean".
* **Step 5 (0026-PLAN tag note):** done: a dated note under 0026-PLAN's
  front matter. No other line of 0026 changed.
* Gates: `make check-records markdownlint docs-check disclosure-check`,
  exit 0 (71 records, 0 errors).

### 2026-12-08, P1 (the glyphs), pass 1

* **Re-ground:** HEAD `8b33ef3`; `glyph/glyph.go` as cited at P0 (no
  `Recommended`, `Join` or `Footnote`; `Control` is `␛` and `^`). No drift.
* **Built:** `glyph.Set` gains `Recommended` (`★`; `*`), `Footnote` (`†`;
  `+`, A2.8) and `Join` (`·`; `-`). `Join` was absent, so it is built here
  under 0026-PLAN Step 2's name and forms; **0026-PLAN's Step 2 must skip
  `Join` when it re-reads `glyph.Set`.** The legacy tier gives the ASCII
  forms (`TierLegacy.Set()` is `ASCII()`). A doc comment on each field.
* **Row A4 (A1, A2):** `TestCardGlyphs` (the three forms in each set, one
  cell, each differs from its ASCII twin, `Footnote`, `Control` and
  `Recommended` three marks in each of the three tiers, `Set` usable as a
  map key); `TestEveryGlyphIsOneCell` and `TestTierWidths` walk 81 glyphs,
  up from 78; `TestASCIISetIsASCII` covers the new ASCII forms.
* **Red:** `go test ./glyph/` before the code: exit 1, `glyph/glyph_test.go:259:24:
  set.Recommended undefined (type Set has no field or method Recommended)`
  (also `Footnote`, `Join`).
* **Plants** (go-shared `scripts/plant.py` at `e4deec5`, through
  `run-heavy`; "plants: 2 run, 2 caught, 0 not caught"):
  * PA4 (`Recommended` as `★` in `ASCII()`): CAUGHT `glyph_test.go:138:
    ASCII.Recommended = "★" holds U+2605, which is not printable ASCII`
    (`TestASCIISetIsASCII`, which row A4 owns for this field).
  * PA4b (`Footnote`'s ASCII form `^`): CAUGHT `glyph_test.go:261: ASCII:
    Recommended, Footnote, Join = ["*" "^" "-"], want ["*" "+" "-"]`
    (`TestCardGlyphs`).
* **One fix inside the pass:** staticcheck SA4000 on a self-comparison
  written to pin comparability; replaced by a map-key use.
* **Docs:** the doc comments, and the `glyph` row of `docs/architecture.md`,
  which lists every `Set` field and now names `Recommended`, `Footnote` and
  `Join` (added after code review, which found no phase owned that row).
  `docs/guides/defaults.md` lists no glyph field; the guide, the `card`
  rows of `architecture.md`, the README and `CHANGELOG.md` (absent) take
  `card`'s names in P6.
* **Gates:** `make pre-add-check FILES="glyph/glyph.go glyph/glyph_test.go"`
  exit 0 (gofmt, golangci-lint on three GOOS, vet, test, tidy, govulncheck);
  `make apicheck` exit 0, "against v2.12.1, 0 incompatible change(s)".
  `go test ./glyph/` green on the session host (macOS); `-race`, Linux and
  Windows runs are the PLAN's P4 and P6 gates, not P1's. `code-reviewer`:
  for the coordinator.

### 2026-12-08, P2 (the shared wrapping), pass 1

* **Re-ground:** HEAD `d2086ff`; `ask/layout.go`'s `words`, `flow`,
  `pieces` and `token` unexported and used only by `ask/layout.go` and
  `ask/asker.go:303` (the echo). No drift.
* **Built:** `internal/textwrap` (`Token`, `Words`, `Flow`, `Pieces`; the
  bodies moved unchanged, exported because they cross a package), with
  `// Stability: internal.`. `ask/layout.go` and `ask/asker.go` call it;
  nothing else in `ask` changed. `internal/textwrap` joins `cores`
  (`internal/conformance/charmfree_test.go`) and depguard's `charmfree`
  file list (`.golangci.yml`), as the PLAN's P2 says.
* **Row E5:** `internal/textwrap/textwrap_test.go` (`TestWords`,
  `TestFlow` with eight cases, `TestPieces`) pins the rules; `ask`'s
  goldens, `FuzzLayout` seeds and tests unchanged and green;
  `git diff --stat -- ask/testdata` is empty.
* **Red:** `go test ./internal/textwrap/` before the code: `undefined:
  Token`, `undefined: Words`.
* **Plants** ("plants: 2 run, 2 caught, 0 not caught", one change each,
  `pad := strings.Repeat(" ", hang)` to `pad := ""`, the continuation hang
  dropped):
  * PE5, in `internal/textwrap`: CAUGHT `textwrap_test.go:61: Flow = ["aa
    bb" "cc"], want ["aa bb" "  cc"]`.
  * PE5b, seen from `ask`: CAUGHT `layout_test.go:90: at 66 columns:` (the
    golden comparison).
* **Docs:** `docs/architecture.md`: the `ask` dependency row, a new
  `internal/textwrap` row in the dependency list, the internal-packages
  table, the Charm-free cores sentence and the directory tree. No guide,
  defaults or README row: nothing public or default changed.
* **Gates:** `make pre-add-check FILES="…"` over the five Go files, exit 0;
  `make apicheck` exit 0 (0 incompatible against v2.12.1);
  `go test -count=1 ./internal/conformance/ ./ask/... ./internal/textwrap/`
  exit 0 on the session host through `run-heavy` (conformance includes
  `TestCoresAreCharmFree` with `internal/textwrap` listed, and the
  stability-line check); `make check-records markdownlint docs-check
  disclosure-check` exit 0. Linux and Windows runs of the cores test are
  P3's and the Verification section's. `code-reviewer`: for the
  coordinator.

### 2026-12-08, P2 (the shared wrapping), pass 2 (review: pass with notes)

* **Renamed** `textwrap.Token` to `Word` (it matches `Words`, and
  `internal/sanitize` exports a `Token` function); callers in `ask`, the
  tests and `docs/architecture.md` follow. The package comment and the
  architecture rows now say `ask` uses it and `card` will share it (P3).
* **Tests added** to `internal/textwrap/textwrap_test.go`: `Words` with a
  space and a joining mark (`joining_mark`) and with an escape sequence
  (`cleaned`, "ab"); `Flow` under `ansi.GraphemeWidth` (two cases), widths 1
  and 2, a hang equal to and over the width, a blank lead that fills the row
  (`blank_lead_fills_row`), a cluster wider than the room the hang leaves
  (`cluster_wider_than_hang_room`); every row checked for the width and for
  no trailing space; `Pieces` with `first` 0 and with `first` under `rest`.
  `go test -cover` reports 100.0% of statements.
* **Plants** ("plants: 7 run, 7 caught, 0 not caught"): PE5 and PE5b as in
  pass 1; PE5d (the over-wide-cluster guard `if false`): `Flow = ["日" "  本"
  "  語"], want ["日" "本" "語"]`; PE5e (`HasPrefix` for the space test):
  `Words("a \u0301c") = [{a 1} {c 1}], want [{a \u0301c 1}]`; PE5f (the cleaning
  skipped): `Words("a\x1b[2Jb") = [{a[2Jb 1}], want [{ab 1}]`; PE5g
  (`Pieces`' `first < rest` clause dropped): `Pieces = ["a" "b"], want ["" "ab"]`;
  PE5h (the hang guard removed): `Flow = ["ab" "c" "d"], want ["ab" "cd"]`.
* ~~**Deviation from the request, one plant:** the branch `case curW >=
  width:` (a blank lead filling the row) is reached (its statements run in
  `blank_lead_fills_row`) but cannot be planted: replaced by `case false:`
  nothing fails (`PE5c [E5]: nothing failed`), because the code after it
  reaches the same rows through `Pieces` with a first piece of 0 (its
  empty first piece is dropped). It is an equivalent mutant of ask's moved
  code, kept unchanged by this record; removing it is a behaviour-neutral
  cleanup for a later record if the owner wants it.~~ Struck in pass 3: the
  branch is not equivalent (see below). The grapheme-method check stands:
  `ansi.FirstGraphemeCluster`'s method argument changes only the width it
  returns, which `Words` ignores, so a method swap there is equivalent;
  PE5e plants the break rule instead.
* **Gates:** `make pre-add-check` over the five Go files exit 0;
  `go test -count=1 ./internal/conformance/ ./ask/... ./internal/textwrap/`
  exit 0 through `run-heavy` (4 packages ok); `GOOS=windows golangci-lint
  run ./internal/textwrap/ ./ask/` "0 issues", exit 0; `make check-records
  markdownlint docs-check disclosure-check` exit 0.

### 2026-12-08, P2 (the shared wrapping), pass 3: a deviation (tests only)

* **Deviation:** pass 2 reported `case curW >= width:` (`textwrap.go:101`) as
  an equivalent mutant. The reviewer disproved it with `go test -overlay`:
  `case false:` changes the output when the lead is blank and exactly
  `width` cells and the first word starts with a zero-width cluster (a
  variation selector). `Flow(ansi.WcWidth, 2, "  ", Words("\uFE0Fab"), 2)`
  gives `["\uFE0Fab"]` and the mutant `["  \uFE0F" "ab"]`; `Flow(ansi.WcWidth,
  3, "   ", Words("\uFE0Fab"), 1)` gives `[" \uFE0Fab"]` and the mutant
  `["   \uFE0F" " ab"]`. Pass 2's claim was wrong: its inputs all began
  with a cluster of width at least 1.
* **Owner's ruling (2026-12-08), quoted:** "Add the row, plant, commit
  (Recommended)".
* **Done:** two `TestFlow` rows, `blank_lead_zero_width_first` and
  `blank_lead_zero_width_first_hang`, the two inputs above, the selector
  written as the Go escape `\uFE0F` in the source (the first writing held
  the raw character and was corrected in this pass; the other invisible or
  composed characters of the test file, the combining acute and the
  family emoji's joiners, are escaped too, leaving only the visible CJK
  ideographs). No code change.
* **Plant PE5c** (`case curW >= width:` to `case false:`): CAUGHT
  `textwrap_test.go:82: Flow = ["  \uFE0F" "ab"], want ["\uFE0Fab"]` (own rows;
  "plants: 1 run, 1 caught, 0 not caught"). Pass 2's other six plants are
  unaffected.
* **Gates:** see the hand-back (pre-add-check on the test file, `go test`
  of `internal/textwrap` and `ask/...` through `run-heavy`, the documents'
  checks).

### 2026-12-08, P3 (content, layout and look), pass 1

* **Re-ground:** HEAD `f3f0657`; `inline/region.go`, `ask`, `glyph`
  (`Recommended`, `Footnote`, `Join`, built in P1) and `safetext` (`Clean`,
  `Command`, `Strict`, `Line`) as cited. 0030's three conformance tests
  (`TestStatefulTypesStateTheirContracts`, `TestEveryPackageHasAnExample`,
  `TestEveryExportedNameIsDocumented`) do not exist at the base, so E3 is
  held by a doc comment on every exported name and a package comment with
  the stability line, and named here, not built. No drift.
* **Built** (`card/`): `doc.go`; `content.go` (`Content` with `Diff`,
  `Offer`, `Grid`, `GridRow`, `Field` by `internal/enum`, `ErrContent`,
  validation V2 to V7 and V11); `messages.go` (14 IDs); `options.go`
  (`Option`, `Paint`, `WithMethod`, `WithGlyphs`, `WithPaint`, `WithRules`,
  `WithCatalog`, `WithHeader`, `WithSubjectRows`, `WithDetailRows`,
  `WithoutFrame`, `WithoutEcho`, `MinFrameWidth` 30, `DefaultSubjectRows` 8,
  `DefaultDetailRows` 12); `glyphs.go` (A2.5's fill by tier); `card.go`
  (`Card`, `NewCard`, `View`, the cleaning per field, A1.3 and A2.2);
  `layout.go` and `grid.go` (the parts of D4). `Card` and `NewCard` are
  P3's because the PLAN's own P3 rows are `TestNewCard/...` and the layout
  needs a card; the engine (`Show`, `HandleInput` and the rest) is P4's.
  The state a layout draws (highlight, details, an open field) is an
  unexported struct P4 will drive; P3's tests set it directly.
* **Outside the PLAN's P3 file list, in the same phase:**
  `internal/conformance/enums_test.go` (`card.Field` in the enum table, or
  `TestEveryEnumRoundTrips` fails), `docs/guides/defaults.md` (a `## card`
  section, rule 7) and `docs/architecture.md` (the dependency list, the
  package table, the cores sentence, the tree, `internal/textwrap`'s row).
* **Readings the record does not spell out, taken here, for the
  coordinator to confirm or amend:**
  1. **The floor and `KeepSGR`.** D9 says text is cleaned by `WithRules`
     "never below `safetext.Line`", and V15 says SGR in labels is removed
     "unless `WithRules` keeps SGR". `ask` applies `sanitize.Line` after its
     rules, which strips SGR whatever the rules keep, so its `KeepSGR`
     never acts (`ask`'s `TestRules` "weaker"). `card` applies
     `safetext.Line` as the floor with the rules' own `KeepSGR` and
     `LinkSchemes`, so V15 holds, and it splits label text into words
     itself, since `textwrap.Words` cleans again and strips the SGR.
  2. **Spaces in approval text.** `Body` and `Details` are wrapped with the
     runs of spaces kept, since collapsing them would change what an
     approved command appears to say.
  3. **Details bound.** `WithDetailRows(n)` bounds the detail rows to `n`,
     the last of them the "… K more lines" line: `n-1` rows of text.
  4. **Numbers and the hint.** A grid's numbers are by position (`row ×
     columns + column + 1`), so a missing cell or column keeps the rest's;
     the hint joins a run of two or more as "a-b".
  5. **Messages.** The ellipsis and the recommended glyph reach the
     catalogue's words as arguments (`MsgDetailsMore`, `MsgRecommended`), so
     an ASCII card writes ASCII (A3); each hint item is one message, key and
     word together.
  6. **A newline in a `Diff` details line** (kept by `Strict`) starts a
     new details row.
* **Rows to tests.** V1 `TestCardLayout/decision`; V2 to V7 and V11
  `TestNewCard/*`; V10 `TestCardLayout/grid_missing`; V12 `…/long`; V13
  `…/subject_bound`; V14 and V15 `TestCardClean/labels` and `…/sgr`; V16,
  V17 `TestCardLayout/position`, `…/no_title`; L1 to L3 `…/decision`,
  `…/permission_grid`, `…/permission_list`; L5, L6, L8
  `…/frameless_narrow`, `…/zero_width`, `…/frameless`; L10 `…/header`; A1
  to A3 the goldens, `…/no_sgr`, `…/colour`, `…/ascii_only`; A5 `…/wide`;
  A8 `TestCardCatalog`; A9 `…/empty_glyphs`; C1 to C3, K20, L9, I2 as the
  P3 table names them; V18 to V20, U1 and I1 `TestCardClean/*`; E2
  `TestCoresAreCharmFree`, `TestNoPackageOwnsTheTerminal`. Beyond the
  table, for the layout P4 drives: `…/field_list`, `…/field_grid`,
  `…/cursor`, `…/hint_fits`. 168 golden files, a sample of them read in full (the colour and
  no-colour sets, UTF-8 and ASCII, at 24, 60 and 100 cells).
* **Red:** the same tests on a scratch copy with the layout stubbed to
  draw nothing: exit 1, `panic: runtime error: index out of range [4] with
  length 0` in the layout subtests, and the goldens failing (saved at
  `p3-red.txt` in the scratch area).
* **Plants** (go-shared `plant.py` at `e4deec5`, 44, through `run-heavy`):
  PV1 to PV7, PV10 to PV20, PL1 to PL3, PL5, PL6, PL8, PL10, PA1 to PA3,
  PA5, PA8, PA9, PA9b, PC1 to PC3, PK20, PK20b (the hint cut rather than
  dropped from the right), PL9, PI2, PU1, PI1, PF1, PE2 (a Bubble Tea
  import: the cores test names `card`) and PE2b (`os.Stdout`:
  `card/card.go:215 uses os.Stdout`), each CAUGHT; the first failure line
  of each is in `p3b-plants.out`, `p3c-plants.out` in the scratch area. A
  plant's own tests are the family (`TestNewCard`, `TestCardLayout`,
  `TestCardClean`, `TestCardCatalog`), with a `want` text for the row's own
  failure line, since a layout plant fails the goldens of every card. The
  first run did not catch five, each a defect of the plants file, not of a
  test: PV5's `if false` left a variable unused (a compile error); PL2,
  PL3 and PC3 named code that `grid.go`'s refactor then moved; PA5's first
  plant (`len(s)`) panicked with "negative Repeat count" rather than failing
  a row, so it became `len([]rune(s))`, CAUGHT `tuitest: decision
  color.utf8.60: line 5 differs` (run alone, directly). PL1's and PA5's
  `want` texts were corrected. No mutant was set aside as equivalent.
* **Fixes inside the pass:** the first grid function was one 77-point
  function (`gocognit`), now `measure`, `gridRows`, `stackedRows` and
  `gridNotes`; `TestCardLayout`'s 27 subtests became a table of functions;
  a failure line printed the whole card with `%v`; the invisible and
  combining characters of the test source are Go escapes (the visible
  ellipsis, box and quote characters of a few lines are raw).
* **Docs:** a package comment and a doc comment on every exported name;
  `docs/guides/defaults.md` `## card` (eleven rows: nine built, one
  decided with the engine, one floor); `docs/architecture.md`. `README.md`,
  the guide and `CHANGELOG.md` (absent) are P6's.
* **Gates:** `make pre-add-check FILES="…"` over the twelve Go files
  exit 0 (gofmt, golangci-lint on three GOOS with depguard's `charmfree`
  listing `card`, vet, test, tidy, govulncheck); `go test -count=1
  ./internal/conformance/ ./card/ ./ask/... ./glyph/ ./internal/textwrap/`
  exit 0 through `run-heavy` (conformance 117 s, with `card` in `cores` and
  `card.Field` round-tripping); `make apicheck` exit 0, "against v2.12.1, 0
  incompatible change(s)". The Linux and Windows runs and `-race` are P4's
  and the Verification section's, not P3's. `code-reviewer`: for the
  coordinator.

### 2026-12-08, P3, a dated deviation (R1)

The owner's ruling on the review of P3's first pass, quoted: R1 "Approve as
a dated deviation (Recommended)". P3 changed three files its PLAN's P3 list
does not name: `internal/conformance/enums_test.go` (`card.Field` in the
enum table, or `TestEveryEnumRoundTrips` fails), `docs/guides/defaults.md`
(a `## card` section, the PLAN's rule 7) and `docs/architecture.md` (the
cores and the package's place). They are P3's. The MADR's A3 records it as
S1, with R2 to R4 (S2 to S5) and the review's other findings (S6 to S9).

### 2026-12-08, P3 (content, layout and look), pass 2 (review: fix required)

* **Rulings built (the MADR's A3):** R2, S2: the details' "… N more lines"
  counts the details' own lines not wholly shown, so N does not depend on
  the width (`detailBlock`). R3, S3: a `Diff` details line is cleaned by
  `Strict` with `Escape`, so bidirectional and zero-width characters, and
  escape sequences, are shown escaped and none is dropped; tabs are then
  expanded. The record says "marks": `safetext` has no rule that marks a
  dropped non-sequence character with `Control`'s glyph, so a mark is the
  escape's text (a reading, for the coordinator to confirm). R4, S4, S5: a
  row with kept SGR or an open link ends it before the border (`closeRow`);
  rules that keep SGR and links and name no `LinkSchemes` keep `http`,
  `https` and `mailto`.
* **Fixes without a ruling (S6 to S9):** kept escape sequences are one
  unit of no width. `textwrap.Pieces` takes a sequence whole, with the text
  after it (`TestPieces/sgr_whole`, `…/osc8_whole`); `ask`'s tests and
  goldens are unchanged (`ask` cleans every escape out). `card`'s own
  word splitter does the same, so a space inside an OSC 8 body is no break.
  A label of spaces or tabs is empty (`strings.TrimSpace`). The floor has
  its test. Text being approved (`Body`, `Details`) is broken by cluster at
  the width, with no space dropped at a wrap point or a line's end (the
  review's option "wrap without dropping spaces"), so it is no longer
  wrapped at spaces; the subject and labels still are.
* **Docs:** `Content.Diff`, `ErrContent`'s and `Option`'s comments (they
  named `Update` and `NewTyped`, which P4 and P5 build); `doc.go`;
  `docs/guides/defaults.md` (a row for the link-scheme default, the
  approval row); the MADR's A3 and this PLAN's Amendment A3.
* **For P4:** the open field's text is drawn as it is (`fieldRow`); P4's
  field cleans what it inserts before it is drawn.
* **Red:** the new tests failed before the code, `p3b-red.txt` (the card
  tests: `TestNewCard/empty_offer_blank_label`, `…_spaces`,
  `TestCardLayout/sgr_wrap`, `…/details_count`, `TestCardClean/diff_visible`,
  `…/sgr_reset`, `…/link_schemes`, `…/approval_spaces`; the floor test
  passed, since the floor existed, and is held by its plant) and
  `p3b-red-textwrap.txt` (`TestPieces/sgr_whole`: `Pieces = ["\x1b[3" "1m"
  "AA" "AA\x1b" "[0" "m"]`).
* **Plants:** the whole set again through `run-heavy`, 56: "plants: 56 run,
  56 caught, 0 not caught" (`p3e-plants.out`). New: PS2 (the count is of
  rows) CAUGHT `S2: width 40: the count is 8, but 4 of 6 lines are left
  out`; PS3 and PS3b (the drop is silent) `V19: with Diff, a removed
  sequence or control is not shown`; PS4 (no reset) `S4: the row … does not
  reset before its border`; PS4b `…leaves its link open`; PS5 (every scheme
  kept) `S5: under the default schemes`; PS6a (a space inside a sequence
  breaks it) `S6: the probe's link was not kept`; PS6b (`Pieces` splits a
  sequence, seen from `card`) `S6: width 40: a sequence is split in the row
  "│     AAAA…\x1b │"`; PS6c (the same, in `textwrap`) `Pieces =
  ["\x1b[3" "1m" "AA" "AA\x1b" "[0" "m"], want ["\x1b[31mAA"
  "AA\x1b[0m"]`; PS7 (a blank label accepted); PS8 (the floor removed)
  `S8: the floor did not hold under weaker rules`; PS9 (a row's trailing
  spaces trimmed) `S9: "rm -rf a       b" drawn as "rm -rf a     b"`. PV5 and
  PL9 were re-anchored (their code moved); the first run of PV5, PS4, PS4b
  and PS7 failed to compile (an unused variable or import after the plant)
  and PS2's anchor was wrong: plants-file defects, fixed, then CAUGHT. No
  mutant was set aside as equivalent.
* **Fixes inside the pass:** the test source had raw invisible characters
  (the tool that wrote it turned `\u` escapes into the characters); every
  one is a Go escape again (`esc3.py` in the scratch area, then checked:
  only the visible ellipsis, box, quote and CJK characters remain raw).
  `TestCardClean`'s subtests became a table of functions, as
  `TestCardLayout`'s are, for `gocognit`.
* **Gates:** `make pre-add-check FILES="…"` over the fourteen Go files
  exit 0; `go test -count=1 ./internal/conformance/ ./card/ ./ask/...
  ./glyph/ ./internal/textwrap/` exit 0 through `run-heavy` (conformance
  107 s; `ask`'s goldens unchanged); `make apicheck` exit 0, 0 incompatible
  against v2.12.1; `make check-records markdownlint docs-check
  disclosure-check` exit 0. `code-reviewer`: for the coordinator.

### 2026-12-08, P3, pass 3: a deviation (B1, B2 and a ruling)

The owner's rulings on the review of P3's second pass, quoted: "Fix both,
then commit (Recommended)" and, on the review's open design question,
"Visible glyph for a break space (Recommended)". The MADR's A3 records them
(A3.5, A3.6, S4 amended, S10). No code of another phase changed.

* **B1.** The header row, drawn outside the frame, was not ended
  (`closeRow` ran on body rows only): it is now. The colon form of an SGR
  (`ESC [ 38:5:1 m`) was not matched by `sgrSeq`: it is. The other row
  types that can carry kept SGR (the title's left and right, the subject, a
  label, the note, the hint) are body rows, which `closeRow` already ended;
  `TestCardClean/rows_closed` checks all of them, and the header, at two
  widths, the colon form among them, with the probe asserting that the
  colon form is kept at all.
* **B2.** The MADR held the raw characters U+202E and U+200B where it
  quotes `QuoteToASCII`'s output: written as the escape text. A scan of
  both 0032 records, every `card/` source, `internal/textwrap`, `glyph`,
  `docs/guides/defaults.md`, `docs/architecture.md` and the conformance test
  files for raw invisible, format, combining and control characters
  (`scaninv.py` in the scratch area) found those two and no other; the
  scan is clean after the fix and was rerun at the end. (The goldens hold
  the card's output, a family emoji among it: data, not source.)
* **S10.** `glyph.Set` gains `Space` (`U+2423` in the Unicode set, `_` in
  the ASCII set, one cell in each tier, so 82 glyphs a set); in `Body` and
  `Details` a space that falls at a row break, at the end of a row or the
  start of the next, is drawn as it. A break that is not at a space draws
  none. `TestCardClean/approval_spaces` maps the glyph back to a space and
  still finds the line whole. A new field of `glyph.Set` is an addition:
  `make apicheck` reports 0 incompatible changes. The distinct-marks test
  holds `Footnote`, `Control` and `Recommended` apart; `Space` is checked
  by its own forms and its twin differing.
* **Red:** `p3c-red-glyph.txt` (`set.Space undefined`) and `p3c-red.txt`
  (`TestCardClean/rows_closed`: `S4: width 40: the row "\x1b[31mhdr" leaves
  SGR "31" open`, and the colon form's row; `TestCardClean/break_space`: `S10:
  end_of_row: width 9 draws ["rm -rf / " "home/x" …`).
* **Plants:** the whole set again, 61 (`p3g-plants.out`): 60 caught and one
  anchor moved (PL10, the header's return, re-anchored and CAUGHT alone):
  every plant now CAUGHT. New: PS4c (the header not ended) `S4: width 40:
  the row "\x1b[31mhdr" leaves SGR "31" open`; PS4d (the colon form not
  matched) `… leaves SGR "38:5:1" open`; PS10a (the end-of-row space not
  drawn) `S10: end_of_row: width 9 draws ["rm -rf / " "home/x" …`; PS10b
  (the start-of-row one) `S10: start_of_row: width 8 draws ["rm -rf /" "
  home/x" …`; PS10c (the ASCII glyph as `U+2423`) `glyph_test.go:138:
  ASCII.Space = "␣" holds U+2423, which is not printable ASCII`. No mutant
  was set aside as equivalent.
* **Docs:** `glyph`'s field comment; `Content.Body`'s; `docs/architecture.md`'s
  `glyph` row; `docs/guides/defaults.md` (a `## card` row for the break
  space); the MADR's A3 and this PLAN's Amendment A3.
* **Gates:** `make pre-add-check FILES="…"` over the seventeen Go files
  exit 0; `go test -count=1 ./internal/conformance/ ./card/ ./ask/...
  ./glyph/ ./internal/textwrap/` through `run-heavy`, `make apicheck`, and
  `make check-records markdownlint docs-check disclosure-check`: see the
  hand-back. `code-reviewer`: for the coordinator.

### 2026-12-08, P4 (the engine), pass 1

The owner's ruling at the start of P4, quoted: "Break earlier; at start of
P4 (Recommended)", recorded first as the MADR's A3.7, row S11, with the two
`glyph` test gaps of the review.

* **Records first, before any code:** the MADR's A3 gains A3.7 and S11 (138
  rows, 0 open); this PLAN's Amendment A3 gains S11's row. The glyph tests
  now check `Space` is not empty in every tier, `TierLegacy` among them, and
  that it is not `Join`, `Footnote`, `Control` or `Recommended`.
* **S11 built:** `exactRows` breaks `Body` and `Details` by cluster at the
  width; where a real break-space glyph of the set in use would sit at a
  row's edge, the break moves back to the nearest place where neither side
  is that glyph (`edgeFree`); a row may be shorter, and where no place in
  the row is free the break stays. `TestCardClean/break_glyph_edge` (the
  ASCII `_` and the Unicode open box, at the end and at the start of a row,
  and the other tier's glyph as an ordinary character).
* **Re-ground:** HEAD `14e6568`; the P4 facts (`ask/asker.go`, `pick/keys.go`,
  `lineedit/keys.go`, `inline/region.go`, `internal/lineinput`) as cited, no
  drift. 0030's three conformance tests are still not built, so E3 is held
  as in P3 and PE3 is not planted.
* **Built** (`card/`): `keys.go` (the ten command IDs, `CardScope`,
  `FieldScope`, `DefaultRules`); `event.go` (`CardEventKind` by
  `internal/enum`, `CardEvent`, `Selection`); `engine.go` (`Show`, `Hide`,
  `Resize`, `Update`, `HandleInput`, `Timeout`, `HandleTimeout`, `Cancel`,
  `CancelWith`, `Finish`, `NextEvent`, the keys, the digits, the arm delay,
  the field, the done echo); `nav.go` (the highlight's moves); the options
  `WithRegion`, `WithKeymap`, `WithTextLimit`, `WithoutDigits`,
  `WithArmDelay` and `DefaultTextLimit`; `MsgEcho` and `MsgCanceled`;
  `View` of a done card is its scrollback rows. The open field is
  `internal/lineinput`'s line, kept by offer ID while the card lives; what a
  key or a paste types is cleaned as it goes in (P3's note), one line,
  bounded at the text limit.
* **Outside the PLAN's P4 file list, in the same phase** (as P3's were
  approved): `internal/conformance/enums_test.go` (`card.CardEventKind` in
  the enum table, or `TestEveryEnumRoundTrips` fails), `docs/guides/defaults.md`
  (the `## card` rows for the region, the keys, the digits, ctrl+c, the text
  limit, the arm delay, Esc and what ends a card), `docs/architecture.md`
  (the `card` rows) and `glyph/glyph_test.go` (the two test gaps above).
* **Rows to tests** (`card/keys_test.go`, `engine_test.go`, `field_test.go`,
  `layout`'s existing tests, a host on `inlinetest.Screen` in
  `host_test.go`): V8, V9, V10, K1 to K9 and K11 to K14 and K17 to K19, F10,
  A6 `TestCardKeys/*`; K10, K15, K16, L11 to L13, E1, H1 to H3, W1, N1 to N7,
  I1 `TestCardEngine/*`; F1 to F9 and F11 `TestCardField/*` (two goldens, 24
  files); L4 `TestCardResize/*`; L7, L15 `TestCardScreen/*`; L14
  `TestCardBytes/*`; E1 also the conformance enum test. No test waits on
  time or a goroutine: every time is the `now` a test gives.
* **Readings the record does not spell out, taken here, for the coordinator
  to confirm or amend:**
  1. **`?` needs no card-side change.** A1's K7 says a kitty terminal reports
     `?` as shift and `/` with the text `?`, and "PK7b: `?` matched by its
     code alone". A first version normalised that key in the card; a probe
     of eight encodings of `?` found the keymap's dispatcher gives
     `card.details` for seven, with or without the normalising: `?`;
     `ESC [ 47 ; 2 ; 63 u`; `ESC [ 63 ; 2 u`; `ESC [ 63 ; 1 ; 63 u`;
     `ESC [ 63 u`; `ESC [ 47 ; 2 : 1 ; 63 u`; `ESC [ 63 : 47 ; 2 ; 63 u`.
     The eighth, `ESC [ 47 ; 2 u` (shift and `/` with no text), gives
     nothing, which is outside K7, there being no text to say it is `?`. The
     normalising was dead code and is removed. `TestCardKeys/details_kitty`
     holds four of the seven (`ESC [ 47 ; 2 ; 63 u`, `ESC [ 63 ; 2 u`,
     `ESC [ 47 ; 2 : 1 ; 63 u`, `ESC [ 63 u`); PK7b is the binding's removal
     (`?` bound to another key), caught by it and the details test, and
     the MADR's A3 holds the redefinition (the P4 review, 2026-12-09).
  2. **Up from the extra choices in a stacked grid** goes to the offer above
     (the list's last cell); K19's "the cell last highlighted, else the first
     present cell of the last row" is the unstacked grid's.
  3. **Up and down in a grid** skip a row that has no present cell; down from
     the last row reaches the first extra choice.
  4. **`Resize` of a hidden card** keeps the width; `Show`'s own width always
     applies, and the card gives the region a width only when it differs from
     the last this card gave it (A1.1).
  5. **`?` with the details shown** still hides them at a width where they
     could not be shown, so the toggle is never stuck.
  6. **`Finish`'s text** is the host's, trimmed and returned in `Selection`;
     the echo shows it cleaned. A grid cell with no `Echo` is echoed as its
     row and column words.
  7. **A key sequence's replay** is typed into an open field and dropped in
     the choices.
* **Red:** `p4-red.txt` (a scratch copy whose engine entry points return at
  once: exit 1, 59 failing lines, among them `TestCardEngine/*` and
  `TestCardKeys/*`) and `p4-red-s11.txt` (`S11: ascii_end: width 5 draws
  ["aaaa_" "bbbb" …`), saved in the scratch area.
* **Plants** (go-shared `plant.py` at `e4deec5`, through `run-heavy`, the
  whole set again, 123: "plants: 123 run, 120 caught, 3 not caught" and the
  three, PS9, PS10a and PS10b, re-anchored after `exactRows` was rewritten
  and then CAUGHT): P3's and the pass-2 and pass-3 plants, and 62 new: PV8,
  PV9, PK1 to PK14, PK15, PK16b, PK17, PK17b, PK17c, PK18, PK19, PF2 to PF11,
  PL4, PL4b, PL7, PL11 to PL15, PA6, PE1, PH1, PH1b to PH1d, PH2, PH3, PW1,
  PN1 to PN3, PN5 to PN7, PS11a, PS11b, and, in `glyph`, PG1 (`Space` empty
  in the ASCII set: `ASCII.Space is empty`) and PG2 (`Space` equal to
  `Join`: `ASCII: Recommended, Footnote, Join, Space = ["*" "+" "-" "-"],
  want …`; the exact-form check fails with the distinctness one, so PG2 does
  not isolate it). Examples of the failure lines: PK17 `K17: Enter or a digit
  acted inside the delay`; PK11 `K11: an unnamed key or a release did
  something` (it first showed nothing failed: the dispatcher already
  ignores a release, and the card's own release check mattered only for
  ctrl+c, so the test gained the release of ctrl+c and Enter); PL15 `the
  cursor is at 0,0 on "Decision · 1 of 4 …"; want the highlighted choice`.
  PK7b was a mutant with no distinguishing input (see 1): probed, not
  claimed. The first run of PK4, PF4, PN2, PN5 named a `want` text no failure
  line held (the helper `selected` writes none), PL12 and PL15 did not
  compile after the plant (an unused variable), PG1 failed another glyph
  test: plants-file defects, fixed, then CAUGHT. No mutant was set aside as
  equivalent.
* **Fixes inside the pass:** `revive` (stutter on `CardEvent` and
  `CardEventKind`: `//nolint:revive` with the reason, the names being the
  MADR's D1; `finish` renamed `conclude`), `ineffassign` in `move`; the
  open field's text moved from `state` to the line, and P3's field tests
  open it as the engine does (`openField`).
* **Docs:** `doc.go` (the engine), a doc comment on every exported name
  added; `docs/guides/defaults.md` `## card` (eight rows added, seven
  built and one floor, and the echo's row now built); `docs/architecture.md`. The guide, the
  README and `CHANGELOG.md` (absent) are P6's.
* **Gates:** `make pre-add-check FILES="…"` over the 23 Go files exit 0
  (gofmt, golangci-lint on three GOOS, vet, test, tidy, govulncheck, and the
  conformance suite in both modes); `make apicheck` exit 0, "against v2.12.1,
  0 incompatible change(s)"; `env GOMAXPROCS=2 go test -race -count=50 ./card/
  ./internal/textwrap/ ./glyph/` exit 0 on the session host (macOS) through
  `run-heavy` and exit 0 on the Linux host through `run-on-host --need linux
  --race` (card 22 s and 34 s); `go test -count=1 ./card/ ./glyph/ ./ask/...
  ./internal/textwrap/` exit 0 on the Windows host through `run-on-host
  --need windows` (A6); `make check-records markdownlint docs-check
  disclosure-check`: see the hand-back. `code-reviewer`: for the coordinator.

### 2026-12-09, P4 (the engine), pass 2: a deviation (the review's rulings)

The review of P4's first pass judged the hidden card's silence, the echoes of
`Finish` and `CancelWith`, ctrl+c, the text limit, raw IDs and the arm delay
correct. The owner's rulings of 2026-12-08, quoted, each the recommendation,
are the MADR's A3.8 to A3.10 (rows S12, S13 and S11 amended; 140 rows, 0
open).

The first agent of this pass was stopped part-way: the code, tests, plants
and records below were written, and its macOS race run was still queued. A
second agent finished the pass: it read the tree against the list, found the
items built, did not redo them, and re-ran the macOS race run and the record
checks (see Gates).

* **"Never keep colour in fields (Recommended)"** (S12, amends A1.3). What a
  key or a paste inserts into a field is cleaned by `cleanText`: the rules'
  colour-keeping (`KeepSGR`, and a link's schemes) off, whatever `WithRules`
  says, then `safetext.Line`. The drawn row and `Selection.Text` therefore
  hold no escape byte, and no sequence can be built by a paste, a backspace,
  cursor moves and typing. `TestCardField/no_colour`: under
  `safetext.StatusLine()` a pasted `ESC [ 3 1 m red`, backspace, cursor moves
  and typing leave no ESC in the drawn row or the selection; a paste of an
  incomplete `ESC [ 3` followed by typing `1m` gives `1m`; rules that mark
  what they remove show the colour as the `Control` glyph; typed text from a
  hostile decoder, `x` and a sequence, is `x`; a label still keeps the colour
  the rules keep. PF12 (the paste cleaned by `WithRules`), PF12b (the typed
  text so), PF12c (the colour-keeping left on in `cleanText`): CAUGHT. PF12c
  first showed nothing failed under `StatusLine()`, whose rules mark
  nothing: the floor after it removes the colour silently either way; the
  probe that tells them apart is rules that mark what they remove, which the
  test now has.
* **"Always resize on Show (Recommended)"** (S13, amends A1.1). `Show` and a
  shown card's `Resize` always give the region the width, which the region
  ignores at the width it has; the card's `given` is gone.
  `TestCardEngine/show_after_other_width` runs the review's sequence on a
  shared region and screen (A shown at 80 and hidden; B shown at 60 and
  hidden; A resized hidden to 80; the terminal back at 80; A shown at 80) and
  holds the rows to the width, before the change cut at 60;
  `TestCardScreen/reflow_while_hidden` resizes the terminal by each kind with
  no card shown. PW2 (a resize on a change of the card's own width only):
  CAUGHT by the first.
* **"Escape the edge glyph then (Recommended)"** (S11 amended, A3.7). Where
  no break in a row is free of the real break-space glyph, the glyph at the
  edge is drawn escaped, `\x5f` for the ASCII `_` and `␣` for the open
  box, and the rows are laid out again with the longer text (a pass for each
  glyph, bounded by the line's clusters). `TestCardClean/break_glyph_escaped`:
  the review's two lines, `_a_a_a_a_a_ _a_a` and `_a_a_a_a_a___a_a`, at 11
  cells, ASCII and Unicode, no frame, draw differently, with the escape in
  both, no row over 11. PS11c (the glyph left as it is): CAUGHT. The earlier
  case `no_other_break` of `break_glyph_edge` was dropped: at 2 cells the
  escape is wider than the row and the frame's cut, `~`, takes it.
* **Without a ruling.** The PLAN's account of the `?` probe is corrected
  above (seven of eight encodings give the details; `ESC [ 47 ; 2 u`, with no
  text, gives nothing, outside K7; the test holds four), and the MADR's A3
  holds PK7b's redefinition and two reading notes: K19's wording covers only
  the unstacked grid, A1.6 deciding the stacked one; D6 echoes a grid cell
  with no `Echo` by its row and column words.
* **Red:** `p4b-red.txt` in the scratch area: `TestCardClean/break_glyph_escaped`
  (`S11: ascii: a space and the real glyph where it is draw the same`),
  `TestCardEngine/show_after_other_width` (`S13: the first card, shown
  again at 80, draws …` the rows cut), `TestCardField/no_colour` (`S12: an
  escape byte is drawn in the field`; the selection `[31mrex1m`).
* **Plants:** the whole set again through `run-heavy`, 128: "plants: 128 run,
  128 caught, 0 not caught" (`p4g-plants.out`). Moved and re-anchored: PL11
  and PW1 (`given` is gone), PL4 and PL4b, PF9 to PF10 (`cleanText`); new
  PF12, PF12b, PF12c, PW2, PS11c.
* **Docs:** `docs/guides/defaults.md`'s field-text row (never colour or
  links), `Show`'s and `cleanText`'s comments; the MADR's A3 and this PLAN's
  Amendment A3.
* **Gates:** `make pre-add-check FILES="…"` over the 23 Go files exit 0;
  `make apicheck` exit 0 (0 incompatible against v2.12.1); `env GOMAXPROCS=2
  go test -race -count=50 ./card/ ./internal/textwrap/ ./glyph/` exit 0 on
  the Linux host through `run-on-host --need linux --race` (card 38 s);
  `go test -count=1 ./card/ ./glyph/ ./ask/... ./internal/textwrap/` exit 0
  on the Windows host through `run-on-host --need windows`; `make
  check-records markdownlint docs-check disclosure-check` exit 0. The same
  race run on the macOS host through `run-heavy` was interrupted in the
  queue behind other builders (the first agent's); the second agent re-ran
  it: exit 0 (card 23 s), and the record checks again after this edit,
  exit 0. `code-reviewer`: for the coordinator.

### 2026-12-09, P5 (the typed form and the dots), pass 1

* **Re-ground:** HEAD `0d7e256`, tree clean; `card` as P4 left it. 0030's
  conformance tests are still not built, so E3 is held as before.
* **Built** (`card/`): `typed.go` (`Typed`, `NewTyped`, `Start`,
  `HandleLine`, `Cancel`, `NextEvent`) on a `Card`'s cleaned model, glyphs
  and catalogue, with a last option that stops the rules keeping SGR or
  links; `dots.go` (`Dots`, its glyph set filled by tier as `WithGlyphs`
  fills it). `Typed` writes the title, subject, body, numbered choices (a
  grid as its stacked list, numbers by position), note and extras, then the
  prompt, as one `CardWrite`; a pick writes nothing and gives `CardDone`.
* **Outside the PLAN's P5 file list, in the same phase, for the
  coordinator to approve as a dated deviation (as P3's and P4's were):**
  `card/messages.go` gains six IDs and English defaults (`MsgTypedPrompt`
  "answer (%s): ", `MsgTypedNotAnswer`, `MsgTypedNoDetails`, `MsgTypedNext`
  "next", `MsgTypedPrevious` "prev", `MsgTypedSkip` "skip"), because D8 and
  A1.7 put these words in the catalogue; `card/card_test.go`'s
  `TestCardCatalog` table gains the six (it checks the table holds every
  word); `card/doc.go` and `card/content.go` comments (`Typed`, `Dots`;
  `ErrContent` now names `NewTyped`).
* **Readings the record does not spell out, taken here, for the
  coordinator to confirm or amend:**
  1. Next and previous are words only where `Content.Count > 1`, as the
     card's Tab; on a lone card they are "not an answer", and the prompt
     does not name them. Skip is always a word. A word's catalogue text
     replaces the default; an empty one never matches.
  2. `?` is named in the prompt only when the card has details; `?` with
     none writes "no details". The details are written whole, not bounded by
     `WithDetailRows`, and indented two spaces.
  3. A pick writes no echo: the person's own typed line is the record, so
     `WithoutEcho` and the card's other screen options (frame, paint,
     header, region, keymap, digits, arm delay, subject and detail rows) are
     ignored.
  4. A required field's empty line (also one that cleans to nothing) asks
     the field's prompt again, with no "not an answer"; an optional one
     skips with `Text` empty.
  5. The 32-byte bound on a choice line is measured after trimming spaces,
     tabs, CR and LF at both ends (so "1\r\n" picks); a line over it is "not
     an answer". A field line is cleaned (`cleanText`, never keeping colour),
     bounded by `internal/lineinput` at `WithTextLimit` by whole clusters,
     then trimmed.
  6. Navigation words write nothing and leave the card live; no prompt is
     written again.
  7. The prompt is wrapped one cell short of the width, so the first typed
     character does not overrun; its numbers are runs joined, "1-4", "1-12",
     separated from the words by ", ".
  8. `Dots`: the current prompt is `Running` whether or not it is answered;
     a `current` outside `answered` marks none; no prompts gives "".
* **Rows to tests** (`card/typed_test.go`): T1 `TestTyped/list` (goldens
  `typed_list_decision` and `typed_list_permission`, 12 files each at 24, 60
  and 100 cells, read in full; every row `tuitest.Fits`, a width sweep 10 to
  40, no ESC, no `★` in ASCII); T2 `…/number`, `…/field_line`,
  `…/content_error`; T3 `…/invalid`, `…/empty_never_default`; T4
  `…/details`; T5 `…/field_empty`; T6 `…/eof`; T7 `…/more_than_nine`; T8
  `…/long_line`; T9 `…/navigation_words`; T10 `…/trim_and_zeros`; T11
  `…/field_cleaned`; T12 `…/words_in_field_are_text`; A7
  `…/screen_reader` (widths 24, 60 and 100, both glyph sets, a colour paint
  and rules that keep SGR); B1 `TestDots` (13 cases). `Typed` writes plain
  text with `\n`, so its output is tested as text, not on
  `inlinetest.Screen`; it draws no region.
* **Red:** `p5-red.txt` in the scratch area (stub `NewTyped` and `Dots` that
  do nothing): all 16 `TestTyped` subtests and 11 of 13 `TestDots` cases fail
  on their assertions, e.g. `T1: color.utf8.24: the prompt does not end the
  text, with no line break: ""`; the two `TestDots` cases that pass on a stub
  (`none`, `empty`) expect "" and are held by the plants of the others.
* **Plants** (go-shared `plant.py` at `e4deec5`, through `run-heavy`): "plants:
  34 run, 34 caught, 0 not caught" (`p5-plants-final.out`). First failure
  lines: PT0 `NewTyped with no choices returned &{…} and card: invalid content;
  want nil and ErrContent`; PT1 (an SGR written) `typed_test.go:130: tuitest:
  line 1 is 34 cells wide, over 24: "\x1b[1mDecision · 1 of 4 · minion ·
  tests\x1b[0m"`; PA7 (a border glyph written) `typed_test.go:124: tuitest:
  typed_list_decision color.utf8.24: line 1 differs`; PA7b (rules that keep SGR reach `Typed`)
  `A7: unicode 24: an escape byte in …`; PT2 (a field skipped) `T2: the
  required field's prompt is ""`; PT2b `T2: a second Start wrote …`; PT3 (an
  empty line picks the default) `T3: "" wrote "", want "not an answer…"`; PT3b
  (a number out of range picks the first) `T7: 13 wrote ""`; PT4 (`?` not an
  answer) `T4: no "  first detail\n"`; PT4b `T4: ? with no details wrote …`;
  PT5 `T5: an empty line for a required field wrote ""`; PT6 (Cancel gives the
  default) `answered &{ID:md …}; want {Canceled:true}`; PT7 (numbers over 9
  refused) in `more_than_nine` and `trim_and_zeros`; PT8 `T8: the default
  limit kept 5000 bytes, want 2048`; PT8b `T8: a choice line of 33 bytes
  wrote ""`; PT9 `T9: "Skip\r" wrote "not an answer…"`; PT9b `T9: " PREV "
  wrote …`; PT9c `T9: "next" on a lone card wrote ""`; PT9d `T9: the
  catalogue's words gave []`; PT10 (CR not trimmed) `typed_test.go:389: T9:
  "Skip\r" wrote "not an answer\n…"`; PT10b (leading zeros refused)
  `typed_test.go:355: answered <nil> (0 done); want {ID:json …} once`; PT10c
  (`+1` accepted) `typed_test.go:449: T10: "+1" wrote "", want not an
  answer`; PT11 (the field's text not cleaned) `typed_test.go:299: T5: text
  that cleans to nothing wrote ""`; PT2c (not trimmed
  after cleaning) `answered &{ID:other Text:x …}`; PT12 `answered <nil> (0
  done); want {ID:other Text:skip …}`; PT1b, PT1c, PT1d (the grid not
  stacked, the recommended mark missing, the prompt not held a cell short)
  in `TestTyped/list` and its width sweep; PB1 to PB1e (`Dots` without the
  current, with answered first, an out-of-range current clamped, no space,
  no fill) `B1: Dots([true true false false], 2) = "✓ ✓ ○ ○", want …`. Plant
  defects of the first runs, not of tests: PT2 left `i` unused (a compile
  error); the plants' own-test lists named too few tests for mutants that
  break several (a plant that makes `Typed` skip a field fails every test
  that opens one); and PT2c and PT11 showed that no test told them apart
  until `field_cleaned` and `field_empty` gained a case under
  `WithRules(safetext.Line())`, whose rules drop a sequence with no mark.
  No mutant was set aside as equivalent.
* **Fixes inside the pass:** `unparam` on `wrap`'s `lead` (it always
  received ""), by `Typed` laying out through its own helper; the test
  source's invisible characters are Go escapes (`esc_fix.py` in the scratch
  area); a French test word that `misspell` flagged.
* **Docs:** a doc comment on every exported name added; `card/doc.go`;
  `docs/guides/defaults.md` `## card` (three rows added: what the typed form
  writes, the 32-byte choice line as a floor, the dots; the text-limit row
  names the typed form); `docs/architecture.md`'s `card` row (the typed form
  and the dots built). The guide, `README.md` and `CHANGELOG.md` (absent) are
  P6's.
* **Gates:** `make pre-add-check FILES="…"` over the seven Go files exit 0;
  `make apicheck` exit 0, "against v2.12.1, 0 incompatible change(s)";
  `env GOMAXPROCS=2 go test -race -count=50 ./card/ ./internal/textwrap/
  ./glyph/` exit 0 on the session host (macOS) through `run-heavy` (card
  24 s) and exit 0 on the Linux host through `run-on-host --need linux
  --race`; `go test -count=1 ./card/ ./glyph/ ./ask/... ./internal/textwrap/`
  exit 0 on the Windows host through `run-on-host --need windows`; `make
  check-records markdownlint docs-check disclosure-check` exit 0.
  `code-reviewer`: for the coordinator.

### 2026-12-10, P5 (the typed form and the dots), pass 2 (the review's rulings)

The review of pass 1 found five things to rule, and the owner ruled them on
2026-12-10 (quoted by option label in the MADR's A4: "Approve as dated
deviation (Recommended)", "A separate Ask method", "An option for no echo
(Recommended)", "Ratify the narrowing (Recommended)", "Also test on the
Screen"). Records first: the MADR's A4 (rows T13 to T17, and T1, T2, T9 and
A8 amended: 145 rows, 0 open) and this PLAN's Amendment A4, with the dated
deviation for the files outside P5's list. Pass 1's four quoted failure
lines (PT1, PA7, PT10 and PT11, with PT10b and PT10c split out) are corrected
above to the first line the log shows.

* **Built:** `Typed.Ask(width int)` (T13) and `WithInputNotEchoed()` (T14),
  both checked with `python3 -m tools.verify names` ("names: 2 planned
  name(s), clean"; the control, `card.Response`, reports a clash with `ask`).
  Every line `Typed` writes is laid out by `flow` (T16): "not an answer" and
  "no details" through a new `lines` helper, and the prompt's trailing space
  is not written at a width of 1. `Start` and `Ask` share `render`, which
  also closes an open field. `HandleLine` inserts a `\n` write first under
  `WithInputNotEchoed`. The method `ask` became `askRows`, for revive's
  confusing-naming against `Ask`. Comments: `Option` (`options.go`),
  `CardSkip` (`event.go`), `Typed`, `ErrContent` and `card/doc.go` (M1).
* **Red** (`p5b-red.txt` in the scratch area; stubs for `Ask` and the option,
  the fixes not yet made): three subtests fail on their assertions, `ask`
  (`T13: Ask wrote "", want what Start wrote, …`), `no_echo` (`T14: a pick
  first gave {Kind:done …}, want a write of the line break`) and `fits`
  (`tuitest: line 1 is 13 cells wide, over 1: "not an answer"`, and the
  review's probes: 10 over 8, 50 over 40, `": "` over 1). `stacked_grid`,
  `screen`, `start_after_cancel`, the extra case of `number` and the `Typed`
  case of `TestCardCatalog` pass on the code as it was: they hold behaviour
  already built, and are held by their plants, which fail them.
* **The review's findings:** I1 fixed (T16, `TestTyped/fits`, widths 1 to 40,
  three contents, two catalogues; PT16, PT16b, PT16c). I2 fixed (A8,
  `TestCardCatalog` drives `Typed` under the French table, with details,
  without, the optional prompt, the three words, and none of the English
  defaults; PA8a to PA8f). I3 fixed (T2, `TestTyped/number` picks 9 and 1 on
  `permission()`; PT2d). I4 and I5 are the rulings above (T13, T14). M1 fixed.
  M2 fixed (T1, `TestTyped/stacked_grid`, both tiers; PT1e, PT1f). M3 fixed
  (T17, `TestTyped/start_after_cancel`; PT17). M4 is **not built**: the
  record does not decide what the prompt shows for an empty catalogue word,
  and it is a question to the owner. M5 is a follow-up (the MADR's A4), and
  `layout.go` is untouched.
* **Rule 4 (T15):** `TestTyped/screen` writes the output to an
  `inlinetest.Screen` at 24, 60 and 100 cells, `Cooked` as written and raw
  with `\r\n`, for a content with details and for the grid: the screen's text
  is the rows written, none wrapped or lost, and the cursor is one cell after
  the prompt. PT15 (two spaces after the prompt) fails it (`typed_test.go:616:
  T15: cooked 24: the cursor is at row 10, column 14; want 10, 13 after "prev,
  skip):"`) and `TestCardCatalog`.
* **Goldens:** the 24 `typed_list_*` files are unchanged by the fixes (no
  golden differs); all 24 read in full for this pass. Nothing is wrong in
  them. Three observations, none a defect of `Typed`: the ASCII goldens carry
  the fixture's own non-ASCII host text (the `From` text's `·`, the note's
  curly quotes, "Other…"), which is the host's; at 24 cells the title wraps
  after a trailing `·` (`Decision · 1 of 4 ·` then `minion · tests`), the
  join glyph left at a row end; the colour and no-colour goldens are
  byte-identical, as A1 and A7 say.
* **`CardDetails` on `?` (asked of the record, not built):** K7 (MADR) says a
  `Card` "toggles the details and emits `CardDetails`"; D6's event list names
  it for the card; D8, which decides `Typed`, says only "`?` writes the
  details", and T4 says "the details written, or 'no details'; asked again".
  The record is silent on whether `Typed` emits `CardDetails`, and pass 1
  emits none. The question is the owner's.
* **Plants:** the whole set again through `run-heavy`: "plants: 54 run, 54
  caught, 0 not caught" (`p5b-plants-final.out`): pass 1's 34 (PT2b
  re-anchored on the new `Start`, PT2 on `askRows`) and 20 new. New, with
  their first failure lines: PT1e `typed_test.go:680: T1: unicode: no "2
  Allow · session cached (★ recommended)\n"`; PT1f the same; PT2d
  `typed_test.go:219: answered <nil> (0 done); want {ID:all …} once`; PT9e
  `typed_test.go:357: T7: no "answer (1-12, skip): "`; PA8a
  `card_test.go:840: A8: Typed's not an answer: "not an answer\nchoix …"`;
  PA8b, PA8d and PA8f `card_test.go:837: A8: Typed's prompt is not the
  catalogue's`; PA8c `card_test.go:845: A8: Typed's no details: "no
  details\n…"`; PA8e `card_test.go:857: A8: Typed's optional prompt: "why?
  (enter to skip): "`; PT13 `typed_test.go:699: T13: Ask wrote "", want what
  Start wrote`; PT13b `typed_test.go:711: answered &{ID:other Text:2 …}; want
  {ID:md …} once`; PT13c `typed_test.go:721: T13: Ask once answered wrote …`;
  PT14 `typed_test.go:764: T14: the transcript with no echo is …`; PT14b
  `card_test.go:840: A8: Typed's not an answer: "\npas un choix\n…"`; PT15 as
  above; PT16 `typed_test.go:656: tuitest: line 1 is 13 cells wide, over 1:
  "not an answer"`; PT16b `… line 1 is 10 cells wide, over 1: "no
  details"`; PT16c `typed_test.go:654: tuitest: line 147 is 2 cells wide,
  over 1: ": "`; PT17 `typed_test.go:818: T17: Start after Cancel gave write`.
  Plant defects of this run, not of tests: 20 of the 54 first reported "a
  failure is not the row's", since the new tests also fail pass 1's mutants
  (every mutant that changes the prompt or a field fails `no_echo`, `ask`,
  `fits` or `TestCardCatalog` too): each own-test list was widened to the
  tests its mutant breaks (`p5b_fix_plants.py` in the scratch area, then the
  whole set once), and PT2b's anchor moved with `Start`. PT15 was also run
  alone with `TestTyped/screen` as its only own test, and the screen test
  fails it by itself (the line above).
* **Docs, as rows:** `docs/guides/defaults.md`: a row for whether the typed
  form's input is echoed, its control `card.WithInputNotEchoed`
  (`TestDefaultsInventory`); `docs/architecture.md`: the `card` row names
  `Ask` and `WithInputNotEchoed`; `card/doc.go`: the `Typed` paragraph names
  `Ask`; doc comments on `Ask`, `WithInputNotEchoed`, `lines`, `render` and
  `handle`; the `Typed` type comment says who echoes and what `\n` means; the
  stale comments of `options.go` and `event.go` (M1); the MADR's A4 and this
  PLAN's Amendment A4. The guide, `README.md` and `CHANGELOG.md` (absent) are
  P6's, and P6's guide says a `Typed`'s host writes `\n` where a terminal's
  output processing ends the line, or its own `\r\n`.
* **Gates:** see the hand-back's table: `make pre-add-check FILES="…"` over
  the nine Go files exit 0; `make apicheck` exit 0 ("against v2.12.1, 0
  incompatible change(s)"); the race run on the Linux host through
  `run-on-host --need linux --race` and on the macOS host through
  `run-heavy`; the Windows run through `run-on-host --need windows`; `make
  check-records markdownlint docs-check disclosure-check`. `code-reviewer`:
  for the coordinator.

### 2026-12-10, P5 (the typed form and the dots), pass 3: a deviation, approved by the owner's rulings

A third build pass is a deviation (rule 9). The owner approved it on
2026-12-10 through two rulings on the questions pass 2 left open, quoted by
option label in the MADR's A5: "Send it, as the Card does (Recommended)" and
"Leave the empty word out (Recommended)". Records first: the MADR's A5 (rows
T18 and T19, T4 and T9 amended: 147 rows, 0 open) and this PLAN's Amendment
A5, with the dated deviation. The pass builds those two and nothing else; no
file outside P5's list and the six A4 approved was touched, and no
`docs/README.md` row changes (no new record).

* **Built (`card/typed.go`):** `details()` appends a `CardDetails` event with
  `Shown` true before the details' `CardWrite` when the card has details, and
  none when it has none: the order and fields a `Card` gives for `?`
  (`engine.go`, `command`: the event, then `draw`), and, under
  `WithInputNotEchoed`, after the `\n` write A4.3 puts first. `promptText`
  collects next, prev and skip by ID and drops any word the catalogue maps to
  the empty string; `word` already refused one (a line is never empty there),
  and the English default is not substituted. A word of spaces is not treated
  as empty (it cannot be typed: lines are trimmed).
* **Not a question:** the record's K7 decides the cases that looked open.
  With no details a `Card` sends nothing, so `Typed` sends nothing and writes
  "no details"; `Shown` is true on every `?` because a `Typed` cannot hide the
  details; in an open field `?` is text (D7). Nothing the rulings and the
  record leave undecided came up.
* **Red** (`p5c-red.txt`, the code as pass 2 left it): `details_event` fails
  on its assertion (`typed_test.go:892: T18: ? 1 gave [{Kind:write Data:  first
  detail …}], want kinds [details write]`), and `empty_word` on its
  assertions (`typed_test.go:956: T19: skip: the prompt is not "answer (1-4,
  next, prev): ": "… answer (1-4, next, prev, ): "`, and the same for next,
  prev, all three, a lone card and a card with details: a prompt of `, ,` and
  `, )`). Green after the change: `go test -count=1 ./card/` exit 0.
* **Plants** (`p5c-plants-final.out`, through `run-heavy`, the host
  `plant.py` of go-shared on a scratch clone): "plants: 60 run, 60 caught, 0
  not caught": pass 2's 54 (PT9e, PA8d and PA8f re-anchored on the new
  `promptText`) and 6 new, with their first failure lines: PT18 (no event
  sent) `typed_test.go:892: T18: ? 1 gave [{Kind:write Data:  first detail …`;
  PT18b (an event with no details) `typed_test.go:913: T18: ? with no details
  gave [{Kind:details …} {Kind:write Data:no details …`; PT18c (`Shown`
  false) `typed_test.go:895: T18: the event is {Kind:details … Shown:false},
  want a Card's {Kind:details … Shown:true}`; PT18d (the event after the
  write, by a deferred append) `typed_test.go:892: T18: ? 1 gave
  [{Kind:write Data:  first detail …`; PT19 (the empty word named)
  `typed_test.go:956: T19: skip: the prompt is not "answer (1-4, next, prev):
  ": "… answer (1-4, next, prev, ): "`; PT19b (the English default acts)
  `typed_test.go:960: T19: skip: "skip" wrote "", want it not an answer under
  "answer (1-4, next, prev): "`. The first whole run caught 50 of 60: ten of
  pass 2's plants (PT2, PT4, PT4b, PT9, PT9d, PT9e, PT13, PT14, PT14b, PT15)
  also fail the new tests, which `plant.py` reports as "a failure is not the
  row's"; each own-test list was widened to the tests the mutant breaks
  (`p5c_fix_plants.py` in the scratch area, then the whole set once), as in
  pass 2.
* **Goldens:** none changed (`typed_list_*`, 24 files, untouched: no list
  golden shows a `?` or an empty word).
* **Docs, as rows:** `card/typed.go`: the `Typed` type comment, `details`,
  `word` and `promptText` say the event and the empty word; `card/event.go`:
  `CardDetails` says a `Typed` sends it, `Shown` true, before the write, and
  none with no details; `card/doc.go`: the `Typed` paragraph says it sends a
  `Card`'s events for the same input; `card/messages.go`: `MsgTypedNext`
  says an empty word for it, prev or skip is left out and not replaced;
  `docs/guides/defaults.md`: the typed form's row names the `CardDetails`
  event and the empty word; `docs/architecture.md` is not made false (its
  `card` row names no event behaviour), unchanged; the MADR's A5 and this
  PLAN's Amendment A5.
* **Gates:** `make pre-add-check FILES="…"` over the nine Go files (the
  session host) exit 0; `make apicheck` exit 0 ("against v2.12.1, 0
  incompatible change(s)"); `env GOMAXPROCS=2 go test -race -count=50
  ./card/ ./internal/textwrap/ ./glyph/` exit 0 on the Linux host through
  `run-on-host --need linux --race` and exit 0 on the macOS host through
  `run-heavy`; `go test -count=1 ./card/ ./glyph/ ./ask/...
  ./internal/textwrap/` exit 0 on the Windows host through `run-on-host
  --need windows`; `make markdownlint check-records docs-check
  disclosure-check` exit 0 (0 markdownlint issues; "71 record(s), 89 Markdown
  file(s), 0 error(s)"; `TestDefaultsInventory` ok; "0 finding(s)"); and
  `python3 -m tools.verify scan` exit 0 ("scan: clean (5 pattern(s))").
  `code-reviewer`: for the coordinator.

### 2026-12-10, P5 (the typed form and the dots), pass 4: past the pass budget, a failure of the record, approved by the owner

P5 has gone past rule 9's three passes: a failure of this record, which the
owner has been told, and the owner approved this pass on 2026-12-10 through
two rulings, quoted by option label in the MADR's A6: "Line break if a prompt
is open (Recommended)" ("Typed remembers that its last write left a prompt
open (cleared when a line is read) and writes '\n' first when Ask or a redraw
follows.") and "Pass 4, then confirm (Recommended)" ("A fresh builder fixes
the Ask case and all three Minors (spaces count as empty, within your ruling),
names go-shared's plant.py in PLAN rule 2 (the runner used since P1), then a
short delta confirmation."). Records first: the MADR's A6 (T13, T15, T16 and
T19 amended, A5.2 amended: 147 rows, 0 open) and this PLAN's Amendment A6 with
the dated deviation, and rule 2 now names `scripts/plant.py` of go-shared (at
`e4deec5`), which the delta review found is not `tools.verify mutate`. The
pass builds those and nothing else; no file outside P5's list and the six A4
approved was touched, and no `docs/README.md` row changes (no new record).

* **Built (`card/typed.go`):** a `Typed` field `asking`, set by every `write`
  (each ends in a prompt, and the cursor stays on its row), cleared by
  `HandleLine` before it reads the line; `render` writes `\n` first when it is
  set, so `Ask` after the field's prompt, or after `Start`, begins the card on
  a row of its own, and `Ask` after a line read writes none, echoed or under
  `WithInputNotEchoed` (T13). `unset(w)` (empty after `strings.TrimSpace`)
  replaces `w != ""` in `word` and `promptText`: a catalogue word of only
  spaces is left out of the prompt and never acts, nor its English default
  (N2, T19). `askRows` writes the space the prompt ended in only where the last
  row's width is less than the width (a width of 0 or less wraps nothing), so
  a wide glyph that fills the row takes no space, and the width 1 case is the
  same rule (N4, T16). `card/options.go`: the `Option` comment now says the
  comment on `Typed` names the options it acts on (N3), the smaller true change.
* **Red** (`p5d-red.txt`, the code as pass 3 left it, the tests changed
  first): `ask` fails on its assertions (`typed_test.go:754: T13: Ask after
  Start wrote "Decision · 1 of 4 …", want a line break and what Start wrote`,
  and :757, :763, :772, :790 for the width 40, the open field, not an answer
  and the not-echoed field); `screen` (`typed_test.go:664: T15: cooked 24
  after Ask: the screen shows …` and the cursor at row 22, want 21, at 24
  cells, raw and cooked, both contents); `fits`
  (`typed_test.go:704: tuitest: line 93 is 3 cells wide, over 2: "： "`, and
  line 16 is 42 cells wide, over 40: "Other…: Decision …" for `Ask`); and
  `empty_word` (`typed_test.go:1037: T19: spaces: "next" wrote "not an
  answer\nanswer (1-4, , prev, ): ", want it not an answer under "answer
  (1-4, prev): "`, and the tab and all-spaces cases). Green after the change:
  `go test -count=1 ./card/` exit 0 (`p5d-green2.txt`).
* **Plants** (`p5d-plants2.out`, through `run-heavy`, go-shared's `plant.py`
  on a scratch clone, whole set once): "plants: 65 run, 65 caught, 0 not
  caught": pass 3's 60 and 5 new. Seven of the 60 were re-anchored on the new
  code (PT9d, PT15, PT16c, PT19, PT19b, PA8d and PA8f: `unset`, `room`), and
  the first whole run caught 62 of 65 for three reasons in the plants, not the
  code: PT1d's wanted text "cells wide" is gone (the mutant, `iw--` removed,
  no longer overflows by a space, since the space is not written where no cell
  is left; the goldens catch it, `typed_test.go:143: tuitest:
  typed_list_decision color.utf8.24: line 10 differs`, so its want is
  "differs"); PT2's list gains `TestTyped/screen`, whose new field-offer
  assertion also fails on that mutant; PT16c's mutant, with `room` unused,
  did not compile, and is now `&& (room || true)`. First failure lines of the
  new ones: PT13d (no break) `typed_test.go:754: T13: Ask after Start wrote
  "Decision · 1 of 4 …", want a line break and what Start wrote`; PT13e (the
  memory not cleared by a line) `typed_test.go:779: T13: Ask after next
  wrote "\nDecision · 1 of 4 …", want "Decision · 1 of 4 …`; PT15b (`\r` for
  `\n`) caught first on `typed_test.go:754` (own list widened to the ask, screen and
  fits tests, as the mutant breaks all three); run alone on the screen test in
  the kept clone it fails `typed_test.go:664: T15: cooked 24 after Ask: the
  screen shows …`; PT16d (the old width-1 rule) `typed_test.go:704: tuitest:
  line 93 is 3 cells wide, over 2: "： "`; PT19c (spaces not empty)
  `typed_test.go:1033: T19: spaces: the prompt is not "answer (1-4, prev): ":
  "… answer (1-4, , prev, ): "`; PT16c now `typed_test.go:690: tuitest: line
  147 is 2 cells wide, over 1: ": "`. Widened own-test lists as in passes 2
  and 3 let a plant be caught by a neighbour test; PT15b's own screen test was
  run alone for that reason.
* **Goldens:** none changed (`typed_list_*`, 24 files, untouched).
* **Docs, as rows:** `card/typed.go`: the `Typed` type comment, `Ask`,
  `askRows`, `word`, `unset`, `promptText` and `write` say the open prompt, the
  line break and the empty word; `card/options.go`: the `Option` comment (N3);
  `docs/guides/defaults.md`: the typed form's row lists `WithoutEcho` among
  the screen options it ignores; `card/doc.go` and `docs/architecture.md` are
  not made false, unchanged; the MADR's A6 and this PLAN's Amendment A6 and
  rule 2.
* **Gates:** `make pre-add-check FILES="…"` over the nine Go files (the
  session host) exit 0 (`p5d-preadd.txt`); `make apicheck` exit 0 ("against
  v2.12.1, 0 incompatible change(s)", `p5d-apicheck.txt`); `env GOMAXPROCS=2 go
  test -race -count=50 ./card/ ./internal/textwrap/ ./glyph/` exit 0 on the
  Linux host through `run-on-host --need linux --race` (`p5d-race-linux.txt`)
  and exit 0 on the macOS host through `run-heavy` (`p5d-race-mac.txt`);
  `go test -count=1 ./card/ ./glyph/ ./ask/... ./internal/textwrap/` exit 0 on
  the Windows host through `run-on-host --need windows` (`p5d-windows.txt`);
  `make markdownlint check-records docs-check disclosure-check` exit 0 (0
  markdownlint issues; "71 record(s), 89 Markdown file(s), 0 error(s)";
  `TestDefaultsInventory` ok; "0 finding(s)", `p5d-docs-gates2.txt`, run after
  the last record edit); and `python3 -m tools.verify scan` exit 0 ("scan:
  clean (5 pattern(s))"). `code-reviewer`, the short delta confirmation
  (2026-12-10): APPROVE, no blocking answer. Its three wording follow-ups
  (PT15b's row text, T15's fixtures in A6.1, and this log's name) were fixed in
  the records before the commit.

* 2026-12-11 pointer: the `card` package from Phase 6 has failed CI `make
  modernize` since `14e6568`; fixed under
  `0033-PLAN-raise-go-line-to-1-27-5.md` (deviation of 2026-12-11).
