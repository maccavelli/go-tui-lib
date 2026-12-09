package card

import "github.com/maccavelli/go-tui-lib/v2/msgcat"

// The card's own words, by message ID
// (docs/decisions/0024-MADR-opt-in-and-opt-out-coverage.md D9). A hint
// item is one message, its key and its word together, so a translation can
// change both.
const (
	// MsgPlace is the prompt's place in the title: its index, then the
	// count.
	MsgPlace msgcat.MessageID = "card.place"
	// MsgRecommended marks the recommended offer: it takes the Recommended
	// glyph.
	MsgRecommended msgcat.MessageID = "card.recommended"
	// MsgMore ends a subject or body cut to its rows, where ? shows the
	// rest.
	MsgMore msgcat.MessageID = "card.more"
	// MsgDetailsMore ends details cut to their rows: the Ellipsis glyph, then
	// the number of rows left out.
	MsgDetailsMore msgcat.MessageID = "card.details-more"
	// MsgPromptRequired is the prompt of a required field: the offer's
	// label.
	MsgPromptRequired msgcat.MessageID = "card.prompt-required"
	// MsgPromptOptional is the prompt of an optional field, a reason.
	MsgPromptOptional msgcat.MessageID = "card.prompt-optional"
	// MsgHintMove is the hint for the cursor keys; it takes their glyphs.
	MsgHintMove msgcat.MessageID = "card.hint-move"
	// MsgHintPick is the hint for the digits; it takes the numbers that
	// pick, such as "1-4" or "1 5".
	MsgHintPick msgcat.MessageID = "card.hint-pick"
	// MsgHintSelect is the hint for Enter in the choices.
	MsgHintSelect msgcat.MessageID = "card.hint-select"
	// MsgHintNext is the hint for Tab.
	MsgHintNext msgcat.MessageID = "card.hint-next"
	// MsgHintDetails is the hint for the key that toggles the details.
	MsgHintDetails msgcat.MessageID = "card.hint-details"
	// MsgHintSkip is the hint for Esc in the choices.
	MsgHintSkip msgcat.MessageID = "card.hint-skip"
	// MsgHintSubmit is the hint for Enter in a field.
	MsgHintSubmit msgcat.MessageID = "card.hint-submit"
	// MsgHintBack is the hint for Esc in a field.
	MsgHintBack msgcat.MessageID = "card.hint-back"
	// MsgEcho is an answer with the text of its field, left in the
	// scrollback: the offer's echo, then the text.
	MsgEcho msgcat.MessageID = "card.echo"
	// MsgCanceled is the echo of a card canceled.
	MsgCanceled msgcat.MessageID = "card.canceled"
)

// Messages is the card's words in English, its defaults, by ID: where a
// program starts its translation.
func Messages() msgcat.Table {
	return msgcat.Table{
		MsgPlace:          "%d of %d",
		MsgRecommended:    "(%s recommended)",
		MsgMore:           "? for more",
		MsgDetailsMore:    "%[1]s %[2]d more lines",
		MsgPromptRequired: "%s: ",
		MsgPromptOptional: "why? (enter to skip): ",
		MsgHintMove:       "%s move",
		MsgHintPick:       "%s pick",
		MsgHintSelect:     "enter select",
		MsgHintNext:       "tab next",
		MsgHintDetails:    "? details",
		MsgHintSkip:       "esc skip",
		MsgHintSubmit:     "enter submit",
		MsgHintBack:       "esc back",
		MsgEcho:           "%[1]s: %[2]s",
		MsgCanceled:       "cancel",
	}
}
