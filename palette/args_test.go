package palette

import (
	"bytes"
	"encoding/json/jsontext"
	"strings"
	"testing"
	"testing/synctest"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/tuitest"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// ranWith records the arguments a hit ran with.
type ranWith struct {
	runs []jsontext.Value
}

// deploy is a hit with one parameter of each kind the stage prompts for,
// a hidden one, and a secret.
func (r *ranWith) deploy() Hit {
	one, five := 1.0, 5.0
	return Hit{ID: "deploy", Text: "Deploy", Params: []command.Param{
		{Name: "target", Type: "string", Required: true, Description: "where to deploy"},
		{Name: "count", Type: "integer", Min: &one, Max: &five, HasDefault: true, Default: 2.0},
		{Name: "internal", Type: "string", Hidden: true},
		{Name: "force", Type: "boolean"},
		{Name: "env", Type: "string", Enum: []any{"dev", "prod"}},
		{Name: "token", Type: "string", Secret: true},
	}, Run: func(args jsontext.Value) tea.Cmd {
		r.runs = append(r.runs, args)
		return nil
	}}
}

// help is the picker's help line, plain.
func help(r *rig) string {
	lines := strings.Split(ansi.Strip(r.p.View(78, 14)), "\n")
	return lines[len(lines)-1]
}

// TestArgumentStage: each parameter is prompted for in order, hidden ones
// skipped; Required and Default hold; a bad integer, and one out of
// bounds, are refused with the reason on the help line; an enum and a
// boolean are chosen from the list; a secret is masked; the hit runs with
// the collected object; and the recents keep its ID, never a value.
func TestArgumentStage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var r2 ranWith
		f := NewFrecency()
		r := newRig(t, allRules(), nil, []Option{WithRecents(f)})
		r.p.Register(static{"cmds", []Hit{r2.deploy()}}, Availability{})
		r.open()
		r.keys(keyEnter)
		if h := help(r); !strings.Contains(h, "target (1 of 5)") || !strings.Contains(h, "where to deploy") {
			t.Fatalf("the stage's help line is %q; want target (1 of 5) and its description", h)
		}
		steps := []struct {
			keys []tea.Msg
			want string // in the help line after
		}{
			{[]tea.Msg{keyEnter}, "target is required"},
			{append(typed("web"), keyEnter), "count (2 of 5)"},
			{append(typed("x"), keyEnter), "count must be a whole number"},
			{append([]tea.Msg{keyEsc}, append(typed("9"), keyEnter)...), "count must be at most 5"},
			{[]tea.Msg{keyEsc, keyEnter}, "force (3 of 5)"},
			{[]tea.Msg{keyDown, keyEnter}, "env (4 of 5)"},
			{append(typed("pro"), keyEnter), "token (5 of 5)"},
		}
		for i, s := range steps {
			r.keys(s.keys...)
			if h := help(r); !strings.Contains(h, s.want) {
				t.Fatalf("step %d: the help line is %q; want %q", i, h, s.want)
			}
		}
		r.keys(typed("s3cret")...)
		if v := r.p.View(78, 14); strings.Contains(v, "s3cret") || !strings.Contains(v, asciiTheme.Glyphs.Mask) {
			t.Errorf("the secret is drawn as %q; want it masked", strings.SplitN(v, "\n", 2)[0])
		}
		r.keys(keyEnter)
		want := `{"count":2,"env":"prod","force":false,"target":"web","token":"s3cret"}`
		if len(r2.runs) != 1 || string(r2.runs[0]) != want {
			t.Fatalf("the hit ran with %q; want %s", r2.runs, want)
		}
		sel := filterMsgs[SelectedMsg](r.seen)
		if len(sel) != 1 || string(sel[0].Args) != want || len(r.w.Overlays()) != 0 {
			t.Errorf("SelectedMsg %+v, overlays %q; want the arguments, and the picker closed", sel, r.w.Overlays())
		}
		var b bytes.Buffer
		if _, err := f.WriteTo(&b); err != nil || strings.Contains(b.String(), "s3cret") || !strings.Contains(b.String(), `"deploy"`) {
			t.Errorf("the recents are %s (%v); want the ID and no value", b.String(), err)
		}
	})
}

// TestFallThrough: a hit with a parameter the stage does not prompt for
// goes to the program with SelectedMsg and no arguments, and does not run
// (docs/decisions/0008-MADR-command-palette.md A3 item 5, A9).
func TestFallThrough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var r2 ranWith
		h := Hit{ID: "tag", Text: "Tag", Params: []command.Param{{Name: "tags", Type: "array", Items: "string"}},
			Run: func(args jsontext.Value) tea.Cmd { r2.runs = append(r2.runs, args); return nil }}
		r := newRig(t, allRules(), nil, nil)
		r.p.Register(static{"cmds", []Hit{h}}, Availability{})
		r.open()
		r.keys(keyEnter)
		sel := filterMsgs[SelectedMsg](r.seen)
		if len(r2.runs) != 0 || len(sel) != 1 || sel[0].Args != nil || sel[0].Hit.ID != "tag" || len(r.w.Overlays()) != 0 {
			t.Errorf("an array parameter ran %q, sent %+v, left %q; want nothing run, SelectedMsg with no arguments, closed", r2.runs, sel, r.w.Overlays())
		}
	})
}

// TestArgumentGolden: the argument stage drawn across the matrix, with a
// secret typed; no frame holds the secret.
func TestArgumentGolden(t *testing.T) {
	m := tuitest.Matrix{Widths: []int{60, 100}}
	tuitest.Golden(t, "picker-argument-secret", m, func(c tuitest.Case) string {
		var out string
		synctest.Test(t, func(t *testing.T) {
			var r2 ranWith
			h := r2.deploy()
			h.Params = []command.Param{{Name: "token", Type: "string", Secret: true, Description: "the API token"}}
			r := newRig(t, allRules(), nil, nil, workspace.WithTheme(caseTheme(c)))
			r.p.Register(static{"cmds", []Hit{h}}, Availability{})
			r.open()
			r.keys(keyEnter)
			r.keys(typed("s3cret")...)
			out = r.p.View(c.Width, 6)
			r.close()
		})
		if strings.Contains(out, "s3cret") {
			t.Errorf("a frame holds the secret: %q", out)
		}
		tuitest.Fits(t, out, c.Width, ansi.WcWidth)
		return out
	})
}
