package card

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
	"github.com/maccavelli/go-tui-lib/v2/msgcat"
)

// openSgr is the SGR sequences of a row, colon forms included: its last
// one, whose parameters leave a style open unless they are empty or 0.
var openSgr = regexp.MustCompile("\x1b\\[([0-9:;]*)m")

// cleanRowsClosed: no row of the card, whatever part it is, leaves a kept
// SGR open: the header, the title's left and right, the subject, a label, the
// note and the hint (S4), the colon form of a colour included.
func cleanRowsClosed(t *testing.T) {
	c := decision()
	c.Kind, c.From = "\x1b[31mK", "\x1b[32mfrom"
	c.Subject, c.Note = "\x1b[33msubject", "\x1b[34mnote"
	c.List[0].Label = "\x1b[38:5:1mred"
	cat := msgcat.Table{MsgHintSkip: "\x1b[35mesc skip"}
	for _, w := range []int{40, 100} {
		k := mk(t, c, WithRules(keep()), WithCatalog(cat), WithHeader(func() string { return "\x1b[31mhdr" }))
		rows, _, _ := k.View(w)
		if !strings.Contains(strings.Join(rows, "\n"), "\x1b[38:5:1mred") {
			t.Fatalf("S4: the colon form was not kept, so the probe proves nothing: %q", rows)
		}
		for _, r := range rows {
			all := openSgr.FindAllStringSubmatch(r, -1)
			if len(all) == 0 {
				continue
			}
			if last := all[len(all)-1][1]; last != "" && last != "0" {
				t.Errorf("S4: width %d: the row %q leaves SGR %q open", w, r, last)
			}
		}
	}
}

// cleanBreakSpace: in text being approved, a space that falls at a row break
// is drawn as the glyph for it, at the end of the row or at the start of the
// next, in each tier; a break that is not at a space draws none (S10).
func cleanBreakSpace(t *testing.T) {
	const line = "rm -rf / home/x"
	for _, c := range []struct {
		name  string
		width int
		g     glyph.Set
		want  []string
	}{
		{"end_of_row", 9, glyph.Unicode(), []string{"rm -rf /␣", "home/x"}},
		{"end_of_row_ascii", 9, glyph.ASCII(), []string{"rm -rf /_", "home/x"}},
		{"start_of_row", 8, glyph.Unicode(), []string{"rm -rf /", "␣home/x"}},
		{"not_at_a_space", 12, glyph.Unicode(), []string{"rm -rf / hom", "e/x"}},
		{"fits", 20, glyph.Unicode(), []string{"rm -rf / home/x"}},
	} {
		k := mk(t, Content{Body: []string{line}, List: decision().List}, WithoutFrame(), WithGlyphs(c.g))
		rows, _, _ := k.View(c.width)
		if len(rows) < len(c.want) || !slices.Equal(rows[:len(c.want)], c.want) {
			t.Errorf("S10: %s: width %d draws %q, want %q first", c.name, c.width, rows, c.want)
		}
		// Details break the same way, under their two spaces.
		d := mk(t, Content{Details: []string{line}, List: decision().List}, WithoutFrame(), WithGlyphs(c.g))
		d.st.details = true
		drows, _, _ := d.View(c.width + 2)
		var want []string
		for _, w := range c.want {
			want = append(want, "  "+w)
		}
		if len(drows) < len(want) || !slices.Equal(drows[:len(want)], want) {
			t.Errorf("S10: %s: the details at width %d draw %q, want %q first", c.name, c.width+2, drows, want)
		}
	}
}
