package card

// openField opens the field of offer i, as choosing it does, and types text
// into it.
func openField(k *Card, i int, text string) {
	k.choose(i)
	k.lines[k.m.items[i].id].Insert(text)
}
