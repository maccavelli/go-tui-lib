package card

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/maccavelli/go-tui-lib/v2/internal/lineinput"
	"github.com/maccavelli/go-tui-lib/v2/internal/sanitize"
	"github.com/maccavelli/go-tui-lib/v2/internal/textwrap"
	"github.com/maccavelli/go-tui-lib/v2/msgcat"
)

// gap is the cells between a grid's columns, and after its row labels.
const gap = 2

// width is s's width in cells under the card's method.
func (k *Card) width(s string) int { return k.cfg.method.StringWidth(s) }

// cut is s cut to at most iw cells, ending in Ellipsis when it was cut. A
// width of 0 or less cuts nothing.
func (k *Card) cut(s string, iw int) string {
	if iw <= 0 {
		return s
	}
	return sanitize.Truncate(s, iw, k.cfg.method, k.g.Ellipsis)
}

// wrap is the words laid out at iw cells, the first row after lead, each
// next row after hang cells of space.
func (k *Card) wrap(iw int, lead string, ws []textwrap.Word, hang int) []string {
	if len(ws) == 0 && strings.TrimSpace(lead) == "" {
		return nil
	}
	return textwrap.Flow(k.cfg.method, iw, lead, ws, hang)
}

// exactWords is s as words that keep the spaces between them, for text
// being approved, whose spacing is part of what it says: its leading
// spaces, and each word with the run of spaces before it.
func exactWords(s string) (lead string, ws []textwrap.Word) {
	var cur strings.Builder
	sep, start := 0, true
	flush := func() {
		if cur.Len() > 0 {
			ws = append(ws, textwrap.Word{S: cur.String(), Sep: sep})
			cur.Reset()
			sep = 0
		}
	}
	for rest := s; rest != ""; {
		if rest[0] == ansi.ESC {
			// An escape sequence is one unit of no width, with its spaces.
			_, _, n, _ := ansi.DecodeSequence(rest, 0, nil)
			n = max(n, 1)
			cur.WriteString(rest[:n])
			rest = rest[n:]
			continue
		}
		c, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		rest = rest[len(c):]
		if c == " " {
			flush()
			if start {
				lead += " "
			} else {
				sep++
			}
			continue
		}
		start = false
		cur.WriteString(c)
	}
	flush()
	return lead, ws
}

var (
	sgrSeq  = regexp.MustCompile("\x1b\\[([0-9:;]*)m")
	linkSeq = regexp.MustCompile("\x1b\\]8;[^;\a\x1b]*;([^\a\x1b]*)(?:\a|\x1b\\\\)")
)

// closeRow is r, a row that carries SGR or a link the rules kept, ended
// with a reset and a link's end when its last sequence leaves one open, so
// that no style runs past the row, into the border or the next row.
func closeRow(r string) string {
	if !strings.Contains(r, "\x1b") {
		return r
	}
	if m := sgrSeq.FindAllStringSubmatch(r, -1); len(m) > 0 && m[len(m)-1][1] != "" && m[len(m)-1][1] != "0" {
		r += "\x1b[0m"
	}
	if m := linkSeq.FindAllStringSubmatch(r, -1); len(m) > 0 && m[len(m)-1][1] != "" {
		r += "\x1b]8;;\x1b\\"
	}
	return r
}

// words is s, already cleaned, as words one space apart. Unlike
// textwrap.Words it does not clean s again, so an SGR the rules keep stays.
func words(s string) []textwrap.Word {
	_, ws := exactWords(s)
	for i := range ws {
		ws[i].Sep = 1
	}
	return ws
}

// exactRows is the line s, text being approved, broken into rows of at most
// iw cells after indent, by grapheme cluster, so that no space is dropped
// at a wrap point or at the end of the line: what is shown is what runs.
// An empty line is one empty row.
func (k *Card) exactRows(iw int, indent, s string) []string {
	if s == "" {
		return []string{strings.TrimRight(indent, " ")}
	}
	if iw <= 0 {
		return []string{indent + s}
	}
	room := iw - k.width(indent)
	if room < 1 {
		indent, room = "", iw
	}
	var cl []string
	for rest := s; rest != ""; {
		c, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		cl = append(cl, c)
		rest = rest[len(c):]
	}
	var parts [][]string
	for range len(cl) + 1 {
		var forced []int
		parts, forced = k.breakRows(cl, room)
		if len(forced) == 0 {
			break
		}
		// Where no break is free of the real glyph, the glyph at the edge is
		// drawn escaped, and the rows are laid out again with the longer text.
		for _, i := range forced {
			cl[i] = k.escapeGlyph(cl[i])
		}
	}
	for i := 0; i+1 < len(parts); i++ {
		// A space that falls at a break is drawn as the glyph for it, at the
		// end of the row or at the start of the next, so it is seen.
		if last := len(parts[i]) - 1; parts[i][last] == " " {
			parts[i][last] = k.g.Space
		}
		if parts[i+1][0] == " " {
			parts[i+1][0] = k.g.Space
		}
	}
	var rows []string
	for _, p := range parts {
		rows = append(rows, indent+strings.Join(p, ""))
	}
	return rows
}

// breakRows is cl broken into rows of at most room cells, each break moved
// earlier where a real break-space glyph would be at its edge; and the
// places of the glyphs at the edge of a break that has no free place.
func (k *Card) breakRows(cl []string, room int) (parts [][]string, forced []int) {
	for start := 0; start < len(cl); {
		end, w := start, 0
		for end < len(cl) {
			cw := k.width(cl[end])
			if w+cw > room && end > start {
				break
			}
			w += cw
			end++
		}
		if end < len(cl) {
			end = k.edgeFree(cl, start, end)
			if cl[end-1] == k.g.Space {
				forced = append(forced, end-1)
			}
			if cl[end] == k.g.Space {
				forced = append(forced, end)
			}
		}
		parts = append(parts, slices.Clone(cl[start:end]))
		start = end
	}
	return parts, forced
}

// escapeGlyph is c, a real break-space glyph, in its escaped form: \x5f for
// the ASCII one, \u2423 for the open box.
func (k *Card) escapeGlyph(c string) string {
	r, _ := utf8.DecodeRuneInString(c)
	if r < 0x80 {
		return fmt.Sprintf(`\x%02x`, r)
	}
	return fmt.Sprintf(`\u%04x`, r)
}

// edgeFree is where the row of cl that starts at start and would end at end
// ends instead, so that no real break-space glyph is at either side of the
// break: the nearest place at or before end where neither neighbour is the
// glyph, or end itself where the row has none.
func (k *Card) edgeFree(cl []string, start, end int) int {
	for b := end; b > start; b-- {
		if cl[b-1] != k.g.Space && cl[b] != k.g.Space {
			return b
		}
	}
	return end
}

// render draws the card at width cells: its rows, and where the cursor is.
func (k *Card) render(width int) (rows []string, curRow, curCol int) {
	g, m := k.g, k.cfg.method
	paint := k.cfg.paint
	framed := k.cfg.frame && width >= MinFrameWidth
	iw := width
	if framed {
		iw = width - 4
	}
	var body []string
	cursor, ccol := -1, 0
	add := func(rs ...string) { body = append(body, rs...) }

	if t := k.titleRow(iw); t != "" {
		add(t)
	}
	subj, cutSubject := k.subjectBlock(iw)
	add(subj...)
	canDetails := len(k.m.details) > 0 || cutSubject
	if k.st.details && canDetails {
		lines := k.m.details
		if len(lines) == 0 {
			lines = k.fullText()
		}
		add(k.detailBlock(iw, lines)...)
	}

	// The choices.
	open := k.st.open
	hl := k.st.hl
	if k.m.grid {
		gr, at, col, _ := k.gridBlock(iw, hl)
		if at >= 0 {
			cursor, ccol = len(body)+at, col
		}
		add(gr...)
		if open >= 0 && k.m.items[open].zone == zoneGrid {
			row, col := k.fieldRow(iw, k.m.items[open])
			cursor, ccol = len(body), col
			add(row)
		}
	} else {
		for i, it := range k.m.items {
			if it.zone != zoneList {
				continue
			}
			if i == open {
				row, col := k.fieldRow(iw, it)
				cursor, ccol = len(body), col
				add(row)
				continue
			}
			rs := k.offerRows(iw, it, it.label, i == hl)
			if i == hl {
				cursor, ccol = len(body), 0
			}
			add(rs...)
		}
	}
	if k.m.note != "" {
		for _, r := range k.wrap(iw, "", words(k.m.note), 0) {
			add(paint.Muted.Apply(r))
		}
	}
	for i, it := range k.m.items {
		if it.zone != zoneExtra {
			continue
		}
		if i == open {
			row, col := k.fieldRow(iw, it)
			cursor, ccol = len(body), col
			add(row)
			continue
		}
		rs := k.offerRows(iw, it, it.label, i == hl)
		if i == hl {
			cursor, ccol = len(body), 0
		}
		add(rs...)
	}
	add(k.hintRow(iw, canDetails))

	if iw > 0 {
		for i, r := range body {
			if k.width(r) > iw {
				body[i] = sanitize.Truncate(r, iw, m, g.Ellipsis)
			}
		}
	}
	for i, r := range body {
		body[i] = closeRow(r)
	}

	var out []string
	if h := k.headerRow(width); h != "" {
		out = append(out, h)
	}
	curRow = max(cursor, 0) + len(out)
	if !framed {
		return append(out, body...), curRow, ccol
	}
	b := g.Rounded
	out = append(out, b.TopLeft+strings.Repeat(b.Top, width-2)+b.TopRight)
	for _, r := range body {
		out = append(out, b.Left+" "+r+strings.Repeat(" ", max(iw-k.width(r), 0))+" "+b.Right)
	}
	out = append(out, b.BottomLeft+strings.Repeat(b.Bottom, width-2)+b.BottomRight)
	return out, curRow + 1, ccol + 2
}

// headerRow is the host's header, cleaned and cut to the width, or "".
func (k *Card) headerRow(width int) string {
	if k.cfg.header == nil {
		return ""
	}
	return closeRow(k.cut(k.clean(k.cfg.header()), width))
}

// titleLeft is the title's left part: the kind, then the place, joined by
// Join.
func (k *Card) titleLeft() string {
	var parts []string
	if k.m.kind != "" {
		parts = append(parts, k.m.kind)
	}
	if k.m.count > 1 && k.m.index >= 1 && k.m.index <= k.m.count {
		parts = append(parts, k.msg(MsgPlace, k.m.index, k.m.count))
	}
	return strings.Join(parts, " "+k.g.Join+" ")
}

// titleRow is the title: the kind and place on the left, From on the right;
// "" when it has none of them. From is cut first, then the left.
func (k *Card) titleRow(iw int) string {
	left, from := k.titleLeft(), k.m.from
	switch {
	case left == "" && from == "":
		return ""
	case iw <= 0:
		return strings.TrimSpace(left + " " + k.cfg.paint.Muted.Apply(from))
	}
	left = k.cut(left, iw)
	lw := k.width(left)
	if from != "" {
		room := iw - lw
		if left != "" {
			room--
		}
		switch {
		case room <= 0:
			from = ""
		case k.width(from) > room:
			from = k.cut(from, room)
		}
	}
	if from == "" {
		return left
	}
	return left + strings.Repeat(" ", iw-lw-k.width(from)) + k.cfg.paint.Muted.Apply(from)
}

// subjectBlock is the subject and the body, wrapped, and whether they were
// cut to the rows they may take.
func (k *Card) subjectBlock(iw int) (rows []string, cut bool) {
	if k.m.subject != "" {
		rows = append(rows, k.wrap(iw, "", words(k.m.subject), 0)...)
	}
	for _, l := range k.m.body {
		rows = append(rows, k.exactRows(iw, "", l)...)
	}
	n := k.cfg.subjectRows
	if len(rows) <= n {
		return rows, false
	}
	rows = rows[:n]
	rows[n-1] = k.moreRow(rows[n-1], iw)
	return rows, true
}

// moreRow is last ending in Ellipsis and the catalogue's "? for more".
func (k *Card) moreRow(last string, iw int) string {
	ell := k.g.Ellipsis
	tail := ell + " " + k.msg(MsgMore)
	if iw <= 0 {
		return last + tail
	}
	room := iw - k.width(tail)
	if room < 1 {
		return strings.TrimRight(sanitize.Truncate(last, max(iw-k.width(ell), 0), k.cfg.method, ""), " ") + ell
	}
	return strings.TrimRight(sanitize.Truncate(last, room, k.cfg.method, ""), " ") + tail
}

// fullText is the subject and the body, whole: the details of a card that
// was given none and cut its subject.
func (k *Card) fullText() []string {
	var lines []string
	if k.m.subject != "" {
		lines = append(lines, k.m.subject)
	}
	return append(lines, k.m.body...)
}

// detailBlock is the details, broken under two spaces, cut to the rows they
// may take, the last of them the count of the details' own lines left out:
// whole lines are shown, so the count does not depend on the width. When
// the first line alone is too long, its first rows are shown and it is
// counted among those left out.
func (k *Card) detailBlock(iw int, lines []string) []string {
	per := make([][]string, len(lines))
	total := 0
	for i, l := range lines {
		per[i] = k.exactRows(iw, "  ", l)
		total += len(per[i])
	}
	n := k.cfg.detailRows
	var rows []string
	if total <= n {
		for _, p := range per {
			rows = append(rows, p...)
		}
		return rows
	}
	shown := 0
	for _, p := range per {
		if len(rows)+len(p) > n-1 {
			break
		}
		rows = append(rows, p...)
		shown++
	}
	if shown == 0 {
		rows = append(rows, per[0][:n-1]...)
	}
	return append(rows, k.cut(k.msg(MsgDetailsMore, k.g.Ellipsis, len(lines)-shown), iw))
}

// marker is Focus on the highlighted choice, else a space; digit is the
// number that picks the item, or a space when none does.
func (k *Card) marker(hl bool) string {
	if hl {
		return k.g.Focus
	}
	return " "
}

func digit(it item) string {
	if it.num >= 1 && it.num <= 9 {
		return strconv.Itoa(it.num)
	}
	return " "
}

// offerRows is an offer as list rows: its marker, its number, two spaces,
// then text wrapped under its own start, and for the recommended one the
// catalogue's mark.
func (k *Card) offerRows(iw int, it item, text string, hl bool) []string {
	lead := k.marker(hl) + digit(it) + "  "
	ws := words(text)
	rec := ""
	if it.recommended {
		rec = k.msg(MsgRecommended, k.g.Recommended)
		ws = append(ws, textwrap.Word{S: rec, Sep: 1})
	}
	rows := textwrap.Flow(k.cfg.method, iw, lead, ws, k.width(lead))
	hlStyle := k.cfg.paint.Highlight
	for i, r := range rows {
		if i == len(rows)-1 && rec != "" && strings.HasSuffix(r, rec) {
			before := strings.TrimSuffix(r, rec)
			if hl {
				before = hlStyle.Apply(before)
			}
			rows[i] = before + k.cfg.paint.Recommended.Apply(rec)
			continue
		}
		if hl {
			rows[i] = hlStyle.Apply(r)
		}
	}
	return rows
}

// fieldRow is the open field's row: its prompt, then the text, the end of
// the text kept when the row is too narrow; and the column the cursor is in.
func (k *Card) fieldRow(iw int, it item) (string, int) {
	prompt := it.prompt
	if prompt == "" {
		if it.field == FieldOptional {
			prompt = k.msg(MsgPromptOptional)
		} else {
			prompt = k.msg(MsgPromptRequired, it.label)
		}
	}
	line := k.lines[it.id]
	if line == nil {
		line = lineinput.New(k.cfg.textLimit, k.cfg.method)
	}
	if iw > 0 && k.width(prompt) >= iw {
		prompt = k.cut(prompt, iw)
		return prompt, k.width(prompt)
	}
	avail := 0
	if iw > 0 {
		avail = iw - k.width(prompt)
	}
	text, col := line.View(avail)
	return prompt + text, k.width(prompt) + col
}

// picks is the numbers that pick, as the hint says them: runs joined, "1 5",
// "1-4", "1 5 9", "1-9".
func (k *Card) picks() string {
	var nums []int
	for _, it := range k.m.items {
		if it.num >= 1 && it.num <= 9 {
			nums = append(nums, it.num)
		}
	}
	slices.Sort(nums)
	var parts []string
	for i := 0; i < len(nums); {
		j := i
		for j+1 < len(nums) && nums[j+1] == nums[j]+1 {
			j++
		}
		if j > i {
			parts = append(parts, strconv.Itoa(nums[i])+"-"+strconv.Itoa(nums[j]))
		} else {
			parts = append(parts, strconv.Itoa(nums[i]))
		}
		i = j + 1
	}
	return strings.Join(parts, " ")
}

// arrows are the cursor keys the hint names: up and down, and left and right
// in a grid; each glyph one cell run together, else joined by "/".
func (k *Card) arrows(grid bool) string {
	ks := k.g.Keys
	list := []string{ks.Up, ks.Down}
	if grid {
		list = append(list, ks.Left, ks.Right)
	}
	for _, s := range list {
		if k.width(s) != 1 {
			return strings.Join(list, "/")
		}
	}
	return strings.Join(list, "")
}

// hintRow is the keys that act now, each a key and a word, joined by Join,
// the last dropped until the row fits.
func (k *Card) hintRow(iw int, canDetails bool) string {
	var items []string
	var say = func(id msgcat.MessageID, args ...any) { items = append(items, k.msg(id, args...)) }
	if k.st.open >= 0 {
		say(MsgHintSubmit)
		say(MsgHintBack)
	} else {
		say(MsgHintMove, k.arrows(k.m.grid))
		if p := k.picks(); p != "" && k.cfg.digits {
			say(MsgHintPick, p)
		}
		say(MsgHintSelect)
		if k.m.count > 1 {
			say(MsgHintNext)
		}
		if canDetails {
			say(MsgHintDetails)
		}
		say(MsgHintSkip)
	}
	sep := " " + k.g.Join + " "
	row := strings.Join(items, sep)
	for iw > 0 && k.width(row) > iw && len(items) > 1 {
		items = items[:len(items)-1]
		row = strings.Join(items, sep)
	}
	return k.cfg.paint.Muted.Apply(k.cut(row, iw))
}
