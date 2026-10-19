// Package palette finds and runs anything from one overlay: commands,
// files, panes, themes, or any list a program has, ranked the same way by
// fuzzy (docs/decisions/0008-MADR-command-palette.md).
//
// A Provider is a source of hits. It is plain Go: Search yields hits for a
// query through a callback, and may be written as a range-over-func
// iterator. The palette owns the goroutines and the channels. Each
// keystroke starts a new search generation, cancels the previous one's
// context, compiles one fuzzy.Matcher, and runs each provider in scope in a
// goroutine of its own. Hits come back to the event loop in batches, of at
// most 64 hits or one frame's worth, and a batch from an earlier generation
// is dropped, so a slow provider never shows hits for a query the user has
// already changed. The best hits are kept, up to WithLimit, and two hits
// with one ID keep the better score.
//
// A provider that returns an error, or panics, is contained: its error goes
// to the *slog.Logger WithLogger gives, never to the screen, which shows
// one muted row naming the provider, and the other providers go on.
//
// Optional capabilities are found by type assertion: a Discoverer lists hits
// for an empty query, a Starter is started once before its first search, a
// Stopper is stopped when the palette closes, a Prefixed provider owns a
// prefix such as ">" that restricts the query to it, and a Debouncer delays
// its search until typing pauses. An Availability, a when expression
// evaluated against the context at open, scopes a provider to a pane, an
// overlay or a mode.
//
// Stability: stable. Exported names change only through the deprecation
// policy in AGENTS.md, "API conventions".
package palette
