package termsvc

import (
	"context"
	"testing"

	"github.com/maccavelli/go-tui-lib/v2/termcap"
)

// TestNotifierZeroValue: a zero Notifier sequences and prepares a
// notification as NewNotifier() does, before it knows the terminal and its
// focus and after
// (docs/decisions/0030-MADR-go-library-api-practices.md D3).
func TestNotifierZeroValue(t *testing.T) {
	x := Notification{Title: "Done", Body: "3 files", ID: "build"}
	kitty := caps(termcap.BrandKitty, termcap.NoMux, termcap.Supported)

	steps := []struct {
		name  string
		apply func(*Notifier)
	}{
		{"before the terminal is known", func(*Notifier) {}},
		{"with a terminal that supports OSC 99", func(n *Notifier) { n.SetCaps(kitty) }},
		{"blurred", func(n *Notifier) { n.SetFocus(false) }},
		{"focused", func(n *Notifier) { n.SetFocus(true) }},
	}

	ctx := context.Background()
	var zero Notifier
	made := NewNotifier()
	for _, step := range steps {
		step.apply(&zero)
		step.apply(made)

		zs, zr := zero.Sequence(x)
		ms, mr := made.Sequence(x)
		if zs != ms || zr != mr {
			t.Errorf("%s: zero's Sequence is %q, %v; NewNotifier's %q, %v",
				step.name, zs, zr, ms, mr)
		}

		zp, zd := zero.Prepare(ctx, x)
		mp, md := made.Prepare(ctx, x)
		if zp != mp {
			t.Errorf("%s: zero's Prepare sequence is %q; NewNotifier's %q",
				step.name, zp, mp)
		}
		if got, want := zd(), md(); got != want {
			t.Errorf("%s: zero's deliver gives %+v; NewNotifier's %+v",
				step.name, got, want)
		}
	}
}
