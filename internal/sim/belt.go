package sim

// beltAccept takes an item onto conveyor p unless it comes head-on or there's no room
// at the entry. Items enter at Pos 0 whichever side they come from.
func (w *World) beltAccept(p *Piece, d Dir, it Item) bool {
	if d == p.Dir.Back() {
		return false
	}
	if n := len(p.Items); n > 0 && p.Items[n-1].Pos < BeltSpacing {
		return false
	}
	p.Items = append(p.Items, BeltItem{Item: it, Pos: 0, In: w.Tick})
	return true
}

// updateBelt moves items front-most first. The front item hands off when it reaches
// the front edge; if the next piece won't take it, it waits there and the items
// behind bunch up at BeltSpacing.
func (w *World) updateBelt(p *Piece) {
	front := p.front()[0]
	limit := TileLen
	for i := 0; i < len(p.Items); i++ {
		b := &p.Items[i]
		if b.In != w.Tick {
			if np := min(b.Pos+w.BeltSpeed(), limit); np > b.Pos {
				b.Pos = np
			}
			if i == 0 && b.Pos >= TileLen && (w.give(front, p.Dir, b.Item) || w.spill(p, b.Item)) {
				p.Stuck = 0
				p.Items = append(p.Items[:0], p.Items[1:]...)
				i--
				limit = TileLen
				continue
			}
		}
		limit = b.Pos - BeltSpacing
	}
	if len(p.Items) == 0 {
		p.Items = nil // keeps snapshots free of "items":[]
	}
	if len(p.Items) == 0 || p.Items[0].Pos < TileLen {
		p.Stuck = 0
	}
}

// spill is the Overflow valve: a belt whose front item has waited OverflowTicks hands
// it to the nearest storage with room within OverflowReach cells (Manhattan, from the
// belt to the storage's nearest cell; ties go to the lower id).
func (w *World) spill(p *Piece, it Item) bool {
	if p.Stuck < OverflowTicks {
		p.Stuck++
	}
	if p.Stuck < OverflowTicks || !w.Has(OverflowValve) {
		return false
	}
	var best *Piece
	bestD := OverflowReach + 1
	for _, s := range w.Pieces {
		if s.Kind != Storage || len(s.Store) >= StorageMax {
			continue
		}
		for _, c := range s.cells() {
			if d := abs(c[0]-p.X) + abs(c[1]-p.Y); d < bestD {
				best, bestD = s, d
			}
		}
	}
	return best != nil && w.storageAccept(best, it)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
