package card

import (
	"github.com/maccavelli/go-tui-lib/v2/command"
	"github.com/maccavelli/go-tui-lib/v2/keymap"
)

// The commands a Card's keys are bound to, exported so a program binds them
// under its own keys, as pick's are
// (docs/decisions/0032-MADR-interactive-prompt-cards-for-line-mode-clis.md
// D5). The Card runs them itself; a command of another ID that a key in
// CardScope or FieldScope reaches is taken and does nothing.
const (
	MoveUpID    command.ID = "card.move.up"    // moves the highlight up
	MoveDownID  command.ID = "card.move.down"  // moves the highlight down
	MoveLeftID  command.ID = "card.move.left"  // moves the highlight left, in a grid
	MoveRightID command.ID = "card.move.right" // moves the highlight right, in a grid
	SelectID    command.ID = "card.select"     // chooses the highlighted offer
	NextID      command.ID = "card.next"       // asks the host for the next prompt
	PreviousID  command.ID = "card.previous"   // asks the host for the previous prompt
	DetailsID   command.ID = "card.details"    // shows or hides the details
	SkipID      command.ID = "card.skip"       // leaves the prompt unanswered, for the host to decide
	FieldBackID command.ID = "card.field.back" // goes back from a field to the choices
)

// CardScope is the key scope a Card's keys are resolved in while it shows
// its choices.
const CardScope command.Scope = "kind:card"

// FieldScope is the key scope a Card's keys are resolved in while a field is
// open, before lineedit.ComposerScope, whose submit and editing keys the
// field uses.
const FieldScope command.Scope = "kind:card-field"

// seq is a default's keys, which are fixed: an error is a bug.
func seq(s string) keymap.Sequence {
	q, err := keymap.ParseSequence(s, nil)
	if err != nil {
		panic(err)
	}
	return q
}

// bind is a default binding of keys to id in scope.
func bind(scope command.Scope, keys string, id command.ID) keymap.Default {
	return keymap.Default{
		Keys: seq(keys), Command: id, Scope: scope,
		Location: keymap.Location{Layer: keymap.DefaultLayer},
	}
}

// DefaultRules is the Card's default bindings, for a program's one keymap
// beside its others, so that one user file rebinds them all: in CardScope,
// up, down, left and right move, enter selects, tab and shift+tab ask for
// the next and the previous prompt, ? toggles the details and esc skips; in
// FieldScope, tab and shift+tab as before and esc goes back. Digits and
// ctrl+c are not among them: they act outside the keymap.
func DefaultRules() []keymap.Default {
	return []keymap.Default{
		bind(CardScope, "up", MoveUpID),
		bind(CardScope, "down", MoveDownID),
		bind(CardScope, "left", MoveLeftID),
		bind(CardScope, "right", MoveRightID),
		bind(CardScope, "enter", SelectID),
		bind(CardScope, "tab", NextID),
		bind(CardScope, "shift+tab", PreviousID),
		bind(CardScope, "?", DetailsID),
		bind(CardScope, "esc", SkipID),
		bind(FieldScope, "tab", NextID),
		bind(FieldScope, "shift+tab", PreviousID),
		bind(FieldScope, "esc", FieldBackID),
	}
}
