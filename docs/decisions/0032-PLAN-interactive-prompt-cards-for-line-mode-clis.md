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
   scratch copy (`python3 -m tools.verify mutate`) or a scratch export of
   the commit before the phase; the working tree is never dirtied for it.
   The failure line is quoted in the execution record.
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
  `Words("a ́c") = [{a 1} {c 1}], want [{a ́c 1}]`; PE5f (the cleaning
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
  written as the Go escape `️` in the source (the first writing held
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
