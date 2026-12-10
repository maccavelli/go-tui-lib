// Package card is an interactive prompt card for a line-mode CLI: a framed
// card that asks the user to choose, from a list or a grid of offers, with
// a highlight cursor, an inline text field a choice can open, and a hint of
// the keys that act now
// (docs/decisions/0032-MADR-interactive-prompt-cards-for-line-mode-clis.md).
// It sits beside ask, which keeps one meaning: one question with keyed
// answers.
//
// A Card is built from a Content by NewCard, which refuses what no person
// could answer with ErrContent. Everything the card draws is cleaned once, on
// the way in: the approval text in Content.Body and Content.Details by the
// strict rules of safetext (Command, or Strict with its Escape option for
// Content.Diff), where every control, escape sequence, bidirectional and
// zero-width character is shown escaped and none is dropped, and
// every other text by WithRules, never below safetext.Line. The text being
// approved goes in Body; Subject is a short label. An offer's ID is the
// host's: it is compared and returned exactly as given, and never drawn.
//
// A Card is an engine that does no I/O, as ask's Asker is
// (docs/decisions/0023-MADR-line-mode-components.md D2): the host shows it
// at a width (Show) in an inline.Region, which a host shares among its
// cards, one shown at a time; gives it each decoded input and the time
// (HandleInput, HandleTimeout); and drains NextEvent, writing each
// CardWrite's bytes to the terminal, until CardDone gives the Selection.
// CardNext, CardPrevious and CardSkip ask the host for another prompt and
// leave the card live; CardDetails says the details were toggled. A card
// has no deadline of its own: it waits for input indefinitely, and nothing
// is selected by time. The host ends a card with Cancel, CancelWith or
// Finish. ctrl+c cancels, outside the keymap, and a digit picks the offer
// of that number as Enter does; the other keys are commands bound in CardScope
// and FieldScope (DefaultRules), which a program's keymap rebinds
// (WithKeymap).
//
// A Typed is the same content for input that is not a terminal, or that a
// host gives plainly, such as a screen reader's: NewTyped, then Start at a
// width and HandleLine for each line, draining NextEvent as a Card's is, and
// Ask to ask it again after the host has gone to another prompt. It
// writes plain text, one line at a time, with no escape byte, colour or
// border, and never picks the default. It sends the same events a Card does
// for the same input: a "?" that writes the details sends CardDetails first,
// so a host handles both forms through one event stream. Dots is one glyph for each prompt of a
// batch, for the host's header (WithHeader).
//
// The card draws within the width it is given, in cells measured by
// WithMethod, with its glyphs from WithGlyphs and its colour from
// WithPaint, whose zero value writes no colour. It reads no environment: a
// host with NO_COLOR or an ASCII profile passes the zero Paint and an ASCII
// glyph set. Its words have message IDs and English defaults in Messages,
// replaced by WithCatalog.
//
// Stability: stable. Exported names change only through the deprecation
// policy in AGENTS.md, "API conventions".
package card
