# Glossary

One name means one thing across go-tui-lib
([0014-MADR-native-integration-api.md](decisions/0014-MADR-native-integration-api.md)
W0.3). `internal/conformance`'s `TestNoTypeNameMeansTwoThings` fails when
two public packages export a type of the same name, unless this page lists
the name as deliberate and the test's `sharedNames` holds its exact
packages. A new package with an allowed name still fails.

## Deliberate: one name in several packages

Each is qualified by its package wherever it is used. The packages listed
are the only ones; none is added.

| Name | Packages | Means |
| :--- | :--- | :--- |
| `Option` | any | each package's own option type, passed to its constructor |
| `Context` | `layout` | the state a layout tree is arranged with, collecting the plan as each node places its leaves |
| | `when` | the values a when-clause expression reads, by key |
| `Kind` | `command` | what running a command does: `Action`, `Prompt` or `Forward` |
| | `when` | the type of a `when.Value` |
| `Origin` | `command` | what asked for a command to run: a key, the palette, a slash line, the program's CLI, an agent |
| | `termcap` | where a capability fact came from, weakest first |
| `Pane` | `layout` | a leaf node of a layout tree, by pane ID |
| | `workspace` | the component interface a workspace hosts |
| `Terminal` | `launch/launchtest` | a fake terminal stream for tests: it says it is a terminal, has a size, and takes typed keys |
| | `termcap/termcaptest` | a fake terminal for tests that answers a program's queries as a terminal profile does |

## Reserved by accepted records

A name an accepted record takes before it is built is listed here, and a
later record does not reuse it for something else.

[0020-MADR-charm-free-cores-glyphs-and-safetext.md](decisions/0020-MADR-charm-free-cores-glyphs-and-safetext.md)
(A1.3, A2.2) reserved nothing still unbuilt: every name it reserved is
built, as the next section lists. Reserved now, each checked with
`python3 -m tools.verify names` when its record was written:

| Package | Names | Record |
| :--- | :--- | :--- |
| `stream` | `Scanner`, beside 0009's `Doc`, unexported until `Doc` is built on it | [0023-MADR](decisions/0023-MADR-line-mode-components.md) D7, A6 item 2 |
| `workspace` | `FocusFallback`, `FocusFallbackFunc` | [0024-MADR](decisions/0024-MADR-opt-in-and-opt-out-coverage.md) A1 |
| `diffview` | `Diff`, `Hunk`, `Line`, `Op`, `Stat`, `Colors`: a diff as lines, a hunk, one line, its operation, its added and removed counts, and its colours | [0026-MADR](decisions/0026-MADR-agent-widgets.md) D2, D5 |
| `agentui` | `ToolKind`, `ToolState`, `Fold`, `ToolCard`, `ActivityRow`, `StatusRow`, `Spinner`, `Checklist`, `Step`, `StepState`, `Thought`, `Note`, `Tone`, `Element`, `Foldable`, `Feed`, `Look`, `Accents`: an agent's tool calls, their runs, its status row and its line-mode engine, a plan and its steps, a thought, a notice, and the feed that holds them, with how they are drawn | [0026-MADR](decisions/0026-MADR-agent-widgets.md) D1 to D4, D7 |
| `agentui/agentuitea` | `FeedPane`, `StatusPane`, `StatusMsg`: the feed and the status row in a workspace, and the row's message | [0026-MADR](decisions/0026-MADR-agent-widgets.md) D3 |
| `card` | `Card`, `CardEvent`, `CardEventKind`, `Content`, `Offer`, `Grid`, `GridRow`, `Field`, `Selection`, `Paint`, `Typed`: a prompt card as an engine, an event it returns and its kind, what a card shows, one choice, a grid of choices and its row, a choice's text field, how a card was answered, its colours, and the card for input that is not a terminal | [0032-MADR](decisions/0032-MADR-interactive-prompt-cards-for-line-mode-clis.md) D1, A1, A2 |

Each package's options are its `Option`, the deliberate name above.

A **prompt card** (`card`, 0032-MADR) asks the user something and waits
for the answer; a **tool card** (`agentui.ToolCard`, 0026-MADR) shows an
agent's tool call and asks nothing. Neither name stands for the other.

## Built from those records

`launch`'s `Choice`, `Config`, `Target`, `Reason`, `Streams`,
`StreamSource`, `Flags`, `Restorer` and `ExitError`, and `glyph.Tier`, were
reserved here and are now built
([0013-PLAN](decisions/0013-PLAN-cli-integration-helpers.md)). So are
`command`'s `Format`, `Param`, `PanicError` and `LoadOption`, and
`workspace`'s `PlainViewer` and `GlyphThemeBuilder`, in `v0.8.0`
([0014-PLAN-component-native-forms](decisions/0014-PLAN-component-native-forms.md),
[0014-PLAN-hardening](decisions/0014-PLAN-hardening.md)); and `command`'s
`Verdict` and `WhenContext`, in `v0.9.0`
([0014-PLAN-canonicalization](decisions/0014-PLAN-canonicalization.md)).
`safetext`'s `Rules`, what survives cleaning, and `Sanitizer`, the
streaming cleaner, were reserved by
[0020-MADR](decisions/0020-MADR-charm-free-cores-glyphs-and-safetext.md)
A1.3 and are built in `v1.13.0`
([0020-PLAN](decisions/0020-PLAN-charm-free-cores-glyphs-and-safetext.md)
Step 4). `termcap`'s `ColorProfile`, the colour profile in `Caps`;
`Probe`, `ProbeEvent`, `ProbeEventKind` and `ProbeHook`, the I/O-free
probe engine, an event it returns and its kind, and a program hook it
asks its host to run; and `ReplyKind` and `ModeSetting`, what a `Reply`
is and a DECRPM setting, were reserved by its A2.2 and are built for
`v2.0.0` (0020-PLAN Steps 7 and 8). `Prober` moved from `termcap` to
`termcap/termcaptea` there, with its one meaning; `Query` and `Reply`
stay `termcap`'s. `command`'s `Effect`, a follow-up a host runs, in
`command.Result`, was reserved there too and is built for `v2.0.0`
(0020-PLAN Step 10). So are `termkey`'s `KeyEvent`, `Mod`, `Decoder`,
`Input` and `InputKind`: a decoded key, its modifiers, the byte decoder,
what it yields and its kind, for `v2.0.0` (0020-PLAN Step 11).
`msgcat`'s `Catalog`, `CatalogFunc`, `MessageID` and `Table`, a
program's message catalogue, its adapter, a message's name and a
catalogue read from a map, were reserved by
[0024-MADR](decisions/0024-MADR-opt-in-and-opt-out-coverage.md) D9 and are
built for `v2.2.0`
([0024-PLAN-command-and-control-opt-outs](decisions/0024-PLAN-command-and-control-opt-outs.md)
Step 2); `command`'s `GatePolicy` and `GatePolicyFunc`, which say
which requests ask the gate, by its D4, in that PLAN's Step 4; and
`palette`'s `Opener`, a provider told that the picker opened, by its D4,
in Step 7. `inline`'s `Region`, the live rows below the scrollback,
`Reflow`, how a terminal re-wraps them, and `Reader`, the input read only
when asked, and `inline/inlinetest`'s `Screen`, a terminal's screen for
tests, were reserved by
[0023-MADR](decisions/0023-MADR-line-mode-components.md) D3 and are built
([0023-PLAN-line-mode-components](decisions/0023-PLAN-line-mode-components.md)
Step 1). `ask`'s `Question`, `Row`, `Answer` and `Response`, what is asked
and how it was answered, and `Asker`, `AskerEvent` and `AskerEventKind`, the
question's engine, an event it returns and its kind, were reserved by its
D4, the events renamed by its A2 item 6, and are built in that PLAN's Step 2, with `ask/asktea`'s `Dialog`, the
question in an overlay, and `AnsweredMsg`, its answer, by its A2 item 4.
`pick`'s `Entry`, one thing to pick, and `Chooser`, `ChooserEvent` and
`ChooserEventKind`, the picker's engine, an event it returns and its kind,
were reserved by its D5, the events renamed by its A2 item 6, and are built
in that PLAN's Step 3. `lineedit`'s `Composer`, the line a user types, as an
engine; `History`, x/term's interface of the lines it recalls, and
`MemHistory`, one in memory with its file form; `Completer` and
`CompleterFunc`, what tab completes with; and `ComposerEvent` and
`ComposerEventKind`, an event it returns and its kind, were reserved by its
D6, the events renamed by its A2 item 6, and are built in that PLAN's
Step 4, with `PasteMode`, what a paste does, and `lineedit/lineedittea`'s
`ComposerPane`, the composer in a workspace pane, and `EventMsg`, what it
gives the program. `stream`'s `Printer`, a streamed reply's Markdown
printed line by line, each line once; `Markup`, the `Style` of each part of
a reply it styles; and `Style`, a set of SGR attributes, were reserved by
its D7 and are built in that PLAN's Step 5. `transcript`'s `Transcript`,
what a line-mode CLI has shown, printed again at another width, was
reserved by its D9 and is built in that PLAN's Step 6.
Each has one meaning, as its package documents it. `Terminal` is in
"Deliberate" above; `command.Decision`, `Verdict`'s old name, was removed
in `v0.10.0`, and `Decision` is `launch`'s alone.

## One meaning each

These names are taken, each for one meaning
([0014-PLAN-canonicalization](decisions/0014-PLAN-canonicalization.md)
Step 2). A planned record that needs the idea uses the name below, or one
of its own.

| Name | Means | Belongs to |
| :--- | :--- | :--- |
| `Verdict` | a gate's answer | `command` |
| `WhenContext` | a `when.Context` of key values; `When` stays a when-expression | `command`, and `workspace`'s method |
| `Decision` | the start-up outcome, once `command`'s is `Verdict` | `launch` |
| `Policy` | the notification policy | `termsvc` |
| `Plan`, `Rule`, `Span` | a solved layout, a responsive rule, how far a bottom pane spans | `layout` |
| `Result`, `Conflict`, `Scope`, `Source` | what a command produced, a slash name two commands claim, where a command applies, where it came from | `command` |
| `Query` | a capability query | `termcap` |
| `Tier` | a glyph set's tier | `glyph` |
| `Filter` | a message filter, as `launch.WithFilter` takes | a message filter only |
| `Renderer` | the streaming interface that turns Markdown into styled text | `stream`; an adapter's own `Renderer` implements it |
| `New` | a constructor of the type named after its package; any other constructor is `NewX` | every package |
| `Binding`, `Keymap`, `Path`, `Sequence`, `Stroke` | keys bound to a command in a scope, the built set of bindings, the scopes a key is resolved in, a key sequence, one key | `keymap` |
| `Dispatcher`, `Outcome`, `Resolved` | the key matcher, what it made of a message, what a sequence resolves to | `keymap` |
| `Matcher`, `Match`, `Score`, `Grade`, `Range`, `Ranked`, `CellRange`, `CaseMode`, `Normalizer` | a compiled fuzzy query, a match with its byte ranges, its grade and value, the grades, a byte range on cluster boundaries, a ranked item, a range in cells, letter-case handling, a rune-mapping hook ([0008-MADR](decisions/0008-MADR-command-palette.md) §2, A2, A3) | `fuzzy` |
| `Index`, `IndexOption` | the trigram index that narrows a large candidate set before scoring, and its options ([0008-MADR](decisions/0008-MADR-command-palette.md) §3, A2, A3) | `fuzzy` |
| `CommandConsumer`, `CommandMsg` | a pane or overlay that runs some matched commands itself, and the matched command it is sent ([0008-MADR](decisions/0008-MADR-command-palette.md) A3 item 1) | `workspace` |
| `OverlayClosedMsg` | what an overlay's pane is sent when the workspace closes it, by any means ([0008-MADR](decisions/0008-MADR-command-palette.md) A6) | `workspace` |
| `Picker`, `OverlayOption` | the palette's overlay pane, and how one opening places it ([0008-MADR](decisions/0008-MADR-command-palette.md) §7, A2, A3) | `palette` |
| `Item`, `SelectedMsg` | one entry of a fixed provider, and a hit the user accepted ([0008-MADR](decisions/0008-MADR-command-palette.md) §5, §6, A3 item 6) | `palette` |
| `Frecency`, `FrecencyOption` | the store of how recently and how often hits were used, by ID, and its options ([0008-MADR](decisions/0008-MADR-command-palette.md) §6, A3 items 7 and 10) | `palette` |
| `Walker`, `WalkerFunc`, `PathFilter`, `PathFilterFunc`, `FileOption` | what yields the file provider's paths, what leaves paths out of a walk, their adapters, and the file provider's options ([0008-MADR](decisions/0008-MADR-command-palette.md) §5, A2, A3 item 7) | `palette` |
| `Provider`, `Discoverer`, `Starter`, `Stopper`, `Prefixed`, `Debouncer` | a source of palette hits, and its optional capabilities: hits for an empty query, work before its first search, a release when the picker closes, a prefix it owns, a wait after a keystroke ([0008-MADR](decisions/0008-MADR-command-palette.md) §4, A2) | `palette` |
| `Search`, `Hit`, `Availability`, `Grouping` | what a provider is asked, one result, where a provider searches, how the hits are ordered ([0008-MADR](decisions/0008-MADR-command-palette.md) §4, A2, A3, A5.2) | `palette` |

## Names the planned records must not take

[0009-MADR](decisions/0009-MADR-streaming-content-engine.md) is accepted
but unbuilt; [0007-MADR](decisions/0007-MADR-keymap-engine.md) is built,
in `v0.11.0`, and [0008-MADR](decisions/0008-MADR-command-palette.md),
`fuzzy` in `v1.13.0` and `palette` in `v2.1.0`. Their amendments of
2026-10-09 (0007 A3, 0008 A2, 0009 A4,
from [0014-PLAN-canonicalization.md](decisions/0014-PLAN-canonicalization.md)
Step 2) renamed every type that collided with one above, or with another
planned one: `keymap.Context`, `Origin`, `Conflict`, `Rule`, `Result`,
`Options`, `Match` and `Matcher`; `fuzzy.Tier` and `Span`;
`palette.Query`, `Scope` and `Palette`; `safetext.Policy` and `Filter`;
and `frame.Policy`, `Plan` and `Msg`.

0008's amendment of 2026-10-11 (A3 items 6 and 7) renamed two more: the
command provider `Commands(reg)` is `FromRegistry(reg)`, so that
`Commands` keeps meaning a package's own command list, as
`workspace.Commands` does; and the completion option `AsCompletion()` is
`WithoutInput()`. No `palette` type is `RegistryOption`, which `command`
exports. Its amendment of 2026-10-25 (A5.2) renamed A2's `Input`, what a
provider is asked, to `Search`, since `termkey.Input` is exported in
`v2.0.0`.

0009's amendments of 2026-11-01 (A6 to A8, and its PLAN's D1, D7, D10
and D13) reserve these, which its PLAN builds: in `frame`, `DueMsg`, `Queue`,
`Snapshot`, `Pacer`, `PacerFunc`, `Release`, `Gear`, `AdaptiveOption`,
`Scheduler`, `Coalescer`, `FlushMsg`, `Demand`, `Ticks`, `TickMsg`,
`Output`, `OutputOption`, `OutputEvent`, `Upgrader` and `UpgradeMsg`; in `inputfilter`, `Scroll`, `Wheel`,
`Throttle`, `PasteBurst`, `PasteBurstConfig`, `Action` (Step 4's
`BurstAction`, renamed by D13 before any release), `Flusher`, `Flush`,
`Report`, `ReportKind`,
`MouseButton`, `Reassembler`, `ReassembleConfig`, `ReplyMatcher`,
`ReplyMatcherFunc` and `ClipboardImageRequestMsg`; in `inputfilter/inputfiltertea`, `Filter` and
`CoalescedWheelMsg`; in `stream`, `InterpretOptions`, `InterpretRow`,
`Scanner`, `Block`, `BlockKind`, `Doc`, `Renderer`, `RendererFunc`,
`Buffer`, `RenderView`, `Highlighter`, `HighlighterFunc`, `Bounded`,
`ViewRenderer`, `ViewLink`, `ViewCode`, `ViewTable` and `TableOptions`
(0009-PLAN D19) and `Writer` (A8); in
`stream/streamtea`, `DocPane`; and `theme.Theme`'s method `ID`. A1's
`safetext.Row` is not among them: it is `ask.Row`'s name, and
`Interpret`'s row is `stream.InterpretRow` (0009-MADR A6 item 3, A7 Q13).

One planned pair is deliberate: `Renderer`, the interface in `stream`,
and the type in `stream/glamourmd` that implements it. It is added to
"Deliberate" and to `sharedNames` when the adapter is built.

## Width: one rule

Width is measured in cells, by one rule
([0014-PLAN-canonicalization](decisions/0014-PLAN-canonicalization.md)
Step 7; `AGENTS.md`, "TUI conventions" rule 5):

| Who | Measures and cuts with |
| :--- | :--- |
| `workspace` | its width method: `ansi.WcWidth` until the terminal reports grapheme clustering (mode 2027), `ansi.GraphemeWidth` after, unless `WithWidthMethod` fixes it; it cuts with `internal/sanitize`'s `Truncate`, never wider than asked |
| a test | `tuitest.Fits`, under the case's method |
| `termsvc`, `termcap`'s report | grapheme clusters, with `ansi.Truncate` |

## The rule for a new name

The record that introduces an exported type name checks it against this
page. A name already here means what this page says, or the record picks
another. A deliberate clash is added here and to `sharedNames` in the same
change.
