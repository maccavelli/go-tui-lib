// Package textwrap wraps display text in cells: the one wrapping that ask
// and card share (docs/decisions/0032-MADR-interactive-prompt-cards-for-line-mode-clis.md
// D1). It was ask's own, moved here unchanged. Words cleans a string into
// words, Flow lays words out in rows no wider than a width, and Pieces
// breaks a word wider than a row by grapheme cluster.
//
// Stability: internal.
package textwrap

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/internal/sanitize"
)

// Word is one word or answer, and the cells that separate it from the one
// before it on a row.
type Word struct {
	S   string
	Sep int
}

// Words is s cleaned, as tokens one space apart: broken at each grapheme
// cluster that is a space alone, so a space and a mark that joins it stay
// one cluster, inside a word (0023-MADR A5 item 7).
func Words(s string) []Word {
	var toks []Word
	var w strings.Builder
	end := func() {
		if w.Len() > 0 {
			toks = append(toks, Word{S: w.String(), Sep: 1})
			w.Reset()
		}
	}
	for rest := sanitize.Line(s); rest != ""; {
		c, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		rest = rest[len(c):]
		if c == " " {
			end()
			continue
		}
		w.WriteString(c)
	}
	end()
	return toks
}

// Flow lays toks out in rows of at most width cells: the first row starts
// with lead, each row after it with hang cells of space. A token is never
// broken unless it is wider than a row, when it is broken at the width by
// grapheme cluster, its pieces on rows of their own; a hang that leaves no
// room is dropped, and so is a lead wider than the width, onto rows of its
// own. A width of 0 or less is one row. A row ends with no space.
func Flow(m ansi.Method, width int, lead string, toks []Word, hang int) []string {
	if width <= 0 {
		var row strings.Builder
		row.WriteString(lead)
		for i, t := range toks {
			if i > 0 {
				row.WriteString(strings.Repeat(" ", t.Sep))
			}
			row.WriteString(t.S)
		}
		return []string{strings.TrimRight(row.String(), " ")}
	}
	if hang >= width {
		hang = 0
	}
	pad := strings.Repeat(" ", hang)
	var rows []string
	cur, curW, empty := lead, m.StringWidth(lead), true
	if curW > width {
		if l := strings.TrimRight(lead, " "); l != "" {
			rows = append(rows, Pieces(m, l, width, width)...)
		}
		cur, curW = pad, hang
	}
	flush := func() {
		if strings.TrimSpace(cur) != "" {
			rows = append(rows, strings.TrimRight(cur, " "))
		}
		cur, curW, empty = pad, hang, true
	}
	for _, t := range toks {
		tw := m.StringWidth(t.S)
		sep := t.Sep
		if empty {
			sep = 0
		}
		if curW+sep+tw <= width {
			cur += strings.Repeat(" ", sep) + t.S
			curW += sep + tw
			empty = false
			continue
		}
		switch {
		case !empty || strings.TrimSpace(cur) != "":
			flush() // a row with answers, or a label alone, ends
		case curW >= width:
			cur, curW = pad, hang // a blank lead that fills the row gives way
		}
		if curW+tw <= width {
			cur += t.S
			curW += tw
			empty = false
			continue
		}
		for i, p := range Pieces(m, t.S, width-curW, width-hang) {
			if i > 0 {
				if strings.TrimSpace(cur) != "" {
					rows = append(rows, strings.TrimRight(cur, " "))
				}
				cur, curW = pad, hang
			}
			pw := m.StringWidth(p)
			if curW+pw > width && strings.TrimSpace(cur) == "" {
				cur, curW = "", 0 // a cluster wider than the room the hang leaves
			}
			cur += p
			curW += pw
		}
		empty = false
	}
	if !empty || strings.TrimSpace(cur) != "" {
		rows = append(rows, strings.TrimRight(cur, " "))
	}
	return rows
}

// Pieces is s broken by grapheme cluster into a first piece of at most
// first cells and the rest of at most rest; a cluster wider than its
// piece's room is a piece of its own. An escape sequence in s is one
// unbreakable unit of no width: it goes with the text after it, and one at
// the end with the last piece.
func Pieces(m ansi.Method, s string, first, rest int) []string {
	var out []string
	cur, curW, room, pending := "", 0, first, ""
	for s != "" {
		if s[0] == ansi.ESC {
			_, _, n, _ := ansi.DecodeSequence(s, 0, nil)
			n = max(n, 1)
			pending += s[:n]
			s = s[n:]
			continue
		}
		c, _ := ansi.FirstGraphemeCluster(s, m)
		s = s[len(c):]
		cw := m.StringWidth(c)
		if curW+cw > room && (cur != "" || len(out) == 0 && room < rest) {
			out = append(out, cur)
			cur, curW, room = "", 0, rest
		}
		cur += pending + c
		pending = ""
		curW += cw
	}
	return append(out, cur+pending)
}
