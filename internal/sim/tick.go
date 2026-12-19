package sim

// Step advances the factory one tick (100 ms).
func (w *World) Step() {
	w.Tick++
	w.burn()
	for _, p := range w.updateOrder() {
		switch p.Kind {
		case Conveyor:
			w.updateBelt(p)
		case Splitter:
			w.updateSplitter(p)
		case Merger:
			w.updateMerger(p)
		case Smelter, Assembler, Recycler:
			w.updateMachine(p)
		case Storage:
			w.updateStorage(p)
		case Intake:
			w.updateIntake(p)
		}
	}
}

// give hands item it, travelling in direction d, to whatever covers cell c.
// It reports whether the item was taken.
func (w *World) give(c [2]int, d Dir, it Item) bool {
	p := w.At(c[0], c[1])
	if p == nil {
		return false
	}
	switch p.Kind {
	case Conveyor:
		return w.beltAccept(p, d, it)
	case Splitter:
		return w.splitterAccept(p, d, it)
	case Merger:
		return w.mergerAccept(p, d, it)
	case Smelter, Assembler, Recycler:
		return w.machineAccept(p, it)
	case Storage:
		return w.storageAccept(p, it)
	case Dock:
		return w.dockAccept(p, it)
	case Boiler:
		return w.boilerAccept(p, it)
	}
	return false
}

// outputs lists the cells a piece hands items into, with the direction they travel.
func (p *Piece) outputs() (cells [][2]int, dirs []Dir) {
	switch p.Kind {
	case Dock, Boiler:
		return nil, nil
	case Splitter:
		for _, d := range []Dir{p.Dir.Left(), p.Dir, p.Dir.Right()} {
			dx, dy := d.Vec()
			cells = append(cells, [2]int{p.X + dx, p.Y + dy})
			dirs = append(dirs, d)
		}
		return cells, dirs
	}
	cells = p.front()
	for range cells {
		dirs = append(dirs, p.Dir)
	}
	return cells, dirs
}

// updateOrder is the order pieces update in: every piece after the pieces it feeds
// (downstream first), so a full chain of belts moves as one. Pieces in a loop get a
// stable order by id. Recomputed after every layout change.
func (w *World) updateOrder() []*Piece {
	if w.order != nil {
		return w.order
	}
	order := make([]*Piece, 0, len(w.Pieces))
	seen := make(map[int]bool, len(w.Pieces))
	var visit func(p *Piece)
	visit = func(p *Piece) {
		seen[p.ID] = true
		cells, _ := p.outputs()
		for _, c := range cells {
			if q := w.At(c[0], c[1]); q != nil && !seen[q.ID] {
				visit(q)
			}
		}
		order = append(order, p)
	}
	for _, p := range w.Pieces { // ascending id
		if !seen[p.ID] {
			visit(p)
		}
	}
	w.order = order
	return order
}
