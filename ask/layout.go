package ask

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
	"github.com/maccavelli/go-tui-lib/v2/internal/sanitize"
	"github.com/maccavelli/go-tui-lib/v2/internal/textwrap"
)

// The layout's spacing, as gobble-cli's 0029-MADR-permission-prompt-layout.md
// D1 draws it.
const (
	indent    = 2 // a title's continuation rows, and the rows of answers
	gap       = 2 // between a row's label and its answers, and between answers
	cancelGap = 3 // before the cancel answer, at the end of the last row
)

// Layout is q laid out at width cells, measured with m, its prompt from g:
// the notes, the title, the lines after it, the rows of answers, and the
// prompt row. Each string is cleaned as one line of display text. A width
// of 0 or less wraps nothing.
func Layout(q Question, width int, m ansi.Method, g glyph.Set) []string {
	var out []string
	text := func(s string) {
		out = append(out, textwrap.Flow(m, width, "", textwrap.Words(s), indent)...)
	}
	for _, n := range q.Notes {
		text(n)
	}
	text(q.Title)
	for _, a := range q.After {
		text(a)
	}
	labelW := 0
	for _, r := range q.Rows {
		if r.Label != "" {
			labelW = max(labelW, m.StringWidth(sanitize.Line(r.Label)))
		}
	}
	cancel := textwrap.Word{S: answerText(q.Cancel), Sep: cancelGap}
	for i, r := range q.Rows {
		lead := strings.Repeat(" ", indent)
		if r.Label != "" {
			l := sanitize.Line(r.Label)
			lead += l + strings.Repeat(" ", labelW-m.StringWidth(l)+gap)
		}
		var toks []textwrap.Word
		for _, a := range r.Answers {
			toks = append(toks, textwrap.Word{S: answerText(a), Sep: gap})
		}
		if i == len(q.Rows)-1 && q.Cancel.Key != "" {
			toks = append(toks, cancel)
		}
		out = append(out, textwrap.Flow(m, width, lead, toks, m.StringWidth(lead))...)
	}
	if len(q.Rows) == 0 && q.Cancel.Key != "" {
		out = append(out, textwrap.Flow(m, width, strings.Repeat(" ", indent), []textwrap.Word{cancel}, indent)...)
	}
	return append(out, g.Prompt)
}

// answerText is "[k] label", cleaned.
func answerText(a Answer) string {
	return "[" + sanitize.Line(a.Key) + "] " + sanitize.Line(a.Label)
}
