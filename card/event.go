package card

import "github.com/maccavelli/go-tui-lib/v2/internal/enum"

// CardEventKind is what a CardEvent asks of the host.
type CardEventKind uint8 //nolint:revive // the name is 0032-MADR D1's, reserved in the glossary

const (
	// CardNone is no event: NextEvent has nothing more. The zero value.
	CardNone CardEventKind = iota
	// CardWrite asks the host to write Data to the terminal, in order.
	CardWrite
	// CardDone is the card answered, or ended, with Selection; the card
	// takes no more input.
	CardDone
	// CardNext asks the host for the next prompt. The card stays live,
	// unchanged.
	CardNext
	// CardPrevious asks the host for the previous prompt, as CardNext does.
	CardPrevious
	// CardSkip says the person left the prompt unanswered: with Esc on a
	// Card, with the catalogue's word for skip on a Typed. The card stays
	// live, unchanged; what follows is the host's.
	CardSkip
	// CardDetails says the details were shown or hidden: Shown tells which. A
	// Typed sends it, with Shown true, for each "?" that writes the details,
	// before the CardWrite that carries them; it cannot hide them, and sends
	// none for a card with no details.
	CardDetails
)

var cardEventKindNames = enum.Names[CardEventKind]{
	Pkg: pkgName, Type: "CardEventKind",
	Tokens: []string{"none", "write", "done", "next", "previous", "skip", "details"},
}

// String is the kind's token.
func (k CardEventKind) String() string { return cardEventKindNames.String(k) }

// MarshalText is the kind's token. A kind with no token is an error.
func (k CardEventKind) MarshalText() ([]byte, error) { return cardEventKindNames.Marshal(k) }

// UnmarshalText reads a token MarshalText wrote, exactly, case included.
func (k *CardEventKind) UnmarshalText(b []byte) error { return cardEventKindNames.Unmarshal(b, k) }

// CardEvent is one thing the Card asks of its host. A host ignores a kind it
// does not know.
type CardEvent struct { //nolint:revive // the name is 0032-MADR D1's, reserved in the glossary
	Kind      CardEventKind
	Data      string    // CardWrite: the bytes, in order
	Selection Selection // CardDone: how the card was answered
	Shown     bool      // CardDetails: whether the details are shown now
}

// Selection is how a card was answered.
type Selection struct {
	// ID is the offer chosen, exactly as the host gave it.
	ID string
	// Text is its field's text, its spaces trimmed; "" when it has none or
	// it was skipped.
	Text string
	// Canceled is true for ctrl+c, and for the host's Cancel and CancelWith.
	Canceled bool
}
