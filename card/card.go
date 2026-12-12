package card

import (
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
	"github.com/maccavelli/go-tui-lib/v2/inline"
	"github.com/maccavelli/go-tui-lib/v2/internal/lineinput"
	"github.com/maccavelli/go-tui-lib/v2/internal/sanitize"
	"github.com/maccavelli/go-tui-lib/v2/keymap"
	"github.com/maccavelli/go-tui-lib/v2/lineedit"
	"github.com/maccavelli/go-tui-lib/v2/msgcat"
	"github.com/maccavelli/go-tui-lib/v2/safetext"
)

// zone is where an offer is drawn.
type zone uint8

const (
	zoneList zone = iota
	zoneGrid
	zoneExtra
)

// item is one offer the card shows, its text cleaned.
type item struct {
	id          string // the host's, exactly as given, never drawn
	label, echo string
	prompt      string
	recommended bool
	field       Field
	num         int // its number, from 1; a digit picks it only up to 9
	zone        zone
	row, col    int // a grid cell's place in the grid as given
}

// model is the content, cleaned once.
type model struct {
	kind, from, subject string
	index, count        int
	body, details       []string
	note                string
	items               []item // list or grid cells, row-major, then extras
	columns, rowLabels  []string
	cols                int  // the grid's columns as given, which number its cells
	grid                bool // a grid card
	def                 int  // the item highlighted first
}

// state is what changes while a card is shown: the highlight, the details
// and an open field.
type state struct {
	hl      int  // the highlighted item
	details bool // whether the details are shown
	open    int  // the item whose field is open, or -1
}

// Card is one prompt card, an engine that does no I/O: the host gives it
// the width, each decoded input and the time, and drains NextEvent, writing
// each CardWrite's bytes to the terminal, until CardDone gives the
// Selection (docs/decisions/0023-MADR-line-mode-components.md D2). Build it
// with NewCard: the zero value is not usable. A Card is not safe for
// concurrent use: one goroutine drives it, as one drives the region it is
// drawn in.
type Card struct {
	cfg   config
	rules safetext.Rules
	floor safetext.Rules
	g     glyph.Set
	m     model
	st    state

	region *inline.Region
	keys   *keymap.Keymap
	disp   *keymap.Dispatcher

	shown    bool      // this card is the one drawn in the region
	started  bool      // it has drawn, so its arm delay runs
	armed    time.Time // before this, Enter and digits are dropped
	cells    int       // the width it is drawn at
	lastCell int       // the grid cell last highlighted, for up from Extra
	lines    map[string]*lineinput.Line
	pending  bool // a key sequence waits for its next key
	due      time.Time
	expire   keymap.TimeoutMsg
	done     bool
	resp     Selection
	doneEcho string // what was left in the scrollback, once done
	events   []CardEvent
}

// NewCard is a card for c, configured by o. It returns an error that wraps
// ErrContent, with what is wrong, for content no person could answer; it
// returns no other error.
func NewCard(c Content, o ...Option) (*Card, error) {
	cfg := config{
		method:      ansi.WcWidth,
		glyphs:      glyph.Unicode(),
		rules:       safetext.Line(),
		subjectRows: DefaultSubjectRows,
		detailRows:  DefaultDetailRows,
		frame:       true,
		echo:        true,
		digits:      true,
		textLimit:   DefaultTextLimit,
	}
	cfg.rules.Visible = true
	for _, opt := range o {
		opt.apply(&cfg)
	}
	if cfg.rules.KeepSGR && len(cfg.rules.LinkSchemes) == 0 {
		// Rules that keep links and name no schemes keep the safe ones: a
		// file: link in a model's text must not reach the terminal.
		cfg.rules.LinkSchemes = []string{"http", "https", "mailto"}
	}
	k := &Card{cfg: cfg, g: fillGlyphs(cfg.glyphs), rules: cfg.rules, floor: safetext.Line()}
	k.floor.KeepSGR, k.floor.LinkSchemes = cfg.rules.KeepSGR, cfg.rules.LinkSchemes
	if k.rules.Glyphs == (glyph.Set{}) {
		k.rules.Glyphs = k.g
	}
	if err := validate(c, k.clean); err != nil {
		return nil, err
	}
	k.m = k.build(c)
	k.st = state{hl: k.m.def, open: -1}
	k.lastCell = k.m.firstOfLastRow()
	k.setHL(k.m.def)
	k.lines = map[string]*lineinput.Line{}
	k.region = cfg.region
	if k.region == nil {
		k.region = inline.NewRegion(inline.WithMethod(cfg.method))
	}
	k.keys = cfg.keys
	if k.keys == nil {
		km, err := keymap.New(keymap.Settings{}, append(DefaultRules(), lineedit.DefaultRules()...))
		if err != nil {
			panic(err) // the defaults are fixed: an error is a bug
		}
		k.keys = km
	}
	k.disp = keymap.NewDispatcher(k.keys)
	return k, nil
}

// clean is s under the card's rules, then the floor's: safetext.Line, which
// keeps the SGR and the links the rules keep, so that no rules clean less
// than Line does, and the rules that keep SGR still do (0032-MADR V15).
func (k *Card) clean(s string) string { return safetext.Clean(safetext.Clean(s, k.rules), k.floor) }

// cleanText is s, text typed or pasted into a field, under the card's rules
// and the floor with colour never kept, whatever the rules keep: a field's
// text holds no escape byte, so none can be built in it by a paste, a
// deletion and more typing (0032-MADR A3.8).
func (k *Card) cleanText(s string) string {
	r := k.rules
	r.KeepSGR, r.LinkSchemes = false, nil
	return safetext.Clean(safetext.Clean(s, r), safetext.Line())
}

// msg is the card's text for id, from its catalogue or the default, cleaned.
func (k *Card) msg(id msgcat.MessageID, args ...any) string {
	return k.clean(msgcat.Format(k.cfg.catalog, id, Messages()[id], args...))
}

// build is c cleaned, its offers numbered.
func (k *Card) build(c Content) model {
	m := model{
		kind: k.clean(c.Kind), from: k.clean(c.From), subject: k.clean(c.Subject),
		index: c.Index, count: c.Count, note: k.clean(c.Note),
	}
	for _, l := range c.Body {
		m.body = append(m.body, k.approval(l))
	}
	for _, l := range c.Details {
		m.details = append(m.details, k.detail(l, c.Diff)...)
	}
	add := func(o Offer, z zone, num, row, col int) {
		m.items = append(m.items, item{
			id: o.ID, label: k.clean(o.Label), echo: k.clean(o.Echo), prompt: k.clean(o.Prompt),
			recommended: o.Recommended, field: o.Field, num: num, zone: z, row: row, col: col,
		})
	}
	next := 0
	for i, o := range c.List {
		add(o, zoneList, i+1, -1, -1)
		next = i + 1
	}
	if len(c.Grid.Rows) > 0 || len(c.Grid.Columns) > 0 {
		m.grid = true
		m.cols = len(c.Grid.Columns)
		for _, h := range c.Grid.Columns {
			m.columns = append(m.columns, k.clean(h))
		}
		for r, row := range c.Grid.Rows {
			m.rowLabels = append(m.rowLabels, k.clean(row.Label))
			for col, cell := range row.Cells {
				if cell.ID != "" {
					add(cell, zoneGrid, r*m.cols+col+1, r, col)
				}
			}
		}
		next = len(c.Grid.Rows) * m.cols
	}
	for i, o := range c.Extra {
		add(o, zoneExtra, next+i+1, -1, -1)
	}
	m.def = defaultItem(m.items, c.Default)
	return m
}

// defaultItem is the item highlighted first: the one Default names, else the
// recommended one, else the first.
func defaultItem(items []item, id string) int {
	for i, it := range items {
		if id != "" && it.id == id {
			return i
		}
	}
	for i, it := range items {
		if it.recommended {
			return i
		}
	}
	return 0
}

// approval is a line of text being approved: every control, escape
// sequence and bidirectional character shown escaped, on one line.
func (k *Card) approval(s string) string {
	return sanitize.Line(safetext.Clean(s, safetext.Command()))
}

// detail is a details line, as the lines it shows: escaped as approval
// text, or, for a diff, cleaned by Strict with the escape option, so that
// every control, escape sequence, bidirectional and zero-width character is
// shown escaped and none is dropped silently, and each tab is expanded to
// stops of 8 cells.
func (k *Card) detail(s string, diff bool) []string {
	if !diff {
		return []string{k.approval(s)}
	}
	r := safetext.Strict()
	r.Escape = true
	var out []string
	for l := range strings.SplitSeq(safetext.Clean(s, r), "\n") {
		out = append(out, k.expandTabs(l))
	}
	return out
}

// expandTabs is s with each tab turned into the spaces that reach the next
// stop of 8 cells, counted from the start of s under the width method.
func (k *Card) expandTabs(s string) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	var b strings.Builder
	col := 0
	for i, part := range strings.Split(s, "\t") {
		if i > 0 {
			n := 8 - col%8
			b.WriteString(strings.Repeat(" ", n))
			col += n
		}
		b.WriteString(part)
		col += k.cfg.method.StringWidth(part)
	}
	return b.String()
}

// View is the card drawn at width cells: its rows, none wider than width,
// and the row and column of the cursor, which is the highlighted choice's,
// or the open field's. A width of 0 or less wraps and cuts nothing. Once the
// card is done it is the rows left in the scrollback, with the cursor at
// their end. It changes nothing.
func (k *Card) View(width int) (rows []string, row, col int) {
	if !k.done {
		return k.render(width)
	}
	rows = k.finalRows(width)
	if len(rows) == 0 {
		return rows, 0, 0
	}
	last := len(rows) - 1
	col = k.width(rows[last])
	if width > 0 {
		col = min(col, width-1)
	}
	return rows, last, col
}
