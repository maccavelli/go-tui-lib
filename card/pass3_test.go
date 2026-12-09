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

// cleanBreakGlyphEdge: a real break-space glyph, of the tier's own set, at the
// end or at the start of a row of text being approved moves the break
// earlier, so that it is never drawn where a break space would be (S11); the
// other tier's glyph breaks as any character does.
func cleanBreakGlyphEdge(t *testing.T) {
	for _, c := range []struct {
		name  string
		line  string
		width int
		g     glyph.Set
		want  []string
	}{
		{"ascii_end", "aaaa_bbbb", 5, glyph.ASCII(), []string{"aaa", "a_bbb", "b"}},
		{"ascii_start", "aaaa_x", 4, glyph.ASCII(), []string{"aaa", "a_x"}},
		{"unicode_end", "aaaa␣bbbb", 5, glyph.Unicode(), []string{"aaa", "a␣bbb", "b"}},
		{"unicode_start", "aaaa␣x", 4, glyph.Unicode(), []string{"aaa", "a␣x"}},
		{"unicode_tier_real_underscore", "aaaa_bbbb", 5, glyph.Unicode(), []string{"aaaa_", "bbbb"}},
		{"ascii_tier_real_open_box", "aaaa␣bbbb", 5, glyph.ASCII(), []string{"aaaa␣", "bbbb"}},
	} {
		k := mk(t, Content{Body: []string{c.line}, List: decision().List}, WithoutFrame(), WithGlyphs(c.g))
		rows, _, _ := k.View(c.width)
		if len(rows) < len(c.want) || !slices.Equal(rows[:len(c.want)], c.want) {
			t.Errorf("S11: %s: width %d draws %q, want %q first", c.name, c.width, rows, c.want)
		}
	}
}

// cleanBreakGlyphEscaped: where no break of a row is free of the real
// break-space glyph, the real glyph at the edge is drawn escaped, so a line
// with a space and a line with the glyph where that space is draw
// differently (S11, A3.10).
func cleanBreakGlyphEscaped(t *testing.T) {
	for _, c := range []struct {
		name         string
		glyph, escap string
		g            glyph.Set
	}{
		{"ascii", "_", `\x5f`, glyph.ASCII()},
		{"unicode", "␣", `␣`, glyph.Unicode()},
	} {
		space := strings.Repeat(c.glyph+"a", 5) + c.glyph + " " + c.glyph + "a" + c.glyph + "a"
		real := strings.Repeat(c.glyph+"a", 5) + c.glyph + c.glyph + c.glyph + "a" + c.glyph + "a"
		draw := func(line string) []string {
			k := mk(t, Content{Body: []string{line}, List: decision().List}, WithoutFrame(), WithGlyphs(c.g))
			rows, _, _ := k.View(11)
			return rows
		}
		a, b := draw(space), draw(real)
		if slices.Equal(a[:3], b[:3]) {
			t.Errorf("S11: %s: a space and the real glyph where it is draw the same: %q", c.name, a[:3])
		}
		if !strings.Contains(strings.Join(a[:3], "\n"), c.escap) || !strings.Contains(strings.Join(b[:3], "\n"), c.escap) {
			t.Errorf("S11: %s: the real edge glyph is not escaped as %s: %q and %q", c.name, c.escap, a[:3], b[:3])
		}
		for _, r := range append(a[:3:3], b[:3]...) {
			if w := k0(t).width(r); w > 11 {
				t.Errorf("S11: %s: the row %q is %d cells, over 11", c.name, r, w)
			}
		}
	}
}

// k0 is a card to measure with.
func k0(t *testing.T) *Card { return mk(t, decision()) }
