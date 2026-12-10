package card

import (
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
	"github.com/maccavelli/go-tui-lib/v2/inline"
	"github.com/maccavelli/go-tui-lib/v2/keymap"
	"github.com/maccavelli/go-tui-lib/v2/msgcat"
	"github.com/maccavelli/go-tui-lib/v2/safetext"
	"github.com/maccavelli/go-tui-lib/v2/stream"
)

const (
	// MinFrameWidth is the narrowest width, in cells, a card is framed at;
	// under it the frame is left off.
	MinFrameWidth = 30
	// DefaultSubjectRows is how many rows the subject and body may take
	// together, before they are cut.
	DefaultSubjectRows = 8
	// DefaultDetailRows is how many rows the details may take while shown,
	// the line that counts the rest included.
	DefaultDetailRows = 12
	// DefaultTextLimit bounds the text of a field, in bytes, as
	// ask.DefaultReasonLimit bounds a reason.
	DefaultTextLimit = 2048
)

// Paint is the colour of the parts of a card, each a stream.Style. The
// zero Paint, the default, writes no colour: the highlight is the Focus
// glyph and the recommended mark a glyph and a word, so neither is colour
// alone.
type Paint struct {
	// Highlight styles the highlighted choice.
	Highlight stream.Style
	// Recommended styles the recommended mark.
	Recommended stream.Style
	// Muted styles the hint, the title's right part and the notes.
	Muted stream.Style
}

// config is what the options set.
type config struct {
	method      ansi.Method
	glyphs      glyph.Set
	paint       Paint
	rules       safetext.Rules
	catalog     msgcat.Catalog
	header      func() string
	subjectRows int
	detailRows  int
	frame       bool
	echo        bool
	digits      bool
	region      *inline.Region
	keys        *keymap.Keymap
	textLimit   int
	arm         time.Duration
	// inputNotEchoed is WithInputNotEchoed, which only a Typed acts on.
	inputNotEchoed bool
}

// Option configures NewCard and NewTyped: a Typed acts on some and ignores
// the others, and the comment on Typed names the ones it acts on. It is
// opaque: only this package's functions make one.
type Option interface{ apply(*config) }

// optionFunc is a function used as an Option.
type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

// WithMethod sets how the card is measured: ansi.WcWidth by default, as a
// terminal measures until it reports grapheme clustering (mode 2027), and
// ansi.GraphemeWidth after.
func WithMethod(m ansi.Method) Option { return optionFunc(func(c *config) { c.method = m }) }

// WithGlyphs sets the glyphs the card is drawn with: glyph.Unicode() by
// default, glyph.ASCII() where the terminal cannot show Unicode. A field the
// set leaves empty is filled from the matching tier: glyph.ASCII() when
// every field the set has is ASCII, else glyph.Unicode().
func WithGlyphs(g glyph.Set) Option { return optionFunc(func(c *config) { c.glyphs = g }) }

// WithPaint sets the card's colours. The zero Paint writes none.
func WithPaint(p Paint) Option { return optionFunc(func(c *config) { c.paint = p }) }

// WithRules sets how the card's label-like text is cleaned: by r, and then
// by safetext's Line rules, the floor, so that no rules clean less than Line
// does (docs/decisions/0024-MADR-opt-in-and-opt-out-coverage.md D2); the
// floor keeps the SGR and the links r keeps, so rules with KeepSGR keep
// them. safetext.Line() with Visible set by default, so a removed escape
// sequence shows Control's mark. It does not reach Content.Body or
// Content.Details, which are always shown escaped.
func WithRules(r safetext.Rules) Option { return optionFunc(func(c *config) { c.rules = r }) }

// WithCatalog gives the card's own words in the program's: see Messages.
func WithCatalog(cat msgcat.Catalog) Option { return optionFunc(func(c *config) { c.catalog = cat }) }

// WithHeader draws the row f returns above the card on each draw, cleaned
// and cut to the width: the batch's status line goes here, with Dots. A nil
// f, or a row that is empty, draws nothing.
func WithHeader(f func() string) Option { return optionFunc(func(c *config) { c.header = f }) }

// WithSubjectRows bounds the subject and body together to n rows, cut with
// an ellipsis and the catalogue's "? for more". Zero or less keeps
// DefaultSubjectRows.
func WithSubjectRows(n int) Option {
	return optionFunc(func(c *config) {
		if n > 0 {
			c.subjectRows = n
		}
	})
}

// WithDetailRows bounds the details, while shown, to n rows, the last of
// them the catalogue's count of the rows left out. Zero or less keeps
// DefaultDetailRows. The whole block is the host's to print above the
// region.
func WithDetailRows(n int) Option {
	return optionFunc(func(c *config) {
		if n > 0 {
			c.detailRows = n
		}
	})
}

// WithoutFrame draws the card with no border, in the same rows, for a
// narrow terminal or a screen reader.
func WithoutFrame() Option { return optionFunc(func(c *config) { c.frame = false }) }

// WithoutEcho leaves nothing in the scrollback when the card is done, for a
// host that prints its own summary.
func WithoutEcho() Option { return optionFunc(func(c *config) { c.echo = false }) }

// WithRegion draws the card in r, the host's region, which it shares among
// its cards and sets inline's options on; one engine draws a region at a
// time, so a host shows one card at a time (Show). Without it, or with
// nil, the card builds its own, by inline.NewRegion and WithMethod's
// method.
func WithRegion(r *inline.Region) Option { return optionFunc(func(c *config) { c.region = r }) }

// WithKeymap resolves the card's keys in k, the program's keymap, in
// CardScope and FieldScope, so a user's file rebinds them; k holds
// DefaultRules and lineedit.DefaultRules among its defaults. A digit and
// ctrl+c are outside it. Without it, or with nil, the card builds a keymap
// of those two sets alone.
func WithKeymap(k *keymap.Keymap) Option { return optionFunc(func(c *config) { c.keys = k }) }

// WithTextLimit bounds the text of a field, in bytes. Zero or less keeps
// DefaultTextLimit.
func WithTextLimit(n int) Option {
	return optionFunc(func(c *config) {
		if n > 0 {
			c.textLimit = n
		}
	})
}

// WithoutDigits turns the digits off: a digit does nothing, the numbers
// stay as labels, and the hint does not name them.
func WithoutDigits() Option { return optionFunc(func(c *config) { c.digits = false }) }

// WithArmDelay drops Enter and the digits for d after the card first
// draws, counted from the time Show was given, so that a key typed just
// before the card appeared cannot choose what the person has not seen;
// moves, Tab, ?, Esc and ctrl+c act at once. Zero, the default, arms at
// once; a host that has a delay sets it.
func WithArmDelay(d time.Duration) Option { return optionFunc(func(c *config) { c.arm = max(d, 0) }) }

// WithInputNotEchoed tells a Typed that the host's input is not echoed to
// its output, as a pipe's is not: after each line it reads, a Typed writes
// the line break that ends the prompt's line itself, as the first thing it
// writes in answer, a pick included. The default is a terminal's, which
// echoes what is typed and its line break, and a Typed writes none. NewCard
// ignores it.
func WithInputNotEchoed() Option { return optionFunc(func(c *config) { c.inputNotEchoed = true }) }
