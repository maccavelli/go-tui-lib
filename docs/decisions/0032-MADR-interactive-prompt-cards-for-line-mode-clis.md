---
status: accepted
date: 2026-12-08
decision-makers: the repository owner
consulted: "this repository at 3275745 (main, clean): ask, inline, lineedit, pick, glyph, safetext, msgcat, keymap, internal/lineinput, internal/conformance, AGENTS.md, docs/glossary.md, docs/guides/defaults.md and the records 0020, 0023, 0024, 0026, 0030 and 0031; gobble-cli at its working tree of 2026-12-08, read only: internal/cli/permission.go, docs/decisions/0029-MADR-permission-prompt-layout.md (as ask cites it), and docs/decisions/0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md with its PLAN, both untracked and being amended in parallel; the owner's card design of 2026-12-07 and 2026-12-08, relayed by the coordinator"
informed: gobble-cli, whose 0086-PLAN P7 (Amendment A) composes the cards from this package; pi-go and magic-cli-remote, which this record does not change
---
# Give a line-mode CLI interactive prompt cards: a list card and a grid card with a highlight cursor, inline text fields and a typed fallback, in a new Charm-free `card` package beside `ask`

## Context and Problem Statement

### The request

gobble-cli `docs/decisions/0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md`
queues every prompt gobble raises (permissions, plan exits, grants,
consents, trust, and `ask_user` decisions) and orders them by one key. Its
Q5 asked how gobble's own line CLI shows a batch. The owner approved a card
design on 2026-12-07 and 2026-12-08 ("it seems better aligned yes,
proceed"), and placed the mechanics here first: "go-tui-lib record, then
gobble (Recommended)". gobble's PLAN, as amended on 2026-12-08 (its
Amendment A, P7), now reads: "**Needs.** … go-tui-lib's record `0032` (the
card mechanics) built and tagged."

The design, as relayed:

* **A card per prompt:** a frame; a title line, "Permission · 1 of 4" on the
  left and the asker ("minion · tests") on the right; the subject ("Run
  command" and the command); the choices; a hint line of keys.
* **Decision card:** three options, the recommended first and marked
  "(★ recommended)", and "Other…", which turns into an inline text field
  (Enter submits, Esc goes back).
* **Permission card:** a 2×4 grid, columns once / session / project /
  everywhere, rows Allow / Reject, a line under it ("“Always” saves:
  <pattern>"); on a narrow terminal the grid stacks into a list of eight;
  choosing any Reject cell opens an optional one-line reason ("why? (enter
  to skip)").
* **Keys, the same on every card:** ↑↓ (and ←→ in a grid) move a highlight;
  digits pick at once (1–8, 1–4); Enter selects the highlight; Tab and
  Shift-Tab ask the host for the next and previous prompt; `?` toggles a
  host-supplied details block; Esc leaves the prompt unanswered and the host
  decides; the highlight starts on a host-chosen default; ctrl+c cancels as
  today.
* **The batch status line** ("⏸ Agent paused · 4 prompts need you ● ○ ○ ○")
  and a closing summary line are the host's text; the progress dots may be a
  small component.
* **An optional extra choice** the host adds ("Approve all K once").
* **No timeouts.** A card waits for input indefinitely.
* **Non-TTY:** the same content as a numbered list with a typed answer.
* **Look:** colours sparing; `NO_COLOR`; ASCII glyphs (`glyph.For`); width and
  resize; screen-reader friendliness; text cleaned by `safetext` as `ask`
  cleans it; words through `WithCatalog`.

### What this repository has (read at `3275745`)

| Piece | Where | What it gives a card |
| :--- | :--- | :--- |
| `ask.Asker` | `ask/asker.go:35-58`, `:122-181` | one question as an I/O-free engine on an `inline.Region`: one key per answer, no Enter, no cursor; "A key no answer shows is ignored" (`ask/doc.go:20`); ctrl+c cancels outside the keymap (`:146`); a paste reaches only an open reason (`:132-136`) |
| `ask.Layout` | `ask/layout.go:24-62` | a pure function whose contract is gobble's 0029-MADR layout: "[k] label" answers in labelled rows (`:12-18`) |
| `ask`'s wrapping | `ask/layout.go:79-201` | `words`, `flow` and `pieces`: wrap at spaces, a word wider than a row broken by grapheme cluster, never wider than the width; unexported |
| `ask.Response` | `ask/question.go:31-36` | `Answer`, `Reason`, `Canceled` |
| `internal/lineinput.Line` | `internal/lineinput/lineinput.go:59-73`, `:233`, `:364` | the one-line field `ask`'s reason uses: bounded, edited by `lineedit`'s command IDs, viewed at a width |
| `lineedit` keys | `lineedit/keys.go:40` | `ComposerScope`; its `DefaultRules` edit and submit a line |
| `lineedit.WithHeader` | `lineedit/options.go:62` | a host row drawn above the component on each draw |
| `pick` keys | `pick/keys.go:14-64` | the pattern for exported command IDs, a scope, and `DefaultRules` a user's file rebinds; ctrl+c outside the keymap |
| `pick.WithMarkup` | `pick/options.go:91-95` | colour as `stream.Style`, the zero value styling nothing |
| `inline.Region` | `inline/doc.go`; `inline/options.go:55-58` | the live rows; `WithHeight` windows a taller region "around the cursor's" row |
| `glyph.Set` | `glyph/glyph.go:43-70`, `:118-126`, `:151-159` | `Focus` (`▸`, `>`), `Ellipsis` (`…`, `~`), `Prompt`, `Done`/`Running`/`Pending` (`✓ ● ○`, `+ * -`), the borders, `Keys` arrows; no star and no middle dot |
| `safetext.Rules` | `safetext/rules.go` (`go doc`) | `Line()`, `Visible` "for an audit or approval view", `KeepSGR` |
| `msgcat` | `msgcat/msgcat.go` | message IDs with English defaults, `WithCatalog` |
| conformance | `internal/conformance/charmfree_test.go:18-43`, `conformance_test.go:473` | the Charm-free `cores`; `sharedNames` |

**Absent:** a highlight cursor, a grid of choices, an inline text field
reached by a choice (other than `ask`'s one reason), next / previous /
skip events, a details toggle, a header row above a component (outside
`lineedit`), a non-TTY typed form, and a star or middle-dot glyph.

### What gobble does today

gobble's line CLI asks each permission through `ask` in raw mode
(`internal/cli/permission.go:185-239`, `askOn`): the eight tool-call
options in two labelled rows keyed 1 to 8 (`toolRows`, `:117-138`, after
gobble's 0029-MADR D1), then `[f]` "reject and say why", read through
`Answer.Reason` (`:136`); `[c]` and ctrl+c cancel (`:82`). It drops input
typed before the prompt (`:257`, `warnQueued`, its 0063-MADR D23).

### Planned work this record meets

[0026-MADR-agent-widgets.md](0026-MADR-agent-widgets.md) is accepted and
unbuilt. Its PLAN gives `glyph.Set` a `Join` field (`·`, `-`)
([0026-PLAN-agent-widgets.md](0026-PLAN-agent-widgets.md) Step 2,
lines 167-171) and names `v2.13.0` and `v2.14.0`, with the rule that a
release between its approval and its steps "moves the base and the name"
(lines 99-101). It reserves `agentui.ToolCard`, `Look`, `Accents` and
`diffview.Colors` ([glossary](../glossary.md)).

### The stability policy

The owner's rule against backward-compatibility work governs the fleet's
apps. This library's published API follows its own policy
([AGENTS.md](../../AGENTS.md), "API conventions" rules 1, 2 and 12): within
`v2` nothing is removed or retyped, `make apicheck` allows 0 incompatible
changes in a minor release, and a behaviour added after `v2.1.0` that acts
on the user's behalf is off until an option turns it on. Additions are
allowed: new packages, new struct fields, new options, new enum values.

### The question

How does go-tui-lib give a line-mode CLI these cards, under its engine
contract ([0023-MADR-line-mode-components.md](0023-MADR-line-mode-components.md)
D2), its TUI and API conventions and its stability policy, so that
gobble's 0086-PLAN P7 composes them and writes no card mechanics itself?

## Decision Drivers

* **The owner's design,** as listed above, whole.
* **The stability policy:** a minor release, 0 incompatible changes; a new
  behaviour off until asked for.
* **One name, one meaning** (API rule 3): `ask` keeps meaning a question
  with keyed answers.
* **The engine contract** (0023-MADR D2): no I/O, clock, goroutine or
  environment; the host gives width, input and time, and drains events.
* **The TUI conventions:** glyphs from `glyph.Set`, colour never alone,
  width in cells and never exceeded, goldens across the matrix.
* **Untrusted text is a security boundary.** A permission card is an
  approval view: what is approved must be visible, and a paste must never
  answer.
* **Defaults are the program's to refuse** (API rule 12).
* **The Go library practices** ([0030-MADR-go-library-api-practices.md](0030-MADR-go-library-api-practices.md)
  D2 to D6, as [0031-MADR-reconcile-divergent-api-practices.md](0031-MADR-reconcile-divergent-api-practices.md)
  reconciles them): a runnable example, the zero value and concurrency
  stated, errors named, every exported name documented.

## Considered Options

* **A. A new Charm-free package, `card`,** built on `inline`, `termkey`,
  `keymap`, `lineedit`'s keys, `internal/lineinput`, `glyph`, `msgcat`,
  `safetext` and `stream.Style`; `ask` unchanged, its wrapping moved to an
  internal package both use.
* **B. Extend `ask`:** `Question` gains a header, a grid, details and a
  default; `Response` gains the typed text; `AskerEventKind` gains next,
  previous and skip; a cursor mode behind a `With…` option, as rule 12
  requires.
* **C. A card that wraps an `Asker`:** a frame, a header and a hint drawn
  around an `Asker` that keeps answering.

## Decision Outcome

Chosen option: **"A"**, because the card is a different component from the
question, not a variant of it: a cursor, a grid, fields reached by a
choice, navigation events and a details toggle. B is allowed by the policy
(every change is an addition), but `ask`'s documented contract, "one key, no
enter" (0023-MADR D4) and "A key no answer shows is ignored"
(`ask/doc.go:20`), and
`ask.Layout`'s pure gobble-0029 layout would each hold only when an option
is off, so one name would mean two components and every `ask` test would
run twice. C cannot work: an `Asker` has no cursor, no grid and no
navigation events, so C needs B's changes first.

*~~Proposed, 2026-12-08. Nothing is built before the owner rules Q1 and Q2,
accepts this record, and approves
0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md.
The decisions below leave Q1's part (D4 item 5) and Q2's (K17) to the
rulings; the PLAN's P0 writes the option ruled into them.~~*

*Accepted 2026-12-08 by the owner, who ruled "Accept both (Recommended)":
this record together with gobble-cli's
`docs/decisions/0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md`,
relayed by the coordinator, after the delta review approved A2. Q1 and Q2
were ruled in A1 (A1.10, A1.11), each the recommendation; D1 to D10 hold as
A1 and A2 amend them. The names of D1 are reserved in
[the glossary](../glossary.md) on this acceptance, by its rule.
[0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md](0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md)
is approved the same day; nothing is built until the owner says
"proceed".*

*(2026-12-08: the owner ruled Q1, Q2 and the independent review's eleven
findings, each the recommended option; they are
[A1](#a1-2026-12-08-the-reviews-findings-and-q1-and-q2-ruled), which
amends D2, D4 to D10 and the state table. No row is open. The record stays
`proposed` until the owner accepts it.)* *(2026-12-08, record pass 3:
[A2](#a2-2026-12-08-the-delta-review-record-pass-3) corrects A1's two
blockers and nine loose ends; still no row open.)*

### D1. The package

* **`card`, a top-level package and a Charm-free core:** it joins `cores`
  (`internal/conformance/charmfree_test.go:18`) and depguard's `charmfree`
  rule in the commit that builds it. No module is added.
* **`ask` is unchanged:** its exported API, its output and its goldens. Its
  unexported `words`, `flow` and `pieces` (`ask/layout.go:79-201`) move to a
  new internal package, `internal/textwrap`, which both use; `ask`'s goldens
  and fuzz corpus are the guard. `ask` is not deprecated: one question with
  keyed answers stays its use.
* **No Bubble Tea form** in this record (X2).
* **Names,** checked with `python3 -m tools.verify names` at `3275745`:
  `Card`, `CardEvent`, `CardEventKind`, `Content`, `Offer`, `Grid`,
  `GridRow`, `Field`, `Selection`, `Paint`, `Typed` and `Option` (the
  deliberate name): "names: 12 planned name(s), clean". The first draft's
  `Styles` clashed with `theme.Styles` ("names: 1 clash(es) in 12 planned
  name(s)") and became `Paint`; `Response` (`ask`), `Choice` (`launch`) and
  `Entry` (`pick`) were avoided, and the check reported all three when run
  on them as a control. None is a name the glossary reserves for an unbuilt
  record. The glossary's "Reserved by accepted records" gains them when this
  record is accepted (its rule, lines 31-32).

### D2. The engine

The card is an engine under 0023-MADR D2, the shape of `ask.Asker`:

```go
var ErrContent = errors.New("card: invalid content")

func NewCard(c Content, o ...Option) (*Card, error) // ErrContent, wrapped with what is wrong
func (c *Card) Resize(width int, now time.Time)     // the width; the first call draws (superseded by A1.1 and A2.3: Show draws)
func (c *Card) Show()                               // draws the card again, after another engine drew in the region
func (c *Card) Update(content Content) error        // new content while shown; ErrContent leaves the card as it was
func (c *Card) HandleInput(in termkey.Input, now time.Time)
func (c *Card) Timeout() (time.Time, bool)          // the region's report wait and a key sequence's, never a deadline of its own
func (c *Card) HandleTimeout(now time.Time)
func (c *Card) Cancel()                             // ends it canceled: the host's end of input, or a prompt withdrawn
func (c *Card) NextEvent() CardEvent
func (c *Card) View(width int) (rows []string, row, col int)
```

* **One region, many cards.** A host keeps one `Card` per waiting prompt and
  shows one at a time in its one region (`WithRegion`); a card keeps its
  highlight and any field's text while another is shown, and `Show` draws it
  again. One engine draws a region at a time, as `ask`'s `WithRegion` says.
* **The zero value is not usable; call `NewCard`. A `Card` is not safe for
  concurrent use: one goroutine drives it, as one drives its region**
  (0030-MADR D3, D4).

### D3. The content

```go
type Content struct {
	Kind    string   // the title's left word: "Permission", "Decision"
	Index   int      // this prompt's place, from 1, drawn with Count: "1 of 4"
	Count   int      // the prompts waiting; at most 1 draws no place and turns Tab off
	From    string   // the title's right part: "minion · tests"
	Subject string   // "Run command"
	Body    []string // lines under the subject: the command
	Details []string // the block ? toggles: the full command, a diff
	List    []Offer  // a list card's choices, in the host's order
	Grid    Grid     // a grid card's choices
	Note    string   // a line under the choices: "“Always” saves: …"
	Extra   []Offer  // the host's further choices, after the rest: "Approve all 4 once"
	Default string   // the offer highlighted first; "" is the recommended one, else the first
}

type Offer struct {
	ID          string // the host's
	Label       string // "Use a JSON file", "Other…"; a grid cell's is its row and column when empty
	Echo        string // the answer in words, left in the scrollback; Label when empty
	Recommended bool
	Field       Field  // FieldNone, FieldRequired ("Other…"), FieldOptional (a reason)
	Prompt      string // the field's prompt; the catalogue's when empty
}

type Grid struct {
	Columns []string  // "once", "session", "project", "everywhere"
	Rows    []GridRow // "Allow", "Reject"
}

type GridRow struct {
	Label string
	Cells []Offer // by column; a zero Offer is a missing cell
}
```

* **`Field`** is an enum with tokens `none`, `required` and `optional`, from
  `internal/enum`.
* **A card is a list card or a grid card,** never both; `Extra` follows
  either.
* **The card draws offers in the host's order.** It does not move the
  recommended offer first: gobble puts it first.
* **`NewCard` and `Update` refuse** what the state table's rows V2 to V7
  and V11 name, with `ErrContent` wrapped with the reason; nothing else is
  an error.

### D4. The layout

Top to bottom, each part cleaned (D9) and never wider than the width:

1. **The host's header,** from `WithHeader(func() string)` as
   `lineedit.WithHeader`: one row, cut with `Ellipsis`, above the frame. The
   batch's status line goes here, with `Dots` (D8).
2. **The frame,** `glyph.Set.Rounded`, drawn when the width is at least
   `MinFrameWidth` (30 cells) and `WithoutFrame` is not given; inside it, one
   space of padding each side.
3. **The title row:** `Kind`, `Join`, the catalogue's "%d of %d" on the left;
   `From` on the right, muted. Too wide: `From` is cut first, then the left.
   No `Kind`, place or `From`: no title row.
4. **The subject and body,** wrapped at spaces with `internal/textwrap`, at
   most `WithSubjectRows` rows (default 8) together; a cut ends in `Ellipsis`
   and the catalogue's "? for more", and when the host gave no `Details`, the
   full subject and body become the details.
5. **The details,** while shown (Q1).
6. **The choices.** A list: one row per offer, `Focus` or a space, its
   number, two spaces, its label wrapped under its own start; the
   recommended one followed by the catalogue's "(%s recommended)" with the
   `Recommended` glyph. A grid: the column heads, then each row's label and
   its cells, each cell its number, the highlighted one after `Focus`; when
   the grid's natural width does not fit, it stacks into one row per present
   cell, row-major, labelled `<row> <Join> <column>` or the cell's `Label`.
7. **The note,** wrapped, muted.
8. **`Extra`,** as list rows, numbered on after the choices.
9. **An open field** replaces its offer's row in a list, or follows the
   grid: the prompt, then the text.
10. **The hint line,** muted: the keys that act now, each a key and a word
    from the catalogue, joined by `Join`, items dropped from the right until
    it fits: move, pick ("1-8"), select, next, details, skip; in a field,
    submit and back.

The cursor's row is the highlighted choice's first row, or the field's, so
a region with a height (`inline.WithHeight`) keeps the choices on the
screen.

### D5. The keys

* **Bound through the keymap,** as `pick` binds its keys: command IDs
  `card.move.up`, `card.move.down`, `card.move.left`, `card.move.right`,
  `card.select`, `card.next`, `card.previous`, `card.details`, `card.skip`
  and `card.field.back`, exported, in two scopes, `CardScope`
  (`kind:card`) and `FieldScope` (`kind:card-field`). `DefaultRules()`:
  up, down, left, right, enter, tab, shift+tab, `?` and esc in `CardScope`;
  tab, shift+tab and esc in `FieldScope`. `WithKeymap(k)` resolves them in
  the program's keymap, so a user's file rebinds them.
* **In the choices,** keys resolve in `CardScope`. **In a field,** they
  resolve in `FieldScope`, then `lineedit.ComposerScope`, so Enter is
  `lineedit`'s submit and the editing keys edit, as `ask`'s reason is
  edited.
* **Digits** are outside the keymap, as `ask`'s answer keys are: a key whose
  text is one digit, held with no modifier but shift and the locks
  (`ask/question.go:41-50`), picks the offer of that number at once.
  `WithoutDigits` turns them off.
* **ctrl+c** is outside the keymap and cancels, in a field too, as in `ask`
  and `pick`.
* **The highlight does not wrap** at any edge.

### D6. What the card tells its host

```go
type CardEvent struct {
	Kind      CardEventKind
	Data      string    // CardWrite: the bytes, in order
	Selection Selection // CardDone
	Shown     bool      // CardDetails: whether the details are shown now
}

type Selection struct {
	ID       string // the offer chosen
	Text     string // its field's text, its spaces trimmed; "" when it has none or it was skipped
	Canceled bool   // ctrl+c, or the host's Cancel
}
```

* **`CardEventKind`:** `CardNone`, `CardWrite`, `CardDone`, `CardNext`,
  `CardPrevious`, `CardSkip` and `CardDetails`, tokens `none`, `write`,
  `done`, `next`, `previous`, `skip` and `details`. A host ignores a kind it
  does not know.
* **Next, previous and skip leave the card live and unchanged.** What
  follows is the host's: show another card, wrap at the first or the last,
  or end this one with `Cancel`.
* **What stays in the scrollback when it is done:** the title's left part
  and the subject, cut to one row, then `Prompt` and the echo (the offer's
  `Echo`, else its label; with text, the catalogue's "%[1]s: %[2]s";
  canceled, the catalogue's "cancel"), as `ask` leaves its answer.
  `WithoutEcho` leaves nothing, for a host that prints its own summary.

### D7. The fields

* **`FieldRequired`** ("Other…"): choosing the offer opens a one-line field
  in its place; Enter with text gives the selection; Enter with nothing but
  spaces does nothing.
* **`FieldOptional`** (a Reject cell's reason): choosing it opens a field
  under the grid, prompt the offer's `Prompt` or the catalogue's "why?
  (enter to skip)"; Enter gives the selection, with or without text.
* **In both:** Esc goes back to the choices with the highlight on the
  offer, and the text is kept until the card ends; Tab and Shift-Tab are
  next and previous, the field kept; digits, `?` and letters are text; a
  bracketed paste is inserted, cleaned to one line, and never submits; the
  text is bounded at `WithTextLimit` bytes, `DefaultTextLimit` 2048, as
  `ask.DefaultReasonLimit` is.
* **A paste outside a field is ignored:** it never picks.

### D8. The typed form, and the dots

* **`Typed`,** for input that is not a terminal, or a host's choice on one
  (a screen reader): `NewTyped(c Content, o ...Option) (*Typed, error)`,
  `Start(width int)`, `HandleLine(line string)`, `Cancel()` and
  `NextEvent() CardEvent`. It writes plain text, no escape byte and no
  colour: the title, the subject and body, the choices numbered (a grid as
  its stacked list), the note, the extras, and the catalogue's prompt
  "answer (%s): ". A line holding a number picks; an offer with a field
  asks for its text on the next line (required: an empty line asks again;
  optional: an empty line skips); `?` writes the details; anything else,
  an empty line included, writes the catalogue's "not an answer" and asks
  again, and never picks the default. Any number of offers can be typed.
* **`Dots(answered []bool, current int, g glyph.Set) string`:** one glyph
  per prompt, `Running` for the current, `Done` for an answered one,
  `Pending` for the rest, a space apart: "● ○ ○ ○", "* - - -" in ASCII. The
  host puts it in its header.

### D9. The look, the words and the text

* **Glyphs** from `WithGlyphs` (`glyph.Unicode()` by default, `glyph.For`
  for the host). `glyph.Set` gains `Recommended` (`★`, `*`) and, if
  0026-PLAN Step 2 has not built it first, `Join` (`·`, `-`) under that
  step's name and forms; each one cell in each tier, `Set` still
  comparable, an addition to `make apicheck`. A grid's borders, the cursor
  (`Focus`), the cut (`Ellipsis`) and the hint's arrows (`Keys`) are the
  set's.
* **Colour,** `WithPaint(Paint)`: `Highlight` on the highlighted choice,
  `Recommended` on its mark, `Muted` on the hint, the asker and the note,
  each a `stream.Style`. The zero `Paint`, the default, writes no SGR. The
  card reads no environment: a host with `NO_COLOR` or an ASCII profile
  passes the zero value. The highlight is always `Focus` and the
  recommended mark always a glyph and a word, so neither is colour alone.
* **Width** in cells under `WithMethod` (`ansi.WcWidth` by default), as
  0023-MADR D2.
* **Text is cleaned once, on the way in,** every host's, model's and
  catalogue's string: by `WithRules`, default `safetext.Line()` with
  `Visible` set, so a removed escape sequence shows `Control`'s mark in what
  is approved, and never below `safetext.Line` (0024-MADR D2's floor).
  SGR in host text is removed unless the host's rules keep it.
* **Words** have message IDs and English defaults in `Messages()`, replaced
  by `WithCatalog`.
* **Windows:** the same engine. `termkey` decodes Windows Terminal's and the
  VT console's keys (shift+tab as `CSI Z`); the console's modes, the legacy
  tier's choice and win32-input-mode stay the host's (0023-MADR D10).

### D10. Tests, examples, documents, release

* **Tests** as the state table maps them, goldens over `tuitest.Matrix`
  {colour, no colour} × {UTF-8, ASCII} × widths 24, 60 and 100; line forms
  on `inlinetest.Screen`, raw and `Cooked`; fuzz targets `FuzzCard` and
  `FuzzTyped`; every test seen failing on its plant first.
* **Examples:** `ExampleCard` and `ExampleTyped`, run with `// Output:`.
* **Documents:** `docs/guides/line-mode.md` gains "Show prompt cards", its Go
  blocks held to the examples by the guides' excerpt check; `card` in
  `docs/architecture.md` and the README; every default in
  `docs/guides/defaults.md` with its control; `CHANGELOG.md`'s
  `Unreleased`, if 0027-PLAN has started it by then.
* **Release:** the next free minor of `v2` when the PLAN's last phase runs,
  `v2.13.0` if nothing is tagged first; 0026-PLAN's own rule (lines 99-101)
  then moves its two tags one minor on. 0 incompatible changes.
* **Consumers:** gobble-cli's 0086-PLAN P7 (Amendment A) moves its
  requirement to that tag and composes its cards; this record changes
  nothing in gobble. pi-go and magic-cli-remote are unaffected: this record
  adds a package and glyph fields and changes no exported name.

### State table

Rows added by the review's question "which case is missing?" are marked †.

*(2026-12-08: [A1](#a1-2026-12-08-the-reviews-findings-and-q1-and-q2-ruled)
decides K17, L9, Q1 and Q2, amends V4, V5, V10, V14, V15, K3, K7, K10, L4,
L11, L12, L14, A1, A4, A7, T1, E4, O3 and G3, and adds 21 rows. Where this
table and A1 differ, A1 holds.)* *(2026-12-08: [A2](#a2-2026-12-08-the-delta-review-record-pass-3)
amends H1, H2, K16, K17, L11, A4, A9, K20 and T9 and adds 7 rows: 127
rows, 0 open. Where they differ, A2 holds.)* *(2026-12-08:
[A3](#a3-2026-12-08-the-p3-builds-review) decides the P3 review's rulings,
amends L9, V19, V20, V15, S4 and S11's outcomes, A1.1 and A1.3, and adds S1
to S13: 140 rows, 0 open. Where they differ, A3 holds.)* *(2026-12-10: [A4](#a4-2026-12-10-the-p5-review) decides the P5 review's rulings, amends A1.7, T1, T2, T9 and A8, and adds T13 to T17: 145 rows, 0 open. Where they differ, A4 holds.)* *(2026-12-10: [A5](#a5-2026-12-10-the-two-questions-a4-put-to-the-owner) rules A4's two questions, amends T4 and T9 and adds T18 and T19: 147 rows, 0 open. Where they differ, A5 holds.)* *(2026-12-10: [A6](#a6-2026-12-10-the-delta-review-of-p5s-passes-2-and-3) rules the delta review's Ask finding, amends T13, T15, T16 and T19 and A5.2: 147 rows, 0 open. Where they differ, A6 holds.)*

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O1 | The owner's card design (2026-12-07/08) | decided | this record, D1 to D10 | none (scope) | none |
| O2 | The owner's order: "go-tui-lib record, then gobble" | decided | this record first; gobble's 0086-PLAN P7 needs its tag | none (scope) | none |
| O3 | The library's published API under the owner's no-backward-compatibility rule | decided | the repository's policy governs it (AGENTS.md, API rules 1, 2, 12): additions only, a minor release | `make apicheck` at release | the gate's own |
| R1 | Extend `ask`, or a new package | decided | a new package, `card` (option A, D1) | none (decision) | none |
| R2 | The type names | decided | the 12 names of D1, clean; reserved on acceptance | `python3 -m tools.verify names`, its output quoted | none: the control run above |
| V1 | A list card: three offers, the second `Recommended`, and a `FieldRequired` "Other…" | decided | four rows numbered 1 to 4 in the host's order; the second marked by `Recommended` and the word | `TestCardLayout/decision` (goldens) | PV1: the recommended moved first by the card |
| V2 | No offers: an empty `List` and `Grid`, or `Extra` alone | decided | `ErrContent`, "no choices" | `TestNewCard/no_choices` | PV2: an empty card accepted |
| V3 | Both `List` and `Grid` | decided | `ErrContent` | `TestNewCard/two_layouts` | PV3: the grid ignored |
| V4 | Two offers of one ID, across list, grid and extras | decided | `ErrContent` naming the ID | `TestNewCard/duplicate_id` | PV4: the second shadows the first |
| V5 | A list or extra offer whose ID or label is empty after cleaning | decided | `ErrContent` | `TestNewCard/empty_offer` | PV5: drawn as a bare number |
| V6 | Two offers `Recommended` | decided | `ErrContent` | `TestNewCard/two_recommended` | PV6: both marked |
| V7 | `Default` naming no offer, or a missing cell | decided | `ErrContent` | `TestNewCard/unknown_default` | PV7: the first highlighted silently |
| V8 | `Default` empty | decided | the recommended offer, else the first present, row-major in a grid | `TestCardKeys/default_highlight` | PV8: the last highlighted |
| V9 | More than nine offers in all | decided | all drawn; digits 1 to 9 pick the first nine; the rest show no digit and are reached by the cursor; the hint says "1-9" | `TestCardKeys/more_than_nine` | PV9: "1" then "0" read as ten |
| V10 | A grid with missing cells (only the once column offered) | decided | a missing cell is blank, skipped by the cursor, its digit unused; a column or row with no cell is not drawn; the others keep their numbers | `TestCardLayout/grid_missing`, `TestCardKeys/missing_cell_digit` | PV10: numbers closed up after a gap |
| V11 | A grid row with more cells than columns, or cells and no columns | decided | `ErrContent` | `TestNewCard/grid_shape` | PV11: cells drawn past the last column |
| V12 | Over-long labels, column heads, words and asker | decided | wrapped or stacked as D4 says; the title's right part cut first; no row wider than the width | `TestCardLayout/long` at 24, 60, 100, and `tuitest.Fits` | PV12: the subject cut instead of wrapped |
| V13 † | Subject and body over `WithSubjectRows` | decided | cut, ending in `Ellipsis` and "? for more"; with no `Details`, the full text becomes the details | `TestCardLayout/subject_bound` | PV13: the tail dropped with no mark |
| V14 | Controls, escape sequences, bidi controls and line breaks in any text, the catalogue's included | decided | cleaned once on the way in, `Visible` marks where a sequence was; never below `safetext.Line` | `TestCardClean` (a table) | PV14: the subject drawn uncleaned |
| V15 | SGR in host text, such as a coloured diff in `Details` | decided | removed, unless `WithRules` keeps SGR | `TestCardClean/sgr` | PV15: SGR kept by default |
| V16 | `Count` at most 1, or `Index` outside 1 to `Count` | decided | no place drawn; Tab off when `Count` is at most 1 (K6) | `TestCardLayout/position` | PV16: "0 of 0" drawn |
| V17 | No `Kind`, place or `From` | decided | no title row | `TestCardLayout/no_title` | PV17: an empty row drawn |
| K1 | ↑↓ in a list; ←→ in a list | decided | ↑↓ move the highlight, no wrap; ←→ do nothing | `TestCardKeys/list_moves` | PK1: ↓ at the last wraps |
| K2 | ↑↓←→ in a grid | decided | ←→ to the next present cell of the row; ↑↓ to the same column, else the nearest present cell, left first; ↓ from the last row reaches `Extra`; no wrap | `TestCardKeys/grid_moves` | PK2: ← at a row's start wraps to the row above |
| K3 | Digits | decided | pick at once, in number order; one with no offer, and 0, do nothing; a keypad digit that types its digit picks | `TestCardKeys/digits` | PK3: a digit matched with ctrl held |
| K4 | Enter | decided | selects the highlight; an offer with a field opens it | `TestCardKeys/enter` | PK4: a Reject cell answered with no field |
| K5 | Tab and Shift-Tab, at any prompt, the first and last included | decided | `CardNext` and `CardPrevious`; the card stays live, its state kept; wrapping is the host's | `TestCardKeys/tab_events` | PK5: the card ends on Tab |
| K6 | Tab with `Count` at most 1 | decided | nothing; the hint omits it | `TestCardKeys/tab_single` | PK6: an event with no other card |
| K7 | `?` | decided | toggles the details and emits `CardDetails`; with none, nothing, and the hint omits it | `TestCardKeys/details` | PK7: an empty block drawn |
| K8 | Esc in the choices | decided | `CardSkip`; the card stays live and unchanged; ending it is the host's | `TestCardKeys/escape` | PK8: Esc ends the card canceled |
| K9 | ctrl+c, in the choices or a field | decided | done, `Canceled`, outside the keymap | `TestCardKeys/ctrl_c`, `…/ctrl_c_in_field` | PK9: ctrl+c typed into the field |
| K10 | The host's `Cancel`: a prompt withdrawn, the end of input | decided | done, `Canceled`; the host knows which | `TestCardEngine/host_cancel` | PK10: `Cancel` ignored while a field is open |
| K11 | A key nothing names; a key release; a key after done | decided | ignored | `TestCardKeys/ignored` | PK11: a release moves the highlight again |
| K12 | A program's keymap rebinding the moves, and a user's file | decided | resolved in `CardScope`; digits and ctrl+c outside it | `TestCardKeys/keymap` | PK12: the defaults used despite `WithKeymap` |
| K13 | `WithoutDigits` | decided | digits do nothing; the numbers stay as labels; the hint omits "pick" | `TestCardKeys/without_digits` | PK13: digits still pick |
| K14 | A program's key sequence awaiting its next key | decided | `Timeout` reports its wait, `HandleTimeout` ends it, as `ask` | `TestCardKeys/sequence_wait` | PK14: the sequence's keys lost |
| K15 | No input for any length of time | decided | the card waits; no deadline of its own, no selection by time | `TestCardEngine/no_timeout` (the clock moved a day) | PK15: a selection at a planted deadline |
| K16 † | Input before the first `Resize` | decided | handled; nothing drawn until `Resize` (amended by A2.3: input before `Show` is ignored) | `TestCardEngine/input_before_resize` | PK16: drawn at width 0 |
| K17 † | Type-ahead: keys typed before the card appeared, Enter among them | ~~open: Q2~~ decided by A1.11 | see A1 | see A1 | see A1 |
| F1 | "Other…" chosen | decided | its row becomes the field; the hint is submit and back | `TestCardField/other_open` (golden) | PF1: the field on a new row |
| F2 | A Reject cell (`FieldOptional`) chosen | decided | the field under the grid, the catalogue's "why? (enter to skip)" | `TestCardField/reason_open` | PF2: the reason asked on the cell's row |
| F3 | Enter in a required field: text; nothing but spaces | decided | done with `ID` and the trimmed text; nothing happens | `TestCardField/other_submit`, `…/other_empty` | PF3: an empty "Other" given |
| F4 | Enter in an optional field, empty | decided | done, `Text` "" | `TestCardField/reason_skip` | PF4: an empty reason refused |
| F5 | Esc in a field | decided | back to the choices, the text kept; no event | `TestCardField/back` | PF5: `CardSkip` from a field |
| F6 | Digits, `?`, letters and space in a field | decided | typed as text | `TestCardField/digits_are_text` | PF6: a digit in the field picks |
| F7 | Editing keys in a field; ↑↓ | decided | `lineedit`'s commands edit; ↑↓ do nothing | `TestCardField/edit` | PF7: ← moves the grid's highlight |
| F8 | Tab and Shift-Tab in a field | decided | next and previous; the field and its text kept for the next `Show` | `TestCardField/tab_keeps_text` | PF8: the text lost |
| F9 | A bracketed paste into a field | decided | inserted, one line, cleaned, bounded; never submits | `TestCardField/paste` | PF9: a pasted newline submits |
| F10 † | A bracketed paste with no field open | decided | ignored: a paste never picks | `TestCardKeys/paste_never_picks` | PF10: the paste's first digit picks |
| F11 | Text over `WithTextLimit` | decided | cut at the limit, on a cluster boundary | `TestCardField/limit` | PF11: the limit unchecked on paste |
| L1 | The decision card at 24, 60 and 100 cells, across the matrix | decided | goldens; every row fits | `TestCardLayout/decision` | PL1: a frame row one cell wide too many |
| L2 | The permission card where the grid fits | decided | the grid, its note, `Extra`, the hint | `TestCardLayout/permission_grid` | PL2: the column heads misaligned under a wide head |
| L3 | The permission card where the grid does not fit | decided | stacked into eight rows, row-major, "Allow · once" | `TestCardLayout/permission_list` | PL3: the grid drawn wider than the width |
| L4 | A resize across the stacking width, both ways, with a cell highlighted and a field open | decided | the same cell highlighted; the field and its text kept | `TestCardResize/stack_unstack` | PL4: the highlight reset |
| L5 | A width under `MinFrameWidth` | decided | no frame | `TestCardLayout/frameless_narrow` | PL5: the frame drawn at 24 |
| L6 | A width of 0 or less | decided | nothing wrapped, as `ask.Layout` | `TestCardLayout/zero_width` | PL6: a panic on a negative width |
| L7 | A re-wrap on a resize: down, keep row, cut | decided | the region redraws by its kind; the card's rows are those of the new width | `TestCardScreen/reflow` (three kinds, raw and `Cooked`) | PL7: rows from the old width |
| L8 | `WithoutFrame` | decided | the same rows, no border glyph | `TestCardLayout/frameless` | PL8: a border glyph left |
| L9 | Details taller than the screen | ~~open: Q1~~ decided by A1.10 | see A1 | see A1 | see A1 |
| L10 | The host's header (`WithHeader`) | decided | one row above the frame, cleaned, cut to the width | `TestCardLayout/header` | PL10: the header wrapped to two rows |
| L11 † | `Show` after another card drew in the shared region | decided | the card's rows replace the region's | `TestCardEngine/show_switch` | PL11: `Show` draws nothing at an unchanged width |
| L12 † | `Update` while shown: a new place, a new count, a changed `Extra` | decided | checked first, `ErrContent` leaving the card as it was; then drawn, the highlight kept by ID, else the default; a field kept while its offer remains | `TestCardEngine/update` | PL12: the highlight reset on every update |
| L13 | Done: the scrollback | decided | the title's left part and the subject on one row, then `Prompt` and the echo; `WithoutEcho` leaves nothing | `TestCardEngine/echo` | PL13: the whole card committed |
| L14 | One move of the highlight | decided | at most the changed rows' text plus 40 bytes (0023-MADR D3's budget) | `TestCardBytes/move` | PL14: a full redraw on each move |
| L15 † | A card taller than the region's height | decided | the cursor's row is the highlight's or the field's, so the window keeps it on screen | `TestCardScreen/height` | PL15: the cursor left on the title row |
| A1 | `NO_COLOR`, an ASCII profile: the zero `Paint` | decided | no SGR; the highlight is `Focus`, the recommended a glyph and a word | the no-colour goldens; `TestCardLayout/no_sgr` | PA1: the highlight drawn by colour alone |
| A2 | Colour on | decided | `Highlight`, `Recommended` and `Muted` where D9 says; nothing else styled | the colour goldens | PA2: the subject styled |
| A3 | ASCII glyphs (`glyph.ASCII()`, the legacy tier) | decided | every byte drawn is ASCII | `TestCardLayout/ascii_only` | PA3: a `★` literal in the card's code |
| A4 | `glyph.Set`'s new fields | decided | `Recommended` (`★`, `*`), and `Join` unless 0026 built it; one cell in each tier; `Set` comparable | `glyph`'s table test, extended | PA4: `Recommended` as `★` in `ASCII()` |
| A5 | Wide and combined clusters (CJK, emoji) under both width methods | decided | measured by the method; no row wider | `TestCardLayout/wide` under `WcWidth` and `GraphemeWidth` | PA5: a label measured in bytes |
| A6 | A Windows console | decided | the same engine; Windows Terminal's bytes for the keys decode and act; the console's modes are the host's | `TestCardKeys/windows_bytes`; the package's tests run on the Windows host | PA6: Shift-Tab bound only to a name `termkey` never yields |
| A7 | A screen reader | decided | `WithoutFrame`, or `Typed` on a terminal; the guide says so | L8's and T1's tests | none: held by PL8 and PT1 |
| A8 | A program's catalogue | decided | every word the card draws has an ID and a default in `Messages()`; a catalogue's text is cleaned | `TestCardCatalog` | PA8: a hint word written in the code |
| T1 | Not a terminal: the content as a numbered list | decided | `Typed` writes plain text: no escape byte, no colour, a grid stacked | `TestTyped/list` (goldens at 60 and 100, UTF-8 and ASCII) | PT1: an SGR written |
| T2 | A valid number; an offer with a field | decided | picks; the field's text read from the next line | `TestTyped/number`, `…/field_line` | PT2: the field skipped |
| T3 | An empty line, a number out of range, a word | decided | "not an answer", asked again; never the default | `TestTyped/invalid`, `…/empty_never_default` | PT3: an empty line picks the default |
| T4 | `?` | decided | the details written, or "no details"; asked again | `TestTyped/details` | PT4: `?` read as an invalid answer |
| T5 | An empty line for a required or an optional field | decided | asked again; skipped | `TestTyped/field_empty` | PT5: a required field skipped |
| T6 | The end of input (the host's `Cancel`) | decided | done, `Canceled` | `TestTyped/eof` | PT6: the default given |
| T7 | More than nine offers | decided | any number picks | `TestTyped/more_than_nine` | PT7: numbers above 9 refused |
| T8 † | A very long line | decided | bounded at the text limit; a choice line over 32 bytes is not an answer | `TestTyped/long_line` | PT8: the whole line kept |
| B1 | `Dots` | decided | one glyph per prompt, current `Running`, answered `Done`, others `Pending`; an out-of-range `current` marks none | `TestDots` | PB1: the current drawn `Pending` |
| E1 | The events | decided | the seven kinds; tokens round-trip | the conformance enum test; `TestCardEngine/events` | PE1: a token changed |
| E2 | No I/O, clock, goroutine or environment | decided | `card` joins `cores` and `charmfree` | `TestCoresAreCharmFree`, `TestNoPackageOwnsTheTerminal` | PE2: a Bubble Tea import in a scratch copy |
| E3 | The contracts of 0030-MADR | decided | the zero value and concurrency stated; `ErrContent` named in the docs; every name documented; an example | `TestStatefulTypesStateTheirContracts`, `TestEveryPackageHasAnExample`, `TestEveryExportedNameIsDocumented`, as they stand at the PLAN's base | PE3: the concurrency sentence removed |
| E4 | Any content, any input stream, any width | decided | no panic; every drawn row fits; one done at most; nothing after done | `FuzzCard`, `FuzzTyped` | PE4: an off-by-one row in the grid |
| E5 † | `ask` after its wrapping moves | decided | its output byte for byte | `ask`'s goldens and fuzz corpus | PE5: the moved `flow` drops the hang |
| G1 | The defaults inventory | decided | each default and its control in `docs/guides/defaults.md` | `TestDefaultsInventory` | PG1: a control named that does not exist |
| G2 | The guide's excerpts | decided | held to `ExampleCard` | `make examples` (the excerpt check) | PG2: an excerpt one line off |
| G3 | The release | decided | the next free minor; 0026-PLAN's tags move by its own rule | `make apicheck`: 0 incompatible | the gate's own |
| G4 | gobble-cli | decided | its 0086-PLAN P7 composes the cards after the tag; nothing changes in gobble here | none (scope) | none |
| X1 | Multi-select | out of scope | gobble's 0086-PLAN Amendment A (P4) asks exactly three options a question; 0023-MADR D10 leaves a line-mode multi-select unbuilt; a later record if a consumer asks | none | none |
| X2 | A Bubble Tea form (`card/cardtea`) | out of scope | gobble's TUI is out of its 0086's scope (I13); a later record | none | none |
| X3 | The batch status line's and the closing line's words | out of scope | the host's text (the owner); the card gives `WithHeader` and `Dots` | none | none |
| X4 | A paste without bracketed paste | out of scope | the keys are keys and the card cannot tell; bracketed paste is the host's (0023-MADR D3, D10); the guide says so | none | none |
| X5 | Two engines drawing one region at once | out of scope | a host's misuse, as `ask.WithRegion`'s doc says | none | none |
| X6 | Mouse input | out of scope | 0023-MADR D10 | none | none |
| Q1 | Details taller than the screen (L9) | ~~open~~ decided by A1.10 | as L9 | as L9 | as L9 |
| Q2 | Type-ahead (K17) | ~~open~~ decided by A1.11 | as K17 | as K17 | as K17 |

Rows: 99. Decided 89 (O1 to O3, R1, R2, V1 to V17, K1 to K16, F1 to F11, L1
to L8 and L10 to L15, A1 to A8, T1 to T8, B1, E1 to E5, G1 to G4); out of
scope 6 (X1 to X6); open 4: Q1 and Q2, and L9 and K17, which point at them.
The record is `proposed`. Rows V13, K16, K17, F10, L11, L12, L15, T8 and E5
were added by the question "which case is missing?". *(Counts as first
drafted; A1's recount holds: 120 rows, 0 open.)*

### Consequences

* Good, because gobble's CLI phase composes the cards and writes no card
  mechanics, as its 0032-MADR D5 asks of every terminal element.
* Good, because `ask` and its consumers are untouched, and the release has
  no incompatible change.
* Good, because a paste never answers, every approved command is visible or
  marked as cut, and nothing selects by time.
* Neutral, because a host keeps one engine per waiting prompt and chooses
  which one the region shows.
* Bad, because `card` is one more core in `cores`, with its own goldens and
  fuzz targets.
* Bad, because the cursor, the digits and the fields are a larger key
  surface than `ask`'s, and each key has a row to hold.

### Confirmation

The PLAN's phases: every decided row's test seen failing on its plant on a
scratch copy before it is committed; `ask`'s goldens unchanged;
`TestCoresAreCharmFree` with `card` listed, on Linux, macOS and Windows;
`make apicheck` 0 incompatible changes; the package's tests on the Windows
host; `code-reviewer` within two passes.

## Pros and Cons of the Options

### A. A new package, `card`

* Good, because `ask` keeps one meaning, and its contract, goldens and
  consumers do not move.
* Good, because the card's keys, fields and events are designed for it, not
  gated behind a mode.
* Good, because every behaviour is new and opt-in by construction: a host
  that does not import `card` sees no change (rule 12).
* Neutral, because the wrapping `ask` has is shared through an internal
  package rather than copied.
* Bad, because one more package, its names and its defaults.

### B. Extend `ask`

* Good, because one package for every prompt.
* Neutral, because every change is an addition the policy allows.
* Bad, because "one key, no enter" and "a key no answer shows is ignored"
  hold only with the mode off, so `Asker` is two components under one name.
* Bad, because `ask.Layout`'s pure gobble-0029 layout cannot draw a frame,
  a cursor or a grid without a second layout behind the same name.
* Bad, because every `ask` test runs twice, with and without the mode.

### C. A card that wraps an `Asker`

* Good, because the frame and the hint are drawn once around a proven
  engine.
* Bad, because an `Asker` has no cursor, grid, field per choice or
  navigation event, so C needs B first.

## More Information

### Open cases

Each: three options, the recommended first, each with its cost.

* **Q1. Details taller than the screen (L9).** `?` shows a host block: a
  full command, a diff of hundreds of lines.
  1. *(Recommended)* In the card, between the body and the choices, cut to
     `WithDetailRows` rows (default 12), ending in the catalogue's "… %d more
     lines"; a second `?` hides them; the host prints the whole block above
     the region itself when it wants (`inline.Region.Print`). Cost: a long
     diff is not wholly readable inside the card; one more option.
  2. `?` prints the whole block into the scrollback above the card, once per
     press, and the card stays as it was. Cost: not a toggle; each press
     adds the block to the scrollback again.
  3. In full inside the card, the region's height windowing around the
     cursor's row. Cost: on a short terminal the block's head scrolls out
     of reach while the card is up.

  *Ruled 2026-12-08 by the owner: option 1, "Cut in card + full above
  (Recommended)" (A1.10).*
* **Q2. Type-ahead (K17).** With Allow·once highlighted first, an Enter
  typed just before the card appears approves a command never seen. gobble
  drops queued input before it asks (`internal/cli/permission.go:257`).
  1. *(Recommended)* `WithArmDelay(d)`: for `d` after the card first draws,
     by the `now` the host gives, Enter and digits are dropped while moves,
     Tab, `?`, Esc and ctrl+c act; 0, the default, arms at once. Cost: one
     option and one row; a person who answers within `d` presses again.
  2. The host's alone: each host drops queued input before the first draw,
     as gobble does, and the guide says so; the card has no guard. Cost: a
     key typed between the host's flush and the draw still selects.
  3. Enter selects only after the highlight has moved or a digit has been
     typed; digits always pick. Cost: the default answer takes two keys,
     every time.

  *Ruled 2026-12-08 by the owner: option 1, "Short arm delay
  (Recommended)" (A1.11).*

### Evidence index

| Claim | Source |
| :--- | :--- |
| `ask`'s engine, keys and paste | `ask/asker.go:35-58`, `:122-181`, `:132-136`, `:146`; `ask/doc.go:20`; `ask/question.go:31-50` |
| `ask`'s layout and wrapping | `ask/layout.go:12-18`, `:24-62`, `:79-201` |
| the one-line field | `internal/lineinput/lineinput.go:59-73`, `:233`, `:364` |
| scopes, rules and a header | `lineedit/keys.go:40`; `lineedit/options.go:62`; `pick/keys.go:14-64`; `pick/options.go:91-95` |
| the region's height | `inline/options.go:55-58` |
| the glyphs | `glyph/glyph.go:43-70`, `:118-126`, `:151-159` |
| the cores and shared names | `internal/conformance/charmfree_test.go:18-43`; `internal/conformance/conformance_test.go:473` |
| gobble's prompt | gobble-cli `internal/cli/permission.go:80-112`, `:117-138`, `:185-239`, `:247-283` |
| gobble's need | gobble-cli 0086-PLAN Amendment A, P4 and P7 (untracked, read 2026-12-08) |
| 0026's glyph and release rule | [0026-PLAN-agent-widgets.md](0026-PLAN-agent-widgets.md) lines 99-101, 167-171 |
| the names check | `python3 -m tools.verify names` at `3275745`: the planned set clean; `Styles` clashing with `theme`; the control set `Response`, `Choice`, `Entry` reported |
| A1's sources | `ask/asker.go:111-117`, `:170`, `:248`, `:330-333`; `safetext/rules.go:26-27`, `:62-75`; `keymap/normalize.go:35`; gobble-cli `internal/cli/permission.go:97`, `:130-133`, `:273-275`; [0026-PLAN-agent-widgets.md](0026-PLAN-agent-widgets.md) lines 95-101, 107 |

## Amendments

### A1 (2026-12-08): the review's findings, and Q1 and Q2 ruled

An independent review of this record found three blockers and six
ambiguous or missing rows, and listed test gaps. The owner ruled every
finding, and Q1 and Q2, on 2026-12-08, relayed by the coordinator; each
ruling is the recommended option. The record stays `proposed` until the
owner accepts it. Where D1 to D10 or the state table differ from this
amendment, this amendment holds.

#### The rulings

| Item | Finding | The owner's ruling, quoted | Amends |
| :--- | :--- | :--- | :--- |
| A1.1 | Blocker: a hidden card's `Resize`, `Update` or `Cancel` would write into the region another card is drawing in, as `ask`'s `Resize` (`ask/asker.go:111-117`) and `finish` (`:330-333`) write | "Only the shown card writes (Recommended)" | D2; K10, L11, L12 |
| A1.2 | Blocker: a card the host ends (withdrawn, approved with its siblings, settled by a rule) could only echo "cancel" | "Finish(id, text) (Recommended)" | D2, D6; K10 |
| A1.3 | Blocker: `safetext.Line` hides what a command holds; `Command` and `Strict` are the approval presets (`safetext/rules.go:62-75`) | "Command rules for the subject (Recommended)" | D9; V14, V15 |
| A1.4 | A grid cell with its own words, such as gobble's "(hides the tool)" (`internal/cli/permission.go:130-133`), had no place in the grid; nor had a recommended cell | "Footnote mark under grid (Recommended)" | D3, D4 item 6; A4 |
| A1.5 | A `glyph.Set` with empty fields would draw nothing where a glyph carries meaning | "Fill from defaults (Recommended)" | D9; A1 |
| A1.6 | A digit "picks at once" (K3) against a field it should open (D7); the stacked grid's ←→, ↑ from `Extra` and the hint's numbers unsaid | "Digit = Enter; grid keys kept (Recommended)" | D4 item 10, D5; K3, K1, K2, L3, L4 |
| A1.7 | `Typed` had no next, previous or skip, and its line handling was unsaid | "Words for next/prev/skip (Recommended)" | D8; A7 |
| A1.8 | The release against 0026: its PLAN still names `v2.12.0` as the latest tag (lines 99, 107) though `v2.12.1` is tagged | "Check + fix 0026's tags (Recommended)" | D10; G3 |
| A1.9 | IDs were cleaned like text, and a missing cell was a zero `Offer` | "Validate, return raw (Recommended)" | D3; V4, V5, V10 |
| A1.10 | Q1 | "Cut in card + full above (Recommended)" | D4 item 5; L9 |
| A1.11 | Q2 | "Short arm delay (Recommended)" | D5; K17 |

#### What changes

* **A1.1, the shown card.** A card is hidden from `NewCard` until `Show`,
  and hidden again by `Hide`; the host shows one card at a time. A hidden
  card writes nothing: `Resize` stores the width, `Update` stores the
  content, input is ignored, and `Cancel`, `CancelWith` and `Finish` end it
  silently, with `CardDone` and no `CardWrite`. ~~`Show(width int)`~~
  `Show(width int, now time.Time)` (A2.1) makes it
  the shown card: it gives the region the width (the region's `Resize`)
  when it differs from the last this card gave, and draws; a card never
  resized takes the width `Show` gives. D2's sketch becomes:

  ```go
  func (c *Card) Show(width int)                   // superseded by A2.1: Show(width int, now time.Time)
  func (c *Card) Hide()                            // writes nothing from now on, until Show
  func (c *Card) Resize(width int, now time.Time)  // shown: the region's resize and a draw; hidden: stored
  func (c *Card) Update(content Content) error     // shown: drawn; hidden: stored
  func (c *Card) Finish(id, text string) error     // A1.2
  func (c *Card) Cancel()                          // the echo is the catalogue's "cancel"
  func (c *Card) CancelWith(echo string)           // A1.2: the host's echo
  ```

* **A1.2, ended by the host.** `Finish(id, text)` ends the card as if the
  person had chosen offer `id` with `text`: `CardDone` with that
  `Selection`, and, when shown, the offer's echo left in the scrollback as
  D6 says. An `id` no offer has is `ErrContent`, the card unchanged.
  `CancelWith(echo)` ends it canceled with the host's words as the echo,
  cleaned as a label: gobble's "withdrawn: <title>". After done, both do
  nothing and `Finish` returns nil.
* **A1.3, cleaning per field.** `Body` lines are cleaned by
  `safetext.Command()`: every control, each bidirectional and format
  character and each ESC shown escaped, on one line, so what is approved is
  what runs. `Details` lines by `Command()`, or by `safetext.Strict()` with
  `Visible` when the new `Content.Diff` is true (~~a diff keeps its tabs~~
  its tabs expanded to spaces, A2.2; a removed sequence shows `Control`'s
  mark). `Kind`, `From`, `Subject`,
  labels, `Note`, echoes, the catalogue's words and typed text keep
  `WithRules`, default `safetext.Line()` with `Visible`, never below
  `Line`. `WithRules` does not reach `Body` or `Details`.
* **A1.4, notes under the grid.** A grid cell's `Label` is an addition to
  its row and column words, no longer a replacement. In the grid, such a
  cell's number carries the new glyph `Footnote` (`†`, ASCII ~~`^`~~ `+`,
  A2.8), and one
  line under the grid reads `Footnote` and the label; a `Recommended` cell
  carries `Recommended` beside its number, and the line under the grid
  reads the catalogue's "(%s recommended)" with the cell's row and column.
  More than one such line stacks the grid. In the stacked form each row
  reads `<row> <Join> <column>`, then its label, then its mark.
* **A1.5, glyph fields.** Each empty field of the `glyph.Set` given,
  inside the borders and `Keys` too, is filled from ~~`glyph.Unicode()`'s~~
  the matching tier's set (A2.5), as
  `safetext.Rules.Glyphs` fills an empty `Control` (`safetext/rules.go:26-27`).
* **A1.6, keys.** A digit acts as Enter on its offer: the highlight moves
  to it and it is chosen, or its field opens. A stacked grid keeps ←→,
  which move among the present cells of the highlighted cell's grid row;
  ↑↓ move through the list. ↑ from `Extra` returns to the cell last
  highlighted, else the first present cell of the last row. The hint names
  only the numbers that exist, runs joined: "1 5", "1-4", ~~"1-8 9"~~
  "1 5 9" (A2.7).
* **A1.7, `Typed`.** The catalogue's words for next, previous and skip
  ("next", "prev", "skip"), compared without case, emit `CardNext`,
  `CardPrevious` and `CardSkip`, and `Typed` stays live; the prompt names
  them. Each line is trimmed of a trailing `\r` and of spaces and tabs at
  both ends; leading zeros are accepted ("07" is 7); a sign or a point is
  not an answer. A field's text line is cleaned as typed text is (A1.3).
* **A1.8, the release.** Before the tag, P6 checks that `v2.12.1..HEAD`
  carries no 0026 API: no `diffview`, `agentui` or `agentui/agentuitea`
  package and no `glyph.Set` field of 0026's but `Join`; if it does, P6
  stops and asks. P0 adds a dated note to
  [0026-PLAN-agent-widgets.md](0026-PLAN-agent-widgets.md) correcting its
  stale tag names (lines 99 and 107: `v2.12.0` is no longer the latest),
  records only.
* **A1.9, IDs.** IDs are checked for duplicates, compared as given, never
  drawn, and returned exactly as given in `Selection.ID`, as `ask` returns
  the caller's answer (`ask/asker.go:170`, `:248`). An empty `ID` marks a
  missing grid cell, whatever its label; a list or extra offer still needs
  one (V5).
* **A1.10, Q1.** `WithDetailRows(n)`, `DefaultDetailRows` 12: the details
  are drawn between the body and the choices, cut at `n` rows with the
  catalogue's "… %d more lines"; a second `?` hides them; the whole block
  is the host's to print above the region (`inline.Region.Print`).
* **A1.11, Q2.** `WithArmDelay(d)`, 0 by default (gobble sets one): for `d`
  after the card's first draw, by the `now` the host gives, Enter and
  digits are dropped; moves, Tab, `?`, Esc and ctrl+c act.
* **New names:** none of type; `glyph.Set.Footnote`, `Content.Diff`, the
  methods `Hide`, `Finish` and `CancelWith`, the options `WithDetailRows`
  and `WithArmDelay`, and `DefaultDetailRows`.

#### Rows amended

| Row | Amended outcome | Test | Plant |
| :--- | :--- | :--- | :--- |
| V4 | duplicates compared as given (A1.9) | `TestNewCard/duplicate_id` | PV4 |
| V5 | a list or extra offer with an empty `ID`, or an empty label after cleaning: `ErrContent` | `TestNewCard/empty_offer` | PV5 |
| V10 | a missing cell is one with an empty `ID` (A1.9) | `TestCardLayout/grid_missing`, `TestCardKeys/missing_cell_digit` | PV10 |
| V14 | the label-like fields A1.3 names: `WithRules`, default `Line` with `Visible` | `TestCardClean` | PV14 |
| V15 | SGR in `Body` or `Details`: shown escaped, or removed with a mark under `Diff`; in labels: removed unless `WithRules` keeps it | `TestCardClean/sgr` | PV15 |
| K3 | a digit acts as Enter on its offer (A1.6) | `TestCardKeys/digit_is_enter` | PK3: a digit on a Reject cell answers without its field |
| K7 | also `?` reported as shift+/ with text "?" by a kitty terminal (`keymap/normalize.go:35`) | `TestCardKeys/details`, `…/details_kitty` | PK7, PK7b: `?` matched by its code alone |
| K10 | `Cancel` on a shown card echoes "cancel"; on a hidden one it is silent; `CancelWith` gives the host's echo | `TestCardEngine/host_cancel` | PK10 |
| K17 | decided: A1.11 | `TestCardKeys/arm_delay` | PK17: a digit accepted inside the delay |
| L4 | also with the details shown: they stay shown | `TestCardResize/stack_unstack` | PL4, PL4b: the details hidden by a resize |
| L9 | decided: A1.10 | `TestCardLayout/details_bound` | PL9: every detail row drawn past the bound |
| L11 | `Show(width)` of a hidden card replaces the region's rows | `TestCardEngine/show_switch` | PL11 |
| L12 | `Update` on a hidden card stores and writes nothing | `TestCardEngine/update` | PL12 |
| L14 | also one key typed in an open field: at most the changed text plus 40 bytes | `TestCardBytes/move`, `…/typing` | PL14, PL14b: the field's row redrawn whole per key |
| A1 | also with the glyph fields filled (A1.5) | as before | PA1 |
| A4 | also `Footnote` (`†`, ~~`^`~~ `+` by A2.8) | `glyph`'s table test, extended | PA4 |
| A7 | `Typed` and `WithoutFrame` write no border glyph and no ESC | `TestTyped/screen_reader`, `TestCardLayout/frameless` | PA7: `Typed` writes a border glyph |
| T1 | goldens also at 24 cells | `TestTyped/list` | PT1 |
| E4 | its own plant | `FuzzCard`, `FuzzTyped` | PE4: a second `CardDone` after `Cancel` |
| O3 | its own plant | `make apicheck` | PO3: a scratch copy retyping an `ask.Question` field is reported incompatible |
| G3 | the next free minor, after A1.8's check | `make apicheck`; P6's 0026 check | PG3: a scratch branch with an `agentui` stub after `v2.12.1` is reported |
| Q1, Q2 | decided: A1.10, A1.11 | as L9, K17 | as L9, K17 |

#### Rows added

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| H1 | A hidden card is resized, updated, given input, canceled or finished | decided | it writes nothing; it stores the width and content, ignores input, and ends with `CardDone` and no `CardWrite` (A1.1) | `TestCardEngine/hidden_is_silent` | PH1: a hidden `Cancel` commits |
| H2 | `Show` of a card never resized | decided | drawn at `Show`'s width, the region given it first | `TestCardEngine/show_width` | PH2: drawn at width 0 |
| N1 | `Finish(id, text)` on a shown card; after done | decided | `CardDone` with that `Selection`; the offer's echo, with the text, left in the scrollback; after done nothing | `TestCardEngine/finish_shown` | PN1: the echo "cancel" |
| N2 | `Finish` with an `id` no offer has | decided | `ErrContent`; the card unchanged and live | `TestCardEngine/finish_unknown_id` | PN2: the card ended canceled |
| N3 | A prompt withdrawn while shown: gobble's "withdrawn: <title>" | decided | `CancelWith` leaves the host's words as the echo, cleaned | `TestCardEngine/cancel_with_echo` | PN3: the echo ignored |
| N4 | "Approve all K once": the shown card and its hidden siblings | decided | the host `Finish`es each with its allow-once ID; the shown one echoes, the hidden ones write nothing | `TestCardEngine/approve_all_siblings` | PN4: a hidden sibling writes its echo |
| N5 | A prompt settled by a saved rule while queued or shown | decided | the host ends it with `Finish` (the rule's offer and its echo) or `CancelWith` (its words) | `TestCardEngine/settled_by_rule` | PN5: `Finish` ignored on a shown card with a field open |
| V18 | A `Body` line holding a bidi override, a zero-width character, a C0 control and an escape sequence | decided | each shown escaped on the card, on one line (A1.3) | `TestCardClean/body_payload` (golden) | PV18: `Body` cleaned with `Line` |
| V19 | `Details`, with and without `Diff` | decided | `Command()`; with `Diff`, `Strict()` with `Visible`, tabs kept | `TestCardClean/details_rules` | PV19: `Diff` ignored |
| C1 | A grid cell with its own label | decided | `Footnote` on its number and one line under the grid; its words after the row and column when stacked (A1.4) | `TestCardLayout/cell_note` | PC1: the label drawn inside the grid |
| C2 | A `Recommended` grid cell | decided | `Recommended` beside its number and one line under the grid | `TestCardLayout/cell_recommended` | PC2: the mark drawn with no line under the grid |
| C3 | Two or more notes under the grid | decided | the grid stacks | `TestCardLayout/notes_stack` | PC3: two note lines under a grid |
| A9 | A `glyph.Set` with empty fields, the zero `Set` among them | decided | each empty field filled from `glyph.Unicode()` (A1.5) | `TestCardLayout/empty_glyphs` | PA9: an empty `Focus` drawn as nothing |
| K18 | ←→ in a stacked grid | decided | move among the present cells of the highlighted cell's grid row | `TestCardKeys/stacked_left_right` | PK18: ←→ do nothing when stacked |
| K19 | ↑ from `Extra` | decided | back to the cell last highlighted, else the last row's first present cell | `TestCardKeys/up_from_extra` | PK19: always the last row's first cell |
| K20 | The hint's numbers | decided | only the numbers that exist, runs joined | `TestCardLayout/hint_numbers` | PK20: "1-8" with only the once column |
| T9 | The words for next, previous and skip typed | decided | `CardNext`, `CardPrevious`, `CardSkip`; `Typed` stays live | `TestTyped/navigation_words` | PT9: "skip" read as not an answer |
| T10 | A line with a trailing `\r`, spaces or tabs; leading zeros; a sign or a point | decided | trimmed; "07" is 7; a sign or a point is not an answer | `TestTyped/trim_and_zeros` | PT10: "1\r" refused |
| T11 | A field's text line in `Typed` | decided | cleaned as typed text, bounded | `TestTyped/field_cleaned` | PT11: an ESC returned in `Text` |
| I1 | An offer ID holding spaces, controls or ESC | decided | returned in `Selection.ID` byte for byte; never drawn (A1.9) | `TestCardEngine/raw_ids` | PI1: the ID cleaned |
| I2 | A grid cell with an empty `ID` and a label | decided | a missing cell | `TestCardLayout/empty_id_missing` | PI2: the labelled cell drawn and numbered |

#### Recount

Rows: 120. Decided 114: the 89 first decided, K17, L9, Q1 and Q2, and the
21 added (H1, H2, N1 to N5, V18, V19, C1 to C3, A9, K18 to K20, T9 to
T11, I1, I2). Out of scope 6 (X1 to X6). Open 0. *(A2's recount holds:
127.)*

#### Follow-ups, not rows

* `docs/glossary.md` gains a line separating this record's "prompt card"
  from 0026's "tool card", when this record is accepted.
* gobble-cli's: its transcript recorder (`internal/cli/permission.go:273-275`)
  receives only the echo rows once a card is done; and the card lifts its
  silent cap of nine options (`:97`). Both are for gobble's 0086-PLAN P7.

### A2 (2026-12-08): the delta review, record pass 3

A delta review of A1 closed every finding and test gap of the first review
and found two blockers and nine loose ends. This is the record's third
pass, a failure of the record by the global rule; the owner chose "Apply,
confirm, accept (Recommended)" and approved the resolutions below, relayed
by the coordinator. The record stays `proposed` until the owner accepts it.
Where D1 to D10, the state table or A1 differ from A2, A2 holds; the text
it supersedes is struck through in place.

#### What changes

| Item | Finding | Resolution | Amends |
| :--- | :--- | :--- | :--- |
| A2.1 | Blocker: `Show` calls the region's `Resize(width, now)` (`inline/region.go:210`), and A1.11's arm delay starts at the first draw, now inside `Show`; a signature is permanent once tagged | `Show(width int, now time.Time)`: `now` goes to the region's `Resize` and starts the arm delay | A1.1's sketch; H2, K17, L11 |
| A2.2 | Blocker: "a diff keeps its tabs" cannot hold: a raw tab has no cell width, and the sanitize floor flattens tabs (`internal/sanitize/sanitize.go:134`) | after cleaning, each tab in a `Diff` details line is expanded to spaces to the next stop of 8 cells, counted from the line's start under the width method | A1.3 |
| A2.3 | `Resize`'s first call no longer draws (A1.1), and K16 spoke of `Resize` | `Show` is the one call that first draws; input before the first `Show` is ignored, as on any hidden card; P6's `ExampleCard` calls `Show` | D2's sketch, K16, H1; PLAN P6 |
| A2.4 | H1 named no deadline | a hidden card's `Timeout` reports none and its `HandleTimeout` writes nothing | H1 |
| A2.5 | A1.5's fill from `glyph.Unicode()` breaks A3 for an ASCII set | an empty field is filled from the matching tier: from `glyph.ASCII()` when every non-empty field of the set given is ASCII, else from `glyph.Unicode()`; the zero `Set` gets `glyph.Unicode()` | A1.5; A9 |
| A2.6 | `Finish` could give what no person could | `Finish(id, "")` on a `FieldRequired` offer, and `Finish` with text on an offer with no field, are `ErrContent`, the card unchanged and live | A1.2 |
| A2.7 | "1-8 9" does not join a run | the hint's examples are "1 5", "1-4" and "1 5 9"; 1 to 9 all present is "1-9" | A1.6; K20 |
| A2.8 | ASCII `Footnote` `^` is ASCII `Control` (`glyph/glyph.go:161`) | ASCII `Footnote` is `+`; a test holds `Footnote` apart from `Control` and from `Recommended` in each tier | A1.4; A4 |
| A2.9 | In `Typed`, a field's text line holding "skip", "next" or "prev" | text, not navigation: the words act only where a choice is asked | A1.7; T9, T11 |
| A2.10 | `Hide` writes nothing, so the card's rows stay on the screen | the guide says so: the host clears them with the region's `Clear`, or replaces them with another card's `Show` | A1.1 |
| A2.11 | Text being approved in `Subject` is cleaned by `Line`, which flattens what `Command` would show (gobble puts the command in its title today, `internal/cli/permission.go:87`) | `Content.Subject`'s doc and the guide say: the text approved goes in `Body`; `Subject` is a short label. gobble's 0086 is told by a note there | D3, A1.3 |

#### Rows amended

| Row | Amended outcome | Test | Plant |
| :--- | :--- | :--- | :--- |
| H1 | also: `Timeout` reports none and `HandleTimeout` writes nothing while hidden | `TestCardEngine/hidden_is_silent` | PH1, PH1b: a hidden card's `Timeout` reports the region's wait |
| H2 | `Show(width, now)` of a card never resized: the region's `Resize(width, now)`, then the draw | `TestCardEngine/show_width` | PH2 |
| K16 | input before the first `Show` is ignored | `TestCardEngine/input_before_show` | PK16b: a digit before `Show` picks |
| K17 | the delay counted from the `now` of the `Show` that first drew | `TestCardKeys/arm_delay` | PK17 |
| L11 | `Show(width, now)` | `TestCardEngine/show_switch` | PL11 |
| A4 | ASCII `Footnote` `+`; `Footnote`, `Control` and `Recommended` differ in each tier | `glyph`'s table test, extended | PA4b: `Footnote`'s ASCII form `^` |
| A9 | filled from the matching tier | `TestCardLayout/empty_glyphs`, with a `glyph.ASCII()` whose `Focus` is empty | PA9b: that `Focus` filled as `▸` |
| K20 | "1 5", "1-4", "1 5 9", "1-9" | `TestCardLayout/hint_numbers` | PK20 |
| T9 | the words act only where a choice is asked | `TestTyped/navigation_words` | PT9 |

#### Rows added

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| W1 | `Show(width, now)` | decided | `now` reaches the region's `Resize` and starts the arm delay (A2.1) | `TestCardEngine/show_now` | PW1: `Show` gives the region a zero time |
| V20 | A tab in a `Diff` details line | decided | expanded to spaces to the next stop of 8 cells; no raw tab drawn (A2.2) | `TestCardClean/diff_tabs` | PV20: a raw tab left in a row |
| N6 | `Finish(id, "")` on a `FieldRequired` offer | decided | `ErrContent`; the card unchanged and live (A2.6) | `TestCardEngine/finish_required_empty` | PN6: an empty "Other" given |
| N7 | `Finish(id, text)` with text, on an offer with no field | decided | `ErrContent`; the card unchanged and live (A2.6) | `TestCardEngine/finish_text_without_field` | PN7: the text returned in `Selection` |
| H3 | `Hide` on a shown card | decided | writes nothing; the rows stay until another card's `Show` or the host's region `Clear`; the guide says so (A2.10) | `TestCardEngine/hide_leaves_rows` | PH3: `Hide` clears the region |
| T12 | "skip", "next" or "prev" on a field's text line in `Typed` | decided | the field's text (A2.9) | `TestTyped/words_in_field_are_text` | PT12: "skip" on a field line emits `CardSkip` |
| U1 | The text being approved | decided | goes in `Body`, as `Subject`'s doc and the guide say; the same payload is drawn escaped in `Body` and flattened in `Subject` (A2.11) | `TestCardClean/approval_text_in_body` (golden) | PU1: `Body` cleaned as `Subject` |

#### Recount

Rows: 127. Decided 121: A1's 114 and the 7 added here (W1, V20, N6, N7,
H3, T12, U1). Out of scope 6 (X1 to X6). Open 0.

#### Follow-up, not a row

* gobble-cli's 0086 gets a note: its permission card puts the command in
  `Body`, not in the title (`internal/cli/permission.go:87`).

### A3 (2026-12-08): the P3 build's review

The code review of P3's first pass (a pass to fix, by the coordinator) found
four things the owner ruled on, and six that need no ruling. The owner's
rulings of 2026-12-08, relayed by the coordinator, are quoted below. Where
D1 to D10, the state table, A1 or A2 differ from A3, A3 holds. The record
stays `accepted`.

#### The rulings

| Item | Finding | The owner's ruling, quoted | Amends |
| :--- | :--- | :--- | :--- |
| A3.1 | P3 touched `docs/architecture.md`, `docs/guides/defaults.md` and `internal/conformance/enums_test.go`, which its PLAN's file list does not name | "Approve as a dated deviation (Recommended)" | PLAN P3 |
| A3.2 | The details' "… N more lines" counted wrapped rows, so N changed with the width | "Source lines left out (Recommended)" | A1.10; L9 |
| A3.3 | A diff's bidirectional and zero-width characters were dropped by `Strict` with no sign | "Show them visibly in diffs (Recommended)" | A1.3, A2.2; V19, V20 |
| A3.4 | A label with kept SGR could leave a colour open past its row, and kept links had no scheme default | "Reset per row + safe schemes (Recommended)" | A1.3; V15 |

#### What changes

* **A3.1.** The three files are P3's, with the reasons the PLAN's execution
  record gives: the enum table must name `card.Field` or
  `TestEveryEnumRoundTrips` fails; `docs/guides/defaults.md` takes each
  default in the phase that adds it (the PLAN's rule 7); `docs/architecture.md`
  lists the cores and the package's place.
* **A3.2.** `WithDetailRows(n)` bounds the detail rows to `n`: when the
  rows of all the lines fit, all are shown; else whole source lines are shown
  while they fit in `n - 1` rows, then the catalogue's "… K more lines",
  where K is the number of the details' own lines not wholly shown. A first
  line too long for the room shows its first `n - 1` rows and counts among
  the K. K is the same at any width where the same lines are shown.
* **A3.3.** A `Diff` details line is cleaned by `safetext.Strict()` with its
  `Escape` option: tabs and line breaks kept, and every control, escape
  sequence, bidirectional and zero-width character shown as the escape
  `strconv.QuoteToASCII` writes (`\u202e`, `\u200b`, `\x1b`), none dropped.
  Tabs are then expanded to stops of 8 cells (A2.2). A mark is the escape's
  text: `safetext` has no rule that marks a dropped non-sequence character
  with `Control`'s glyph, and none is added here.
* **A3.4.** A row that carries SGR the rules kept ends with a reset, and a
  row that leaves a kept link open ends it, so no style runs past the row,
  into the border or the next row. Rules that keep SGR and links
  (`KeepSGR`) and name no `LinkSchemes` keep `http`, `https` and `mailto`
  only; a program that names schemes has its own.
* **Without a ruling, decided as rows.** A kept escape sequence is one
  unit of no width: it is not split across rows, and a space inside one is
  not a break (S6). A label of spaces or tabs is empty (S7). The floor of
  `safetext.Line` holds under weaker `WithRules` (S8). Text being approved
  is broken by cluster, at the width, with no space dropped at a wrap point
  or at a line's end (S9), so `Body` and `Details` are not wrapped at
  spaces; the subject and labels still are (D4 item 4, for them).

#### Rows added

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S1 | The P3 build's three files outside its PLAN's list (A3.1) | decided | approved as P3's | none (scope) | none |
| S2 | Details taller than their rows, at two widths | decided | the count is of the details' own lines not wholly shown; the same count for the same lines at any width (A3.2) | `TestCardLayout/details_count` | PS2: the count is of rows |
| S3 | A bidirectional or zero-width character, or an escape sequence, in a `Diff` details line | decided | shown escaped, none dropped; tabs still expanded (A3.3) | `TestCardClean/diff_visible`, `…/details_rules` | PS3: the drop is silent again |
| S4 | A label with an unterminated kept SGR, or an unterminated kept link | decided | its row ends with a reset, or the link's end, before the border (A3.4) | `TestCardClean/sgr_reset` | PS4: no reset; PS4b: the link left open |
| S5 | Rules that keep links and name no schemes; a program that names its own | decided | `http`, `https` and `mailto` only; a `file:` link is removed; the program's own schemes stand (A3.4) | `TestCardClean/link_schemes` | PS5: every scheme kept |
| S6 | A kept SGR or OSC 8 sequence at a wrap point, with a space inside it | decided | the sequence is whole on one row; no row holds half of one | `TestCardLayout/sgr_wrap`; `internal/textwrap`'s `TestPieces/sgr_whole`, `…/osc8_whole` | PS6a: a space inside a sequence breaks it; PS6b, PS6c: `Pieces` splits a sequence |
| S7 | An offer whose label is only spaces or tabs | decided | `ErrContent`, as an empty label | `TestNewCard/empty_offer_blank_label` | PS7: a blank label accepted |
| S8 | `WithRules` weaker than `safetext.Line` (tabs, line breaks, bidirectional controls kept) | decided | the floor holds: tabs and line breaks one space, bidirectional controls removed | `TestCardClean/floor` | PS8: the rules alone |
| S9 | Text being approved with a run of spaces at a wrap point or at the end of a line | decided | every space shown; the rows run together are the line | `TestCardClean/approval_spaces` | PS9: a row's trailing spaces trimmed |

#### Recount

Rows: 136. Decided 130: A2's 121 and the 9 added here (S1 to S9). Out of
scope 6 (X1 to X6). Open 0.

#### A3, pass 3 (2026-12-08): two fixes and a ruling

The code review of P3's second pass found S4 not fully met and left one
design question. The owner's rulings of 2026-12-08, relayed by the
coordinator, quoted: "Fix both, then commit (Recommended)" and, on the
question of a space that falls where text being approved is broken onto a
new row, "Visible glyph for a break space (Recommended)".

* **A3.5 (amends S4).** The header row, which is drawn outside the frame,
  is ended like every other row; and the colon form of an SGR
  (`ESC [ 38:5:1 m`) counts as an SGR to end. Every row type that can carry
  kept SGR is checked: the title's left and right, the subject, a label, the
  note and the hint are body rows, which are ended; the header was the one
  row that was not.
* **A3.6 (S10).** In `Body` and `Details`, a space that falls at a row
  break, at the end of a row or at the start of the next, is drawn as a
  glyph: `glyph.Set.Space`, `U+2423` (open box) in the Unicode set and `_`
  in the ASCII set, one cell in each tier, so that "rm -rf / " broken before
  "home/x" shows its space. The set's `Space` is filled like any glyph
  (A2.5). A break that is not at a space draws none.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S4 (amended) | A kept SGR or link left open in the header, or an SGR in the colon form | decided | every row that carries one is ended (A3.5) | `TestCardClean/rows_closed` | PS4c: the header not ended; PS4d: the colon form not matched |
| S10 | A space where `Body` or `Details` breaks onto a new row, in each tier | decided | drawn as `glyph.Set.Space` at the end of the row or the start of the next; none where the break is not at a space (A3.6) | `TestCardClean/break_space`; `glyph`'s `TestCardGlyphs` | PS10a: the end-of-row space not drawn; PS10b: the start-of-row one; PS10c: the ASCII glyph not ASCII |

Recount: rows 137, decided 131, out of scope 6, open 0. *(A3's recount
above, 136, is the count before this addition.)*

#### A3, at the start of P4 (2026-12-08): a real glyph at a row edge

The review of P3's third pass left one row open. The owner's ruling of
2026-12-08, relayed by the coordinator, quoted: "Break earlier; at start of
P4 (Recommended)".

* **A3.7 (S11).** In `Body` and `Details`, when a character at a row's edge
  is the break-space glyph of the set in use, `glyph.Set.Space` (`U+2423` or
  ASCII `_`), the row is broken earlier, so that a real one never sits at an
  edge, where a drawn break space would look the same. The break moves back
  to the nearest place where neither side is that glyph, so a row may be
  shorter; where there is none in the row, the break stays where it was. A
  space at an edge is still drawn as the glyph (A3.6).
* **Test gaps closed, not rows.** `glyph`'s per-tier loop checks that
  `Space` is not empty in every tier, `TierLegacy` among them, and a test
  holds `Space` apart from `Join`, `Footnote`, `Control` and `Recommended`
  in each tier.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S11 | The set's break-space glyph, as a real character, at the end or at the start of a row of `Body` or `Details`, in each tier | decided | the break moves earlier, to where neither side is the glyph; the rows run together are still the line (A3.7) | `TestCardClean/break_glyph_edge` | PS11a: the break not moved; PS11b: only the end edge looked at |

Recount: rows 138, decided 132, out of scope 6, open 0.

#### A3, the P4 review (2026-12-09): three rulings and the notes

The review of P4's first pass judged the hidden card's silence, the echoes
of `Finish` and `CancelWith`, ctrl+c, the text limit, raw IDs and the arm
delay correct, and found three things to rule. The owner's rulings of
2026-12-08, relayed by the coordinator, quoted: "Never keep colour in
fields (Recommended)"; "Always resize on Show (Recommended)"; "Escape the
edge glyph then (Recommended)".

* **A3.8 (S12, amends A1.3).** The text of an open field is cleaned with
  colour-keeping, `KeepSGR`, always off, whatever `WithRules` says: what a
  key or a paste inserts, what is drawn, and the `Selection.Text` returned
  hold no escape byte, so no sequence can be built in a field by a paste, a
  backspace, a cursor move and more typing. A link's scheme list goes with
  it. Other text keeps `WithRules`.
* **A3.9 (S13, amends A1.1).** `Show` always gives the region the width
  (`inline.Region.Resize` does nothing at the width the region has), and a
  shown card's `Resize` does too; the card keeps no memory of the last width
  it gave. A card that was hidden while another card, or the terminal,
  changed the region's width draws at the width it is shown at.
* **A3.10 (S11 amended, A3.7).** Where no break in a row of `Body` or
  `Details` is free of the real break-space glyph, the real glyph at the
  edge is drawn in its escaped form (`\x5f` for the ASCII `_`, `␣` for
  the Unicode open box), so that it cannot be taken for a drawn break space;
  the row is laid out again with the longer text.
* **Reading notes.** K19's wording ("the cell last highlighted, else the
  first present cell of the last row") covers the unstacked grid only; A1.6
  decides the stacked one: up and down go through the list. D6 says an offer
  with no `Echo` is echoed by its label; for a grid cell, which has no label
  of its own to speak, it is echoed by its row and column words. K7's plant
  PK7b, "`?` matched by its code alone", is redefined: of eight encodings of
  `?` probed (plain; kitty with the text; with the alternate and the text;
  the code alone with shift; and others), every one that carries the text or
  the code of `?` gives `card.details` through the keymap's dispatcher, with
  or without a card-side change, so there is no card-side code to plant;
  `\x1b[47;2u` (shift and `/` with no text) gives nothing, which is outside
  K7, there being no text to say it is `?`; PK7b is the binding for `?`
  removed.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S12 | A paste or typing in an open field under rules that keep SGR (`safetext.StatusLine()`) | decided | the field's text, what is drawn and `Selection.Text` hold no ESC; a paste of a colour sequence, backspace, cursor moves and typing cannot build one (A3.8) | `TestCardField/no_colour` | PF12: a paste cleaned by `WithRules`; PF12b: typed text cleaned by `WithRules` |
| S13 | A card shown at a width after the shared region was given another, with the card hidden; and the terminal resized while no card is shown | decided | `Show` resizes the region, so the rows are drawn at the width shown, not cut at the region's old one (A3.9) | `TestCardEngine/show_after_other_width`, `TestCardScreen/reflow_while_hidden` | PW2: `Show` resizes only on a change in the card's own width |
| S11 (amended) | No free break in a row of `Body` or `Details`: a real glyph at the edge | decided | the real edge glyph is drawn escaped; two lines that differ only in a real `_` where the other has a space draw differently (A3.10) | `TestCardClean/break_glyph_escaped` | PS11c: the glyph not escaped |

Recount: rows 140, decided 134, out of scope 6, open 0.

### A4 (2026-12-10): the P5 review

The code review of P5's first pass (a pass to fix, by the coordinator) found
five things the owner ruled on, and several that need no ruling. The owner's
rulings of 2026-12-10, relayed by the coordinator, are quoted by option
label below. Where D1 to D10, the state table or A1 to A3 differ from A4, A4
holds. The record stays `accepted`.

#### The rulings

| Item | Finding | The owner's ruling, quoted | Amends |
| :--- | :--- | :--- | :--- |
| A4.1 | P5 touched `card/messages.go`, `card/card_test.go`, `card/doc.go` and `card/content.go`, which its PLAN's file list does not name; the review's fixes touch `card/options.go` and `card/event.go` | "Approve as dated deviation (Recommended)" | PLAN P5 |
| A4.2 | `Start` called a second time does nothing, and D8 is silent: a host that returns to a `Typed` after next and prev cannot ask it again | "A separate Ask method" | D1, D8 |
| A4.3 | Input that is not echoed leaves "not an answer" and the next prompt on the prompt's line | "An option for no echo (Recommended)" | D8 |
| A4.4 | Next and prev are offered only when `Content.Count > 1`; A1.7 and T9 say the prompt names them without saying so | "Ratify the narrowing (Recommended)" | A1.7; T9 |
| A4.5 | The PLAN's rule 4 tests line forms on `inlinetest.Screen`; `Typed`'s output was tested as text only | "Also test on the Screen" | PLAN rule 4 |

#### What changes

* **A4.1.** The six files are P5's, with the reasons the review gave and the
  PLAN's execution record repeats: `messages.go` holds the six catalogue IDs
  that D8 and A1.7 put in the catalogue, and no existing ID fits; the
  `TestCardCatalog` table fails the test unless it holds every word;
  `doc.go`, `content.go`, `options.go` and `event.go` change comments only.
* **A4.2, `Ask(width int)` (T13).** A new method outside D1's list (its
  names are checked: `python3 -m tools.verify names`, "names: 2 planned
  name(s), clean", for `Ask` and the option below). `Ask` asks a live
  `Typed` again: one that was started, is not answered and is not canceled.
  It writes the card and the prompt as `Start` does, in one `CardWrite`, at
  the width it is given (0 or less wraps nothing), and an open field is
  closed first, so that the next line answers the choice. Before `Start`, and
  once the card is done or canceled, it does nothing. `Start` stays one-shot:
  it does nothing a second time and once the card is done.
* **A4.3, `WithInputNotEchoed()` (T14).** An `Option`, which `NewTyped` acts
  on and `NewCard` ignores. With it, `Typed` ends the prompt's line itself:
  each line it reads, a pick, a navigation word and a not-an-answer alike,
  is answered by a CardWrite of `\n` first, before any other event the line
  brings. A line `Typed` does not read (one before `Start`, one after the
  card is done) writes nothing, and nor does `Cancel`, which reads no line.
  The default is as it was: the host's terminal echoes the line, and `Typed`
  writes no line break of its own.
* **A4.4.** A1.7's "the prompt names them" holds where the card is one of a
  batch: `Content.Count > 1`. Where it is not, next and prev are not words,
  the prompt does not name them, and a line holding one is not an answer.
  Skip is a word in every card.
* **A4.5.** `Typed`'s output is also written to an `inlinetest.Screen`, raw
  and `Cooked`, and the screen's rows are held to the rows written. A
  `Typed` writes `\n`, as a terminal's output processing ends a line: on a
  screen that is `Cooked`, the bytes are written as they come; on a raw one
  the host's line ends are `\r\n`, and the test writes them so. The cursor is
  at the end of the prompt, on its row, and no row wraps.
* **Without a ruling, decided as rows (the review's findings).** Every line
  `Typed` writes is wrapped as the rest of the card is: "not an answer", "no
  details" and the prompt fit the width they are given, at any width of 1 or
  more; where the prompt's last row would leave no cell for the space after
  it, at a width of 1, the space is not written (T16). A8 holds for `Typed`:
  every word it writes is the catalogue's, so a program's catalogue replaces
  all of them (A8 amended). An extra choice is picked by its number, as any
  other (T2 amended). A stacked grid's cell is written by its row and column
  words, then its label, then its recommended mark, as A1.4 decides (T1
  amended). `Start` after `Cancel` writes nothing (T17).

#### Rows amended

| Row | Amended outcome | Test | Plant |
| :--- | :--- | :--- | :--- |
| T1 | a labelled cell of a stacked grid is written by its row and column words, then its label; a recommended one ends with the mark (A1.4) | `TestTyped/stacked_grid` | PT1e: the cell's label dropped; PT1f: the recommended mark dropped |
| T2 | an extra choice picks by its number | `TestTyped/number` | PT2d: an extra not pickable |
| T9 | next and prev are words, and named in the prompt, only where `Content.Count > 1`; skip always (A4.4) | `TestTyped/navigation_words` | PT9c: next on a lone card a word; PT9e: the prompt names them on a lone card |
| A8 | `Typed`'s "not an answer", prompt, "no details", next, prev, skip and the optional field's prompt are the catalogue's, and none of the English defaults is written under a catalogue that replaces them | `TestCardCatalog` | PA8a: "not an answer" literal; PA8b: the prompt literal; PA8c: "no details" literal; PA8d: "prev" literal; PA8e: the optional prompt literal |

#### Rows added

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| T13 | `Ask` on a started `Typed`, one with a field open, one before `Start`, and one answered or canceled | decided | writes the card and the prompt again at the width given and closes an open field; writes nothing before `Start` or once done; `Start` stays one-shot (A4.2) | `TestTyped/ask` | PT13: `Ask` writes nothing; PT13b: an open field kept open; PT13c: `Ask` writes once done |
| T14 | `WithInputNotEchoed` and a line read, of each kind | decided | `\n` is written first for each line read: a pick writes only it; a line not read, and `Cancel`, write none; without the option none is written; with the option the whole transcript equals the echoing host's (A4.3) | `TestTyped/no_echo` | PT14: no line break written; PT14b: written without the option |
| T15 | `Typed`'s text written to an `inlinetest.Screen`, raw and `Cooked`, at 24, 60 and 100 cells | decided | the screen's rows are the rows written, none wrapped or lost; the cursor is at the end of the prompt (A4.5) | `TestTyped/screen` | PT15: the prompt's space written twice |
| T16 | "not an answer", "no details" and the prompt, at any width, under a catalogue with a long text | decided | every row fits the width; at a width of 1 the prompt writes no trailing space (E4) | `TestTyped/fits` | PT16: "not an answer" unwrapped; PT16b: "no details" unwrapped; PT16c: the space at width 1 |
| T17 | `Start` after `Cancel`, and after an answer | decided | writes nothing (A4.2: `Start` is one-shot and once done) | `TestTyped/start_after_cancel` | PT17: `Start` writes once done |

#### Recount

Rows: 145. Decided 139: A3's 134 and the 5 added here (T13 to T17). Out of
scope 6 (X1 to X6). Open 0. Rows amended: T1, T2, T9 and A8.

#### Follow-ups and questions, not rows

* `Card.picks()` (`card/layout.go`) and `runs()` (`card/typed.go`) both turn
  numbers into runs; one can use the other. A follow-up; `layout.go` is not
  P5's.
* **Two cases the record does not decide, put to the owner:** (1) whether
  `Typed` emits `CardDetails` on `?`: K7 decides it for a `Card`, and D8 says
  only that `?` writes the details; (2) what the prompt shows when a
  catalogue maps the word for next, prev or skip to the empty string, which
  now leaves ", ," in it. Neither is built; both stay as P5's first pass left
  them until ruled.

### A5 (2026-12-10): the two questions A4 put to the owner

A4's "Follow-ups and questions, not rows" left two cases the record did not
decide, and P5's second pass built neither. The owner ruled on both on
2026-12-10, quoted by option label below. This is P5's third build pass, a
plan deviation the owner approved through these two rulings. Where D6, D8,
K7, the state table or A1 to A4 differ from A5, A5 holds. The record stays
`accepted`.

#### The rulings

| Item | Question | The owner's ruling, quoted | Amends |
| :--- | :--- | :--- | :--- |
| A5.1 | Whether `Typed` emits `CardDetails` on `?` | "Send it, as the Card does (Recommended)" | D6, D8, K7, T4 |
| A5.2 | What the prompt shows when a catalogue maps the word for next, prev or skip to the empty string | "Leave the empty word out (Recommended)" | D8, A1.7, A4.4, T9 |

#### What changes

* **A5.1, `CardDetails` on `?` (T18).** A `?` that `Typed` answers with the
  details sends the host a `CardDetails` event, so that a host handles both
  forms through one event stream. Its fields and order match what a `Card`
  does (K7, D6; `card/engine.go`, `command`: the `Card` emits the event, then
  draws): `Kind` is `CardDetails`, `Data` and `Selection` are zero, and `Shown`
  is true, because the details are shown now; the event comes before the
  `CardWrite` that carries the details and the prompt. A `Typed` has no way
  to hide the details, so `Shown` is true on every `?` it answers with them,
  and each `?` sends one event. Under `WithInputNotEchoed` the line break the
  card writes comes first, before any other event the line brings (A4.3),
  so the order is a write of `\n`, `CardDetails`, then the write of the
  details. With no details, as K7 decides for a `Card` ("with none,
  nothing"), `?` sends no event: `Typed` writes "no details" and asks again
  (T4). In an open field `?` is text, as D7 says, and sends none.
* **A5.2, an empty word (T19).** A word the catalogue maps to the empty
  string is neither offered nor named: the prompt leaves it out and never
  shows ", ,", and a prompt whose only words are numbers reads "answer
  (1-4): ". Typing the English default does not act in its place: the line is
  not an answer (A8 holds, the catalogue's words are the card's words, and no
  record says a default stands behind an empty one). The other words, and the
  numbers, act as before. The rule applies at the choice and again after `Ask`,
  which writes the same prompt. A word of spaces is not the empty string and
  is not treated as one: a line is trimmed before it is read, so it can never
  be typed, and a catalogue that maps a word to spaces gets the prompt it
  wrote.

#### Rows amended

| Row | Amended outcome | Test | Plant |
| :--- | :--- | :--- | :--- |
| T4 | `?` writes the details, or "no details", and asks again; with details it also sends `CardDetails` with `Shown` true, before the write (A5.1) | `TestTyped/details`, `TestTyped/details_event` | PT4 as before; PT18 to PT18d |
| T9 | next, prev and skip, as A4.4 says, are words and are named only where the catalogue's word for each is not empty (A5.2) | `TestTyped/navigation_words`, `TestTyped/empty_word` | PT9c, PT9e as before; PT19, PT19b |

#### Rows added

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| T18 | `?` on a `Typed` with details, with none, in an open field, and under `WithInputNotEchoed` | decided | with details: one `CardDetails` (`Shown` true, no `Data`, no `Selection`) before the details' `CardWrite`, the same kinds in the same order as a `Card` gives for `?`, and again for each `?`; under `WithInputNotEchoed` a write of `\n` comes first; with none: no `CardDetails`, "no details" written; in a field: none, the `?` is text (A5.1) | `TestTyped/details_event` | PT18: no event sent; PT18b: an event sent with no details; PT18c: `Shown` false; PT18d: the event after the write |
| T19 | a catalogue that maps next, prev and skip to the empty string, singly and all three, on a batch card and a lone card; and the English word typed | decided | the prompt names the words the catalogue keeps and no more, never ", ,"; a line holding the empty word's English default is not an answer and sends no event; the other words act; `Ask` writes the same prompt (A5.2) | `TestTyped/empty_word` | PT19: an empty word named in the prompt; PT19b: the English default acts when the catalogue's word is empty |

#### Recount

Rows: 147. Decided 141: A4's 139 and the 2 added here (T18, T19). Out of
scope 6 (X1 to X6). Open 0. Rows amended: T4 and T9.

#### Follow-ups, not rows

* A4's two questions are closed by A5.1 and A5.2; A4's text is left as
  written.
* `Card.picks()` and `runs()` still both turn numbers into runs (A4's
  follow-up, unchanged).

### A6 (2026-12-10): the delta review of P5's passes 2 and 3

The delta review found one Important finding (N1) and three Minor ones
(N2 to N4). The owner ruled on N1 and on the pass on 2026-12-10, quoted by
option label below. This is P5's fourth build pass, a plan deviation the owner
approved. Where D8, A4.2, A4.5, A5.2, T13, T15, T16 and T19 differ from A6, A6
holds. The record stays `accepted`.

#### The rulings

| Item | Finding | The owner's ruling, quoted | Amends |
| :--- | :--- | :--- | :--- |
| A6.1 | `Ask` writes the card from wherever the cursor is: with no line read since the last prompt, the cursor is on the prompt's row, and the card's first row begins there and wraps (N1) | "Line break if a prompt is open (Recommended)": "Typed remembers that its last write left a prompt open (cleared when a line is read) and writes '\n' first when Ask or a redraw follows." | A4.2, A4.5, T13, T15 |
| A6.2 | The pass | "Pass 4, then confirm (Recommended)": "A fresh builder fixes the Ask case and all three Minors (spaces count as empty, within your ruling), names go-shared's plant.py in PLAN rule 2 (the runner used since P1), then a short delta confirmation." | PLAN P5 and rule 2 |

#### What changes

* **A6.1, an open prompt and `Ask` (T13).** A `Typed` remembers that its
  last write left a prompt open: every write it makes ends in a prompt, and
  the cursor stays on that row until the host reads a line. The memory is set
  by each write and cleared when a line is read (a line before `Start` or once
  the card is done is not read, and clears nothing). When `Ask` follows with
  it set, the `CardWrite` starts with `\n`, so that the card begins on a row
  of its own; when a line was read since, the host's echo (or, under
  `WithInputNotEchoed`, the card's own break, A4.3) has already ended the row,
  and `Ask` writes no extra break. `Start` writes no break: nothing precedes
  it. The rest of A4.2 holds: the card and the prompt, at the width given, as
  one `CardWrite`; an open field is closed. This amends T13's "writes the card
  and the prompt again": it writes them after a line break when a prompt is
  open. The card sees only its own writes and the lines it reads, so a host
  that moved the cursor some other way is not known to it.
* **A6.1, on the Screen (T15).** The `Screen` test also draws the review's
  failing input, `Start(24)`, `HandleLine("4")`, `Ask(24)` (`"5"` for the
  permission card), on `decision()` with details and on `permission()`, raw
  and `Cooked` at 24, 60 and 100 cells: the screen's rows are the rows
  written, with the field's prompt on its own row, none wrapped, and the
  cursor at the end of the new prompt.
* **N2, a word of spaces (A5.2 amended).** A5.2 said a word of spaces "is
  not the empty string and is not treated as one". The owner's ruling,
  "spaces count as empty, within your ruling", reverses it: a catalogue word
  that is only spaces (or tabs, or any white space) counts as empty, exactly
  as the empty string does under A5.2. The prompt leaves it out, never shows
  ", ,", and a line never acts as it; its English default does not stand in
  for it. A5.2's reason, that a line is trimmed so such a word can never be
  typed, holds, and is why the prompt, not the word, shows the difference:
  the prompt used to re-flow the spaces away and show ", ,".
* **N3, the comment.** `card/options.go`'s `Option` comment said each
  option's comment says whether a `Typed` acts on it; only
  `WithInputNotEchoed` does. The smaller true change is to point at the one
  list: the `Typed` type comment names the options it acts on and says the
  others, which belong to a screen, it ignores. The `Option` comment says so.
  A comment only; no row.
* **N4, a wide catalogue (T16).** T16's "every row fits the width" held for
  ASCII catalogues. A catalogue whose prompt ends in a wide glyph and a space
  (the prompt `回答 (%s)： `) at a width of 2 wrote a row of 3 cells: the
  wide glyph filled the row and the space was appended after it. The space
  the prompt ended in is written only where a cell is left for it on the last
  row: when the row's width is less than the width (a width of 0 or less
  wraps nothing, so it always is). At a width of 1 the last row is a cell
  wide and the space is not written, as T16 already says; the new rule
  includes that case. A glyph wider than the width cannot be split, so a
  catalogue with wide text is held to widths of 2 or more.

#### Rows amended

| Row | Amended outcome | Test | Plant |
| :--- | :--- | :--- | :--- |
| T13 | `Ask` on a started `Typed` writes the card and the prompt again, at the width given, closes an open field, and writes `\n` first when the last write left a prompt open and no line has been read since; after a line read, it writes no break; nothing before `Start` or once done (A6.1) | `TestTyped/ask` | PT13, PT13b and PT13c as before; PT13d: no break written when a prompt is open; PT13e: the memory not cleared by a line read |
| T15 | adds the failing input of N1, `Start(24)`, `HandleLine("4")`, `Ask(24)`: the rows are the rows written, the field's prompt on its own row, none wrapped, raw and `Cooked`, at 24, 60 and 100 (A6.1) | `TestTyped/screen` | PT15 as before; PT15b: a carriage return written in place of the break |
| T16 | adds a catalogue whose prompt is wide text with a wide glyph before the closing space, at widths 2 to 40: every row fits, the space written only where a cell is left (N4) | `TestTyped/fits` | PT16, PT16b, PT16c as before; PT16d: the space written whenever the width is not 1 |
| T19 | a catalogue word that is only spaces counts as empty: not named in the prompt, not a word, its English default not a word; the other words and the numbers act (A5.2 amended, N2) | `TestTyped/empty_word` | PT19, PT19b as before; PT19c: a word of spaces counted as a word |

#### Recount

Rows: 147. Decided 141. Out of scope 6 (X1 to X6). Open 0. No row added;
T13, T15, T16 and T19 amended.

#### Follow-ups, not rows

* A5.2's sentence about a word of spaces is superseded; its text is left as
  written, as the other amendments' are.
* The delta review's other notes (the widened own-test lists of ten plants,
  `docs/README.md`'s status line) are not A6's; the status line is a
  follow-up for the phase that closes P5.
