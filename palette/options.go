package palette

import (
	"log/slog"

	"github.com/maccavelli/go-tui-lib/internal/enum"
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
	limit    int
	logger   slog.Handler
	grouping Grouping
}

// newConfig is the options applied over the defaults.
func newConfig(opts []Option) config {
	c := config{limit: DefaultLimit}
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

// WithLogger sends each provider's failure to h, as an error record with
// the provider's name and the error. Without it a failure is only shown,
// as a row naming the provider.
func WithLogger(h slog.Handler) Option { return optionFunc(func(c *config) { c.logger = h }) }

// WithGrouping sets how results are ordered. The default is ByScore.
func WithGrouping(g Grouping) Option { return optionFunc(func(c *config) { c.grouping = g }) }
