# go-tui-lib documentation

## Records

Decisions, their implementation plans, and reports, in one numbered sequence.
go-core-lib was renamed go-selfupdate-lib at `v1.5.0`. Records name it as
it was when they were written
([0001-MADR, A3](decisions/0001-MADR-scaffold-charm-tui-library.md#a3-2026-10-03-go-core-lib-is-now-go-selfupdate-lib)).

| No. | Kind | Title | Status |
| :--- | :--- | :--- | :--- |
| 0001 | MADR | [Scaffold go-tui-lib as a Go 1.27.1 Charm v2 library to the go-core-lib standard, with honest gates until the first package lands](decisions/0001-MADR-scaffold-charm-tui-library.md) | accepted; A1–A3 recorded |
| 0001 | PLAN | [Implement the go-tui-lib Go 1.27.1 Charm v2 library scaffold](decisions/0001-PLAN-scaffold-charm-tui-library.md) | complete |
| 0001 | REPORT | [TUI working example, fleet consumers and the planned packages](reports/0001-REPORT-tui-working-example-and-consumers.md) | — |
| 0002 | MADR | [Build multi-pane terminal workspaces from a pure layout solver and a Bubble Tea pane host, with pi-go's agent session as the first consumer](decisions/0002-MADR-multi-pane-workspace-layouts.md) | accepted; A1, A2 accepted |
| 0002 | PLAN | [Implement multi-pane workspaces (`v0.1.0`)](decisions/0002-PLAN-multi-pane-workspace-layouts.md) | complete |
| 0002 | PLAN | [Harden multi-pane workspaces (`v0.1.1`)](decisions/0002-PLAN-harden-workspace-v0-1-1.md) | complete |
| 0003 | REPORT | [Agent TUI ecosystem research, an audit of `v0.1.0`, and a source pass over four agent TUIs](reports/0003-REPORT-agent-tui-ecosystem-research.md) | — |
| 0004 | MADR | [Draw the workspace on an ultraviolet cell buffer, follow the terminal's width method and theme, and adopt Go 1.27 idioms in the public API](decisions/0004-MADR-integrate-charm-v2-and-go-1-27.md) | accepted; A1, A2 accepted; A3 recorded |
| 0004 | PLAN | [Implement direct cell drawing, terminal-following width and theme, and Go 1.27 accessors (`v0.2.0`)](decisions/0004-PLAN-integrate-charm-v2-and-go-1-27.md) | complete |
| 0005 | MADR | [Detect terminal capabilities with one sentinel-terminated probe that observes Bubble Tea's own queries, and offer notifications, clipboard, links and prompt marks as commands built from the result](decisions/0005-MADR-terminal-capabilities-and-services.md) | accepted; A1–A5 accepted |
| 0005 | PLAN | [Implement terminal capabilities and services (`termcap`, `termsvc`)](decisions/0005-PLAN-terminal-capabilities-and-services.md) | complete |
| 0006 | MADR | [Make one command registry the source of every action, for keys, palette, slash commands, the shell and agents, on open standards](decisions/0006-MADR-command-registry.md) | accepted; A1–A13 accepted; §10, A1's front ends and A10–A12 superseded by 0012 |
| 0006 | PLAN | [Implement the command registry (`when`, `command`, `command/cli`, and the Cobra and Kong front ends)](decisions/0006-PLAN-command-registry.md) | complete |
| 0007 | MADR | [Bind keys to command IDs through a context-aware keymap engine, with chords, a leader key and VS Code-format user keymaps](decisions/0007-MADR-keymap-engine.md) | accepted; A1, A2 accepted; A3 recorded; A4–A12 accepted; Q8 answered (A4) |
| 0007 | PLAN | [Implement the keymap engine](decisions/0007-PLAN-keymap-engine.md) | complete |
| 0008 | MADR | [Find and run anything from one command palette, built on an in-repository fuzzy matcher and asynchronous, scoped providers](decisions/0008-MADR-command-palette.md) | accepted; A1–A7 accepted; Parallel A4–A10 historical; built: `fuzzy` in `v1.13.0`, `palette` in `v2.1.0` |
| 0008 | PLAN | [Implement the command palette and the fuzzy matcher](decisions/0008-PLAN-command-palette.md) | complete |
| 0009 | MADR | [Stream agent output through a stable-prefix Markdown engine, a frame scheduler, an input filter and a safe-text sanitizer](decisions/0009-MADR-streaming-content-engine.md) | accepted; A1–A3 accepted; A4 recorded; A5 accepted (by 0023-MADR D7); A6 accepted, Q9 to Q12 answered; A7 accepted, Q13 answered; A8 accepted, Q14 answered |
| 0009 | PLAN | [Implement the streaming content engine](decisions/0009-PLAN-streaming-content-engine.md) | in-progress (`v2.10.0` tagged; Step 7, `stream/glamourmd`, next) |
| 0010 | MADR | [Ship the Cobra, Kong and glamour adapters as nested Go modules, released apart from the root and developed through a committed go.work, with every gate run per module and without the workspace](decisions/0010-MADR-nested-adapter-modules.md) | accepted; A1–A3 accepted; the command adapters superseded by 0012 |
| 0010 | PLAN | [Implement the multi-module repository: go.work, per-module gates, and the release procedure](decisions/0010-PLAN-nested-adapter-modules.md) | complete |
| 0010 | REPORT | [Nested modules, a committed go.work, and the adapters' upstream sources](reports/0010-REPORT-nested-modules-and-adapter-sources.md) | — |
| 0011 | MADR | [Bring the living documents and the unexecuted records up to date after `v0.5.0`, correcting records only by amendment and front matter](decisions/0011-MADR-docs-accuracy-after-v0-5-0.md) | accepted |
| 0011 | PLAN | [Implement the documentation pass after `v0.5.0`](decisions/0011-PLAN-docs-accuracy-after-v0-5-0.md) | complete |
| 0012 | MADR | [Make go-tui-lib a TUI layer a program stacks on its own Go CLI, and retire the library's CLI front ends](decisions/0012-MADR-bring-your-own-cli.md) | accepted |
| 0012 | PLAN | [Retire the CLI front ends: retract the adapters, remove `command/cli` and A12's check, release `v0.6.0`](decisions/0012-PLAN-bring-your-own-cli.md) | complete |
| 0013 | MADR | [Add a `launch` package that decides between a TUI and plain output, and runs the TUI on the program's own streams](decisions/0013-MADR-cli-integration-helpers.md) | accepted; A1 accepted, with A1.7–A1.10 from execution |
| 0013 | PLAN | [Implement the `launch` package with native types for every CLI framework, and release `v0.7.0`](decisions/0013-PLAN-cli-integration-helpers.md) | complete; Step 11 released as `v0.7.1` |
| 0014 | MADR | [Make go-tui-lib's API natively integrable from any Go CLI: native types and component forms, hardening, and canonicalization during `v0`](decisions/0014-MADR-native-integration-api.md) | accepted; A1 recorded; W0–W4 built (W1 by 0013-PLAN-cli-integration-helpers) |
| 0014 | PLAN | [W0: the API diff gate, conformance bans, the collision check, the glossary, the framework-example harness and the conventions](decisions/0014-PLAN-api-policy-gates.md) | complete |
| 0014 | PLAN | [W2: native forms in `command`, `workspace`, `termcap`, `termsvc`, `theme` and `tuitest`](decisions/0014-PLAN-component-native-forms.md) | complete |
| 0014 | PLAN | [W3: bounded input, one sanitizer, overflow-safe layout, no mutable package variables, wider fuzzing; release `v0.8.0`](decisions/0014-PLAN-hardening.md) | complete |
| 0014 | PLAN | [W4: renames with deprecation aliases, opaque options, one enum helper, JSON v2, structured errors; release `v0.9.0` and `v0.10.0`](decisions/0014-PLAN-canonicalization.md) | complete |
| 0014 | REPORT | [An API assessment of `v0.6.0`, and how Go CLIs and agent tools integrate a TUI](reports/0014-REPORT-api-assessment-and-integration-research.md) | — |
| 0015 | MADR | [Make the pre-add check fail when gofmt itself fails, and skip a tracked file the work tree no longer has](decisions/0015-MADR-precheck-gofmt-errors.md) | accepted |
| 0015 | PLAN | [Implement: the pre-add check fails when gofmt fails, and skips a tracked file the work tree no longer has](decisions/0015-PLAN-precheck-gofmt-errors.md) | complete |
| 0016 | MADR | [Move the toolchain floor to Go 1.27.2, the release that fixes GO-2026-6604](decisions/0016-MADR-go-1-27-2-for-go-2026-6604.md) | accepted; A1 recorded |
| 0016 | PLAN | [Implement: the toolchain floor moves to Go 1.27.2](decisions/0016-PLAN-go-1-27-2-for-go-2026-6604.md) | complete |
| 0017 | MADR | [Write the repository's scripts in Python, standard library only, and port the ten shell scripts](decisions/0017-MADR-python-repository-scripts.md) | accepted; built |
| 0017 | PLAN | [Implement Python repository scripts: port the ten shell scripts, `go-fuzz` first with the case-6 fix](decisions/0017-PLAN-python-repository-scripts.md) | complete |
| 0018 | MADR | [Keep the agent's verification tooling in the repository, as one modular Python package under `tools/`](decisions/0018-MADR-python-verification-tools.md) | accepted; A1, A2 accepted; A1 built; A3 to A6 accepted |
| 0018 | PLAN | [Implement the Python verification tools](decisions/0018-PLAN-python-verification-tools.md) | complete (Step 11, A6) |
| 0019 | MADR | [Skip the full CI for a push or pull request that changes only the documents, and check them with a one-job docs workflow instead](decisions/0019-MADR-skip-full-ci-for-docs-only-pushes.md) | accepted |
| 0019 | PLAN | [Implement: a docs-only push or pull request runs a docs job instead of the full CI](decisions/0019-PLAN-skip-full-ci-for-docs-only-pushes.md) | complete |
| 0020 | MADR | [Give a line-mode CLI Charm-free cores of `termcap`, `termsvc`, `command` and `keymap`, with their Bubble Tea forms in sub-packages, status and meter glyphs in `glyph`, and `safetext` as the one sanitizer](decisions/0020-MADR-charm-free-cores-glyphs-and-safetext.md) | accepted; Q1–Q8 answered; A1.1 answered (c); A1.2–A1.3 recorded; A2 accepted; A3 accepted; A4 accepted; A4.1 answered (`v2.0.0` at `/v2`); A4.2 accepted; A5 accepted |
| 0020 | PLAN | [Implement Charm-free cores of `termcap`, `termsvc`, `command` and `keymap`, the `termkey` decoder, the status and meter glyphs, and `safetext`](decisions/0020-PLAN-charm-free-cores-glyphs-and-safetext.md) | complete (`v1.13.0` and `v2.0.0` tagged; Step 14, A5) |
| 0021 | MADR | [Hold `termkey` to the standard library and `internal/enum` with a closure test and a strict depguard rule](decisions/0021-MADR-termkey-closure-gate.md) | accepted; A1 accepted |
| 0021 | PLAN | [Implement: hold `termkey` to the standard library and `internal/enum`](decisions/0021-PLAN-termkey-closure-gate.md) | complete |
| 0022 | MADR | [Align docs-only CI and disclosure gates](decisions/0022-MADR-align-docs-ci-and-disclosure-gates.md) | accepted; A1 proposed |
| 0022 | PLAN | [Implement aligned docs-only CI and disclosure gates](decisions/0022-PLAN-align-docs-ci-and-disclosure-gates.md) | in-progress (Phase 4, A1, proposed) |
| 0023 | MADR | [Give a line-mode CLI an inline question, a picker, a composer and a streamed transcript, as I/O-free Charm-free cores on one live region](decisions/0023-MADR-line-mode-components.md) | accepted; A1 to A15 accepted |
| 0023 | PLAN | [Implement the line-mode question, picker, composer and transcript](decisions/0023-PLAN-line-mode-components.md) | complete (`v2.11.0`) |
| 0024 | MADR | [Let a program with its own CLI refuse, replace or opt into every behaviour the library imposes, with the floors stated and an inventory the tests hold](decisions/0024-MADR-opt-in-and-opt-out-coverage.md) | accepted; A1 to A4 accepted |
| 0024 | PLAN | [Implement API rule 12, its floors, the message catalogue and the defaults inventory, and close the command-and-control gaps](decisions/0024-PLAN-command-and-control-opt-outs.md) | complete (`v2.2.0`) |
| 0024 | PLAN | [Close the terminal, text and convention gaps, and adopt the message catalogue](decisions/0024-PLAN-terminal-text-and-convention-opt-outs.md) | complete (`v2.7.0` and `v2.8.0`) |
| 0025 | MADR | [Draw a Doc's frame without copying its prefix, stream a Printer's chunks without copying the line again, and keep no sanitizer in a finished reply](decisions/0025-MADR-charm-free-stream-allocations.md) | accepted |
| 0025 | PLAN | [Implement a Doc's frame without the prefix copied, a Printer's chunks without the line copied again, and no sanitizer kept by a finished reply](decisions/0025-PLAN-charm-free-stream-allocations.md) | complete (`v2.12.0`) |
| 0026 | MADR | [Give agent programs a tool card, an activity row, a diff view, a status row, a plan checklist and a thought display, as Charm-free cores shaped like ACP, with a feed pane and a status pane for the full screen](decisions/0026-MADR-agent-widgets.md) | accepted; Q1 to Q5 ruled |
| 0026 | PLAN | [Implement the agent widgets: the diff view, tool card, activity row, note and feed in v2.13.0, and the status row, spinner, plan checklist and thought in v2.14.0](decisions/0026-PLAN-agent-widgets.md) | proposed (build after go-llmprovider-sdk `v1.31.0` and gobble-cli `v0.7.0`) |
| 0027 | MADR | [Keep go-tui-lib's documents accurate, comprehensive and current: fix the gaps found at `v2.12.0`, give every exported name a doc comment and every feature a description, start a `CHANGELOG.md`, and hold the line with a docs step in every brief rather than a new check](decisions/0027-MADR-keep-docs-accurate-and-current.md) | accepted; R1 to R4 ruled; Q1 to Q5 and Q7 ruled; Q6 applied |
| 0027 | PLAN | [Implement accurate, comprehensive and current documents: verify the survey, fix what is wrong, describe what is missing, comment every exported name, start `CHANGELOG.md`, and bring the index current](decisions/0027-PLAN-keep-docs-accurate-and-current.md) | in-progress (one phase at a time; Phase A done, QA1 to QA3 answered, awaiting the owner's word for the next) |
| 0028 | MADR | [Raise the floor to `go 1.27.4`, with no `toolchain` line, because this module's code needs Go 1.27](decisions/0028-MADR-raise-floor-and-toolchain-to-go-1-27-4.md) | accepted |
| 0028 | PLAN | [Implement the floor and toolchain at `go 1.27.4`](decisions/0028-PLAN-raise-floor-and-toolchain-to-go-1-27-4.md) | complete (`v2.12.1` tagged) |
| 0029 | MADR | [Move golangci-lint to v2.15.0, and fix the two errcheck findings in `termcaptest.Run`](decisions/0029-MADR-move-golangci-lint-to-v2-15-0.md) | accepted |
| 0029 | PLAN | [Implement the golangci-lint v2.15.0 move](decisions/0029-PLAN-move-golangci-lint-to-v2-15-0.md) | in-progress |
| 0030 | MADR | [Hold the exported API to the Go library practices: a runnable example in every package, a stated zero value and concurrency contract on every stateful type, named errors, one logger shape, and no package state, enforced by `internal/conformance`](decisions/0030-MADR-go-library-api-practices.md) | accepted; D1/D3/D7 reconciled by 0031 |
| 0030 | PLAN | [Implement the Go library practices: a runnable example in every package, stated contracts, named errors, one logger shape, no package state, and the checks that keep them](decisions/0030-PLAN-go-library-api-practices.md) | in-progress |
| 0031 | MADR | [Reconcile the parallel API-practices work with the released v2 library](decisions/0031-MADR-reconcile-divergent-api-practices.md) | accepted |
| 0031 | PLAN | [Implement the reconciliation of the parallel API-practices work with v2](decisions/0031-PLAN-reconcile-divergent-api-practices.md) | in-progress |
| 0032 | MADR | [Give a line-mode CLI interactive prompt cards: a list card and a grid card with a highlight cursor, inline text fields and a typed fallback, in a new Charm-free `card` package beside `ask`](decisions/0032-MADR-interactive-prompt-cards-for-line-mode-clis.md) | accepted 2026-12-08; A1 and A2 accepted; Q1, Q2 ruled |
| 0032 | PLAN | [Implement interactive prompt cards for line-mode CLIs: the `card` package, its glyphs, its typed form and its release](decisions/0032-PLAN-interactive-prompt-cards-for-line-mode-clis.md) | in-progress (approved 2026-12-08; P0 done) |
| 0033 | MADR | [Raise the `go` line to 1.27.5, with no `toolchain` line, for the 2026-12-11 security release](decisions/0033-MADR-raise-go-line-to-1-27-5.md) | accepted; S17 ruled (no tag now); no open rows |
| 0033 | PLAN | [Implement the `go 1.27.5` move: the pins, the statements, the gates and CI as the last check](decisions/0033-PLAN-raise-go-line-to-1-27-5.md) | complete (2026-12-11; `ab8bda8` and the modernize fix `31b4ab2a`; CI green on `31b4ab2a`; no tag) |

## I want to…

| I want to… | Start here |
| :--- | :--- |
| see what is in this repository today | [architecture.md](architecture.md) |
| build a main pane with a sidebar, a bottom pane and a footer | [guides/building-workspaces.md](guides/building-workspaces.md) |
| write a pane, and choose its optional interfaces | [guides/building-workspaces.md](guides/building-workspaces.md#write-a-pane) |
| make my own layout, or change a preset | [guides/building-workspaces.md](guides/building-workspaces.md#choose-a-layout) |
| save and restore what the user changed in the layout | [guides/building-workspaces.md](guides/building-workspaces.md#persist-the-layout) |
| open a dialog, picker or completion pop-up | [guides/building-workspaces.md](guides/building-workspaces.md#overlays) |
| know what my program, not the workspace, owns | [guides/building-workspaces.md](guides/building-workspaces.md#the-program-owns-the-program) |
| see a whole agent session | `ExampleWorkspace_agentSession` in `workspace/agent_test.go` |
| know which Charm version to use | [0001-MADR, §3](decisions/0001-MADR-scaffold-charm-tui-library.md#3-toolchain-and-dependencies) |
| know what this module may import, and what it never may | [AGENTS.md, Dependencies](../AGENTS.md#dependencies) |
| name an exported type, option, error or hook, deprecate a name, or read a package's stability line | [AGENTS.md, API conventions](../AGENTS.md#api-conventions) |
| find every default the library applies, and the control that refuses it | [guides/defaults.md](guides/defaults.md) |
| know what a type name means, and which names are shared or reserved | [glossary.md](glossary.md) |
| know who owns the screen, the output and ctrl+c | [AGENTS.md, TUI conventions](../AGENTS.md#tui-conventions) |
| test a component across colour, charset and width | [AGENTS.md, TUI conventions](../AGENTS.md#tui-conventions), rule 6 |
| add a package | write its MADR and PLAN first: [AGENTS.md](../AGENTS.md#madr-and-plan-before-mutating-work) |
| run the checks before committing | `make pre-add-check`; see [AGENTS.md, Pre-add checks](../AGENTS.md#pre-add-checks) |
| verify a PLAN step: every gate, its mutation proofs, the gates on another host, the identifier scan | `python3 -m tools.verify`; see [AGENTS.md, Tools](../AGENTS.md#tools) and [0018-MADR](decisions/0018-MADR-python-verification-tools.md) |
| know why the gates once failed on an empty module | [0001-MADR, §8](decisions/0001-MADR-scaffold-charm-tui-library.md#8-push-and-identity) and [Consequences](decisions/0001-MADR-scaffold-charm-tui-library.md#consequences) |
| know where the TUI rules came from | [0001-MADR, §6](decisions/0001-MADR-scaffold-charm-tui-library.md#6-repository-conventions-for-tui-packages): ocp-login's records |
| see what ocp-login's TUI design offers for extraction | [0001-REPORT, §1](reports/0001-REPORT-tui-working-example-and-consumers.md#1-the-working-example-ocp-login-by-pattern) |
| know who will use this library | [0001-REPORT, §2 and §3](reports/0001-REPORT-tui-working-example-and-consumers.md#2-the-fleets-tui-programs) |
| see the planned `updatetea` API | [0001-REPORT, §4](reports/0001-REPORT-tui-working-example-and-consumers.md#4-updatetea-as-go-core-lib-plans-it) |
| know how the multi-pane workspace is designed | [0002-MADR](decisions/0002-MADR-multi-pane-workspace-layouts.md) |
| know how this scaffold differs from go-core-lib's (now go-selfupdate-lib) | [0001-MADR, §5](decisions/0001-MADR-scaffold-charm-tui-library.md#5-deliberate-differences-from-go-core-lib) |
| know what was wrong in `v0.1.0`, and how `v0.1.1` fixes it | [0003-REPORT, §1](reports/0003-REPORT-agent-tui-ecosystem-research.md#1-audit-of-v010) and [0002-PLAN-harden-workspace-v0-1-1.md](decisions/0002-PLAN-harden-workspace-v0-1-1.md) |
| see how other agent TUIs solved streaming, keymaps, palettes and terminal features | [0003-REPORT](reports/0003-REPORT-agent-tui-ecosystem-research.md) |
| know which terminal standards Bubble Tea v2 already handles | [0003-REPORT, §5](reports/0003-REPORT-agent-tui-ecosystem-research.md#5-terminal-standards) |
| know the order the planned packages land in | [0003-REPORT, §7](reports/0003-REPORT-agent-tui-ecosystem-research.md#7-candidates-and-what-the-owner-chose) |
| see what the Kilo, Grok Build, opencode and codex TUIs add beyond the planned records | [0003-REPORT, §8](reports/0003-REPORT-agent-tui-ecosystem-research.md#8-second-pass-the-kilo-grok-build-opencode-and-codex-tuis) |
| know which terminals need which workarounds | [0003-REPORT, §9](reports/0003-REPORT-agent-tui-ecosystem-research.md#9-per-terminal-quirks-the-sources-work-around) |
| see the candidate packages after [0009-MADR-streaming-content-engine.md](decisions/0009-MADR-streaming-content-engine.md), and the modules they would need | [0003-REPORT, §11](reports/0003-REPORT-agent-tui-ecosystem-research.md#11-candidates-from-the-second-pass) |
| add a command, with its arguments, danger and availability | [guides/commands.md](guides/commands.md#define-a-command) |
| run a command from a key or `Update`, and react to its result | [guides/commands.md](guides/commands.md#run-commands-from-your-program) |
| choose which commands ask the gate, or forget a remembered answer | [guides/commands.md](guides/commands.md#kinds-danger-and-the-gate) |
| run the workspace's own commands through my registry, gate and auditor | [guides/commands.md](guides/commands.md#the-workspaces-commands) |
| let an agent drive the TUI over MCP, safely | [guides/commands.md](guides/commands.md#let-an-agent-drive-the-program) |
| load the user's and the project's command files, or an agent's commands | [guides/commands.md](guides/commands.md#command-files) |
| run the same commands from my own CLI (`flag`, Cobra, Kong) | [guides/commands.md](guides/commands.md#run-commands-from-your-own-cli) |
| see complete, tested programs on `flag`, Cobra, Kong and urfave/cli, and a line-mode host | `testdata/frameworks/`, built and run by `make examples` ([architecture.md, Tooling](architecture.md#tooling)) |
| know why go-tui-lib ships no CLI front end | [0012-MADR](decisions/0012-MADR-bring-your-own-cli.md) |
| start the TUI from my CLI with `--tui`, in `flag`, Cobra, Kong or urfave/cli, and fall back to the CLI when it cannot run | [guides/commands.md](guides/commands.md#start-the-tui-from-your-cli) |
| test my CLI's `--tui` path with fake terminals | `launch/launchtest`, and `ExampleTerminal` in `launch/launchtest/example_test.go` |
| know why `launch` decides and falls back as it does | [0013-MADR](decisions/0013-MADR-cli-integration-helpers.md) |
| see how the API will grow to fit any Go CLI framework natively, and the hardening and renames planned before `v1` | [0014-MADR](decisions/0014-MADR-native-integration-api.md) |
| see how flag, Cobra, Kong, urfave/cli and agent tools such as Codex, Grok and Pi integrate a TUI, and what the API assessment found | [0014-REPORT](reports/0014-REPORT-api-assessment-and-integration-research.md) |
| know why the command registry is built this way | [0006-MADR](decisions/0006-MADR-command-registry.md) |
| bind a key to a command, in a pane, an overlay or a mode | [guides/keymaps.md](guides/keymaps.md#bind-a-command) |
| let users rebind keys in a `keybindings.json`, with a schema for their editor | [guides/keymaps.md](guides/keymaps.md#the-users-file) |
| add chords or a leader key, or a which-key panel | [guides/keymaps.md](guides/keymaps.md#chords-and-the-leader) |
| use shift+enter on terminals that send it, and something else on those that do not | [guides/keymaps.md](guides/keymaps.md#what-changes-on-an-enhanced-terminal) |
| show a command's key in a footer or a hint, and drop it when unbound | [guides/keymaps.md](guides/keymaps.md#help-and-hints) |
| move off `workspace.KeyMap` | [guides/keymaps.md](guides/keymaps.md#moving-from-workspacekeymap) |
| know why the keymap is built this way | [0007-MADR](decisions/0007-MADR-keymap-engine.md) |
| open a command palette over my commands, panes, files or my own items | [guides/command-palette.md](guides/command-palette.md#open-the-palette) |
| write a palette provider, with a prefix or a debounce | [guides/command-palette.md](guides/command-palette.md#write-a-provider) |
| ask for a command's arguments in the palette before it runs | [guides/command-palette.md](guides/command-palette.md#arguments) |
| put recently used items first, and keep them between runs | [guides/command-palette.md](guides/command-palette.md#recents) |
| drive an editor's `@` or `/` completion pop-up | [guides/command-palette.md](guides/command-palette.md#completion-pop-ups) |
| run some matched commands in my own pane, in key order | [guides/command-palette.md](guides/command-palette.md#any-pane-can-consume-a-command) |
| rank candidates by fuzzy match, without Bubble Tea | `fuzzy`, and `ExampleMatcher_Rank` in `fuzzy/example_test.go` |
| write a line-mode CLI's loop without Bubble Tea: read, decode, feed, drain, write, wake | [guides/line-mode.md](guides/line-mode.md#the-host-loop) |
| know what a line-mode program owns: raw mode, the size, paste, the editor | [guides/line-mode.md](guides/line-mode.md#what-is-yours) |
| ask an inline question with keyed answers, or pick from a filtered list | [guides/line-mode.md](guides/line-mode.md#ask-a-question), [guides/line-mode.md](guides/line-mode.md#pick-an-entry) |
| edit and submit a line, with history, completion and paste | [guides/line-mode.md](guides/line-mode.md#edit-and-submit-a-line) |
| stream a reply's Markdown into the scrollback, and print it again on a resize | [guides/line-mode.md](guides/line-mode.md#stream-a-reply), [guides/line-mode.md](guides/line-mode.md#print-the-conversation-again-on-a-resize) |
| test a line-mode component on a fake screen | [guides/line-mode.md](guides/line-mode.md#test-on-a-screen) |
| know why the line-mode components are built this way | [0023-MADR](decisions/0023-MADR-line-mode-components.md) |
| know why the command palette and fuzzy matcher are built this way | [0008-MADR](decisions/0008-MADR-command-palette.md) |
| see how streamed Markdown, frames and untrusted text are handled, and why | [0009-MADR](decisions/0009-MADR-streaming-content-engine.md) |
| show a reply in a pane as it streams in from another goroutine, following its tail | [guides/streaming-content.md](guides/streaming-content.md#show-a-doc-in-a-pane) |
| feed a streamed Markdown document, and know what a frame shows before it ends | [guides/streaming-content.md](guides/streaming-content.md#feed-a-doc), [guides/streaming-content.md](guides/streaming-content.md#what-may-differ-before-finish) |
| pace frames asked for from many goroutines, in Bubble Tea or a line-mode loop | [guides/streaming-content.md](guides/streaming-content.md#pace-frames-with-the-scheduler), [guides/streaming-content.md](guides/streaming-content.md#choose-a-pacer) |
| sum the wheel, thin motion and detect paste bursts before they queue | [guides/streaming-content.md](guides/streaming-content.md#filter-input-noise) |
| copy a code block, hit-test a link or select text while a reply streams | [guides/streaming-content.md](guides/streaming-content.md#copy-links-and-selection) |
| highlight code, fit a table to a width, or show a tool's output bounded | [guides/streaming-content.md](guides/streaming-content.md#highlight-code), [guides/streaming-content.md](guides/streaming-content.md#tables), [guides/streaming-content.md](guides/streaming-content.md#tool-output) |
| know why terminal capabilities are detected this way | [0005-MADR](decisions/0005-MADR-terminal-capabilities-and-services.md) |
| learn what the terminal supports, over SSH and inside tmux | [guides/terminal-capabilities.md](guides/terminal-capabilities.md) |
| quit without leaving mode 2031 set | [guides/terminal-capabilities.md](guides/terminal-capabilities.md#quit-through-the-prober) |
| send a notification, copy to the clipboard, or show a link | [guides/terminal-capabilities.md](guides/terminal-capabilities.md#notifications-and-focus) |
| write a doctor command | [guides/terminal-capabilities.md](guides/terminal-capabilities.md#a-doctor-command) |
| test a program against fake terminals | [guides/terminal-capabilities.md](guides/terminal-capabilities.md#test-with-fake-terminals) |
| know why the workspace draws with ultraviolet directly | [0004-MADR](decisions/0004-MADR-integrate-charm-v2-and-go-1-27.md) |
| make borders line up after emoji, or measure as the workspace does | [guides/building-workspaces.md](guides/building-workspaces.md#text-width) |
| follow the terminal's light or dark theme, or keep my own colours | [guides/building-workspaces.md](guides/building-workspaces.md#chrome-and-theme) |
| show a help footer for the workspace and the focused pane | [guides/building-workspaces.md](guides/building-workspaces.md#keys-and-the-mouse) |
| know why an adapter such as glamour is a separate Go module, and how it is released | [0010-MADR](decisions/0010-MADR-nested-adapter-modules.md) |
| add a nested module to the repository | [guides/releasing.md](guides/releasing.md#add-a-module) |
| release the root, an adapter, or a change that spans both | [guides/releasing.md](guides/releasing.md) |
| move my program to a new release's names | [guides/migrating.md](guides/migrating.md) |
| know which gates run per module, and why with `GOWORK=off` | [AGENTS.md, Modules](../AGENTS.md#modules) |
| use the command registry from Cobra or Kong | [guides/commands.md](guides/commands.md#run-commands-from-your-own-cli) |
| see what Cobra, fang, Kong and glamour do that the library's rules must answer | [0010-REPORT, §6–§10](reports/0010-REPORT-nested-modules-and-adapter-sources.md) |
