package palette_test

import (
	"fmt"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/glyph"
	"github.com/maccavelli/go-tui-lib/layout"
	"github.com/maccavelli/go-tui-lib/palette"
	"github.com/maccavelli/go-tui-lib/theme"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// note is a pane that shows one line.
type note string

func (n note) Update(tea.Msg) (workspace.Pane, tea.Cmd) { return n, nil }
func (n note) View(int, int) string                     { return string(n) }

// loop runs commands as Bubble Tea does, each in a goroutine of its own,
// and hands their messages to the workspace until none is left.
type loop struct {
	w    *workspace.Workspace
	msgs chan tea.Msg
	wg   sync.WaitGroup
}

func (l *loop) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	l.wg.Add(1)
	go func() { l.msgs <- cmd() }()
}

// settle delivers messages until every command has returned and its
// message has been handled.
func (l *loop) settle() {
	done := make(chan struct{})
	go func() { l.wg.Wait(); close(done) }()
	for {
		select {
		case m := <-l.msgs:
			switch m := m.(type) {
			case tea.BatchMsg:
				for _, c := range m {
					l.run(c)
				}
			case nil:
			default:
				l.run(l.w.Update(m))
			}
			l.wg.Done()
		case <-done:
			return
		}
	}
}

// ExamplePicker opens the palette over a workspace, with one provider of
// themes, and searches it. A program passes every message to the
// workspace, and Bubble Tea runs the commands; here a small loop does.
func ExamplePicker() {
	plain := theme.New(colorprofile.NoTTY, theme.Unknown, glyph.ASCII())
	w := workspace.New(layout.Pane{ID: "main"}, map[layout.PaneID]workspace.Pane{"main": note("editor")},
		workspace.WithTheme(plain))
	w.Update(tea.WindowSizeMsg{Width: 60, Height: 12})

	p := palette.NewPicker(w)
	p.Register(palette.Static("themes", []palette.Item{
		{ID: "dark", Text: "Theme: Dark"},
		{ID: "light", Text: "Theme: Light"},
		{ID: "solarized", Text: "Theme: Solarized Dark"},
	}), palette.Availability{})

	l := &loop{w: w, msgs: make(chan tea.Msg, 64)}
	l.run(p.Open())
	l.settle()
	l.run(w.Update(palette.SetQuery("dark")))
	l.settle()
	// The selected row is bold and the matched letters underlined;
	// ansi.Strip leaves the text.
	for line := range strings.SplitSeq(ansi.Strip(p.View(40, 5)), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// > dark
	// > Theme: Dark
	//   Theme: Solarized Dark
	//
	//                                   1 of 2
}
