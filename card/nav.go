package card

// firstOfLastRow is the first present cell of the grid's last row, or the
// first offer when the card has no grid cell.
func (m model) firstOfLastRow() int {
	last, at := -1, 0
	for i, it := range m.items {
		if it.zone == zoneGrid && it.row > last {
			last, at = it.row, i
		}
	}
	return at
}

// setHL highlights offer i. A grid cell is remembered, so that up from the
// card's extra choices returns to it.
func (k *Card) setHL(i int) {
	k.st.hl = i
	if k.m.items[i].zone == zoneGrid {
		k.lastCell = i
	} else if k.lastCell >= len(k.m.items) || k.m.items[k.lastCell].zone != zoneGrid {
		k.lastCell = k.m.firstOfLastRow()
	}
}

// stackedNow reports whether the grid is drawn stacked at the card's width.
func (k *Card) stackedNow() bool {
	return k.stackedAt(k.innerWidth(k.cells), k.measure())
}

// move moves the highlight one step, by dx columns and dy rows, never past
// either end: it does not wrap. In a list, left and right do nothing.
func (k *Card) move(dx, dy int) {
	n, hl := len(k.m.items), k.st.hl
	var to int
	switch {
	case !k.m.grid:
		to = min(max(hl+dy, 0), n-1)
	case k.m.items[hl].zone == zoneExtra:
		to = k.moveInExtras(hl, dy)
	default:
		to = k.moveInGrid(hl, dx, dy)
	}
	if to != hl {
		k.setHL(to)
	}
}

// moveInExtras moves among the extra choices that follow a grid; up from the
// first one returns to the cell last highlighted, else the first present
// cell of the last row, and in a stacked grid it is the cell above it.
func (k *Card) moveInExtras(hl, dy int) int {
	n := len(k.m.items)
	switch {
	case dy > 0 && hl+1 < n:
		return hl + 1
	case dy < 0 && k.m.items[hl-1].zone == zoneExtra:
		return hl - 1
	case dy < 0 && k.stackedNow():
		return hl - 1
	case dy < 0:
		return k.lastCell
	}
	return hl
}

// moveInGrid moves from a grid cell. Left and right go to the next present
// cell of its row. Up and down go to the same column of the next row that has
// a cell, else the nearest cell of it, left first; down from the last row
// reaches the first extra choice. A stacked grid is a list: up and down go
// to the offer above and below.
func (k *Card) moveInGrid(hl, dx, dy int) int {
	items := k.m.items
	it := items[hl]
	if dx != 0 {
		if j := hl + dx; j >= 0 && j < len(items) && items[j].zone == zoneGrid && items[j].row == it.row {
			return j
		}
		return hl
	}
	if k.stackedNow() {
		return min(max(hl+dy, 0), len(items)-1)
	}
	for r := it.row + dy; r >= 0 && r < len(k.m.rowLabels); r += dy {
		if j := k.nearestInRow(r, it.col); j >= 0 {
			return j
		}
	}
	if dy > 0 {
		for j, o := range items {
			if o.zone == zoneExtra {
				return j
			}
		}
	}
	return hl
}

// nearestInRow is the offer of grid row r nearest column c: that column's,
// else the next one to the left, then the next to the right, and so on; -1
// when the row has none.
func (k *Card) nearestInRow(r, c int) int {
	at := func(col int) int {
		for i, it := range k.m.items {
			if it.zone == zoneGrid && it.row == r && it.col == col {
				return i
			}
		}
		return -1
	}
	for d := 0; d < k.m.cols; d++ {
		if i := at(c - d); i >= 0 && c-d >= 0 {
			return i
		}
		if i := at(c + d); i >= 0 && d > 0 {
			return i
		}
	}
	return -1
}
