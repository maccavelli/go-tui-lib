# Defaults, and how to refuse them

Everything go-tui-lib does on a program's behalf has a default and a
control a program can use without forking: a `Without…` option, a nil or
zero value, a hook, or the lower layer the convenience is built on
(AGENTS.md, API conventions, rule 12;
[0024-MADR](../decisions/0024-MADR-opt-in-and-opt-out-coverage.md)). This
page lists each, by package.

Each row's status is one of:

- **built**: the control exists, as named;
- **planned**: a PLAN builds it, as named;
- **floor**: the library keeps it whatever a program sets, for the reason
  in the table of floors below; a control named there is the lower layer a
  program may use instead;
- **decided**: a record chose to give no control, for the reason it
  gives.

`internal/conformance`'s `TestDefaultsInventory` reads every table below
headed `Behaviour | Default | Control | Status`, and fails on a control
that does not exist, a `planned` row whose control already does, and a
record that is not there.

## The floors

| Floor | Why | What a program may do instead |
| :--- | :--- | :--- |
| No read of the environment, no write to `os.Stdout` or `os.Stderr`, no signal handler, no exit, no process | the program owns its process (AGENTS.md, TUI conventions 1 and 2; API conventions 9) | its own code, reading through `termcap.Env` |
| Untrusted text cleaned where the library draws it | a title, a model's reply or a terminal's answer can carry sequences that act on the terminal | `safetext` with its own `Rules`, for text it draws itself |
| Bounds on untrusted input | a hostile or broken peer must not exhaust memory or time | raise a bound through its `With…` option, where one exists; never remove it |
| Grammars and protocols | both sides of a file, a protocol or a keymap read them alike | none: they are the contract |
| A command's declared danger; a handler's panic recovered | the gate decides by danger; one handler must not take the UI down | write its own `Command.Handler` |

## command

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| The built-in commands, after construction | `command.list`, `command.describe` and `app.quit` in every registry | `command.Registry.Remove` | built |
| The built-in commands, at construction | added by `NewRegistry` | `command.WithoutBuiltins`, `command.BuiltinList`, `command.BuiltinDescribe`, `command.BuiltinQuit` | built |
| The gate | none: a request the policy asks about is refused | `command.WithGate`, `command.GateFunc`, `command.AllowIf` | built |
| A request's own gate | asked where the policy asks | `command.Request.Gate` | built |
| Which requests ask the gate | a mutating command from an agent; a destructive one from an agent or the shell | `command.WithGatePolicy`, `command.GatePolicy`, `command.GatePolicyFunc`, `command.DefaultGatePolicy` | built |
| Remembered verdicts | kept for the registry's life | `command.Registry.Forget`, `command.Registry.ForgetAll` | built |
| The auditor | none | `command.WithAuditor`, `command.AuditorFunc`, `command.SlogAuditor` | built |
| A request's argument bytes | 1 MiB | `command.WithMaxArgBytes` | built |
| A loaded command's slash name when taken | `prefix:name` | `command.WithPrefixer` | built |
| A command directory's limits | 256 KiB a file, 1000 files, 8 levels | `command.WithMaxFileBytes`, `command.WithMaxFiles`, `command.WithMaxDepth` | built |
| Where a `Loop` command runs | on the calling goroutine, until a loop is attached | `command.WithLoop`, `command.Registry.Attach` | built |
| Where a command is offered | every surface, when none is named | `command.WithSurfaces` | built |
| A handler's panic | recovered into an error | `command.Command.Handler` | floor |
| A command's danger | required | `command.WithDanger` | floor |
| The ID, slash and argument grammars | fixed | `command.ArgsOf`, `command.Request` | floor |
| Exit statuses of its errors | `ErrUnknown` 2, `ErrUnavailable` 1, `ErrRefused` 3 | `launch.ExitError` | built |
| The built-in commands' text, and the MCP error text | English | `command.WithCatalog`, `command.Messages` | built |

## command/commandtea

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| How long `Watch` waits | until the program ends | `command/commandtea.WatchContext` | built |

## keymap

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| Default bindings | none: the program passes its own | `keymap.New` | built |
| A pending sequence's timeout | 1 s | `keymap.Settings.Timeout` | built |
| Esc and backspace while a sequence is pending | esc clears it, backspace takes back a stroke | `keymap.Settings.EscReplays`, `keymap.Settings.BackspaceReplays` | built |
| Keys a user may not bind | none | `keymap.Settings.Reserved` | built |
| Key labels | the system's glyphs and the display aliases | `keymap.DisplayAliases`, `glyph.Set` | built |
| Help text for a command | its ID | `keymap.Describer`, `keymap.DescriberFunc` | built |
| How a legacy terminal's keys are read | normalised as the terminal sends them | `keymap.Settings.Features` | floor |
| Strokes in a sequence | at most 4 | `keymap.ParseSequence` | floor |
| Bubble Tea's timer for a pending sequence | `keymaptea.Update` starts one | `keymap.Dispatcher.Key`, `keymap.Dispatcher.Expire` | built |

## launch

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| A program's own variable that forbids the TUI | none | `launch.Config.NoInputEnv` | built |
| `CI` forbids the automatic choice | read by name | `launch.ChoiceTUI` | built |
| `CI`, without forcing the TUI | read by name | `launch.Config.IgnoreCI` | built |
| `TERM=dumb` | plain output, under every choice | `launch.Config.AllowDumb` | built |
| Building a decision as `Decide` does | `Decide` sets the profiles and the glyph tier | `launch.ColorProfile`, `launch.GlyphTier` | built |
| The controlling terminal | not opened | `launch.Config.OpenTTY` | built |
| Drawing on standard error | not | `launch.Config.UIOnErr` | built |
| Bubble Tea's program options | the streams, the profile, the size, no signal handler | `launch.WithProgramOptions` | built |
| Bubble Tea's signal handler | off | `launch.WithProgramOptions` | floor |
| The model's epilogue | written to `Out` on a clean end | `launch.WithoutEpilogue`, `launch.WithEpilogueWriter` | built |
| Modes to reset at the end | none | `launch.WithRestorer` | built |
| A registry for the run | none | `launch.WithRegistry` | built |
| A message filter | none | `launch.WithFilter` | built |
| A hook when the program starts | none | `launch.OnStart` | built |
| The flags' names | `--mode` and `--tui` | `launch.Choice` | built |
| Exit statuses | Bubble Tea's ends as the shell expects | `launch.ExitError` | built |
| An adapter for a restorer | none | `launch.RestorerFunc` | built |

## when

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| The grammar, and its 4096 bytes and depth 64 | VS Code's when clauses | `when.Parse` | floor |
| Where the values come from | a map or layers | `when.Map`, `when.Layered` | built |
| An adapter for a context | none | `when.ContextFunc` | built |

## workspace

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| Its keys | `workspace.DefaultRules` | `workspace.WithBindings`, `workspace.Workspace.SetBindings` | built |
| Its own commands, on a key | run in place, past the program's registry | `workspace.WithoutOwnCommands` | built |
| Esc closes the top overlay | always | `workspace.EscConsumer` | built |
| Its commands for a registry | given only when asked | `workspace.Commands` | built |
| The background colour query | sent at start | `workspace.WithoutBackgroundQuery` | built |
| The theme | follows the terminal's profile and background | `workspace.WithTheme`, `workspace.WithThemeBuilder`, `workspace.WithProfile`, `workspace.WithBackground`, `workspace.WithGlyphs`, `workspace.Workspace.SetTheme` | built |
| The width method | WcWidth until mode 2027 | `workspace.WithWidthMethod` | built |
| The window clamp | `MaxSide` and `MaxCells` | `workspace.WithSize` | floor |
| Chrome | rounded borders | `workspace.WithChrome`, `workspace.WithPaneChrome`, `workspace.WithBorder` | built |
| An overlay's chrome | a bordered box with a title | `workspace.Overlay.Bare` | built |
| Pane titles, badges and views | cleaned | `safetext.Clean` | floor |
| The mouse | on | `workspace.WithoutMouse` | built |
| Click to focus, drag to resize, one at a time | on with the mouse | `workspace.WithoutMouseFocus`, `workspace.WithoutMouseResize` | built |
| Focus | the first pane of the ring | `workspace.WithFocus`, `workspace.WithFocusRing`, `workspace.Focusable` | built |
| Focus when the focused pane hides | the ring's first pane | `workspace.WithFocusFallback`, `workspace.FocusFallback`, `workspace.FocusFallbackFunc` | built |
| A help footer | the workspace's bindings and the focused pane's | `workspace.Workspace.Bindings` | built |
| Text it shows: results, reasons, help | English | `workspace.WithCatalog`, `workspace.Messages` | built |
| A modal overlay takes clicks outside it | always | `workspace.Overlay.Modal` | decided (0002-MADR-multi-pane-workspace-layouts.md) |

## palette

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| Its keys | `palette.DefaultRules` | `palette.DefaultRules` | built |
| Its commands' IDs and scope | `palette.open` and the picker's moves, in `kind:picker` | `palette.OpenID`, `palette.SelectNextID`, `palette.PickerScope` | built |
| A completion pop-up's keys under another ID | bound in `overlay:completion` only | `palette.CompletionRules` | built |
| A wrapper of a built-in provider | `Open` tells each provider that has `Opened` | `palette.Opener` | built |
| The overlay | `palette`, 72 by 16, centred | `palette.WithID`, `palette.WithAnchor`, `palette.WithSize` | built |
| Hits kept | 200 | `palette.WithLimit` | built |
| A provider's error | dropped | `palette.WithLogger` | built |
| Key hints' system | the running one | `palette.WithGOOS` | built |
| The input's placeholder | none | `palette.WithPlaceholder` | built |
| Recents | not recorded | `palette.WithRecents` | built |
| A completion pop-up | not | `palette.WithoutInput` | built |
| The argument stage | for a hit with parameters | `palette.Hit.Params` | built |
| A line-mode picker's entries | a provider of them, its hits with no `Run` | `palette.FromEntries` | built |
| A click on a row | accepts it | `palette.WithoutClickAccept` | built |
| Accepting a hit | closes the picker | `palette.WithoutCloseOnAccept` | built |
| A query of `?` | lists the prefixes | `palette.WithoutPrefixList` | built |
| Text it shows, a provider's rows too | English | `palette.WithCatalog`, `palette.Messages`, `palette.Search.Catalog` | built |
| Hit text | cleaned | `safetext.Clean` | floor |
| The file provider's limits | an index above 5000 paths, a walk of 200 000 | `palette.WithIndexAbove`, `palette.WithMaxFiles` | built |
| Recents' half-life and size | 7 days, 500 | `palette.WithHalfLife`, `palette.WithMaxEntries` | built |
| Recents' clock | `time.Now` | `palette.Frecency.Score` | decided (0008-MADR-command-palette.md) |
| A recent hit's boost | at most one consecutive-match bonus | `palette.Recents` | decided (0008-MADR-command-palette.md) |
| A query's length | 256 characters | `palette.Picker.Open` | floor |

## theme, glyph and layout

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| The palettes | dark, light and unknown | `theme.WithPalette`, `theme.WithPaletteFor` | built |
| The styles | from the palette | `theme.Theme.Styles` | built |
| The glyphs | Unicode or ASCII | `glyph.Set`, `glyph.Unicode`, `glyph.ASCII` | built |
| The presets' sizes and folds | a 30% sidebar, folds at 100, 70 and 16 columns | `layout.WithoutResponsive` | built |
| A layout state's version | 1 | `layout.State` | floor |

## tuitest

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| The update switch | `-tuitest.update`, `TUITEST_UPDATE`, or a test's own `-update` | `tuitest.Golden` | decided (AGENTS.md, Pre-add checks) |

## termcap and termcap/termcaptea

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| The probe | sends its batch | `termcap.WithDisabled` | built |
| The probe, by the rule's name | sends its batch | `termcap.WithoutQueries` | built |
| The background query, and the DECRQMs | sent | `termcap.WithoutBackgroundRequest`, `termcap.WithoutModeQuery` | built |
| One query of the batch | sent | `termcap.WithoutQuery` | built |
| A query of the program's own | none | `termcap.WithQuery` | built |
| The gated queries | sent where the heuristic allows | `termcap.WithoutHeuristic` | built |
| The gated queries, off | sent where the heuristic allows | `termcap.WithoutGatedQueries` | built |
| Mode 2031 | set when supported | `termcap.WithoutColorSchemeUpdates` | built |
| The probe's timeout | 2 s | `termcap.WithTimeout` | built |
| What the environment says | read from the `Env` given | `termcap.WithOverride`, `termcap.WithAppearanceEnv`, `termcap.WithAppearanceHook`, `termcap.WithConsoleHost` | built |
| The system the identity is read for | the running one | `termcap.WithGOOS` | built |
| One capability view, apart from the brand | from the brand's table | `termcap.Caps.LinksSupport`, `termcap.Caps.NotifyOSC9Support`, `termcap.Caps.NotifyOSC777Support`, `termcap.Caps.KeyboardRequest`, `termcap.Caps.PointerSupport`, `termcap.Caps.ProgressSupport` | built |
| A reply's length | 1 KiB | `termcap.ParseReply` | floor |
| The DA1 sentinel | sent last | `termcap.Probe.Start` | floor |
| The report | 80 columns, text | `termcap.WithReportWidth`, `termcap.WithReportJSON` | built |
| The report's findings and notes | English | `termcap.WithReportCatalog`, `termcap.Messages` | built |
| tmux's facts | not asked | `termcap.TmuxQuery`, `termcap.ParseTmux`, `termcap.Probe.SetTmux` | built |
| Modes 2026 and 2027 in a Bubble Tea program | asked by Bubble Tea, not the prober | `termcaptea.NewProber` | decided (0020-MADR-charm-free-cores-glyphs-and-safetext.md) |

## termsvc

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| A notification's protocol | OSC 99, 9, 777, then the bell | `termsvc.WithProtocol` | built |
| The bell as the last protocol | under `Auto` | `termsvc.WithoutBell` | built |
| When a notification is sent | while unfocused | `termsvc.WithPolicy` | built |
| A notification backend | none | `termsvc.WithBackend`, `termsvc.BackendFunc`, `termsvc.WithBackendTimeout` | built |
| A notification filter | none | `termsvc.WithNotifyFilter` | built |
| A notification's title and body | 80 and 240 cells | `termsvc.WithTitleCells`, `termsvc.WithBodyCells` | built |
| The clipboard | OSC 52 | `termsvc.WithClipboard`, `termsvc.WithCopyTimeout` | built |
| The copy's route | by the terminal and the multiplexer | `termsvc.WithCopyRoute` | built |
| An OSC 52 copy's length | at most 100,000 bytes; a program's clipboard takes any | `termsvc.MaxCopyBytes` | floor |
| A link's schemes | http, https, file, mailto | `termsvc.Linker` | built |
| Text it writes | cleaned | `safetext.Clean` | floor |

## termkey

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| A paste's and a sequence's bounds | 1 MiB and 4 KiB | `termkey.Decoder.MaxPaste`, `termkey.Decoder.MaxSequence` | built |
| The escape timeout | the host's, 50 ms suggested | `termkey.Decoder.Flush` | built |
| How keys are read | xterm's, the Kitty protocol's and bracketed paste | `termkey.Decoder.Decode` | floor |

## safetext

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| What survives | by the `Rules` given | `safetext.Rules` | built |
| Invisible and bidirectional controls, invalid UTF-8 | removed, or U+FFFD | `safetext.Rules` | floor |
| A kept OSC 8's length | at most 2,048 bytes; a longer one is removed | `safetext.Rules` | floor |

## fuzzy

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| Letter case | smart | `fuzzy.WithCase` | built |
| Word delimiters | slash, backslash, comma, colon, semicolon, the vertical bar and space | `fuzzy.WithDelimiters` | built |
| The alignment bound | 512 | `fuzzy.WithMaxAlign` | built |
| fzf's extended syntax | off | `fuzzy.WithExtended` | built |
| A rune normaliser | none | `fuzzy.WithNormalizer` | built |
| The index's overlap and candidates | 0.3 and 2000 | `fuzzy.WithMinOverlap`, `fuzzy.WithMaxCandidates` | built |
| A query's length | 256 clusters | `fuzzy.NewMatcher` | floor |
| A boost's bound | one consecutive-match bonus | `fuzzy.Matcher.RankContext` | decided (0008-MADR-command-palette.md) |

## ask and ask/asktea

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| How text is measured | `ansi.WcWidth` | `ask.WithMethod` | built |
| The glyphs, the prompt among them | Unicode | `ask.WithGlyphs` | built |
| The region the question is drawn in | its own, measured as the question is | `ask.WithRegion` | built |
| A reason's bound | 2048 bytes | `ask.WithReasonLimit`, `ask.DefaultReasonLimit` | built |
| Its own words: the label before a reason, the reason's echo, a cancel's word | English | `ask.WithCatalog`, `ask.Messages` | built |
| How the question's text and a reason are cleaned | `safetext.Line`, never less | `ask.WithRules` | built |
| What cancels | the cancel answer's key, ctrl+c, and the host's `Cancel` | `ask.Question`, `ask.Asker.HandleInput` | decided (0023-MADR-line-mode-components.md D4) |
| A reason's editing keys | `lineedit.DefaultRules`, in `kind:composer` | `ask.WithKeymap`, `lineedit.DefaultRules` | built |
| A word or an answer wider than its whole row | broken at the width | `ask.Layout` | decided (0023-MADR-line-mode-components.md A2) |
| The overlay: its ID, place and width | `ask/asktea.DefaultID`, centred, the workspace's width | `ask/asktea.WithID`, `ask/asktea.WithAnchor`, `ask/asktea.WithWidth` | built |
| The overlay's question: its method and glyphs | the workspace's | `ask/asktea.WithAsk` | built |
| Esc in the overlay | closes it, the question canceled | `workspace.EscConsumer` | decided (0008-MADR-command-palette.md) |

## card

The prompt card ([0032-MADR](../decisions/0032-MADR-interactive-prompt-cards-for-line-mode-clis.md)).
A card is an engine that does no I/O, as `ask` is: the host gives it the
width, the input and the time, and drains its events. It starts no
goroutine or timer of its own, and has no deadline: it waits for input
indefinitely.

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| How text is measured | `ansi.WcWidth` | `card.WithMethod` | built |
| The glyphs: the frame, the cursor, the cut, the marks, the hint's arrows | Unicode; an empty field filled from the matching tier | `card.WithGlyphs` | built |
| A space at a row break in text being approved | drawn as `glyph.Set.Space` (`␣`; ASCII `_`), so it is seen | `card.WithGlyphs`, `glyph.Set` | built |
| Colour | none: the highlight is the cursor glyph, the recommended mark a glyph and a word | `card.WithPaint`, `card.Paint` | built |
| How label-like text is cleaned: kind, asker, subject, labels, note, echoes, the catalogue's words | `safetext.Line` with `Visible`, never less | `card.WithRules` | built |
| Its own words | English | `card.WithCatalog`, `card.Messages` | built |
| The frame | drawn from `card.MinFrameWidth` cells | `card.WithoutFrame`, `card.MinFrameWidth` | built |
| The host's header row above the card | none | `card.WithHeader` | built |
| Rows the subject and body may take | 8, then cut with "? for more" | `card.WithSubjectRows`, `card.DefaultSubjectRows` | built |
| Rows the details may take while shown | 12, the count of the rest the last | `card.WithDetailRows`, `card.DefaultDetailRows` | built |
| What is left in the scrollback when a card is done | the title's left part, the subject and the answer | `card.WithoutEcho` | built |
| The region the card is drawn in | its own, measured as the card is; a host shares one among its cards and shows one at a time | `card.WithRegion`, `card.Card.Show`, `card.Card.Hide` | built |
| The keys, in `card.CardScope` and, in a field, `card.FieldScope` and `lineedit.ComposerScope` | `card.DefaultRules`: the arrows move, enter selects, tab and shift+tab ask for the next and previous prompt, ? toggles the details, esc skips or, in a field, goes back | `card.WithKeymap`, `card.DefaultRules`, the command IDs `card.MoveUpID` and its kin | built |
| The digits | 1 to 9 pick the offer of that number, as enter does; they are outside the keymap | `card.WithoutDigits` | built |
| ctrl+c | cancels, in a field too; outside the keymap | none: the process's own key (AGENTS.md, TUI convention 2) | floor |
| A field's text | bounded at 2048 bytes, cleaned as typed, and never keeping colour or links, whatever `card.WithRules` keeps; the typed form's field line too | `card.WithTextLimit`, `card.DefaultTextLimit` | built |
| Enter and the digits just after the card first draws | act at once | `card.WithArmDelay` | built |
| What esc does in the choices | `card.CardSkip`: the card stays live and the host decides | `card.SkipID`, `card.WithKeymap` | built |
| What ends a card | a selection, ctrl+c, or the host's end of it | `card.Card.Cancel`, `card.Card.CancelWith`, `card.Card.Finish` | built |
| Links the rules keep, where they keep SGR and name no schemes | `http`, `https` and `mailto` only | `card.WithRules`, `safetext.Rules` | built |
| What the typed form writes, for input that is not a terminal or a screen reader | plain text a line at a time: no escape byte, colour, link or border, whatever `card.WithPaint` and `card.WithRules` say, and none of the screen's options (frame, header, keys, digits, echo, arm delay, rows, region) act; a number picks, `?` writes the details and, as the screen card does, sends the host a `CardDetails` event first, the catalogue's words for next, previous and skip ask the host for another prompt (a word a catalogue leaves empty is neither named in the prompt nor a word), anything else, an empty line included, is not an answer and never picks the default | `card.NewCard` for the screen form instead; `card.WithCatalog`, `card.Messages` for its words; `card.WithMethod`, `card.WithGlyphs` | built |
| Whether the typed form's input is echoed | echoed, as a terminal's is: the form writes no line break after a line it reads | `card.WithInputNotEchoed`, for input that is not echoed: the form then writes the line break itself, first, after each line | built |
| A line that answers the typed form's choice | at most 32 bytes: a longer line is not an answer | none: the bound on untrusted input (the number of a choice needs no more) | floor |
| The dots in the host's header | `card.Dots`: the glyph set's Running for the current prompt, Done for an answered one, Pending for the rest, a space apart; an empty glyph field filled from the matching tier | `card.Dots`'s glyph set argument, the host's own header text | built |
| How the text being approved is cleaned: `Body`, `Details` | every control, escape sequence, bidirectional and zero-width character shown escaped, none dropped; a diff by `safetext.Strict` with its `Escape` option, tabs expanded; wrapped by cluster, no space dropped | `card.Content.Diff` | floor |

## pick

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| How text is measured | `ansi.WcWidth` | `pick.WithMethod` | built |
| The glyphs: the prompt, the focus marker and the ellipsis | Unicode | `pick.WithGlyphs` | built |
| The prompt | the glyphs' | `pick.WithPrompt` | built |
| The query it starts with | empty | `pick.WithQuery` | built |
| The list's height | 10 rows, fewer when there are fewer entries | `pick.WithHeight`, `pick.DefaultHeight` | built |
| An index before ranking | above 5000 entries | `pick.WithIndexAbove`, `pick.DefaultIndexAbove` | built |
| The region it is drawn in | its own, measured as the entries are | `pick.WithRegion` | built |
| Its keys | `pick.DefaultRules`, alone | `pick.WithKeymap`, `pick.DefaultRules` | built |
| Its commands' IDs and scope | `pick.select.next` and the others, in `kind:chooser` | `pick.SelectNextID`, `pick.ChooserScope` | built |
| Its own words: the count, no results and a cancel's word | English | `pick.WithCatalog`, `pick.Messages` | built |
| How the entries' text, the prompt and the query are cleaned | `safetext.Line`, never less | `pick.WithRules` | built |
| What cancels besides its keys | ctrl+c, outside the keymap, and the host's `Cancel` | `pick.Chooser.Cancel` | decided (0023-MADR-line-mode-components.md D4) |
| The query's editing keys | `lineedit.DefaultRules`, in `kind:composer` after `kind:chooser` | `pick.WithKeymap`, `lineedit.DefaultRules` | built |
| Equal matches | in the order given | `pick.NewChooser` | decided (0023-MADR-line-mode-components.md A4) |
| A query's length | 1024 bytes | `pick.NewChooser` | floor |
| The matched cells styled | none: the zero `stream.Markup` | `pick.WithMarkup`, `stream.DefaultMarkup` | built |

## lineedit and lineedit/lineedittea

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| How text is measured | `ansi.WcWidth` | `lineedit.WithMethod` | built |
| The glyphs the prompts default to | Unicode | `lineedit.WithGlyphs` | built |
| The prompt and the continuation prompt | the glyphs' `Prompt` and `Ellipsis`, each with a space | `lineedit.WithPrompt`, `lineedit.WithContinue` | built |
| A header above each prompt | none | `lineedit.WithHeader` | built |
| The history | none | `lineedit.WithHistory`, `lineedit.MemHistory` | built |
| A `MemHistory`'s bound | 1000 entries | `lineedit.MemHistory.Max`, `lineedit.DefaultHistorySize` | built |
| A `MemHistory`'s empty entries and repeats | dropped | `lineedit.History` | decided (0023-MADR-line-mode-components.md A3) |
| Completion | none | `lineedit.WithCompleter`, `lineedit.CompleterFunc` | built |
| Its keys | `lineedit.DefaultRules`, alone | `lineedit.WithKeymap`, `lineedit.DefaultRules` | built |
| Its commands' IDs and scope | `lineedit.submit` and the others, in `kind:composer` | `lineedit.SubmitID`, `lineedit.ComposerScope` | built |
| shift+enter's newline | bound where the keymap's features say the terminal sends it | `keymap.Settings` | built |
| The text's bound | 4096 runes | `lineedit.WithLimit`, `lineedit.DefaultLimit` | built |
| A bracketed paste | inserted, editable | `lineedit.WithPaste`, `lineedit.PasteSubmit` | built |
| The external editor, on ctrl+x ctrl+e | off | `lineedit.WithExternalEditor` | built |
| ctrl+l clearing the screen | off | `lineedit.WithClearScreen` | built |
| The region it is drawn in | its own, measured as the text is | `lineedit.WithRegion` | built |
| How typed text, a completion, the prompts and the header are cleaned | `safetext.Line`, never less | `lineedit.WithRules` | built |
| A paste, an entry recalled and a text set | cleaned by the rules with line breaks and tabs kept, never below printable text, line breaks and tabs | `lineedit.WithRules` | floor |
| ctrl+c | `EditInterrupt`, outside the keymap, the text kept | `lineedit.ComposerEvent` | decided (0023-MADR-line-mode-components.md D6) |
| The pane's name in its events | `lineedit/lineedittea.DefaultID` | `lineedit/lineedittea.WithID` | built |
| The pane's composer: its method and glyphs | the workspace's | `lineedit/lineedittea.WithComposer` | built |

## stream

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| How text is measured | `ansi.WcWidth` | `stream.WithMethod` | built |
| Styling | none: the zero `Markup`; gobble's is `DefaultMarkup` | `stream.WithMarkup`, `stream.DefaultMarkup` | built |
| Wrapping prose | none | `stream.WithWidth`, `stream.Printer.SetWidth` | built |
| A table's layout | its columns as wide as their widest cell, aligned as its delimiter row says | `stream.WithoutTableLayout` | built |
| How the reply is cleaned | `safetext.Text`, never less | `stream.WithRules` | built |
| A paragraph's line | held until the next line comes, or the reply ends | `stream.Printer.Flush` | decided (0023-MADR-line-mode-components.md A3, Q10) |
| A table | held until a blank line or another block ends it | `stream.Printer.Flush` | decided (0023-MADR-line-mode-components.md D7, A6) |
| A link | its text in the `Link` style and its destination in the `URL` style, no OSC 8 | `stream.Markup` | decided (0023-MADR-line-mode-components.md A6) |
| A long run with no blank line | cut after 2 KiB, at the next line where its block may be split | `stream.WithRelaxAfter` | built |
| An unclosed emphasis, backtick run, strikethrough or link at a partial line's end | held back until it closes or the line ends | `stream.WithoutInlineHoldback` | built |
| The partial last line | shown, when no complete line is queued | `stream.WithoutPartialLine` | built |
| `Interpret`'s bounds | 50,000 rows, the oldest dropped past them; 8,192 columns a row | `stream.InterpretOptions`, `stream.DefaultInterpretRows`, `stream.DefaultInterpretCols` | built |
| A line's end, from a `Printer` or a `Writer` | LF | `stream.WithCRLF` | built |
| A `Writer`'s destination at `Close` | left open: it is the program's | `stream.Writer.Close` | decided (0009-MADR-streaming-content-engine.md A8) |
| Code highlighting | none | `stream.WithHighlighter`, `stream.HighlighterFunc` | built |
| Code shown plain | over 512 KiB, 10,000 lines or 4 KiB in one line | `stream.WithHighlightLimits` | built |
| A partial line's unclosed math, `\(` or `$$` | shown | `stream.WithMath` | built |
| A table wider than the width, in `Plain` (a `Printer`'s is never wrapped) | key/value records, then stacked records, then its source | `stream.WithoutTableLayout`, `stream.FitTable` | built |
| Live tool output that `Bounded` keeps | all of it to 64 KiB, then its first 20 and last 20 lines, each line cut at 4 KiB | `stream.WithMaxBytes`, `stream.WithHeadLines`, `stream.WithTailLines`, `stream.WithMaxLineBytes` | built |
| How `Bounded` cleans | `safetext.Text`, never less than `safetext.StatusLine` | `stream.WithRules`, given to `stream.NewBounded` | built |
| `Bounded`'s omitted line and its Ellipsis | English; `glyph.Unicode` | `stream.WithCatalog`, `stream.Messages`, `stream.WithGlyphs` | built |

## frame and frame/frametea

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| A frame's rate | 60 a second, clamped to 1 to 120, as Bubble Tea's | `frame.WithFPS` | built |
| When the adaptive pacer catches up | at 8 items queued, or the oldest 120 ms old | `frame.WithCatchUpDepth`, `frame.WithCatchUpAge` | built |
| When it eases back | once at most 2 items and 40 ms have held for 250 ms | `frame.WithSmoothDepth`, `frame.WithSmoothAge`, `frame.WithHold` | built |
| Catching up again within that hold | only at 64 items, or 300 ms | `frame.WithSevereDepth`, `frame.WithSevereAge` | built |
| The scheduler's goroutine | one, while a frame is due, from `NewScheduler` to `Close` | `frame.Scheduler.Close` | built |
| Push delivery's goroutine | one for each `Forward`, until its stop or the scheduler's `Close` | `frame/frametea.Forward` | built |
| A coalescer's wait when no frame comes | 100 ms | `frame.NewCoalescer` | built |
| Animation ticks | 83 ms for a slow animation, one frame at 60 fps for a fast one, none when nothing animates | `frame.Ticks` | built |
| A stalled terminal | reported once after 5 s with no write completing | `frame.WithStallAfter` | built |
| How long an output's write waits for the terminal | 100 ms, then it returns and later draws merge | `frame.WithWriteWait` | built |
| An output's goroutine | one while a write is in flight, from `NewOutput` to `Close` | `frame.Output.Close` | built |
| An upgrade's goroutine | one for each job, cancelled when replaced and on `Close` | `frame.Upgrader.Close` | built |

## inputfilter and inputfilter/inputfiltertea

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| Wheel notches | summed, at most one message every 16 ms | `inputfilter.WithoutWheelCoalescing`, `inputfilter.WithInterval` | built |
| Mouse motion | one sample every 16 ms | `inputfilter.WithoutMotionThrottle` | built |
| Paste-burst detection | off; when on, codex's 3 characters at most 8 ms apart, flushed after 8 ms idle, 60 ms on Windows | `inputfilter.WithPasteBurst`, `inputfilter.PasteBurstConfig` | built |
| The flush driver's goroutine | one, while a flush is due, until `Close` | `inputfilter.Flusher.Close` | built |
| The filter's goroutine | one from `Attach` to its stop, sending each due flush and each held message's drain through the program's `Send` | `inputfilter/inputfiltertea.Filter.Attach` | built |
| Wheel events a notch | 1 | `inputfilter.WithWheelProfile` | built |
| Typeahead | none held, none dropped | `inputfilter.Flusher.Capture`, `inputfilter.Flusher.Quarantine` | built |
| A report or reply split past the reader's 50 ms | rejoined from an unknown head of three bytes or more, which waits up to 500 ms for the rest | `inputfilter.WithoutReassembly`, `inputfilter.WithReassemblyWindow` | built |
| An X10 report ConPTY re-encoded | repaired | `inputfilter.WithoutX10Repair` | built |
| A probe reply rejoined after its deadline | given back as it came, unless a matcher knows it | `inputfilter.WithReplies` | built |
| A paste's CR and CRLF | made LF | `inputfilter.WithoutPasteNormalization` | built |
| An empty bracketed paste | a `ClipboardImageRequestMsg` | `inputfilter.WithoutClipboardImageRequest` | built |
| grok's PowerShell burst rules | off | `inputfilter.PasteBurstConfig`, `inputfilter.PowerShellPasteBurst` | built |

## stream/streamtea

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| Following the tail | on, until the user scrolls up; again at the bottom | `stream/streamtea.WithoutFollow` | built |
| The pane's keys | up, down, pgup, pgdown, home and end, in the "kind:docpane" scope | `stream/streamtea.DefaultRules` | built |
| How queued lines are released | the adaptive pacer | `stream/streamtea.WithPacer` | built |

## transcript

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| What it keeps | 4 MiB of pieces, the oldest dropped past it | `transcript.WithMaxBytes`, `transcript.DefaultMaxBytes` | built |
| A reprint's rows | the newest 10,000, as the terminal shows them at the width | `transcript.WithMaxRows`, `transcript.DefaultMaxRows` | built |
| The wait after the last resize | 150 ms | `transcript.WithSettle`, `transcript.DefaultSettle` | built |
| How a row's cells are counted | `ansi.WcWidth` | `transcript.WithMethod` | built |
| The reprint clearing the scrollback | `CSI 3 J` written, after `CSI 2 J` | `transcript.WithoutScrollbackClear` | built |
| The reprint as one synchronized update | mode 2026 set and reset | `transcript.WithSynchronized` | built |
| How `AddText`'s text and the notice are cleaned | `safetext.Text`, never less | `transcript.WithRules` | built |
| The notice when a reprint left output out | "(earlier output is not shown again)", unstyled | `transcript.WithCatalog`, `transcript.Messages`, `transcript.WithNoticeStyle` | built |
| When a reprint is made | once the last resize has settled and the host says its output is idle, or when the host asks; idle is the host's own output, at a line's start, a reply's Printer idle or not (0023-MADR A15) | `transcript.Transcript.HandleTimeout`, `transcript.Transcript.Reprint` | decided (0023-MADR-line-mode-components.md D9, A8) |
| How a kept reply is drawn | what its Printer has printed, a held line left for the Printer to print | `stream.Printer.Printed` | built |

## inline and inline/inlinetest

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| How text is measured | `ansi.WcWidth` | `inline.WithMethod` | built |
| Each drawing one synchronized update, the cursor hidden, a `Print`'s text inside it, its own mode 2026 sequences dropped | on | `inline.WithSynchronized` | built |
| A cursor query on a resize | `CSI 6 n` sent | `inline.WithoutCursorQuery` | built |
| The wait for the cursor report | 150 ms | `inline.WithReportWait`, `inline.DefaultReportWait` | built |
| How the terminal re-wraps, when the report does not say | a re-wrap | `inline.WithReflow` | built |
| The rows shown | every row | `inline.WithHeight`, `inline.Region.SetHeight` | built |
| A row wider than the width | cut to it | `inline.Region.Resize` | floor |
| The cursor report, while a resize asks for one | taken from the input, the first row's too; a late one dropped | `termcap.ParseReply` | floor |
| Reading the input | only when asked, one read at a time, never closed | `inline.NewReader` | decided (0023-MADR-line-mode-components.md D3) |

## msgcat

| Behaviour | Default | Control | Status |
| :--- | :--- | :--- | :--- |
| A message's text | its package's English default | `msgcat.Catalog`, `msgcat.Table`, `msgcat.CatalogFunc` | built |
