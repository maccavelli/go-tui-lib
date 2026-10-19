package palette

import (
	"context"
	"encoding/json/jsontext"
	"slices"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/layout"
	"github.com/maccavelli/go-tui-lib/when"
	"github.com/maccavelli/go-tui-lib/workspace"
)

// FromRegistry is a provider of reg's commands: those available on the
// palette's surface in the when context the palette opened in
// (docs/decisions/0008-MADR-command-palette.md §5, A1, A3). A command is
// matched by its title, "Category: Title", its slash name and its aliases,
// and keeps its best match. Its hit carries the command, its danger and its
// parameters, and runs through reg.Dispatch with command.OriginPalette, so
// the registry's gate, PromptMsg and ResultMsg follow as from any surface.
func FromRegistry(reg *command.Registry) Provider { return registryProvider{reg: reg} }

type registryProvider struct{ reg *command.Registry }

// Name is "Commands".
func (registryProvider) Name() string { return "Commands" }

// Search ranks the available commands. The registry is safe from any
// goroutine.
func (r registryProvider) Search(ctx context.Context, in Input, yield func(Hit) bool) error {
	for c := range r.reg.Available(in.WhenContext, command.SurfacePalette) {
		if err := ctx.Err(); err != nil {
			return err
		}
		s, ok := best(in.Matcher, commandKeys(c))
		if !ok {
			continue
		}
		// Register compiled the schema, so Params cannot fail for a
		// registered command; one that did is left out, not run with
		// arguments the palette could not read.
		params, err := command.Params(c)
		if err != nil {
			continue
		}
		if !yield(r.hit(c, s, params, in.WhenContext)) {
			return nil
		}
	}
	return nil
}

// commandKeys is what a command is matched by.
func commandKeys(c command.Command) []string {
	keys := []string{c.Title}
	if c.Category != "" {
		keys = append(keys, c.Category+": "+c.Title)
	}
	if c.Slash != "" {
		keys = append(keys, c.Slash)
	}
	return append(keys, c.Aliases...)
}

// best is the best score m gives any of keys, and whether any matched.
func best(m *fuzzy.Matcher, keys []string) (fuzzy.Score, bool) {
	var top fuzzy.Score
	found := false
	for _, k := range keys {
		if k == "" {
			continue
		}
		if s, ok := m.Score(k); ok && (!found || better(s, top)) {
			top, found = s, true
		}
	}
	return top, found
}

// hit is command c as a hit with score s and its parameters, run in wc.
func (r registryProvider) hit(c command.Command, s fuzzy.Score, params []command.Param, wc when.Context) Hit {
	text := c.Title
	if c.Category != "" {
		text = c.Category + ": " + c.Title
	}
	return Hit{
		ID: "command:" + string(c.ID), Text: text, Score: s, Help: c.Description,
		Command: c.ID, Danger: c.Danger, Params: params,
		Run: func(args jsontext.Value) tea.Cmd {
			return r.reg.Dispatch(context.Background(), command.Request{
				ID: c.ID, Args: args, Origin: command.OriginPalette, WhenContext: wc,
			})
		},
	}
}

// Item is one entry of a Static provider.
type Item struct {
	// ID identifies the item among the provider's.
	ID string
	// Text is the line shown and matched.
	Text string
	// Help describes the item while it is selected.
	Help string
	// Hint is a key hint.
	Hint string
	// Run is what accepting the item does, as Hit.Run.
	Run func(args jsontext.Value) tea.Cmd
}

// Static is a provider of a small fixed set of items, such as themes,
// layout presets, models or modes. It lists them all, in order, for an
// empty query.
func Static(name string, items []Item) Provider {
	return staticProvider{name: name, items: slices.Clone(items)}
}

type staticProvider struct {
	name  string
	items []Item
}

// Name is the name Static was given.
func (s staticProvider) Name() string { return s.name }

// Search ranks the items by their text.
func (s staticProvider) Search(_ context.Context, in Input, yield func(Hit) bool) error {
	for _, it := range s.items {
		if sc, ok := in.Matcher.Score(it.Text); ok && !yield(s.hit(it, sc)) {
			return nil
		}
	}
	return nil
}

// Discover lists every item, in order.
func (s staticProvider) Discover(_ context.Context, yield func(Hit) bool) error {
	for _, it := range s.items {
		if !yield(s.hit(it, fuzzy.Score{})) {
			return nil
		}
	}
	return nil
}

func (s staticProvider) hit(it Item, sc fuzzy.Score) Hit {
	return Hit{ID: s.name + ":" + it.ID, Text: it.Text, Help: it.Help, Hint: it.Hint, Score: sc, Run: it.Run}
}

// Panes is a provider of w's panes: choosing one focuses it, and shows it
// first if the user hid it. It lists the panes as they were when the
// palette opened: those focus moves through, in its order, then the hidden
// ones, each by title, or by ID for a pane with no title. It reads w only
// in Open, on the event loop, since a workspace is not safe for concurrent
// use (docs/decisions/0008-MADR-command-palette.md A8).
func Panes(w *workspace.Workspace) Provider { return &panesProvider{w: w} }

type panesProvider struct {
	w    *workspace.Workspace
	seen atomic.Pointer[[]paneEntry] // the record of the last opening
}

// paneEntry is one pane as Open saw it.
type paneEntry struct {
	id     layout.PaneID
	title  string
	hidden bool // hidden by the user, so Toggle shows it
}

// Name is "Panes".
func (*panesProvider) Name() string { return "Panes" }

// Open records the panes, on the loop: the focus ring's, then the hidden
// ones wc names, which the ring leaves out.
func (p *panesProvider) Open(wc when.Context) {
	st := p.w.State()
	var out []paneEntry
	add := func(id layout.PaneID, pane workspace.Pane) {
		if slices.ContainsFunc(out, func(e paneEntry) bool { return e.id == id }) {
			return
		}
		title := string(id)
		if t, ok := pane.(workspace.Titled); ok && t.Title() != "" {
			title = t.Title()
		}
		out = append(out, paneEntry{id: id, title: title, hidden: st.IsHidden(id)})
	}
	for id, pane := range p.w.Panes() {
		add(id, pane)
	}
	hidden, _ := workspace.HiddenPanesKey().Get(wc)
	for _, h := range hidden {
		if pane, ok := p.w.Pane(layout.PaneID(h)); ok {
			add(layout.PaneID(h), pane)
		}
	}
	p.seen.Store(&out)
}

// Search ranks the recorded panes by title.
func (p *panesProvider) Search(_ context.Context, in Input, yield func(Hit) bool) error {
	for _, e := range p.entries() {
		if sc, ok := in.Matcher.Score(e.title); ok && !yield(p.hit(e, sc)) {
			return nil
		}
	}
	return nil
}

// Discover lists the recorded panes, in order.
func (p *panesProvider) Discover(_ context.Context, yield func(Hit) bool) error {
	for _, e := range p.entries() {
		if !yield(p.hit(e, fuzzy.Score{})) {
			return nil
		}
	}
	return nil
}

// entries is the last opening's record.
func (p *panesProvider) entries() []paneEntry {
	if s := p.seen.Load(); s != nil {
		return *s
	}
	return nil
}

func (p *panesProvider) hit(e paneEntry, sc fuzzy.Score) Hit {
	help := "Focus this pane"
	if e.hidden {
		help = "Show and focus this pane"
	}
	return Hit{
		ID: "pane:" + string(e.id), Text: e.title, Help: help, Score: sc,
		Run: func(jsontext.Value) tea.Cmd {
			var cmds []tea.Cmd
			if p.w.State().IsHidden(e.id) {
				cmds = append(cmds, p.w.Toggle(e.id))
			}
			return tea.Batch(append(cmds, p.w.Focus(e.id))...)
		},
	}
}
