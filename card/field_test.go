package card

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/inline"
	"github.com/maccavelli/go-tui-lib/v2/inline/inlinetest"
	"github.com/maccavelli/go-tui-lib/v2/safetext"
	"github.com/maccavelli/go-tui-lib/v2/termkey"
)

// fieldOtherOpen: choosing "Other..." turns its row into the field; the hint
// is submit and back (F1).
func fieldOtherOpen(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("4")
	text := h.text()
	if !strings.Contains(text, "Other…: ") || strings.Contains(text, "4  Other") || !strings.Contains(text, "enter submit") || !strings.Contains(text, "esc back") {
		t.Errorf("F1: the field row or its hint: %s", text)
	}
	golden(t, "field_other", decision(), func(k *Card) { k.choose(3); k.lines["other"].Insert("two words") })
}

// fieldReasonOpen: a Reject cell opens its reason under the grid (F2).
func fieldReasonOpen(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn("6")
	rows := strings.Split(h.text(), "\n")
	var at int
	for i, r := range rows {
		if strings.Contains(r, "why? (enter to skip): ") {
			at = i
		}
	}
	if at == 0 || !strings.Contains(strings.Join(rows[:at], "\n"), "Reject") || strings.Contains(rows[at], "Reject") {
		t.Errorf("F2: the reason is not asked under the grid: %s", h.text())
	}
	golden(t, "field_reason", permission(), func(k *Card) { k.choose(5); k.lines["reject-session"].Insert("too risky") })
}

// fieldOtherSubmit: Enter with text gives the selection with it (F3).
func fieldOtherSubmit(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn("  a b  ")
	h.typeIn(keyEnter)
	selected(t, h, "other", "a b")
}

// fieldOtherEmpty: Enter with nothing but spaces does nothing (F3).
func fieldOtherEmpty(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn(keyEnter)
	h.typeIn("   ")
	h.typeIn(keyEnter)
	if h.sel != nil || h.k.st.open < 0 {
		t.Errorf("F3: an empty required field was given: %+v", h.sel)
	}
}

// fieldReasonSkip: Enter in an empty optional field gives the selection
// with no text (F4).
func fieldReasonSkip(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn("5")
	h.typeIn(keyEnter)
	selected(t, h, "reject-once", "")
}

// fieldBack: Esc goes back to the choices, the highlight on the offer, the
// text kept, no event (F5).
func fieldBack(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn("kept")
	h.typeIn(keyEsc)
	if got := h.kinds(); len(got) != 0 || h.k.st.open >= 0 || hlID(h.k) != "other" || h.sel != nil {
		t.Fatalf("F5: Esc in a field gave %v, open %d", got, h.k.st.open)
	}
	h.typeIn(keyEnter)
	if !strings.Contains(h.text(), "Other…: kept") {
		t.Errorf("F5: the text was not kept: %s", h.text())
	}
	h.typeIn(keyEnter)
	selected(t, h, "other", "kept")
}

// fieldDigitsAreText: digits, ?, letters and space are text (F6).
func fieldDigitsAreText(t *testing.T) {
	h := newHost(t, 60, withDetailsDecision())
	h.typeIn("4")
	h.typeIn("5 ? x 1")
	if got := h.kinds(); len(got) != 0 || h.sel != nil {
		t.Fatalf("F6: a key in a field acted: %v %+v", got, h.sel)
	}
	h.typeIn(keyEnter)
	selected(t, h, "other", "5 ? x 1")
}

func withDetailsDecision() Content {
	c := decision()
	c.Details = []string{"d"}
	return c
}

// fieldEdit: the editing keys edit; up and down do nothing; the grid's
// highlight does not move (F7).
func fieldEdit(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn("6")
	h.typeIn("abcd")
	for _, key := range []string{keyLeft, keyLeft, "X", keyBack, keyBack, keyUp, keyDown, keyRight} {
		h.typeIn(key)
	}
	if hlID(h.k) != "reject-session" || h.k.st.open < 0 {
		t.Fatalf("F7: a key in a field moved the grid's highlight or closed it: %q", hlID(h.k))
	}
	h.typeIn("\x01Z") // ctrl+a, then Z at the start
	h.typeIn(keyEnter)
	selected(t, h, "reject-session", "Zacd")
}

// fieldTabKeepsText: Tab in a field asks for another prompt; the text is
// kept for the next Show (F8).
func fieldTabKeepsText(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn("draft")
	h.typeIn(keyTab)
	h.typeIn(keyShiftTab)
	if got := h.kinds(); !slices.Equal(got, []CardEventKind{CardNext, CardPrevious}) || h.k.st.open < 0 {
		t.Fatalf("F8: Tab in a field gave %v", got)
	}
	h.k.Hide()
	h.k.Show(60, h.now)
	h.drain()
	if !strings.Contains(h.text(), "Other…: draft") {
		t.Errorf("F8: the text was lost: %s", h.text())
	}
}

// fieldPaste: a bracketed paste is inserted, one line, cleaned; it never
// submits (F9).
func fieldPaste(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn(pasteOpen + "line one\nline two\r\n\x1b[2Jend" + pasteClose)
	if h.sel != nil || h.k.st.open < 0 {
		t.Fatalf("F9: a paste submitted: %+v", h.sel)
	}
	h.typeIn(keyEnter)
	if h.sel == nil || strings.ContainsAny(h.sel.Text, "\n\r\x1b") || !strings.HasPrefix(h.sel.Text, "line one line two") || !strings.HasSuffix(h.sel.Text, "end") {
		t.Errorf("F9: the pasted text is %+v", h.sel)
	}
}

// fieldLimit: text over WithTextLimit is cut, by typing and by paste (F11).
func fieldLimit(t *testing.T) {
	h := newHost(t, 60, decision(), WithTextLimit(6))
	h.typeIn("4")
	h.typeIn("abcdefgh")
	h.typeIn(pasteOpen + "XYZ" + pasteClose)
	h.typeIn(keyEnter)
	selected(t, h, "other", "abcdef")
	h = newHost(t, 60, decision(), WithTextLimit(4))
	h.typeIn("4")
	h.typeIn(pasteOpen + "éééé" + pasteClose)
	h.typeIn(keyEnter)
	if h.sel == nil || h.sel.Text != "éé" {
		t.Errorf("F11: the limit is cut on a cluster: %+v", h.sel)
	}
	h = newHost(t, 60, decision())
	if h.k.cfg.textLimit != DefaultTextLimit {
		t.Errorf("F11: the default limit is %d", h.k.cfg.textLimit)
	}
}

var fieldCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"other_open", fieldOtherOpen},
	{"reason_open", fieldReasonOpen},
	{"other_submit", fieldOtherSubmit},
	{"other_empty", fieldOtherEmpty},
	{"reason_skip", fieldReasonSkip},
	{"back", fieldBack},
	{"digits_are_text", fieldDigitsAreText},
	{"edit", fieldEdit},
	{"tab_keeps_text", fieldTabKeepsText},
	{"paste", fieldPaste},
	{"limit", fieldLimit},
	{"no_colour", fieldNoColour},
}

func TestCardField(t *testing.T) {
	for _, c := range fieldCases {
		t.Run(c.name, c.run)
	}
}

// resizeStackUnstack: a resize across the stacking width, both ways, keeps
// the highlight, an open field and its text, and the details shown (L4).
func resizeStackUnstack(t *testing.T) {
	h := newHost(t, 100, withDetails())
	h.typeIn("?")
	h.typeIn(keyDown)
	h.typeIn(keyRight)
	h.typeIn(keyEnter)
	h.typeIn("kept")
	for _, w := range []int{40, 100, 36, 100} {
		h.scr.Resize(w, inline.ReflowDown)
		h.k.Resize(w, h.now)
		h.drain()
		h.typeIn("")
		if hlID(h.k) != "reject-session" || h.k.st.open < 0 || !h.k.st.details {
			t.Fatalf("L4: at %d the highlight is %q, field open %v, details %v", w, hlID(h.k), h.k.st.open >= 0, h.k.st.details)
		}
		if got := h.text(); !strings.Contains(got, "kept") || !strings.Contains(got, "the full command") {
			t.Errorf("L4: at %d the text or the details are gone: %s", w, got)
		}
	}
}

// resizeStackUnstackNoDetails: the same with the details hidden stays hidden
// (L4).
func resizeStackUnstackNoDetails(t *testing.T) {
	h := newHost(t, 100, withDetails())
	h.typeIn(keyRight)
	h.scr.Resize(40, inline.ReflowDown)
	h.k.Resize(40, h.now)
	h.drain()
	h.typeIn("")
	if hlID(h.k) != "allow-session" || h.k.st.details {
		t.Errorf("L4: the highlight is %q, details %v", hlID(h.k), h.k.st.details)
	}
}

var resizeCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"stack_unstack", resizeStackUnstack},
	{"stack_unstack_hidden", resizeStackUnstackNoDetails},
}

func TestCardResize(t *testing.T) {
	for _, c := range resizeCases {
		t.Run(c.name, c.run)
	}
}

// screenReflow: a re-wrap on a resize, by each kind the terminal may have,
// raw and cooked: the region redraws and the card's rows are those of the
// new width (L7).
func screenReflow(t *testing.T) {
	for _, kind := range []inline.Reflow{inline.ReflowDown, inline.ReflowKeepRow, inline.ReflowCut} {
		for _, cooked := range []bool{false, true} {
			r := inline.NewRegion(inline.WithReflow(kind))
			h := &host{t: t, scr: inlinetest.NewScreen(60, 40, ansi.WcWidth), now: time.Unix(1, 0)}
			h.scr.Cooked = cooked
			h.scr.Answer = func(reply string) { h.replies = append(h.replies, reply...) }
			h.k = mk(t, permission(), WithRegion(r))
			h.k.Show(60, h.now)
			h.drain()
			h.scr.Resize(40, kind)
			h.k.Resize(40, h.now)
			h.drain()
			h.typeIn("")
			want, _, _ := h.k.View(40)
			if got := h.scr.Lines()[:len(want)]; !slices.Equal(got, want) {
				t.Errorf("L7: reflow %v cooked %v: after the resize\n%q\nwant\n%q", kind, cooked, got, want)
			}
		}
	}
}

// screenHeight: a card taller than its region's height keeps the highlighted
// choice on the screen, the cursor on it (L15).
func screenHeight(t *testing.T) {
	c := many(12)
	r := inline.NewRegion(inline.WithHeight(6))
	h := &host{t: t, scr: inlinetest.NewScreen(60, 12, ansi.WcWidth), now: time.Unix(1, 0)}
	h.scr.Answer = func(reply string) { h.replies = append(h.replies, reply...) }
	h.k = mk(t, c, WithRegion(r))
	h.k.Show(60, h.now)
	h.drain()
	for range 11 {
		h.typeIn(keyDown)
	}
	if !strings.Contains(h.text(), "offer 12") {
		t.Errorf("L15: the highlighted choice is off the screen: %s", h.text())
	}
	rows, row, _ := h.k.View(60)
	if !strings.Contains(rows[row], "offer 12") {
		t.Errorf("L15: the cursor row is %q", rows[row])
	}
}

var screenCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"reflow", screenReflow},
	{"height", screenHeight},
	{"reflow_while_hidden", screenReflowWhileHidden},
}

func TestCardScreen(t *testing.T) {
	for _, c := range screenCases {
		t.Run(c.name, c.run)
	}
}

// bytesMove: one move of the highlight writes at most the changed rows' text
// and 40 bytes (L14).
func bytesMove(t *testing.T) {
	h := newHost(t, 100, permission())
	rows0, _, _ := h.k.View(100)
	h.writes = nil
	h.typeIn(keyDown)
	rows1, _, _ := h.k.View(100)
	budget := 40
	for i := range rows0 {
		if rows0[i] != rows1[i] {
			budget += len(rows1[i])
		}
	}
	if got := len(h.wrote()); got > budget {
		t.Errorf("L14: a move wrote %d bytes, over %d", got, budget)
	}
}

// bytesTyping: one key typed in an open field writes at most the changed
// text and 40 bytes (L14).
func bytesTyping(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn("5")
	h.typeIn(strings.Repeat("x", 60))
	rows0, _, _ := h.k.View(100)
	h.writes = nil
	h.typeIn("y")
	rows1, _, _ := h.k.View(100)
	budget := 40
	for i := range rows0 {
		if rows0[i] != rows1[i] {
			budget += len(rows1[i])
		}
	}
	if got := len(h.wrote()); got > budget {
		t.Errorf("L14: a key in a field wrote %d bytes, over %d", got, budget)
	}
}

var bytesCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"move", bytesMove},
	{"typing", bytesTyping},
}

func TestCardBytes(t *testing.T) {
	for _, c := range bytesCases {
		t.Run(c.name, c.run)
	}
}

// fieldNoColour: a field never keeps colour, whatever the rules keep: a
// paste of a colour sequence, backspace, cursor moves and typing leave no
// escape byte in the field, in what is drawn or in the selection (S12).
func fieldNoColour(t *testing.T) {
	h := newHost(t, 60, decision(), WithRules(safetext.StatusLine()))
	h.typeIn("4")
	h.typeIn(pasteOpen + "\x1b[31mred" + pasteClose)
	for _, key := range []string{keyBack, keyLeft, keyRight, "x"} {
		h.typeIn(key)
	}
	rows, _, _ := h.k.View(60)
	if strings.Contains(strings.Join(rows, "\n"), "\x1b") {
		t.Errorf("S12: an escape byte is drawn in the field: %q", rows)
	}
	h.typeIn(pasteOpen + "\x1b[3" + pasteClose)
	h.typeIn("1m")
	h.typeIn(keyEnter)
	if h.sel == nil || strings.Contains(h.sel.Text, "\x1b") || h.sel.Text != "rex1m" {
		t.Errorf("S12: the selection's text is %+v, want rex1m with no escape", h.sel)
	}
	// Rules that mark what they remove: the colour is marked, not kept.
	v := safetext.StatusLine()
	v.Visible = true
	h = newHost(t, 60, decision(), WithRules(v))
	h.typeIn("4")
	h.typeIn(pasteOpen + "\x1b[31mred" + pasteClose)
	h.typeIn(keyEnter)
	if h.sel == nil || h.sel.Text != "␛red" {
		t.Errorf("S12: a pasted colour under rules that mark is %+v, want it marked", h.sel)
	}
	// Typed text that carries a sequence, from a decoder that is hostile or
	// wrong, is cleaned too.
	h = newHost(t, 60, decision(), WithRules(safetext.StatusLine()))
	h.typeIn("4")
	h.k.HandleInput(termkey.Input{Kind: termkey.InputKey, Key: termkey.KeyEvent{Code: 'x', Text: "x\x1b[31m"}}, h.now)
	h.drain()
	h.typeIn(keyEnter)
	if h.sel == nil || h.sel.Text != "x" {
		t.Errorf("S12: typed text with a sequence is %+v, want x", h.sel)
	}
	// Text outside a field keeps what the rules keep.
	c := decision()
	c.List[0].Label = "\x1b[31mred"
	if out := text(mk(t, c, WithRules(safetext.StatusLine())), 60); !strings.Contains(out, "\x1b[31mred") {
		t.Errorf("S12: a label lost the colour the rules keep: %q", out)
	}
}

// screenReflowWhileHidden: the terminal resizes, by each kind, while no card
// is shown; the next Show draws at the new width (S13, H3).
func screenReflowWhileHidden(t *testing.T) {
	for _, kind := range []inline.Reflow{inline.ReflowDown, inline.ReflowKeepRow, inline.ReflowCut} {
		r := inline.NewRegion(inline.WithReflow(kind))
		h := &host{t: t, scr: inlinetest.NewScreen(60, 40, ansi.WcWidth), now: time.Unix(1, 0)}
		h.scr.Answer = func(reply string) { h.replies = append(h.replies, reply...) }
		h.k = mk(t, permission(), WithRegion(r))
		h.k.Show(60, h.now)
		h.drain()
		h.k.Hide()
		h.scr.Resize(40, kind)
		h.k.Show(40, h.now)
		h.drain()
		h.typeIn("")
		want, _, _ := h.k.View(40)
		if got := h.scr.Lines()[:len(want)]; !slices.Equal(got, want) {
			t.Errorf("S13: reflow %v with no card shown: after Show\n%q\nwant\n%q", kind, got, want)
		}
	}
}
