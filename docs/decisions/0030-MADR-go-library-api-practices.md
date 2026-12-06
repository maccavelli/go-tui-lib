---
status: accepted
date: 2026-12-05
decision-makers: the repository owner
consulted: the Go standard library's package documentation (context, log/slog, sync, bytes, strings, net/http, regexp); the Go blog, "Contexts and structs"; Go's revive and errorlint linters as golangci-lint 2.14.0 runs them
informed: contributors, through AGENTS.md
---
# Hold go-tui-lib's exported API to the Go library practices: a runnable example in every package, a stated zero value and concurrency contract on every stateful type, named errors, one logger shape, and no package state, enforced by `internal/conformance`

## Context and Problem Statement

On 2026-10-19, with [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md)
at Step 9 (the documentation, the `v0.13.0` release and the close-out), the
owner asked for the codebase to be assessed against eight practices for Go
shared libraries, and brought into compliance where it is not:

> based on best practices for writing go shared libraries and SDKs, the
> following recommendations are best practices and general standards.
> assess whether or not we are aligned with these, and if we are not,
> evaluate and analyze how to bring us into compliance and standards
> adherence with any that relate, or apply to this project.

The eight practices, by their headings: accept interfaces, return concrete
types; keep the public surface small; small interfaces; construction
patterns (a useful zero value when practical, `NewXxx` constructors,
functional options); error handling (return `error`, never panic for
ordinary failures, wrap with `%w`, document which errors can be returned);
context (`context.Context` first, when an operation can be cancelled);
documentation (a godoc comment on every exported type, function and method,
naming concurrency, terminal ownership and side effects, and runnable
examples); and no unnecessary global state.

The assessment found the library aligned on most of them, and seven gaps.
Offered two sequencings, the owner chose the first, and widened it:

> option a, proceed, bring all into scope to be addressed now.

Option A puts the `palette` and `fuzzy` items, which no tag has released,
into 0008-PLAN as a deviation before its Step 9, and everything else into
this record's PLAN. "All now" means both land before `v0.13.0` is tagged.

This record decides how each gap closes, which apparent gaps are kept on
purpose, and how each rule is enforced so that it holds after this work.

### What was measured, not assumed

Every number below comes from one of six instruments. Each instrument was
first run against an input built to break it, and seen to report what was
planted, before it was run on the repository. The scratch tools ran at
`221ba62` (HEAD, a clean tree) in a scratch module outside the repository,
with `GOWORK=off`; none of them is committed. The checks this record adds to
`internal/conformance` (D2, D3, D4, D6, D8) replace them.

| # | Instrument | What it does | Seen to fail on | Result |
| :--- | :--- | :--- | :--- | :--- |
| M1 | API analyzer, `golang.org/x/tools/go/packages` v0.51.0, type-checked | for every package of the root module: exported API counts; each exported interface's method count and whether it is sealed; each exported function returning an interface; parameters that are pointers to another package's struct; `context.Context` position, and contexts in any struct; explicit `panic` calls; `init` functions; package-level variables, and every assignment, `++`, `--`, `delete` or `clear` of one outside its declaration, in non-test files and, in a second run, in test files; doc comments; error-returning functions with their docs; the types a package-level function returns by pointer, with their docs; each method of another package's struct a package calls | a fixture package with one planted violation of each of 16 kinds, then 7 more kinds as they were added (a context in an unexported struct, an interface's uses, a silent concurrency doc, an error-returning function, a test writing a package variable, a pointer-constructed type, an undocumented type): every kind reported, and the cases planted to pass were not. One planted doc read "says nothing about goroutines" and so contained the keyword; it was reworded and the check then reported it as silent. The method-call listing needs a second package of the module, which the fixture has not, so it was checked against two calls read in the source (`palette/providers.go`: `r.reg.Available`, `r.reg.Dispatch`) | tables in F1 to F11 |
| M2 | Blocking analyzer, `golang.org/x/tools/go/ssa` v0.51.0 | for each exported function and method, whether it reaches on its caller's goroutine, through static calls inside the module, a channel receive or send, a `select` with no default, `sync.WaitGroup.Wait`, `sync.Cond.Wait`, `time.Sleep`, `tea.Program.Run` or `Wait`, or I/O (`io.ReadAll`, `io.Copy`, `io.WriteString`, `fs.ReadFile`, `fs.WalkDir`, `os.Open`, `os.OpenFile`, `(*os.File).Read`/`Write`, or an interface `Read`/`Write`); a `go` statement and a returned closure are not followed | a fixture with five blocking functions (a channel receive through a helper, `time.Sleep`, `WaitGroup.Wait`, `io.ReadAll`, one taking a context) and three that must not count (one starting a goroutine, one returning a closure, one calling `fmt.Sprint`): exactly the five reported. Its first run on the repository followed calls into the runtime and reported nearly every function, through the allocator reaching the collector's channel receive (`runtime/mgc.go:1721`); it was corrected to follow only the module's own functions, and re-proved on the fixture | F9 |
| M3 | Zero-value probe, `reflect` | for each of the 123 exported struct types of the public packages, a zero value, then every exported method called with zero arguments, a panic recovered and a 2 s timeout; then the calls whose zero arguments could be the cause repeated with real arguments; then each stateful type's zero value compared, field by field, with what its constructor builds from empty arguments | a control struct equal to its "constructor" reported equal, and one differing in two fields reported both fields | F5 |
| M4 | golangci-lint 2.14.0 with the repository's `.golangci.yml`, in a scratch clone | four violations planted in one file of `when`: `fmt.Errorf("planted %d: %v", n, err)`; a function taking its context second; an undocumented exported function; an undocumented exported method `Detail`, beside undocumented `Error` and `String` methods | the 4 issues reported: errorlint on `%v`, revive `context-as-argument`, revive `exported` on the function and on `Detail`. `Error` and `String` were not reported | F8, F9, F10 |
| M5 | `scripts/go-apicheck.py`, in a scratch clone | `keymap.FromRegistry`'s parameter narrowed from `*command.Registry` to `interface{ Lookup(command.ID) (command.Command, bool) }` | before: "against v0.12.0, 0 incompatible change(s)"; after: "1 incompatible change(s)", `./keymap.FromRegistry: changed from func(*…command.Registry) Describer to func(interface{Lookup(…)}) Describer` | F1 |
| M6 | Reading | the files and lines the evidence index names; `git ls-tree v0.12.0` for what the last tag released | — | every finding |

M2 does not follow calls through an interface or a function value, other
than an interface's `Read` or `Write`. M1's assignment check does not see a
write through a method call or a pointer alias. Neither limit affects a
finding below; each finding says what its instrument covers.

### Findings

**F1. Accepting interfaces: no standard-library concrete type is taken
where an interface exists; seven parameters take one of this library's
own engines.** No exported function or method takes `*os.File`,
`*bytes.Buffer`, `*strings.Builder`, `*bufio.Reader`/`Writer`,
`*strings.Reader`, `*bytes.Reader` or `*http.Client` (M1). Readers and
writers come in as `io.Reader`, `io.Writer` and `fs.FS`. Nine parameters
are pointers to another package's struct (M1):

| Parameter | Where | What the package then calls on it | In `v0.12.0` |
| :--- | :--- | :--- | :--- |
| `*slog.Logger` | `command.SlogAuditor`, `command/audit.go:37` | its logging methods (F12) | yes |
| `*flag.FlagSet` | `launch.Flags.RegisterFlags`, `launch/flags.go:20` | `Var`, `BoolVar` (`:21-22`): the standard `flag` registration, which Cobra and ff take through their own adapters (`:17-19`) | yes |
| `*command.Registry` | `keymap.FromRegistry`, `keymap/help.go:27` | `Lookup` (M1) | yes |
| `*command.Registry` | `launch.WithRegistry`, `launch/option.go:31` | `Attach` (M1) | yes |
| `*command.Registry` | `palette.FromRegistry`, `palette/providers.go:25` | `Available`, `Dispatch` (M1) | no |
| `*workspace.Workspace` | `palette.NewPicker`, `palette/picker.go:139` | 7 methods: `KeyPath`, `Push`, `Update`, `WhenContext`, `Theme`, `WidthMethod`, `Bindings` (M1) | no |
| `*workspace.Workspace` | `palette.Panes`, `palette/providers.go:160` | 5 methods: `Pane`, `Panes`, `State`, `Focus`, `Toggle` (M1) | no |
| `*keymap.Keymap` | `workspace.WithBindings`, `workspace/bindings.go:117` | `KeyBinding` (M1, `workspace/help.go:33`), and it is passed to `keymap.NewDispatcher` (`workspace/workspace.go:389`) | yes |
| `*keymap.Keymap` | `workspace.Workspace.SetBindings`, `workspace/bindings.go:125` | as `WithBindings` | yes |

Narrowing a released one is an incompatible change: M5 measured it for
`keymap.FromRegistry`. `palette` and `fuzzy` are in no tag
(`git ls-tree v0.12.0 palette` and `… fuzzy` print nothing), so narrowing
theirs costs no compatibility, only new exported interface types.

**F2. Returning concrete types: 114 exported functions return an
interface, and each falls in a class with a reason.** (M1)

| Class | Count | Members |
| :--- | ---: | :--- |
| Sealed option constructors (AGENTS.md, API convention 4) | 88 | each named `With…`, `Without…` or `On…` (M1) |
| A type parameter, not an interface | 3 | `launch.Run` → `M`, `when.Key.Get` → `T`, `workspace.Workspace.PaneAs` → `T` |
| A Bubble Tea message whose type is unexported | 3 | `palette.SetQuery`, `workspace.Close`, `workspace.To` → `tea.Msg` |
| An interface's own signature | 3 | `palette.Picker.Update` and `workspace.Model.Update` → `workspace.Pane` (its `Update` returns `Pane`, `workspace/workspace.go:56-58`); `launch.Choice.Get` → `any` (`flag.Getter`) |
| The concrete type varies with the arguments | 5 | `layout.SidebarRight`, `SidebarLeft`, `SidebarRightBottom`, `SidebarLeftBottom` return a `Split`, a `Responsive` or a footer `Split` by option (`layout/presets.go:127-160`); `workspace.Workspace.WhenContext` returns a `when.Map` or a layered context (`workspace/context.go:69-80`) |
| A stored interface value | 1 | `workspace.Workspace.Pane` |
| An unexported implementation of an interface another package consumes | 1 | `keymap.Keymap.Help` → bubbles' `help.KeyMap` (`*helpMap`, `keymap/help.go:90-110`) |
| An adapter: an unexported implementation, or the package's own `…Func` | 10 | unexported: `command.SlogAuditor`, `palette.Files`, `FromRegistry`, `Panes`, `Recents`, `Static`, `when.Layered`; `…Func`: `command.AllowIf` (`GateFunc`), `keymap.FromRegistry` (`DescriberFunc`), `palette.FSWalker` (`WalkerFunc`) |

**F3. Small interfaces, defined by their consumer: aligned.** There are 51
exported interfaces (M1): 45 have one method (14 of them sealed option
types), 4 have two (`palette.Provider`, `workspace.Bubble`, `Focuser`,
`Pane`), and 2 have three (`launch.StreamSource`, `tuitest.T`). None has
more. Each of the 37 unsealed interfaces is used inside the package that
declares it (M1, "iface-uses"), so each is defined where it is consumed.

**F4. The public surface.** 15 public packages export 248 constants, 20
variables, 239 functions, 244 types (51 of them interfaces) and 357
methods; 9 packages sit under an `internal` directory (M1; `go list ./...`). `command` is the largest:
49 types, 37 functions and 60 methods. The surface is guarded already:
`make apicheck` against the previous tag (AGENTS.md, API convention 2), the
glossary and `TestNoTypeNameMeansTwoThings` (convention 3), and a record for
every package. Whether each export has a caller cannot be measured from
this repository, whose consumers live elsewhere; this record does not
assert that any export is unneeded.

**F5. Zero values: 1 of 14 stateful types says what its zero value is;
9 types panic or block on a zero value.** The types a package-level
function returns by pointer (M1) are 14: `command.Registry`, `fuzzy.Index`,
`fuzzy.Matcher`, `keymap.Keymap`, `keymap.Dispatcher`, `launchtest.Pipe`,
`launchtest.Terminal`, `palette.Frecency`, `palette.Picker`,
`termcap.Prober`, `termcaptest.Terminal`, `termsvc.Notifier`,
`workspace.Workspace`, `workspace.Model`. Only `workspace.Workspace` says
("Its zero value is not usable; call New.", `workspace/workspace.go:138`).
M3 measured, on a zero receiver:

| Type | Zero value | Compared with its constructor (M3) |
| :--- | :--- | :--- |
| `command.Registry` | 13 of 22 methods panic (nil pointer), `Lookup`, `Version` and `Manifest` among them | — |
| `palette.Picker` | `Open` and `View` panic (nil pointer) | — |
| `palette.Frecency` | `Record("a")` panics: "assignment to entry in nil map" | — |
| `workspace.Workspace` | 11 of 39 methods panic; documented | — |
| `launchtest.Pipe` | `Read` panics (nil pointer) | — |
| `launchtest.Terminal` | `Close` and `Type` panic (nil pointer) | — |
| `termcaptest.Terminal` | `Send` blocks for ever: a send on a nil channel | — |
| `fuzzy.Index`, `fuzzy.Matcher`, `keymap.Keymap`, `keymap.Dispatcher`, `termcap.Prober` | no method panics | differs from `NewIndex(nil)` (5 fields), `NewMatcher("")` (4), `New(Settings{}, nil)` (3), `NewDispatcher(k)` (1), `NewProber()` (`timeout`, `goos`) |
| `termsvc.Notifier` | no method panics | differs from `NewNotifier()` in `timeout` alone, which only `NotifyContext` reads (`termsvc/notify.go:285`), and only when a backend is set, which only `WithBackend` does (`:195`): the zero `Notifier` behaves as `NewNotifier()` |
| `workspace.Model` | no method panics | equal to `Wrap` of the zero model |

Two more types panic on a zero receiver: `layout.Context.Place` (nil
pointer; `Solve` makes every `Context`, `layout/layout.go:344-352`), and
`keymap.LoadError.Error`, which calls `e.Err.Error()` with no nil check
(`keymap/vscode.go:46`). `Index.At(0)` panics on any empty index, zero or
built, so it is an index out of range, not a zero-value fault.

`termcap.Prober`'s zero value does not behave as `NewProber()`: it ticks a
timeout of 0 (`termcap/prober.go:219`) and identifies a `goos` of ""
(`:334`), and `WithTimeout(0)` sets 0 deliberately (`:60`). `Frecency`'s
options already read a half-life of 0 or less, and a maximum below 1, as
the defaults (`palette/frecency.go:66-75`, `:85-90`).

**F6. Concurrency: 5 of the 14 stateful types say nothing about it, and 3
say it in words no other package or the standard library uses.** Silent
(M1): `launchtest.Pipe`, `termcap.Prober`, `termcaptest.Terminal`,
`termsvc.Notifier`, `workspace.Model`. Their code:

* `launchtest.Pipe` takes its mutex in every method
  (`launch/launchtest/launchtest.go:109-135`);
* `termcaptest.Terminal` takes its mutex in `Output`, `Painted`,
  `Sequences` and `Write`, sends replies on a buffered channel, and writes
  `timeout` in `SetRunTimeout` with no lock
  (`termcap/termcaptest/termcaptest.go:200-203`), which `Run` reads;
* `termcap.Prober`, `termsvc.Notifier` and `workspace.Model` hold no lock,
  and are driven by the program's `Update`. The command `Notifier` returns
  for a backend captures only copies (`termsvc/notify.go:285`).

The non-standard phrasings: `command.Registry`, "safe for use from any
goroutine" (`command/registry.go:55`); `launchtest.Terminal`, "safe for
use from several goroutines" (`launch/launchtest/launchtest.go:33`);
`palette.Picker`, "never concurrently" (`palette/picker.go:120`). The Go
1.27.2 standard library says "safe for concurrent use" 55 times (7 of them
"not safe for concurrent use") and "safe for use from any goroutine" 0
times (M6, over `$GOROOT/src`). `fuzzy.Index`, `fuzzy.Matcher`,
`keymap.Keymap`, `keymap.Dispatcher`, `palette.Frecency` and
`workspace.Workspace` already use it.

**F7. Panics: each explicit panic is a programming error or a documented
`Must…`; one is undocumented.** The nine `panic` calls (M1):
`command.MustNew` (`command/args.go:92`) and `when.MustParse`
(`when/when.go:79`), documented; `command.NewRegistry`
(`command/registry.go:172`), `workspace.Commands`
(`workspace/commands.go:56`), `workspace.seq` and `builtinKeymap`
(`workspace/bindings.go:72`, `:138`), `palette.rule`
(`palette/picker.go:98`) and `keymap`'s `ambiguous` table
(`keymap/keymap.go:467`), each on a definition fixed in the source; and
`fuzzy.build` (`fuzzy/index.go:93`), "an Index holds at most MaxInt32
candidates", reached from `NewIndex` (`:88`) and `Index.Update` (`:153`),
whose docs do not mention it. `palette.Picker.OpenCommand` panics through
`MustNew` and says so (`palette/picker.go:211-212`).

**F8. Errors: wrapping is enforced; 14 functions do not say what they
return.** errorlint is enabled (`.golangci.yml`) and reports a `%v` on an
error (M4). There are 20 sentinel `Err…` variables (M1). Of the 138
exported functions and methods that return an `error` (M1), 90 implement a
standard contract (`UnmarshalText`, `MarshalText`, `UnmarshalJSON`,
`MarshalJSON`, `Set`, `MarshalFlag`, `UnmarshalFlag`), 6 are `Read`,
`Write` or `Close`, and 5 are `…Func` adapters ("calls f"). Each of the
other 37 was read. These 14 do not say which errors, or on what, they fail:

| Function | Where | What the code returns |
| :--- | :--- | :--- |
| `command.ArgsOf` | `command/args.go:99` | the JSON encoder's error, wrapped |
| `command.Registry.Run` | `command/dispatch.go:51` | from `admit`: `ErrUnknown`, `ErrUnavailable` and `ErrRefused`, wrapped, an `*ArgError` (`:151-190`; `command/registry.go:85-90`), and a gate's refusal, wrapping `ErrRefused` and a `*PanicError` when it panicked (`command/gate.go:53`, `:107`); from the run: `ctx.Err()` (`:113-115`, `:131-134`) and the handler's error, a panic recovered into a `*PanicError` (`:216`, and `onLoop`'s comment, `:110-112`) |
| `command.WriteResult` | `command/result.go:55` | a result encoding error, an unknown `Format`, `w`'s error, each wrapped (`:55-80`) |
| `keymap.Keymap.Rebuild` | `keymap/keymap.go:248` | `New`'s joined errors (`:251`) |
| `keymap.ExportVSCode` | `keymap/vscode.go:337` | the encoder's or `w`'s error, wrapped (`:350`, `:353`) |
| `layout.Solve` | `layout/layout.go:344` | `ErrBadArea`, `ErrDuplicatePane`, `ErrStateVersion` wrapped with the version, and `Arrange`'s errors (`:345-360`; `layout/state.go:37-38`) |
| `layout.Context.Place`, `Context.Arrange` | `layout/layout.go:320`, `:333` | the solve's errors |
| `layout.Pane.Arrange`, `Responsive.Arrange`, `Split.Arrange` | `layout/layout.go:105`, `:188`; `layout/size.go:116` | the solve's errors |
| `palette.Frecency.WriteTo` | `palette/frecency.go:164` | the encoder's or `w`'s error |
| `termcap.Report` | `termcap/report.go:63` | with `WithReportJSON`, the encoder's error; and `w`'s error (`:72-94`) |
| `termsvc.Link` | `termsvc/termsvc.go:58` | `url.Parse`'s error, or `ErrScheme` (`:61-66`); the doc says it "refuses" without naming `ErrScheme` |

The comment over `layout`'s sentinels reads "Errors returned by Solve."
(`layout/layout.go:291`) and lists four; `Solve` also returns a fifth,
`ErrStateVersion`, declared in `layout/state.go:16`. A keyword search of
the docs ("err", "fail", "refus", "reject", "invalid", "panic") flagged 80
functions as silent: 13 of the 14 above, and 67 that are not gaps (the
standard contracts, the I/O methods, the adapters, and `command.ID.Valid`,
which "reports what makes id malformed"). It missed `termsvc.Link`, whose
"refuses" matched. Whether a doc names its errors cannot be checked
mechanically with any accuracy.

**F9. Context: every exported wait other than the caller's own I/O takes a
context first; two unexported structs keep a context.** revive's
`context-as-argument` is enabled and reports a context taken second (M4).
M2 found 16 exported functions that can block their caller:

* 3 waits, each taking `ctx` first: `command.Registry.Run` and `CallMCP` (a
  `select` in `onLoop`, `command/dispatch.go:125`), and `launch.Run`
  (`tea.Program.Run`, `launch/run.go:103`);
* 8 that do I/O through a reader, writer or `fs.FS` the caller passes, as the
  standard library's `io.Copy` and `json.Encoder.Encode` do, with no
  context: `command.LoadDir`, `LoadDirWith`, `WriteResult`,
  `keymap.LoadVSCode`, `ExportVSCode`, `termcap.Report`,
  `palette.Frecency.ReadFrom` and `WriteTo` (the last two have the fixed
  signatures of `io.ReaderFrom` and `io.WriterTo`);
* 5 test helpers: `launchtest.Terminal.Read` (`sync.Cond.Wait`, the
  `io.Reader` contract; `Close` ends it, `launch/launchtest/launchtest.go:57`),
  `termcaptest.Run` and `Terminal.Run` (each wait bounded by the
  terminal's timeout, `termcap/termcaptest/termcaptest.go:252-283`), and
  `termcaptest.Terminal.Send` and `Write` (sends on a 1024-slot channel,
  `:188`, `:285`, `:346`).

No exported struct keeps a `context.Context` (M1). Two unexported ones do:
`palette`'s `opening.ctx` and `search.ctx` (`palette/engine.go:45-71`),
rooted at `context.Background()` (`:150`) and derived from it (`:217`),
each beside its `cancel`. The context package says: "Do not store Contexts
inside a struct type; instead, pass a Context explicitly to each function
that needs it." (`$GOROOT/src/context/context.go:38-39`). The engine is
driven by `Picker.Update`, which implements `tea.Model`-style `Update(msg)`
with no context parameter (`charm.land/bubbletea/v2@v2.0.10/tea.go:60`),
and one opening's providers start and search across many updates, so no
single call holds a context to pass.

**F10. Documentation: revive enforces doc comments except on `Error` and
`String`; 4 of 15 packages have an example.** revive's `exported` rule
reports an undocumented exported function and method, and does not report
an undocumented `Error` or `String` method (M4). Three are undocumented
(M1): `command.ArgError.Error` (`command/args.go:23`),
`command.PanicError.Error` (`command/panic.go:20`) and
`command.Scope.String` (`command/command.go:235`). No other exported
function, method or type lacks a comment, and no function's or method's
comment starts with a word other than its name or an article (M1).
Exported constants and variables were not measured.

The 9 examples (M1) are in 4 packages: `launch` (`ExampleDecide`,
`ExampleFlags`, run; `ExampleRun`, compiled only), `launch/launchtest`
(`ExampleTerminal`, run), `termcap` (`ExampleReport`, run;
`ExampleProber`, compiled only) and `workspace`
(`ExampleWorkspace_agentSession`, `ExampleWorkspace_PaneAs`, run;
`ExampleWorkspace_program`, compiled only). 11 packages have none:
`command`, `fuzzy`, `glyph`, `keymap`, `layout`, `palette`,
`termcap/termcaptest`, `termsvc`, `theme`, `tuitest`, `when`.
0008-PLAN Step 9 plans `ExamplePicker` and `ExampleMatcher_Rank`
(`0008-PLAN-command-palette.md:500-501`). Each of the 11 has a call an
example can run without a terminal or a `testing.TB`: for the two test
helpers, `tuitest.Annotate`, and `tuitest.Fits` with a value implementing
the three-method `tuitest.T` (`tuitest/tuitest.go:50-55`), and
`termcaptest.NewTerminal`, `Write` and `Sequences`.

**F11. Global state: library code writes no package variable; tests swap
two in `launch`.** There are no `init` functions, and no non-test function
assigns, increments, deletes from or clears any package-level variable
outside its declaration (M1). The exported variables are the 20 sentinel
errors. Eight writes in tests (M1) swap `launch`'s two seams:
`newProgram` (`launch/run.go:14`, "Tests replace it.") and `save`
(`launch/restore.go:16`), at `launch/run_test.go:96`, `:100`, `:140`,
`:144`, `:166`, `:167`, `:286` and `:287`. No test in the repository calls
`t.Parallel()` (M6), so the seams break nothing today; they are package
state, which [0014-MADR-native-integration-api.md](0014-MADR-native-integration-api.md)
H11 removed from the exported API ("the mutable package variables become
functions or options"). H11's scope was the exported variables: "No
exported package variable can change the library's behaviour"
([0014-PLAN-hardening.md](0014-PLAN-hardening.md):23). The seams are
older than its execution: they came with `launch` in `0b7a9db`
(2026-10-07, first released in `v0.7.0`), and H11 ran in `d61c50d`
(2026-10-09). `runWith` already takes one injected dependency as
a parameter, `open opener` (`launch/run.go:52`). Nothing enforces H11:
the one assignment `internal/conformance` reads is a write to `tea.View`'s
`AltScreen` (`internal/conformance/conformance_test.go:171-189`), and none
reads an assignment to a package variable.

**F12. Two logger shapes.** `command.SlogAuditor` takes a `*slog.Logger`,
and a nil one discards (`command/audit.go:37-41`, released in `v0.12.0`).
`palette.WithLogger` takes a `slog.Handler` (`palette/options.go:81`), which
the engine wraps in `slog.New` (`palette/engine.go:118-121`). 0008-MADR
chose the `Handler` in its §4 sketch and A3 item 7
(`0008-MADR-command-palette.md:301`, `:789`), with no reason given. The
slog package's own guidance passes a `Logger`: "Pass each subsystem a
different Logger with its own group name"
(`$GOROOT/src/log/slog/doc.go:156`). `palette` is in no tag (F1).

**F13. The release this lands in allows no incompatible change.**
0008-PLAN's Verification requires `make apicheck` to report no
incompatible change against `v0.12.0`, with `scripts/apicheck.allow` empty
(`0008-PLAN-command-palette.md:531-532`). Each decision below is checked
against that in its own text.

**F14. Where a new check can live.** `internal/conformance` type-checks
every package of every module with the standard library alone:
`go/parser`, `go/types` and a source importer
(`internal/conformance/conformance_test.go:218-250`), and proves its rules
with planted sources (`TestScanFindsEachRule`, `:592`). `x/tools` is not a
dependency of the module, and adding one needs its own record (AGENTS.md,
"Dependencies").

## Decision Drivers

1. **The owner's scope:** every gap closed before `v0.13.0` is tagged
   ("bring all into scope to be addressed now").
2. **No incompatible change against `v0.12.0`** (F13), and no new module
   requirement (F14).
3. **A rule that is not enforced drifts:** H11 decided "no mutable package
   variables" and nothing checks it (F11). Each rule that a check can
   decide is decided by one in `internal/conformance`, and seen to fail.
4. **The standard library's words:** a contract a reader recognises
   ("safe for concurrent use", "The zero value…") over local phrasing (F6).
5. **The surface stays small:** no new exported name unless a gap needs
   one.
6. **A finding is not a defect until measured as one:** where the practice
   read literally and the code disagree for a recorded reason (F1, F2,
   F9), the reason is written into the rules rather than the code bent to
   the letter.

## Considered Options

* **A. Close every gap now, enforce each rule a check can decide in
  `internal/conformance`, and write the measured exceptions into AGENTS.md
  as rules.**
* **B. Close every gap now, by documentation and code alone, with no new
  check or rule.**
* **C. A, and also follow the practices to the letter where the library
  departs for a reason:** narrow the seven engine parameters to interfaces,
  return concrete types from the adapter constructors, and take the
  contexts out of `palette`'s engine.
* **D. Close the gaps after `v0.13.0`,** in a minor release of their own.

## Decision Outcome

Chosen: **A**, because it closes all seven gaps before the release the
owner named, changes nothing incompatibly (F13), and leaves each rule
checked by the same test the pre-add check and CI already run, so the
alignment measured here holds after it.

### The decisions

**D1. Sequencing.** Per the owner's option A:

**Superseded in part on 2026-12-05 by
[0031-MADR-reconcile-divergent-api-practices.md](0031-MADR-reconcile-divergent-api-practices.md).**
The parallel palette implementation was dropped at the merge; upstream's
0008-PLAN is complete and `palette` and `fuzzy` have shipped under `/v2`.
Items 1, 3 and 4 below are the parallel line's historical sequencing, not
current release instructions. Current ownership is the disposition and
continuation in 0030-PLAN: 0031-PLAN P2 owns the `Frecency` zero-value
change, 0031-PLAN P3 owns the narrow duplicate-amendment check, 0027 owns
overlapping documentation, and the remaining work requires its own approval.

1. **In 0008-PLAN, as a deviation before Step 9** (its D10, with
   0008-MADR amendment A10 for D7), the items in `palette` and `fuzzy`:
   D2's `ExamplePicker` and `ExampleMatcher_Rank`, moved from Step 9; D3
   and D4 for `Frecency` and `Picker`; D5 for `NewIndex`, `Index.Update`
   and `Frecency.WriteTo`; D7; and D10's comments in `palette/engine.go`.
2. **In 0030-PLAN,** everything else.
3. **Both before 0008-PLAN Step 9,** whose release notes and
   `docs/guides/migrating.md` section then list both, and whose
   `make apicheck` against `v0.12.0` stays at 0 with an empty allow file.
4. **Order:** 0008's deviation step first, since D2's conformance check
   fails until `palette` and `fuzzy` have their examples; then 0030-PLAN.

**D2. A runnable example in every public package.** Each of the 11
packages F10 names gains at least one `Example`, run with an `// Output:`
comment wherever its call needs no terminal and no `testing.TB`, and
compiled only otherwise, as `launch.ExampleRun` is now:

| Package | The example's call |
| :--- | :--- |
| `command` | `NewRegistry`, `Register` of a command built with `New`, `Registry.Run` |
| `fuzzy` | `Matcher.Rank` (`ExampleMatcher_Rank`, from 0008-PLAN Step 9) |
| `glyph` | `For(true)` and `For(false)`: a glyph from the Unicode and the ASCII set |
| `keymap` | `New` from defaults, `NewDispatcher`, `Dispatcher.Update` with a key |
| `layout` | `Solve` of `SidebarRight` in an area |
| `palette` | `NewPicker` over a workspace (`ExamplePicker`, from 0008-PLAN Step 9) |
| `termcap/termcaptest` | `NewTerminal(XTerm())`, `Write` of a query, `Sequences` |
| `termsvc` | `Link` |
| `theme` | `New` under `colorprofile.Ascii`, and a style's rendering |
| `tuitest` | `Annotate`; `Fits` with a `T` that prints |
| `when` | `Parse`, `Expr.Eval` against a `when.Map` |

`internal/conformance` gains `TestEveryPackageHasAnExample`: each public
package (not under an `internal` directory) has at least one `Example`
function in a `_test.go` file of its directory, read with `go/doc`'s
example extraction. No API change.

**D3. Every stateful type states its zero value.** The 14 types of F5,
those a package-level function returns by pointer, each carry one sentence
containing "zero value" in their doc:

**Implementation status, 2026-12-05.** The surviving Step 3 contracts and
tests remain, including `LoadError.Error`, `termsvc.Notifier` and
`workspace.Model`. The `palette.Frecency` behavior and type documentation
below are not implemented in the merged tree. 0031-PLAN P2 owns that work,
including constructor-equivalent defaults, all public operations, failed-read
semantics and concurrent use; it is not complete merely because the parallel
Step 2 execution record says so. The old `palette/frecency.go` references are
historical; the current implementation is `palette/recents.go`.

1. **Ready to use, and so stated:**
   * `palette.Frecency` is made so: its methods read a half-life of 0 as
     `DefaultHalfLife` and a maximum below 1 as `DefaultMaxEntries`, as
     its options already do (F5), and create its map on first write. Its
     doc: "The zero value is an empty Frecency with the default half-life
     and maximum, ready to use." A test runs `Record`, `Score`,
     `WriteTo` and `ReadFrom` on a zero `Frecency` and on `NewFrecency()`
     and requires the same results. `palette` is unreleased (F1).
   * `termsvc.Notifier`: "The zero value is ready to use, and is
     `NewNotifier()`." It is so already (F5); a test pins it.
   * `workspace.Model`: "The zero value hosts the zero M, as `Wrap` of it
     does." It is so already (F5); a test pins it.
2. **Not usable, and so stated** ("Its zero value is not usable; call
   X.", the words `workspace.Workspace` uses): `command.Registry`,
   `fuzzy.Index`, `fuzzy.Matcher`, `keymap.Keymap`, `keymap.Dispatcher`,
   `launchtest.Pipe`, `launchtest.Terminal`, `palette.Picker`,
   `termcap.Prober`, `termcaptest.Terminal`. Five of these do not panic
   today, but their zero values are not what their constructors build
   (F5), and `Prober`'s visibly misbehaves; the contract says what a
   program may rely on.
3. **`layout.Context`:** "Solve makes a Context; its zero value is not
   usable."
4. **`keymap.LoadError.Error`** returns its location alone when `Err` is
   nil, instead of panicking (`keymap/vscode.go:46`). A test calls it on
   `&LoadError{}`.

`internal/conformance` gains `TestStatefulTypesStateTheirContracts`: each
exported struct type that an exported package-level function of its
package returns as `*T` has the words "zero value" and "safe for
concurrent use" (D4) in its type's doc comment. No API change; the
behaviour changes (`Frecency`, `LoadError.Error`) only remove panics.

**D4. Every stateful type states its concurrency, in the standard
library's words.** Each of the 14 types says "safe for concurrent use" or
"not safe for concurrent use", from what its code does (F6):

| Type | Statement |
| :--- | :--- |
| `command.Registry` | "A Registry is safe for concurrent use." (replacing "safe for use from any goroutine") |
| `launchtest.Terminal` | "A Terminal is safe for concurrent use." (replacing "safe for use from several goroutines") |
| `palette.Picker` | "A Picker is not safe for concurrent use: its methods are called from the program's Update." (replacing "never concurrently") |
| `launchtest.Pipe` | "A Pipe is safe for concurrent use." |
| `termcaptest.Terminal` | "A Terminal is safe for concurrent use, except SetRunTimeout, which is called before Run." |
| `termcap.Prober` | "A Prober is not safe for concurrent use; the program's Update calls it." |
| `termsvc.Notifier` | "A Notifier is not safe for concurrent use; the program's Update calls it. The commands it returns may run on any goroutine." |
| `workspace.Model` | "A Model is not safe for concurrent use; the workspace calls it from the program's Update." |
| the other six | unchanged; they say it already (F6) |

Checked by D3's test. No API change.

**D5. Every function names what it returns on failure, and every panic is
documented.**

1. The 14 functions of F8 gain a sentence naming their sentinel and typed
   errors and the errors they pass through, from the code the table cites.
   `layout`'s sentinel comment names `ErrStateVersion` as Solve's fifth.
2. `fuzzy.NewIndex` and `Index.Update` say they panic beyond
   `math.MaxInt32` candidates. It stays a panic: the bound is an
   allocation limit of the same kind as `make`'s, and an `error` from
   `NewIndex` would make every caller handle a case that needs over
   2^31 strings in memory.
3. AGENTS.md, API convention 6 gains: "A function's doc names the
   sentinels and typed errors it returns, and the errors it passes through
   from a reader, writer, handler or context."

This rule has no conformance check, because a keyword search cannot tell
a doc that names its errors from one that mentions the word (F8); the
record that adds an error-returning function shows its doc. No API change.

**D6. Every exported identifier has a doc comment, `Error` and `String`
included.** The three methods of F10 gain one. `internal/conformance`
gains `TestEveryExportedNameIsDocumented`: every exported type, function,
and method of an exported type in a public package has a doc comment,
which closes revive's `Error`/`String` exemption (M4). No API change.

**D7. One logger shape: a `*slog.Logger`, nil to discard.**

**Superseded on 2026-12-05 by 0031-MADR Q2-A and 0008-MADR A7.** The released
`v2.1.0` and current API is `palette.WithLogger(slog.Handler)`, not the
replacement decided by the parallel text below. The existing signature stays
unchanged in v2, no distinct logger option is added without measured need,
and `command.SlogAuditor` remains unchanged. A caller with a `*slog.Logger`
can pass `logger.Handler()`, including attributes and group context already
bound into that handler; logger wrapper behavior outside the handler is not
promised. The following paragraph is preserved as the parallel decision, not
current authority:

`palette.WithLogger` takes a `*slog.Logger`, as `command.SlogAuditor`
does; a nil one logs nothing, as now. The engine keeps the logger it is
given rather than building one. This is 0008-MADR A10, amending its §4
sketch and A3 item 7. `palette` is unreleased, so `make apicheck` against
`v0.12.0` is unaffected (F1, F13). `command.SlogAuditor` is unchanged.

**D8. No package state, enforced; `launch`'s seams become options.**

1. `newProgram` and `save` move into `launch`'s unexported `options`
   struct, defaulting to `tea.NewProgram` and `saveState`. `run_test.go`
   sets them with an unexported option, as `runWith` already takes
   `open` (F11). The package variables are deleted. No API change: both
   are unexported, and so is the option.
2. `internal/conformance` gains `TestNoPackageVariableIsAssigned`: no
   function, in a package's non-test files or its in-package test files,
   assigns, increments, decrements, deletes from or clears a package-level
   variable outside its declaration. External test packages are covered
   too, for the exported variables they can reach. `tuitest`'s `update`
   flag is declared, never assigned, and passes.
3. AGENTS.md, API convention 9 gains: "No package-level variable is
   assigned outside its declaration, in tests too. A dependency a test
   replaces is an unexported option or parameter."

**D9. Engine parameters stay concrete; constructors return an interface
only for a reason the rules name.** No signature changes. AGENTS.md's API
conventions gain:

1. "A parameter that is one of this library's own engines —
   `*command.Registry`, `*workspace.Workspace`, `*keymap.Keymap` — is that
   concrete type: each is an engine, not a contract a caller fulfils, and
   an interface in its place would be a new exported name, and an
   incompatible change once released (M5). What a caller implements is an
   interface (convention 7)."
2. "A function returns an interface only when the interface is what the
   caller uses and the implementation is unexported, is the package's
   `…Func` adapter, or varies with the arguments; when an interface's own
   signature requires it; or for an option (convention 4) or a
   `tea.Msg`. Otherwise it returns the concrete type."

These describe all 9 parameters of F1 and all 114 returns of F2. No API
change.

**D10. A context in a struct only for an operation spanning many
updates.** `palette`'s `opening` and `search` keep their contexts. Their
comments say why: Bubble Tea's `Update` takes no context, an opening's
providers start and search across many updates, and the struct keeps the
`cancel` beside the context. AGENTS.md's API conventions gain: "A
`context.Context` is a function's first parameter, and is never kept in a
struct, except one that scopes an operation spanning many `Update` calls,
created and cancelled by the package itself, with its `cancel` beside it."
No API change.

**D11. AGENTS.md records the rules and the checks.** The "API
conventions" section gains D3's and D4's contract on stateful types, D2's
example rule, D7's logger rule, and D9's and D10's rules, and amends
conventions 6 (D5) and 9 (D8). "Pre-add checks" lists what
`internal/conformance` now also fails on: a public package with no
example; a stateful type without its zero-value or concurrency statement;
an undocumented exported name; an assigned package variable. No name is
added to `docs/glossary.md`: no exported type is added.

**D12. Each new check is seen to fail.** `TestScanFindsEachRule`'s pattern
extends to each new test: a planted source that breaks the rule is
reported, with the expected message, and one that keeps it is not. Each
code change carries a test that fails without it (the PLAN names the
mutation).

### Consequences

* Good: every public package shows its main call as a running example in
  its godoc, and `go test` keeps each output true.
* Good: a reader learns from one sentence, in the standard library's
  words, whether a zero value works and whether a value may be shared
  across goroutines. Of the 9 types that panic or block on a zero value
  (F5), 2 stop doing so (`Frecency`, `LoadError.Error`), 6 come to say
  so, and `workspace.Workspace` says so already.
* Good: four rules that held only by habit, or not at all (examples,
  stated contracts, doc comments on `Error`/`String`, no package state),
  fail the pre-add check and CI when broken.
* Good: ~~one logger shape across the library, the one slog recommends.~~
  Superseded by 0031-MADR Q2-A: the released handler and logger forms are
  retained for compatibility, with their actual contracts recorded.
* Bad: before `v0.13.0`, which delays the tag: 45 doc-comment edits (14
  zero-value sentences, 8 concurrency sentences, 15 on errors, 2 on
  panics, 3 method comments, 2 on contexts in structs, 1 on the logger),
  examples in 11 packages, 4 conformance tests, 1 signature change in an
  unreleased package (D7), 1 refactor of unexported code (D8) and 2
  behaviour fixes (D3).
* Bad: D5's error rule is enforced by review alone (F8).
* Neutral: D9 and D10 keep three departures from the practices read
  literally, now written as rules with their reasons.
* Neutral: a program that relied on a zero `Frecency` panicking, or on
  `LoadError{}.Error()` panicking, sees neither.

### Confirmation

On the development host and the Windows test host, with the work in the
tree:

```text
go test ./internal/conformance/ -run 'TestEveryPackageHasAnExample|TestStatefulTypesStateTheirContracts|TestEveryExportedNameIsDocumented|TestNoPackageVariableIsAssigned|TestScanFindsEachRule' -count=1
  → ok; each new test's planted violation reported in TestScanFindsEachRule's cases
go test ./... -run '^Example' -count=1
  → ok; every package with an Example passes, 11 more packages than at 221ba62
go doc ./<pkg> <Type>   for each of the 14 types of D3
  → a sentence with "zero value" and one with "safe for concurrent use"
make apicheck
  → "against v0.12.0, 0 incompatible change(s)"; scripts/apicheck.allow empty
make pre-add-check; make lint; make release-check
  → clean
python3 -m tools.verify mutate <the PLAN's mutation file>
  → every mutation killed: each new test fails when its rule is broken
```

## Pros and Cons of the Options

### A. Close, enforce, and record the exceptions (chosen)

* Good: closes all seven gaps before `v0.13.0` (driver 1), with no
  incompatible change (driver 2).
* Good: each rule a check can decide is checked (driver 3), in the test
  that already enforces the TUI conventions, with the standard library
  alone (F14).
* Good: the departures F1, F2 and F9 measured are rules with reasons, so a
  later record does not rediscover them as gaps.
* Bad: the most work of the four, and four more conformance tests to keep.

### B. Close the gaps by documentation and code alone

* Good: the least work: no test code beyond what each fix needs.
* Bad: nothing keeps an example in a new package, a stated contract on a
  new type, or a seam out of a test. H11 shows the cost of a rule with no
  check: it was carried out once, for the exported variables, and nothing
  would stop a new one (F11).

### C. Follow the practices to the letter

* Good: no departure to explain.
* Bad: narrowing `keymap.FromRegistry`, `launch.WithRegistry`,
  `workspace.WithBindings` or `SetBindings` is an incompatible change
  (M5), which 0008-PLAN's release forbids (F13).
* Bad: narrowing `palette.NewPicker` needs a 7-method interface and
  `palette.Panes` a 5-method one (F1), each larger than any interface the
  library has (F3), and both new exported names, against drivers 5 and 6;
  `palette.FromRegistry` would differ from `keymap.FromRegistry`, which
  must stay.
* Bad: returning concrete types from `layout`'s presets is impossible
  without a sum type, since their result varies (F2). From the seven
  adapters whose implementation is unexported, it means exporting seven
  types whose only use is the interface; the three `…Func` adapters would
  return the `…Func` type, whose one method is the interface's, so a
  caller gains nothing.
* Bad: taking the contexts out of `palette`'s engine leaves nowhere to
  hold an opening's cancellation across updates (F9).

### D. Defer to after `v0.13.0`

* Good: `v0.13.0` ships sooner.
* Bad: D7 becomes an incompatible change once `palette` is tagged (F1),
  so the two logger shapes stay for good or cost a deprecation cycle
  (AGENTS.md, API convention 1).
* Bad: contrary to the owner's instruction.

### Alternatives inside A, not chosen

* **Make the zero `command.Registry` usable,** with its built-ins
  registered on first use behind a `sync.Once`: every one of its 22
  methods, the lock-free reads included, would first check for a nil
  snapshot, for a value no program needs, since `NewRegistry` takes the
  options a registry is built with.
* **Make the zero `termcap.Prober` usable,** reading a timeout of 0 as
  `DefaultTimeout` and a `goos` of "" as `runtime.GOOS`: `WithTimeout(0)`
  sets 0 deliberately today (F5), so this changes a released option's
  meaning.
* **Keep `palette.WithLogger(slog.Handler)` and add a `Handler` form to
  `command`:** two forms in `command` for one idea, and against slog's
  guidance (F12).
* **Return an `error` from `fuzzy.NewIndex`:** see D5 item 2.
* **A conformance check for error docs:** see F8 and D5.

## More Information

### Evidence index

| Claim | Source |
| :--- | :--- |
| HEAD and tag state | `git log -1` → `221ba62`; `git tag` → `v0.12.0` newest; `git ls-tree v0.12.0 palette`, `… fuzzy` → empty |
| API counts, interfaces, returns, parameters, panics, docs, package variables | M1 at `221ba62` |
| Each instrument seen to fail | M1–M5 rows, "Seen to fail on" |
| Narrowing a released parameter is incompatible | M5 |
| Methods each concrete parameter's function uses | M1, "selection"; spot-checked against `palette/providers.go` (`r.reg.Available`, `r.reg.Dispatch`) |
| Zero-value behaviour of 123 types; 14 stateful types; constructor comparison | M3 |
| `Notifier`'s `timeout` read once, behind a backend | `termsvc/notify.go:195`, `:213`, `:281-291` |
| `Prober`'s zero timeout and goos | `termcap/prober.go:60`, `:204`, `:219`, `:334` |
| `Frecency`'s options read ≤0 as defaults | `palette/frecency.go:66-75`, `:85-90` |
| `LoadError.Error` has no nil check | `keymap/vscode.go:30-47` |
| Concurrency phrasing in the standard library | M6: `grep -o` over `$GOROOT/src` of Go 1.27.2: 55, 7, 0 |
| Locks in `Pipe` and `termcaptest.Terminal` | `launch/launchtest/launchtest.go:109-135`; `termcap/termcaptest/termcaptest.go:173-203`, `:289-328` |
| Lint rules fire, and revive exempts `Error`/`String` | M4 |
| 138 error-returning functions, 14 that do not name their errors | M1, "error-func"; each of the 37 read |
| `Solve`'s fifth error | `layout/layout.go:291-296`, `:344-350`; `layout/state.go:14-16`, `:37-38` |
| Blocking functions and their contexts | M2 |
| Context in `palette`'s structs, and why | `palette/engine.go:43-71`, `:150`, `:217`; `charm.land/bubbletea/v2@v2.0.10/tea.go:60`; `$GOROOT/src/context/context.go:38-39` |
| Examples and their outputs | `launch/example_test.go`, `launch/launchtest/example_test.go`, `termcap/example_test.go`, `workspace/agent_test.go`, `workspace/example_paneas_test.go`, `workspace/example_program_test.go` |
| `tuitest.T` has three methods | `tuitest/tuitest.go:50-55` |
| `launch`'s seams and the tests that swap them | `launch/run.go:13-14`, `:52`; `launch/restore.go:14-16`; M1 test-file writes |
| No `t.Parallel()` in the repository | M6: `grep -rn 't\.Parallel()'` → 0 |
| H11, its scope, and when it ran against when the seams came | [0014-MADR-native-integration-api.md](0014-MADR-native-integration-api.md):234; [0014-PLAN-hardening.md](0014-PLAN-hardening.md):23 and Step 8; `git log -S'var newProgram' -- launch/` → `0b7a9db` (2026-10-07), `git tag --contains 0b7a9db` → `v0.7.0` first; `git log -S'func FocusedPaneKey' -- workspace` → `d61c50d` (2026-10-09) |
| The two logger shapes and 0008's choice | `command/audit.go:37-41`; `palette/options.go:81`; `palette/engine.go:118-121`, `:493-499`; [0008-MADR-command-palette.md](0008-MADR-command-palette.md):301, :789 |
| slog's guidance | `$GOROOT/src/log/slog/doc.go:156-157` |
| 0008's release constraint | [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md):531-532 |
| 0008's planned examples | [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md):500-501 |
| `internal/conformance` is standard library only | `internal/conformance/conformance_test.go:218-250`, `:592` |

### Related records

* [0001-MADR-scaffold-charm-tui-library.md](0001-MADR-scaffold-charm-tui-library.md)
  §6: the TUI conventions `internal/conformance` enforces, which this
  record's checks join.
* [0014-MADR-native-integration-api.md](0014-MADR-native-integration-api.md)
  W0 (the API conventions this record extends) and H11 (no mutable package
  variables, which D8 enforces).
* [0008-MADR-command-palette.md](0008-MADR-command-palette.md) and
  [0008-PLAN-command-palette.md](0008-PLAN-command-palette.md): the
  release this lands before, amended by D1 (A10, D10).
* [0018-MADR-python-verification-tools.md](0018-MADR-python-verification-tools.md):
  the tools that verify each PLAN step, which run D12's mutations.

### Open questions for the plan

None is a decision. The PLAN determines, by reading the code, the exact
error list each of D5's 14 docs names, and writes each example's expected
output by running it.

### Amendment 2026-12-05: renumbered from 0019

This record was written as 0019 and became 0030 when the branch carrying it
was merged with upstream, which had already taken 0019 for
[0019-MADR-skip-full-ci-for-docs-only-pushes.md](0019-MADR-skip-full-ci-for-docs-only-pushes.md).
Nothing in the decision changed; only the number, the filenames and every
reference to them.

**Reconciliation, 2026-12-05.** The preceding statement describes the
renumbering edit, not compatibility between the parallel premises and the
merged tree. The merge changed the facts relevant to D1, D3 and D7, so those
sections now carry explicit current-baseline annotations. The measurements
and executed Steps 1–4 retain their original provenance; old release order,
file paths, patches and logger replacement are historical rather than current
instructions. The current disposition and continuation live in
[0030-PLAN-go-library-api-practices.md](0030-PLAN-go-library-api-practices.md).
