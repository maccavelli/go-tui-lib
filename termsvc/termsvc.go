// Package termsvc offers terminal services, notifications, the clipboard,
// hyperlinks and shell-integration prompt marks, as strings and decisions
// built from what termcap learned about the terminal
// (docs/decisions/0005-MADR-terminal-capabilities-and-services.md §5). It
// links no Charm module but x/ansi, so a line-mode CLI can use it;
// termsvc/termsvctea turns the same services into Bubble Tea commands
// (docs/decisions/0020-MADR-charm-free-cores-glyphs-and-safetext.md D5).
//
// Nothing here writes to the terminal itself or starts a process. A
// sequence leaves as a string the caller places, and a native
// clipboard or notifier is a hook the program supplies. Text from a
// program, which may be an agent's, is stripped of control bytes before it
// is encoded, so it cannot smuggle a sequence into the terminal.
//
// Stability: stable. Exported names change only through the deprecation
// policy in AGENTS.md, "API conventions".
package termsvc

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/internal/sanitize"
	"github.com/maccavelli/go-tui-lib/v2/termcap"
)

// screenLimit is the longest string GNU screen passes on in one piece
// (its MAXSTR); ScreenPassthrough splits a longer sequence into chunks.
const screenLimit = 768

// Wrap returns seq as the multiplexer c names passes it to the outer
// terminal: a tmux passthrough, which needs tmux's allow-passthrough, or a
// screen passthrough. Outside a multiplexer it returns seq.
func Wrap(c termcap.Caps, seq string) string {
	switch c.Mux.Value {
	case termcap.Tmux:
		return ansi.TmuxPassthrough(seq)
	case termcap.Screen:
		return ansi.ScreenPassthrough(seq, screenLimit)
	}
	return seq
}

// ErrScheme is Link's error for a URL whose scheme it does not link.
var ErrScheme = errors.New("termsvc: link scheme not allowed")

// linkSchemes are the schemes a Linker with no Schemes accepts.
var linkSchemes = []string{"http", "https", "file", "mailto"}

// Linker makes OSC 8 hyperlinks to the schemes it allows
// (docs/decisions/0024-MADR-opt-in-and-opt-out-coverage.md A3).
type Linker struct {
	// Schemes are the schemes Link accepts, compared without case. Empty
	// means http, https, file and mailto.
	Schemes []string
}

// Link is Linker{}.Link: it accepts http, https, file and mailto.
func Link(rawURL, text string, params ...string) (string, error) {
	return Linker{}.Link(rawURL, text, params...)
}

// Link returns text as an OSC 8 hyperlink to rawURL, with params (such as
// "id=x") on the opening sequence. It refuses any scheme but its own with
// ErrScheme, and strips control bytes from the URL, the text and the
// params. A URL that does not parse returns url.Parse's error. Lip Gloss's
// Style.Hyperlink is the styling path; Link is the validating one.
func (l Linker) Link(rawURL, text string, params ...string) (string, error) {
	rawURL = strip(rawURL)
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	schemes := l.Schemes
	if len(schemes) == 0 {
		schemes = linkSchemes
	}
	if !slices.ContainsFunc(schemes, func(s string) bool { return strings.EqualFold(s, u.Scheme) }) {
		return "", ErrScheme
	}
	clean := make([]string, len(params))
	for i, p := range params {
		clean[i] = strip(p)
	}
	return ansi.SetHyperlink(rawURL, clean...) + strip(text) + ansi.ResetHyperlink(), nil
}

// PromptStart marks where a shell prompt starts (OSC 133 A). Prompt marks
// let a terminal jump between commands in inline output; on the alternate
// screen they mean nothing.
func PromptStart() string { return ansi.FinalTermPrompt() }

// CommandStart marks where the command line starts, after the prompt
// (OSC 133 B).
func CommandStart() string { return ansi.FinalTermCmdStart() }

// CommandExecuted marks where the command's output starts (OSC 133 C).
func CommandExecuted() string { return ansi.FinalTermCmdExecuted() }

// CommandFinished marks where the command's output ends, with its exit
// status (OSC 133 D).
func CommandFinished(exit int) string { return ansi.FinalTermCmdFinished(strconv.Itoa(exit)) }

// strip is sanitize.Line: escape sequences, controls, bidirectional and
// invisible characters removed, invalid UTF-8 shown as U+FFFD, and each
// run of tabs and line breaks one space
// (docs/decisions/0014-PLAN-hardening.md Step 2;
// docs/decisions/0020-MADR-charm-free-cores-glyphs-and-safetext.md D9 S2).
func strip(s string) string { return sanitize.Line(s) }

// lineBreaks is a run of line breaks with the blanks around it.
var lineBreaks = regexp.MustCompile(`[ \t]*[\r\n]+[ \t]*`)

// clean is s for a notification: escape sequences removed, each run of
// line breaks collapsed to one space, controls removed, blanks at either
// end trimmed, and cut to cells cells, by width, never in the middle of a
// character.
func clean(s string, cells int) string {
	s = lineBreaks.ReplaceAllString(ansi.Strip(s), " ")
	return ansi.Truncate(strings.TrimSpace(sanitize.Line(s)), cells, "")
}
