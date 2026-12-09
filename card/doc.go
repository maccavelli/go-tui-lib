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
