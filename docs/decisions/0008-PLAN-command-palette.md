---
status: in-progress
date: 2026-10-19
associated-madr: "0008-MADR-command-palette.md"
---
# Implement the command palette and the fuzzy matcher

Associated MADR: [0008-MADR-command-palette.md](0008-MADR-command-palette.md)

**Revision, 2026-10-02.** The owner answered the MADR's Q1–Q4, each with
the recommendation, and the MADR is `accepted`. Only Step 1 changed. This
PLAN is still `proposed`, because execution is not yet approved.

**Revision, 2026-10-11, for MADR amendments A2 and A3.** Nothing had run.
The steps are rewritten against the tree at `a0537d3`, after 0006 and
0007, and against A3's recommended answers to Q5–Q7:

* A2's names, and A3's, replace the MADR's first ones throughout.
* A new Step 2 makes the `workspace` and `glyph` additions A3 items 1–3
  and 8 need, before any palette code. The old Steps 2–8 are now Steps
  3–9.
* The old Step 5's `DefaultKeyMap` and `palette` context are replaced by
  A3 item 1: `palette.DefaultRules`, the `kind:picker` scope, and commands
  the `Picker` consumes.
* The Rules for every step take 0007-PLAN's current gates.
* Step 2's generic-method probe ran on 2026-10-11 (A3, facts), so the old
  Step 2's probe and fallback are gone.
* If the owner answers Q5, Q6 or Q7 otherwise, Steps 2, 6 and 7 are
  amended before Step 2 starts. *Later on 2026-10-11:* the owner answered
  each with the recommendation, and approved execution ("committed,
  proceed").

## Goal

Ship `fuzzy` and `palette`, so that a program finds and runs any command,
file, pane, theme or other item from one overlay, and drives slash and
`@path` completion with the same engine, with keys that the program's one
keymap binds and that run in the order they were pressed.

Done means every item under Verification holds, CI is green on the pushed
tree, `v0.13.0` is tagged by the owner, and the consumer smoke test
passes.

## Scope

### Facts re-read before execution (2026-10-11)

MADR A3's table is the full list, read on `a0537d3`. The ones a step rests
on directly:

| Fact | Step |
| :--- | :--- |
| `workspace.run` sends any matched command that is not its own as `RequestMsg`; `deliver` sends an unmatched key to the modal overlay or the focused pane | 2, 6 |
| A non-modal overlay's `KeyContexts` are not on `KeyPath`; its `overlay:<id>` is | 2, 7 |
| `updateOverlay(i)` writes the slot after the pane's `Update`, so an overlay cannot `Pop` itself | 2 |
| No accessor for the workspace's theme or keymap; `WidthMethod()` exists | 2, 6 |
| Bubble Tea runs each command in its own goroutine; measured reordering of 94–169 in 2000 | 2, 6 |
| Generic methods compile and lint on Go 1.27.2 | 3 |
| `command.Params`, `Registry.Dispatch` (from `Update`), `Available(ctx, SurfacePalette)`, `OriginPalette` | 7, 8 |
| `keymap.Keymap.Shortcut`, `Binding.When`, `keymap.Default` | 6 |
| `glyph.Set` has no prompt or mask glyph | 2 |
| `make fuzz` finds new fuzz targets itself | 3, 4, 8 |

### In scope

| Step | Paths | What |
| :--- | :--- | :--- |
| 1 | `docs/decisions/0008-*`, `docs/decisions/0007-MADR-keymap-engine.md`, `docs/README.md`, `docs/glossary.md` | accept A3; this PLAN `in-progress`; 0007's pointer; the glossary |
| 2 | `workspace/bindings.go`, `workspace/overlay.go`, `workspace/workspace.go`, `glyph/` and tests | `CommandConsumer`, `CommandMsg`, `Close`, `Theme()`, `Bindings()`; `glyph.Set.Prompt` and `Mask` |
| 3 | `fuzzy/` (matcher) and `internal/conformance/enums_test.go` | graphemes, folding, grades, scoring, `Rank`, `RankContext`, `Cells` |
| 4 | `fuzzy/` (index) | trigram index, recall fixture |
| 5 | `palette/` (engine) | providers, availability, generations, streaming, de-duplication |
| 6 | `palette/` (pane and keys) | `Picker`, overlay, rendering, `DefaultRules`, consumed commands, mouse, goldens |
| 7 | `palette/` (providers and completion) | `FromRegistry`, `Recents`, `Static`, `Panes`, `Files`, `WithoutInput` |
| 8 | `palette/` (arguments and recents) | argument stage from `command.Params`, `Frecency` |
| 8a | `palette/frecency.go`, `frecency_test.go`, `picker.go`, `options.go`, `engine.go`, `engine_test.go`, `doc.go`, `example_test.go` (new); `fuzzy/index.go`, `fuzzy/example_test.go` (new) | *(2026-10-19, D10)* 0019-MADR D1.1: the examples, a zero `Frecency` ready to use, stated contracts, named errors, `WithLogger(*slog.Logger)` |
| 9 | `README.md`, `docs/`, `docs/guides/command-palette.md` | documentation, release `v0.13.0`, close-out |

No module is added. `fuzzy` uses the standard library and `x/ansi`.
`palette` uses `bubbletea`, `bubbles/textinput`, `lipgloss`, `x/ansi`,
and this repository's `workspace`, `command`, `when`, `keymap`, `theme`,
`glyph`, `fuzzy` and `internal/sanitize`, `internal/enum`.

### Out of scope

* A `.gitignore` reader (MADR Q4). `FSWalker` takes a `PathFilter`.
* A Unicode normaliser. `Normalizer` is a hook only.
* A top-centred overlay anchor (MADR §7). It needs a workspace record.
* Parameters outside A3 item 5's types, which fall through to
  `SelectedMsg`.
* The reordering of a program's own key commands through `RequestMsg`
  (A3 item 1, "Found, not decided here"). It is 0007's routing, for a
  record of its own.
* A key help footer for the picker. `Picker` is not a `KeyMapper`.
* Any change in pi-go.
* `git push` and tags, which are the owner's.

## Prerequisites

* [0006-PLAN-command-registry.md](0006-PLAN-command-registry.md) and
  [0007-PLAN-keymap-engine.md](0007-PLAN-keymap-engine.md) are complete
  (`docs/README.md`), and `v0.12.0` is tagged. Met on 2026-10-11.
* `a0537d3`, 0007's close-out, is pushed, so `make apicheck` compares with
  `v0.12.0` and `scripts/apicheck.allow` is empty. The agent checks both
  before Step 2.
* The owner has answered Q5–Q7 of MADR A3.

## Rules for every step

1. **Order.** Each step's packages compile, pass their tests and pass the
   gates before the next step starts.
2. **Mutation proofs.** Each step names mutations of its key invariants.
   Each is applied to a scratch copy, never the tree, and must make a named
   test fail. A mutation that survives, or does not compile, is replaced
   and recorded. The record quotes each failure line.
3. **Checks per step,** with output to a scratch file and the exit status
   captured before any filter:
   * `make pre-add-check FILES=…` on the step's Go files;
   * `make lint`;
   * the cross `go vet` for `freebsd/amd64`, `openbsd/amd64` and
     `linux/386`, with `CGO_ENABLED=0`;
   * `go test -race -count=1 ./...`, `go test -shuffle=on -count=2 ./...`,
     `LC_ALL=C go test ./...`, and the tests in workspace mode;
   * `go mod tidy -diff`, `make vuln`, `make apicheck`, `make examples`
     and `make release-check`;
   * CI's other checks: `shellcheck`, `markdownlint-cli2`, `actionlint`,
     and the Python scripts' tests (`scripts/*_test.py`);
   * the Windows test host, on a scratch copy with its index synced to the
     tree; and, where the step's tests are slow or racy, the idle Linux
     host the owner named, under `-race`.
   * `make apicheck` must report no incompatible change: every change in
     this PLAN is an addition.

   *2026-10-15, for
   [0018-MADR-python-verification-tools.md](0018-MADR-python-verification-tools.md)
   A2:* these checks are met by `python3 -m tools.verify gates`'s default
   list, which runs each check once. `release-check` covers
   `pre-add-check`, `make lint`'s golangci-lint, `go mod tidy -diff`,
   workspace mode, the modules check, `make apicheck` and `make examples`;
   `modernize` covers the rest of `make lint`. The gates that repeat them
   are run by name, with `--only`, when a step needs one alone.
4. **Conventions.** Every package follows AGENTS.md's TUI and API
   conventions. In particular: nothing writes to `os.Stdout` or
   `os.Stderr`, sets the alternate screen, installs a signal handler,
   reads the environment, exits or starts a process; every glyph comes
   from `glyph`; widths are cells in the workspace's method; options are
   opaque; enums go through `internal/enum`; each package ends its
   documentation with its stability line.
5. **Identifiers.** The identifier scan runs before each handoff, over the
   step's diff: no hostname, account name, org-internal path or
   real-machine absolute path.
6. **Commit.** One commit per step, made by the owner. At the end of each
   step the agent stops with the gates passed and the step's evidence in
   the execution record, and stages and commits nothing. The owner commits
   with `git commit --no-edit` and pushes. (2026-10-02: the org rules
   forbid agent commits to `main`, and the owner chose this over a
   `feature/` branch.)
7. **Deviations.** A finding outside a step stops the work: the agent
   offers resolutions, and records the owner's choice as a dated entry
   here, and in the MADR when a decision or fact changes, before going on.

## Implementation Steps

### Step 1: records

* The owner's answers to Q5–Q7 go into MADR A3, which becomes `accepted`;
  a departure from a recommendation amends A3 and this PLAN first.
* This PLAN becomes `in-progress`; `docs/README.md`'s rows follow.
* [0007-MADR-keymap-engine.md](0007-MADR-keymap-engine.md) gains A12, a
  pointer only: A11 item 1 is extended by 0008-MADR A3 item 1.
* `docs/glossary.md`:
  * "Names the planned records must not take" records A3's renames
    (`Commands` provider → `FromRegistry`, `AsCompletion` →
    `WithoutInput`) and that `RegistryOption` is `command`'s;
  * `Grade`, `Hit`, `Picker`, `Availability`, `Frecency`, `Input` and
    `CommandMsg` are entered when their steps build them, in those steps.
* Records only: no source, test, CI or configuration change in this
  commit.

### Step 2: the workspace and glyph additions

* **`workspace`** (A3 items 1–3):
  * `CommandConsumer` and `CommandMsg`;
  * `run`: a matched command that is not the workspace's own is offered
    to the modal overlay alone, or else to the open overlays top first,
    then the focused pane; the first consumer is sent `CommandMsg` through
    `updateOverlay` or `Send`; with none, `RequestMsg` as today. The
    `EscConsumer` case is unchanged;
  * `Close(id string) tea.Msg`, handled in `Update` like `Pop` for that
    overlay, and a no-op for an ID not open;
  * `(*Workspace).Theme() theme.Theme` and
    `(*Workspace).Bindings() *keymap.Keymap`.
* **`glyph`** (A3 item 8): `Set.Prompt` and `Set.Mask`, in `Unicode()`,
  `ASCII()` and every tier, each one cell under `ansi.WcWidth` and
  `ansi.GraphemeWidth`.
* **Tests:**
  * a modal overlay that consumes `x.y` gets `CommandMsg` for a key bound
    to `x.y`, with `OriginKey` and the workspace's `WhenContext`, and no
    `RequestMsg` is returned;
  * with no modal overlay: a non-modal overlay that consumes beats the
    focused pane; the top overlay beats a lower one; a focused pane that
    consumes gets it; none consuming gives `RequestMsg`;
  * a modal overlay that does not consume: `RequestMsg`, and the focused
    pane underneath is not offered;
  * **order:** the consumer holds each `CommandMsg` when `Update`
    returns, before any command it returned runs; ten such keys reach it
    in the order they were sent;
  * the workspace's own commands are still run first, and `esc` still
    reaches an `EscConsumer`;
  * `Close` closes the named overlay and sends `Pop`'s focus messages;
    `Close` of an ID not open changes nothing; `Close` returned from an
    overlay's own `Update` leaves the other overlays intact;
  * `Theme()` follows `SetTheme` and a `tea.BackgroundColorMsg`;
    `Bindings()` follows `SetBindings`, and is `DefaultRules`' keymap by
    default;
  * every existing workspace golden and key test passes unchanged;
  * `glyph`: `Prompt` and `Mask` are one cell in both methods, non-empty,
    and ASCII in `ASCII()`; the glyph table test covers them.
* **Mutations:**
  * the offer skips overlays and goes to the focused pane only;
  * the modal overlay's refusal falls through to the pane beneath;
  * `CommandMsg` is sent as a command, not delivered at once (the order
    test);
  * `Close` closes the top overlay whatever the ID;
  * `Mask` is two cells in `Unicode()`.

### Step 3: `fuzzy`, the matcher

* MADR §2 with A2 and A3: `Matcher`, `NewMatcher` and `Option` (`WithCase`,
  `WithNormalizer`, `WithDelimiters`, `WithExtended`, `WithMaxAlign`),
  `CaseMode`, `Normalizer` and `NormalizerFunc`, `Score`, `Grade`, `Match`,
  `Range`, `Rank[T]`, `RankContext[T]`, `Ranked[T]`, `CellRange`, `Cells`.
  The query is matched on its first 256 graphemes (A3 item 10).
* `Grade` and `CaseMode` through `internal/enum`, and in
  `internal/conformance/enums_test.go`'s table.
* **Tests:**
  * a table pins grade and order for command titles, paths, camelCase,
    digits, Cyrillic, CJK, combining marks and ZWJ emoji;
  * `Smart` case: a query with an upper-case letter is case-sensitive;
  * the ASCII and the grapheme paths agree on every ASCII case;
  * properties over random strings: ranges lie on grapheme boundaries,
    inside the candidate, in order, and spell the query under folding;
    `Score` and `Match` agree on grade and value; ranking is total and
    stable;
  * the `boost` never lifts a hit above a better grade, or above one
    consecutive-match bonus;
  * extended syntax: AND terms, `'exact`, `^prefix`, `suffix$`, `!not`;
    without `WithExtended`, a space is a character;
  * `WithNormalizer` folds through the hook, and `NormalizerFunc` adapts a
    function;
  * a 10 000-grapheme query matches as its first 256;
  * `RankContext` returns `ctx.Err()` promptly once cancelled;
  * `Cells` gives the same ranges as `ansi.Cut` under both width methods;
    *2026-10-12 (D1, MADR A4):* as `ansi.Cut` under `GraphemeWidth`, and
    ~~as `m.TruncateLeft(m.Truncate(s, end, ""), start, "")`~~ under
    `WcWidth`, whose `Cut` ignores its left edge upstream, as
    `internal/sanitize`'s `Truncate` cuts: `Truncate(s, b)` less its prefix
    `Truncate(s, a)` (D1, second answer);
  * `FuzzMatch` finds no panic and no out-of-range range, and `make fuzz`
    picks it up.
* **Benchmarks** (`b.Loop`): `Score` on ASCII reports 0 allocations;
  ranking 10 000 titles is measured and recorded.
* **Mutations:**
  * grades are ignored in the order;
  * a range ends inside a grapheme;
  * the boundary bonus is dropped;
  * ties are broken by map order;
  * `Smart` case is always insensitive;
  * the 256-grapheme cap is removed (the long-query test's time bound).

### Step 4: `fuzzy`, the index

* MADR §3 with A2: `Index`, `NewIndex`, `IndexOption` (`WithMinOverlap`,
  `WithMaxCandidates`), `Update`, `Len`, `At`, `Candidates`.
* **Tests:**
  * an exact or prefix match is never dropped by the index;
  * one-, two- and four-grapheme queries follow toad's three strategies;
  * `Update` leaves the old index unchanged, and both are read from many
    goroutines under `-race`;
  * a fixture corpus of 20 000 synthetic paths records the index's recall
    against a full scan, for the execution record;
  * `FuzzIndex` finds no panic.
* **Benchmarks:** building the index and querying 100 000 paths, recorded.
* **Mutations:**
  * the overlap threshold is ignored;
  * padding is dropped, so prefixes lose their trigrams;
  * `Update` changes the receiver.

### Step 5: `palette`, the engine

* MADR §4 with A2 and A3: `Provider` and its optional `Discoverer`,
  `Starter`, `Stopper`, `Prefixed` and `Debouncer`; `Input` (`Text`,
  `Matcher`, `WhenContext`); `Hit` (`ID`, `Text`, `Ranges`, `Score`,
  `Group`, `Help`, `Hint`, `Command`, `Danger`, `Disabled`, `Params`,
  `Run func(jsontext.Value) tea.Cmd`); `Availability`; `Grouping` through
  `internal/enum` and the conformance table; the generation counter, the
  drain command, the top-k merge under `WithLimit` (default 200),
  de-duplication by `ID`, contained failures, and `WithLogger`.
* The engine is internal to the `Picker`, which Step 6 makes; this step
  tests it through an unexported seam and fake providers.
* **Tests, with fake providers inside `testing/synctest`:**
  * a slow provider's hits for an old query never appear after a new
    keystroke;
  * hits arrive in batches of at most 64 or one frame;
  * a provider that errors or panics shows one muted row naming it; its
    error reaches the `slog.Handler` and not the screen; the others
    finish;
  * **leaks:** after a search is cancelled, and after the picker closes,
    `synctest.Test` returns, so no goroutine of the bubble is left
    blocked; ~~the `goroutineleak` profile, taken at the bubble's end,
    reports none;~~ *2026-10-18 (D2, MADR A5):* the profile cannot see a
    goroutine in a bubble, so a test outside any bubble, on the real
    clock, cancels a search and closes the picker, and the profile then
    holds no goroutine of the palette;
  * availability follows `when` expressions against the context at open,
    a prefix restricts the query to its provider, and `?` lists the
    prefixes;
  * debounce delays a provider's search, and the next keystroke cancels
    it;
  * two hits with one `ID` keep the better score;
  * the top-k never holds more than the limit.
* **Mutations:**
  * the generation check is removed;
  * the context is not cancelled on a new keystroke;
  * a provider panic is not recovered;
  * de-duplication keeps the first hit;
  * the drain loop ignores the 64-hit bound.

### Step 6: `palette`, the pane and its keys

*2026-10-12 (D1, MADR A4 item 2):* `lipgloss.StyleRanges` cuts in grapheme
width whatever the workspace measures with. Where the palette cuts a
highlighted row is decided by an amendment of MADR A4 item 2 before this
step starts, and this step is amended to match. *2026-10-18:* decided,
option (a) (the owner, "option a, proceed"); the highlights bullet and
the tests below are amended to match.

* MADR §7 with A3 items 1–4, 9, 11 and 12:
  * `NewPicker(w, opts...)`, `Register`, `Open(...OverlayOption)`
    (`WithID`, `WithAnchor`, `WithSize`), capturing `w.KeyPath()` and
    `w.WhenContext()` before it pushes;
  * the `Picker` as a `workspace.Pane`, `KeyContexter` (`kind:picker`),
    `CommandConsumer`, `EscConsumer` and `Cursorer`;
  * the `textinput.Model` held directly, with `Prompt` and the placeholder
    from `glyph` and the options;
  * the results window, help line and count, ~~highlights with `fuzzy.Cells`
    and `lipgloss.StyleRanges` in `w.WidthMethod()`,~~ *(2026-10-18, MADR
    A4 item 2 (a):* highlights styled on the bytes of each `fuzzy.Range`,
    after the row is truncated and its ranges clipped to the bytes the cut
    kept; no `fuzzy.Cells` or `lipgloss.StyleRanges`*)*, the selected-row
    marker, danger badges, `Disabled` rows, truncation with `Ellipsis`
    through `internal/sanitize`'s `Truncate` in `w.WidthMethod()`;
  * `sanitize.Line` on every hit's text fields and provider names;
  * hints from `w.Bindings().Shortcut` for drawn rows with a `Command` and
    no `Hint`;
  * `DefaultRules()`, the navigation commands consumed, and
    `OpenCommand`;
  * accept: `Hit.Run(args)` on the loop, ~~the recents record,~~ and
    `workspace.Close`; a disabled hit shows its reason and does not run;
    *(2026-10-18, D4: the recents record moves to Step 8, with
    `Frecency`; until Step 8's argument stage, `Run` is called with nil)*;
  * the mouse: the wheel scrolls, a click runs a row.
* **Tests, through a real `workspace.Workspace` with
  `workspace.DefaultRules()` and `palette.DefaultRules()`:**
  * `ctrl+p` comes back as `RequestMsg` for `palette.open`; dispatching
    `OpenCommand`'s command opens the picker; with a non-picker modal
    overlay open, `ctrl+p` is not matched (`!workspace.modal`);
  * inside the picker, `ctrl+p` and `ctrl+n` move, and reach no
    `RequestMsg`; `up`, `down`, `pgup`, `pgdown`, `tab` and `enter` do
    what MADR §7 says; printable keys reach the input;
  * **order:** "down, down, enter" in one burst runs the third row;
  * `esc` clears a non-empty query, then closes;
  * a user binding in `kind:picker` rebinds a move, and the default key
    no longer moves;
  * without `palette.DefaultRules()`, `down` reaches the input, and the
    selection stays;
  * the theme follows a `tea.BackgroundColorMsg` without reopening;
  * a hit text with an ESC sequence and a newline draws as one row of its
    visible text;
  * the hint is the key from the path at open, and follows `SetBindings`;
  * only visible rows are matched for ranges;
  * *(2026-10-18, MADR A4 item 2 (a))* under `WcWidth` and under
    `GraphemeWidth`, a row with a ZWJ family before the match draws the
    match, and only the match, highlighted; a match in the truncated part
    of a row is not highlighted;
  * the cursor is the input's, offset into the overlay;
  * the wheel scrolls, and a click runs the row under it.
* **Golden frames** across the matrix {colour, no colour} × {UTF-8,
  ASCII} at 60 and 100 columns, measured with `tuitest.Fits`: an empty
  query with recents, a query with highlights, a truncated highlight, a
  danger badge, a disabled row, a provider error row, "still searching",
  and a hint.
* **Mutations:**
  * the selected row loses its glyph marker;
  * highlights use rune indexes;
  * `esc` closes with a non-empty query;
  * truncation counts bytes;
  * `ConsumesCommand` returns false (the in-picker `ctrl+p` test);
  * `sanitize.Line` is skipped (the ESC-sequence test);
  * the hint uses the overlay's path, not the one at open.

### Step 7: built-in providers and completion mode

* MADR §5 with A3 items 4–6:
  * `FromRegistry(reg)`: `Available(ctx, command.SurfacePalette)`; matches
    the title, `Category: Title`, the slash name and the aliases, keeping
    the best; sets `Command`, `Danger` and `Params`; its `Run` calls
    `Dispatch` with `Origin: command.OriginPalette`;
  * ~~`Recents`,~~ `Static` with `Item`, `Panes(w)`; *(2026-10-18:
    `Recents` moves to Step 8 with `Frecency` (D6); `Panes(w)` is an
    `Opener`, the capability MADR A8 adds, which the engine calls on the
    loop when the palette opens (D7))*;
  * `Files(walk, opts...)` with `FileOption` (`WithIndexAbove`,
    `WithMaxFiles`), `Walker`, `WalkerFunc`, `FSWalker`, `PathFilter`,
    `PathFilterFunc`;
  * `WithoutInput()`, `SetQuery`, `SelectedMsg`, and the
    `overlay:completion` bindings.
* **Tests:**
  * `FromRegistry` hides commands whose `when` fails at open, and commands
    not offered on `SurfacePalette`; matches aliases and slash names;
    carries `Danger` and `Params`;
  * running a command hit sends a `ResultMsg` whose request has
    `OriginPalette`; a `Prompt` command's `PromptMsg` reaches the program;
    ~~a `Destructive` command goes through the registry's gate;~~
    *(2026-10-18, D8)* a `Destructive` command runs under the registry's
    policy: through `Dispatch`, its `ResultMsg` with `OriginPalette` and
    the registry's auditor recording it, and, as 0006's policy decides for
    the palette, without asking the gate;
  * `Files` over an `fstest.MapFS` uses the index above its threshold and
    a full scan below it, honours `PathFilter`, ranks by crush's tiers,
    and stops at `WithMaxFiles` with its row;
  * `Panes` focuses the chosen pane and shows a hidden one;
  * *(2026-10-18, D7)* an `Opener`'s `Open` runs on the loop, once per
    opening, with the opening's when context, before its first search;
    `Panes` lists what it recorded there, and a pane added after the
    opening appears at the next;
  * completion mode is non-modal: other keys reach the focused editor
    pane; `down` and `tab` in `overlay:completion` move and accept;
    accepting sends `SelectedMsg` and closes the overlay; the editor's
    own `enter` binding is shadowed only while the pop-up is open.
* **Mutations:**
  * `FromRegistry` ignores `when`;
  * `FromRegistry` dispatches with `OriginKey`;
  * `FSWalker` ignores `PathFilter`;
  * completion mode is modal;
  * `WithMaxFiles` is ignored;
  * *(2026-10-18, D7)* the engine does not call `Open`;
  * *(2026-10-18, D8)* `FromRegistry` runs the handler itself, not
    through `Dispatch`.

### Step 8: arguments and recents

* MADR §6 with A3 items 5, 7 and 10: the argument stage from
  `command.Params`; `Frecency`, `NewFrecency`, `FrecencyOption`
  (`WithHalfLife`, `WithMaxEntries`), `Record`, `Score`, `WriteTo`,
  `ReadFrom`, and `ErrRecentsVersion`.
* *(2026-10-18, D4, moved here from Step 6)* `WithRecents(*Frecency)`,
  and the `Picker` recording an accepted hit's ID in it; a test that
  accepting a hit records its ID, and that a hit not accepted is not
  recorded; the mutation "accept does not record".
* *(2026-10-18, D6, moved here from Step 7)* `Recents(f *Frecency, inner
  Provider)`: for an empty query, the recently and frequently used hits
  first; for a typed one, a boost. Tests: an empty query lists by
  frecency; a typed query's recent hit wins a near-tie and not a clearly
  better match. Mutation: the boost is unbounded.
* **Tests:**
  * a command with string, integer, boolean and enum parameters is
    prompted in order; `Required` and `Default` hold; a bad integer, and
    one outside `Min` and `Max`, are refused with the reason in the help
    line; it runs with the collected JSON object;
  * a `Hidden` parameter is skipped; a `Secret` one is drawn with the
    `Mask` glyph, and its value appears in no golden, log line or
    recents entry;
  * an `array` or `object` parameter~~, and a `Params` error,~~ falls
    through to `SelectedMsg` with no arguments, and nothing runs
    *(2026-10-18, D9: a `Params` error cannot reach the picker; MADR A9)*;
  * frecency decays with the half-life under `synctest`'s clock;
    `WithMaxEntries` evicts the lowest; recents boost but do not overturn
    a better grade;
  * a JSON round trip is exact; an unknown member, an unknown version
    (`errors.Is(err, ErrRecentsVersion)`), input over 1 MiB and an ID over
    1024 bytes are refused;
  * `FuzzFrecencyRead` finds no panic, and a successful read always
    writes back what it read.
* **Mutations:**
  * the half-life is ignored;
  * `Required` is not enforced;
  * an unknown version is accepted;
  * the 1 MiB limit is removed;
  * a secret value is drawn unmasked;
  * *(2026-10-18, D9)* an `object` parameter is prompted for instead of
    falling through.

### Step 8a: the library practices in `palette` and `fuzzy`

*(2026-10-19, D10.)* The `palette` and `fuzzy` items of
[0019-MADR-go-library-api-practices.md](0019-MADR-go-library-api-practices.md)
D1.1, built before Step 9 so that `v0.13.0` ships them, and before
[0019-PLAN-go-library-api-practices.md](0019-PLAN-go-library-api-practices.md)
Step 7, whose conformance checks need them. That PLAN's Step 2 holds the
exact edits, the two example files, the test, the mutations and the
commands, and this step runs it; the record is written here.

* **MADR A10:** `WithLogger(l *slog.Logger)`; a nil `l` logs nothing.
* **0019-MADR D2:** `ExamplePicker` (`palette/example_test.go`) and
  `ExampleMatcher_Rank` (`fuzzy/example_test.go`), moved from Step 9, each
  run with an `// Output:` comment.
* **0019-MADR D3, D4:** a zero `Frecency` is ready to use, and its doc
  says so; `Picker` says its zero value is not usable and that it is not
  safe for concurrent use.
* **0019-MADR D5:** `Frecency.WriteTo` names its errors; `NewIndex` and
  `Index.Update` their panic beyond `math.MaxInt32` candidates.
* **0019-MADR D10:** `opening` and `search` say why they keep a context.
* **Test:** `TestFrecencyZeroValue`.
* **Mutations:** a zero `Frecency`'s half-life, map or maximum not
  defaulted; the logger `WithLogger` gives is dropped; a nil logger is
  written to; `ExamplePicker` sees no items; `ExampleMatcher_Rank` ranks
  worst first.

### Step 9: documentation, the release and the close-out

* **`docs/guides/command-palette.md`:** opening the palette and binding
  its keys (`palette.DefaultRules`, `OpenCommand`, one keymap); writing a
  provider and its availability; prefixes; completion pop-ups and their
  ID; persisting recents; the file provider and its `fs.FS`; what
  `CommandConsumer` lets any pane do.
* ~~**Examples,** compiled and run: `ExamplePicker` and
  `ExampleMatcher_Rank`.~~ *(2026-10-19, D10: moved to Step 8a.)*
* *(2026-10-19, D10)* **Waits for**
  [0019-PLAN-go-library-api-practices.md](0019-PLAN-go-library-api-practices.md)
  to be complete. The release notes and `docs/guides/migrating.md` list its
  changes beside this PLAN's: the stated contracts, the new examples, the
  named errors, `palette.WithLogger(*slog.Logger)`, a zero `Frecency` that
  works, `keymap.LoadError.Error` with no `Err`, and the conformance
  checks. Each is an addition, or a change to an unreleased package, so
  "additions only" still holds.
* **Docs tree:** `docs/architecture.md` gains both packages and their
  imports; `docs/guides/building-workspaces.md` gains `CommandConsumer`,
  `Close`, `Theme` and `Bindings`; `docs/glossary.md` its final entries;
  `docs/README.md` rows; README Status.
* **The release, `v0.13.0`,** as 0007-PLAN's Steps 8 and 12 ran:
  * `docs/guides/migrating.md` gains "Migrating to `v0.13.0`": additions
    only;
  * release notes in the execution record;
  * the disclosure guard over the outgoing commits, then the owner's push;
  * CI green on `main`, then the owner's annotated tag, and CI green on
    the tag;
  * the consumer smoke test, in a scratch module outside the repository
    with `GOWORK` empty: `go get` the tag from the proxy, build a program
    that opens the palette over a registry and runs a command through it,
    under staticcheck, with a negative control seen to fail.
* This PLAN becomes `complete`, and its `docs/README.md` row says so.

## Verification

* Every step's mutations are killed, each failure quoted in the record.
* On the macOS development host and the Windows test host, all pass:
  * `make pre-add-check`, `make lint`, `make vuln`, `make apicheck`,
    `make examples` and `make release-check`;
  * `go test -race -count=1 ./...`, `go test -shuffle=on -count=2 ./...`,
    `LC_ALL=C go test ./...`, and the tests in workspace mode;
  * the cross `go vet` for `freebsd/amd64`, `openbsd/amd64` and
    `linux/386`;
  * `make fuzz`.
* `go mod tidy -diff` is clean, and `go.mod` gains no requirement.
* `make apicheck` reports no incompatible change against `v0.12.0`, and
  `scripts/apicheck.allow` stays empty.
* `internal/conformance` passes for `fuzzy` and `palette`: enums, names,
  options, stability lines, and no output, environment, exit or process.
* No default binding in `palette` is `ctrl+c`.
* The benchmarks and the index's recall are in the execution record.
* The identifier scan finds nothing.
* After the owner's push, CI is green on all three operating systems.

## Rollout and Rollback

* **Rollout.** The owner pushes Steps 1–9 and tags `v0.13.0`. pi-go adopts
  the palette and the completion mode under its own records.
* **Rollback.** Before the push, each step is one local commit. After it,
  a patch release fixes forward. Every change is an addition, so a program
  that does not use `fuzzy` or `palette` sees no change, except that a
  matched key is offered to a pane or overlay implementing
  `CommandConsumer`, which none did before `v0.13.0`.

## Execution Record

### Step 1: records

*2026-10-11.* The owner committed the revised records as `d297371`,
answered Q5–Q7 ("Q5 follow recommendation. Q6 follow recommendation. Q7
follow recommendation.") and approved execution ("committed, proceed").

* **MADR A3** is `accepted`, with the answers under its owner questions;
  the MADR's date is 2026-10-11.
* **This PLAN** is `in-progress`.
* **[0007-MADR-keymap-engine.md](0007-MADR-keymap-engine.md)** gains A12, a
  pointer to A3 item 1, which extends its A11 item 1.
* **`docs/glossary.md`:** "Names the planned records must not take"
  records A3's two renames and `command`'s `RegistryOption`. The types
  Steps 2 to 8 build are entered by those steps.
* **`docs/README.md`:** 0007-MADR's row reads A4–A12 accepted; 0008-MADR's
  A3 accepted; this PLAN's row `in-progress`.
* **Records only:** no source, test, CI or configuration file changes in
  this step.
* **Prerequisites for Step 2,** checked: `scripts/apicheck.allow` is its
  header alone. **Not met:** `a0537d3`, 0007's close-out, is not on
  `origin/main` (`04182bf` after a fetch), so until it is pushed `make
  apicheck` compares with `v0.11.0`. Step 2 waits for the owner's push of
  `a0537d3`, `d297371` and this step.

*Met, 2026-10-11:* the owner pushed; `origin/main` is `d9930f8`, and `make
apicheck` reports "against v0.12.0, 0 incompatible change(s)", clean.

### Step 2: the workspace and glyph additions

*2026-10-11.* The owner approved ("committed, pushed, proceed"), and asked
during the step for the gates on the idle Linux host as well.

* **`workspace`:**
  * `CommandConsumer` and `CommandMsg` (`workspace/bindings.go`);
  * `run` offers a matched command that is not the workspace's own
    before making a `RequestMsg`, through `offer`: the top modal overlay
    alone; else the open overlays top first (`slices.Backward`), then the
    focused pane; delivered at once through `updateOverlay` or `Send`;
  * `Close(id) tea.Msg`, handled in `Update` by `closeOverlay`, a no-op for
    an ID not open (`workspace/overlay.go`, `workspace/workspace.go`);
  * `(*Workspace).Theme()` and `(*Workspace).Bindings()`.
* **`glyph`:** `Set.Prompt` (`❯`, `>`) and `Set.Mask` (`•`, `*`).
* **`docs/glossary.md`:** `CommandConsumer` and `CommandMsg` under "One
  meaning each".
* **Tests:**
  * `workspace/consumer_test.go`: `TestModalConsumer`, `TestConsumerOrder`,
    `TestModalConsumerRefuses`, `TestConsumedInKeyOrder`,
    `TestOwnCommandsFirst`, `TestClose`, `TestThemeAndBindings`;
  * `glyph/glyph_test.go`: the walks count 70 glyphs (was 68);
    `TestOneCellInBothMethods` measures every glyph under `ansi.WcWidth`
    and `ansi.GraphemeWidth`; `TestPromptAndMask`;
  * every existing workspace golden and key test passes unchanged.
* **Mutations,** each on a scratch copy, each killed:

  | Mutation | Killed by |
  | :--- | :--- |
  | the offer skips the overlays (`slices.Backward(w.overlays[:0])`) | `TestConsumerOrder`: "top 0, low 0, pane 1; want the top overlay alone" |
  | a modal overlay's refusal falls through to the panes beneath | `TestModalConsumerRefuses`: "the pane beneath a modal overlay was given [...]" and "got []; want one RequestMsg" |
  | `CommandMsg` is returned as a command, not delivered at once | `TestConsumedInKeyOrder`: "after key 0 the consumer holds []; want [x.a] in order" |
  | `Close` closes the top overlay whatever the ID | `TestClose`: "Close of an ID not open: [a b], cmd false" |
  | `Mask` is two cells in `Unicode()` | `TestEveryGlyphIsOneCell`: `Unicode.Mask = "••" is 2 cells, want 1`, and the two other width tests |

* **Found and fixed during the step,** in the step's own files:
  * `gofmt` realigned the two new fields in `Unicode()` and `ASCII()`.
  * `make modernize` suggested `slices.Backward` for the overlay loop in
    `offer`; applied, and the first mutation's anchor moved with it.
  * golangci-lint 2.14.0 failed on all three `GOOS` with a panic in
    go-critic v0.15.0's `evalOrder` checker
    (`evalOrder_checker.go:83`, `hasPtrRecv`), on the test fake's
    `return c, c.on(m)`: it takes the function field `on` for a method
    and reads a receiver it has not got. The fake calls `c.on(m)` before
    the return, with a comment saying why. The library's code was not the
    cause.
  * The first Linux run's copy had no `.git`, so `make pre-add-check`,
    `lint`, `tidy-check` and `vuln`, which find the modules with git,
    failed there ("Stopping at filesystem boundary"). The script now makes
    an index of the copy first, as the Windows script does.
* **Gates, macOS** (load average near 55 from another job's mutation run):
  gofmt clean; `make pre-add-check FILES=…` "6 file(s) clean"; `make lint`
  0; the cross `go vet` 0; `-race` 0; `-shuffle=on -count=2` 0; `LC_ALL=C`
  0; workspace mode 0; `go mod tidy -diff` 0; `make vuln` "No
  vulnerabilities found"; `scripts/go-modules.py --check` 0; `make
  apicheck` "against v0.12.0, 0 incompatible change(s)", clean; `make
  examples` clean; `make release-check` "226 file(s) clean". `shellcheck`,
  `actionlint`, `markdownlint-cli2` and the five `scripts/*_test.py` exit
  0.
* **Gates, the idle Linux host** (Go 1.27.2 linux/amd64, golangci-lint
  2.14.0): gofmt clean; `make pre-add-check FILES=…` "6 file(s) clean";
  `make lint` 0; the cross `go vet` 0; `-race` 0, 21 packages ok,
  `internal/conformance` in 112 s; `-shuffle=on -count=2` 0; `LC_ALL=C` 0;
  workspace mode 0; `make tidy-check` 0; `make vuln` "No vulnerabilities
  found". The API diff, the examples and `release-check` need the tags,
  and ran on macOS and Windows.
* **Gates, the Windows test host** (Go 1.27.2 windows/amd64, a copy of the
  tree with its history from a bundle, HEAD `d9930f8`, the index synced):
  `make pre-add-check` "227 file(s) clean" (apicheck and examples
  included; the count has the new test file, which the index tracks);
  `make lint` "0 issues."; `make vuln` "No vulnerabilities found"; `make
  examples` clean; the step's 14 tests pass; `workspace` under
  `-shuffle=on -count=2` 0; `go-fuzz_test.py` 27 passed; `make fuzz
  FUZZTIME=3s` "9 packages ran clean".
  * A first run on the host, and one on the Linux host, were stopped and
    restarted once the lint and modernize findings above were fixed, since
    their copies predated the fix.
* **Identifier scan** of the step's diff: nothing.

### Step 3: `fuzzy`, the matcher

*In progress, 2026-10-12.* The package and its tests are written, and the
fuzzy and conformance tests pass, under `-race` too. D1 (above, in the
step, and MADR A4) changed `TestCells`' oracle twice, each time by the
owner's answer.

*Paused, 2026-10-12.* The owner ruled out the bash scripts this PLAN's
gates had run through, and approved
[0018-PLAN-python-verification-tools.md](0018-PLAN-python-verification-tools.md).
This step's gates, and its mutation proofs, which were killed before the
lint fixes changed the code, run again through `tools/verify`: locally
after 0018's Step 2, and on the two other hosts after its Step 4. The
step's record is written then.

*macOS, 2026-10-12:* the owner committed the step's code as `79de568`
before its gates ran. `python3 -m tools.verify gates --label p8s3` over
its 14 files: "gates: 25 passed, 0 failed, 0 skipped" (0018-PLAN Step 2's
acceptance). The mutation proofs, and the Linux and Windows gates, are
still to run.

*Mutations, 2026-10-12,* through `python3 -m tools.verify mutate` on the
committed code, each on a copy: "mutate: 9 killed, 0 survived, 0 errors".
The range-end anchor moved with the lint fixes (`End: us[pos[j]].end`).

| Mutation | Killed by |
| :--- | :--- |
| grades are ignored in the order | `TestOrder/paths` and `/ZWJ_emoji`: `"file" ranks ["file" "file_test.go" … "src/file.go" …]` |
| a range ends inside a grapheme | `TestProperties`: `in "п" the range {0 1} is out of place` |
| the boundary bonus is dropped | `TestOrder/camelCase` and `/digits`: `"fb" ranks ["fooBar" "FooBar" "fab" "f_b" "foobar"]` |
| ties are broken against input order | `TestRankStableAndTotal`: "the order is [6 3 1 4 2 0]; want [1 3 6 4 0 2]" |
| Smart case is always insensitive | `TestSmartCase`: `"Fb" in "fooBar": matched true; want false` |
| the 256-cluster cap is removed | `TestLongQuery`: "the query keeps 10000 clusters; want 256" |
| the boost is unbounded | `TestBoostBounded`: `a boost of 1000 over a lead of 9: "xa__xb" first` |
| `Cells` counts bytes | `TestCells`: `cells {13 32} cut … the range {28 47} is …` |
| `fuzzy.Grade` is missing from the conformance enum table | `TestEveryEnumRoundTrips`: "fuzzy.Grade is an enum the table lacks" |

The Linux and Windows gates wait for 0018-PLAN Step 4.

*Linux and Windows, 2026-10-12,* through `python3 -m tools.verify remote`
over the same 14 files, nothing skipped: on each host "gates: 25 passed,
0 failed, 0 skipped", with `pre-add-check` "14 file(s) clean", `-race`,
the cross `go vet`, `LC_ALL=C`, workspace mode, `apicheck` "against
v0.12.0, 0 incompatible change(s)", `examples` clean and `release-check`
"240 file(s) clean". The first Linux run failed 7 gates on a stray `.git`
in that host's temporary directory, which the owner had removed
(0018-PLAN Step 4, D1).

*Done, 2026-10-12.* Step 3's code is `79de568`; its gates have passed on
macOS, the Linux host and the Windows host, and its nine mutations are
killed. `FuzzMatch` ran clean for 30 s (868 271 executions) before the
lint fixes, and is not run again here: `make fuzz` is not one of the
gates, and CI's fuzz step runs it on the push. The benchmarks are recorded
at Step 9, with the index's.

### Step 4: `fuzzy`, the index

*2026-10-12.* The owner approved ("committed, proceed") after
`8c34cff`.

* **`fuzzy/index.go`:** `Index`, `NewIndex`, `IndexOption`
  (`WithMinOverlap`, default 0.3; `WithMaxCandidates`, default 2000),
  `Update`, `Len`, `At`, `Candidates`, and the constants
  `DefaultMinOverlap` and `DefaultMaxCandidates`. The matcher's terms keep
  their text, which `Candidates` reads (`fuzzy/matcher.go`).
  * **One cluster:** candidates where it starts the text or follows a
    separator (`/\ ._-:,;|`), those that start with it first.
  * **Two or three:** candidates holding every rune, by a 64-bit mask of
    folded ASCII bytes, and by the folded text for a rune beyond ASCII;
    those holding the query in one piece first.
  * **Four or more:** candidates sharing at least the minimum share of
    the query's trigrams, padded with spaces, a separator read as a space,
    most shared first. A candidate equal to the query, or whose path
    element or word starts with it, holds every one of them, so it comes
    before candidates that only contain the query.
  * **An extended query** is narrowed by its longest term that is not
    negated. Folding is the matcher's simple case folding; a `Normalizer`
    is not applied, and the type's documentation says so.
  * **`Update`** returns a new index of the kept candidates and the added
    ones, with the same options, built afresh; the old one is untouched.
  * Posting IDs are `int32` from a counter, and trigram keys `int64`, so
    no conversion narrows; an index of more than `MaxInt32` candidates
    panics.
* **Tests** (`fuzzy/index_test.go`): `TestIndexStrategies` (each strategy,
    case folding, Cyrillic, the 30% and 20% thresholds),
    `TestIndexKeepsExactAndPrefix` (three exact or prefix matches survive a
    limit of 10 filled by fifty containing ones; and 500 prefixes of a
    3000-path corpus each yield their path), `TestIndexUpdate` (the old
    index unchanged; both read by eight goroutines under `-race`),
    `TestIndexRecall`. `FuzzIndex` (`fuzzy/fuzz_test.go`): no index out of
    range or yielded twice, never more than the limit, and `Update` leaves
    the old index alone; 30 s clean, 914 395 executions.
* **Recall** on 20 000 synthetic paths, 100 queries of each kind, against
  a full scan, at the default options:

  | Queries | All matches kept | Ten best kept |
  | :--- | :--- | :--- |
  | prefixes of a last element, 4 to 6 bytes | 104 962 of 135 342 (77.6%) | 998 of 998 (100%) |
  | whole words | 178 128 of 191 184 (93.2%) | 1000 of 1000 (100%) |
  | sparse subsequences of a last element, 2 or 3 bytes | 113 069 of 355 735 (31.8%) | 564 of 1000 (56.4%) |
  | sparse subsequences of a path, 4 to 6 bytes | 5 881 of 44 699 (13.2%) | 190 of 932 (20.4%) |

  No exact or prefix match was lost. The two- and three-cluster rows lose
  to the limit, not the filter: about 3 500 candidates hold the runes and
  2000 are kept. Putting candidates that hold the query in one piece
  first raised their ten-best share from 54.0% to 56.4%; the rest of a
  sparse query's best matches are scattered, and only scoring tells them
  apart. The four-to-six row is the trigram filter's trade, which MADR §3
  names. Step 7's file provider uses the index only above 5000
  candidates, and its options are tuned there.
* **Benchmarks:** they run (`-benchtime 1x`, all five); their figures are
  taken at Step 9 on a quiet host. This one's load average was 51.
* **Mutations,** through `python3 -m tools.verify mutate`, each killed:

  | Mutation | Killed by |
  | :--- | :--- |
  | the overlap threshold is ignored | `TestIndexStrategies`: `file yields [… "f_i_l_e"]` |
  | padding is dropped, so starts and ends lose their trigrams | `TestIndexStrategies`, and `TestIndexKeepsExactAndPrefix`: `"lib/file.go" was dropped under a limit of 10` |
  | `Update` changes the receiver | `TestIndexUpdate`: "Update changed the old index" |
  | the candidate limit is ignored | `TestIndexKeepsExactAndPrefix`: "53 candidates under a limit of 10" |

* **Gates,** through `tools.verify` over the step's five Go files, nothing
  skipped: macOS, the Linux host and the Windows host each "gates: 25
  passed, 0 failed, 0 skipped", with `pre-add-check` "5 file(s) clean",
  `apicheck` "against v0.12.0, 0 incompatible change(s)", and
  `release-check` clean (240 tracked files on macOS; 242 on the hosts,
  whose copies' index tracks the two new files).
* **Docs:** `docs/glossary.md` gains `Index` and `IndexOption` under `fuzzy`.

### Step 5: `palette`, the engine

*2026-10-18.* The owner approved ("committed, proceed") after `5999a38`.

#### Deviations

* **D2 (2026-10-18): the `goroutineleak` profile is blind inside a
  synctest bubble.** The step's leak test took the profile in the bubble,
  as written. With the drain made to ignore a cancelled search, three
  drain goroutines were left blocked: `synctest.Test` failed ("deadlock:
  main bubble goroutine has exited but blocked goroutines remain"), and
  the profile read "goroutineleak profile: total 0". A probe in a scratch
  module outside the repository gave "total 1" for one goroutine blocked
  on an unreachable channel outside a bubble, and "total 0" inside one.
  The cause is the runtime's: a goroutine blocked in a bubble waits with a
  durable reason, which the leak detector's `isMaybeRunnable`
  (`runtime/mgc.go`) does not list and counts as maybe runnable. (A first
  probe that seemed to see the leak in a bubble ran after the outside
  case, and saw that case's goroutine; run alone, it read "total 0".)
  * **Decision** (the owner, "option 1"): `synctest.Test` stays the leak
    check in the bubble, and the profile is taken in a test outside any
    bubble, on the real clock; the leaking mutation must make both fail.
    [0008-MADR-command-palette.md](0008-MADR-command-palette.md) gains A5,
    and A3 item 13 is struck through and points to it.
  * **Files:** none added to the step; the test is in
    `palette/engine_test.go`.

#### What was built

* **`palette/provider.go`:** `Provider` (`Name`, `Search(ctx, Input,
  yield)`), and the optional `Discoverer`, `Starter`, `Stopper`,
  `Prefixed` and `Debouncer`; `Input` (`Text`, `Matcher`,
  `WhenContext`); `Hit`, with A3's fields (`Ranges`, `Command`,
  `Params`, `Run func(jsontext.Value) tea.Cmd`); `Availability`.
* **`palette/options.go`:** `Option`, opaque; `WithLimit` (default
  `DefaultLimit`, 200; below 1 is the default), `WithLogger` and
  `WithGrouping`; `Grouping` (`ByScore`, `ByProvider`; tokens `score`,
  `provider`) through `internal/enum`. `WithGrouping` is here, not in
  Step 6, because the engine orders the results by it.
* **`palette/engine.go`,** unexported, for Step 6's `Picker`:
  * `register` reads a provider's prefix and debounce once, and parses its
    `When`; `begin(wc)` decides availability at open; `end` cancels the
    opening's context and calls `Stop` on each available `Stopper`.
  * `query(text)` starts a generation: it cancels the last one's context,
    compiles one `fuzzy.Matcher`, takes the longest available prefix that
    matches (its spaces trimmed), and starts each provider in scope in a
    goroutine, or after its debounce through a command that a cancel
    ends. An empty query asks only the `Discoverer`s. A query of `?` alone
    lists the available prefixes when there is one, and is searched as
    any query when there is none.
  * `drain` waits for the first event, then takes what arrives within one
    16 ms frame, up to 64 hits, or until the pending providers are done; a
    cancelled search sends nothing. `update` drops a batch or a debounce
    start of an earlier generation, merges the rest, and returns the next
    drain while a provider is pending.
  * `merge` sanitises `Text`, `Group`, `Help`, `Hint` and `Disabled`
    with `sanitize.Line` (A3 item 9), as it does each provider's name at
    `register`; fills an empty `Group` with the provider's name, and an
    empty `ID` with the provider's name and the text; keeps the better
    score of two hits with one ID; and keeps the best `WithLimit`. The
    order is total: grade, value, shorter text, provider, then the
    provider's own order; for an empty query, the providers' order and
    each one's.
  * A provider's error, its panic (recovered, naming it) and a failed
    `Start` end it; its name goes to `failures()` and the error, with the
    name, to the `WithLogger` handler as an error record. A `When` that
    does not parse makes the provider unavailable, and a failure in every
    search of every opening.
* **`internal/conformance/enums_test.go`:** `palette.Grouping` in the
  table. **`docs/glossary.md`:** `Provider`, `Input`, `Hit`,
  `Availability`, `Grouping`, and the five capabilities, checked first
  with `tools.verify names`: "11 planned name(s), clean".

#### Tests

`palette/engine_test.go`, 18 tests. All but one run inside
`testing/synctest`, through a harness that runs each command in a
goroutine of its own and gives each message to the engine on the test's
goroutine, as Bubble Tea does: `TestStaleBatchDropped`,
`TestSlowProviderOldQuery`, `TestKeystrokeCancels`, `TestBatchBounds`
(fast and slow), `TestFailuresContained`, `TestNoLeaks` (cancelled and
closed), `TestAvailability`, `TestPrefixes`, `TestDebounce`,
`TestDeduplicate`, `TestTopK`, `TestDiscover`, `TestStartStop`,
`TestClean` and `TestGrouping`. `TestNoLeaksProfile` runs outside a
bubble, on the real clock (D2). Two fakes in the first draft were wrong,
not the engine: one yielded without ever blocking, so the harness could
never settle, and one slept through its cancellation; each now waits on
its context, as a provider should.

#### Fixed within the step

The first gate run failed two gates, both on this step's code:
`modernize` ("go fix has suggestions": a composite literal in
`listPrefixes` can name the promoted fields of `kept`), applied with `go
fix ./palette/`; and `release-check`'s golangci-lint, `errcheck` on
`return src.p.(Discoverer).Discover(s.ctx, yield)`, rewritten as a
checked type assertion. The mutations and every gate were run again on
the fixed code; the figures below are that run's.

#### Mutations

Through `python3 -m tools.verify mutate`, each on a copy: "mutate: 16
killed, 0 survived, 0 errors". The plan's five come first.

| Mutation | Killed by |
| :--- | :--- |
| the generation check is removed | `TestStaleBatchDropped`: `after a stale batch the results are ["beta" "alpha"]; want [beta]` |
| the context is not cancelled on a new keystroke | `TestKeystrokeCancels`: "after a second keystroke 0 searches were cancelled; want 1" |
| a provider panic is not recovered | `TestFailuresContained`: "panic: boom" |
| de-duplication keeps the first hit | `TestDeduplicate`: `worse then better: ["worse"]; want [better]` |
| the drain loop ignores the 64-hit bound | `TestBatchBounds/fast`: "a batch of 200 hits; want at most 64" |
| the drain ignores a cancelled search while it waits | `TestNoLeaks/cancelled`: "panic: deadlock: main bubble goroutine has exited but blocked goroutines remain" |
| the same, against the profile (D2) | `TestNoLeaksProfile`: "the goroutineleak profile holds the palette's goroutines" |
| the drain ignores the frame | `TestBatchBounds/slow`: "a batch of 20 hits, one every 5ms; want at most 4 in a 16ms frame (batches [20])" |
| availability is ignored | `TestAvailability`: `unfocused: editor asked ["x"], all ["x"]; want none and one` |
| a prefix does not restrict the query | `TestPrefixes`: `> open: []; want [open file]` |
| debounce is ignored | `TestDebounce`: `29ms after the last keystroke the provider was asked ["a" "ab"]; want nothing yet` |
| a hit's text is not sanitised | `TestClean`: `Text is "a\x1b[31mred\x1b[0m\nline"; want "ared line"` |
| the limit is ignored | `TestTopK` and the harness: "64 hits kept under a limit of 10" |
| `Start` runs before every search | `TestStartStop`: "two openings started 6 times and stopped 2; want 2 and 2" |
| an empty query is ordered by score | `TestDiscover`: `the empty query lists ["c" "a" "z" "y" "bb"]; want [c a bb z y]` |
| `palette.Grouping` is missing from the conformance enum table | `TestEveryEnumRoundTrips`: "palette.Grouping is an enum the table lacks: add it to enums" |

#### Gates

* **The Windows host,** through `python3 -m tools.verify gates --label
  p8s5c` over the step's files, the default list: "gates: 19 passed, 0
  failed, 0 skipped in 487s"; `release-check` "242 file(s) clean in 1
  module(s)" (205s), `race` 81s, `shuffle` 87s, `lc-all-c` 44s, `vuln`
  "No vulnerabilities found", `tools-tests` "Ran 62 tests". `apicheck`
  alone, with `--only`: "against v0.12.0, 0 incompatible change(s)".
* **The macOS host and the Linux host: not yet run.** This session ran on
  the Windows host, which has no `verify.json`, so neither `remote` nor
  `scan` can run from it.
* **Identifier scan: not yet run,** for the same reason. The step's diff
  was read for hostnames, account names and real-machine paths, and holds
  none; that is a reading, not the tool's scan.

### Step 6: `palette`, the pane and its keys

*2026-10-18.* The owner committed Step 5 as `c273ad7`, chose MADR A4 item
2 option (a) ("option a, proceed"), and the recommended resolution of D3
and D4 ("recommended for both, proceed").

#### Deviations

* **D3 (2026-10-18): two open pickers take each other's batches, and one
  can panic.** Found while designing the `Picker`, before its code: the
  workspace broadcasts a message it has no case for to every open overlay
  (`workspace/workspace.go:583`), and Step 5's engine tells its batches
  apart only by a generation number, which every engine starts at 1. In a
  scratch clone of `c273ad7`, two engines open at once, the second given
  the first's batch: "panic: runtime error: index out of range [1] with
  length 1", in `engine.clean`. Step 5's tests never had two engines open.
  * **Decision** (the owner): each batch and debounced start carries a
    pointer to its search, and `update` takes it only from its current
    search; the generation counter goes. A test gives one engine's batch
    to another and requires it dropped, with a mutation that removes the
    check. [0008-MADR-command-palette.md](0008-MADR-command-palette.md)
    gains A6.
  * **Files:** `palette/engine.go` and `palette/engine_test.go`, already
    under this step's `palette/`.
* **D4 (2026-10-18): Step 6 cannot record a recent.** Its accept bullet
  records the hit in the recents, but `Frecency` is built in Step 8, and
  `WithRecents` (MADR A3 item 7) was given to no step.
  * **Decision** (the owner): the recents record and `WithRecents` move
    to Step 8; Step 6's accept runs the hit and closes. Step 6's golden
    frame "an empty query with recents" draws the hits a `Discoverer`
    lists. Both steps are annotated above. No MADR change: no decision
    moves, only the step that builds it.
  * **Files:** none added.
* **D5 (2026-10-18): an overlay is never told it was closed.** Found
  while designing the `Picker`'s close: `closeOverlay` sends `PaneBlurMsg`
  and then removes the overlay, and `removeOverlay` "sends no message"
  (`workspace/overlay.go`); a modal overlay pushed above sends the same
  `PaneBlurMsg` to the one beneath, which stays open; a non-modal overlay
  is sent nothing. A picker closed by esc with a provider still running
  would never cancel its search: the provider's goroutine blocks once its
  channel is full, against MADR A3 item 13.
  * **Decision** (the owner, "option 1"): `workspace.OverlayClosedMsg{ID}`
    goes to an overlay's pane whenever the workspace removes it, after any
    `PaneBlurMsg` and after the removal; the `Picker` ends its search on
    it. [0008-MADR-command-palette.md](0008-MADR-command-palette.md)
    gains A7.
  * **Files added to this step:** `workspace/overlay.go`, a test file
    under `workspace/`, and `docs/glossary.md`'s `workspace` row.
  * **Tests and mutations added:** each of esc, `Pop`, `Close` and a
    replacing `Push` sends the message once, after the removal, and a
    covered overlay is sent none; the mutations "no message on `Pop`" and
    "no message when replaced".

#### What was built

* **`workspace/overlay.go`** (D5): `OverlayClosedMsg{ID}`, sent through
  the pane's `Update` by `closeOverlay`, the path of esc, `Pop` and
  `Close`, after the `PaneBlurMsg` and the removal, and by a `Push` that
  replaces an open overlay, before the new one's `SizeMsg`.
* **`palette/engine.go`** (D3): `hitsMsg` and `startMsg` carry their
  `*search`, and `update` takes one only from `e.cur`; the generation
  counter is removed. `listingPrefixes` and `matcher` serve the `Picker`.
* **`palette/options.go`:** `WithGOOS` (default `runtime.GOOS`) and
  `WithPlaceholder`; `OverlayOption`, opaque, with `WithID` (default
  `DefaultID`, "palette"), `WithAnchor` and `WithSize` (default
  `DefaultWidth` by `DefaultHeight`, 80 by 16).
* **`palette/picker.go`:**
  * `DefaultRules()`: ctrl+p to `palette.open` globally with
    `!workspace.modal`; in `kind:picker`, up and ctrl+p, down and ctrl+n,
    pgup, pgdown, enter and tab to the navigation commands.
  * `NewPicker`, `Register`, `Open` (the key path and when context read
    before the push; an open picker under another ID closed first),
    `OpenCommand` (`command.MustNew`, `UI`, `Loop`, the caller's options
    after).
  * The `Picker` is a `workspace.Pane`, `KeyContexter`, `CommandConsumer`
    (while open and not closing), `EscConsumer` (while the query is not
    empty) and `Cursorer` (the input's, real, not virtual).
  * The input is a `textinput.Model` with the `Prompt` glyph, the `Mask`
    glyph as its echo character, the theme's styles, and `fuzzy.MaxQuery`
    as its limit.
  * Each row: the `Focus` marker on the selected row, with bold; the text
    cut with `internal/sanitize`'s `Truncate` in `w.WidthMethod()` and the
    `Ellipsis`; the match styled on its bytes (MADR A4 item 2 (a)), with
    `Accent` and an underline, from the hit's own `Ranges` or, for a
    drawn row only, `Matcher.Match`; a badge in words for a disabled hit
    and for a mutating or destructive one; the hint, `Hit.Hint` or
    `Bindings().Shortcut` on the path at open. Under `ByProvider`, a bold
    muted header before each group; after the hits, a muted row naming
    each failed provider.
  * The help line: the selected hit's `Help`, or a disabled hit's reason,
    and the count, "k of n", ", searching" with the `Ellipsis` while a
    provider runs, or "no matches".
  * Accept runs `Hit.Run(nil)` (D4), ends the search, and returns
    `workspace.Close`; a disabled hit sets the reason; a prefix "?" listed
    fills the input. `OverlayClosedMsg` ends the search (D5). The wheel
    moves the rows by one, keeping the selection among them; a left click
    runs the hit under it.
* **`docs/glossary.md`:** `Picker`, `OverlayOption` under `palette`, and
  `OverlayClosedMsg` under `workspace`, checked first with
  `tools.verify names`: "3 planned name(s), clean".
* **`palette/provider.go`:** `Hit.Ranges`'s documentation says who fills
  them: the palette, for the rows it draws, unless the provider set them.

#### Tests

* **`palette/picker_test.go`,** 16 tests through a real
  `workspace.Workspace` with `workspace.DefaultRules()` and
  `palette.DefaultRules()`, in `testing/synctest`, each command run in a
  goroutine and each message given to the workspace, as Bubble Tea does:
  `TestOpenKey`, `TestPickerKeys`, `TestBurstOrder`, `TestEsc`,
  `TestClosedEndsSearch`, `TestUserRebind`, `TestWithoutRules`,
  `TestThemeFollows`, `TestEscapeSequenceRow`, `TestHintFromOpenPath`,
  `TestOnlyVisibleRowsMatched`, `TestHighlightWidths` (under `WcWidth`
  and `GraphemeWidth`), `TestProviderRanges`, `TestCursor`, `TestMouse`,
  `TestDisabled` and `TestPrefixAccept`. `TestMouse` draws a frame first:
  the workspace hit-tests the mouse against the frame drawn last.
* **`palette/engine_test.go`:** `TestTwoEngines` (D3).
* **`workspace/closed_test.go`:** `TestOverlayClosedMsg` (esc, `Pop`,
  `Close` and a replacing `Push`, modal; esc and `Pop`, not modal) and
  `TestCoveredOverlayNotClosed` (D5).
* **Golden frames,** `palette/golden_test.go`, 64 files under
  `palette/testdata/golden/`: recents, highlights, truncated, danger,
  disabled, error, searching and hint, across {colour, none} × {UTF-8,
  ASCII} at 60 and 100 columns, each line checked with `tuitest.Fits`.
  Read before commit. Bold and underline stay without colour. lipgloss
  renders an underlined string one character at a time, so a match's
  escape codes repeat for each character; `fuzzy` gives one range for the
  match ("fi" in "fixture.go": `[{0 2}]`).

#### Fixed within the step

The first full gate run failed two gates on this step's code, and was
stopped once, early, because a change landed while it read the tree:
`modernize`, a composite literal `go fix` names the promoted fields of
(applied with `go fix ./palette/`); and `release-check`'s golangci-lint,
five gocritic `evalOrder` (`return p, p.method(...)`, where the method
changes `p`; the command is now taken first), revive's "exported const
DefaultHeight should have its own declaration", and staticcheck's ST1018
on the ZWJ family in `TestHighlightWidths`. The test had been written with
`‍` escapes, which the file-writing tool turned into the characters;
a script in the scratch directory escaped them again, and asserted it
found two. The mutations and every gate ran again on the fixed code.

#### Mutations

Through `python3 -m tools.verify mutate`, each on a copy: "mutate: 13
killed, 0 survived, 0 errors". The plan's seven come first.

| Mutation | Killed by |
| :--- | :--- |
| the selected row loses its glyph marker | `TestFramesGolden`: "picker-recents color.utf8.60: line 2 differs", and every frame's selected row |
| highlights use rune indexes | `TestHighlightWidths`, both methods: the family row broken mid-sequence, "want only file highlighted" |
| `esc` closes with a non-empty query | `TestEsc`: `after the first esc the query is "it" and the overlays []; want it cleared and still open` |
| truncation counts bytes | `TestHighlightWidths`: `the truncated row is "  zzzz…zz"; want it cut with no highlight` (no ellipsis) |
| `ConsumesCommand` returns false | `TestPickerKeys`: "after down the selection is 0; want 1", and the moves as `RequestMsg`s |
| `sanitize.Line` is skipped | `TestEscapeSequenceRow`: "the view has 15 rows; want 14" |
| the hint uses the overlay's path, not the one at open | `TestHintFromOpenPath`: `the row is "> run x"; want it to end with the hint "ctrl+k"` |
| a hit's own ranges are ignored | `TestProviderRanges`: `the row is "> abcdef"; want the hit's own range highlighted` |
| a range outside the text is drawn | `TestProviderRanges`: `the row is "  ghi[j]"; want the ranges outside the text skipped` |
| D3: a batch is taken from any search | `TestTwoEngines`: "panic: runtime error: index out of range [1] with length 1" |
| D5: no `OverlayClosedMsg` on `Pop`, esc or `Close` | `TestOverlayClosedMsg`: "the pane was told []; want one OverlayClosedMsg for dlg" |
| D5: no `OverlayClosedMsg` when replaced | `TestOverlayClosedMsg/replaced`: the same |
| D5: the picker ignores `OverlayClosedMsg` | `TestClosedEndsSearch`: "closing cancelled 0 searches and stopped 0 times; want 1 and 1", then synctest's "deadlock: main bubble goroutine has exited but blocked goroutines remain" |

#### Gates

* **The Windows host,** through `python3 -m tools.verify gates --label
  p8s6b` over the step's files, the default list: "gates: 19 passed, 0
  failed, 0 skipped in 674s"; `release-check` "247 file(s) clean in 1
  module(s)" (372s), `race` 86s, `shuffle` 96s, `lc-all-c` 49s, `vuln`
  "No vulnerabilities found". `apicheck` alone: "against v0.12.0, 0
  incompatible change(s)"; every change is an addition.
  `internal/conformance` passed on its own before the run, and inside
  `release-check`.
* **The macOS host and the Linux host: not yet run,** and the
  **identifier scan: not yet run,** as at Step 5: this host has no
  `verify.json`. The step's diff was read for hostnames, account names and
  real-machine paths, and holds none; that is a reading, not the tool's
  scan.

### Step 7: built-in providers and completion mode

*2026-10-18.* The owner committed Step 6 as `9cc8cf3`, and chose the
recommended resolution of D6 and D7 ("recommended for both, proceed").

#### Deviations

* **D6 (2026-10-18): `Recents` needs `Frecency`, which Step 8 builds.**
  Step 7 listed `Recents`; MADR §5 defines it as `Recents(f *Frecency,
  inner Provider)`, and `Frecency` is Step 8's, as D4 found for the
  recents record.
  * **Decision** (the owner): `Recents` moves to Step 8, with its test
    and mutation, beside `Frecency` and `WithRecents`. Both steps are
    annotated above. No MADR change.
  * **Files:** none added.
* **D7 (2026-10-18): `Panes(w)` would read the workspace off the loop.**
  A provider searches in the palette's goroutines, and "A Workspace is not
  safe for concurrent use" (`go doc ./workspace Workspace`): listing the
  panes, their titles and the hidden ones from there races the loop. The
  registry is safe from any goroutine, and the when context the picker
  captures is a map built on the loop, so `FromRegistry` needs nothing.
  * **Decision** (the owner): an optional capability, `Opener` (`Open(wc
    when.Context)`), which the engine calls on the loop when the palette
    opens, for each available provider, before any search; `Panes` records
    the panes there. [0008-MADR-command-palette.md](0008-MADR-command-palette.md)
    gains A8. A test and a mutation are added above.
  * **Files:** `palette/engine.go` and `palette/provider.go`, already
    under this step's `palette/`.

* **D8 (2026-10-18): the registry does not ask its gate about a
  destructive command from the palette.** The step's test expected "a
  `Destructive` command goes through the registry's gate". 0006's policy
  asks the gate only about "a mutating command from an agent, and a
  destructive one from an agent or the shell" (`command/gate.go:78-89`);
  from `OriginPalette`, `data.remove` ran with `Err: nil`, and the gate was
  not asked. The palette does go through `Dispatch`, as MADR §5 requires
  ("confirmation policy stays in the registry"); the test line was wrong
  about the policy's answer.
  * **Decision** (the owner, "resolution 1"): the test checks that a
    destructive command from the palette runs under the registry's policy:
    through `Dispatch`, with `OriginPalette` in its `ResultMsg` and the
    registry's auditor recording it, and without the gate, as the policy
    decides. A mutation that runs the handler outside `Dispatch` must fail
    it. The test line above is annotated. No MADR change: the policy is
    0006's, and §5 holds.
  * **Files:** none added.

#### Details within the step

* **`SelectedMsg` on every accept.** MADR §6 has accept emit
  `SelectedMsg{Hit}` and batch `Hit.Run`; Step 6 did not send it yet.
  This step adds it, in both modes.
* **`WithMaxFiles`'s row** is a disabled hit that sorts after every other,
  so it is drawn muted, with its reason, and never runs.
* **Completion mode opens below the cursor** by default, with the
  workspace's `BelowCursor` anchor, "as a completion pop-up is".

#### What was built

* **`palette/provider.go`, `palette/engine.go`** (D7): `Opener`; `begin`
  calls each available provider's `Open` on the loop, before any search.
  An `Open` that panics fails the provider for the opening, as a When
  that does not parse does.
* **`palette/providers.go`:**
  * `FromRegistry(reg)`: `reg.Available(in.WhenContext,
    command.SurfacePalette)`, from the provider's goroutine (the registry
    is safe from any); each command matched by its title, "Category:
    Title", slash name and aliases, keeping the best score; a hit with
    `Text` "Category: Title", `Help` the description, `Command`, `Danger`
    and `Params`; `Run` calls `reg.Dispatch` with `OriginPalette` and the
    when context of the opening. A command whose `Params` fails is left
    out; `Register` compiles every schema, so a registered one cannot.
    `FromRegistry` is not a `Discoverer`: an empty query lists no
    commands until Step 8's recents.
  * `Static(name, items)` with `Item` (`ID`, `Text`, `Help`, `Hint`,
    `Run`), a `Discoverer` listing every item for an empty query.
  * `Panes(w)`, an `Opener` and a `Discoverer`: `Open` records the focus
    ring's panes, then the hidden ones the when context names (the ring
    leaves them out), by title or ID, in an `atomic.Pointer` the searches
    read; `Run` toggles a pane the user hid, then focuses it.
* **`palette/files.go`:** `Walker`, `WalkerFunc`, `PathFilter`,
  `PathFilterFunc`, `FSWalker(fsys, skip)` over `fs.WalkDir`; `Files(walk,
  opts...)` with `FileOption`, `WithIndexAbove` (default
  `DefaultIndexAbove`, 5000) and `WithMaxFiles` (default
  `DefaultMaxFiles`, 200 000). `Start` walks once per opening and builds a
  `fuzzy.Index` above the threshold; `Search` scores the index's
  candidates, or every path, checking the context every 256; at the limit
  it ends with the disabled row "Only the first N files are searched".
* **`palette/options.go`, `palette/picker.go`:** `WithoutInput()`,
  `DefaultCompletionID`; a picker without input opens non-modal, under
  "completion" and below the cursor unless `WithID` or `WithAnchor` say
  otherwise, draws no input row and has no cursor. `SetQuery(q)` searches
  for q. `SelectedMsg{ID, Hit, Args}` is sent on every accept. The
  `overlay:completion` bindings join `DefaultRules`.
* **`docs/glossary.md`:** `Opener`, and `Item`, `Walker`, `WalkerFunc`,
  `PathFilter`, `PathFilterFunc`, `FileOption`, `SelectedMsg`, checked
  first with `tools.verify names`: "8 planned name(s), clean".

#### Tests

`palette/providers_test.go`: `TestFromRegistry` (when, surface, slash
name, alias, "Category: Title", danger and parameters),
`TestFromRegistryRuns` (`ResultMsg` with `OriginPalette`, `PromptMsg`,
and D8's destructive case with the auditor's record and no gate),
`TestFSWalker`, `TestFiles` (ranking, the index above its threshold and
not at or below it, the limit's row), `TestOpener`, `TestPanes` and
`TestCompletion`. Three first-run failures were the tests' or my
assumptions', not the code's: the destructive command had a required
argument, so the registry refused it before the gate (made optional);
`Panes` listed only the focus ring, which leaves hidden panes out (now
fixed in the provider, from the when context); and the completion check
looked for the prompt glyph, which in ASCII is also the selection marker.

#### Fixed within the step

The first full gate run failed `modernize` (two `go fix` suggestions in
the test file, applied) and `release-check`'s golangci-lint: errcheck on
`params, _ := command.Params(c)`, now checked and the command left out on
an error; and gocritic's `initClause` on `if n++; …`. The mutations and
every gate ran again on the fixed code.

#### Mutations

Through `python3 -m tools.verify mutate`, each on a copy: "mutate: 11
killed, 0 survived, 0 errors". The plan's five come first. "SetQuery is
ignored" survived its first run: the test's query matched all three items,
as the empty query lists them; the test now asks for one item, and the
mutation is killed.

| Mutation | Killed by |
| :--- | :--- |
| `FromRegistry` ignores `when` | `TestFromRegistry`: `with no remote, push gives ["Push"]; want nothing` |
| `FromRegistry` dispatches with `OriginKey` | `TestFromRegistryRuns`: the results' `Origin:key`, and the audit's |
| `FSWalker` ignores `PathFilter` | `TestFSWalker`: the walk gave `node_modules/x/file.js` |
| completion mode is modal | `TestCompletion`: "the completion pop-up is modal", "a typed key did not reach the edited pane" |
| `WithMaxFiles` is ignored | `TestFiles`: "two files at most give" four, with no limit row |
| D7: the engine does not call `Open` | `TestOpener`: "begin opened it 0 times; want once, at once"; `TestPanes`: "the panes are []" |
| D8: `FromRegistry` runs the handler itself, not through `Dispatch` | `TestFromRegistryRuns`: no `ResultMsg`, no `PromptMsg`, "the registry audited []" |
| the index threshold is ignored | `TestFiles`: "4 paths above 2: indexed false" |
| accept sends no `SelectedMsg` | `TestCompletion`: "down, tab sent []" |
| `SetQuery` is ignored | `TestCompletion`: `SetQuery(cmd02) found ["cmd01" "cmd02" "cmd03"]; want [cmd02]` |
| `Panes` does not show a hidden pane | `TestPanes`: `choosing the hidden pane left focus on "main", hidden true` |

#### Gates

* **The Windows host,** through `python3 -m tools.verify gates --label
  p8s7b` over the step's files, the default list: "gates: 19 passed, 0
  failed, 0 skipped in 654s"; `release-check` "251 file(s) clean in 1
  module(s)" (351s), `race` 87s, `shuffle` 97s, `lc-all-c` 49s, `vuln` "No
  vulnerabilities found". `apicheck` alone: "against v0.12.0, 0
  incompatible change(s)". `internal/conformance` passed alone first, and
  inside `release-check`.
* **The macOS host, the Linux host and the identifier scan: not yet
  run,** as at Steps 5 and 6. The step's diff was read for hostnames,
  account names and real-machine paths, and holds none; that is a
  reading, not the tool's scan.

### Step 8: arguments and recents

*2026-10-18.* The owner committed Step 7 as `e96122c`, and chose the
recommended resolution of D9 ("resolution 1, proceed").

#### Deviations

* **D9 (2026-10-18): an error from `Params` cannot reach the picker.** The
  step tested that "a `Params` error" falls through to `SelectedMsg`, as
  MADR A3 item 5 says. Step 7 made `FromRegistry` leave such a command
  out instead, recorded in its execution record but not raised as a
  departure; and in a scratch clone of `e96122c`, a command whose schema
  has `"type": 7` fails `Params` and `Register` with the same error, so no
  registered command, and no hit, can carry one.
  * **Decision** (the owner): A3 item 5 is corrected by MADR A9; the
    fall-through keeps the parameters the stage does not prompt for, with
    its test and the mutation "an `object` parameter is prompted for", and
    the `Params` error's part of the test line is struck. Both lines are
    annotated above.
  * **Files:** none added.

#### What was built

* **`palette/frecency.go`:** `Frecency`, `NewFrecency`, `FrecencyOption`,
  `WithHalfLife` (default `DefaultHalfLife`, seven days) and
  `WithMaxEntries` (default `DefaultMaxEntries`, 500); `Record`, `Score`,
  `WriteTo`, `ReadFrom`; `ErrRecentsVersion`, wrapped with the version as
  `layout.ErrStateVersion` is; `MaxRecentsBytes` (1 MiB) and `MaxRecentsID`
  (1024). Each use adds 1, and a score halves each half-life, decayed when
  read; past the limit the lowest score goes, then the oldest, then the
  greatest ID. A mutex guards it: the loop records while a provider reads.
  The format is `{"version":1,"entries":[{"id","score","at"}]}`, by ID,
  written with `json.Deterministic` and read with `RejectUnknownMembers`;
  a read also refuses an empty or duplicate ID and a negative or
  non-finite score, and leaves the scores as they were on any error.
* **`palette/recents.go`:** `Recents(f, inner)` (D6). A typed query's
  hits are boosted by `min(4, round(score))`, within their grade, the
  bound `fuzzy` documents for its own boost. For an empty query it lists
  inner's hits with a score, the highest first, through inner's
  `Discover`, or its `Search` with an empty query in the when context its
  `Open` recorded (MADR A8); it passes on inner's `Open`, `Start`, `Stop`,
  prefix and debounce.
* **`palette/args.go`, `palette/picker.go`:** the argument stage. A hit
  whose parameters, Hidden ones left out, are all a `string`, `integer`,
  `number` or `boolean`, or have an `Enum`, is prompted for in order; one
  with any other, such as an `array`, goes to the program with
  `SelectedMsg` and no arguments, and does not run (A3 item 5, A9).
  While prompting, the input's placeholder is the parameter's
  `Placeholder` or name, a `Secret` echoes the `Mask` glyph, an enum or a
  boolean is chosen from the same fuzzy list, and the help line shows the
  description, or why a value was refused, and "name (k of n)". An empty
  value takes `Default`, is refused when `Required`, or is left out; an
  integer or a number is parsed and held to `Min` and `Max`. The values
  are one JSON object, encoded with `json.Deterministic`.
* **`WithRecents(f)`** (D4): the picker records the ID of each hit it
  runs or hands to the program, never a value.
* **`docs/glossary.md`:** `Frecency`, `FrecencyOption`, checked first
  with `tools.verify names`: "2 planned name(s), clean".

#### Tests

`palette/args_test.go`: `TestArgumentStage` (order, Hidden skipped,
Required, Default, a bad integer and one above `Max` refused on the help
line, the boolean and the enum from the list, the secret masked, the run
with `{"count":2,"env":"prod","force":false,"target":"web","token":"s3cret"}`,
`SelectedMsg` with it, and the recents holding the ID and no value),
`TestFallThrough` and `TestArgumentGolden` (eight frames,
`picker-argument-secret`, none holding the secret: ASCII draws `******`,
UTF-8 the `Mask` glyph). `palette/frecency_test.go`: `TestFrecencyDecay`
(under `synctest`'s clock), `TestFrecencyEvicts`, `TestFrecencyJSON`,
`FuzzFrecencyRead` (30 s, 3 832 804 executions, clean), `TestRecentsBoost`,
`TestRecentsEmpty` (through a `Discoverer` and through `FromRegistry`)
and `TestPickerRecords`. `TestFromRegistryRuns` presses enter once more
for the destructive command, whose optional parameter the stage now
prompts for.

#### Mutations

Through `python3 -m tools.verify mutate`, each on a copy: "mutate: 13
killed, 0 survived, 0 errors". The plan's five come first. One mutation,
"a duplicate ID is read", was first written so that it did not compile
(it left a variable unused), which the tool counts as killed; it was
rewritten to compile, and is killed by the test.

| Mutation | Killed by |
| :--- | :--- |
| the half-life is ignored | `TestFrecencyDecay`: "a half-life later it scores 1; want 0.5" |
| `Required` is not enforced | `TestArgumentStage`: step 0's help line is "count (2 of 5)", want "target is required" |
| an unknown version is accepted | `TestFrecencyJSON`: "version 2: <nil>; want ErrRecentsVersion" |
| the 1 MiB limit is removed | `TestFrecencyJSON`: "over 1 MiB: read with no error" |
| a secret value is drawn unmasked | `TestArgumentStage`: `the secret is drawn as "> s3cret …"`; `TestArgumentGolden`: "a frame holds the secret" |
| D4: accept does not record | `TestPickerRecords`: "recorded chosen 0, passed 0, off 0; want 1, 0, 0" |
| D6: the boost is unbounded | `TestRecentsBoost`: `the order is ["prefix" "near" "clear" …]` |
| D9: an object parameter is prompted for | `TestFallThrough`: "an array parameter ran [], sent [], left [palette]" |
| a value outside `Min` and `Max` is taken | `TestArgumentStage`: step 3, want "count must be at most 5" |
| a hidden parameter is prompted for | `TestArgumentStage`: "target (1 of 6)", want 1 of 5 |
| a duplicate ID is read | `TestFrecencyJSON`: "duplicate: read with no error" |
| eviction keeps the lowest | `TestFrecencyEvicts`: "newest 0; want the oldest gone" |
| `Recents` lists nothing for an empty query | `TestRecentsEmpty`: "through a Discoverer the empty query lists []" |

#### Gates

* **The Windows host,** through `python3 -m tools.verify gates --label
  p8s8` over the step's files, the default list, on the first run: "gates:
  19 passed, 0 failed, 0 skipped in 598s"; `release-check` "254 file(s)
  clean in 1 module(s)" (272s), `race` 91s, `shuffle` 113s, `lc-all-c`
  52s, `vuln` "No vulnerabilities found". `apicheck` alone: "against
  v0.12.0, 0 incompatible change(s)". `internal/conformance` passed alone
  first, and inside `release-check`.
* **The macOS host, the Linux host and the identifier scan: not yet
  run,** as at Steps 5 to 7. The step's diff was read for hostnames,
  account names and real-machine paths, and holds none; that is a
  reading, not the tool's scan.

### Step 8a: the library practices in `palette` and `fuzzy`

*2026-10-19.* The owner committed Step 8 as `221ba62`, then
[0019-MADR-go-library-api-practices.md](0019-MADR-go-library-api-practices.md)
as proposed (`879d41e`), and accepted it.

#### Deviations

* **D10 (2026-10-19): the Go library practices, before the release.** An
  assessment of the library against eight practices for Go shared
  libraries, at `221ba62`, found seven gaps (0019-MADR F1–F14). Four touch
  `palette` or `fuzzy`, which no tag has released: no example in either
  package, which Step 9 planned; a zero `Frecency` that panics on
  `Record`; `Frecency` and `Picker` stating neither their zero value nor,
  in the standard library's words, their concurrency; `WriteTo`,
  `NewIndex` and `Index.Update` not naming their errors or panic; and
  `WithLogger` taking a `slog.Handler` where `command` takes a
  `*slog.Logger`.
  * **Decision** (the owner): "option a, proceed, bring all into scope to
    be addressed now". 0019-MADR D1.1 puts these items here as Step 8a,
    before Step 9; MADR A10 changes `WithLogger`; Step 9's examples bullet
    is struck and moved here, and Step 9 waits for 0019-PLAN.
  * **Files added to this PLAN's scope:** `palette/example_test.go` and
    `fuzzy/example_test.go` (new), `palette/doc.go`, `palette/engine.go`,
    `palette/engine_test.go`, `palette/options.go`, `palette/picker.go`,
    `palette/frecency.go`, `palette/frecency_test.go` and `fuzzy/index.go`.

#### What was built

*2026-10-19.* The owner committed the records as `d73284c` and approved
0019-PLAN ("committed, proceed"). Its Step 2 patch, written from the PLAN
to a scratch file, applied to the tree with `git apply --check` and
`git apply`, both exit 0, and `gofmt -l palette fuzzy` printed nothing.

* **`palette/frecency.go`:** a zero `Frecency` is ready to use: `decayed`
  reads a zero half-life as `DefaultHalfLife`, `evict` a zero maximum as
  `DefaultMaxEntries`, and `Record` makes the map. The type doc says so;
  `WriteTo` names its errors (the JSON encoder's, or `w`'s).
* **`palette/picker.go`:** "It is not safe for concurrent use … Its zero
  value is not usable; call NewPicker."
* **`palette/options.go`, `engine.go`, `doc.go` (A10):**
  `WithLogger(l *slog.Logger)`; the engine keeps `l`, and a nil one logs
  nothing. `engine_test.go`'s two calls pass `slog.New` of the handler
  they passed before.
* **`palette/engine.go`:** `opening` and `search` say why they keep a
  context (0019-MADR D10).
* **`fuzzy/index.go`:** `NewIndex` and `Update` name their panic beyond
  `math.MaxInt32` candidates.
* **`palette/example_test.go`:** `ExamplePicker`, a workspace with a
  `Static` provider of themes, searched for "dark"; **`fuzzy/example_test.go`:**
  `ExampleMatcher_Rank`, five file names ranked against "go".

#### Tests

* `go test ./palette/ ./fuzzy/ -count=1`: both ok.
* `TestFrecencyZeroValue`: 501 IDs a minute apart, then a half-life; a
  zero `Frecency` and `NewFrecency()` agree in score, file and read-back.
* `go test ./palette/ -run ExamplePicker -race -count=50`: ok.

#### Mutations

Through `python3 -m tools.verify mutate`, 0019-PLAN Step 2's list: "mutate:
7 killed, 0 survived, 0 errors".

| Mutation | Killed by |
| :--- | :--- |
| S2-1 a zero `Frecency`'s half-life is not defaulted | `TestFrecencyZeroValue`: "a half-life later, zero scores 0 and NewFrecency 0.49996561888149244; want the same, not 0" |
| S2-2 its map is not made | `TestFrecencyZeroValue`: "panic: assignment to entry in nil map" |
| S2-3 its maximum is not defaulted | `TestFrecencyZeroValue`: "zero wrote a different file from NewFrecency's" |
| S2-4 the logger `WithLogger` gives is dropped | `TestFailuresContained`: `the log lacks "provider=erring"`; `TestAvailability`: "the log lacks the bad availability" |
| S2-5 a nil logger is written to | a nil-pointer panic, in a test with no logger |
| S2-6 `ExamplePicker` sees no items | `ExamplePicker`: its output differs |
| S2-7 `Rank` ranks worst first | `ExampleMatcher_Rank`: its output differs |

#### Gates

* **The Windows host,** `python3 -m tools.verify gates --label 19s2` over
  the step's ten files, the default list: "gates: 19 passed, 0 failed, 0
  skipped in 796s"; `release-check` "259 file(s) clean in 1 module(s)"
  (400s), `race` 111s, `shuffle` 139s, `lc-all-c` 71s, `vuln` "No
  vulnerabilities found". `scripts/go-apicheck.py` alone: "against
  v0.12.0, 0 incompatible change(s)".
* **The macOS host, the Linux host and the identifier scan: not yet
  run,** as at Steps 5 to 8 (0019-PLAN V6). The step's diff was searched
  for the local account name, real-machine paths and the mail domains, and
  holds none; that is a search, not the tool's scan.
