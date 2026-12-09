package card

import "strings"

// rowCol is the words that say where a cell is: its row and its column,
// joined by Join.
func (k *Card) rowCol(it item) string {
	var parts []string
	if l := k.m.rowLabels[it.row]; l != "" {
		parts = append(parts, l)
	}
	if h := k.m.columns[it.col]; h != "" {
		parts = append(parts, h)
	}
	return strings.Join(parts, " "+k.g.Join+" ")
}

// geometry is where a grid's cells are and how wide they draw: the cells
// that are present, the rows and columns that are drawn, the width each
// column takes, and how many lines under the grid its marks need.
type geometry struct {
	byPos      map[[2]int]int // item index by row and column
	present    []int          // item indexes, row-major
	rows, cols []int          // the rows and columns with a present cell
	colW       map[int]int
	labelW     int // the widest row label
	labelPart  int // the row labels and the gap after them
	natural    int // the grid's width
	notes      int // lines under the grid its marks need
}

// marks is a cell's plain text: its marker's place, its number and its
// marks.
func (k *Card) marks(it item) string {
	s := " " + digit(it)
	if it.recommended {
		s += k.g.Recommended
	}
	if it.label != "" {
		s += k.g.Footnote
	}
	return s
}

// measure is the geometry of the grid.
func (k *Card) measure() geometry {
	geo := geometry{byPos: map[[2]int]int{}, colW: map[int]int{}}
	rowHas, colHas := make([]bool, len(k.m.rowLabels)), make([]bool, k.m.cols)
	for i, it := range k.m.items {
		if it.zone == zoneGrid {
			geo.byPos[[2]int{it.row, it.col}] = i
			rowHas[it.row], colHas[it.col] = true, true
		}
	}
	for r := range rowHas {
		for c := range colHas {
			i, ok := geo.byPos[[2]int{r, c}]
			if !ok {
				continue
			}
			geo.present = append(geo.present, i)
			if k.m.items[i].label != "" {
				geo.notes++
			}
			if k.m.items[i].recommended {
				geo.notes++
			}
		}
	}
	for r, has := range rowHas {
		if has {
			geo.rows = append(geo.rows, r)
			geo.labelW = max(geo.labelW, k.width(k.m.rowLabels[r]))
		}
	}
	for c, has := range colHas {
		if has {
			geo.cols = append(geo.cols, c)
			geo.colW[c] = k.width(k.m.columns[c])
		}
	}
	for _, i := range geo.present {
		it := k.m.items[i]
		geo.colW[it.col] = max(geo.colW[it.col], k.width(k.marks(it)))
	}
	if geo.labelW > 0 {
		geo.labelPart = geo.labelW + gap
	}
	geo.natural = geo.labelPart + gap*max(len(geo.cols)-1, 0)
	for _, c := range geo.cols {
		geo.natural += geo.colW[c]
	}
	return geo
}

// stackedAt reports whether a grid of this geometry is stacked at iw cells:
// two lines would explain marks, or it does not fit.
func (k *Card) stackedAt(iw int, geo geometry) bool {
	if geo.notes > 1 {
		return true
	}
	return iw > 0 && geo.natural > iw
}

// gridBlock is the grid card's choices: the column heads and the rows of
// cells with the line that explains a mark under them, or, when the grid
// does not fit, or two lines would explain marks, one row for each cell. It
// gives the row the highlight is on within the block, or -1, its column,
// and whether the grid was stacked.
func (k *Card) gridBlock(iw, hl int) (rows []string, at, col int, stacked bool) {
	geo := k.measure()
	if k.stackedAt(iw, geo) {
		rows, at = k.stackedRows(iw, hl, geo)
		return rows, at, 0, true
	}
	rows, at, col = k.gridRows(hl, geo)
	return append(rows, k.gridNotes(iw, geo)...), at, col, false
}

// stackedRows is one row for each present cell, as a list's.
func (k *Card) stackedRows(iw, hl int, geo geometry) (rows []string, at int) {
	at = -1
	for _, i := range geo.present {
		it := k.m.items[i]
		text := k.rowCol(it)
		if it.label != "" {
			text = strings.TrimSpace(text + " " + it.label)
		}
		if i == hl {
			at = len(rows)
		}
		rows = append(rows, k.offerRows(iw, it, text, i == hl)...)
	}
	return rows, at
}

// gridRows is the column heads and the rows of cells, and where the
// highlight is.
func (k *Card) gridRows(hl int, geo geometry) (rows []string, at, col int) {
	at = -1
	pad := func(plain string, w int) string { return strings.Repeat(" ", max(w-k.width(plain), 0)) }
	last := len(geo.cols) - 1
	var head strings.Builder
	head.WriteString(strings.Repeat(" ", geo.labelPart))
	anyHead := false
	for j, c := range geo.cols {
		h := k.m.columns[c]
		anyHead = anyHead || h != ""
		head.WriteString(h)
		if j < last {
			head.WriteString(pad(h, geo.colW[c]) + strings.Repeat(" ", gap))
		}
	}
	if anyHead {
		rows = append(rows, strings.TrimRight(head.String(), " "))
	}
	for _, r := range geo.rows {
		label := k.m.rowLabels[r]
		var b strings.Builder
		b.WriteString(label)
		if geo.labelPart > 0 {
			b.WriteString(pad(label, geo.labelW) + strings.Repeat(" ", gap))
		}
		x := geo.labelPart
		for j, c := range geo.cols {
			cell := strings.Repeat(" ", geo.colW[c])
			if i, ok := geo.byPos[[2]int{r, c}]; ok {
				cell = k.cell(k.m.items[i], i == hl) + pad(k.marks(k.m.items[i]), geo.colW[c])
				if i == hl {
					at, col = len(rows), x
				}
			}
			b.WriteString(cell)
			if j < last {
				b.WriteString(strings.Repeat(" ", gap))
			}
			x += geo.colW[c] + gap
		}
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	return rows, at, col
}

// gridNotes is the line under the grid that explains its one mark.
func (k *Card) gridNotes(iw int, geo geometry) []string {
	g := k.g
	var rows []string
	for _, i := range geo.present {
		it := k.m.items[i]
		var line string
		switch {
		case it.label != "":
			line = g.Footnote + " " + it.label
		case it.recommended:
			line = k.rowCol(it) + " " + k.msg(MsgRecommended, g.Recommended)
		default:
			continue
		}
		for _, r := range k.wrap(iw, "", words(line), k.width(g.Footnote)+1) {
			rows = append(rows, k.cfg.paint.Muted.Apply(r))
		}
	}
	return rows
}

// cell is a grid cell's text, its marker and number, with its marks: the
// recommended glyph and the footnote glyph.
func (k *Card) cell(it item, hl bool) string {
	paint := k.cfg.paint
	head := k.marker(hl) + digit(it)
	if hl {
		head = paint.Highlight.Apply(head)
	}
	if it.recommended {
		head += paint.Recommended.Apply(k.g.Recommended)
	}
	if it.label != "" {
		head += k.g.Footnote
	}
	return head
}
