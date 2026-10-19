package palette

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/glyph"
	"github.com/maccavelli/go-tui-lib/keymap"
	"github.com/maccavelli/go-tui-lib/layout"
	"github.com/maccavelli/go-tui-lib/theme"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// stub is a pane that records what it is sent.
type stub struct {
	id   string
	msgs []tea.Msg
}

func (s *stub) Update(m tea.Msg) (workspace.Pane, tea.Cmd) {
	s.msgs = append(s.msgs, m)
	return s, nil
}

func (s *stub) View(int, int) string { return s.id }

// static is a provider of fixed hits: the ones the query matches, scored,
// or all of them, in order, for an empty query.
type static struct {
	name string
	hits []Hit
}

func (s static) Name() string { return s.name }

func (s static) Search(_ context.Context, in Input, yield func(Hit) bool) error {
	for _, h := range s.hits {
		if sc, ok := in.Matcher.Score(h.Text); ok {
			h.Score = sc
			if !yield(h) {
				return nil
			}
		}
	}
	return nil
}

func (s static) Discover(_ context.Context, yield func(Hit) bool) error {
	for _, h := range s.hits {
		if !yield(h) {
			return nil
		}
	}
	return nil
}

// stuck is a provider whose searches block until they are cancelled, and
// which counts the cancellations and its stops.
type stuck struct {
	cancelled, stops atomic.Int32
}

func (s *stuck) Name() string { return "stuck" }
func (s *stuck) Stop()        { s.stops.Add(1) }

func (s *stuck) Search(ctx context.Context, _ Input, _ func(Hit) bool) error {
	<-ctx.Done()
	s.cancelled.Add(1)
	return ctx.Err()
}

func (s *stuck) Discover(ctx context.Context, _ func(Hit) bool) error {
	return s.Search(ctx, Input{}, nil)
}

// ran records the hits that ran, on the loop.
type ran struct{ ids []string }

// hit is a hit named id that records its run.
func (r *ran) hit(id string) Hit {
	return Hit{ID: id, Text: id, Run: func(jsontext.Value) tea.Cmd {
		r.ids = append(r.ids, id)
		return nil
	}}
}

// named is n hits named prefix01 onwards.
func (r *ran) named(prefix string, n int) []Hit {
	out := make([]Hit, n)
	for i := range out {
		out[i] = r.hit(fmt.Sprintf("%s%02d", prefix, i+1))
	}
	return out
}

// asciiTheme is the plain theme the behaviour tests draw with.
var asciiTheme = theme.New(colorprofile.ASCII, theme.Unknown, glyph.ASCII())

// rig is a 120 by 40 workspace with a main and a side pane, a keymap, a
// picker, and a loop that runs it as Bubble Tea would, inside a synctest
// bubble.
type rig struct {
	t    *testing.T
	w    *workspace.Workspace
	p    *Picker
	km   *keymap.Keymap
	main *stub
	msgs chan tea.Msg
	seen []tea.Msg // every message the workspace was given
}

// newRig builds a rig whose keymap has rules as its defaults, and user as
// a layer when not nil.
func newRig(t *testing.T, rules []keymap.Default, user []keymap.Binding, popts []Option, wopts ...workspace.Option) *rig {
	t.Helper()
	var layers [][]keymap.Binding
	if user != nil {
		layers = append(layers, user)
	}
	km, err := keymap.New(keymap.Settings{}, rules, layers...)
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, km: km, main: &stub{id: "main"}, msgs: make(chan tea.Msg, 4096)}
	panes := map[layout.PaneID]workspace.Pane{"main": r.main, "side": &stub{id: "side"}}
	opts := append([]workspace.Option{workspace.WithTheme(asciiTheme), workspace.WithBindings(km)}, wopts...)
	r.w = workspace.New(layout.SidebarRight("main", "side", layout.WithGap(0)), panes, opts...)
	r.w.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	r.p = NewPicker(r.w, append([]Option{WithGOOS("linux")}, popts...)...)
	return r
}

// allRules is the workspace's and the palette's defaults.
func allRules(extra ...keymap.Default) []keymap.Default {
	return slices.Concat(workspace.DefaultRules(), DefaultRules(), extra)
}

// do runs cmd in a goroutine of its own, and queues its message.
func (r *rig) do(cmd tea.Cmd) {
	if cmd != nil {
		go func() { r.msgs <- cmd() }()
	}
}

// give hands msg to the workspace, and runs its command.
func (r *rig) give(msg tea.Msg) {
	r.seen = append(r.seen, msg)
	r.do(r.w.Update(msg))
}

// settle delivers messages until every goroutine is blocked and none is
// queued.
func (r *rig) settle() {
	for {
		synctest.Wait()
		select {
		case m := <-r.msgs:
			switch m := m.(type) {
			case nil:
			case tea.BatchMsg:
				for _, c := range m {
					r.do(c)
				}
			default:
				r.give(m)
			}
		default:
			return
		}
	}
}

// keys gives the workspace msgs in one burst, with no message between
// them, then settles.
func (r *rig) keys(msgs ...tea.Msg) {
	for _, m := range msgs {
		r.give(m)
	}
	r.settle()
}

// finish lets the bubble's clock move until the picker's search is done.
func (r *rig) finish() {
	r.settle()
	for range 60_000 {
		if !r.p.e.running() {
			return
		}
		time.Sleep(time.Millisecond)
		r.settle()
	}
	r.t.Fatal("the search did not finish within a minute")
}

// open opens the picker and lets its first search finish.
func (r *rig) open(opts ...OverlayOption) {
	r.do(r.p.Open(opts...))
	r.finish()
}

// close closes the picker, if open, so the bubble ends with nothing
// running.
func (r *rig) close() {
	if r.p.isOpen {
		r.keys(workspace.Close(r.p.id))
	}
}

// requests is the IDs of the RequestMsgs the workspace was given.
func (r *rig) requests() []command.ID {
	var out []command.ID
	for _, m := range r.seen {
		if q, ok := m.(workspace.RequestMsg); ok {
			out = append(out, q.Request.ID)
		}
	}
	return out
}

// row is the picker's drawn row i, after the input, at its content size.
func (r *rig) row(i int) string {
	lines := strings.Split(r.p.View(78, 14), "\n")
	return lines[1+i]
}

func press(code rune, mod tea.KeyMod) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: mod} }

func typed(s string) []tea.Msg {
	var out []tea.Msg
	for _, c := range s {
		out = append(out, tea.KeyPressMsg{Code: c, Text: string(c)})
	}
	return out
}

var (
	keyDown  = press(tea.KeyDown, 0)
	keyUp    = press(tea.KeyUp, 0)
	keyEnter = press(tea.KeyEnter, 0)
	keyTab   = press(tea.KeyTab, 0)
	keyEsc   = press(tea.KeyEscape, 0)
	keyPgDn  = press(tea.KeyPgDown, 0)
	keyPgUp  = press(tea.KeyPgUp, 0)
	ctrlP    = press('p', tea.ModCtrl)
	ctrlN    = press('n', tea.ModCtrl)
)

// TestOpenKey: with no overlay open, ctrl+p reaches the program as
// palette.open; dispatching OpenCommand's command opens the picker; with
// another modal overlay open, ctrl+p is not matched and reaches it.
func TestOpenKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(), nil, nil)
		r.keys(ctrlP)
		if got := r.requests(); !slices.Equal(got, []command.ID{cmdOpen}) {
			t.Fatalf("ctrl+p made the requests %q; want [palette.open]", got)
		}
		reg := command.NewRegistry()
		if err := reg.Register(r.p.OpenCommand(cmdOpen, "Open the palette")); err != nil {
			t.Fatal(err)
		}
		req := r.seen[len(r.seen)-1].(workspace.RequestMsg).Request
		r.do(reg.Dispatch(context.Background(), req))
		r.finish()
		if got := r.w.Overlays(); !slices.Equal(got, []string{DefaultID}) {
			t.Fatalf("after dispatching palette.open the overlays are %q; want [palette]", got)
		}
		r.close()

		dlg := &stub{id: "dlg"}
		r.do(r.w.Push(workspace.Overlay{ID: "dlg", Pane: dlg, Width: 20, Height: 6, Modal: true}))
		r.seen = nil
		r.keys(ctrlP)
		if got := r.requests(); len(got) != 0 {
			t.Errorf("with a modal overlay open, ctrl+p made the requests %q", got)
		}
		if !slices.ContainsFunc(dlg.msgs, func(m tea.Msg) bool { k, ok := m.(tea.KeyPressMsg); return ok && k.String() == "ctrl+p" }) {
			t.Errorf("the modal overlay was not given ctrl+p")
		}
	})
}

// TestPickerKeys: inside the picker its keys move, page, complete and
// accept, through CommandMsg, and none becomes a RequestMsg; printable keys
// reach the input.
func TestPickerKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", runs.named("item", 30)}, Availability{})
		r.open()
		for _, step := range []struct {
			key tea.Msg
			sel int
		}{
			{keyDown, 1}, {ctrlN, 2}, {ctrlP, 1}, {keyUp, 0}, {keyPgDn, 12}, {keyPgUp, 0},
		} {
			r.keys(step.key)
			if r.p.sel != step.sel {
				t.Errorf("after %v the selection is %d; want %d", step.key, r.p.sel, step.sel)
			}
		}
		r.keys(keyDown, keyTab)
		r.finish()
		if v := r.p.input.Value(); v != "item02" {
			t.Errorf("tab completed the input to %q; want item02", v)
		}
		r.keys(typed("x")...)
		if v := r.p.input.Value(); v != "item02x" {
			t.Errorf("a printable key left the input %q; want item02x", v)
		}
		if got := r.requests(); len(got) != 0 {
			t.Errorf("the picker's keys made the requests %q", got)
		}
		r.keys(press(tea.KeyBackspace, 0))
		r.finish()
		r.keys(keyEnter)
		if !slices.Equal(runs.ids, []string{"item02"}) || len(r.w.Overlays()) != 0 {
			t.Errorf("enter ran %q and left the overlays %q; want item02 run and the picker closed", runs.ids, r.w.Overlays())
		}
	})
}

// TestBurstOrder: down, down, enter, read together, run the third hit.
func TestBurstOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", []Hit{runs.hit("first"), runs.hit("second"), runs.hit("third")}}, Availability{})
		r.open()
		r.keys(keyDown, keyDown, keyEnter)
		if !slices.Equal(runs.ids, []string{"third"}) {
			t.Errorf("down, down, enter ran %q; want [third]", runs.ids)
		}
	})
}

// TestEsc: esc clears a query, then closes the picker.
func TestEsc(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", runs.named("item", 3)}, Availability{})
		r.open()
		r.keys(typed("it")...)
		r.finish()
		r.keys(keyEsc)
		r.finish()
		if v, open := r.p.input.Value(), r.w.Overlays(); v != "" || !slices.Equal(open, []string{DefaultID}) {
			t.Fatalf("after the first esc the query is %q and the overlays %q; want it cleared and still open", v, open)
		}
		r.keys(keyEsc)
		if open := r.w.Overlays(); len(open) != 0 || r.p.isOpen {
			t.Errorf("after the second esc the overlays are %q; want the picker closed", open)
		}
	})
}

// TestClosedEndsSearch: a picker closed by esc with a provider still
// searching cancels its search and stops its providers, once it is told it
// closed (docs/decisions/0008-MADR-command-palette.md A7).
func TestClosedEndsSearch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(), nil, nil)
		s := &stuck{}
		r.p.Register(s, Availability{})
		r.do(r.p.Open())
		r.settle()
		if !r.p.e.running() {
			t.Fatal("the stuck provider is not searching")
		}
		r.keys(keyEsc)
		if c, st := s.cancelled.Load(), s.stops.Load(); c != 1 || st != 1 {
			t.Errorf("closing cancelled %d searches and stopped %d times; want 1 and 1", c, st)
		}
	})
}

// TestUserRebind: a user binding in kind:picker moves the selection, and
// the default key it removed no longer does.
func TestUserRebind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		j, _ := keymap.ParseSequence("j", nil)
		down, _ := keymap.ParseSequence("down", nil)
		user := []keymap.Binding{
			{Keys: j, Command: cmdNext, Scope: scopePicker},
			{Keys: down, Command: cmdNext, Scope: scopePicker, Remove: true},
		}
		r := newRig(t, allRules(), user, nil)
		r.p.Register(static{"list", runs.named("item", 3)}, Availability{})
		r.open()
		r.keys(keyDown)
		if r.p.sel != 0 {
			t.Errorf("the removed down moved the selection to %d", r.p.sel)
		}
		r.keys(typed("j")...)
		if r.p.sel != 1 {
			t.Errorf("the user's j left the selection at %d; want 1", r.p.sel)
		}
		r.close()
	})
}

// TestWithoutRules: without the palette's rules, down reaches the input,
// and the selection stays.
func TestWithoutRules(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, workspace.DefaultRules(), nil, nil)
		r.p.Register(static{"list", runs.named("item", 3)}, Availability{})
		r.open()
		r.keys(keyDown, keyDown)
		if r.p.sel != 0 {
			t.Errorf("without the palette's rules down moved the selection to %d", r.p.sel)
		}
		r.close()
	})
}

// TestThemeFollows: the picker draws in the workspace's theme, which
// follows the terminal's background without reopening.
func TestThemeFollows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(), nil, nil, workspace.WithProfile(colorprofile.TrueColor))
		r.w = workspace.New(layout.SidebarRight("main", "side"), map[layout.PaneID]workspace.Pane{"main": r.main, "side": &stub{id: "side"}},
			workspace.WithProfile(colorprofile.TrueColor), workspace.WithBindings(r.km))
		r.w.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
		r.p = NewPicker(r.w)
		r.p.Register(static{"list", []Hit{{ID: "a", Text: "a", Help: "help text"}, runs.hit("b")}}, Availability{})
		r.open()
		r.keys(tea.BackgroundColorMsg{Color: color.Black})
		dark := r.p.View(78, 14)
		r.keys(tea.BackgroundColorMsg{Color: color.White})
		light := r.p.View(78, 14)
		if r.w.Theme().Background != theme.Light {
			t.Fatalf("the workspace's background is %v; want light", r.w.Theme().Background)
		}
		if dark == light {
			t.Errorf("the picker drew the same on a dark and a light background:\n%s", light)
		}
		r.close()
	})
}

// TestEscapeSequenceRow: a hit's text with an escape sequence and a newline
// draws as one row of its visible text.
func TestEscapeSequenceRow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", []Hit{{ID: "x", Text: "a\x1b[31mred\x1b[0m\nline"}}}, Availability{})
		r.open()
		view := r.p.View(78, 14)
		if n := strings.Count(view, "\n") + 1; n != 14 {
			t.Errorf("the view has %d rows; want 14", n)
		}
		if row := ansi.Strip(r.row(0)); !strings.Contains(row, "ared line") || strings.Contains(row, "\x1b") {
			t.Errorf("the row is %q; want the visible text ared line", row)
		}
		r.close()
	})
}

// TestHintFromOpenPath: a hit's key hint is the key bound to its command on
// the key path when the picker opened, and follows SetBindings.
func TestHintFromOpenPath(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(rule("pane:main", "ctrl+k", "x.cmd", "")), nil, nil)
		r.p.Register(static{"list", []Hit{{ID: "c", Text: "run x", Command: "x.cmd"}}}, Availability{})
		path := r.w.KeyPath()
		want := r.km.Shortcut("x.cmd", path, "linux", asciiTheme.Glyphs)
		if want == "" {
			t.Fatal("the test keymap gives no shortcut")
		}
		r.open()
		if row := ansi.Strip(r.row(0)); !strings.HasSuffix(row, want) {
			t.Errorf("the row is %q; want it to end with the hint %q", row, want)
		}
		km2, err := keymap.New(keymap.Settings{}, allRules(rule("pane:main", "ctrl+j", "x.cmd", "")))
		if err != nil {
			t.Fatal(err)
		}
		r.w.SetBindings(km2)
		want2 := km2.Shortcut("x.cmd", path, "linux", asciiTheme.Glyphs)
		if row := ansi.Strip(r.row(0)); !strings.HasSuffix(row, want2) || strings.Contains(row, want) {
			t.Errorf("after SetBindings the row is %q; want the hint %q only", row, want2)
		}
		r.close()
	})
}

// TestOnlyVisibleRowsMatched: the picker finds ranges for the rows it
// draws, and no others.
func TestOnlyVisibleRowsMatched(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", runs.named("x", 50)}, Availability{})
		r.open(WithSize(60, 8))
		r.keys(typed("x")...)
		r.finish()
		calls := 0
		r.p.match = func(m *fuzzy.Matcher, s string) []fuzzy.Range {
			calls++
			return ranges(m, s)
		}
		r.p.View(58, 6)
		if calls != 4 {
			t.Errorf("drawing 4 rows of 50 hits matched %d of them; want 4", calls)
		}
		r.close()
	})
}

// bracketTheme is asciiTheme with a highlight that brackets the text it
// is given, so the highlighted bytes can be read without a terminal.
func bracketTheme() theme.Theme {
	t := theme.New(colorprofile.ASCII, theme.Unknown, glyph.ASCII())
	t.Styles.Accent = lipgloss.NewStyle().Transform(func(s string) string { return "[" + s + "]" })
	return t
}

// TestHighlightWidths: under WcWidth and under GraphemeWidth, a row with a
// ZWJ family before the match draws the match, and only the match,
// highlighted; a match in the truncated part of a row is not highlighted
// (docs/decisions/0008-MADR-command-palette.md A4 item 2, option (a)).
func TestHighlightWidths(t *testing.T) {
	family := "\U0001F468\u200D\U0001F469\u200D\U0001F467"
	for name, m := range map[string]ansi.Method{"WcWidth": ansi.WcWidth, "GraphemeWidth": ansi.GraphemeWidth} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r := newRig(t, allRules(), nil, nil, workspace.WithTheme(bracketTheme()), workspace.WithWidthMethod(m))
				r.p.Register(static{"list", []Hit{
					{ID: "z", Text: "ab" + family + "cd file"},
					{ID: "long", Text: strings.Repeat("z", 60) + " file"},
				}}, Availability{})
				r.open()
				r.keys(typed("file")...)
				r.finish()
				rows := strings.Split(ansi.Strip(r.p.View(30, 6)), "\n")
				if !strings.Contains(rows[1], "ab"+family+"cd [file]") || strings.Count(rows[1], "[") != 1 {
					t.Errorf("the family row is %q; want only file highlighted", rows[1])
				}
				if strings.Contains(rows[2], "[") || !strings.HasSuffix(strings.TrimRight(rows[2], " "), asciiTheme.Glyphs.Ellipsis) {
					t.Errorf("the truncated row is %q; want it cut with no highlight", rows[2])
				}
				r.close()
			})
		})
	}
}

// TestProviderRanges: a hit's own ranges are drawn as they are, and a range
// outside its text is skipped.
func TestProviderRanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(), nil, nil, workspace.WithTheme(bracketTheme()))
		r.p.Register(static{"list", []Hit{
			{ID: "a", Text: "abcdef", Ranges: []fuzzy.Range{{Start: 2, End: 4}}},
			{ID: "b", Text: "ghij", Ranges: []fuzzy.Range{{Start: 3, End: 99}, {Start: 1, End: 1}}},
		}}, Availability{})
		r.open()
		rows := strings.Split(ansi.Strip(r.p.View(40, 6)), "\n")
		if !strings.Contains(rows[1], "ab[cd]ef") {
			t.Errorf("the row is %q; want the hit's own range highlighted", rows[1])
		}
		if !strings.Contains(rows[2], "ghij") || strings.Contains(rows[2], "[") {
			t.Errorf("the row is %q; want the ranges outside the text skipped", rows[2])
		}
		r.close()
	})
}

// TestCursor: the cursor is the input's, after the prompt and the query,
// and the workspace offsets it into the overlay.
func TestCursor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", runs.named("item", 3)}, Availability{})
		r.open()
		r.keys(typed("ab")...)
		r.finish()
		prompt := ansi.StringWidth(asciiTheme.Glyphs.Prompt + " ")
		c := r.p.Cursor()
		if c == nil || c.X != prompt+2 || c.Y != 0 {
			t.Fatalf("the picker's cursor is %+v; want %d, 0", c, prompt+2)
		}
		// The 80 by 16 overlay is centred in 120 by 40, its content inside a
		// border: from 21, 13.
		if wc := r.w.Cursor(); wc == nil || wc.X != 21+prompt+2 || wc.Y != 13 {
			t.Errorf("the workspace's cursor is %+v; want %d, 13", wc, 21+prompt+2)
		}
		r.close()
	})
}

// TestMouse: the wheel scrolls the rows, and a click runs the hit under it.
func TestMouse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", runs.named("item", 30)}, Availability{})
		r.open()
		r.w.Render() // the mouse is hit-tested against the frame drawn last
		r.keys(tea.MouseWheelMsg(tea.Mouse{X: 30, Y: 20, Button: tea.MouseWheelDown}))
		if r.p.top != 1 || r.p.sel != 1 {
			t.Errorf("the wheel left the top row %d and the selection %d; want 1 and 1", r.p.top, r.p.sel)
		}
		// Content row 3, the third row of results: 13 + 3.
		r.w.Render()
		r.keys(tea.MouseClickMsg(tea.Mouse{X: 30, Y: 16, Button: tea.MouseLeft}))
		if !slices.Equal(runs.ids, []string{"item04"}) {
			t.Errorf("the click ran %q; want [item04]", runs.ids)
		}
	})
}

// TestDisabled: accepting a disabled hit runs nothing, keeps the picker
// open, and shows the reason.
func TestDisabled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		h := runs.hit("nope")
		h.Disabled = "not while streaming"
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"list", []Hit{h}}, Availability{})
		r.open()
		r.keys(keyEnter)
		lines := strings.Split(ansi.Strip(r.p.View(78, 14)), "\n")
		if len(runs.ids) != 0 || len(r.w.Overlays()) != 1 || !strings.Contains(lines[13], "not while streaming") {
			t.Errorf("a disabled hit ran %q, left the overlays %q, and the help line %q", runs.ids, r.w.Overlays(), lines[13])
		}
		r.close()
	})
}

// TestPrefixAccept: accepting a prefix "?" lists fills the input with it.
func TestPrefixAccept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(prefixed{words("Commands", "open"), ">"}, Availability{})
		r.open()
		r.keys(typed("?")...)
		r.finish()
		r.keys(keyEnter)
		r.finish()
		if v, open := r.p.input.Value(), r.w.Overlays(); v != ">" || len(open) != 1 {
			t.Errorf("accepting the prefix left the input %q and the overlays %q; want > and open", v, open)
		}
		r.close()
	})
}
