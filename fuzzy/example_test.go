package fuzzy_test

import (
	"fmt"
	"slices"

	"github.com/maccavelli/go-tui-lib/fuzzy"
)

// ExampleMatcher_Rank ranks file names against a query, best first: the
// grade decides, then the value within it. A name that does not match is
// left out.
func ExampleMatcher_Rank() {
	files := []string{"README.md", "cmd/root.go", "go.mod", "internal/render.go", "logo.svg"}
	m := fuzzy.NewMatcher("go")
	for _, r := range m.Rank(slices.Values(files), func(s string) string { return s }, 0) {
		fmt.Printf("%-20s %s\n", r.Item, r.Score.Grade)
	}
	// Output:
	// go.mod               exact
	// cmd/root.go          boundary
	// internal/render.go   boundary
	// logo.svg             subsequence
}
