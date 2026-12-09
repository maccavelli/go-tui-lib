package card

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/inline/inlinetest"
	"github.com/maccavelli/go-tui-lib/v2/termkey"
)

// The bytes a terminal sends for the keys the card acts on.
const (
	keyUp       = "\x1b[A"
	keyDown     = "\x1b[B"
	keyRight    = "\x1b[C"
	keyLeft     = "\x1b[D"
	keyEnter    = "\r"
	keyTab      = "\t"
	keyShiftTab = "\x1b[Z"
	keyEsc      = "\x1b"
	keyCtrlC    = "\x03"
	keyBack     = "\x7f"
	keyKitty    = "\x1b[47;2;63u" // ? as a kitty terminal reports it: shift and the key under it
	pasteOpen   = "\x1b[200~"
	pasteClose  = "\x1b[201~"
)

// host is a line-mode host on a test screen: it shows the card at the
// screen's width, decodes what is typed and what the screen answers, feeds
// it in, and writes what the card asks, until it is done. It keeps the
// events that are not writes, in order.
type host struct {
	t       *testing.T
	scr     *inlinetest.Screen
	k       *Card
	dec     termkey.Decoder
	now     time.Time
	replies []byte
	log     []CardEvent
	sel     *Selection
	dones   int
	writes  []string
}

func newHost(t *testing.T, columns int, c Content, o ...Option) *host {
	t.Helper()
	h := &host{t: t, scr: inlinetest.NewScreen(columns, 40, ansi.WcWidth), now: time.Unix(1, 0)}
	h.scr.Answer = func(reply string) { h.replies = append(h.replies, reply...) }
	h.k = mk(t, c, o...)
	h.k.Show(columns, h.now)
	h.drain()
	return h
}

// drain writes what the card asks to the screen and keeps its other events.
func (h *host) drain() {
	for e := h.k.NextEvent(); e.Kind != CardNone; e = h.k.NextEvent() {
		switch e.Kind {
		case CardWrite:
			h.writes = append(h.writes, e.Data)
			_, _ = h.scr.Write([]byte(e.Data))
		case CardDone:
			s := e.Selection
			h.sel = &s
			h.dones++
			h.log = append(h.log, e)
		default:
			h.log = append(h.log, e)
		}
	}
}

// typeIn decodes b and feeds each input, then what the screen answered.
func (h *host) typeIn(b string) {
	for _, in := range h.dec.Flush(h.dec.Decode([]byte(b), nil)) {
		h.k.HandleInput(in, h.now)
		h.drain()
	}
	if len(h.replies) > 0 {
		r := h.replies
		h.replies = nil
		h.typeIn(string(r))
	}
}

// h0 is a key decoder.
func h0() *termkey.Decoder { return &termkey.Decoder{} }

// kinds takes the events kept so far, as their kinds.
func (h *host) kinds() []CardEventKind {
	var out []CardEventKind
	for _, e := range h.log {
		out = append(out, e.Kind)
	}
	h.log = nil
	return out
}

// wrote takes the bytes written since the last call.
func (h *host) wrote() string {
	s := strings.Join(h.writes, "")
	h.writes = nil
	return s
}

// text is the screen's rows.
func (h *host) text() string { return h.scr.Text() }

// at is the time h moves to: d after the start.
func (h *host) at(d time.Duration) { h.now = time.Unix(1, 0).Add(d) }
