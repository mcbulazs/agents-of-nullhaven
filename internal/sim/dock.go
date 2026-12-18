package sim

// dockAccept takes anything but slag into the dock's stock.
func (w *World) dockAccept(p *Piece, it Item) bool {
	if it == Slag || it == None {
		return false
	}
	if p.Stock == nil {
		p.Stock = &Counts{}
	}
	p.Stock[it]++
	return true
}

// Ship sends every dock's stock away (a turn finished) and returns what was shipped.
func (w *World) Ship() Counts {
	var c Counts
	for _, p := range w.Pieces {
		if p.Kind == Dock && p.Stock != nil {
			c.Add(*p.Stock)
			p.Stock = nil
		}
	}
	w.Shipped.Add(c)
	return c
}
