package palette

import (
	"log/slog"
	"runtime"

	"github.com/maccavelli/go-tui-lib/internal/enum"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// Grouping is how results are ordered on screen. Its text form is a
// stable lowercase token.
type Grouping uint8

const (
	// ByScore orders every hit by how well it matched. It is the zero
	// Grouping.
	ByScore Grouping = iota
	// ByProvider groups the hits by provider, in the order the providers
	// were registered, each group by how well it matched.
	ByProvider
)

var groupingNames = enum.Names[Grouping]{
	Pkg: "palette", Type: "Grouping",
	Tokens: []string{"score", "provider"},
}

// String is the grouping's token: "score" or "provider".
func (g Grouping) String() string { return groupingNames.String(g) }

// MarshalText is the grouping's token. A grouping with no token is an
// error.
func (g Grouping) MarshalText() ([]byte, error) { return groupingNames.Marshal(g) }

// UnmarshalText reads a token MarshalText wrote, exactly, case included.
func (g *Grouping) UnmarshalText(b []byte) error { return groupingNames.Unmarshal(b, g) }

// DefaultLimit is how many hits are kept across providers, the best first.
const DefaultLimit = 200

// Option configures a palette.
type Option interface{ apply(*config) }

// optionFunc is a function used as an Option.
type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

type config struct {
	limit       int
	logger      *slog.Logger
	grouping    Grouping
	goos        string
	placeholder string
	noInput     bool
	recents     *Frecency
}

// newConfig is the options applied over the defaults.
func newConfig(opts []Option) config {
	c := config{limit: DefaultLimit, goos: runtime.GOOS}
	for _, o := range opts {
		if o != nil {
			o.apply(&c)
		}
	}
	if c.limit < 1 {
		c.limit = DefaultLimit
	}
	return c
}

// WithLimit sets how many hits are kept across providers. n below 1 is
// DefaultLimit.
func WithLimit(n int) Option { return optionFunc(func(c *config) { c.limit = n }) }

// WithLogger sends each provider's failure to l, as an error record with
// the provider's name and the error, as command.SlogAuditor takes its
// logger. A nil l logs nothing: without a logger a failure is only shown,
// as a row naming the provider.
func WithLogger(l *slog.Logger) Option { return optionFunc(func(c *config) { c.logger = l }) }

// WithGrouping sets how results are ordered. The default is ByScore.
func WithGrouping(g Grouping) Option { return optionFunc(func(c *config) { c.grouping = g }) }

// WithGOOS labels key hints for goos instead of runtime.GOOS, as for a
// client on another system.
func WithGOOS(goos string) Option { return optionFunc(func(c *config) { c.goos = goos }) }

// WithPlaceholder sets the text the empty input shows. The default is none.
func WithPlaceholder(s string) Option {
	return optionFunc(func(c *config) { c.placeholder = s })
}

// WithRecents records the ID of each hit the picker runs, or hands to the
// program, in f, which a Recents provider over the same f reads. Only IDs
// are kept: never the arguments a hit ran with.
func WithRecents(f *Frecency) Option { return optionFunc(func(c *config) { c.recents = f }) }

// WithoutInput makes a completion pop-up: a picker with no input row of its
// own, which opens non-modal, below the focused pane's cursor, under the
// overlay ID DefaultCompletionID unless WithID gives another
// (docs/decisions/0008-MADR-command-palette.md A3 item 6). The pane being
// edited keeps the keyboard and sends it SetQuery as its token changes;
// DefaultRules binds its keys in overlay:completion, and a program that
// opens it under another ID binds its own. Accepting a hit sends
// SelectedMsg and closes it.
func WithoutInput() Option { return optionFunc(func(c *config) { c.noInput = true }) }

// The overlay's defaults.
const (
	// DefaultID is the overlay ID a Picker opens under.
	DefaultID = "palette"
	// DefaultCompletionID is the overlay ID a picker made WithoutInput
	// opens under.
	DefaultCompletionID = "completion"
	// DefaultWidth is the overlay's width, its border included; the
	// workspace clamps it to itself.
	DefaultWidth = 80
	// DefaultHeight is the overlay's height, its border included; the
	// workspace clamps it to itself.
	DefaultHeight = 16
)

// OverlayOption configures one opening of a Picker.
type OverlayOption interface{ applyOverlay(*overlayConfig) }

// overlayOptionFunc is a function used as an OverlayOption.
type overlayOptionFunc func(*overlayConfig)

func (f overlayOptionFunc) applyOverlay(c *overlayConfig) { f(c) }

type overlayConfig struct {
	id            string
	anchor        workspace.Anchor
	anchored      bool // WithAnchor was given
	width, height int
}

// newOverlayConfig is the options applied over the defaults: a palette's,
// or a completion pop-up's.
func newOverlayConfig(opts []OverlayOption, completion bool) overlayConfig {
	c := overlayConfig{width: DefaultWidth, height: DefaultHeight}
	for _, o := range opts {
		if o != nil {
			o.applyOverlay(&c)
		}
	}
	switch {
	case c.id != "":
	case completion:
		c.id = DefaultCompletionID
	default:
		c.id = DefaultID
	}
	if completion && !c.anchored {
		c.anchor = workspace.Anchor{Kind: workspace.BelowCursor}
	}
	return c
}

// WithID opens the picker under overlay ID id. The default is DefaultID,
// or DefaultCompletionID WithoutInput.
func WithID(id string) OverlayOption {
	return overlayOptionFunc(func(c *overlayConfig) { c.id = id })
}

// WithAnchor places the overlay. The default is centred, or below the
// focused pane's cursor WithoutInput.
func WithAnchor(a workspace.Anchor) OverlayOption {
	return overlayOptionFunc(func(c *overlayConfig) { c.anchor, c.anchored = a, true })
}

// WithSize sets the overlay's size, its border included. The default is
// DefaultWidth by DefaultHeight.
func WithSize(width, height int) OverlayOption {
	return overlayOptionFunc(func(c *overlayConfig) { c.width, c.height = width, height })
}
