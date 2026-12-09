package card

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-tui-lib/v2/keymap"
)

// hlID is the ID of the highlighted offer.
func hlID(k *Card) string { return k.m.items[k.st.hl].id }

// many is a list card of n offers, o1 to on.
func many(n int) Content {
	c := Content{Subject: "pick one"}
	for i := 1; i <= n; i++ {
		c.List = append(c.List, Offer{ID: fmt.Sprintf("o%d", i), Label: fmt.Sprintf("offer %d", i)})
	}
	return c
}

// withDetails is permission() with a block of details.
func withDetails() Content {
	c := permission()
	c.Details = []string{"the full command", "and its arguments"}
	return c
}

func selected(t *testing.T, h *host, id, text string) {
	t.Helper()
	if h.sel == nil || h.sel.ID != id || h.sel.Text != text || h.sel.Canceled || h.dones != 1 {
		t.Errorf("the selection is %+v after %d done events, want %q with %q", h.sel, h.dones, id, text)
	}
}

// keysDefaultHighlight: where the highlight starts (V8).
func keysDefaultHighlight(t *testing.T) {
	grid := permission()
	grid.Grid.Rows[1].Cells[1].Recommended = true
	for _, c := range []struct {
		name string
		c    Content
		want string
	}{
		{"recommended", decision(), "md"},
		{"default_names_one", func() Content { c := decision(); c.Default = "yaml"; return c }(), "yaml"},
		{"first", many(3), "o1"},
		{"grid_default", permission(), "allow-once"},
		{"grid_recommended", func() Content { g := grid; g.Default = ""; return g }(), "reject-session"},
		{"default_is_extra", func() Content { c := permission(); c.Default = "all"; return c }(), "all"},
	} {
		if got := hlID(mk(t, c.c)); got != c.want {
			t.Errorf("V8: %s: the highlight starts on %q, want %q", c.name, got, c.want)
		}
	}
}

// keysMoreThanNine: eleven offers, all drawn; the digits pick the first nine
// (V9).
func keysMoreThanNine(t *testing.T) {
	h := newHost(t, 60, many(11))
	h.typeIn("0")
	h.typeIn("1")
	selected(t, h, "o1", "")
	h = newHost(t, 60, many(11))
	for range 9 {
		h.typeIn(keyDown)
	}
	if hlID(h.k) != "o10" {
		t.Fatalf("V9: nine downs reach %q, want o10", hlID(h.k))
	}
	if !strings.Contains(h.text(), "offer 10") || !strings.Contains(h.text(), "offer 11") || !strings.Contains(h.text(), "1-9 pick") {
		t.Errorf("V9: the rows or the hint: %s", h.text())
	}
	h.typeIn(keyEnter)
	selected(t, h, "o10", "")
	h = newHost(t, 60, many(11))
	h.typeIn("9")
	selected(t, h, "o9", "")
}

// keysMissingCellDigit: a missing cell's digit does nothing; the others keep
// their numbers (V10).
func keysMissingCellDigit(t *testing.T) {
	c := permission()
	for i := range c.Grid.Rows {
		c.Grid.Rows[i].Cells = c.Grid.Rows[i].Cells[:1]
	}
	h := newHost(t, 100, c)
	h.typeIn("2")
	h.typeIn("6")
	if h.sel != nil || len(h.kinds()) != 0 {
		t.Fatalf("V10: a digit of a missing cell did something: %+v", h.sel)
	}
	h.typeIn("5")
	if h.k.st.open < 0 || h.k.m.items[h.k.st.open].id != "reject-once" {
		t.Errorf("V10: 5 does not open the reject-once field")
	}
	h = newHost(t, 100, c)
	h.typeIn("9")
	selected(t, h, "all", "")
}

// keysListMoves: up and down move, never wrap; left and right do nothing
// (K1).
func keysListMoves(t *testing.T) {
	h := newHost(t, 60, decision())
	var path []string
	for _, key := range []string{keyDown, keyDown, keyDown, keyUp, keyUp, keyUp, keyUp, keyLeft, keyRight} {
		h.typeIn(key)
		path = append(path, hlID(h.k))
	}
	want := []string{"yaml", "other", "other", "yaml", "md", "json", "json", "json", "json"}
	if !slices.Equal(path, want) {
		t.Errorf("K1: the highlight went %q, want %q", path, want)
	}
}

// keysGridMoves: the cursor in a grid (K2).
func keysGridMoves(t *testing.T) {
	h := newHost(t, 100, permission())
	var path []string
	for _, key := range []string{keyRight, keyRight, keyRight, keyRight, keyLeft, keyLeft, keyLeft, keyLeft, keyDown, keyLeft, keyUp, keyUp} {
		h.typeIn(key)
		path = append(path, hlID(h.k))
	}
	want := []string{"allow-session", "allow-project", "allow-everywhere", "allow-everywhere", "allow-project", "allow-session", "allow-once", "allow-once", "reject-once", "reject-once", "allow-once", "allow-once"}
	if !slices.Equal(path, want) {
		t.Errorf("K2: the highlight went %q, want %q", path, want)
	}
	h = newHost(t, 100, permission())
	h.typeIn(keyDown)
	h.typeIn(keyDown)
	h.typeIn(keyDown)
	if hlID(h.k) != "all" {
		t.Errorf("K2: down from the last row reaches %q, want the extra choice", hlID(h.k))
	}
	// A row with missing cells: down goes to the nearest present cell, left first.
	c := permission()
	c.Grid.Rows[1].Cells[1], c.Grid.Rows[1].Cells[3] = Offer{}, Offer{}
	h = newHost(t, 100, c)
	h.typeIn(keyRight)
	h.typeIn(keyDown)
	got1 := hlID(h.k)
	h.typeIn(keyUp)
	h.typeIn(keyRight)
	h.typeIn(keyRight)
	h.typeIn(keyDown)
	if got1 != "reject-once" || hlID(h.k) != "reject-project" {
		t.Errorf("K2: down from a column with no cell: %q and %q, want reject-once and reject-project", got1, hlID(h.k))
	}
}

// keysDigitIsEnter: a digit acts as Enter on its offer (K3).
func keysDigitIsEnter(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("1")
	selected(t, h, "json", "")
	h = newHost(t, 60, decision())
	h.typeIn("4")
	if h.sel != nil || h.k.st.open != 3 || hlID(h.k) != "other" {
		t.Errorf("K3: a digit on an offer with a field answered, or did not open it: %+v", h.sel)
	}
	h = newHost(t, 100, permission())
	h.typeIn("5")
	if h.sel != nil || h.k.st.open != 4 {
		t.Errorf("K3: a digit on a Reject cell answered without its field: %+v", h.sel)
	}
	h = newHost(t, 60, decision())
	h.typeIn("0")
	h.typeIn("7")
	h.typeIn("\x1b[49;5u") // ctrl+1
	if h.sel != nil || len(h.kinds()) != 0 {
		t.Errorf("K3: 0, a digit with no offer, or a digit with ctrl did something")
	}
}

// keysEnter: Enter selects the highlight; an offer with a field opens it (K4).
func keysEnter(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn(keyEnter)
	selected(t, h, "allow-once", "")
	h = newHost(t, 100, permission())
	h.typeIn(keyDown)
	h.typeIn(keyEnter)
	if h.sel != nil || h.k.st.open != 4 {
		t.Errorf("K4: Enter on a Reject cell answered with no field")
	}
}

// keysTabEvents: Tab and Shift-Tab ask for the next and previous prompt, at
// any prompt; the card stays live (K5).
func keysTabEvents(t *testing.T) {
	for _, index := range []int{1, 2, 4} {
		c := decision()
		c.Index = index
		h := newHost(t, 60, c)
		h.typeIn(keyTab)
		h.typeIn(keyShiftTab)
		if got := h.kinds(); !slices.Equal(got, []CardEventKind{CardNext, CardPrevious}) || h.sel != nil {
			t.Errorf("K5: prompt %d: the events are %v, selection %+v", index, got, h.sel)
		}
		h.typeIn(keyEnter)
		selected(t, h, "md", "")
	}
}

// keysTabSingle: a card alone has no next (K6).
func keysTabSingle(t *testing.T) {
	c := decision()
	c.Index, c.Count = 0, 1
	h := newHost(t, 100, c)
	h.typeIn(keyTab)
	h.typeIn(keyShiftTab)
	if got := h.kinds(); len(got) != 0 {
		t.Errorf("K6: Tab on a single prompt gave %v", got)
	}
	if strings.Contains(h.text(), "tab next") {
		t.Errorf("K6: the hint offers Tab: %s", h.text())
	}
}

// keysDetails: ? toggles the details and says so; with none, nothing (K7).
func keysDetails(t *testing.T) {
	h := newHost(t, 100, withDetails())
	h.typeIn("?")
	ev := h.log
	h.log = nil
	if len(ev) != 1 || ev[0].Kind != CardDetails || !ev[0].Shown || !strings.Contains(h.text(), "the full command") {
		t.Fatalf("K7: ? gave %+v, the screen %s", ev, h.text())
	}
	h.typeIn("?")
	ev = h.log
	if len(ev) != 1 || ev[0].Shown || strings.Contains(h.text(), "the full command") {
		t.Errorf("K7: the second ? gave %+v, the screen %s", ev, h.text())
	}
	h = newHost(t, 100, permission())
	h.typeIn("?")
	if got := h.kinds(); len(got) != 0 || strings.Contains(h.text(), "details") {
		t.Errorf("K7: with no details, ? gave %v, or the hint names it", got)
	}
}

// keysDetailsKitty: ? as a kitty terminal reports it is still ? (K7).
func keysDetailsKitty(t *testing.T) {
	// The keymap names a key by its text, so no card-side change is needed:
	// every report of ? gives the details (a probe of eight encodings found
	// none that did not).
	for _, enc := range []string{keyKitty, "\x1b[63;2u", "\x1b[47;2:1;63u", "\x1b[63u"} {
		h := newHost(t, 100, withDetails())
		h.typeIn(enc)
		if got := h.kinds(); !slices.Equal(got, []CardEventKind{CardDetails}) {
			t.Errorf("K7: %q gave %v", enc, got)
		}
	}
}

// keysEscape: Esc in the choices skips; the card stays live and unchanged
// (K8).
func keysEscape(t *testing.T) {
	h := newHost(t, 100, permission())
	before := h.text()
	h.typeIn(keyEsc)
	if got := h.kinds(); !slices.Equal(got, []CardEventKind{CardSkip}) || h.sel != nil || h.text() != before {
		t.Errorf("K8: Esc gave %v, the selection %+v", got, h.sel)
	}
}

// keysCtrlC: ctrl+c cancels, outside the keymap (K9).
func keysCtrlC(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn(keyCtrlC)
	if h.sel == nil || !h.sel.Canceled || h.sel.ID != "" || h.dones != 1 {
		t.Errorf("K9: ctrl+c gave %+v", h.sel)
	}
	if !strings.Contains(h.text(), "cancel") {
		t.Errorf("K9: no cancel left in the scrollback: %s", h.text())
	}
}

// keysCtrlCInField: ctrl+c cancels in a field too, and is not text (K9).
func keysCtrlCInField(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn("4")
	h.typeIn("ab")
	h.typeIn(keyCtrlC)
	if h.sel == nil || !h.sel.Canceled || h.sel.Text != "" {
		t.Errorf("K9: ctrl+c in a field gave %+v", h.sel)
	}
}

// keysIgnored: a key nothing names, a release, a key after done (K11).
func keysIgnored(t *testing.T) {
	h := newHost(t, 60, decision())
	for _, key := range []string{"x", "\x1b[15~", "\x1b[97;1:3u", "\x1b[1;1:3B", "\x1b[99;5:3u", "\x1b[13;1:3u"} {
		h.typeIn(key)
	}
	if h.sel != nil || len(h.kinds()) != 0 || hlID(h.k) != "md" {
		t.Errorf("K11: an unnamed key or a release did something: %+v at %s", h.sel, hlID(h.k))
	}
	h.typeIn("1")
	h.typeIn(keyEnter)
	h.typeIn(keyCtrlC)
	h.typeIn("2")
	selected(t, h, "json", "")
}

// keysKeymap: a program's keymap rebinds the moves; digits and ctrl+c stay
// outside it (K12).
func keysKeymap(t *testing.T) {
	var defs []keymap.Default
	for _, d := range DefaultRules() {
		if d.Command != MoveDownID {
			defs = append(defs, d)
		}
	}
	defs = append(defs, bind(CardScope, "j", MoveDownID))
	km, err := keymap.New(keymap.Settings{}, defs)
	if err != nil {
		t.Fatal(err)
	}
	h := newHost(t, 60, decision(), WithKeymap(km))
	h.typeIn(keyDown)
	if hlID(h.k) != "md" {
		t.Errorf("K12: the default key still moves: %q", hlID(h.k))
	}
	h.typeIn("j")
	if hlID(h.k) != "yaml" {
		t.Errorf("K12: the rebound key does not move: %q", hlID(h.k))
	}
	h.typeIn("4")
	h.typeIn(keyCtrlC)
	if h.sel == nil || !h.sel.Canceled {
		t.Errorf("K12: a digit or ctrl+c went through the keymap: %+v", h.sel)
	}
}

// keysWithoutDigits: digits do nothing; the numbers stay as labels (K13).
func keysWithoutDigits(t *testing.T) {
	h := newHost(t, 60, decision(), WithoutDigits())
	h.typeIn("1")
	h.typeIn("2")
	if h.sel != nil || len(h.kinds()) != 0 {
		t.Errorf("K13: a digit did something")
	}
	if !strings.Contains(h.text(), "3  Use a YAML") || strings.Contains(h.text(), "pick") {
		t.Errorf("K13: the numbers or the hint: %s", h.text())
	}
}

// keysSequenceWait: a key sequence the keymap waits on is ended by
// HandleTimeout once Timeout's time has come (K14).
func keysSequenceWait(t *testing.T) {
	defs := append(DefaultRules(), bind(CardScope, "g g", MoveDownID))
	km, err := keymap.New(keymap.Settings{}, defs)
	if err != nil {
		t.Fatal(err)
	}
	h := newHost(t, 60, decision(), WithKeymap(km))
	if _, ok := h.k.Timeout(); ok {
		t.Fatal("K14: a card with nothing pending has a deadline")
	}
	h.typeIn("g")
	due, ok := h.k.Timeout()
	if !ok || !due.After(h.now) {
		t.Fatalf("K14: a pending sequence has no Timeout: %v %v", due, ok)
	}
	h.k.HandleTimeout(h.now)
	if _, still := h.k.Timeout(); !still {
		t.Error("K14: the sequence ended before its time")
	}
	h.k.HandleTimeout(due)
	h.drain()
	if _, still := h.k.Timeout(); still || hlID(h.k) != "md" {
		t.Errorf("K14: the sequence did not end at its time, or moved: %q", hlID(h.k))
	}
	h.typeIn("g")
	h.typeIn("g")
	if hlID(h.k) != "yaml" {
		t.Errorf("K14: g g does not move: %q", hlID(h.k))
	}
}

// keysArmDelay: for the arm delay after the card first draws, Enter and
// digits are dropped; moves, Tab, ? and Esc act (K17).
func keysArmDelay(t *testing.T) {
	c := withDetails()
	h := newHost(t, 100, c, WithArmDelay(500*time.Millisecond))
	h.at(100 * time.Millisecond)
	h.typeIn(keyEnter)
	h.typeIn("2")
	if h.sel != nil {
		t.Fatalf("K17: Enter or a digit acted inside the delay: %+v", h.sel)
	}
	h.typeIn(keyRight)
	h.typeIn("?")
	h.typeIn(keyTab)
	h.typeIn(keyEsc)
	if got := h.kinds(); !slices.Equal(got, []CardEventKind{CardDetails, CardNext, CardSkip}) || hlID(h.k) != "allow-session" {
		t.Errorf("K17: inside the delay the events are %v at %q", got, hlID(h.k))
	}
	h.at(499 * time.Millisecond)
	h.typeIn(keyEnter)
	if h.sel != nil {
		t.Fatal("K17: Enter acted a millisecond early")
	}
	h.at(500 * time.Millisecond)
	h.typeIn(keyEnter)
	selected(t, h, "allow-session", "")
	// The delay counts from the Show that first drew, not from a later one.
	h2 := newHost(t, 100, c, WithArmDelay(time.Second))
	h2.k.Hide()
	h2.at(5 * time.Second)
	h2.k.Show(100, h2.now)
	h2.drain()
	h2.typeIn(keyEnter)
	if h2.sel == nil || h2.sel.ID != "allow-once" {
		t.Errorf("K17: a later Show started the delay again: Enter dropped at %v: %+v", h2.now, h2.sel)
	}
}

// keysStackedLeftRight: in a stacked grid, left and right move among the
// highlighted cell's row; up and down go through the list (K18).
func keysStackedLeftRight(t *testing.T) {
	h := newHost(t, 40, permission())
	if !h.k.stackedNow() {
		t.Fatal("K18: the grid is not stacked at 40 cells")
	}
	var path []string
	for _, key := range []string{keyRight, keyRight, keyLeft, keyDown, keyDown, keyRight, keyUp} {
		h.typeIn(key)
		path = append(path, hlID(h.k))
	}
	want := []string{"allow-session", "allow-project", "allow-session", "allow-project", "allow-everywhere", "allow-everywhere", "allow-project"}
	if !slices.Equal(path, want) {
		t.Errorf("K18: the highlight went %q, want %q", path, want)
	}
}

// keysUpFromExtra: up from the extra choices returns to the cell last
// highlighted, else the first present cell of the last row (K19).
func keysUpFromExtra(t *testing.T) {
	h := newHost(t, 100, permission())
	h.typeIn(keyRight)
	h.typeIn(keyRight)
	h.typeIn(keyDown)
	h.typeIn(keyDown)
	h.typeIn(keyUp)
	if hlID(h.k) != "reject-project" {
		t.Errorf("K19: up from the extra returns to %q, want the cell last highlighted", hlID(h.k))
	}
	c := permission()
	c.Default = "all"
	h = newHost(t, 100, c)
	h.typeIn(keyUp)
	if hlID(h.k) != "reject-once" {
		t.Errorf("K19: up from a default extra reaches %q, want the last row's first cell", hlID(h.k))
	}
}

// keysPasteNeverPicks: a paste outside a field is ignored (F10).
func keysPasteNeverPicks(t *testing.T) {
	h := newHost(t, 60, decision())
	h.typeIn(pasteOpen + "1" + pasteClose)
	h.typeIn(pasteOpen + "4\r" + pasteClose)
	if h.sel != nil || len(h.kinds()) != 0 || h.k.st.open >= 0 || hlID(h.k) != "md" {
		t.Errorf("F10: a paste picked or moved: %+v", h.sel)
	}
}

// keysWindowsBytes: the bytes Windows Terminal and the VT console send for
// the keys decode and act, Shift-Tab as CSI Z (A6).
func keysWindowsBytes(t *testing.T) {
	h := newHost(t, 100, withDetails())
	for _, b := range []string{"\x1b[B", "\x1b[C", "\x1b[Z", "\t", "?", "\x1b"} {
		h.typeIn(b)
	}
	got := h.kinds()
	want := []CardEventKind{CardPrevious, CardNext, CardDetails, CardSkip}
	if !slices.Equal(got, want) || hlID(h.k) != "reject-session" {
		t.Errorf("A6: the console's keys gave %v at %q, want %v", got, hlID(h.k), want)
	}
	h.typeIn("\r")
	if h.k.st.open < 0 || hlID(h.k) != "reject-session" {
		t.Errorf("A6: Enter did not open the Reject cell's field: %+v", h.sel)
	}
}

var keyCases = []struct {
	name string
	run  func(*testing.T)
}{
	{"default_highlight", keysDefaultHighlight},
	{"more_than_nine", keysMoreThanNine},
	{"missing_cell_digit", keysMissingCellDigit},
	{"list_moves", keysListMoves},
	{"grid_moves", keysGridMoves},
	{"digit_is_enter", keysDigitIsEnter},
	{"enter", keysEnter},
	{"tab_events", keysTabEvents},
	{"tab_single", keysTabSingle},
	{"details", keysDetails},
	{"details_kitty", keysDetailsKitty},
	{"escape", keysEscape},
	{"ctrl_c", keysCtrlC},
	{"ctrl_c_in_field", keysCtrlCInField},
	{"ignored", keysIgnored},
	{"keymap", keysKeymap},
	{"without_digits", keysWithoutDigits},
	{"sequence_wait", keysSequenceWait},
	{"arm_delay", keysArmDelay},
	{"stacked_left_right", keysStackedLeftRight},
	{"up_from_extra", keysUpFromExtra},
	{"paste_never_picks", keysPasteNeverPicks},
	{"windows_bytes", keysWindowsBytes},
}

func TestCardKeys(t *testing.T) {
	for _, c := range keyCases {
		t.Run(c.name, c.run)
	}
}
