package card

import (
	"strings"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
)

// Dots is one glyph for each prompt of a batch, a space apart, for the host's
// header (WithHeader): the glyph set's Running for the current prompt, Done
// for each answered one, Pending for the rest: "● ○ ○ ○", and "* - - -" in
// ASCII. answered says, for each prompt, whether it is answered; current is
// the prompt being asked, counted from 0, and one outside answered marks no
// prompt as the current. The current prompt is drawn Running whether or not
// it is answered. A field of g that is empty is filled as WithGlyphs fills
// it: from the matching tier.
func Dots(answered []bool, current int, g glyph.Set) string {
	g = fillGlyphs(g)
	marks := make([]string, len(answered))
	for i, done := range answered {
		switch {
		case i == current:
			marks[i] = g.Running
		case done:
			marks[i] = g.Done
		default:
			marks[i] = g.Pending
		}
	}
	return strings.Join(marks, " ")
}
