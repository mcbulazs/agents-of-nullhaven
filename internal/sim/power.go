package sim

// Fuel is a boiler's state: coal waiting to burn and the ticks left on the piece
// burning now. Lit says whether it powered its area in the last tick.
type Fuel struct {
	Coal int  `json:"coal,omitempty"`
	Burn int  `json:"burn,omitempty"`
	Lit  bool `json:"lit,omitempty"`
}

// boilerAccept takes coal while the boiler holds less than BoilerCoalMax.
func (w *World) boilerAccept(p *Piece, it Item) bool {
	if it != Coal {
		return false
	}
	if p.Fuel == nil {
		p.Fuel = &Fuel{}
	}
	if p.Fuel.Coal >= BoilerCoalMax {
		return false
	}
	p.Fuel.Coal++
	return true
}

// burn runs before the pieces each tick, so every machine sees the same power for
// the whole tick: a boiler with nothing burning lights its next coal, and one that
// is burning is lit for this tick.
func (w *World) burn() {
	for _, p := range w.Pieces {
		if p.Kind != Boiler || p.Fuel == nil {
			continue
		}
		f := p.Fuel
		if f.Burn == 0 && f.Coal > 0 {
			f.Coal--
			f.Burn = BoilerBurnTicks
		}
		f.Lit = f.Burn > 0
		if f.Burn > 0 {
			f.Burn--
		}
		if *f == (Fuel{}) {
			p.Fuel = nil
		}
	}
}

// NeedsPower says whether a kind of piece runs slower without power.
func NeedsPower(k Kind) bool { return k == Smelter || k == Assembler || k == Recycler }

// Powered says whether machine p is inside the area of a lit boiler: any of its
// cells within BoilerReach cells of the boiler's footprint.
func (w *World) Powered(p *Piece) bool {
	if w.freePower {
		return true
	}
	pw, ph := p.Size()
	for _, b := range w.Pieces {
		if b.Kind != Boiler || b.Fuel == nil || !b.Fuel.Lit {
			continue
		}
		bw, bh := b.Size()
		if p.X <= b.X+bw-1+BoilerReach && p.X+pw-1 >= b.X-BoilerReach &&
			p.Y <= b.Y+bh-1+BoilerReach && p.Y+ph-1 >= b.Y-BoilerReach {
			return true
		}
	}
	return false
}

// Power counts the machines that need power and how many of them have it.
func (w *World) Power() (powered, total int) {
	for _, p := range w.Pieces {
		if NeedsPower(p.Kind) {
			total++
			if w.Powered(p) {
				powered++
			}
		}
	}
	return powered, total
}

// slowTick says whether an unpowered machine skips its work this tick: it works
// one tick in UnpoweredEvery. m.Slow counts along.
func (w *World) slowTick(p *Piece, m *Machine) bool {
	if w.Powered(p) {
		m.Slow = 0
		return false
	}
	m.Slow = (m.Slow + 1) % UnpoweredEvery
	return m.Slow != 0
}
