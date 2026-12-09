package card

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/inline"
	"github.com/maccavelli/go-tui-lib/v2/inline/inlinetest"
)

// sharedHost is a screen several cards share, one region.
func sharedHost(t *testing.T, columns int, cards ...Content) (*host, []*Card) {
	t.Helper()
	r := inline.NewRegion()
	var ks []*Card
	for _, c := range cards {
		ks = append(ks, mk(t, c, WithRegion(r)))
	}
	h := &host{t: t, scr: inlinetest.NewScreen(columns, 40, ansi.WcWidth), now: time.Unix(1, 0)}
	h.scr.Answer = func(reply string) { h.replies = append(h.replies, reply...) }
	h.k = ks[0]
	return h, ks
}

// drainAll drains every card into the one screen, and reports each's writes.
func (h *host) drainAll(ks ...*Card) map[*Card]int {
	n := map[*Card]int{}
	for _, k := range ks {
		for e := k.NextEvent(); e.Kind != CardNone; e = k.NextEvent() {
			if e.Kind == CardWrite {
				n[k]++
				_, _ = h.scr.Write([]byte(e.Data))
			}
		}
	}
	return n
}

// engineHostCancel: the host's Cancel ends a card canceled, with a field
// open too, and a shown card echoes "cancel" (K10).
func engineHostCancel(t *testing.T) {
	h := newHost(t, 60, decision())
	h.k.Cancel()
	h.drain()
	if h.sel == nil || !h.sel.Canceled || h.dones != 1 || !strings.Contains(h.text(), "cancel") {
		t.Errorf("K10: Cancel gave %+v and the screen %s", h.sel, h.text())
	}
	h = newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn("abc")
	h.k.Cancel()
	h.drain()
	if h.sel == nil || !h.sel.Canceled || h.sel.Text != "" {
		t.Errorf("K10: Cancel with a field open gave %+v", h.sel)
	}
	h.k.Cancel()
	h.drain()
	if h.dones != 1 {
		t.Errorf("K10: a second Cancel gave another done event")
	}
}

// engineNoTimeout: a card waits for input indefinitely (K15).
func engineNoTimeout(t *testing.T) {
	h := newHost(t, 60, decision())
	if _, ok := h.k.Timeout(); ok {
		t.Fatal("K15: a card at rest has a deadline")
	}
	h.k.HandleTimeout(h.now.Add(24 * time.Hour))
	h.drain()
	if h.sel != nil || len(h.kinds()) != 0 || hlID(h.k) != "md" {
		t.Errorf("K15: a day passed and the card did something: %+v", h.sel)
	}
}

// engineInputBeforeShow: input before the first Show is ignored (K16).
func engineInputBeforeShow(t *testing.T) {
	k := mk(t, decision())
	var dec = h0()
	for _, in := range dec.Flush(dec.Decode([]byte("1"), nil)) {
		k.HandleInput(in, time.Unix(1, 0))
	}
	if e := k.NextEvent(); e.Kind != CardNone {
		t.Errorf("K16: a digit before Show gave %+v", e)
	}
	k.Show(60, time.Unix(1, 0))
	if e := k.NextEvent(); e.Kind != CardWrite {
		t.Errorf("K16: Show drew nothing: %+v", e)
	}
}

// engineShowSwitch: Show after another card drew in the shared region
// replaces its rows, at an unchanged width (L11).
func engineShowSwitch(t *testing.T) {
	a := decision()
	b := many(3)
	b.Subject = "the second card"
	h, ks := sharedHost(t, 60, a, b)
	ks[0].Show(60, h.now)
	h.drainAll(ks...)
	if !strings.Contains(h.text(), "Which format") {
		t.Fatalf("L11: the first card is not drawn: %s", h.text())
	}
	ks[0].Hide()
	ks[1].Show(60, h.now)
	h.drainAll(ks...)
	if !strings.Contains(h.text(), "the second card") || strings.Contains(h.text(), "Which format") {
		t.Errorf("L11: the second card does not replace the first at an unchanged width: %s", h.text())
	}
	ks[1].Hide()
	ks[0].Show(60, h.now)
	h.drainAll(ks...)
	if !strings.Contains(h.text(), "Which format") || strings.Contains(h.text(), "the second card") {
		t.Errorf("L11: the first card does not return: %s", h.text())
	}
}

// engineUpdate: new content while shown is drawn, the highlight kept by ID;
// invalid content leaves the card as it was; a hidden card writes nothing
// (L12).
func engineUpdate(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn(keyDown)
	h.typeIn(keyRight)
	c := permission()
	c.Index, c.Count = 3, 5
	c.Extra = []Offer{{ID: "all", Label: "Approve all 5 once"}, {ID: "none", Label: "Reject all"}}
	if err := h.k.Update(c); err != nil {
		t.Fatalf("L12: Update: %v", err)
	}
	h.drain()
	if hlID(h.k) != "reject-session" || !strings.Contains(h.text(), "3 of 5") || !strings.Contains(h.text(), "Reject all") {
		t.Errorf("L12: after Update the highlight is %q and the screen %s", hlID(h.k), h.text())
	}
	before := h.text()
	h.writes = nil
	bad := permission()
	bad.List = []Offer{{ID: "x", Label: "x"}}
	if err := h.k.Update(bad); !errors.Is(err, ErrContent) {
		t.Fatalf("L12: Update(bad) = %v", err)
	}
	h.drain()
	if h.text() != before || len(h.writes) != 0 {
		t.Errorf("L12: a refused Update changed the card")
	}
	// A field stays open, with its text, while its offer remains.
	h.typeIn(keyEnter)
	h.typeIn("why")
	c2 := c
	c2.Index = 4
	if err := h.k.Update(c2); err != nil {
		t.Fatal(err)
	}
	h.drain()
	if h.k.st.open < 0 || !strings.Contains(h.text(), "why") {
		t.Errorf("L12: the field was lost by an Update that kept its offer: %s", h.text())
	}
	c3 := c
	c3.Grid.Rows = c3.Grid.Rows[:1]
	if err := h.k.Update(c3); err != nil {
		t.Fatal(err)
	}
	if h.k.st.open >= 0 {
		t.Error("L12: the field stayed open after its offer left")
	}
	// A hidden card keeps the content and writes nothing.
	k := mk(t, decision())
	k.Show(60, time.Unix(1, 0))
	k.NextEvent()
	k.Hide()
	if err := k.Update(many(2)); err != nil {
		t.Fatal(err)
	}
	if e := k.NextEvent(); e.Kind != CardNone {
		t.Errorf("L12: Update on a hidden card wrote %+v", e)
	}
	if hlID(k) != "o1" {
		t.Errorf("L12: the hidden card keeps the old content: %q", hlID(k))
	}
}

// engineEcho: what stays in the scrollback when a card is done (L13).
func engineEcho(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("1")
	text := h.text()
	if strings.Contains(text, "╭") || !strings.Contains(text, "Decision · 1 of 4 · Which format") || !strings.Contains(text, "❯ Use a JSON file") {
		t.Errorf("L13: the scrollback is %q", text)
	}
	if lines := strings.Count(strings.TrimRight(text, "\n"), "\n") + 1; lines != 2 {
		t.Errorf("L13: %d rows left, want the title and the answer", lines)
	}
	h = newHost(t, 60, decision(), WithoutEcho())
	h.typeIn("1")
	if strings.TrimSpace(h.text()) != "" {
		t.Errorf("L13: WithoutEcho left %q", h.text())
	}
	h = newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn("my text")
	h.typeIn(keyEnter)
	if !strings.Contains(h.text(), "Other…: my text") {
		t.Errorf("L13: the echo with the field's text: %q", h.text())
	}
}

// engineEvents: the seven kinds, and their tokens (E1).
func engineEvents(t *testing.T) {
	seen := map[CardEventKind]bool{}
	h := newHost(t, 100, withDetails())
	for _, key := range []string{keyTab, keyShiftTab, "?", keyEsc, keyEnter} {
		h.typeIn(key)
	}
	for _, e := range h.log {
		seen[e.Kind] = true
	}
	h2 := newHost(t, 100, withDetails())
	h2.typeIn("1")
	seen[CardWrite] = len(h2.writes) > 0
	seen[CardDone] = h2.dones == 1
	seen[CardNone] = h2.k.NextEvent().Kind == CardNone
	tokens := []string{"none", "write", "done", "next", "previous", "skip", "details"}
	for i, k := range []CardEventKind{CardNone, CardWrite, CardDone, CardNext, CardPrevious, CardSkip, CardDetails} {
		if k.String() != tokens[i] {
			t.Errorf("E1: the token of %d is %q, want %q", k, k.String(), tokens[i])
		}
		if !seen[k] {
			t.Errorf("E1: no %v event in a run", k)
		}
		b, err := k.MarshalText()
		var back CardEventKind
		if err != nil || back.UnmarshalText(b) != nil || back != k || string(b) != k.String() {
			t.Errorf("E1: %v does not round-trip: %q, %v", k, b, err)
		}
	}
	if CardEventKind(99).String() != "CardEventKind(99)" {
		t.Errorf("E1: an unnamed kind prints %q", CardEventKind(99))
	}
}

// engineHiddenIsSilent: a hidden card writes nothing, however it is driven,
// and has no deadline; it can still end (H1).
func engineHiddenIsSilent(t *testing.T) {
	for _, hide := range []bool{false, true} {
		k := mk(t, permission())
		if hide {
			k.Show(100, time.Unix(1, 0))
			k.Hide()
			for e := k.NextEvent(); e.Kind != CardNone; e = k.NextEvent() {
			}
		}
		now := time.Unix(1, 0)
		k.Resize(60, now)
		if err := k.Update(permission()); err != nil {
			t.Fatal(err)
		}
		var dec = h0()
		for _, in := range dec.Flush(dec.Decode([]byte("1\r\x1b[B"), nil)) {
			k.HandleInput(in, now)
		}
		k.HandleTimeout(now.Add(time.Hour))
		if _, ok := k.Timeout(); ok {
			t.Errorf("H1: a hidden card (hide=%v) has a deadline", hide)
		}
		if err := k.Finish("nope", ""); !errors.Is(err, ErrContent) {
			t.Errorf("H1: Finish(unknown) = %v", err)
		}
		k.Cancel()
		var kinds []CardEventKind
		for e := k.NextEvent(); e.Kind != CardNone; e = k.NextEvent() {
			kinds = append(kinds, e.Kind)
		}
		if !slices.Equal(kinds, []CardEventKind{CardDone}) {
			t.Errorf("H1: a hidden card (hide=%v) gave %v, want one done event and no write", hide, kinds)
		}
	}
}

// engineHiddenTimeout: a hidden card does not report the region's wait
// (H1, A2.4).
func engineHiddenTimeout(t *testing.T) {
	h, ks := sharedHost(t, 60, decision(), decision())
	ks[0].Show(60, h.now)
	h.drainAll(ks...)
	h.scr.Resize(40, inline.ReflowDown)
	ks[0].Resize(40, h.now)
	h.drainAll(ks...)
	if _, ok := ks[0].Timeout(); !ok {
		t.Fatal("H1: the shown card does not report the region's wait for the cursor")
	}
	if _, ok := ks[1].Timeout(); ok {
		t.Error("H1: a hidden card reports the region's wait")
	}
	ks[1].HandleTimeout(h.now.Add(time.Hour))
	if e := ks[1].NextEvent(); e.Kind != CardNone {
		t.Errorf("H1: a hidden card's HandleTimeout wrote %+v", e)
	}
}

// engineShowWidth: Show gives the region its width first, and draws at it
// (H2).
func engineShowWidth(t *testing.T) {
	k := mk(t, decision())
	scr := inlinetest.NewScreen(40, 40, ansi.WcWidth)
	k.Show(40, time.Unix(1, 0))
	for e := k.NextEvent(); e.Kind != CardNone; e = k.NextEvent() {
		_, _ = scr.Write([]byte(e.Data))
	}
	want, _, _ := k.View(40)
	if got := scr.Lines()[:len(want)]; !slices.Equal(got, want) {
		t.Errorf("H2: Show at 40 drew %q, want %q", got, want)
	}
}

// engineShowNow: Show's time reaches the region's resize and the arm delay
// (W1).
func engineShowNow(t *testing.T) {
	h, ks := sharedHost(t, 60, decision(), decision())
	ks[0].Show(60, h.now)
	h.drainAll(ks...)
	ks[0].Hide()
	h.scr.Resize(40, inline.ReflowDown)
	later := h.now.Add(7 * time.Second)
	ks[1].Show(40, later)
	h.drainAll(ks...)
	due, ok := ks[1].Timeout()
	if !ok || !due.After(later) || due.After(later.Add(time.Minute)) {
		t.Errorf("W1: the region's wait is due at %v, want it counted from %v", due, later)
	}
}

// engineHideLeavesRows: Hide writes nothing; the rows stay on the screen
// until another card draws over them or the host clears the region (H3).
func engineHideLeavesRows(t *testing.T) {
	h := newHost(t, 60, decision())
	before := h.text()
	h.writes = nil
	h.k.Hide()
	h.drain()
	if got := h.wrote(); got != "" || h.text() != before || !strings.Contains(h.text(), "Which format") {
		t.Errorf("H3: Hide wrote %q, the screen %q", got, h.text())
	}
}

// engineFinishShown: Finish ends a shown card as if the offer was chosen,
// its echo in the scrollback; after done, nothing (N1).
func engineFinishShown(t *testing.T) {
	h := newHost(t, 100, permission())
	if err := h.k.Finish("allow-session", ""); err != nil {
		t.Fatal(err)
	}
	h.drain()
	selected(t, h, "allow-session", "")
	if !strings.Contains(h.text(), "❯ allow session") || strings.Contains(h.text(), "cancel") {
		t.Errorf("N1: the echo is %q", h.text())
	}
	if err := h.k.Finish("allow-once", ""); err != nil {
		t.Errorf("N1: Finish after done = %v", err)
	}
	h.drain()
	if h.dones != 1 {
		t.Error("N1: Finish after done gave another done event")
	}
}

// engineFinishUnknownID: an ID no offer has is ErrContent, the card live
// (N2).
func engineFinishUnknownID(t *testing.T) {
	h := newHost(t, 100, permission())
	if err := h.k.Finish("nope", ""); !errors.Is(err, ErrContent) {
		t.Fatalf("N2: Finish(unknown) = %v", err)
	}
	h.drain()
	h.typeIn(keyEnter)
	selected(t, h, "allow-once", "")
}

// engineCancelWithEcho: the host's words are the echo, cleaned (N3).
func engineCancelWithEcho(t *testing.T) {
	h := newHost(t, 100, permission())
	h.k.CancelWith("withdrawn: run \x1b[2Jtests")
	h.drain()
	if h.sel == nil || !h.sel.Canceled || strings.Contains(h.text(), "\x1b") || !strings.Contains(h.text(), "withdrawn: run") || strings.Contains(h.text(), "cancel") {
		t.Errorf("N3: CancelWith gave %+v and the screen %q", h.sel, h.text())
	}
}

// engineApproveAllSiblings: "Approve all": the shown card and its hidden
// siblings are finished by the host; only the shown one echoes (N4).
func engineApproveAllSiblings(t *testing.T) {
	h, ks := sharedHost(t, 100, permission(), permission(), permission())
	ks[0].Show(100, h.now)
	h.drainAll(ks...)
	var writes map[*Card]int
	for _, k := range ks {
		if err := k.Finish("allow-once", ""); err != nil {
			t.Fatal(err)
		}
	}
	writes = h.drainAll(ks...)
	if writes[ks[0]] == 0 || writes[ks[1]] != 0 || writes[ks[2]] != 0 {
		t.Errorf("N4: the writes are %v, want the shown card's alone", writes)
	}
	if n := strings.Count(h.text(), "❯ allow once"); n != 1 {
		t.Errorf("N4: %d echoes on the screen: %q", n, h.text())
	}
}

// engineSettledByRule: a prompt settled by a rule while shown, with a field
// open, is finished or withdrawn by the host (N5).
func engineSettledByRule(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn("5")
	h.typeIn("typed")
	if err := h.k.Finish("reject-session", ""); err != nil {
		t.Fatal(err)
	}
	h.drain()
	selected(t, h, "reject-session", "")
	h = newHost(t, 100, permission())
	h.typeIn("5")
	h.k.CancelWith("settled by a rule")
	h.drain()
	if h.sel == nil || !h.sel.Canceled || !strings.Contains(h.text(), "settled by a rule") {
		t.Errorf("N5: CancelWith with a field open: %+v %q", h.sel, h.text())
	}
}

// engineFinishRequiredEmpty: a required field cannot be finished with no
// text (N6).
func engineFinishRequiredEmpty(t *testing.T) {
	h := newHost(t, 60, decision())
	for _, text := range []string{"", "   "} {
		if err := h.k.Finish("other", text); !errors.Is(err, ErrContent) {
			t.Errorf("N6: Finish(other, %q) = %v", text, err)
		}
	}
	h.drain()
	if h.sel != nil {
		t.Fatal("N6: the card ended")
	}
	if err := h.k.Finish("other", " the text "); err != nil {
		t.Fatal(err)
	}
	h.drain()
	selected(t, h, "other", "the text")
}

// engineFinishTextWithoutField: text for an offer with no field is
// ErrContent (N7); an optional field takes it or not.
func engineFinishTextWithoutField(t *testing.T) {
	h := newHost(t, 100, permission())
	if err := h.k.Finish("allow-once", "text"); !errors.Is(err, ErrContent) {
		t.Fatalf("N7: Finish(allow-once, text) = %v", err)
	}
	h.drain()
	if h.sel != nil {
		t.Fatal("N7: the card ended")
	}
	if err := h.k.Finish("reject-once", "no"); err != nil {
		t.Fatal(err)
	}
	h.drain()
	selected(t, h, "reject-once", "no")
}

// engineRawIDs: an ID with spaces and an escape sequence is returned byte
// for byte, and never drawn (I1).
func engineRawIDs(t *testing.T) {
	c := decision()
	c.List[0].ID = "a b\x1b[2J "
	h := newHost(t, 60, c)
	h.typeIn("1")
	selected(t, h, "a b\x1b[2J ", "")
	if strings.Contains(h.text(), "a b") {
		t.Errorf("I1: the ID is drawn: %q", h.text())
	}
}

var engineCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"host_cancel", engineHostCancel},
	{"no_timeout", engineNoTimeout},
	{"input_before_show", engineInputBeforeShow},
	{"show_switch", engineShowSwitch},
	{"update", engineUpdate},
	{"echo", engineEcho},
	{"events", engineEvents},
	{"hidden_is_silent", engineHiddenIsSilent},
	{"hidden_timeout", engineHiddenTimeout},
	{"show_width", engineShowWidth},
	{"show_now", engineShowNow},
	{"show_after_other_width", engineShowAfterOtherWidth},
	{"hide_leaves_rows", engineHideLeavesRows},
	{"finish_shown", engineFinishShown},
	{"finish_unknown_id", engineFinishUnknownID},
	{"cancel_with_echo", engineCancelWithEcho},
	{"approve_all_siblings", engineApproveAllSiblings},
	{"settled_by_rule", engineSettledByRule},
	{"finish_required_empty", engineFinishRequiredEmpty},
	{"finish_text_without_field", engineFinishTextWithoutField},
	{"raw_ids", engineRawIDs},
}

func TestCardEngine(t *testing.T) {
	for _, c := range engineCases {
		t.Run(c.name, c.run)
	}
}

// engineShowAfterOtherWidth: a card hidden while another gave the shared
// region a new width draws at the width it is shown at, the rows not cut at
// the region's old one (S13).
func engineShowAfterOtherWidth(t *testing.T) {
	h, ks := sharedHost(t, 80, permission(), decision())
	a, b := ks[0], ks[1]
	show := func(k *Card, width int) {
		h.k = k
		k.Show(width, h.now)
		h.drain()
		h.typeIn("")
	}
	show(a, 80)
	a.Hide()
	h.scr.Resize(60, inline.ReflowDown)
	show(b, 60)
	b.Hide()
	a.Resize(80, h.now) // hidden: stored only
	h.scr.Resize(80, inline.ReflowDown)
	show(a, 80)
	want, _, _ := a.View(80)
	if got := h.scr.Lines()[:len(want)]; !slices.Equal(got, want) {
		t.Errorf("S13: the first card, shown again at 80, draws\n%q\nwant\n%q", got, want)
	}
}
