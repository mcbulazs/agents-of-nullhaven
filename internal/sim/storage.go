package sim

// storageAccept takes any item while the storage holds less than StorageMax.
func (w *World) storageAccept(p *Piece, it Item) bool {
	if it == None || len(p.Store) >= StorageMax {
		return false
	}
	p.Store = append(p.Store, it)
	return true
}

// updateStorage puts its oldest item out of its front, one per tick, trying the two
// front cells in turn.
func (w *World) updateStorage(p *Piece) {
	if len(p.Store) == 0 {
		return
	}
	cells, dirs := p.outputs()
	for k := 0; k < len(cells); k++ {
		i := (p.Next + k) % len(cells)
		if w.give(cells[i], dirs[i], p.Store[0]) {
			p.Store = p.Store[1:]
			if len(p.Store) == 0 {
				p.Store = nil
			}
			p.Next = (i + 1) % len(cells)
			return
		}
	}
}

// recycled is called when recycler p finishes a slag: it pays at once and counts it.
func (w *World) recycled(p *Piece) {
	w.Credits += RecycleCredits
	w.Recycled++
	w.countRecycled()
	if w.Has(Recycler2) {
		m := p.machine()
		if m.Scrap++; m.Scrap >= RecycleOreEvery {
			m.Scrap = 0
			m.Out[IronOre]++
		}
	}
}
