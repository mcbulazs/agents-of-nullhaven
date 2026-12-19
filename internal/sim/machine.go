package sim

// Machine is the state of a smelter, assembler or recycler.
type Machine struct {
	In      Counts `json:"in"`                 // input buffer
	Out     Counts `json:"out"`                // finished goods waiting to leave
	Job     string `json:"job,omitempty"`      // recipe being made
	Left    int    `json:"left,omitempty"`     // ticks until the job is done
	Next    int    `json:"next,omitempty"`     // smelter: recipe to try first
	NextOut int    `json:"next_out,omitempty"` // front cell to try first
	Slow    int    `json:"slow,omitempty"`     // unpowered: ticks since it last worked
	Scrap   int    `json:"scrap,omitempty"`    // recycler: slag towards the next iron ore
}

// recipes lists what piece p can make.
func (p *Piece) recipes() []Recipe {
	switch p.Kind {
	case Smelter:
		return SmelterRecipes
	case Assembler:
		if r, ok := assemblerRecipe(p.Recipe); ok {
			return []Recipe{r}
		}
	case Recycler:
		return RecyclerRecipes
	}
	return nil
}

func (p *Piece) machine() *Machine {
	if p.M == nil {
		p.M = &Machine{}
	}
	return p.M
}

// machineAccept takes an item from any side if one of the machine's recipes uses it
// and its buffer holds less than two batches. Anything else is refused, so it stays
// on the belt and blocks it.
func (w *World) machineAccept(p *Piece, it Item) bool {
	for _, r := range p.recipes() {
		if need := r.In[it]; need > 0 {
			m := p.machine()
			limit := 2 * need
			if p.Kind == Recycler {
				limit = RecyclerBuffer
			}
			if m.In[it] < limit {
				m.In[it]++
				return true
			}
			return false
		}
	}
	return false
}

// updateMachine finishes the running job, sends one finished item out the front and
// starts the next job when the inputs are there and the output has room (two batches).
func (w *World) updateMachine(p *Piece) {
	m := p.M
	if m == nil {
		return
	}
	recipes := p.recipes()
	if m.Job != "" && !w.slowTick(p, m) {
		m.Left--
		if m.Left <= 0 {
			for _, r := range recipes {
				if r.Name == m.Job {
					m.Out.Add(r.Out)
				}
			}
			if p.Kind == Recycler {
				w.recycled(p)
			}
			m.Job, m.Left = "", 0
		}
	}

	if out := firstItem(m.Out); out != None {
		cells, dirs := p.outputs()
		for k := 0; k < len(cells); k++ {
			i := (m.NextOut + k) % len(cells)
			if w.give(cells[i], dirs[i], out) {
				m.Out[out]--
				m.NextOut = (i + 1) % len(cells)
				break
			}
		}
	}

	if m.Job == "" && !(p.Kind == Recycler && m.Out.Total() >= 2) {
		for k := 0; k < len(recipes); k++ {
			i := (m.Next + k) % len(recipes)
			if r := recipes[i]; canStart(m, r) {
				for it, n := range r.In {
					m.In[it] -= n
				}
				m.Job, m.Left = r.Name, r.Ticks
				m.Next = (i + 1) % len(recipes)
				break
			}
		}
	}
	if m.Job == "" && m.In.Total() == 0 && m.Out.Total() == 0 && m.Scrap == 0 {
		p.M = nil // idle and empty: keep snapshots small
	}
}

func canStart(m *Machine, r Recipe) bool {
	for it, n := range r.In {
		if m.In[it] < n {
			return false
		}
	}
	for it, n := range r.Out {
		if n > 0 && m.Out[it]+n > 2*n {
			return false
		}
	}
	return true
}

// firstItem is the lowest item with a count, or None.
func firstItem(c Counts) Item {
	for it := Item(1); it < numItems; it++ {
		if c[it] > 0 {
			return it
		}
	}
	return None
}
