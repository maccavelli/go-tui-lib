package card

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
	"github.com/maccavelli/go-tui-lib/v2/inline/inlinetest"
	"github.com/maccavelli/go-tui-lib/v2/msgcat"
	"github.com/maccavelli/go-tui-lib/v2/safetext"
	"github.com/maccavelli/go-tui-lib/v2/tuitest"
)

// decisionPrompt is what Typed asks decision()'s choice with: its four
// numbers, and the words that act on a card of four prompts.
const decisionPrompt = "answer (1-4, next, prev, skip): "

// decisionPromptDetails is the same prompt for a card with details, which
// names ?.
const decisionPromptDetails = "answer (1-4, ?, next, prev, skip): "

// notAnswer is what Typed writes for a line that is not an answer, with the
// prompt asked again.
const notAnswer = "not an answer\n" + decisionPrompt

// typedRun is a Typed driven by lines: it keeps what it wrote, its answer and
// the events that are neither.
type typedRun struct {
	t     *testing.T
	ty    *Typed
	out   strings.Builder
	sel   *Selection
	dones int
	kinds []CardEventKind
	// noEcho is a host whose terminal does not echo the line: line does not
	// write its end.
	noEcho bool
}

func newTypedRun(t *testing.T, c Content, width int, o ...Option) *typedRun {
	t.Helper()
	ty, err := NewTyped(c, o...)
	if err != nil {
		t.Fatalf("NewTyped: %v", err)
	}
	r := &typedRun{t: t, ty: ty}
	ty.Start(width)
	r.drain()
	return r
}

func (r *typedRun) drain() {
	for e := r.ty.NextEvent(); e.Kind != CardNone; e = r.ty.NextEvent() {
		switch e.Kind {
		case CardWrite:
			r.out.WriteString(e.Data)
		case CardDone:
			s := e.Selection
			r.sel = &s
			r.dones++
		default:
			r.kinds = append(r.kinds, e.Kind)
		}
	}
}

// line gives Typed a line and returns what it wrote in answer.
func (r *typedRun) line(s string) string {
	r.t.Helper()
	if !r.noEcho {
		r.out.WriteString("\n") // the terminal's echo of the line's end
	}
	before := r.out.Len()
	r.ty.HandleLine(s)
	r.drain()
	return r.out.String()[before:]
}

// answered fails t unless r ended with want.
func (r *typedRun) answered(want Selection) {
	r.t.Helper()
	if r.sel == nil || *r.sel != want || r.dones != 1 {
		r.t.Errorf("answered %+v (%d done); want %+v once", r.sel, r.dones, want)
	}
}

// open fails t when r has answered.
func (r *typedRun) open(why string) {
	r.t.Helper()
	if r.sel != nil {
		r.t.Errorf("%s: answered %+v", why, *r.sel)
	}
}

// typedCases are the subtests of TestTyped.
var typedCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"list", typedList},
	{"number", typedNumber},
	{"field_line", typedFieldLine},
	{"invalid", typedInvalid},
	{"empty_never_default", typedEmptyNeverDefault},
	{"details", typedDetails},
	{"field_empty", typedFieldEmpty},
	{"eof", typedEOF},
	{"more_than_nine", typedMoreThanNine},
	{"long_line", typedLongLine},
	{"navigation_words", typedNavigationWords},
	{"trim_and_zeros", typedTrimAndZeros},
	{"field_cleaned", typedFieldCleaned},
	{"screen_reader", typedScreenReader},
	{"words_in_field_are_text", typedWordsInField},
	{"content_error", typedContentError},
	{"stacked_grid", typedStackedGrid},
	{"ask", typedAsk},
	{"no_echo", typedNoEcho},
	{"screen", typedScreen},
	{"fits", typedFits},
	{"start_after_cancel", typedStartAfterCancel},
	{"details_event", typedDetailsEvent},
	{"empty_word", typedEmptyWord},
}

func TestTyped(t *testing.T) {
	for _, c := range typedCases {
		t.Run(c.name, c.run)
	}
}

func typedList(t *testing.T) {
	for _, g := range []struct {
		name string
		c    Content
	}{{"decision", decision()}, {"permission", permission()}} {
		tuitest.Golden(t, "typed_list_"+g.name, matrix, func(tc tuitest.Case) string {
			opts := []Option{WithGlyphs(tc.Glyphs())}
			if tc.Color {
				opts = append(opts, WithPaint(colours))
			}
			out := newTypedRun(t, g.c, tc.Width, opts...).out.String()
			tuitest.Fits(t, out, tc.Width, ansi.WcWidth)
			if strings.Contains(out, "\x1b") {
				t.Errorf("T1: %s: an escape byte in %q", tc.Name(), out)
			}
			if !tc.UTF8 && strings.Contains(out, "★") {
				t.Errorf("T1: %s: a Unicode mark in an ASCII card: %q", tc.Name(), out)
			}
			if !strings.HasSuffix(out, ": ") || strings.HasSuffix(out, "\n") {
				t.Errorf("T1: %s: the prompt does not end the text, with no line break: %q", tc.Name(), out)
			}
			return out
		})
	}
	// The prompt leaves room for the first character typed after it, at every
	// width.
	for w := 10; w <= 40; w++ {
		for _, c := range []Content{decision(), permission()} {
			tuitest.Fits(t, newTypedRun(t, c, w).out.String(), w, ansi.WcWidth)
		}
	}
	out := newTypedRun(t, decision(), 100).out.String()
	for _, want := range []string{"Decision · 1 of 4 · minion · tests\n", "Which format should the report use?\n",
		"1  Use a JSON file\n", "2  Use a Markdown file (★ recommended)\n", "4  Other…\n", decisionPrompt} {
		if !strings.Contains(out, want) {
			t.Errorf("T1: no %q in\n%s", want, out)
		}
	}
	// A grid is written as its stacked list, the note and the extra after it.
	out = newTypedRun(t, permission(), 100).out.String()
	for _, want := range []string{"git diff --cached --stat\n", "1  Allow · once\n", "8  Reject · everywhere\n",
		"“Always” saves: git diff *\n", "9  Approve all 4 once\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("T1: no %q in\n%s", want, out)
		}
	}
	if strings.Index(out, "saves:") > strings.Index(out, "9  Approve") || strings.Index(out, "8  Reject") > strings.Index(out, "saves:") {
		t.Errorf("T1: the note is not between the choices and the extras:\n%s", out)
	}
}

func typedNumber(t *testing.T) {
	r := newTypedRun(t, decision(), 80)
	if !strings.HasSuffix(r.out.String(), decisionPrompt) {
		t.Fatalf("T2: no prompt in %q", r.out.String())
	}
	if w := r.line("2"); w != "" {
		t.Errorf("T2: a pick wrote %q", w)
	}
	r.answered(Selection{ID: "md"})
	r.line("1")
	r.ty.Cancel()
	r.answered(Selection{ID: "md"})
	// A second Start writes nothing, and a line before Start is dropped.
	r = newTypedRun(t, decision(), 80)
	n := r.out.Len()
	r.ty.Start(80)
	r.drain()
	if r.out.Len() != n {
		t.Errorf("T2: a second Start wrote %q", r.out.String()[n:])
	}
	ty, err := NewTyped(decision())
	if err != nil {
		t.Fatal(err)
	}
	ty.HandleLine("1")
	if e := ty.NextEvent(); e.Kind != CardNone {
		t.Errorf("T2: a line before Start gave %v", e.Kind)
	}
	// A number with a field asks for its text, and a raw ID comes back raw.
	c := decision()
	c.List[0].ID = "a b\x1b[2J"
	r = newTypedRun(t, c, 80)
	r.line("1")
	r.answered(Selection{ID: "a b\x1b[2J"})
	// An extra choice picks by its number, as a grid cell does.
	p := newTypedRun(t, permission(), 100)
	p.line("9")
	p.answered(Selection{ID: "all"})
	p = newTypedRun(t, permission(), 100)
	p.line("1")
	p.answered(Selection{ID: "allow-once"})
}

func typedFieldLine(t *testing.T) {
	r := newTypedRun(t, decision(), 80)
	if w := r.line("4"); w != "Other…: " {
		t.Errorf("T2: the required field's prompt is %q", w)
	}
	r.open("a field was opened")
	r.line("  my text  ")
	r.answered(Selection{ID: "other", Text: "my text"})
	p := newTypedRun(t, permission(), 100)
	if w := p.line("5"); w != "why? (enter to skip): " {
		t.Errorf("T2: the optional field's prompt is %q", w)
	}
	p.line("not needed")
	p.answered(Selection{ID: "reject-once", Text: "not needed"})
	// An offer's own prompt.
	c := decision()
	c.List[3].Prompt = "which one? "
	r = newTypedRun(t, c, 80)
	if w := r.line("4"); w != "which one? " {
		t.Errorf("T2: the offer's prompt is %q", w)
	}
}

func typedInvalid(t *testing.T) {
	for _, line := range []string{"0", "5", "99", "x", "yes please", "1 2", "next one", "skipping"} {
		r := newTypedRun(t, decision(), 80)
		if w := r.line(line); w != notAnswer {
			t.Errorf("T3: %q wrote %q, want %q", line, w, notAnswer)
		}
		r.open(line)
		if len(r.kinds) != 0 {
			t.Errorf("T3: %q gave the events %v", line, r.kinds)
		}
		// Asked again: the next line is read as an answer.
		r.line("3")
		r.answered(Selection{ID: "yaml"})
	}
}

func typedEmptyNeverDefault(t *testing.T) {
	c := decision()
	c.Default = "yaml"
	for _, content := range []Content{decision(), c} {
		r := newTypedRun(t, content, 80)
		for _, line := range []string{"", "   ", "\r", "\t", "\r\n"} {
			if w := r.line(line); w != notAnswer {
				t.Errorf("T3: %q wrote %q, want %q", line, w, notAnswer)
			}
			r.open("an empty line")
		}
	}
}

func typedDetails(t *testing.T) {
	c := decision()
	c.Details = []string{"first detail", "second \x1b[2Jdetail"}
	r := newTypedRun(t, c, 80)
	w := r.line("?")
	for _, want := range []string{"  first detail\n", "  second ", "detail\n"} {
		if !strings.Contains(w, want) {
			t.Errorf("T4: no %q in %q", want, w)
		}
	}
	if strings.Contains(w, "\x1b") || !strings.HasSuffix(w, "answer (1-4, ?, next, prev, skip): ") || strings.Contains(w, "not an answer") {
		t.Errorf("T4: the details, escaped, then the prompt naming ?: %q", w)
	}
	r.open("?")
	// Narrow, the rows still fit.
	tuitest.Fits(t, newTypedRun(t, c, 12).line("?"), 12, ansi.WcWidth)
	// No details.
	r = newTypedRun(t, decision(), 80)
	if w := r.line("?"); w != "no details\n"+decisionPrompt {
		t.Errorf("T4: ? with no details wrote %q", w)
	}
	r.open("?")
}

func typedFieldEmpty(t *testing.T) {
	r := newTypedRun(t, decision(), 80)
	r.line("4")
	for _, line := range []string{"", "   ", "\t \r"} {
		if w := r.line(line); w != "Other…: " {
			t.Errorf("T5: an empty line for a required field wrote %q", w)
		}
		r.open("a required field with " + strconv.Quote(line))
	}
	r.line("x")
	r.answered(Selection{ID: "other", Text: "x"})
	// Text that cleans to nothing, where the rules drop what they remove
	// without a mark, is an empty line.
	r = newTypedRun(t, decision(), 80, WithRules(safetext.Line()))
	r.line("4")
	if w := r.line("\x1b[31m"); w != "Other…: " {
		t.Errorf("T5: text that cleans to nothing wrote %q", w)
	}
	r.open("a required field with only an escape sequence")
	p := newTypedRun(t, permission(), 100)
	p.line("5")
	p.line("")
	p.answered(Selection{ID: "reject-once"})
}

func typedEOF(t *testing.T) {
	r := newTypedRun(t, decision(), 80)
	if w := func() string { n := r.out.Len(); r.ty.Cancel(); r.drain(); return r.out.String()[n:] }(); w != "" {
		t.Errorf("T6: Cancel wrote %q", w)
	}
	r.answered(Selection{Canceled: true})
	r.ty.Cancel()
	r.drain()
	r.line("1")
	r.answered(Selection{Canceled: true})
	// With a field open, and before Start.
	r = newTypedRun(t, decision(), 80)
	r.line("4")
	r.ty.Cancel()
	r.drain()
	r.answered(Selection{Canceled: true})
	ty, err := NewTyped(decision())
	if err != nil {
		t.Fatal(err)
	}
	ty.Cancel()
	if e := ty.NextEvent(); e.Kind != CardDone || !e.Selection.Canceled {
		t.Errorf("T6: Cancel before Start gave %+v", e)
	}
}

func typedMoreThanNine(t *testing.T) {
	out := newTypedRun(t, many(12), 80).out.String()
	for _, want := range []string{" 1  offer 1\n", " 9  offer 9\n", "10  offer 10\n", "12  offer 12\n", "answer (1-12, skip): "} {
		if !strings.Contains(out, want) {
			t.Errorf("T7: no %q in\n%s", want, out)
		}
	}
	for _, n := range []int{9, 10, 11, 12} {
		r := newTypedRun(t, many(12), 80)
		r.line(strconv.Itoa(n))
		r.answered(Selection{ID: "o" + strconv.Itoa(n)})
	}
	r := newTypedRun(t, many(12), 80)
	if w := r.line("13"); !strings.HasPrefix(w, "not an answer") {
		t.Errorf("T7: 13 wrote %q", w)
	}
}

func typedLongLine(t *testing.T) {
	r := newTypedRun(t, decision(), 80)
	r.line(strings.Repeat("0", 31) + "1")
	r.answered(Selection{ID: "json"})
	r = newTypedRun(t, decision(), 80)
	if w := r.line(strings.Repeat("0", 32) + "1"); w != notAnswer {
		t.Errorf("T8: a choice line of 33 bytes wrote %q", w)
	}
	if w := r.line(strings.Repeat("1", 1<<16)); w != notAnswer {
		t.Errorf("T8: a choice line of 64 KiB wrote %.40q", w)
	}
	r.open("a long choice line")
	// A field's text is bounded at the limit, by whole clusters.
	text := func(limit int, line string) string {
		r := newTypedRun(t, decision(), 80, WithTextLimit(limit))
		r.line("4")
		r.line(line)
		if r.sel == nil {
			t.Fatalf("T8: no answer for a line of %d bytes", len(line))
		}
		return r.sel.Text
	}
	if got := text(0, strings.Repeat("a", 5000)); len(got) != DefaultTextLimit {
		t.Errorf("T8: the default limit kept %d bytes, want %d", len(got), DefaultTextLimit)
	}
	if got := text(10, strings.Repeat("a", 500)); len(got) != 10 {
		t.Errorf("T8: WithTextLimit(10) kept %d bytes", len(got))
	}
	if got := text(5, strings.Repeat("é", 20)); got != "éé" || !utf8.ValidString(got) {
		t.Errorf("T8: a limit of 5 kept %q, want two whole characters", got)
	}
}

func typedNavigationWords(t *testing.T) {
	r := newTypedRun(t, decision(), 80)
	for _, line := range []string{"next", " PREV ", "Skip\r", "NeXt"} {
		if w := r.line(line); w != "" {
			t.Errorf("T9: %q wrote %q", line, w)
		}
	}
	want := []CardEventKind{CardNext, CardPrevious, CardSkip, CardNext}
	if len(r.kinds) != len(want) {
		t.Fatalf("T9: events %v, want %v", r.kinds, want)
	}
	for i, k := range want {
		if r.kinds[i] != k {
			t.Errorf("T9: event %d is %v, want %v", i, r.kinds[i], k)
		}
	}
	r.open("a navigation word")
	r.line("1")
	r.answered(Selection{ID: "json"})
	// Alone in a batch there is no next or previous; skip still acts.
	c := decision()
	c.Count = 1
	r = newTypedRun(t, c, 80)
	if !strings.HasSuffix(r.out.String(), "answer (1-4, skip): ") {
		t.Errorf("T9: the prompt of a lone card: %q", r.out.String())
	}
	for _, line := range []string{"next", "prev"} {
		if w := r.line(line); !strings.HasPrefix(w, "not an answer") {
			t.Errorf("T9: %q on a lone card wrote %q", line, w)
		}
	}
	r.line("skip")
	if len(r.kinds) != 1 || r.kinds[0] != CardSkip {
		t.Errorf("T9: skip on a lone card gave %v", r.kinds)
	}
	// The catalogue's words.
	cat := msgcat.Table{MsgTypedNext: "suivant", MsgTypedSkip: "passer"}
	r = newTypedRun(t, decision(), 80, WithCatalog(cat))
	if !strings.HasSuffix(r.out.String(), "answer (1-4, suivant, prev, passer): ") {
		t.Errorf("T9: the prompt does not name the catalogue's words: %q", r.out.String())
	}
	r.line("suivant")
	r.line("PASSER")
	if len(r.kinds) != 2 || r.kinds[0] != CardNext || r.kinds[1] != CardSkip {
		t.Errorf("T9: the catalogue's words gave %v", r.kinds)
	}
	if w := r.line("next"); !strings.HasPrefix(w, "not an answer") {
		t.Errorf("T9: the replaced word still acts: %q", w)
	}
}

func typedTrimAndZeros(t *testing.T) {
	for line, id := range map[string]string{
		"1\r": "o1", " 2 \t": "o2", "\t3\r": "o3", "4\r\n": "o4", "07": "o7", "0012": "o12", "\r000000000000000000000000000009 ": "o9",
	} {
		r := newTypedRun(t, many(12), 80)
		r.line(line)
		if r.sel == nil || r.sel.ID != id {
			t.Errorf("T10: %q gave %+v, want %s", line, r.sel, id)
		}
	}
	for _, line := range []string{"+1", "-1", "1.0", "1.", "1e1", "0x1", "٣", "1,2", "#1", "0", "00", "1_0"} {
		r := newTypedRun(t, many(12), 80)
		if w := r.line(line); !strings.HasPrefix(w, "not an answer") {
			t.Errorf("T10: %q wrote %q, want not an answer", line, w)
		}
		r.open(line)
	}
}

func typedFieldCleaned(t *testing.T) {
	dirty := "x\x1b[31mred\x1b[0m\u202e\u200b y\a"
	for name, opts := range map[string][]Option{
		"default": nil,
		"keep":    {WithRules(safetext.StatusLine())},
	} {
		r := newTypedRun(t, decision(), 80, opts...)
		r.line("4")
		r.line("  " + dirty + "  ")
		if r.sel == nil {
			t.Fatalf("T11: %s: no answer", name)
		}
		got := r.sel.Text
		if strings.ContainsAny(got, "\x1b\a\u202e\u200b") || !strings.HasPrefix(got, "x") || !strings.Contains(got, "red") || got != strings.TrimSpace(got) {
			t.Errorf("T11: %s: the field's text is %q", name, got)
		}
		if strings.Contains(r.out.String(), "\x1b") {
			t.Errorf("T11: %s: an escape byte written: %q", name, r.out.String())
		}
	}
	// Where the rules drop what they remove, the text is trimmed after it.
	r := newTypedRun(t, decision(), 80, WithRules(safetext.Line()))
	r.line("4")
	r.line("x \x1b[31m")
	r.answered(Selection{ID: "other", Text: "x"})
	// An escape sequence that a bound would cut in two cannot be built.
	r = newTypedRun(t, decision(), 80, WithTextLimit(6))
	r.line("4")
	r.line("\x1b[31mred text")
	if r.sel == nil || strings.Contains(r.sel.Text, "\x1b") {
		t.Errorf("T11: a bounded line kept an escape byte: %+v", r.sel)
	}
}

// borderFree fails t when out holds a border glyph of g's Rounded box, or, for
// an ASCII set, a row that is a rule or begins or ends with the bar.
func borderFree(t *testing.T, out string, g glyph.Set) {
	t.Helper()
	b := g.Rounded
	if b.Left != "|" {
		for _, s := range []string{b.Top, b.Left, b.Right, b.TopLeft, b.TopRight, b.BottomLeft, b.BottomRight} {
			if strings.Contains(out, s) {
				t.Errorf("A7: the border glyph %q in\n%s", s, out)
			}
		}
		return
	}
	for _, row := range strings.Split(out, "\n") {
		trim := strings.TrimSpace(row)
		if trim != "" && (strings.Trim(trim, "+-=| ") == "" || strings.HasPrefix(trim, "|") || strings.HasSuffix(trim, "|")) {
			t.Errorf("A7: a border row %q in\n%s", row, out)
		}
	}
}

func typedScreenReader(t *testing.T) {
	c := permission()
	c.Subject = "\x1b[31mRun\x1b[0m \x1b]8;;https://example.com\x1b\\command\x1b]8;;\x1b\\"
	c.Body = []string{"git diff \x1b[1m--cached\x1b[0m"}
	c.Details = []string{"+ added\t\x1b[32mline\x1b[0m"}
	c.Diff = true
	c.Note = "\x1b[2mdim\x1b[0m note"
	c.Grid.Rows[0].Cells[0].Label = "\x1b[31mhides\x1b[0m"
	keep := safetext.StatusLine()
	for name, g := range map[string]glyph.Set{"unicode": glyph.Unicode(), "ascii": glyph.ASCII()} {
		for _, width := range []int{24, 60, 100} {
			r := newTypedRun(t, c, width, WithGlyphs(g), WithPaint(colours), WithRules(keep))
			r.line("?")
			r.line("nonsense")
			r.line("5")
			r.line("a \x1b[31mreason")
			out := r.out.String()
			if strings.Contains(out, "\x1b") {
				t.Errorf("A7: %s %d: an escape byte in %q", name, width, out)
			}
			borderFree(t, out, g)
			tuitest.Fits(t, out, width, ansi.WcWidth)
			if r.sel == nil || r.sel.ID != "reject-once" || strings.Contains(r.sel.Text, "\x1b") || !strings.HasPrefix(r.sel.Text, "a ") {
				t.Errorf("A7: %s %d: answered %+v", name, width, r.sel)
			}
		}
	}
}

func typedWordsInField(t *testing.T) {
	for _, word := range []string{"skip", "next", "prev", "SKIP", "?", "Next"} {
		r := newTypedRun(t, decision(), 80)
		r.line("4")
		r.line(word)
		r.answered(Selection{ID: "other", Text: word})
		if len(r.kinds) != 0 {
			t.Errorf("T12: %q on a field line gave %v", word, r.kinds)
		}
		p := newTypedRun(t, permission(), 100)
		p.line("5")
		p.line(word)
		p.answered(Selection{ID: "reject-once", Text: word})
		if len(p.kinds) != 0 {
			t.Errorf("T12: %q on an optional field line gave %v", word, p.kinds)
		}
	}
}

func typedContentError(t *testing.T) {
	ty, err := NewTyped(Content{Subject: "x"})
	if ty != nil || !errors.Is(err, ErrContent) {
		t.Errorf("NewTyped with no choices returned %v and %v; want nil and ErrContent", ty, err)
	}
}

// feedScreen writes out to scr as a host would: as it is where the terminal's
// output processing ends the line, with a carriage return where it does not.
func feedScreen(t *testing.T, scr *inlinetest.Screen, out string) {
	t.Helper()
	if !scr.Cooked {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	if _, err := scr.Write([]byte(out)); err != nil {
		t.Fatalf("screen: %v", err)
	}
}

// typedScreen: what Typed writes, drawn on a screen raw and cooked, is its
// rows, none wrapped or lost, with the cursor one cell after the prompt (T15).
func typedScreen(t *testing.T) {
	withDetails := decision()
	withDetails.Details = []string{"first detail", "second detail"}
	// field is the number of an offer that opens a field.
	for _, cf := range []struct {
		c     Content
		field string
	}{{withDetails, "4"}, {permission(), "5"}} {
		c := cf.c
		for _, width := range []int{24, 60, 100} {
			for _, cooked := range []bool{true, false} {
				name := "raw"
				if cooked {
					name = "cooked"
				}
				// The first ask: the cursor is after the prompt.
				r := newTypedRun(t, c, width)
				scr := inlinetest.NewScreen(width, 80, ansi.WcWidth)
				scr.Cooked = cooked
				feedScreen(t, scr, r.out.String())
				rows := strings.Split(r.out.String(), "\n")
				last := strings.TrimRight(rows[len(rows)-1], " ")
				if want := min(ansi.WcWidth.StringWidth(last)+1, width-1); scr.Row != len(rows)-1 || scr.Col != want {
					t.Errorf("T15: %s %d: the cursor is at row %d, column %d; want %d, %d after %q",
						name, width, scr.Row, scr.Col, len(rows)-1, want, last)
				}
				// A whole run: the screen holds the rows, as written.
				r.line("?")
				r.line("nonsense")
				r.line("4")
				r.line("my text")
				scr = inlinetest.NewScreen(width, 80, ansi.WcWidth)
				scr.Cooked = cooked
				feedScreen(t, scr, r.out.String())
				var want []string
				for _, row := range strings.Split(r.out.String(), "\n") {
					want = append(want, strings.TrimRight(row, " "))
				}
				wantText := strings.TrimRight(strings.Join(want, "\n"), "\n") + "\n"
				if got := scr.Text(); got != wantText {
					t.Errorf("T15: %s %d: the screen shows\n%s\nwant\n%s", name, width, got, wantText)
				}
				// Asked again with no line read since the field's prompt: the
				// card starts on a row of its own, and none wraps (A6.1).
				r = newTypedRun(t, c, width)
				r.line(cf.field)
				r.open("the field's offer")
				r.ty.Ask(width)
				r.drain()
				scr = inlinetest.NewScreen(width, 80, ansi.WcWidth)
				scr.Cooked = cooked
				feedScreen(t, scr, r.out.String())
				rows = strings.Split(r.out.String(), "\n")
				want = nil
				for _, row := range rows {
					want = append(want, strings.TrimRight(row, " "))
				}
				wantText = strings.TrimRight(strings.Join(want, "\n"), "\n") + "\n"
				if got := scr.Text(); got != wantText {
					t.Errorf("T15: %s %d after Ask: the screen shows\n%s\nwant\n%s", name, width, got, wantText)
				}
				last = strings.TrimRight(rows[len(rows)-1], " ")
				if want := min(ansi.WcWidth.StringWidth(last)+1, width-1); scr.Row != len(rows)-1 || scr.Col != want {
					t.Errorf("T15: %s %d after Ask: the cursor is at row %d, column %d; want %d, %d after %q",
						name, width, scr.Row, scr.Col, len(rows)-1, want, last)
				}
			}
		}
	}
}

// typedFits: every line written fits the width, at any width of 1 or more:
// the card, the details, "not an answer", "no details" and the field's prompt,
// the catalogue's long words too (T16, E4).
func typedFits(t *testing.T) {
	long := msgcat.Table{
		MsgTypedNotAnswer: "this line is not one of the numbered answers above",
		MsgTypedNoDetails: "there is nothing more to say about this prompt",
	}
	withDetails := decision()
	withDetails.Details = []string{"first detail", "second detail of some length"}
	for w := 1; w <= 40; w++ {
		for _, c := range []Content{decision(), withDetails, permission()} {
			for _, o := range [][]Option{nil, {WithCatalog(long)}} {
				r := newTypedRun(t, c, w, o...)
				tuitest.Fits(t, r.out.String(), w, ansi.WcWidth)
				for _, line := range []string{"x", "?", "", "5", "4"} {
					tuitest.Fits(t, r.line(line), w, ansi.WcWidth)
				}
			}
		}
	}
	// A catalogue whose prompt ends in a wide glyph and a space: the space is
	// written only where the row has a cell left for it (N4). A wide glyph
	// cannot be split, so the widths are 2 or more.
	wide := msgcat.Table{MsgTypedPrompt: "回答 (%s)： "}
	for w := 2; w <= 40; w++ {
		for _, c := range []Content{decision(), withDetails, permission()} {
			r := newTypedRun(t, c, w, WithCatalog(wide))
			tuitest.Fits(t, r.out.String(), w, ansi.WcWidth)
			for _, line := range []string{"x", "?", "", "5", "4"} {
				tuitest.Fits(t, r.line(line), w, ansi.WcWidth)
			}
			r.ty.Ask(w)
			r.drain()
			tuitest.Fits(t, r.out.String(), w, ansi.WcWidth)
		}
	}
}

// typedStackedGrid: a labelled cell is written by its row and column words,
// then its label; a recommended one ends with the mark (T1, A1.4).
func typedStackedGrid(t *testing.T) {
	c := permission()
	c.Grid.Rows[0].Cells[1].Label = "cached"
	c.Grid.Rows[0].Cells[1].Recommended = true
	for _, tier := range []struct {
		name       string
		g          glyph.Set
		join, mark string
	}{{"unicode", glyph.Unicode(), "·", "★"}, {"ascii", glyph.ASCII(), "-", "*"}} {
		out := newTypedRun(t, c, 100, WithGlyphs(tier.g)).out.String()
		for _, want := range []string{
			"2  Allow " + tier.join + " session cached (" + tier.mark + " recommended)\n",
			"1  Allow " + tier.join + " once\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("T1: %s: no %q in\n%s", tier.name, want, out)
			}
		}
	}
}

// typedAsk: Ask writes the card and the prompt again, at the width given, and
// closes an open field, after a line break when the last write left a prompt
// open and no line has been read since; it does nothing before Start or once
// done (T13).
func typedAsk(t *testing.T) {
	ask := func(r *typedRun, width int) string {
		t.Helper()
		n := r.out.Len()
		r.ty.Ask(width)
		r.drain()
		return r.out.String()[n:]
	}
	r := newTypedRun(t, decision(), 80)
	first := r.out.String()
	// The prompt is open after Start: the card starts on a row of its own.
	if got := ask(r, 80); got != "\n"+first {
		t.Errorf("T13: Ask after Start wrote %q, want a line break and what Start wrote, %q", got, first)
	}
	if got, want := ask(r, 40), "\n"+newTypedRun(t, decision(), 40).out.String(); got != want {
		t.Errorf("T13: Ask(40) wrote %q, want %q", got, want)
	}
	// An open field is closed: the next line answers the choice. Its prompt is
	// open too, so the break comes first.
	r.line("4")
	if got := ask(r, 80); got != "\n"+first {
		t.Errorf("T13: Ask with a field open wrote %q, want a line break and %q", got, first)
	}
	r.open("Ask")
	r.line("2")
	r.answered(Selection{ID: "md"})
	// A line that was not an answer leaves the prompt open again.
	r = newTypedRun(t, decision(), 80)
	r.line("nonsense")
	if got := ask(r, 80); got != "\n"+first {
		t.Errorf("T13: Ask after not an answer wrote %q, want a line break and %q", got, first)
	}
	// After a navigation word the card is live, and asks again: a line was
	// read, so the host's echo has ended the row and no break is written.
	r = newTypedRun(t, decision(), 80)
	r.line("next")
	if got := ask(r, 80); got != first {
		t.Errorf("T13: Ask after next wrote %q, want %q", got, first)
	}
	// Under WithInputNotEchoed the card's own break ended the row: the same.
	r = newTypedRun(t, decision(), 80, WithInputNotEchoed())
	r.noEcho = true
	r.line("next")
	if got := ask(r, 80); got != first {
		t.Errorf("T13: Ask after next, not echoed, wrote %q, want %q", got, first)
	}
	r.line("4")
	if got := ask(r, 80); got != "\n"+first {
		t.Errorf("T13: Ask with a field open, not echoed, wrote %q, want a line break and %q", got, first)
	}
	r = newTypedRun(t, decision(), 80)
	r.line("next")
	ask(r, 80)
	// Once done, answered or canceled: nothing.
	r.line("1")
	if got := ask(r, 80); got != "" {
		t.Errorf("T13: Ask once answered wrote %q", got)
	}
	r = newTypedRun(t, decision(), 80)
	r.ty.Cancel()
	r.drain()
	if got := ask(r, 80); got != "" {
		t.Errorf("T13: Ask once canceled wrote %q", got)
	}
	// Before Start: nothing, and Start still asks.
	ty, err := NewTyped(decision())
	if err != nil {
		t.Fatal(err)
	}
	ty.Ask(80)
	if e := ty.NextEvent(); e.Kind != CardNone {
		t.Errorf("T13: Ask before Start gave %v", e.Kind)
	}
	ty.Start(80)
	if e := ty.NextEvent(); e.Kind != CardWrite || e.Data != first {
		t.Errorf("T13: Start after Ask gave %+v", e)
	}
	// Start stays one-shot, Ask or no Ask.
	ty.Ask(80)
	ty.Start(80)
	if e := ty.NextEvent(); e.Kind != CardWrite {
		t.Fatalf("T13: Ask after Start gave %v", e.Kind)
	}
	if e := ty.NextEvent(); e.Kind != CardNone {
		t.Errorf("T13: Start a second time gave %v", e.Kind)
	}
}

// typedNoEcho: with the option, each line read is ended by a line break the
// card writes, first; without it, none (T14).
func typedNoEcho(t *testing.T) {
	echoed := newTypedRun(t, decision(), 80)
	plain := newTypedRun(t, decision(), 80, WithInputNotEchoed())
	plain.noEcho = true
	for _, line := range []string{"x", "?", "next", "", "4", "", "my text"} {
		echoed.line(line)
		plain.line(line)
	}
	if got, want := plain.out.String(), echoed.out.String(); got != want {
		t.Errorf("T14: the transcript with no echo is\n%q\nwant, as an echoing terminal gives,\n%q", got, want)
	}
	plain.answered(Selection{ID: "other", Text: "my text"})
	// A pick writes the line break, then is done.
	ty, err := NewTyped(decision(), WithInputNotEchoed())
	if err != nil {
		t.Fatal(err)
	}
	ty.HandleLine("1")
	if e := ty.NextEvent(); e.Kind != CardNone {
		t.Errorf("T14: a line before Start gave %v", e.Kind)
	}
	ty.Start(80)
	ty.NextEvent()
	ty.HandleLine("2")
	if e := ty.NextEvent(); e.Kind != CardWrite || e.Data != "\n" {
		t.Errorf("T14: a pick first gave %+v, want a write of the line break", e)
	}
	if e := ty.NextEvent(); e.Kind != CardDone || e.Selection.ID != "md" {
		t.Errorf("T14: a pick then gave %+v, want done", e)
	}
	// A line after the card is done, and Cancel, write nothing.
	ty.HandleLine("1")
	if e := ty.NextEvent(); e.Kind != CardNone {
		t.Errorf("T14: a line once done gave %v", e.Kind)
	}
	r := newTypedRun(t, decision(), 80, WithInputNotEchoed())
	r.noEcho = true
	n := r.out.Len()
	r.ty.Cancel()
	r.drain()
	if r.out.Len() != n {
		t.Errorf("T14: Cancel wrote %q", r.out.String()[n:])
	}
	// Without the option a pick writes nothing, the host's terminal having
	// echoed the line.
	d := newTypedRun(t, decision(), 80)
	if w := d.line("2"); w != "" {
		t.Errorf("T14: a pick wrote %q without the option", w)
	}
}

// typedStartAfterCancel: a Typed that is done is not started (T17).
func typedStartAfterCancel(t *testing.T) {
	ty, err := NewTyped(decision())
	if err != nil {
		t.Fatal(err)
	}
	ty.Cancel()
	if e := ty.NextEvent(); e.Kind != CardDone || !e.Selection.Canceled {
		t.Fatalf("T17: Cancel gave %+v", e)
	}
	ty.Start(80)
	if e := ty.NextEvent(); e.Kind != CardNone {
		t.Errorf("T17: Start after Cancel gave %v", e.Kind)
	}
	r := newTypedRun(t, decision(), 80)
	r.line("1")
	n := r.out.Len()
	r.ty.Start(80)
	r.drain()
	if r.out.Len() != n {
		t.Errorf("T17: Start after an answer wrote %q", r.out.String()[n:])
	}
}

// eventsOf drains what ty has to say, in order.
func eventsOf(ty *Typed) []CardEvent {
	var out []CardEvent
	for e := ty.NextEvent(); e.Kind != CardNone; e = ty.NextEvent() {
		out = append(out, e)
	}
	return out
}

// kindsOf is the kinds of es, in order.
func kindsOf(es []CardEvent) []CardEventKind {
	var out []CardEventKind
	for _, e := range es {
		out = append(out, e.Kind)
	}
	return out
}

// startedTyped is a Typed for c, started at width 80, its first write drained.
func startedTyped(t *testing.T, c Content, o ...Option) *Typed {
	t.Helper()
	ty, err := NewTyped(c, o...)
	if err != nil {
		t.Fatalf("NewTyped: %v", err)
	}
	ty.Start(80)
	eventsOf(ty)
	return ty
}

// typedDetailsEvent: ? with details sends CardDetails, as a Card does: the
// same event, before the write of the details (T18).
func typedDetailsEvent(t *testing.T) {
	c := decision()
	c.Details = []string{"first detail", "second detail"}
	want := []CardEventKind{CardDetails, CardWrite}

	// What a Card gives for ?, the pattern a Typed follows.
	h := newHost(t, 80, c)
	for _, in := range h.dec.Flush(h.dec.Decode([]byte("?"), nil)) {
		h.k.HandleInput(in, h.now)
	}
	var card []CardEvent
	for e := h.k.NextEvent(); e.Kind != CardNone; e = h.k.NextEvent() {
		card = append(card, e)
	}
	if got := kindsOf(card); !slices.Equal(got, want) || card[0] != (CardEvent{Kind: CardDetails, Shown: true}) {
		t.Fatalf("T18: a Card's ? gave %+v, want %v with Shown true", card, want)
	}

	ty := startedTyped(t, c)
	for i := range 2 { // each ? sends one, and the details stay shown
		ty.HandleLine("?")
		got := eventsOf(ty)
		if !slices.Equal(kindsOf(got), want) {
			t.Fatalf("T18: ? %d gave %+v, want kinds %v", i+1, got, want)
		}
		if got[0] != card[0] {
			t.Errorf("T18: the event is %+v, want a Card's %+v", got[0], card[0])
		}
		if !strings.Contains(got[1].Data, "  first detail\n") || !strings.HasSuffix(got[1].Data, decisionPromptDetails) {
			t.Errorf("T18: the write after the event is %q", got[1].Data)
		}
	}

	// No echo: the line break first, then the event, then the details.
	ty = startedTyped(t, c, WithInputNotEchoed())
	ty.HandleLine("?")
	if got := eventsOf(ty); !slices.Equal(kindsOf(got), []CardEventKind{CardWrite, CardDetails, CardWrite}) || got[0].Data != "\n" {
		t.Errorf("T18: with no echo ? gave %+v, want \\n, the event, the details", got)
	}

	// No details: nothing to tell, as K7 says for a Card.
	ty = startedTyped(t, decision())
	ty.HandleLine("?")
	if got := eventsOf(ty); !slices.Equal(kindsOf(got), []CardEventKind{CardWrite}) || !strings.HasPrefix(got[0].Data, "no details\n") {
		t.Errorf("T18: ? with no details gave %+v, want only the write of \"no details\"", got)
	}

	// In an open field ? is text.
	ty = startedTyped(t, c)
	ty.HandleLine("4")
	eventsOf(ty)
	ty.HandleLine("?")
	if got := eventsOf(ty); !slices.Equal(kindsOf(got), []CardEventKind{CardDone}) || got[0].Selection != (Selection{ID: "other", Text: "?"}) {
		t.Errorf("T18: ? in a field gave %+v, want it taken as the text", got)
	}
}

// typedEmptyWord: a word the catalogue maps to the empty string is not named
// in the prompt and does not act, nor does its English default (T19).
func typedEmptyWord(t *testing.T) {
	lone := decision()
	lone.Count = 1
	withDetails := decision()
	withDetails.Details = []string{"a detail"}
	cases := []struct {
		name   string
		c      Content
		cat    msgcat.Table
		prompt string
		dead   []string // lines that are not answers
		live   map[string]CardEventKind
	}{
		{"skip", decision(), msgcat.Table{MsgTypedSkip: ""}, "answer (1-4, next, prev): ",
			[]string{"skip", "SKIP"}, map[string]CardEventKind{"next": CardNext, "prev": CardPrevious}},
		{"next", decision(), msgcat.Table{MsgTypedNext: ""}, "answer (1-4, prev, skip): ",
			[]string{"next"}, map[string]CardEventKind{"prev": CardPrevious, "skip": CardSkip}},
		{"prev", decision(), msgcat.Table{MsgTypedPrevious: ""}, "answer (1-4, next, skip): ",
			[]string{"prev"}, map[string]CardEventKind{"next": CardNext, "skip": CardSkip}},
		{"all", decision(), msgcat.Table{MsgTypedNext: "", MsgTypedPrevious: "", MsgTypedSkip: ""}, "answer (1-4): ",
			[]string{"next", "prev", "skip"}, nil},
		{"lone", lone, msgcat.Table{MsgTypedSkip: ""}, "answer (1-4): ", []string{"skip"}, nil},
		{"details", withDetails, msgcat.Table{MsgTypedSkip: "", MsgTypedPrevious: ""}, "answer (1-4, ?, next): ",
			[]string{"skip", "prev"}, map[string]CardEventKind{"next": CardNext}},
		// A word of only spaces counts as empty, as "" does (A5.2 amended).
		{"spaces", decision(), msgcat.Table{MsgTypedNext: " ", MsgTypedSkip: "  "}, "answer (1-4, prev): ",
			[]string{"next", "skip"}, map[string]CardEventKind{"prev": CardPrevious}},
		{"tab", decision(), msgcat.Table{MsgTypedPrevious: "\t"}, "answer (1-4, next, skip): ",
			[]string{"prev"}, map[string]CardEventKind{"next": CardNext, "skip": CardSkip}},
		{"spaces_all", decision(), msgcat.Table{MsgTypedNext: " ", MsgTypedPrevious: " ", MsgTypedSkip: " "}, "answer (1-4): ",
			[]string{"next", "prev", "skip"}, nil},
	}
	for _, c := range cases {
		r := newTypedRun(t, c.c, 80, WithCatalog(c.cat))
		if !strings.HasSuffix(r.out.String(), c.prompt) || strings.Contains(r.out.String(), ", ,") || strings.Contains(r.out.String(), ", )") {
			t.Errorf("T19: %s: the prompt is not %q: %q", c.name, c.prompt, r.out.String())
		}
		for _, line := range c.dead {
			if w := r.line(line); w != "not an answer\n"+c.prompt {
				t.Errorf("T19: %s: %q wrote %q, want it not an answer under %q", c.name, line, w, c.prompt)
			}
		}
		if len(r.kinds) != 0 {
			t.Errorf("T19: %s: a dead word gave %v", c.name, r.kinds)
		}
		for line, kind := range c.live {
			r.kinds = nil
			if w := r.line(line); w != "" || len(r.kinds) != 1 || r.kinds[0] != kind {
				t.Errorf("T19: %s: %q wrote %q and gave %v, want %v", c.name, line, w, r.kinds, kind)
			}
		}
		r.open(c.name)
		// Asked again, the same prompt.
		r.ty.Ask(80)
		r.drain()
		if !strings.HasSuffix(r.out.String(), c.prompt) {
			t.Errorf("T19: %s: Ask wrote a prompt other than %q", c.name, c.prompt)
		}
		// The numbers are not affected.
		r.line("1")
		r.answered(Selection{ID: "json"})
	}
}

func TestDots(t *testing.T) {
	u, a := glyph.Unicode(), glyph.ASCII()
	cases := []struct {
		name     string
		answered []bool
		current  int
		g        glyph.Set
		want     string
	}{
		{"unicode", []bool{true, true, false, false}, 2, u, "✓ ✓ ● ○"},
		{"ascii", []bool{true, true, false, false}, 2, a, "+ + * -"},
		{"first", []bool{false, false, false}, 0, u, "● ○ ○"},
		{"last", []bool{true, true, false}, 2, u, "✓ ✓ ●"},
		{"answered_later", []bool{false, true, false}, 0, u, "● ✓ ○"},
		{"current_answered", []bool{true, true}, 0, u, "● ✓"},
		{"negative_current", []bool{true, false, false}, -1, u, "✓ ○ ○"},
		{"current_at_length", []bool{true, false, false}, 3, u, "✓ ○ ○"},
		{"current_past_length", []bool{false, false}, 99, a, "- -"},
		{"one", []bool{false}, 0, a, "*"},
		{"none", nil, 0, u, ""},
		{"empty", []bool{}, -1, a, ""},
		{"zero_set", []bool{true, false, false}, 1, glyph.Set{}, "✓ ● ○"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Dots(c.answered, c.current, c.g)
			if got != c.want {
				t.Errorf("B1: Dots(%v, %d) = %q, want %q", c.answered, c.current, got, c.want)
			}
			if w := ansi.WcWidth.StringWidth(got); w != max(2*len(c.answered)-1, 0) {
				t.Errorf("B1: %q is %d cells, want one glyph per prompt a space apart", got, w)
			}
		})
	}
}
