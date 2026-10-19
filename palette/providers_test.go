package palette

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"testing/synctest"

	tea "charm.land/bubbletea/v2"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/layout"
	"github.com/maccavelli/go-tui-lib/when"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// registry is a registry of the commands the provider tests use, with a
// gate that records each invocation it is asked about and refuses it, and
// an auditor that records every request.
func registry(t *testing.T, asked *[]command.ID, audit *[]command.Record) *command.Registry {
	t.Helper()
	gate := command.GateFunc(func(_ context.Context, inv *command.Invocation) (command.Verdict, error) {
		*asked = append(*asked, inv.Command.ID)
		return 0, nil
	})
	auditor := command.AuditorFunc(func(r command.Record) { *audit = append(*audit, r) })
	reg := command.NewRegistry(command.WithGate(gate), command.WithAuditor(auditor))
	none := func(context.Context, *command.Invocation, command.NoArgs) (command.Result, error) {
		return command.Result{}, nil
	}
	prompt := command.MustNew("ai.summarise", "Summarise the session", func(context.Context, *command.Invocation, command.NoArgs) (command.Result, error) {
		return command.Result{Text: "Summarise this session."}, nil
	}, command.WithDanger(command.ReadOnly))
	prompt.Kind = command.Prompt
	type target struct {
		Name string `json:"name,omitempty"`
	}
	err := reg.Register(
		command.MustNew("file.open", "Open file", none, command.WithDanger(command.ReadOnly),
			command.WithCategory("File"), command.WithSlash("launch", "xq")),
		command.MustNew("git.push", "Push", none, command.WithDanger(command.Mutating), command.WithWhen("remote")),
		command.MustNew("keys.only", "Not on palette", none, command.WithDanger(command.UI),
			command.WithSurfaces(command.SurfaceKey)),
		command.MustNew("data.remove", "Remove everything", func(context.Context, *command.Invocation, target) (command.Result, error) {
			return command.Result{}, nil
		}, command.WithDanger(command.Destructive)),
		prompt,
	)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

// hitsFor opens a loop over p in wc, searches for q, and returns the hits.
func hitsFor(t *testing.T, p Provider, wc when.Context, q string) []Hit {
	t.Helper()
	l := newLoop(t)
	l.e.register(p, Availability{})
	l.e.begin(wc)
	l.query(q)
	l.finish()
	defer l.e.end()
	return l.e.results()
}

// TestFromRegistry: the commands available on the palette's surface in the
// when context at open, matched by title, category and title, slash name
// and alias, with their danger and parameters.
func TestFromRegistry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var asked []command.ID
		var audit []command.Record
		reg := registry(t, &asked, &audit)
		p := FromRegistry(reg)
		noRemote := when.Map{"remote": when.BoolValue(false)}
		if hs := hitsFor(t, p, noRemote, "push"); len(hs) != 0 {
			t.Errorf("with no remote, push gives %q; want nothing", texts(hs))
		}
		if hs := hitsFor(t, p, when.Map{"remote": when.BoolValue(true)}, "push"); !slices.Equal(texts(hs), []string{"Push"}) {
			t.Errorf("with a remote, push gives %q; want [Push]", texts(hs))
		}
		if hs := hitsFor(t, p, noRemote, "Not on palette"); len(hs) != 0 {
			t.Errorf("a key-only command was offered: %q", texts(hs))
		}
		for _, q := range []string{"launch", "xq", "File: Open"} {
			if hs := hitsFor(t, p, noRemote, q); len(hs) != 1 || hs[0].Command != "file.open" || hs[0].Text != "File: Open file" {
				t.Errorf("%q gives %+v; want File: Open file", q, hs)
			}
		}
		hs := hitsFor(t, p, noRemote, "remove")
		if len(hs) != 1 || hs[0].Danger != command.Destructive || len(hs[0].Params) != 1 || hs[0].Params[0].Name != "name" {
			t.Errorf("remove gives %+v; want its danger and its one parameter", hs)
		}
	})
}

// TestFromRegistryRuns: a command hit runs through the registry from the
// palette: its ResultMsg's request has OriginPalette, a Prompt command's
// PromptMsg reaches the program, and a destructive one runs under the
// registry's policy, which, for the palette, does not ask the gate
// (docs/decisions/0008-PLAN-command-palette.md Step 7, D8).
func TestFromRegistryRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var asked []command.ID
		var audit []command.Record
		reg := registry(t, &asked, &audit)
		run := func(q string) *rig {
			r := newRig(t, allRules(), nil, nil)
			r.p.Register(FromRegistry(reg), Availability{})
			r.open()
			r.keys(typed(q)...)
			r.finish()
			r.keys(keyEnter)
			return r
		}
		r := run("launch")
		res := filterMsgs[command.ResultMsg](r.seen)
		if len(res) != 1 || res[0].Request.ID != "file.open" || res[0].Request.Origin != command.OriginPalette || res[0].Err != nil {
			t.Errorf("running file.open gave the results %+v; want one from the palette", res)
		}
		r = run("summarise")
		if ps := filterMsgs[command.PromptMsg](r.seen); len(ps) != 1 || ps[0].Text != "Summarise this session." {
			t.Errorf("the prompt command sent %+v; want its PromptMsg", ps)
		}
		audit = nil
		r = run("remove")
		r.keys(keyEnter) // the argument stage: name is optional, and left empty
		res = filterMsgs[command.ResultMsg](r.seen)
		if len(res) != 1 || res[0].Request.Origin != command.OriginPalette || res[0].Err != nil {
			t.Errorf("the destructive command's results are %+v; want one, from the palette, run", res)
		}
		if len(audit) != 1 || audit[0].ID != "data.remove" || audit[0].Origin != command.OriginPalette || audit[0].Verdict != command.AllowOnce {
			t.Errorf("the registry audited %+v; want data.remove from the palette, allowed by its policy", audit)
		}
		if len(asked) != 0 {
			t.Errorf("the gate was asked about %q; the policy does not ask it about the palette", asked)
		}
	})
}

// filterMsgs is the messages of type T among msgs.
func filterMsgs[T any](msgs []tea.Msg) []T {
	var out []T
	for _, m := range msgs {
		if v, ok := m.(T); ok {
			out = append(out, v)
		}
	}
	return out
}

// files is a small tree: two files named file, one further from the query,
// and a directory the filter skips.
var files = fstest.MapFS{
	"src/file.go":            {Data: []byte("x")},
	"src/profile_test.go":    {Data: []byte("x")},
	"docs/file.md":           {Data: []byte("x")},
	"node_modules/x/file.js": {Data: []byte("x")},
	"README":                 {Data: []byte("x")},
}

// skipModules skips node_modules.
var skipModules = PathFilterFunc(func(path string, d fs.DirEntry) bool {
	return d.IsDir() && d.Name() == "node_modules"
})

// TestFSWalker: the walker yields the regular files, leaving out what the
// filter skips, and stops when yield does.
func TestFSWalker(t *testing.T) {
	var got []string
	if err := FSWalker(files, skipModules).Walk(context.Background(), func(p string) bool {
		got = append(got, p)
		return true
	}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"README", "docs/file.md", "src/file.go", "src/profile_test.go"}; !slices.Equal(got, want) {
		t.Errorf("the walk gave %q; want %q", got, want)
	}
	n := 0
	if err := FSWalker(files, nil).Walk(context.Background(), func(string) bool { n++; return n < 2 }); err != nil || n != 2 {
		t.Errorf("a walk told to stop after two went on to %d, err %v", n, err)
	}
}

// TestFiles: the file provider ranks a path whose last element matches
// first, uses an index only above its threshold, and, stopped at its
// limit, ends each query with a disabled row saying so.
func TestFiles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, above := range []int{100, 2} {
			p := Files(FSWalker(files, skipModules), WithIndexAbove(above))
			hs := hitsFor(t, p, nil, "file")
			if got := texts(hs); len(got) != 3 || !slices.Contains(got[:2], "src/file.go") || !slices.Contains(got[:2], "docs/file.md") || got[2] != "src/profile_test.go" {
				t.Errorf("above %d, file ranks %q; want the two named file, then profile", above, got)
			}
			set := p.(*filesProvider).set.Load()
			if indexed := set.index != nil; indexed != (len(set.paths) > above) {
				t.Errorf("%d paths above %d: indexed %v", len(set.paths), above, indexed)
			}
		}
		hs := hitsFor(t, Files(FSWalker(files, skipModules), WithMaxFiles(2)), nil, "e")
		last := hs[len(hs)-1]
		if len(hs) != 3 || last.ID != "files.limit" || last.Disabled == "" || !strings.Contains(last.Text, "2 files") {
			t.Errorf("two files at most give %+v; want two hits and the limit's row last", hs)
		}
	})
}

// opener is a provider that records each Open, the when context it was
// given, and whether a search came before it.
type opener struct {
	*fake
	opens   atomic.Int32
	opened  atomic.Bool
	early   atomic.Bool // a search ran before Open
	lastKey string
}

func (o *opener) Open(wc when.Context) {
	o.opens.Add(1)
	o.opened.Store(true)
	if v, ok := wc.Value("k"); ok {
		o.lastKey = v.String()
	}
}

// TestOpener: Open runs once per opening, before its first search, with
// the opening's when context, when the palette opens.
func TestOpener(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := &opener{}
		o.fake = &fake{name: "o", search: func(context.Context, Input, func(Hit) bool) error {
			if !o.opened.Load() {
				o.early.Store(true)
			}
			return nil
		}}
		l := newLoop(t)
		l.e.register(o, Availability{})
		l.e.begin(when.Map{"k": when.StringValue("one")})
		if o.opens.Load() != 1 {
			t.Fatalf("begin opened it %d times; want once, at once", o.opens.Load())
		}
		for _, q := range []string{"a", "ab"} {
			l.query(q)
			l.finish()
		}
		l.e.begin(when.Map{"k": when.StringValue("two")})
		l.query("a")
		l.finish()
		if n := o.opens.Load(); n != 2 || o.early.Load() || o.lastKey != `"two"` && o.lastKey != "two" {
			t.Errorf("two openings: %d opens, early %v, last key %q; want 2, false, two", n, o.early.Load(), o.lastKey)
		}
		l.e.end()
	})
}

// titled is a pane with a title that can change.
type titled struct {
	stub
	title string
}

func (p *titled) Title() string { return p.title }

func (p *titled) Update(m tea.Msg) (workspace.Pane, tea.Cmd) {
	p.msgs = append(p.msgs, m)
	return p, nil
}

// TestPanes: the panes as they were when the palette opened, by title;
// choosing a hidden one shows and focuses it; a title changed after the
// opening shows at the next.
func TestPanes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, allRules(), nil, nil)
		side := &titled{id: "side", title: "Metrics"}
		r.w = workspace.New(layout.SidebarRight("main", "side", layout.WithGap(0)),
			map[layout.PaneID]workspace.Pane{"main": r.main, "side": side},
			workspace.WithTheme(asciiTheme), workspace.WithBindings(r.km))
		r.w.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
		r.p = NewPicker(r.w)
		r.p.Register(Panes(r.w), Availability{})
		r.do(r.w.Toggle("side"))
		r.open()
		if got := texts(r.p.e.results()); !slices.Equal(got, []string{"main", "Metrics"}) {
			t.Fatalf("the panes are %q; want [main Metrics]", got)
		}
		side.title = "Stats"
		if got := texts(r.p.e.results()); slices.Contains(got, "Stats") {
			t.Errorf("a title changed while open shows already: %q", got)
		}
		r.keys(keyDown, keyEnter)
		if r.w.Focused() != "side" || r.w.State().IsHidden("side") {
			t.Errorf("choosing the hidden pane left focus on %q, hidden %v; want side, shown", r.w.Focused(), r.w.State().IsHidden("side"))
		}
		r.open()
		if got := texts(r.p.e.results()); !slices.Contains(got, "Stats") {
			t.Errorf("reopened, the panes are %q; want the new title", got)
		}
		r.close()
	})
}

// TestCompletion: a picker WithoutInput opens non-modal, under
// "completion", below the cursor: keys reach the edited pane; SetQuery
// searches; down and tab in overlay:completion move and accept, sending
// SelectedMsg and closing it; the pane's own enter is shadowed only while
// it is open.
func TestCompletion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		r := newRig(t, allRules(rule("pane:main", "enter", "editor.submit", "")), nil, nil)
		cp := NewPicker(r.w, WithoutInput())
		cp.Register(static{"slash", runs.named("cmd", 3)}, Availability{})
		r.do(cp.Open())
		r.settle()
		if got := r.w.Overlays(); !slices.Equal(got, []string{DefaultCompletionID}) || r.w.WhenContext() == nil {
			t.Fatalf("the overlays are %q; want [completion]", got)
		}
		if v, _ := workspace.ModalKey().Get(r.w.WhenContext()); v {
			t.Error("the completion pop-up is modal")
		}
		if first, _, _ := strings.Cut(cp.View(40, 6), "\n"); cp.Cursor() != nil || !strings.Contains(first, "cmd01") {
			t.Errorf("a picker without input has the cursor %v, and draws %q first; want none, and a hit", cp.Cursor(), first)
		}
		r.keys(typed("q")...)
		if !slices.ContainsFunc(r.main.msgs, func(m tea.Msg) bool { k, ok := m.(tea.KeyPressMsg); return ok && k.Text == "q" }) {
			t.Error("a typed key did not reach the edited pane")
		}
		r.keys(workspace.To(DefaultCompletionID, SetQuery("cmd02")))
		r.finish()
		if got := texts(cp.e.results()); !slices.Equal(got, []string{"cmd02"}) {
			t.Fatalf("SetQuery(cmd02) found %q; want [cmd02], not the empty query's three", got)
		}
		r.seen = nil
		r.keys(keyEnter)
		if got := r.requests(); len(got) != 0 {
			t.Errorf("enter with the pop-up open made the requests %q; want none", got)
		}
		r.do(cp.Open())
		r.keys(workspace.To(DefaultCompletionID, SetQuery("cmd")))
		r.finish()
		r.seen = nil
		r.keys(keyDown, keyTab)
		sel := filterMsgs[SelectedMsg](r.seen)
		if len(sel) != 1 || sel[0].ID != DefaultCompletionID || sel[0].Hit.Text != "cmd02" || len(r.w.Overlays()) != 0 {
			t.Errorf("down, tab sent %+v and left the overlays %q; want cmd02 selected and the pop-up closed", sel, r.w.Overlays())
		}
		r.seen = nil
		r.keys(keyEnter)
		if got := r.requests(); !slices.Equal(got, []command.ID{"editor.submit"}) {
			t.Errorf("enter with the pop-up closed made the requests %q; want [editor.submit]", got)
		}
	})
}
