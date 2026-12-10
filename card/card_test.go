package card

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
	"github.com/maccavelli/go-tui-lib/v2/msgcat"
	"github.com/maccavelli/go-tui-lib/v2/safetext"
	"github.com/maccavelli/go-tui-lib/v2/stream"
	"github.com/maccavelli/go-tui-lib/v2/tuitest"
)

var matrix = tuitest.Matrix{Widths: []int{24, 60, 100}}

// colours is the paint of the colour cases of the goldens.
var colours = Paint{Highlight: stream.Bold, Recommended: stream.Yellow, Muted: stream.Dim}

// decision is a list card: three offers, the second recommended, and an
// "Other…" that opens a required field.
func decision() Content {
	return Content{
		Kind: "Decision", Index: 1, Count: 4, From: "minion \u00b7 tests",
		Subject: "Which format should the report use?",
		List: []Offer{
			{ID: "json", Label: "Use a JSON file"},
			{ID: "md", Label: "Use a Markdown file", Recommended: true},
			{ID: "yaml", Label: "Use a YAML file"},
			{ID: "other", Label: "Other\u2026", Field: FieldRequired},
		},
	}
}

// permission is a grid card: two rows of four cells, a note, an extra
// choice.
func permission() Content {
	cells := func(verb string, f Field) []Offer {
		var out []Offer
		for _, s := range []string{"once", "session", "project", "everywhere"} {
			out = append(out, Offer{ID: verb + "-" + s, Echo: verb + " " + s, Field: f})
		}
		return out
	}
	return Content{
		Kind: "Permission", Index: 1, Count: 4, From: "minion \u00b7 tests",
		Subject: "Run command",
		Body:    []string{"git diff --cached --stat"},
		Grid: Grid{
			Columns: []string{"once", "session", "project", "everywhere"},
			Rows: []GridRow{
				{Label: "Allow", Cells: cells("allow", FieldNone)},
				{Label: "Reject", Cells: cells("reject", FieldOptional)},
			},
		},
		Note:    "\u201cAlways\u201d saves: git diff *",
		Extra:   []Offer{{ID: "all", Label: "Approve all 4 once"}},
		Default: "allow-once",
	}
}

func mk(t *testing.T, c Content, o ...Option) *Card {
	t.Helper()
	k, err := NewCard(c, o...)
	if err != nil {
		t.Fatalf("NewCard: %v", err)
	}
	return k
}

func text(k *Card, width int) string {
	rows, _, _ := k.View(width)
	return strings.Join(rows, "\n")
}

// golden draws the card across the matrix and holds it to its golden and
// to its width.
func golden(t *testing.T, name string, c Content, prep func(*Card), o ...Option) {
	t.Helper()
	tuitest.Golden(t, name, matrix, func(tc tuitest.Case) string {
		opts := append([]Option{WithGlyphs(tc.Glyphs())}, o...)
		if tc.Color {
			opts = append(opts, WithPaint(colours))
		}
		k := mk(t, c, opts...)
		if prep != nil {
			prep(k)
		}
		out := text(k, tc.Width)
		tuitest.Fits(t, out, tc.Width, ansi.WcWidth)
		if !tc.Color && strings.Contains(out, "\x1b") {
			t.Errorf("%s: an escape byte with no colour: %q", tc.Name(), out)
		}
		return out
	})
}

func TestNewCard(t *testing.T) {
	bad := func(name string, mutate func(*Content), want string) {
		t.Run(name, func(t *testing.T) {
			c := decision()
			mutate(&c)
			k, err := NewCard(c)
			if k != nil || !errors.Is(err, ErrContent) {
				t.Fatalf("%s: NewCard returned a card %t and %v; want ErrContent", name, k != nil, err)
			}
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error %q lacks %q", name, err, want)
			}
		})
	}
	if _, err := NewCard(decision()); err != nil {
		t.Fatalf("a valid card: %v", err)
	}
	bad("no_choices", func(c *Content) { *c = Content{Subject: "x"} }, "no choices")
	bad("no_choices_extra_only", func(c *Content) { *c = Content{Extra: []Offer{{ID: "a", Label: "A"}}} }, "no choices")
	bad("no_choices_empty_grid", func(c *Content) {
		*c = Content{Grid: Grid{Columns: []string{"a"}, Rows: []GridRow{{Cells: []Offer{{}}}}}}
	}, "no choices")
	bad("two_layouts", func(c *Content) {
		c.Grid = Grid{Columns: []string{"a"}, Rows: []GridRow{{Cells: []Offer{{ID: "g", Label: "G"}}}}}
	}, "both a list and a grid")
	bad("duplicate_id", func(c *Content) { c.List[2].ID = "json" }, `"json"`)
	bad("duplicate_id_extra", func(c *Content) { c.Extra = []Offer{{ID: "md", Label: "again"}} }, `"md"`)
	bad("duplicate_id_grid", func(c *Content) {
		*c = permission()
		c.Extra = []Offer{{ID: "allow-once", Label: "again"}}
	}, `"allow-once"`)
	bad("empty_offer_id", func(c *Content) { c.List[0].ID = "" }, "no ID or no label")
	bad("empty_offer_label", func(c *Content) { c.List[0].Label = "" }, "no ID or no label")
	bad("empty_offer_clean_label", func(c *Content) { c.List[0].Label = "\a\u200b" }, "no ID or no label")
	bad("empty_offer_blank_label", func(c *Content) { c.List[0].Label = "\t" }, "no ID or no label")
	bad("empty_offer_blank_label_spaces", func(c *Content) { c.Extra = []Offer{{ID: "x", Label: "   "}} }, "no ID or no label")
	bad("empty_extra", func(c *Content) { c.Extra = []Offer{{ID: "x"}} }, "no ID or no label")
	bad("two_recommended", func(c *Content) { c.List[0].Recommended = true }, "recommended")
	bad("unknown_default", func(c *Content) { c.Default = "nope" }, `"nope"`)
	bad("grid_shape", func(c *Content) {
		*c = permission()
		c.Grid.Rows[0].Cells = append(c.Grid.Rows[0].Cells, Offer{ID: "extra-cell"})
	}, "cells")
	bad("grid_shape_no_columns", func(c *Content) {
		*c = Content{Grid: Grid{Rows: []GridRow{{Cells: []Offer{{ID: "a", Label: "A"}}}}}}
	}, "cells")
	t.Run("missing_cells_ok", func(t *testing.T) {
		c := permission()
		c.Grid.Rows[0].Cells[1] = Offer{}
		c.Grid.Rows[1].Cells = c.Grid.Rows[1].Cells[:2]
		mk(t, c)
	})
	t.Run("a_failed_card_is_not_returned", func(t *testing.T) {
		k, err := NewCard(Content{})
		if k != nil || err == nil {
			t.Errorf("NewCard(Content{}) returned a card %t and %v", k != nil, err)
		}
	})
}

// layoutCases are the subtests of TestCardLayout.
var layoutCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"decision", layoutDecision},
	{"permission_grid", layoutPermissionGrid},
	{"permission_list", layoutPermissionList},
	{"grid_missing", layoutGridMissing},
	{"long", layoutLong},
	{"subject_bound", layoutSubjectBound},
	{"position", layoutPosition},
	{"no_title", layoutNoTitle},
	{"frameless_narrow", layoutFramelessNarrow},
	{"zero_width", layoutZeroWidth},
	{"frameless", layoutFrameless},
	{"header", layoutHeader},
	{"no_sgr", layoutNoSgr},
	{"colour", layoutColour},
	{"ascii_only", layoutAsciiOnly},
	{"wide", layoutWide},
	{"cell_note", layoutCellNote},
	{"cell_recommended", layoutCellRecommended},
	{"notes_stack", layoutNotesStack},
	{"empty_glyphs", layoutEmptyGlyphs},
	{"hint_numbers", layoutHintNumbers},
	{"hint_fits", layoutHintFits},
	{"details_bound", layoutDetailsBound},
	{"empty_id_missing", layoutEmptyIdMissing},
	{"sgr_wrap", layoutSgrWrap},
	{"details_count", layoutDetailsCount},
	{"cursor", layoutCursor},
	{"field_list", layoutFieldList},
	{"field_grid", layoutFieldGrid},
}

func TestCardLayout(t *testing.T) {
	for _, c := range layoutCases {
		t.Run(c.name, c.run)
	}
}

func layoutDecision(t *testing.T) {
	golden(t, "decision", decision(), nil)
}

func layoutPermissionGrid(t *testing.T) {
	golden(t, "permission_grid", permission(), nil)
}

func layoutPermissionList(t *testing.T) {
	// Where the grid does not fit, it stacks into one row per cell.
	k := mk(t, permission())
	rows, _, _ := k.View(40)
	if n := countPrefix(rows, "1", "2", "3", "4", "5", "6", "7", "8", "9"); n != 9 {
		t.Errorf("L3: %d numbered rows in %q, want 9: eight cells and the extra", n, rows)
	}
	if !strings.Contains(text(k, 40), "Allow \u00b7 once") {
		t.Errorf("L3: no \"Allow \u00b7 once\" in %q", rows)
	}
	golden(t, "permission_list", permission(), nil, WithoutFrame())
}

func layoutGridMissing(t *testing.T) {
	c := permission()
	for i := range c.Grid.Rows {
		c.Grid.Rows[i].Cells = c.Grid.Rows[i].Cells[:1] // only the once column
	}
	golden(t, "grid_missing", c, nil)
	out := text(mk(t, c), 100)
	if !strings.Contains(out, "5") || strings.Contains(out, "session") || strings.Contains(out, " 2 ") {
		t.Errorf("V10: the once column alone keeps the numbers 1 and 5: %q", out)
	}
}

func layoutLong(t *testing.T) {
	long := strings.Repeat("longword", 12)
	c := permission()
	c.Kind, c.From = "Permission needing a long look", "an asker with a very long name indeed \u00b7 tests"
	c.Subject = "Run " + long
	c.Grid.Columns = []string{"once" + long, "session", "project", "everywhere"}
	c.Grid.Rows[0].Label = "Allow " + long
	c.Note = "note " + long
	c.Extra = []Offer{{ID: "all", Label: "Approve all " + long}}
	golden(t, "long", c, nil)
}

func layoutSubjectBound(t *testing.T) {
	c := decision()
	c.Subject = strings.TrimSpace(strings.Repeat("word ", 80))
	k := mk(t, c, WithSubjectRows(3))
	rows, _, _ := k.View(60)
	if !strings.Contains(rows[4], "\u2026 ? for more") {
		t.Errorf("V13: no cut mark in %q", rows)
	}
	// The details' text is broken by cluster, so count words with the rows
	// run together.
	compact := func(s string) int {
		return strings.Count(strings.NewReplacer(" ", "", "\n", "", "│", "").Replace(s), "word")
	}
	before := compact(text(k, 60))
	if before >= 80 {
		t.Errorf("V13: the whole subject is drawn: %q", rows)
	}
	// With no details of its own, the whole text is the details.
	k.st.details = true
	if got := compact(text(k, 60)) - before; got != 80 {
		t.Errorf("V13: the details hold %d words, want the 80 of the subject", got)
	}
	golden(t, "subject_bound", c, nil, WithSubjectRows(3))
}

func layoutPosition(t *testing.T) {
	for _, c := range []struct {
		index, count int
		want         string
	}{{2, 4, "Decision \u00b7 2 of 4"}, {1, 1, ""}, {0, 4, ""}, {5, 4, ""}, {1, 0, ""}} {
		d := decision()
		d.Index, d.Count = c.index, c.count
		out := text(mk(t, d), 100)
		if c.want != "" && !strings.Contains(out, c.want) {
			t.Errorf("V16: %d of %d: no %q in %s", c.index, c.count, c.want, out)
		}
		if c.want == "" && strings.Contains(out, " of ") {
			t.Errorf("V16: %d of %d draws a place: %s", c.index, c.count, out)
		}
	}
}

func layoutNoTitle(t *testing.T) {
	d := decision()
	d.Kind, d.Index, d.Count, d.From = "", 0, 0, ""
	rows, _, _ := mk(t, d).View(60)
	if !strings.Contains(rows[1], "Which format") {
		t.Errorf("V17: row 1 is %q, want the subject straight under the frame", rows[1])
	}
}

func layoutFramelessNarrow(t *testing.T) {
	d := decision()
	for _, c := range []struct {
		width int
		frame bool
	}{{MinFrameWidth - 1, false}, {MinFrameWidth, true}} {
		out := text(mk(t, d), c.width)
		if got := strings.Contains(out, "\u256d"); got != c.frame {
			t.Errorf("L5: width %d: a frame is %v, want %v", c.width, got, c.frame)
		}
		tuitest.Fits(t, out, c.width, ansi.WcWidth)
	}
}

func layoutZeroWidth(t *testing.T) {
	for _, w := range []int{0, -3} {
		c := permission()
		c.Subject = strings.Repeat("word ", 30)
		out := text(mk(t, c, WithHeader(func() string { return "header" })), w)
		if strings.Contains(out, "\u256d") {
			t.Errorf("L6: width %d draws a frame", w)
		}
		if !strings.Contains(out, strings.TrimSpace(c.Subject)) {
			t.Errorf("L6: width %d wraps the subject: %s", w, out)
		}
	}
}

func layoutFrameless(t *testing.T) {
	golden(t, "frameless", permission(), nil, WithoutFrame())
	out := text(mk(t, decision(), WithoutFrame()), 60)
	for _, r := range []string{"\u256d", "\u2502", "\u256f", "\u2570"} {
		if strings.Contains(out, r) {
			t.Errorf("L8: a border glyph %q in %s", r, out)
		}
	}
}

func layoutHeader(t *testing.T) {
	long := "\u23f8 Agent paused \u00b7 4 prompts need you \u25cf \u25cb \u25cb \u25cb and a very long tail \x1b[31mred"
	k := mk(t, decision(), WithHeader(func() string { return long }))
	rows, _, _ := k.View(40)
	if len(rows) < 2 || ansi.StringWidth(rows[0]) > 40 || !strings.HasPrefix(rows[1], "\u256d") {
		t.Fatalf("L10: the header is not one row above the frame: %q", rows)
	}
	if strings.Contains(rows[0], "\x1b") || !strings.HasSuffix(rows[0], "\u2026") {
		t.Errorf("L10: the header is %q: want it cleaned and cut with an ellipsis", rows[0])
	}
	golden(t, "header", decision(), nil, WithHeader(func() string { return "\u23f8 Agent paused" }))
}

func layoutNoSgr(t *testing.T) {
	for _, c := range []Content{decision(), permission()} {
		if out := text(mk(t, c), 80); strings.Contains(out, "\x1b") {
			t.Errorf("A1: the zero Paint wrote an escape: %q", out)
		}
	}
}

func layoutColour(t *testing.T) {
	out := text(mk(t, decision(), WithPaint(colours)), 80)
	for _, want := range []string{"\x1b[1m", "\x1b[33m", "\x1b[2m"} {
		if !strings.Contains(out, want) {
			t.Errorf("A2: no %q in %q", want, out)
		}
	}
	// Nothing else is styled: the subject is plain.
	if !strings.Contains(out, "│ Which format should the report use?") {
		t.Errorf("A2: the subject is styled: %q", out)
	}
}

func layoutAsciiOnly(t *testing.T) {
	for _, c := range []Content{decision(), permission()} {
		c.From = "minion - tests"
		c.Note = "Always saves: git diff *"
		c.List = append([]Offer(nil), c.List...)
		for i := range c.List {
			c.List[i].Label = strings.ReplaceAll(c.List[i].Label, "\u2026", "...")
		}
		for _, w := range []int{24, 60, 100} {
			k := mk(t, c, WithGlyphs(glyph.ASCII()))
			for _, d := range []bool{false, true} {
				k.st.details = d
				for _, b := range []byte(text(k, w)) {
					if b >= 0x80 {
						t.Fatalf("A3: a non-ASCII byte %#x at width %d in %s", b, w, text(k, w))
					}
				}
			}
		}
	}
}

func layoutWide(t *testing.T) {
	c := decision()
	c.Subject = "\u65e5\u672c\u8a9e\u306e\u30d5\u30a1\u30a4\u30eb\u3092\u9078\u3093\u3067\u304f\u3060\u3055\u3044 \U0001F468\u200D\U0001F469\u200D\U0001F467 family"
	c.List[0].Label = "\u65e5\u672c\u8a9e \U0001F468\u200D\U0001F469\u200D\U0001F467 of the day"
	for _, m := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		for _, w := range []int{24, 31, 60} {
			tuitest.Fits(t, text(mk(t, c, WithMethod(m)), w), w, m)
		}
	}
	golden(t, "wide", c, nil)
}

func layoutCellNote(t *testing.T) {
	c := permission()
	c.Grid.Rows[1].Cells[0].Label = "(hides the tool)"
	c.Extra = nil
	out := text(mk(t, c), 100)
	if !strings.Contains(out, "5\u2020") || !strings.Contains(out, "\u2020 (hides the tool)") {
		t.Errorf("C1: no footnote mark on the cell and line under the grid: %s", out)
	}
	golden(t, "cell_note", c, nil)
}

func layoutCellRecommended(t *testing.T) {
	c := permission()
	c.Grid.Rows[0].Cells[0].Recommended = true
	out := text(mk(t, c), 100)
	if !strings.Contains(out, "1\u2605") || !strings.Contains(out, "Allow \u00b7 once (\u2605 recommended)") {
		t.Errorf("C2: no recommended mark on the cell and line under the grid: %s", out)
	}
	golden(t, "cell_recommended", c, nil)
}

func layoutNotesStack(t *testing.T) {
	c := permission()
	c.Grid.Rows[0].Cells[0].Recommended = true
	c.Grid.Rows[1].Cells[0].Label = "(hides the tool)"
	out := text(mk(t, c), 100)
	if strings.Contains(out, "once  session") {
		t.Errorf("C3: two notes left the grid unstacked: %s", out)
	}
	if !strings.Contains(out, "Reject \u00b7 once (hides the tool)") || !strings.Contains(out, "Allow \u00b7 once (\u2605 recommended)") {
		t.Errorf("C3: the stacked rows lack the notes: %s", out)
	}
	golden(t, "notes_stack", c, nil)
}

func layoutEmptyGlyphs(t *testing.T) {
	want := text(mk(t, decision(), WithGlyphs(glyph.Unicode())), 60)
	for name, set := range map[string]glyph.Set{"zero": {}, "partial": func() glyph.Set {
		g := glyph.Unicode()
		g.Focus, g.Recommended, g.Rounded = "", "", glyph.Border{}
		return g
	}()} {
		if got := text(mk(t, decision(), WithGlyphs(set)), 60); got != want {
			t.Errorf("A9: %s set:\n%s\nwant the Unicode set's:\n%s", name, got, want)
		}
	}
	// A set of ASCII fields with an empty one is filled from the ASCII set.
	a := glyph.ASCII()
	a.Focus = ""
	wantA := text(mk(t, decision(), WithGlyphs(glyph.ASCII())), 60)
	if got := text(mk(t, decision(), WithGlyphs(a)), 60); got != wantA || strings.Contains(got, "\u25b8") {
		t.Errorf("A9: an ASCII set with no Focus:\n%s\nwant the ASCII set's:\n%s", got, wantA)
	}
}

func layoutHintNumbers(t *testing.T) {
	hint := func(c Content) string {
		rows, _, _ := mk(t, c).View(200)
		return rows[len(rows)-2]
	}
	once := permission()
	for i := range once.Grid.Rows {
		once.Grid.Rows[i].Cells = once.Grid.Rows[i].Cells[:1]
	}
	for _, c := range []struct {
		name string
		c    Content
		want string
	}{
		{"once_column", once, "1 5 9 pick"},
		{"full_grid", permission(), "1-9 pick"},
	} {
		if got := hint(c.c); !strings.Contains(got, c.want) {
			t.Errorf("K20: %s: hint %q lacks %q", c.name, got, c.want)
		}
	}
	allow := permission()
	allow.Grid.Rows = allow.Grid.Rows[:1]
	allow.Extra = nil
	if got := hint(allow); !strings.Contains(got, "1-4 pick") {
		t.Errorf("K20: one row: hint %q lacks 1-4", got)
	}
	five := decision()
	five.List = append(five.List, Offer{ID: "e", Label: "E"})
	if got := hint(five); !strings.Contains(got, "1-5 pick") {
		t.Errorf("K20: five offers: hint %q lacks 1-5", got)
	}
	ten := Content{}
	for i := range 11 {
		ten.List = append(ten.List, Offer{ID: strings.Repeat("x", i+1), Label: "offer"})
	}
	if got := hint(ten); !strings.Contains(got, "1-9 pick") || strings.Contains(got, "10") {
		t.Errorf("V9: eleven offers: hint %q", got)
	}
}

func layoutHintFits(t *testing.T) {
	k := mk(t, permission())
	for _, w := range []int{30, 40, 60, 80} {
		rows, _, _ := k.View(w)
		hint := ansi.Strip(rows[len(rows)-2])
		if ansi.StringWidth(rows[len(rows)-2]) > w {
			t.Errorf("the hint is wider than %d: %q", w, hint)
		}
	}
	rows, _, _ := k.View(40)
	if h := rows[len(rows)-2]; !strings.Contains(h, "move") || strings.Contains(h, "skip") || strings.Contains(h, "…") {
		t.Errorf("the hint drops items from the right: %q", h)
	}
}

func layoutDetailsBound(t *testing.T) {
	c := permission()
	for i := range 40 {
		c.Details = append(c.Details, "detail line "+strings.Repeat("x", i%3))
	}
	k := mk(t, c, WithDetailRows(5))
	if strings.Contains(text(k, 80), "detail line") {
		t.Fatal("L9: the details are drawn before ? shows them")
	}
	k.st.details = true
	out := text(k, 80)
	if got := strings.Count(out, "detail line"); got != 4 {
		t.Errorf("L9: %d detail rows drawn, want 4 and the count of the rest:\n%s", got, out)
	}
	if !strings.Contains(out, "\u2026 36 more lines") {
		t.Errorf("L9: no \"\u2026 36 more lines\" in\n%s", out)
	}
	a := mk(t, c, WithDetailRows(5), WithGlyphs(glyph.ASCII()))
	a.st.details = true
	if !strings.Contains(text(a, 80), "~ 36 more lines") {
		t.Errorf("L9: the ASCII count line: %s", text(a, 80))
	}
	k2 := mk(t, c)
	k2.st.details = true
	if got := strings.Count(text(k2, 80), "detail line"); got != DefaultDetailRows-1 {
		t.Errorf("L9: default bound: %d detail rows, want %d", got, DefaultDetailRows-1)
	}
}

func layoutEmptyIdMissing(t *testing.T) {
	c := permission()
	c.Grid.Rows[1].Cells[2] = Offer{Label: "Never"} // a label, no ID: a missing cell
	out := text(mk(t, c), 100)
	if strings.Contains(out, "Never") {
		t.Errorf("I2: the labelled cell with no ID is drawn: %s", out)
	}
	if strings.Contains(out, "7") {
		t.Errorf("I2: the missing cell's number 7 is used: %s", out)
	}
	if !strings.Contains(out, "8") {
		t.Errorf("I2: the cell after the gap lost its number 8: %s", out)
	}
}

func layoutCursor(t *testing.T) {
	k := mk(t, decision(), WithoutFrame())
	k.st.hl = 2
	rows, row, col := k.View(60)
	if !strings.HasPrefix(rows[row], "\u25b83") || col != 0 {
		t.Errorf("the cursor is at %d,%d on %q; want the highlighted choice", row, col, rows[row])
	}
	f := mk(t, decision())
	f.st.hl = 2
	rows, row, col = f.View(60)
	if !strings.HasPrefix(rows[row], "\u2502 \u25b83") || col != 2 {
		t.Errorf("framed: the cursor is at %d,%d on %q", row, col, rows[row])
	}
}

func layoutFieldList(t *testing.T) {
	k := mk(t, decision(), WithoutFrame())
	openField(k, 3, "my text")
	rows, row, col := k.View(60)
	if rows[row] != "Other\u2026: my text" || col != 15 {
		t.Errorf("F1: the field row is %q, cursor %d,%d", rows[row], row, col)
	}
	if !strings.Contains(rows[len(rows)-1], "enter submit") || !strings.Contains(rows[len(rows)-1], "esc back") {
		t.Errorf("F1: the hint in a field: %q", rows[len(rows)-1])
	}
	k.lines["other"].Insert(strings.Repeat("0123456789", 6))
	if rows, row, _ := k.View(30); ansi.StringWidth(rows[row]) > 30 || !strings.HasSuffix(rows[row], "6789") {
		t.Errorf("a long field text: %q", rows[row])
	}
}

func layoutFieldGrid(t *testing.T) {
	k := mk(t, permission(), WithoutFrame())
	openField(k, 5, "because")
	rows, row, _ := k.View(100)
	if rows[row] != "why? (enter to skip): because" {
		t.Errorf("F2: the reason row is %q", rows[row])
	}
	if !strings.Contains(strings.Join(rows[:row], "\n"), "Reject") {
		t.Errorf("F2: the field does not follow the grid: %q", rows)
	}
}

// countPrefix is how many rows, trimmed of a leading marker and frame,
// begin with one of the prefixes.
func countPrefix(rows []string, prefixes ...string) int {
	n := 0
	for _, r := range rows {
		r = strings.TrimLeft(strings.TrimPrefix(strings.TrimPrefix(r, "\u2502"), " "), " \u25b8")
		for _, p := range prefixes {
			if strings.HasPrefix(r, p+" ") {
				n++
				break
			}
		}
	}
	return n
}

// payload holds, in order, a bidirectional override, a zero-width space, a
// bell, and an escape sequence.
const payload = "a\u202eb\u200bc\x07d\x1b[2Je"

// cleanCases are the subtests of TestCardClean.
var cleanCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"body_payload", cleanBodyPayload},
	{"approval_text_in_body", cleanApprovalTextInBody},
	{"labels", cleanLabels},
	{"sgr", cleanSgr},
	{"details_rules", cleanDetailsRules},
	{"diff_tabs", cleanDiffTabs},
	{"raw_ids", cleanRawIds},
	{"floor", cleanFloor},
	{"diff_visible", cleanDiffVisible},
	{"sgr_reset", cleanSgrReset},
	{"link_schemes", cleanLinkSchemes},
	{"approval_spaces", cleanApprovalSpaces},
	{"rows_closed", cleanRowsClosed},
	{"break_space", cleanBreakSpace},
	{"break_glyph_edge", cleanBreakGlyphEdge},
	{"break_glyph_escaped", cleanBreakGlyphEscaped},
}

func TestCardClean(t *testing.T) {
	for _, c := range cleanCases {
		t.Run(c.name, c.run)
	}
}

func cleanBodyPayload(t *testing.T) {
	c := decision()
	c.Body = []string{payload}
	out := text(mk(t, c), 100)
	for _, want := range []string{`\u202e`, `\u200b`, `\a`, `\x1b[2J`} {
		if !strings.Contains(out, want) {
			t.Errorf("V18: %q is not shown escaped in %q", want, out)
		}
	}
	if strings.ContainsAny(out, "\x1b\x07\u202e\u200b") {
		t.Errorf("V18: a raw control in %q", out)
	}
	golden(t, "body_payload", c, nil)
}

func cleanApprovalTextInBody(t *testing.T) {
	c := decision()
	c.Subject, c.Body = payload, []string{payload}
	rows, _, _ := mk(t, c).View(100)
	out := strings.Join(rows, "\n")
	if !strings.Contains(out, `\x1b[2J`) || strings.Count(out, "c") < 2 {
		t.Fatalf("U1: the payload is not escaped in the body: %s", out)
	}
	flat := ansi.Strip(rows[2])
	if strings.Contains(flat, `\x1b`) || strings.Contains(flat, `\u202e`) {
		t.Errorf("U1: the subject shows the escapes the body shows: %q", rows[2])
	}
	golden(t, "approval_text_in_body", c, nil)
}

func cleanLabels(t *testing.T) {
	c := decision()
	c.Kind, c.From = "Perm\x1b[2Jission", "a\u202eb"
	c.Subject = "Run\nthis\tnow"
	c.List[0].Label = "Use \x1b[31mred\x1b[0m"
	c.Note = "n\x1b]0;title\x07ote"
	out := text(mk(t, c, WithGlyphs(glyph.ASCII())), 100)
	if strings.ContainsAny(out, "\x1b\x07\u202e\t") || !strings.Contains(out, "Run this now") {
		t.Errorf("V14: labels are not cleaned: %q", out)
	}
	if !strings.Contains(out, "^") {
		t.Errorf("V14: a removed sequence leaves no mark: %q", out)
	}
}

func cleanSgr(t *testing.T) {
	c := decision()
	c.List[0].Label = "Use \x1b[31mred\x1b[0m"
	c.Body = []string{"echo \x1b[31mred"}
	c.Details = []string{"- old \x1b[31mline", "+ new"}
	c.Diff = true
	k := mk(t, c)
	k.st.details = true
	out := text(k, 100)
	if strings.Contains(out, "\x1b") {
		t.Errorf("V15: SGR kept by default: %q", out)
	}
	if !strings.Contains(out, `echo \x1b[31mred`) {
		t.Errorf("V15: SGR in the body is not shown escaped: %s", out)
	}
	keep := mk(t, c, WithRules(safetext.Rules{Flatten: true, KeepSGR: true}))
	if out := text(keep, 100); !strings.Contains(out, "Use \x1b[31mred\x1b[0m") {
		t.Errorf("V15: KeepSGR did not keep a label's SGR: %q", out)
	}
	keep.st.details = true
	if out := text(keep, 100); strings.Count(out, "\x1b[31m") != 1 {
		t.Errorf("V15: WithRules reached the body or the details: %q", out)
	}
}

func cleanDetailsRules(t *testing.T) {
	lines := []string{"a\tb", "x\x1b[2Jy", "p\u202eq"}
	plain := mk(t, Content{List: decision().List, Details: lines})
	plain.st.details = true
	out := text(plain, 100)
	for _, want := range []string{`a\tb`, `x\x1b[2Jy`, `p\u202eq`} {
		if !strings.Contains(out, want) {
			t.Errorf("V19: without Diff, %q is not shown escaped: %s", want, out)
		}
	}
	diff := mk(t, Content{List: decision().List, Details: lines, Diff: true})
	diff.st.details = true
	out = text(diff, 100)
	if strings.Contains(out, `\t`) || strings.Contains(out, "\t") {
		t.Errorf("V19: with Diff, tabs are not handled by Strict: %q", out)
	}
	if !strings.Contains(out, `x\x1b[2Jy`) || !strings.Contains(out, `p\u202eq`) {
		t.Errorf("V19: with Diff, a removed sequence or control is not shown: %q", out)
	}
}

func cleanDiffTabs(t *testing.T) {
	c := Content{List: decision().List, Diff: true, Details: []string{"a\tb", "\t\tc", "12345678\td", "\u65e5\te"}}
	k := mk(t, c, WithoutFrame())
	k.st.details = true
	out := text(k, 100)
	for _, want := range []string{
		"  a" + strings.Repeat(" ", 7) + "b",
		"  " + strings.Repeat(" ", 16) + "c",
		"  12345678" + strings.Repeat(" ", 8) + "d",
		"  \u65e5" + strings.Repeat(" ", 6) + "e",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("V20: no %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "\t") {
		t.Errorf("V20: a raw tab is left in %q", out)
	}
}

func cleanRawIds(t *testing.T) {
	c := decision()
	c.List[0].ID = "a b\x1b[2J"
	k := mk(t, c)
	if k.m.items[0].id != "a b\x1b[2J" || strings.Contains(text(k, 100), "a b") {
		t.Errorf("I1: the ID is cleaned or drawn: %q", k.m.items[0].id)
	}
}

func TestCardCatalog(t *testing.T) {
	table := msgcat.Table{
		MsgPlace:          "%d sur %d",
		MsgRecommended:    "(%s conseille)",
		MsgMore:           "? voir plus",
		MsgDetailsMore:    "%[1]s %[2]d lignes",
		MsgPromptRequired: "%s> ",
		MsgPromptOptional: "pourquoi? ",
		MsgHintMove:       "%s bouger",
		MsgHintPick:       "%s choisir",
		MsgHintSelect:     "entree choisir",
		MsgHintNext:       "tab suivant",
		MsgHintDetails:    "? infos",
		MsgHintSkip:       "esc passer",
		MsgHintSubmit:     "entree valider",
		MsgHintBack:       "esc retour",
		MsgEcho:           "%[1]s - %[2]s",
		MsgCanceled:       "annule",
		MsgTypedPrompt:    "choix (%s) : ",
		MsgTypedNotAnswer: "pas un choix",
		MsgTypedNoDetails: "pas de details",
		MsgTypedNext:      "suivant",
		MsgTypedPrevious:  "precedent",
		MsgTypedSkip:      "passer",
	}
	if err := msgcat.Check(Messages(), table); err != nil {
		t.Fatalf("the test's table: %v", err)
	}
	if len(table) != len(Messages()) {
		t.Fatalf("the test's table has %d words, Messages %d", len(table), len(Messages()))
	}
	c := decision()
	c.Subject = strings.Repeat("word ", 200)
	c.Details = []string{"d1", "d2", "d3", "d4"}
	k := mk(t, c, WithCatalog(table), WithDetailRows(2), WithSubjectRows(2))
	k.st.details = true
	out := text(k, 200)
	for _, want := range []string{"1 sur 4", "conseille)", "? voir plus", "lignes", "bouger", "choisir", "entree choisir", "tab suivant", "? infos", "esc passer"} {
		if !strings.Contains(out, want) {
			t.Errorf("A8: no %q in\n%s", want, out)
		}
	}
	for _, def := range []string{"of 4", "recommended", "for more", "more lines", "move", "pick", "enter select", "tab next", "? details", "esc skip"} {
		if strings.Contains(out, def) {
			t.Errorf("A8: the default %q is written in the code: %s", def, out)
		}
	}
	openField(k, 3, "t")
	out = text(k, 200)
	for _, want := range []string{"Other\u2026> t", "entree valider", "esc retour"} {
		if !strings.Contains(out, want) {
			t.Errorf("A8: no %q in\n%s", want, out)
		}
	}
	p := mk(t, permission(), WithCatalog(table))
	openField(p, 5, "")
	if out := text(p, 200); !strings.Contains(out, "pourquoi? ") {
		t.Errorf("A8: the optional prompt: %s", out)
	}
	// The words of Typed are the catalogue's too, and none of the English
	// defaults is written under it.
	withDetails := decision()
	withDetails.Details = []string{"d1"}
	full := "choix (1-4, ?, suivant, precedent, passer) : "
	r := newTypedRun(t, withDetails, 200, WithCatalog(table))
	if !strings.HasSuffix(r.out.String(), full) {
		t.Errorf("A8: Typed's prompt is not the catalogue's: %q", r.out.String())
	}
	if w := r.line("zzz"); w != "pas un choix\n"+full {
		t.Errorf("A8: Typed's not an answer: %q", w)
	}
	typed := r.out.String()
	n := newTypedRun(t, decision(), 200, WithCatalog(table))
	if w := n.line("?"); w != "pas de details\nchoix (1-4, suivant, precedent, passer) : " {
		t.Errorf("A8: Typed's no details: %q", w)
	}
	for line, kind := range map[string]CardEventKind{"suivant": CardNext, "precedent": CardPrevious, "passer": CardSkip} {
		n.kinds = nil
		n.line(line)
		if len(n.kinds) != 1 || n.kinds[0] != kind {
			t.Errorf("A8: Typed's word %q gave %v, want %v", line, n.kinds, kind)
		}
	}
	typed += n.out.String()
	o := newTypedRun(t, permission(), 200, WithCatalog(table))
	if w := o.line("5"); w != "pourquoi? " {
		t.Errorf("A8: Typed's optional prompt: %q", w)
	}
	typed += o.out.String()
	for _, def := range []string{"not an answer", "answer (", "no details", "next", "prev", "skip", "enter to skip", "recommended"} {
		if strings.Contains(typed, def) {
			t.Errorf("A8: the default %q is written by Typed under a catalogue: %s", def, typed)
		}
	}
	// A catalogue's text is cleaned.
	dirty := msgcat.Table{MsgHintSkip: "\x1b[31mesc passer\a"}
	if out := text(mk(t, decision(), WithCatalog(dirty)), 200); strings.ContainsAny(out, "\x1b\a") || !strings.Contains(out, "esc passer") {
		t.Errorf("A8: the catalogue's text is not cleaned: %q", out)
	}
}
