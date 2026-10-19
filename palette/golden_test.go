package palette

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/theme"
	"github.com/maccavelli/go-tui-lib/tuitest"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// caseTheme is the theme a golden case draws with.
func caseTheme(c tuitest.Case) theme.Theme {
	return theme.New(c.Profile(), theme.Unknown, c.Glyphs())
}

// goldenFrame is one picker state, drawn across the matrix.
type goldenFrame struct {
	providers []Provider
	query     string
}

// TestFramesGolden: the picker's rows, highlights, badges, failures,
// progress and hints, across {colour, none} × {UTF-8, ASCII} at 60 and 100
// columns, each line within the width (AGENTS.md, TUI rules 3 to 6).
func TestFramesGolden(t *testing.T) {
	erring := &fake{name: "Files", search: func(context.Context, Input, func(Hit) bool) error {
		return errors.New("permission denied")
	}}
	frames := map[string]goldenFrame{
		"recents": {providers: []Provider{static{"Recent", []Hit{
			{ID: "open", Text: "Open file", Help: "Opens a file in the editor"},
			{ID: "side", Text: "Toggle sidebar"},
			{ID: "commit", Text: "Git: commit"},
		}}}},
		"highlights": {query: "fi", providers: []Provider{static{"Commands", []Hit{
			{ID: "open", Text: "Open file"}, {ID: "find", Text: "Find in files"},
			{ID: "close", Text: "Close file"}, {ID: "fix", Text: "fixture.go"},
		}}}},
		"truncated": {query: "long", providers: []Provider{static{"Commands", []Hit{
			{ID: "r", Text: "Rebuild the long index of every file in the workspace, then reload all of the panes"},
		}}}},
		"danger": {providers: []Provider{static{"Git", []Hit{
			{ID: "del", Text: "Delete branch", Danger: command.Destructive},
			{ID: "com", Text: "Commit staged", Danger: command.Mutating},
			{ID: "log", Text: "Show log", Danger: command.ReadOnly},
		}}}},
		"disabled": {providers: []Provider{static{"Git", []Hit{
			{ID: "push", Text: "Push", Disabled: "no remote"},
			{ID: "pull", Text: "Pull"},
		}}}},
		"error": {query: "o", providers: []Provider{
			static{"Commands", []Hit{{ID: "open", Text: "Open file"}}}, erring,
		}},
		"searching": {providers: []Provider{
			static{"Commands", []Hit{{ID: "open", Text: "Open file"}, {ID: "save", Text: "Save"}}}, &stuck{},
		}},
		"hint": {providers: []Provider{static{"Commands", []Hit{
			{ID: "x", Text: "Run the thing", Command: "x.cmd", Help: "Runs x"},
			{ID: "y", Text: "Other", Hint: "F5"},
		}}}},
	}
	m := tuitest.Matrix{Widths: []int{60, 100}}
	for name, f := range frames {
		tuitest.Golden(t, "picker-"+name, m, func(c tuitest.Case) string {
			out := drawFrame(t, c, f)
			// The workspace's default method, before the terminal reports
			// grapheme clustering (docs/decisions/0004-MADR-integrate-charm-v2-and-go-1-27.md §3).
			tuitest.Fits(t, out, c.Width, ansi.WcWidth)
			return out
		})
	}
}

// drawFrame opens a picker over f's providers in a workspace of c's theme,
// types f's query, lets its search finish or stall, and draws 10 rows at
// c's width.
func drawFrame(t *testing.T, c tuitest.Case, f goldenFrame) string {
	var out string
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(rule("pane:main", "ctrl+k", "x.cmd", "")), nil, nil, workspace.WithTheme(caseTheme(c)))
		for _, p := range f.providers {
			r.p.Register(p, Availability{})
		}
		r.do(r.p.Open())
		r.settle()
		if f.query != "" {
			r.keys(typed(f.query)...)
		}
		// A stuck provider never finishes: 50ms is three frames, enough for
		// the others' batches.
		for i := 0; i < 50 && r.p.e.running(); i++ {
			time.Sleep(time.Millisecond)
			r.settle()
		}
		out = r.p.View(c.Width, 10)
		r.close()
	})
	return out
}
