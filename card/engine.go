package card

import (
	"strings"
	"time"

	"github.com/maccavelli/go-tui-lib/v2/command"
	"github.com/maccavelli/go-tui-lib/v2/internal/lineinput"
	"github.com/maccavelli/go-tui-lib/v2/internal/textwrap"
	"github.com/maccavelli/go-tui-lib/v2/keymap"
	"github.com/maccavelli/go-tui-lib/v2/lineedit"
	"github.com/maccavelli/go-tui-lib/v2/termkey"
	"github.com/maccavelli/go-tui-lib/v2/when"
)

// typing is the modifiers a key that types its text may hold.
const typing = termkey.ModShift | termkey.ModCapsLock | termkey.ModNumLock | termkey.ModScrollLock

var (
	// cardPath is where the choices' keys are resolved.
	cardPath = keymap.Path{CardScope}
	// fieldPath is where an open field's keys are resolved: FieldScope's
	// before lineedit's, whose submit and editing keys the field uses.
	fieldPath = keymap.Path{lineedit.ComposerScope, FieldScope}
)

// Show makes the card the one drawn in the region: it gives the region
// width, in cells, which the region ignores at the width it has, and draws.
// now goes to the region's resize and starts the arm delay, when this is the
// card's first draw. A host shows one card at a time, and a card keeps its
// highlight and any field's text while another is shown; the card keeps no
// memory of the width it last gave, since another card or the terminal may
// have changed the region's since.
func (k *Card) Show(width int, now time.Time) {
	if k.done {
		return
	}
	k.shown, k.cells = true, width
	k.write(k.region.Resize(width, now))
	if !k.started {
		k.started, k.armed = true, now.Add(k.cfg.arm)
	}
	k.draw()
}

// Hide makes the card a hidden one: it writes nothing from now on, until
// Show. Its rows stay on the screen until another card's Show draws over
// them, or the host clears the region with Clear.
func (k *Card) Hide() { k.shown = false }

// Resize gives the terminal's width, in cells. A shown card gives it to its
// region and draws again at it; a hidden one only keeps it.
func (k *Card) Resize(width int, now time.Time) {
	if k.done {
		return
	}
	k.cells = width
	if !k.shown {
		return
	}
	k.write(k.region.Resize(width, now))
	k.draw()
}

// Update gives the card new content while it lives: a new place, a new
// count, a changed Extra. The content is checked first, and ErrContent
// leaves the card as it was; then a shown card is drawn again, the highlight
// kept by offer ID, else the content's default, and a field kept, with its
// text, while its offer remains. A hidden card keeps the content and
// writes nothing. After the card is done it does nothing.
func (k *Card) Update(c Content) error {
	if k.done {
		return nil
	}
	if err := validate(c, k.clean); err != nil {
		return err
	}
	old := k.m
	m := k.build(c)
	hl, open := m.def, -1
	for i, it := range m.items {
		if k.st.hl < len(old.items) && it.id == old.items[k.st.hl].id {
			hl = i
		}
		if k.st.open >= 0 && it.id == old.items[k.st.open].id && it.field != FieldNone {
			open = i
		}
	}
	lines := map[string]*lineinput.Line{}
	for _, it := range m.items {
		if l := k.lines[it.id]; l != nil && it.field != FieldNone {
			lines[it.id] = l
		}
	}
	k.m, k.lines = m, lines
	k.st.hl, k.st.open = hl, open
	k.setHL(hl)
	if k.shown {
		k.draw()
	}
	return nil
}

// HandleInput takes one decoded input: the cursor report the region waits
// for, a key, or a paste into an open field. A key nothing names is ignored,
// and so is every input before the first Show, while hidden and once done.
func (k *Card) HandleInput(in termkey.Input, now time.Time) {
	if k.done || !k.shown {
		return
	}
	out, took := k.region.HandleInput(in, now)
	k.write(out)
	if took {
		return
	}
	switch in.Kind {
	case termkey.InputPaste:
		// A paste never picks: it is inserted into an open field, one line,
		// cleaned and bounded, and ignored anywhere else.
		if l := k.field(); l != nil {
			l.Insert(k.cleanText(in.Text))
			k.draw()
		}
	case termkey.InputKey:
		k.key(in.Key, now)
	}
}

// field is the open field's text, or nil when none is open.
func (k *Card) field() *lineinput.Line {
	if k.st.open < 0 {
		return nil
	}
	return k.lines[k.m.items[k.st.open].id]
}

// key takes one key: ctrl+c cancels, outside the keymap, in a field too; in
// an open field the field's keys act; else the keymap's keys run their
// commands, and a digit that no binding took picks its offer.
func (k *Card) key(key termkey.KeyEvent, now time.Time) {
	if key.Release {
		return
	}
	if key.Keystroke() == "ctrl+c" {
		k.endCanceled(k.msg(MsgCanceled))
		return
	}
	if line := k.field(); line != nil {
		k.fieldKey(key, line, now)
	} else {
		o := k.disp.Key(key, cardPath, when.Map{})
		k.outcome(o, nil, now)
		if !o.Handled && !k.done {
			if n, ok := k.digit(key); ok && k.armedAt(now) {
				k.pick(n)
			}
		}
	}
	if !k.done {
		k.draw()
	}
}

// fieldKey takes one key in an open field: the keys of a sequence that
// matched nothing and a key no binding took are typed.
func (k *Card) fieldKey(key termkey.KeyEvent, line *lineinput.Line, now time.Time) {
	o := k.disp.Key(key, fieldPath, when.Map{})
	k.outcome(o, line, now)
	if !o.Handled && !k.done {
		k.typed(key, line)
	}
}

// outcome acts on what the dispatcher made of a key or a timeout: the keys of
// a sequence that matched nothing are typed into the open field, a wait is
// kept for Timeout, and a command runs.
func (k *Card) outcome(o keymap.Outcome, line *lineinput.Line, now time.Time) {
	if line != nil {
		for _, r := range o.Replay {
			k.typed(r, line)
		}
	}
	k.pending = o.Wait > 0
	if k.pending {
		k.due, k.expire = now.Add(o.Wait), o.Timeout
	}
	if o.Command == "" || k.done {
		return
	}
	if line != nil {
		k.fieldCommand(o.Command, line)
		return
	}
	k.command(o.Command, now)
}

// typed gives the text a key types to the field, cleaned. A key released, or
// one with a modifier besides shift and the locks, types nothing.
func (k *Card) typed(key termkey.KeyEvent, line *lineinput.Line) {
	if key.Release || k.done || key.Text == "" || key.Mod&^typing != 0 {
		return
	}
	line.Insert(k.cleanText(key.Text))
}

// digit is the number a key picks: a key whose text is one digit, from 1 to
// 9, held with no modifier but shift and the locks, with digits on.
func (k *Card) digit(key termkey.KeyEvent) (int, bool) {
	if !k.cfg.digits || len(key.Text) != 1 || key.Text[0] < '1' || key.Text[0] > '9' || key.Mod&^typing != 0 {
		return 0, false
	}
	return int(key.Text[0] - '0'), true
}

// armedAt reports whether Enter and the digits act at now: the arm delay,
// counted from the Show that first drew, has passed.
func (k *Card) armedAt(now time.Time) bool { return !now.Before(k.armed) }

// pick acts as Enter on the offer numbered n; a number no offer has does
// nothing.
func (k *Card) pick(n int) {
	for i, it := range k.m.items {
		if it.num == n {
			k.choose(i)
			return
		}
	}
}

// command runs one of the card's commands in the choices; another is taken
// and does nothing.
func (k *Card) command(id command.ID, now time.Time) {
	switch id {
	case MoveUpID:
		k.move(0, -1)
	case MoveDownID:
		k.move(0, 1)
	case MoveLeftID:
		k.move(-1, 0)
	case MoveRightID:
		k.move(1, 0)
	case SelectID:
		if k.armedAt(now) {
			k.choose(k.st.hl)
		}
	case NextID:
		k.navigate(CardNext)
	case PreviousID:
		k.navigate(CardPrevious)
	case DetailsID:
		if k.st.details || k.canDetails(k.cells) {
			k.st.details = !k.st.details
			k.emit(CardEvent{Kind: CardDetails, Shown: k.st.details})
		}
	case SkipID:
		k.emit(CardEvent{Kind: CardSkip})
	}
}

// fieldCommand runs one of the card's commands, or one of lineedit's that
// edits the line, in an open field; another is taken and does nothing.
func (k *Card) fieldCommand(id command.ID, line *lineinput.Line) {
	switch id {
	case FieldBackID:
		k.st.open = -1
	case NextID:
		k.navigate(CardNext)
	case PreviousID:
		k.navigate(CardPrevious)
	case lineedit.SubmitID:
		it := k.m.items[k.st.open]
		text := strings.TrimSpace(line.Text())
		if it.field == FieldRequired && text == "" {
			return
		}
		k.conclude(Selection{ID: it.id, Text: text}, k.echoOf(it, text))
	default:
		line.Do(id)
	}
}

// navigate asks the host for another prompt, when there is another.
func (k *Card) navigate(kind CardEventKind) {
	if k.m.count > 1 {
		k.emit(CardEvent{Kind: kind})
	}
}

// choose selects offer i: the highlight moves to it, and it is chosen, or
// its field opens.
func (k *Card) choose(i int) {
	it := k.m.items[i]
	k.setHL(i)
	if it.field == FieldNone {
		k.conclude(Selection{ID: it.id}, k.echoOf(it, ""))
		return
	}
	if k.lines[it.id] == nil {
		k.lines[it.id] = lineinput.New(k.cfg.textLimit, k.cfg.method)
	}
	k.st.open = i
}

// Timeout is when HandleTimeout is next due: the end of the region's wait
// for a cursor report, or of a key sequence's wait, whichever is first. The
// card has no deadline of its own: it waits for input indefinitely. A hidden
// card, and one that is done, have none.
func (k *Card) Timeout() (time.Time, bool) {
	if k.done || !k.shown {
		return time.Time{}, false
	}
	t, ok := k.region.Timeout()
	if k.pending && (!ok || k.due.Before(t)) {
		return k.due, true
	}
	return t, ok
}

// HandleTimeout redraws by the region's re-wrap kind when the cursor report
// has not come, and ends a key sequence whose wait has passed, the keys it
// held typed into an open field.
func (k *Card) HandleTimeout(now time.Time) {
	if k.done || !k.shown {
		return
	}
	k.write(k.region.HandleTimeout(now))
	if k.pending && !now.Before(k.due) {
		o := k.disp.Expire(k.expire)
		k.outcome(o, k.field(), now)
		if !k.done {
			k.draw()
		}
	}
}

// Cancel ends the card canceled, as ctrl+c does: the host's end of input, or
// a prompt withdrawn. A shown card leaves the catalogue's "cancel" as its
// echo; a hidden one writes nothing.
func (k *Card) Cancel() {
	if !k.done {
		k.endCanceled(k.msg(MsgCanceled))
	}
}

// CancelWith ends the card canceled, as Cancel does, with the host's words
// as the echo, cleaned as a label: "withdrawn: <title>".
func (k *Card) CancelWith(echo string) {
	if k.done {
		return
	}
	e := k.clean(echo)
	if e == "" {
		e = k.msg(MsgCanceled)
	}
	k.endCanceled(e)
}

func (k *Card) endCanceled(echo string) {
	k.conclude(Selection{Canceled: true}, echo)
}

// Finish ends the card as if the person had chosen offer id, with text: the
// host's end of a prompt it settled, such as "Approve all". A shown card
// leaves the offer's echo; a hidden one writes nothing. An id no offer has,
// no text for an offer whose field is required, or text for an offer with
// no field, is ErrContent, and the card is unchanged and live. After the
// card is done it does nothing and returns nil.
func (k *Card) Finish(id, text string) error {
	if k.done {
		return nil
	}
	text = strings.TrimSpace(text)
	for _, it := range k.m.items {
		if it.id != id {
			continue
		}
		switch {
		case it.field == FieldRequired && text == "":
			return invalid("the offer %q needs text", id)
		case it.field == FieldNone && text != "":
			return invalid("the offer %q has no field for text", id)
		}
		k.conclude(Selection{ID: it.id, Text: text}, k.echoOf(it, k.clean(text)))
		return nil
	}
	return invalid("no offer has the ID %q", id)
}

// NextEvent is the next thing the card asks of its host, or CardNone.
func (k *Card) NextEvent() CardEvent {
	if len(k.events) == 0 {
		return CardEvent{}
	}
	e := k.events[0]
	k.events = k.events[1:]
	return e
}

// echoOf is the answer in words: the offer's echo, or its label, with the
// text of its field.
func (k *Card) echoOf(it item, text string) string {
	e := it.echo
	if e == "" {
		e = it.label
		if it.zone == zoneGrid {
			e = k.rowCol(it)
		}
	}
	if text != "" {
		return k.msg(MsgEcho, e, text)
	}
	return e
}

// conclude ends the card: a shown one leaves its rows in the scrollback, and
// the Selection is given.
func (k *Card) conclude(sel Selection, echo string) {
	k.done, k.pending = true, false
	k.resp, k.doneEcho = sel, echo
	if k.shown {
		var rows []string
		if k.cfg.echo {
			rows = k.finalRows(k.cells)
		}
		k.write(k.region.Commit(rows))
	}
	k.events = append(k.events, CardEvent{Kind: CardDone, Selection: sel})
}

// finalRows is what stays in the scrollback: the title's left part and the
// subject, on one row, then the prompt and the answer in words.
func (k *Card) finalRows(width int) []string {
	var rows []string
	var head []string
	for _, s := range []string{k.titleLeft(), k.m.subject} {
		if s != "" {
			head = append(head, s)
		}
	}
	if len(head) > 0 {
		rows = append(rows, k.cut(strings.Join(head, " "+k.g.Join+" "), width))
	}
	lead := k.g.Prompt + " "
	return append(rows, textwrap.Flow(k.cfg.method, width, lead, words(k.doneEcho), k.width(lead))...)
}

// emit gives the host an event.
func (k *Card) emit(e CardEvent) { k.events = append(k.events, e) }

// write gives the host bytes to write.
func (k *Card) write(s string) {
	if s != "" {
		k.events = append(k.events, CardEvent{Kind: CardWrite, Data: s})
	}
}

// draw writes the bytes that show the card's rows now.
func (k *Card) draw() {
	rows, row, col := k.render(k.cells)
	k.write(k.region.Draw(rows, row, col))
}

// innerWidth is the width the card's content has inside its frame at width.
func (k *Card) innerWidth(width int) int {
	if k.cfg.frame && width >= MinFrameWidth {
		return width - 4
	}
	return width
}

// canDetails reports whether the details can be shown at width: the host
// gave some, or the subject and body were cut.
func (k *Card) canDetails(width int) bool {
	_, cut := k.subjectBlock(k.innerWidth(width))
	return len(k.m.details) > 0 || cut
}
