package palette

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"strconv"
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/internal/sanitize"
	"github.com/maccavelli/go-tui-lib/keymap"
	"github.com/maccavelli/go-tui-lib/theme"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// The commands a Picker runs itself, the one that opens it, and the scope
// its keys are bound in (docs/decisions/0008-MADR-command-palette.md A3
// item 1).
const (
	cmdOpen     command.ID    = "palette.open"
	cmdNext     command.ID    = "palette.select.next"
	cmdPrev     command.ID    = "palette.select.prev"
	cmdPageNext command.ID    = "palette.page.next"
	cmdPagePrev command.ID    = "palette.page.prev"
	cmdAccept   command.ID    = "palette.accept"
	cmdComplete command.ID    = "palette.complete"
	scopePicker command.Scope = "kind:picker"
	// scopeCompletion is the default completion pop-up's overlay scope: a
	// non-modal overlay's KeyContexts are not on the key path, its
	// overlay:<id> is (docs/decisions/0008-MADR-command-palette.md A3 item
	// 6).
	scopeCompletion command.Scope = "overlay:" + DefaultCompletionID
)

// DefaultRules is the palette's default bindings: ctrl+p to palette.open
// globally, unless a modal overlay is open; in kind:picker, up and ctrl+p
// to select the previous hit, down and ctrl+n the next, pgup and pgdown to
// page, enter to accept and tab to complete the input to the selected hit;
// and in overlay:completion, the default completion pop-up's scope, up and
// ctrl+p, down and ctrl+n, and tab and enter to accept, which shadow the
// edited pane's own bindings of those keys only while the pop-up is open.
// esc stays the workspace's, and none is ctrl+c.
//
// A program builds one keymap with these among its defaults, beside
// workspace.DefaultRules, so that one user file rebinds both, and gives it
// to the workspace. Without them, the picker's keys reach its input as
// text, and nothing moves the selection.
func DefaultRules() []keymap.Default {
	return []keymap.Default{
		rule(command.Global, "ctrl+p", cmdOpen, "!workspace.modal"),
		rule(scopePicker, "up", cmdPrev, ""),
		rule(scopePicker, "ctrl+p", cmdPrev, ""),
		rule(scopePicker, "down", cmdNext, ""),
		rule(scopePicker, "ctrl+n", cmdNext, ""),
		rule(scopePicker, "pgup", cmdPagePrev, ""),
		rule(scopePicker, "pgdown", cmdPageNext, ""),
		rule(scopePicker, "enter", cmdAccept, ""),
		rule(scopePicker, "tab", cmdComplete, ""),
		rule(scopeCompletion, "up", cmdPrev, ""),
		rule(scopeCompletion, "ctrl+p", cmdPrev, ""),
		rule(scopeCompletion, "down", cmdNext, ""),
		rule(scopeCompletion, "ctrl+n", cmdNext, ""),
		rule(scopeCompletion, "tab", cmdAccept, ""),
		rule(scopeCompletion, "enter", cmdAccept, ""),
	}
}

// SetQuery is the message a pane sends a completion pop-up, through
// workspace.To or SendOverlay, as the token it completes changes: the
// picker searches for q.
func SetQuery(q string) tea.Msg { return setQueryMsg{q: q} }

type setQueryMsg struct{ q string }

// SelectedMsg is sent when a hit is accepted, beside what its Run returns:
// ID is the overlay ID the picker was open under, Hit the hit, and Args
// the arguments it ran with, or nil. A completion pop-up's editor reads it
// to insert the hit.
type SelectedMsg struct {
	ID   string
	Hit  Hit
	Args jsontext.Value
}

// rule is a default binding of keys to id in scope. The keys are fixed, and
// parse: an error is a bug.
func rule(scope command.Scope, keys string, id command.ID, when string) keymap.Default {
	q, err := keymap.ParseSequence(keys, nil)
	if err != nil {
		panic(err)
	}
	return keymap.Default{
		Keys: q, Command: id, When: when, Scope: scope,
		Location: keymap.Location{Layer: keymap.DefaultLayer}}
}

// navigation reports whether id is one of the commands a Picker consumes.
func navigation(id command.ID) bool {
	switch id {
	case cmdNext, cmdPrev, cmdPageNext, cmdPagePrev, cmdAccept, cmdComplete:
		return true
	}
	return false
}

// Picker is the palette: an input, the best hits of its providers, and a
// help line, drawn as a modal workspace overlay. It reads its theme, width
// method and keymap from the workspace each time it draws, so it follows
// the terminal's background and a rebuilt keymap while open.
//
// A Picker is a workspace.Pane, and runs on the workspace's loop. It is not
// safe for concurrent use: its methods are called from the program's
// Update. Its zero value is not usable; call NewPicker.
type Picker struct {
	w     *workspace.Workspace
	e     *engine
	input textinput.Model
	// match finds a drawn hit's ranges; a test counts its calls.
	match func(m *fuzzy.Matcher, s string) []fuzzy.Range

	id       string
	path     keymap.Path // the key path when it opened, for hints
	isOpen   bool
	closing  bool // a hit was accepted: no more input until it closes
	sel, top int  // the selected hit, and the first row drawn
	height   int  // the content's height, from SizeMsg
	reason   string
	stage    *stage // the argument stage, or nil
}

// NewPicker makes a picker over w. It opens with Open.
func NewPicker(w *workspace.Workspace, opts ...Option) *Picker {
	p := &Picker{w: w, e: newEngine(opts...), input: textinput.New(), match: ranges}
	p.input.SetVirtualCursor(false)
	p.input.CharLimit = fuzzy.MaxQuery
	p.resetInput()
	return p
}

// resetInput leaves the argument stage's input for the search's: its
// placeholder, and nothing masked.
func (p *Picker) resetInput() {
	p.stage = nil
	p.input.Placeholder = sanitize.Line(p.e.cfg.placeholder)
	p.input.EchoMode = textinput.EchoNormal
}

// hits is what the rows list: the argument stage's options, or the
// search's hits.
func (p *Picker) hits() []Hit {
	if p.stage != nil {
		h, _ := p.stageOptions()
		return h
	}
	return p.e.results()
}

// matcher is the query the drawn rows are matched with.
func (p *Picker) matcher() *fuzzy.Matcher {
	if p.stage != nil {
		return fuzzy.NewMatcher(p.input.Value())
	}
	return p.e.matcher()
}

// ranges is the byte ranges of s that m matches, or none.
func ranges(m *fuzzy.Matcher, s string) []fuzzy.Range {
	if m == nil || m.Query() == "" {
		return nil
	}
	if mt, ok := m.Match(s); ok {
		return mt.Ranges
	}
	return nil
}

// Register adds a provider, offered where a is. Register providers before
// the first Open.
func (p *Picker) Register(pr Provider, a Availability) { p.e.register(pr, a) }

// Open opens the picker with an empty query: as a modal overlay, or,
// WithoutInput, as a non-modal one. It reads the key path and the when
// context first, so that availability and key hints are the ones of where
// the user was. A picker already open is closed first.
func (p *Picker) Open(opts ...OverlayOption) tea.Cmd {
	o := newOverlayConfig(opts, p.e.cfg.noInput)
	var cmds []tea.Cmd
	if p.isOpen && p.id != o.id {
		cmds = append(cmds, p.w.Update(workspace.Close(p.id)))
	}
	path, wc := p.w.KeyPath(), p.w.WhenContext()
	cmds = append(cmds, p.w.Push(workspace.Overlay{
		ID: o.id, Pane: p, Anchor: o.anchor, Width: o.width, Height: o.height, Modal: !p.e.cfg.noInput,
	}))
	p.id, p.path, p.isOpen, p.closing = o.id, path, true, false
	p.resetInput()
	p.input.SetValue("")
	p.e.begin(wc)
	return tea.Batch(append(cmds, p.requery())...)
}

// OpenCommand is a command that opens the picker, for the program to
// register: a UI command that runs on the loop, whose ID DefaultRules binds
// when it is palette.open. opts follow its defaults. It panics on an
// invalid id, as command.MustNew does: the ID is fixed in the program.
func (p *Picker) OpenCommand(id command.ID, title string, opts ...command.Option) command.Command {
	base := []command.Option{
		command.WithDanger(command.UI), command.WithMode(command.Loop),
		command.WithDescription("Opens the palette."),
	}
	return command.MustNew(id, title, func(context.Context, *command.Invocation, command.NoArgs) (command.Result, error) {
		return command.Result{Cmd: p.Open()}, nil
	}, append(base, opts...)...)
}

// KeyContexts names kind:picker, the scope DefaultRules binds its keys in.
func (p *Picker) KeyContexts() []command.Scope { return []command.Scope{scopePicker} }

// ConsumesCommand takes the picker's navigation while it is open.
func (p *Picker) ConsumesCommand(id command.ID) bool {
	return p.live() && navigation(id)
}

// ConsumesEsc takes esc while the query is not empty, to clear it; with an
// empty query, esc closes the picker.
func (p *Picker) ConsumesEsc() bool { return p.live() && p.input.Value() != "" }

// Cursor is the input's cursor, on the first row; a picker WithoutInput
// has none.
func (p *Picker) Cursor() *tea.Cursor {
	if !p.live() || p.e.cfg.noInput {
		return nil
	}
	return p.input.Cursor()
}

// listTop is the content row the results start on: under the input, or
// the first WithoutInput.
func (p *Picker) listTop() int {
	if p.e.cfg.noInput {
		return 0
	}
	return 1
}

// live reports whether the picker is open and takes input.
func (p *Picker) live() bool { return p.isOpen && !p.closing }

// Update takes the workspace's messages, the keys and commands it is given,
// and its providers' hits.
func (p *Picker) Update(msg tea.Msg) (workspace.Pane, tea.Cmd) {
	if cmd, ok := p.e.update(msg); ok {
		p.clamp()
		return p, cmd
	}
	switch m := msg.(type) {
	case workspace.SizeMsg:
		p.height = m.Height
		p.applyTheme(p.w.Theme())
		p.input.SetWidth(max(1, m.Width-ansi.StringWidth(p.input.Prompt)))
	case workspace.PaneFocusMsg:
		cmd := p.input.Focus()
		return p, cmd
	case workspace.PaneBlurMsg:
		p.input.Blur()
	case workspace.OverlayClosedMsg:
		if m.ID == p.id {
			p.isOpen, p.closing = false, false
			p.e.end()
			p.resetInput()
		}
	}
	if !p.live() {
		return p, nil
	}
	cmd := p.act(msg)
	return p, cmd
}

// act takes what the user does while the picker is open: its commands,
// keys, pastes and the mouse.
func (p *Picker) act(msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case setQueryMsg:
		if m.q == p.input.Value() {
			return nil
		}
		return p.setQuery(m.q)
	case workspace.CommandMsg:
		return p.command(m.Request.ID)
	case tea.KeyPressMsg:
		if m.Code == tea.KeyEscape {
			// esc reaches the picker only when ConsumesEsc took it.
			return p.setQuery("")
		}
		return p.edit(msg)
	case tea.PasteMsg:
		return p.edit(msg)
	case tea.MouseWheelMsg:
		switch m.Mouse().Button {
		case tea.MouseWheelUp:
			p.scroll(-1)
		case tea.MouseWheelDown:
			p.scroll(1)
		}
	case tea.MouseClickMsg:
		return p.click(m.Mouse())
	}
	return nil
}

// command runs one of the picker's own commands.
func (p *Picker) command(id command.ID) tea.Cmd {
	switch id {
	case cmdNext:
		p.move(1)
	case cmdPrev:
		p.move(-1)
	case cmdPageNext:
		p.move(max(1, p.listHeight()))
	case cmdPagePrev:
		p.move(-max(1, p.listHeight()))
	case cmdAccept:
		return p.accept(p.sel)
	case cmdComplete:
		if hits := p.hits(); p.sel < len(hits) {
			return p.setQuery(hits[p.sel].Text)
		}
	}
	return nil
}

// edit gives msg to the input, and searches again if the query changed.
func (p *Picker) edit(msg tea.Msg) tea.Cmd {
	before := p.input.Value()
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	if p.input.Value() == before {
		return cmd
	}
	return tea.Batch(cmd, p.requery())
}

// setQuery sets the input to s, with the cursor at its end, and searches.
func (p *Picker) setQuery(s string) tea.Cmd {
	p.input.SetValue(s)
	p.input.CursorEnd()
	return p.requery()
}

// requery searches for the input's text from the first hit.
func (p *Picker) requery() tea.Cmd {
	p.sel, p.top, p.reason = 0, 0, ""
	if p.stage != nil {
		return nil // the options are matched as they are drawn
	}
	return p.e.query(p.input.Value())
}

// accept takes hit i. A disabled hit shows its reason and does not run; a
// prefix "?" listed fills the input. A hit with parameters the argument
// stage prompts for starts it; one with a parameter it does not, such as
// an array or an object, goes to the program with SelectedMsg, and nothing
// runs (docs/decisions/0008-MADR-command-palette.md A3 item 5, A9). In the
// argument stage, it takes the parameter's value.
func (p *Picker) accept(i int) tea.Cmd {
	if p.stage != nil {
		p.sel = i
		return p.stageAccept()
	}
	hits := p.hits()
	if i < 0 || i >= len(hits) {
		return nil
	}
	h := hits[i]
	if h.Disabled != "" {
		p.reason = h.Disabled
		return nil
	}
	if p.e.listingPrefixes() {
		return p.setQuery(h.Text)
	}
	params, ok := argsFor(h)
	switch {
	case !ok:
		return p.finish(h, nil, false)
	case len(params) > 0:
		return p.beginStage(h, params)
	}
	return p.finish(h, nil, true)
}

// finish ends the picker's work on h: it records h in the recents, runs it
// with args when run is set, sends SelectedMsg, and closes the picker.
func (p *Picker) finish(h Hit, args jsontext.Value, run bool) tea.Cmd {
	p.closing = true
	if f := p.e.cfg.recents; f != nil {
		f.Record(h.ID)
	}
	var cmd tea.Cmd
	if run && h.Run != nil {
		cmd = h.Run(args)
	}
	p.e.end()
	id := p.id
	return tea.Batch(cmd,
		func() tea.Msg { return SelectedMsg{ID: id, Hit: h, Args: args} },
		func() tea.Msg { return workspace.Close(id) })
}

// row is one row of the results: a hit, a group's header, or a failed
// provider.
type row struct {
	hit     int // the hit's index, or -1
	header  string
	failure string
}

// rows lays out the results: the hits, with a header before each group
// under ByProvider, then a row for each failed provider.
func (p *Picker) rows(hits []Hit) []row {
	var rs []row
	for i, h := range hits {
		if p.e.cfg.grouping == ByProvider && (i == 0 || h.Group != hits[i-1].Group) {
			rs = append(rs, row{hit: -1, header: h.Group})
		}
		rs = append(rs, row{hit: i})
	}
	for _, f := range p.e.failures() {
		rs = append(rs, row{hit: -1, failure: f})
	}
	return rs
}

// listHeight is how many rows of results are drawn: all but the input and
// the help line.
func (p *Picker) listHeight() int { return max(0, p.height-1-p.listTop()) }

// move moves the selection by d hits, within the hits.
func (p *Picker) move(d int) {
	n := len(p.hits())
	if n == 0 {
		return
	}
	p.sel = min(max(p.sel+d, 0), n-1)
	p.reason = ""
	p.reveal()
}

// clamp keeps the selection on a hit, and in view, after the hits change.
func (p *Picker) clamp() {
	p.sel = min(p.sel, max(0, len(p.hits())-1))
	p.reveal()
}

// reveal scrolls so that the selected hit's row is drawn.
func (p *Picker) reveal() {
	rs := p.rows(p.hits())
	at := 0
	for i, r := range rs {
		if r.hit == p.sel {
			at = i
			break
		}
	}
	lh := p.listHeight()
	if at < p.top {
		p.top = at
	}
	if lh > 0 && at >= p.top+lh {
		p.top = at - lh + 1
	}
	if at > 0 && rs[at-1].header != "" && at-1 < p.top {
		p.top = at - 1 // keep a group's header with its first hit
	}
}

// scroll moves the drawn rows by d, and keeps the selection among them.
func (p *Picker) scroll(d int) {
	rs := p.rows(p.hits())
	lh := p.listHeight()
	p.top = min(max(p.top+d, 0), max(0, len(rs)-lh))
	first, last := -1, -1
	for i := p.top; i < min(len(rs), p.top+lh); i++ {
		if rs[i].hit >= 0 {
			if first < 0 {
				first = rs[i].hit
			}
			last = rs[i].hit
		}
	}
	if first >= 0 && (p.sel < first || p.sel > last) {
		p.sel = min(max(p.sel, first), last)
		p.reason = ""
	}
}

// click runs the hit under a left click, in the picker's own cells.
func (p *Picker) click(m tea.Mouse) tea.Cmd {
	top := p.listTop()
	if m.Button != tea.MouseLeft || m.Y < top || m.Y >= top+p.listHeight() {
		return nil
	}
	rs := p.rows(p.hits())
	if r := p.top + m.Y - top; r < len(rs) && rs[r].hit >= 0 {
		p.sel = rs[r].hit
		return p.accept(p.sel)
	}
	return nil
}

// applyTheme gives the input the theme's prompt, mask and styles.
func (p *Picker) applyTheme(t theme.Theme) {
	p.input.Prompt = t.Glyphs.Prompt + " "
	if r, _ := utf8.DecodeRuneInString(t.Glyphs.Mask); r != utf8.RuneError {
		p.input.EchoCharacter = r
	}
	s := textinput.StyleState{Text: t.Styles.Body, Placeholder: t.Styles.Muted, Prompt: t.Styles.Accent}
	p.input.SetStyles(textinput.Styles{Focused: s, Blurred: s})
}

// View draws the input, unless WithoutInput, the rows in view, and the
// help line, in the workspace's theme and width method.
func (p *Picker) View(width, height int) string {
	t, m := p.w.Theme(), p.w.WidthMethod()
	p.applyTheme(t)
	var lines []string
	if !p.e.cfg.noInput {
		lines = append(lines, sanitize.Truncate(p.input.View(), width, m, ""))
	}
	hits := p.hits()
	rs := p.rows(hits)
	for i := p.top; i < len(rs) && i < p.top+max(0, height-1-p.listTop()); i++ {
		lines = append(lines, p.drawRow(rs[i], hits, width, t, m))
	}
	for len(lines) < height-1 {
		lines = append(lines, "")
	}
	if height >= 2 {
		lines = append(lines, p.helpLine(hits, width, t, m))
	}
	return strings.Join(lines[:min(len(lines), max(height, 1))], "\n")
}

// drawRow draws one row of the results.
func (p *Picker) drawRow(r row, hits []Hit, width int, t theme.Theme, m ansi.Method) string {
	g := t.Glyphs
	blank := strings.Repeat(" ", m.StringWidth(g.Focus)+1)
	switch {
	case r.header != "":
		return blank + t.Styles.Muted.Bold(true).Render(sanitize.Truncate(r.header, width-len(blank), m, g.Ellipsis))
	case r.failure != "":
		return blank + t.Styles.Muted.Render(sanitize.Truncate(r.failure+": failed", width-len(blank), m, g.Ellipsis))
	}
	h, selected := hits[r.hit], r.hit == p.sel
	marker := blank
	if selected {
		marker = g.Focus + " "
	}
	base, mark := t.Styles.Body, t.Styles.Accent.Underline(true)
	if h.Disabled != "" {
		base = t.Styles.Muted
	}
	if selected {
		base, mark = base.Bold(true), mark.Bold(true)
	}

	// The right side: a badge in words, then the key hint.
	var right, rightPlain []string
	if badge, style, ok := badgeOf(h, t); ok {
		text := g.BadgeOpen + badge + g.BadgeClose
		right, rightPlain = append(right, style.Render(text)), append(rightPlain, text)
	}
	hint := h.Hint
	if hint == "" && h.Command != "" {
		hint = p.w.Bindings().Shortcut(h.Command, p.path, p.e.cfg.goos, g)
	}
	if hint != "" {
		right, rightPlain = append(right, t.Styles.Muted.Render(hint)), append(rightPlain, hint)
	}
	rw := m.StringWidth(strings.Join(rightPlain, " "))
	avail := width - m.StringWidth(marker) - rw - 1
	if rw == 0 || avail < 1 {
		avail, right, rw = width-m.StringWidth(marker), nil, 0
	}

	rs := h.Ranges
	if len(rs) == 0 {
		rs = p.match(p.matcher(), h.Text)
	}
	body, used := p.highlight(h.Text, rs, avail, m, g.Ellipsis, base, mark)
	line := marker + body
	if rw > 0 {
		line += strings.Repeat(" ", max(1, width-m.StringWidth(marker)-used-rw)) + strings.Join(right, " ")
	}
	return line
}

// badgeOf is a hit's badge, in words, and its style: disabled, or a
// mutating or destructive command's danger.
func badgeOf(h Hit, t theme.Theme) (string, lipgloss.Style, bool) {
	switch {
	case h.Disabled != "":
		return "disabled", t.Styles.Muted, true
	case h.Danger == command.Destructive:
		return h.Danger.String(), t.Styles.Error, true
	case h.Danger == command.Mutating:
		return h.Danger.String(), t.Styles.Warning, true
	}
	return "", lipgloss.Style{}, false
}

// highlight draws text in at most cells cells: cut first, with the
// workspace's cutter and the ellipsis, then each matched range of the bytes
// the cut kept styled as mark, and the rest as base. A range in the cut
// part is not drawn. Styling the bytes, not cell ranges, keeps the
// highlight on the match under either width method
// (docs/decisions/0008-MADR-command-palette.md A4 item 2, option (a)). It
// returns the line and its width.
func (p *Picker) highlight(text string, matched []fuzzy.Range, cells int, m ansi.Method, ellipsis string, base, mark lipgloss.Style) (string, int) {
	cut := sanitize.Truncate(text, cells, m, ellipsis)
	keep, tail := len(cut), ""
	if cut != text && strings.HasSuffix(cut, ellipsis) && strings.HasPrefix(text, cut[:len(cut)-len(ellipsis)]) {
		keep, tail = len(cut)-len(ellipsis), ellipsis
	}
	var b strings.Builder
	last := 0
	for _, r := range matched {
		if r.Start >= keep || r.Start < last || r.End > len(text) || r.End <= r.Start {
			continue
		}
		end := min(r.End, keep)
		if r.Start > last {
			b.WriteString(base.Render(text[last:r.Start]))
		}
		b.WriteString(mark.Render(text[r.Start:end]))
		last = end
	}
	if last < keep {
		b.WriteString(base.Render(text[last:keep]))
	}
	if tail != "" {
		b.WriteString(base.Render(tail))
	}
	return b.String(), m.StringWidth(cut)
}

// helpLine is the selected hit's help, or a disabled hit's reason, and the
// count, which says in words while providers are still searching.
func (p *Picker) helpLine(hits []Hit, width int, t theme.Theme, m ansi.Method) string {
	g := t.Glyphs
	var count string
	switch n := len(hits); {
	case p.stage != nil:
		// The argument stage: the parameter, its place, and its
		// description or why its value was refused.
		pr := p.stage.param()
		count = sanitize.Line(pr.Name) + " (" + strconv.Itoa(p.stage.i+1) + " of " + strconv.Itoa(len(p.stage.params)) + ")"
		help := cmp.Or(p.reason, pr.Description)
		help = sanitize.Truncate(sanitize.Line(help), max(0, width-m.StringWidth(count)-1), m, g.Ellipsis)
		return t.Styles.Muted.Render(help + strings.Repeat(" ", max(1, width-m.StringWidth(help)-m.StringWidth(count))) + count)
	case p.e.running() && n > 0:
		count = strconv.Itoa(p.sel+1) + " of " + strconv.Itoa(n) + ", searching" + g.Ellipsis
	case p.e.running():
		count = "searching" + g.Ellipsis
	case n > 0:
		count = strconv.Itoa(p.sel+1) + " of " + strconv.Itoa(n)
	case p.input.Value() != "":
		count = "no matches"
	}
	help := p.reason
	if help == "" && p.sel < len(hits) {
		help = hits[p.sel].Help
	}
	cw := m.StringWidth(count)
	help = sanitize.Truncate(help, max(0, width-cw-1), m, g.Ellipsis)
	gap := max(1, width-m.StringWidth(help)-cw)
	if help == "" && count == "" {
		return ""
	}
	return t.Styles.Muted.Render(help + strings.Repeat(" ", gap) + count)
}
