package card

import (
	"reflect"

	"github.com/maccavelli/go-tui-lib/v2/glyph"
)

// fillGlyphs is g with each empty field filled from the matching tier: from
// glyph.ASCII() when every field g has is ASCII, else from glyph.Unicode().
// The zero Set is glyph.Unicode()
// (docs/decisions/0032-MADR-interactive-prompt-cards-for-line-mode-clis.md
// A1.5, A2.5).
func fillGlyphs(g glyph.Set) glyph.Set {
	if g == (glyph.Set{}) {
		return glyph.Unicode()
	}
	base := glyph.Unicode()
	if allASCII(reflect.ValueOf(g)) {
		base = glyph.ASCII()
	}
	fill(reflect.ValueOf(&g).Elem(), reflect.ValueOf(base))
	return g
}

// allASCII reports whether every non-empty string of v, a struct of strings
// and structs, is ASCII.
func allASCII(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			if !allASCII(v.Field(i)) {
				return false
			}
		}
	case reflect.String:
		for _, b := range []byte(v.String()) {
			if b >= 0x80 {
				return false
			}
		}
	}
	return true
}

// fill sets each empty string of dst to the same field of src.
func fill(dst, src reflect.Value) {
	switch dst.Kind() {
	case reflect.Struct:
		for i := range dst.NumField() {
			fill(dst.Field(i), src.Field(i))
		}
	case reflect.String:
		if dst.String() == "" {
			dst.SetString(src.String())
		}
	}
}
