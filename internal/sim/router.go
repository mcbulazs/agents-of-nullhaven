package sim

// A splitter takes items from its back and sends them out left, front and right in
// turn, skipping an output that is missing or won't take the item.
func (w *World) splitterAccept(p *Piece, d Dir, it Item) bool {
	if d != p.Dir || p.Hold != None {
		return false
	}
	p.Hold = it
	return true
}

func (w *World) updateSplitter(p *Piece) {
	if p.Hold == None {
		return
	}
	cells, dirs := p.outputs()
	for k := 0; k < len(cells); k++ {
		i := (p.Next + k) % len(cells)
		if w.give(cells[i], dirs[i], p.Hold) {
			p.Hold = None
			p.Next = (i + 1) % len(cells)
			return
		}
	}
}

// A merger takes items from its left, back and right into one slot each and sends
// them out the front, one input after the other. If the front won't take one input's
// item (a machine refusing it), the next input gets its turn.
func (w *World) mergerAccept(p *Piece, d Dir, it Item) bool {
	var i int
	switch d { // the side an item comes in from, by the way it travels
	case p.Dir.Right():
		i = 0 // from the left
	case p.Dir:
		i = 1 // from the back
	case p.Dir.Left():
		i = 2 // from the right
	default:
		return false // into the front
	}
	if p.Slots == nil {
		p.Slots = make([]Item, 3)
	}
	if p.Slots[i] != None {
		return false
	}
	p.Slots[i] = it
	return true
}

func (w *World) updateMerger(p *Piece) {
	if p.Slots == nil {
		return
	}
	front := p.front()[0]
	for k := 0; k < 3; k++ {
		i := (p.Next + k) % 3
		if p.Slots[i] != None && w.give(front, p.Dir, p.Slots[i]) {
			p.Slots[i] = None
			p.Next = (i + 1) % 3
			break
		}
	}
	if p.Slots[0] == None && p.Slots[1] == None && p.Slots[2] == None {
		p.Slots = nil
	}
}
