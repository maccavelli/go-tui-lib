package card

import (
	"errors"
	"fmt"
	"strings"

	"github.com/maccavelli/go-tui-lib/v2/internal/enum"
)

// pkgName is the package's name, as its enums' errors give it.
const pkgName = "card"

// ErrContent is wrapped by what NewCard, NewTyped and Update return for
// content no person could answer: no choices, two layouts, an offer with no ID
// or no label, a duplicate ID, two recommended offers, a Default that names
// no offer, or a grid of the wrong shape; and by what Finish returns for an
// ID or text no offer takes. Test for it with errors.Is.
var ErrContent = errors.New("card: invalid content")

// Field says whether choosing an offer opens a one-line text field.
type Field uint8

const (
	// FieldNone opens no field. The zero value.
	FieldNone Field = iota
	// FieldRequired opens a field that must hold text before the offer is
	// chosen: "Other…".
	FieldRequired
	// FieldOptional opens a field that may be left empty: a reason.
	FieldOptional
)

var fieldNames = enum.Names[Field]{
	Pkg: pkgName, Type: "Field",
	Tokens: []string{"none", "required", "optional"},
}

// String is the field's token.
func (f Field) String() string { return fieldNames.String(f) }

// MarshalText is the field's token. A value with no token is an error.
func (f Field) MarshalText() ([]byte, error) { return fieldNames.Marshal(f) }

// UnmarshalText reads a token MarshalText wrote, exactly, case included.
func (f *Field) UnmarshalText(b []byte) error { return fieldNames.Unmarshal(b, f) }

// Content is what a card shows and asks. A card is a list card (List) or a
// grid card (Grid), never both; Extra follows either.
type Content struct {
	// Kind is the title's left word: "Permission", "Decision".
	Kind string
	// Index is this prompt's place, from 1, drawn with Count: "1 of 4".
	Index int
	// Count is the prompts waiting; at most 1 draws no place and turns Tab
	// off.
	Count int
	// From is the title's right part: "minion · tests".
	From string
	// Subject is a short label for what is asked: "Run command". The text
	// being approved goes in Body, where it is shown escaped.
	Subject string
	// Body is the lines under the subject: the command. Each is shown with
	// every control, escape sequence and bidirectional character escaped, on
	// one line, so what is approved is what runs. A line too long for a row is
	// broken by cluster, and a space where it breaks is drawn as the glyph
	// set's Space.
	Body []string
	// Details is the block that ? toggles: the full command, a diff.
	Details []string
	// Diff says Details is a diff: its tabs are expanded to stops of 8
	// cells, and its lines are cleaned by safetext.Strict with its Escape
	// option instead of safetext.Command: tabs and line breaks kept, and
	// every control, escape sequence, bidirectional and zero-width
	// character shown escaped, none dropped.
	Diff bool
	// List is a list card's choices, in the host's order.
	List []Offer
	// Grid is a grid card's choices.
	Grid Grid
	// Note is a line under the choices: "“Always” saves: …".
	Note string
	// Extra is the host's further choices, after the rest: "Approve all 4
	// once".
	Extra []Offer
	// Default is the ID of the offer highlighted first; "" is the
	// recommended one, else the first.
	Default string
}

// Offer is one choice.
type Offer struct {
	// ID is the host's. It is compared and returned as given, and never
	// drawn. In a Grid, an empty ID marks a missing cell.
	ID string
	// Label is what the offer says: "Use a JSON file", "Other…". In a Grid
	// it is a note on the cell, an addition to its row and column; it may be
	// empty there.
	Label string
	// Echo is the answer in words, left in the scrollback; Label when empty.
	Echo string
	// Recommended marks the offer the host advises. At most one offer is.
	Recommended bool
	// Field says whether choosing the offer opens a text field.
	Field Field
	// Prompt is the field's prompt; the catalogue's when empty.
	Prompt string
}

// Grid is a grid card's choices: rows of cells under column heads.
type Grid struct {
	// Columns are the heads: "once", "session", "project", "everywhere".
	Columns []string
	// Rows are the rows: "Allow", "Reject".
	Rows []GridRow
}

// GridRow is one row of a Grid.
type GridRow struct {
	// Label heads the row.
	Label string
	// Cells are the row's offers, by column. A cell with an empty ID is a
	// missing cell: it is not drawn, the cursor skips it, and its number
	// stays unused. A row has at most as many cells as the grid has columns.
	Cells []Offer
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrContent, fmt.Sprintf(format, args...))
}

// validate is the first thing wrong with c, or nil. clean is how a label is
// cleaned, so an offer whose label cleans to nothing is refused.
func validate(c Content, clean func(string) string) error {
	if len(c.List) > 0 && (len(c.Grid.Rows) > 0 || len(c.Grid.Columns) > 0) {
		return invalid("both a list and a grid")
	}
	for i, r := range c.Grid.Rows {
		if len(r.Cells) > len(c.Grid.Columns) {
			return invalid("grid row %d has %d cells and the grid %d columns", i+1, len(r.Cells), len(c.Grid.Columns))
		}
	}
	var offers []Offer
	n := len(c.List)
	offers = append(offers, c.List...)
	for _, r := range c.Grid.Rows {
		for _, cell := range r.Cells {
			if cell.ID != "" {
				offers = append(offers, cell)
				n++
			}
		}
	}
	if n == 0 {
		return invalid("no choices")
	}
	for _, o := range append(append([]Offer(nil), c.List...), c.Extra...) {
		if o.ID == "" || strings.TrimSpace(clean(o.Label)) == "" {
			return invalid("an offer has no ID or no label")
		}
	}
	offers = append(offers, c.Extra...)
	seen := map[string]bool{}
	recommended := 0
	for _, o := range offers {
		if seen[o.ID] {
			return invalid("two offers have the ID %q", o.ID)
		}
		seen[o.ID] = true
		if o.Recommended {
			recommended++
		}
	}
	if recommended > 1 {
		return invalid("%d offers are recommended", recommended)
	}
	if c.Default != "" && !seen[c.Default] {
		return invalid("the default %q names no offer", c.Default)
	}
	return nil
}
