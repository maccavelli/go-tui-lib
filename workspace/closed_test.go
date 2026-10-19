package workspace

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// watcher is a fake that records which overlays were open when it was told
// it closed.
type watcher struct {
	*fake
	w      *Workspace
	atTell [][]string
}

func (c *watcher) Update(msg tea.Msg) (Pane, tea.Cmd) {
	if _, ok := msg.(OverlayClosedMsg); ok {
		c.atTell = append(c.atTell, slices.Clone(c.w.Overlays()))
	}
	c.fake.Update(msg)
	return c, nil
}

// TestOverlayClosedMsg: each way the workspace closes an overlay sends its
// pane one OverlayClosedMsg with its ID, after any PaneBlurMsg and once it
// is no longer open (docs/decisions/0008-MADR-command-palette.md A7).
func TestOverlayClosedMsg(t *testing.T) {
	for _, c := range []struct {
		name  string
		modal bool
		close func(r rig)
	}{
		{"esc", true, func(r rig) { r.w.Update(press("esc")) }},
		{"Pop", true, func(r rig) { r.w.Pop() }},
		{"Close", true, func(r rig) { r.w.Update(Close("dlg")) }},
		{"replaced", true, func(r rig) {
			r.w.Push(Overlay{ID: "dlg", Pane: &fake{id: "new"}, Width: 20, Height: 6, Modal: true})
		}},
		{"esc, not modal", false, func(r rig) { r.w.Update(press("esc")) }},
		{"Pop, not modal", false, func(r rig) { r.w.Pop() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, 120, 40)
			dlg := &watcher{fake: &fake{id: "dlg"}, w: r.w}
			r.w.Push(Overlay{ID: "dlg", Pane: dlg, Width: 20, Height: 6, Modal: c.modal})
			c.close(r)
			got := filter[OverlayClosedMsg](dlg.msgs)
			if len(got) != 1 || got[0].ID != "dlg" {
				t.Fatalf("the pane was told %+v; want one OverlayClosedMsg for dlg", got)
			}
			if slices.Contains(dlg.atTell[0], "dlg") {
				t.Errorf("when told, the open overlays were %q; want dlg gone", dlg.atTell[0])
			}
			blur := slices.IndexFunc(dlg.msgs, func(m tea.Msg) bool { _, ok := m.(PaneBlurMsg); return ok })
			told := slices.IndexFunc(dlg.msgs, func(m tea.Msg) bool { _, ok := m.(OverlayClosedMsg); return ok })
			if c.modal && (blur < 0 || blur > told) {
				t.Errorf("PaneBlurMsg at %d, OverlayClosedMsg at %d; want the blur first", blur, told)
			}
		})
	}
}

// TestCoveredOverlayNotClosed: a modal overlay covered by another, and
// uncovered again, is sent PaneBlurMsg and PaneFocusMsg, and never
// OverlayClosedMsg.
func TestCoveredOverlayNotClosed(t *testing.T) {
	r := newRig(t, 120, 40)
	dlg := &watcher{fake: &fake{id: "dlg"}, w: r.w}
	r.w.Push(Overlay{ID: "dlg", Pane: dlg, Width: 20, Height: 6, Modal: true})
	r.w.Push(Overlay{ID: "top", Pane: &fake{id: "top"}, Width: 20, Height: 6, Modal: true})
	r.w.Pop()
	if got := filter[OverlayClosedMsg](dlg.msgs); len(got) != 0 {
		t.Errorf("a covered overlay was told %+v", got)
	}
	if len(filter[PaneBlurMsg](dlg.msgs)) != 1 || len(filter[PaneFocusMsg](dlg.msgs)) != 2 {
		t.Errorf("the covered overlay's focus messages: %d blurs, %d focuses; want 1 and 2",
			len(filter[PaneBlurMsg](dlg.msgs)), len(filter[PaneFocusMsg](dlg.msgs)))
	}
}
