package card

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/maccavelli/go-tui-lib/v2/safetext"
)

// keep is rules that keep SGR and links, with the line floor's flattening.
func keep() safetext.Rules { return safetext.Rules{Flatten: true, KeepSGR: true} }

// cleanFloor: rules weaker than safetext.Line, that keep tabs, line breaks
// and bidirectional controls, are held to Line (S8).
func cleanFloor(t *testing.T) {
	c := decision()
	c.List[0].Label = "a\tb\nc\u202ed"
	weak := safetext.Rules{Bidi: true, Tabs: true, Newlines: true}
	out := text(mk(t, c, WithRules(weak)), 100)
	if !strings.Contains(out, " 1  a b cd ") {
		t.Errorf("S8: the floor did not hold under weaker rules: %q", out)
	}
	if strings.ContainsAny(out, "\t\u202e") {
		t.Errorf("S8: a tab or a bidirectional control reached the card: %q", out)
	}
}

// cleanDiffVisible: a diff's bidirectional and zero-width characters are
// shown, not dropped, and its tabs are still expanded (S3).
func cleanDiffVisible(t *testing.T) {
	c := Content{List: decision().List, Diff: true, Details: []string{"p\u202eq", "r\u200bs", "a\tb"}}
	k := mk(t, c, WithoutFrame())
	k.st.details = true
	out := text(k, 100)
	for _, want := range []string{`p\u202eq`, `r\u200bs`, "a" + strings.Repeat(" ", 7) + "b"} {
		if !strings.Contains(out, want) {
			t.Errorf("S3: no %q in a diff's details: %s", want, out)
		}
	}
	if strings.ContainsAny(out, "\u202e\u200b\t") {
		t.Errorf("S3: a raw control reached the card: %q", out)
	}
}

// cleanSgrReset: a row that carries kept SGR ends with a reset, so an
// unterminated colour does not run past the row (S4).
func cleanSgrReset(t *testing.T) {
	c := decision()
	c.List[0].Label = "\x1b[31mred"
	rows, _, _ := mk(t, c, WithRules(keep())).View(60)
	found := false
	for _, r := range rows {
		if !strings.Contains(r, "red") {
			continue
		}
		found = true
		i, b := strings.Index(r, "red\x1b[0m"), strings.LastIndex(r, "│")
		if i < 0 || b < i {
			t.Errorf("S4: the row %q does not reset before its border", r)
		}
	}
	if !found {
		t.Fatalf("S4: no row holds the label: %q", rows)
	}
	// A link left open is ended too.
	c.List[0].Label = "\x1b]8;;https://e.com\x1b\\link"
	rows, _, _ = mk(t, c, WithRules(keep())).View(60)
	for _, r := range rows {
		if strings.Contains(r, "link") && (!strings.Contains(r, "link\x1b]8;;\x1b\\") || strings.LastIndex(r, "│") < strings.Index(r, "link\x1b]8;;")) {
			t.Errorf("S4: the row %q leaves its link open", r)
		}
	}
}

// cleanLinkSchemes: rules that keep links and name no schemes keep http,
// https and mailto only; a program that names schemes has its own (S5).
func cleanLinkSchemes(t *testing.T) {
	file := "\x1b]8;;file:///etc/passwd\x1b\\x\x1b]8;;\x1b\\"
	web := "\x1b]8;;https://e.com\x1b\\y\x1b]8;;\x1b\\"
	c := decision()
	ftp := "\x1b]8;;ftp://h.example/x\x1b\\z\x1b]8;;\x1b\\"
	c.List[0].Label = "L " + file + web + ftp
	out := text(mk(t, c, WithRules(keep())), 100)
	if strings.Contains(out, "file:") || strings.Contains(out, "ftp:") || !strings.Contains(out, "https://e.com") {
		t.Errorf("S5: under the default schemes: %q", out)
	}
	own := keep()
	own.LinkSchemes = []string{"ftp"}
	out = text(mk(t, c, WithRules(own)), 100)
	if !strings.Contains(out, "ftp://h.example/x") || strings.Contains(out, "https://e.com") {
		t.Errorf("S5: under the program's own schemes: %q", out)
	}
}

// cleanApprovalSpaces: wrapping text being approved drops no space, at a
// wrap point or at the end of a line (S9).
func cleanApprovalSpaces(t *testing.T) {
	for _, line := range []string{"rm -rf a       b", "x  ", "  lead and   gaps  "} {
		c := Content{Body: []string{line}, List: decision().List}
		rows, _, _ := mk(t, c, WithoutFrame()).View(10)
		var got strings.Builder
		for _, r := range rows {
			if strings.HasPrefix(r, "▸") || strings.HasPrefix(r, " 1") {
				break
			}
			got.WriteString(strings.ReplaceAll(r, "␣", " ")) // the break space's glyph (S10)
		}
		if got.String() != line {
			t.Errorf("S9: %q drawn as %q", line, got.String())
		}
	}
}

// seqs matches the whole escape sequences a card keeps: SGR and OSC 8.
var seqs = regexp.MustCompile("\x1b\\[[0-9;]*m|\x1b\\]8;[^\a\x1b]*(?:\a|\x1b\\\\)")

// layoutSgrWrap: kept escape sequences are never split across rows (S6).
func layoutSgrWrap(t *testing.T) {
	label := "\x1b[31m" + strings.Repeat("A", 60) + "\x1b[0m \x1b]8;;https://e.com/a b\a" + strings.Repeat("link ", 6) + "\x1b]8;;\a"
	c := decision()
	c.List[0].Label = label
	for _, w := range []int{24, 31, 40} {
		out := text(mk(t, c, WithRules(keep())), w)
		if !strings.Contains(out, "\x1b]8;;https://e.com/a b\a") {
			t.Fatalf("S6: the probe's link was not kept, so it proves nothing: %q", out)
		}
		for _, r := range strings.Split(out, "\n") {
			rest := seqs.ReplaceAllString(r, "")
			if strings.Contains(rest, "\x1b") || strings.Contains(rest, "[3") || strings.Contains(rest, "0m") || strings.Contains(rest, "8;;") {
				t.Errorf("S6: width %d: a sequence is split in the row %q", w, r)
			}
		}
	}
}

// layoutDetailsCount: the count line counts the details' own lines left
// out, whatever the width (S2).
func layoutDetailsCount(t *testing.T) {
	count := regexp.MustCompile(`(\d+) more lines`)
	short := Content{List: decision().List}
	for i := range 40 {
		short.Details = append(short.Details, fmt.Sprintf("d%d", i+1))
	}
	long := Content{List: decision().List}
	for i := range 6 {
		long.Details = append(long.Details, fmt.Sprintf("L%d %s", i+1, strings.Repeat("x", 50)))
	}
	for _, w := range []int{40, 100} {
		k := mk(t, short, WithDetailRows(5))
		k.st.details = true
		if m := count.FindStringSubmatch(text(k, w)); m == nil || m[1] != "36" {
			t.Errorf("S2: width %d: the count of 40 short lines is %v, want 36", w, m)
		}
		k = mk(t, long, WithDetailRows(5))
		k.st.details = true
		out := text(k, w)
		m := count.FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("S2: width %d: no count in %s", w, out)
		}
		shown := 0
		for i := range 6 {
			if strings.Contains(out, fmt.Sprintf("L%d ", i+1)) {
				shown++
			}
		}
		if n, _ := strconv.Atoi(m[1]); n != 6-shown {
			t.Errorf("S2: width %d: the count is %d, but %d of 6 lines are left out:\n%s", w, n, 6-shown, out)
		}
	}
}
