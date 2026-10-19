package termsvc

import (
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maccavelli/go-tui-lib/termcap"
)

// TestNotifierZeroValue: a zero Notifier skips, encodes and sends as
// NewNotifier() does, before it knows the terminal and its focus and after
// (docs/decisions/0019-MADR-go-library-api-practices.md D3).
func TestNotifierZeroValue(t *testing.T) {
	x := Notification{Title: "Done", Body: "3 files", ID: "build"}
	var zero Notifier
	made := NewNotifier()
	for _, msg := range []tea.Msg{
		nil,
		termcap.CapsMsg{Caps: caps(termcap.BrandKitty, termcap.NoMux, termcap.Supported)},
		tea.BlurMsg{},
		tea.FocusMsg{},
	} {
		if msg != nil {
			zero.Update(msg)
			made.Update(msg)
		}
		zs, zr := zero.Sequence(x)
		ms, mr := made.Sequence(x)
		if zs != ms || zr != mr {
			t.Errorf("after %T: zero's Sequence is %q, %v; NewNotifier's %q, %v", msg, zs, zr, ms, mr)
		}
		if z, m := sent(t, zero.Notify(x)), sent(t, made.Notify(x)); !reflect.DeepEqual(z, m) {
			t.Errorf("after %T: zero's Notify gives %+v; NewNotifier's %+v", msg, z, m)
		}
	}
}
