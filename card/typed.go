package card

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/maccavelli/go-tui-lib/v2/internal/lineinput"
	"github.com/maccavelli/go-tui-lib/v2/internal/textwrap"
	"github.com/maccavelli/go-tui-lib/v2/msgcat"
)

// maxChoiceLine is the longest line, in bytes, that can answer a choice: a
// number has no need of more, and a longer line is not an answer.
const maxChoiceLine = 32

// Typed is a prompt card for input that is not a terminal, or that a host
// chooses to give plainly, such as a screen reader's: the same content as a
// Card, asked in plain text, one line at a time. It writes no escape byte, no
// colour and no border: the title, the subject and body, the choices
// numbered (a grid as its stacked list), the note and the extra choices, then
// the prompt. A line holding a number picks that offer; an offer with a field
// asks for the field's text on the next line; "?" writes the details, and,
// as a Card does when it shows them, sends the host a CardDetails event with
// Shown true, before the CardWrite that carries them (a card with no details
// sends none and writes "no details"); the catalogue's words for next,
// previous and skip, compared without case, ask the host for another prompt
// or leave this one, which stays live; a word the catalogue leaves empty is
// neither named in the prompt nor a word; anything else, an empty line
// included, is not an answer, and is asked again. It never picks the
// default.
//
// Like a Card it is an engine that does no I/O: the host gives it the width
// and each line, and drains NextEvent, writing each CardWrite's bytes in
// order, until CardDone gives the Selection. It takes the options NewCard
// takes and acts on WithMethod, WithGlyphs, WithRules (the rules never keep
// colour or links), WithCatalog, WithTextLimit and WithInputNotEchoed; the
// others, which belong to a screen, it ignores. Ask asks a live card again,
// from a row of its own.
// Build it with NewTyped: the zero value is not usable. A Typed is not safe
// for concurrent use.
//
// The host's terminal echoes each line typed, with its line break, and a
// Typed writes none of its own; for input that is not echoed, a pipe's, it
// takes WithInputNotEchoed. It writes "\n" where a terminal's output
// processing ends a line: a host in raw mode writes "\r\n" in its place.
type Typed struct {
	k       *Card
	width   int
	numW    int // the digits of the largest number
	started bool
	open    int  // the item whose field's text is asked, or -1
	asking  bool // the last write left a prompt open: no line has been read since
	done    bool
	events  []CardEvent
}

// NewTyped is a typed card for c, configured by o. It returns an error that
// wraps ErrContent, as NewCard does, for content no person could answer.
func NewTyped(c Content, o ...Option) (*Typed, error) {
	o = append(slices.Clip(o), optionFunc(func(cfg *config) {
		// What reaches a typed stream carries no colour and no link, whatever
		// the program's rules keep.
		cfg.rules.KeepSGR, cfg.rules.LinkSchemes = false, nil
	}))
	k, err := NewCard(c, o...)
	if err != nil {
		return nil, err
	}
	t := &Typed{k: k, open: -1}
	for _, it := range k.m.items {
		t.numW = max(t.numW, len(strconv.Itoa(it.num)))
	}
	return t, nil
}

// Start writes the card at width cells, then the prompt, as one CardWrite. A
// width of 0 or less wraps nothing. It does nothing a second time, and once
// the card is done; Ask asks a card again.
func (t *Typed) Start(width int) {
	if t.started || t.done {
		return
	}
	t.started = true
	t.render(width)
}

// Ask asks a card that is live again: one that was started and is neither
// answered nor canceled, as a host does that has gone on to another prompt
// with CardNext or CardPrevious and returns to this one. It writes what Start
// wrote, at width cells (0 or less wraps nothing), as one CardWrite; a field
// that was open is closed, so that the next line answers the choice. When the
// card's last write left a prompt open, and no line has been read since, the
// cursor is still on the prompt's row, and the write starts with a line break
// so that the card begins on a row of its own. It does nothing before Start
// and once the card is done.
func (t *Typed) Ask(width int) {
	if !t.started || t.done {
		return
	}
	t.render(width)
}

// render writes the card and the prompt at width, and leaves the choice asked.
func (t *Typed) render(width int) {
	t.width, t.open = width, -1
	var b strings.Builder
	if t.asking {
		b.WriteString("\n")
	}
	for _, r := range t.intro() {
		b.WriteString(r + "\n")
	}
	b.WriteString(t.askRows(t.promptText()))
	t.write(b.String())
}

// HandleLine takes one line the person typed, with or without its line
// ending. A line before Start, or once the card is done, is ignored. Under
// WithInputNotEchoed the first thing written in answer to a line is the line
// break that ends the prompt's line.
func (t *Typed) HandleLine(line string) {
	if t.done || !t.started {
		return
	}
	n := len(t.events)
	t.asking = false // the line's end, echoed or written below, ended the row
	t.handle(line)
	if t.k.cfg.inputNotEchoed {
		t.events = slices.Insert(t.events, n, CardEvent{Kind: CardWrite, Data: "\n"})
	}
}

// handle reads a line: the open field's text, or a choice.
func (t *Typed) handle(line string) {
	s := strings.Trim(line, " \t\r\n")
	if t.open >= 0 {
		t.fieldLine(s)
		return
	}
	t.choiceLine(s)
}

// Cancel ends the card canceled: the end of input. It writes nothing.
func (t *Typed) Cancel() {
	if !t.done {
		t.conclude(Selection{Canceled: true})
	}
}

// NextEvent is the next thing the card asks of its host, or CardNone.
func (t *Typed) NextEvent() CardEvent {
	if len(t.events) == 0 {
		return CardEvent{}
	}
	e := t.events[0]
	t.events = t.events[1:]
	return e
}

// choiceLine takes a line when a choice is asked.
func (t *Typed) choiceLine(s string) {
	k := t.k
	if s == "" || len(s) > maxChoiceLine {
		t.notAnswer()
		return
	}
	if s == "?" {
		t.details()
		return
	}
	if kind, ok := t.word(s); ok {
		t.events = append(t.events, CardEvent{Kind: kind})
		return
	}
	n, ok := number(s)
	if !ok {
		t.notAnswer()
		return
	}
	for i, it := range k.m.items {
		if it.num != n {
			continue
		}
		if it.field == FieldNone {
			t.conclude(Selection{ID: it.id})
			return
		}
		t.open = i
		t.write(t.askRows(t.fieldPrompt(it)))
		return
	}
	t.notAnswer()
}

// fieldLine takes the text of the open field: cleaned as typed text is,
// bounded at the text limit, and read as text whatever it says.
func (t *Typed) fieldLine(s string) {
	k := t.k
	it := k.m.items[t.open]
	l := lineinput.New(k.cfg.textLimit, k.cfg.method)
	l.Insert(k.cleanText(s))
	text := strings.TrimSpace(l.Text())
	if it.field == FieldRequired && text == "" {
		t.write(t.askRows(t.fieldPrompt(it)))
		return
	}
	t.conclude(Selection{ID: it.id, Text: text})
}

// unset is whether the catalogue's word w is empty: the empty string, or only
// white space, which a prompt could not show.
func unset(w string) bool { return strings.TrimSpace(w) == "" }

// word is the kind of event a navigation word says, when s is the
// catalogue's word for it, compared without case. Next and previous are words
// only in a batch of more than one prompt. A word the catalogue leaves empty
// (unset) is no word, and its English default does not stand in for it.
func (t *Typed) word(s string) (CardEventKind, bool) {
	k := t.k
	for _, w := range []struct {
		id    msgcat.MessageID
		kind  CardEventKind
		batch bool
	}{
		{MsgTypedNext, CardNext, true},
		{MsgTypedPrevious, CardPrevious, true},
		{MsgTypedSkip, CardSkip, false},
	} {
		if word := k.msg(w.id); !unset(word) && (k.m.count > 1 || !w.batch) && strings.EqualFold(s, word) {
			return w.kind, true
		}
	}
	return CardNone, false
}

// number is the number s says: ASCII digits and nothing else, so that a sign
// or a point is no number, and leading zeros are ignored.
func number(s string) (int, bool) {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 1
}

// conclude ends the card with sel.
func (t *Typed) conclude(sel Selection) {
	t.done, t.open = true, -1
	t.events = append(t.events, CardEvent{Kind: CardDone, Selection: sel})
}

// write gives the host bytes to write. Each write ends in a prompt, which
// stays open, the cursor on its row, until a line is read.
func (t *Typed) write(s string) {
	if s != "" {
		t.events = append(t.events, CardEvent{Kind: CardWrite, Data: s})
		t.asking = true
	}
}

// notAnswer writes the catalogue's "not an answer" and asks the choice again.
func (t *Typed) notAnswer() {
	t.write(t.lines(t.k.msg(MsgTypedNotAnswer)) + t.askRows(t.promptText()))
}

// lines is s laid out in rows at the width, each followed by a line break.
func (t *Typed) lines(s string) string {
	var b strings.Builder
	for _, r := range t.flow(words(s)) {
		b.WriteString(r + "\n")
	}
	return b.String()
}

// details writes the details, or the catalogue's "no details", and asks the
// choice again. With details it first sends CardDetails, shown, as a Card
// does before it draws them; a Typed cannot hide them, so each ? sends one.
func (t *Typed) details() {
	k := t.k
	var b strings.Builder
	if len(k.m.details) == 0 {
		b.WriteString(t.lines(k.msg(MsgTypedNoDetails)))
	} else {
		// As a Card does: the event, then what shows the details.
		t.events = append(t.events, CardEvent{Kind: CardDetails, Shown: true})
	}
	for _, l := range k.m.details {
		for _, r := range k.exactRows(t.width, "  ", l) {
			b.WriteString(r + "\n")
		}
	}
	b.WriteString(t.askRows(t.promptText()))
	t.write(b.String())
}

// flow is ws laid out in rows at the width, with no lead and no hang.
func (t *Typed) flow(ws []textwrap.Word) []string { return t.flowAt(t.width, ws) }

// flowAt is ws laid out in rows of at most iw cells; no words, no rows.
func (t *Typed) flowAt(iw int, ws []textwrap.Word) []string {
	if len(ws) == 0 {
		return nil
	}
	return textwrap.Flow(t.k.cfg.method, iw, "", ws, 0)
}

// intro is the card as rows of plain text: the title, the subject and body,
// the choices, the note and the extra choices.
func (t *Typed) intro() []string {
	k, iw := t.k, t.width
	var rows []string
	var title []string
	for _, s := range []string{k.titleLeft(), k.m.from} {
		if s != "" {
			title = append(title, s)
		}
	}
	if len(title) > 0 {
		rows = append(rows, t.flow(words(strings.Join(title, " "+k.g.Join+" ")))...)
	}
	if k.m.subject != "" {
		rows = append(rows, t.flow(words(k.m.subject))...)
	}
	for _, l := range k.m.body {
		rows = append(rows, k.exactRows(iw, "", l)...)
	}
	for _, it := range k.m.items {
		if it.zone != zoneExtra {
			rows = append(rows, t.offerRows(it)...)
		}
	}
	if k.m.note != "" {
		rows = append(rows, t.flow(words(k.m.note))...)
	}
	for _, it := range k.m.items {
		if it.zone == zoneExtra {
			rows = append(rows, t.offerRows(it)...)
		}
	}
	return rows
}

// offerRows is an offer as rows: its number, two spaces, then its text
// wrapped under its own start; a grid cell is said by its row and column, and
// the recommended one ends with the catalogue's mark.
func (t *Typed) offerRows(it item) []string {
	k := t.k
	text := it.label
	if it.zone == zoneGrid {
		text = strings.TrimSpace(k.rowCol(it) + " " + it.label)
	}
	ws := words(text)
	if it.recommended {
		ws = append(ws, textwrap.Word{S: k.msg(MsgRecommended, k.g.Recommended), Sep: 1})
	}
	lead := fmt.Sprintf("%*d  ", t.numW, it.num)
	return textwrap.Flow(k.cfg.method, t.width, lead, ws, k.width(lead))
}

// promptText is the catalogue's prompt for the choice: the numbers that pick
// and the words that act, leaving out a word the catalogue leaves empty, the
// empty string or only spaces.
func (t *Typed) promptText() string {
	k := t.k
	var nums []int
	for _, it := range k.m.items {
		nums = append(nums, it.num)
	}
	parts := runs(nums)
	if len(k.m.details) > 0 {
		parts = append(parts, "?")
	}
	ids := []msgcat.MessageID{MsgTypedSkip}
	if k.m.count > 1 {
		ids = []msgcat.MessageID{MsgTypedNext, MsgTypedPrevious, MsgTypedSkip}
	}
	for _, id := range ids {
		// A word the catalogue leaves empty is not offered.
		if w := k.msg(id); !unset(w) {
			parts = append(parts, w)
		}
	}
	return k.msg(MsgTypedPrompt, strings.Join(parts, ", "))
}

// runs is nums, sorted, as the runs of consecutive numbers: "1-4", "7".
func runs(nums []int) []string {
	slices.Sort(nums)
	var out []string
	for i := 0; i < len(nums); {
		j := i
		for j+1 < len(nums) && nums[j+1] == nums[j]+1 {
			j++
		}
		if j > i {
			out = append(out, strconv.Itoa(nums[i])+"-"+strconv.Itoa(nums[j]))
		} else {
			out = append(out, strconv.Itoa(nums[i]))
		}
		i = j + 1
	}
	return out
}

// fieldPrompt is the prompt of an offer's field: its own, else the
// catalogue's.
func (t *Typed) fieldPrompt(it item) string {
	if it.prompt != "" {
		return it.prompt
	}
	if it.field == FieldOptional {
		return t.k.msg(MsgPromptOptional)
	}
	return t.k.msg(MsgPromptRequired, it.label)
}

// askRows is prompt, wrapped to leave room for what is typed after it: rows
// joined by line breaks, the last followed by the space the prompt ended in,
// with no line break. The space is written only where the last row leaves a
// cell for it: at a width of 1, or after a row a wide glyph filled, it is not.
func (t *Typed) askRows(prompt string) string {
	iw := t.width
	if iw > 1 {
		iw--
	}
	rows := t.flowAt(iw, words(prompt))
	out := strings.Join(rows, "\n")
	room := t.width <= 0 || len(rows) == 0 || t.k.width(rows[len(rows)-1]) < t.width
	if strings.HasSuffix(prompt, " ") && room {
		out += " "
	}
	return out
}
