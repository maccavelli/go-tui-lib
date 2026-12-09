package textwrap

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestWords: a string is cleaned and broken at each space into words one
// space apart.
func TestWords(t *testing.T) {
	for _, c := range []struct {
		name, in string
		want     []Word
	}{
		{"empty", "", nil},
		{"spaces_only", "   ", nil},
		{"two", "a  b ", []Word{{"a", 1}, {"b", 1}}},
		{"one", "word", []Word{{"word", 1}}},
		// A space and a mark that joins it are one grapheme cluster, so the
		// space is not a break (0023-MADR A5 item 7).
		{"joining_mark", "a \u0301c", []Word{{"a \u0301c", 1}}},
		{"cleaned", "a\x1b[2Jb", []Word{{"ab", 1}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Words(c.in); !slices.Equal(got, c.want) {
				t.Errorf("Words(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

// TestFlow holds the wrap rules: wrap at spaces, hang continuation rows,
// break a word wider than a row by grapheme cluster, never wider than the
// width, no row ends in a space.
func TestFlow(t *testing.T) {
	word := func(ws ...string) []Word {
		var out []Word
		for _, w := range ws {
			out = append(out, Word{w, 1})
		}
		return out
	}
	const family = "\U0001F468\u200D\U0001F469\u200D\U0001F467" // one cluster: two cells under GraphemeWidth, six under WcWidth
	for _, c := range []struct {
		name  string
		m     ansi.Method
		width int
		lead  string
		words []Word
		hang  int
		want  []string
	}{
		{"fits", ansi.WcWidth, 20, "", word("aa", "bb", "cc"), 2, []string{"aa bb cc"}},
		{"hang", ansi.WcWidth, 5, "", word("aa", "bb", "cc"), 2, []string{"aa bb", "  cc"}},
		{"long_word", ansi.WcWidth, 4, "", word("abcdefgh"), 2, []string{"abcd", "  ef", "  gh"}},
		{"zero_width", ansi.WcWidth, 0, "> ", word("a", "b"), 2, []string{"> a b"}},
		{"hang_is_width", ansi.WcWidth, 3, "", word("ab", "cd"), 3, []string{"ab", "cd"}},
		{"hang_over_width", ansi.WcWidth, 3, "", word("ab", "cd"), 5, []string{"ab", "cd"}},
		{"wide_clusters", ansi.WcWidth, 4, "", word("日本語"), 0, []string{"日本", "語"}},
		{"lead_too_wide", ansi.WcWidth, 4, "abcdef ", word("x"), 0, []string{"abcd", "ef", "x"}},
		{"lead_alone", ansi.WcWidth, 10, "ab  ", nil, 4, []string{"ab"}},
		{"width_1", ansi.WcWidth, 1, "", word("ab", "c"), 2, []string{"a", "b", "c"}},
		{"width_2", ansi.WcWidth, 2, "", word("abc", "d"), 1, []string{"ab", " c", " d"}},
		{"grapheme_method", ansi.GraphemeWidth, 4, "", word(family, family, family), 0, []string{family, family, family}},
		{"grapheme_method_pair", ansi.GraphemeWidth, 5, "", word(family, family), 0, []string{family + " " + family}},
		// A blank lead that fills the row gives way to the hang, even when the
		// first word starts with a zero-width cluster (a variation selector),
		// which fits the full row (the owner-ruled case of pass 3).
		{"blank_lead_zero_width_first", ansi.WcWidth, 2, "  ", Words("\uFE0Fab"), 2, []string{"\uFE0Fab"}},
		{"blank_lead_zero_width_first_hang", ansi.WcWidth, 3, "   ", Words("\uFE0Fab"), 1, []string{" \uFE0Fab"}},
		// A blank lead that fills the row gives way to the hang.
		{"blank_lead_fills_row", ansi.WcWidth, 4, "    ", word("x"), 2, []string{"  x"}},
		// A cluster wider than the room the hang leaves.
		{"cluster_wider_than_hang_room", ansi.WcWidth, 3, "", word("日本語"), 2, []string{"日", "本", "語"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Flow(c.m, c.width, c.lead, c.words, c.hang)
			if !slices.Equal(got, c.want) {
				t.Errorf("Flow = %q, want %q", got, c.want)
			}
			for _, row := range got {
				if c.width > 0 && c.m.StringWidth(row) > c.width {
					t.Errorf("row %q is wider than %d", row, c.width)
				}
				if strings.HasSuffix(row, " ") {
					t.Errorf("row %q ends in a space", row)
				}
			}
		})
	}
}

// TestPieces: a string is broken by grapheme cluster into a first piece and
// the rest; a cluster wider than its room is a piece of its own.
func TestPieces(t *testing.T) {
	for _, c := range []struct {
		name        string
		in          string
		first, rest int
		want        []string
	}{
		{"split", "abcdef", 2, 3, []string{"ab", "cde", "f"}},
		{"wide_cluster", "日本", 1, 1, []string{"日", "本"}},
		{"fits", "ab", 5, 5, []string{"ab"}},
		{"no_room_first", "ab", 0, 2, []string{"", "ab"}},
		{"first_under_rest", "abcde", 1, 3, []string{"a", "bcd", "e"}},
		// An escape sequence is one unbreakable unit of no width: it goes
		// with the text after it, and a trailing one with the last piece.
		{"sgr_whole", "\x1b[31mAAAA\x1b[0m", 2, 2, []string{"\x1b[31mAA", "AA\x1b[0m"}},
		{"osc8_whole", "\x1b]8;;https://e.com/a b\x07AAA\x1b]8;;\x07", 2, 2, []string{"\x1b]8;;https://e.com/a b\x07AA", "A\x1b]8;;\x07"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Pieces(ansi.WcWidth, c.in, c.first, c.rest); !slices.Equal(got, c.want) {
				t.Errorf("Pieces = %q, want %q", got, c.want)
			}
		})
	}
}
