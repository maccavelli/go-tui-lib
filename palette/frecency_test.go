package palette

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/go-tui-lib/command"
	"github.com/maccavelli/go-tui-lib/fuzzy"
	"github.com/maccavelli/go-tui-lib/when"
)

// TestPickerRecords: accepting a hit records its ID WithRecents; a hit not
// accepted, and a disabled one, are not recorded.
func TestPickerRecords(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs ran
		f := NewFrecency()
		off := runs.hit("off")
		off.Disabled = "not now"
		r := newRig(t, allRules(), nil, []Option{WithRecents(f)})
		r.p.Register(static{"list", []Hit{off, runs.hit("chosen"), runs.hit("passed")}}, Availability{})
		r.open()
		r.keys(keyEnter) // the disabled hit: refused
		r.keys(keyDown, keyEnter)
		if f.Score("chosen") != 1 || f.Score("passed") != 0 || f.Score("off") != 0 {
			t.Errorf("recorded chosen %v, passed %v, off %v; want 1, 0, 0", f.Score("chosen"), f.Score("passed"), f.Score("off"))
		}
	})
}

// TestFrecencyDecay: a use counts 1, and half that a half-life later, on
// synctest's clock.
func TestFrecencyDecay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := NewFrecency(WithHalfLife(time.Hour))
		f.Record("a")
		if s := f.Score("a"); s != 1 {
			t.Errorf("a new use scores %v; want 1", s)
		}
		time.Sleep(time.Hour)
		if s := f.Score("a"); math.Abs(s-0.5) > 1e-9 {
			t.Errorf("a half-life later it scores %v; want 0.5", s)
		}
		f.Record("a")
		if s := f.Score("a"); math.Abs(s-1.5) > 1e-9 {
			t.Errorf("used again it scores %v; want 1.5", s)
		}
		if s := f.Score("never"); s != 0 {
			t.Errorf("an ID never used scores %v", s)
		}
	})
}

// TestFrecencyEvicts: past WithMaxEntries, the lowest score goes.
func TestFrecencyEvicts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := NewFrecency(WithMaxEntries(2))
		for _, id := range []string{"oldest", "middle", "newest"} {
			f.Record(id)
			time.Sleep(time.Hour)
		}
		if f.Score("oldest") != 0 || f.Score("middle") == 0 || f.Score("newest") == 0 {
			t.Errorf("kept oldest %v, middle %v, newest %v; want the oldest gone",
				f.Score("oldest"), f.Score("middle"), f.Score("newest"))
		}
	})
}

// TestFrecencyZeroValue: a zero Frecency records, decays, evicts, writes
// and reads as NewFrecency() does (docs/decisions/0019-MADR-go-library-api-practices.md D3).
func TestFrecencyZeroValue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var zero Frecency
		made := NewFrecency()
		for i := range DefaultMaxEntries + 1 {
			id := fmt.Sprintf("id%03d", i)
			zero.Record(id)
			made.Record(id)
			time.Sleep(time.Minute)
		}
		time.Sleep(DefaultHalfLife)
		if z, m := zero.Score("id500"), made.Score("id500"); z != m || m == 0 {
			t.Errorf("a half-life later, zero scores %v and NewFrecency %v; want the same, not 0", z, m)
		}
		var zb, mb bytes.Buffer
		if _, err := zero.WriteTo(&zb); err != nil {
			t.Fatal(err)
		}
		if _, err := made.WriteTo(&mb); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(zb.Bytes(), mb.Bytes()) {
			t.Errorf("zero wrote a different file from NewFrecency's:\n%.200s\n%.200s", zb.String(), mb.String())
		}
		var back Frecency
		if _, err := back.ReadFrom(bytes.NewReader(zb.Bytes())); err != nil {
			t.Fatal(err)
		}
		if b, m := back.Score("id500"), made.Score("id500"); b != m {
			t.Errorf("a zero Frecency read back %v; want %v", b, m)
		}
	})
}

// TestFrecencyJSON: a round trip is exact; an unknown member, an unknown
// version, input over 1 MiB, an ID over 1024 bytes, a duplicate ID and a
// negative score are refused, and leave the scores as they were.
func TestFrecencyJSON(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := NewFrecency()
		for _, id := range []string{"b", "a", "a", "command:file.open"} {
			f.Record(id)
			time.Sleep(time.Minute)
		}
		var b1, b2 bytes.Buffer
		if _, err := f.WriteTo(&b1); err != nil {
			t.Fatal(err)
		}
		g := NewFrecency()
		if _, err := g.ReadFrom(bytes.NewReader(b1.Bytes())); err != nil {
			t.Fatal(err)
		}
		if _, err := g.WriteTo(&b2); err != nil || !bytes.Equal(b1.Bytes(), b2.Bytes()) {
			t.Fatalf("the round trip changed:\n%s\n%s", b1.String(), b2.String())
		}
		at := `"at":"2026-10-18T00:00:00Z"`
		big := `{"version":1,"entries":[]}` + strings.Repeat(" ", MaxRecentsBytes)
		for name, in := range map[string]string{
			"unknown member": `{"version":1,"entries":[],"x":1}`,
			"over 1 MiB":     big,
			"long ID":        `{"version":1,"entries":[{"id":"` + strings.Repeat("x", MaxRecentsID+1) + `","score":1,` + at + `}]}`,
			"duplicate":      `{"version":1,"entries":[{"id":"a","score":1,` + at + `},{"id":"a","score":1,` + at + `}]}`,
			"negative":       `{"version":1,"entries":[{"id":"a","score":-1,` + at + `}]}`,
			"empty ID":       `{"version":1,"entries":[{"id":"","score":1,` + at + `}]}`,
		} {
			if _, err := g.ReadFrom(strings.NewReader(in)); err == nil {
				t.Errorf("%s: read with no error", name)
			}
		}
		_, err := g.ReadFrom(strings.NewReader(`{"version":2,"entries":[]}`))
		if !errors.Is(err, ErrRecentsVersion) {
			t.Errorf("version 2: %v; want ErrRecentsVersion", err)
		}
		var b3 bytes.Buffer
		if _, err := g.WriteTo(&b3); err != nil || !bytes.Equal(b1.Bytes(), b3.Bytes()) {
			t.Errorf("a refused read changed the scores:\n%s", b3.String())
		}
	})
}

// FuzzFrecencyRead: reading never panics, and what a successful read
// holds writes out and reads back the same.
func FuzzFrecencyRead(f *testing.F) {
	f.Add([]byte(`{"version":1,"entries":[{"id":"a","score":1.5,"at":"2026-10-18T00:00:00Z"}]}`))
	f.Add([]byte(`{"version":1,"entries":[]}`))
	f.Add([]byte(`{"version":2}`))
	f.Add([]byte(`{"version":1,"entries":[{"id":"a","score":1e308,"at":"0001-01-01T00:00:00Z"}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		r := NewFrecency()
		if _, err := r.ReadFrom(bytes.NewReader(data)); err != nil {
			return
		}
		var b1, b2 bytes.Buffer
		if _, err := r.WriteTo(&b1); err != nil {
			t.Fatalf("a read's scores do not write: %v", err)
		}
		again := NewFrecency()
		if _, err := again.ReadFrom(bytes.NewReader(b1.Bytes())); err != nil {
			t.Fatalf("what was written does not read: %v\n%s", err, b1.String())
		}
		if _, err := again.WriteTo(&b2); err != nil || !bytes.Equal(b1.Bytes(), b2.Bytes()) {
			t.Fatalf("a second round trip changed:\n%s\n%s", b1.String(), b2.String())
		}
	})
}

// TestRecentsBoost: a recent hit wins a near-tie within its grade, and
// neither a clearly better match nor a better grade.
func TestRecentsBoost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := NewFrecency()
		for range 5 {
			f.Record("near")
			f.Record("sub")
		}
		inner := &fake{name: "inner", search: func(_ context.Context, _ Input, yield func(Hit) bool) error {
			for _, h := range []Hit{
				{ID: "prefix", Text: "p", Score: fuzzy.Score{Grade: fuzzy.Prefix}},
				{ID: "clear", Text: "c", Score: fuzzy.Score{Grade: fuzzy.Boundary, Value: 20}},
				{ID: "best", Text: "b", Score: fuzzy.Score{Grade: fuzzy.Boundary, Value: 12}},
				{ID: "near", Text: "n", Score: fuzzy.Score{Grade: fuzzy.Boundary, Value: 10}},
				{ID: "sub", Text: "s", Score: fuzzy.Score{Grade: fuzzy.Subsequence, Value: 100}},
			} {
				if !yield(h) {
					return nil
				}
			}
			return nil
		}}
		hs := hitsFor(t, Recents(f, inner), nil, "x")
		var ids []string
		for _, h := range hs {
			ids = append(ids, h.ID)
		}
		if want := []string{"prefix", "clear", "near", "best", "sub"}; !slices.Equal(ids, want) {
			t.Errorf("the order is %q; want %q", ids, want)
		}
	})
}

// TestRecentsEmpty: an empty query lists the hits with a score, the
// highest first: through a Discoverer, and through a provider that is not
// one, in the when context Open recorded.
func TestRecentsEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := NewFrecency()
		for _, id := range []string{"list:y", "list:y", "list:y", "list:z", "command:file.open"} {
			f.Record(id)
		}
		inner := static{"list", []Hit{{ID: "list:x", Text: "x"}, {ID: "list:y", Text: "y"}, {ID: "list:z", Text: "z"}}}
		if got := texts(hitsFor(t, Recents(f, inner), nil, "")); !slices.Equal(got, []string{"y", "z"}) {
			t.Errorf("through a Discoverer the empty query lists %q; want [y z]", got)
		}
		var asked []command.ID
		var audit []command.Record
		reg := registry(t, &asked, &audit)
		got := texts(hitsFor(t, Recents(f, FromRegistry(reg)), when.Map{"remote": when.BoolValue(false)}, ""))
		if !slices.Equal(got, []string{"File: Open file"}) {
			t.Errorf("through FromRegistry the empty query lists %q; want [File: Open file]", got)
		}
	})
}
