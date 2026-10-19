package palette

import (
	"context"
	"encoding/json/jsontext"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/when"
)

// Provider is a source of hits.
type Provider interface {
	// Name names the provider in a failure's row and its log record.
	Name() string
	// Search yields the hits for a non-empty query until ctx is done or
	// yield returns false. It runs off the event loop, in a goroutine of
	// the palette's, once for each keystroke, with a fresh ctx; it must not
	// call yield from more than one goroutine at a time. It sets each hit's
	// Score, usually with in.Matcher.
	Search(ctx context.Context, in Input, yield func(Hit) bool) error
}

// Discoverer is a Provider that lists hits for an empty query, such as the
// recently used ones, in the order it yields them. A Provider that is not
// one shows nothing until the user types.
type Discoverer interface {
	Discover(ctx context.Context, yield func(Hit) bool) error
}

// Starter is a Provider that prepares itself once, before its first search
// in each opening of the palette, such as by building an index. Start runs
// off the event loop, with a context that ends when the palette closes, and
// a search waits for it. An error fails the provider for that opening.
type Starter interface {
	Start(ctx context.Context) error
}

// Opener is a Provider that looks at the program when the palette opens.
// Open is called on the event loop, with the when context of the opening,
// before any search of that opening, for each provider available in it. A
// provider reads there what is not safe to read from the goroutine it
// searches in, such as a workspace, and searches what it read
// (docs/decisions/0008-MADR-command-palette.md A8). Open must not block.
type Opener interface {
	Open(wc when.Context)
}

// Stopper is a Provider that releases what it holds when the palette
// closes. Stop is called on the event loop, for each provider available in
// that opening, after the opening's context is cancelled; a Search or Start
// may still be returning when it runs.
type Stopper interface {
	Stop()
}

// Prefixed is a Provider that owns a prefix, as ">" owns commands and "@"
// files. A query that starts with it searches only the providers with that
// prefix, the longest that matches, with the prefix and the spaces after it
// removed. A query of "?" alone lists the prefixes, unless a provider owns
// "?".
type Prefixed interface {
	Prefix() string
}

// Debouncer is a Provider whose search waits until typing has paused for
// Debounce, such as 30 ms for files. A keystroke within it cancels the
// search it delays. A duration of zero or less does not wait.
type Debouncer interface {
	Debounce() time.Duration
}

// Input is what a provider searches for.
type Input struct {
	// Text is the query, without a provider's prefix.
	Text string
	// Matcher is Text compiled, once for each keystroke and shared by every
	// provider. It is safe for concurrent use.
	Matcher *fuzzy.Matcher
	// WhenContext is the context the palette was opened in.
	WhenContext when.Context
}

// Hit is one result.
type Hit struct {
	// ID identifies the hit, stably: it keys de-duplication, where two hits
	// with one ID keep the better score, and the recents. A hit without one
	// is keyed by its provider's name and its Text.
	ID string
	// Text is the line shown and matched.
	Text string
	// Ranges are the matched byte ranges of Text, on grapheme cluster
	// boundaries. A provider usually leaves them empty: the palette finds
	// them with the query's Matcher for the rows it draws, and no others.
	// A provider that matched Text some other way may set them.
	Ranges []fuzzy.Range
	// Score is how well Text matched the query.
	Score fuzzy.Score
	// Group is a category; empty means the provider's name.
	Group string
	// Help describes the hit on the help line while it is selected.
	Help string
	// Hint is a key hint. Empty, with Command set, means the key the
	// keymap binds to Command.
	Hint string
	// Command is the command the hit runs, if it runs one.
	Command command.ID
	// Danger is the command's danger. Its zero value draws none, as for a
	// hit that is not a command.
	Danger command.Danger
	// Disabled, when not empty, shows the hit with this reason, and it does
	// not run.
	Disabled string
	// Params are the arguments to prompt for before Run.
	Params []command.Param
	// Run is what accepting the hit does. It is called on the event loop
	// with the collected arguments as one JSON object, or nil, so a Run that
	// blocks blocks the UI.
	Run func(args jsontext.Value) tea.Cmd
}

// Availability is where a provider is offered: When, a when expression,
// is evaluated against the context the palette is opened in. An empty
// When is always.
type Availability struct {
	When string
}
