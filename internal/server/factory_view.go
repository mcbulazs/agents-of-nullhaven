package server

import (
	"strconv"
	"strings"

	"github.com/mcbulazs/tokenworks/internal/sim"
)

// FactoryViewer is what the debug page needs from the factory runner.
type FactoryViewer interface {
	View(fn func(w *sim.World, running bool))
}

type itemCount struct {
	Item string
	N    int
}

type portView struct {
	Session string
	Row     int // -1: no port
	Open    bool
	Ended   bool
	Queue   int
}

type factoryView struct {
	Running bool
	Tick    int64
	Size    string
	Pieces  int
	Map     string // one character per cell
	Floor   []itemCount
	Ports   []portView
	Dock    []itemCount
	Shipped []itemCount
}

func list(c sim.Counts) []itemCount {
	var out []itemCount
	for i, n := range c {
		if n != 0 {
			out = append(out, itemCount{sim.Item(i).String(), n})
		}
	}
	return out
}

// mapChars draws each piece kind; belts show their direction.
var beltChars = map[sim.Dir]byte{sim.N: '^', sim.E: '>', sim.S: 'v', sim.W: '<'}
var kindChars = map[sim.Kind]byte{sim.Splitter: 'S', sim.Merger: 'M', sim.Smelter: 'F', sim.Assembler: 'A',
	sim.Dock: 'D', sim.Intake: 'I', sim.Recycler: 'R', sim.Boiler: 'B', sim.Storage: 'T'}

func viewFactory(w *sim.World, running bool) factoryView {
	v := factoryView{Running: running, Tick: w.Tick, Pieces: len(w.Pieces)}
	v.Size = strconv.Itoa(w.W) + "×" + strconv.Itoa(w.H)
	grid := make([][]byte, w.H)
	for y := range grid {
		grid[y] = []byte(strings.Repeat(".", w.W))
	}
	var floor, dock sim.Counts
	for _, p := range w.Pieces {
		ch := kindChars[p.Kind]
		if p.Kind == sim.Conveyor {
			ch = beltChars[p.Dir]
		}
		pw, ph := p.Size()
		for y := p.Y; y < p.Y+ph; y++ {
			for x := p.X; x < p.X+pw; x++ {
				grid[y][x] = ch
			}
		}
		for _, b := range p.Items {
			floor[b.Item]++
		}
		floor[p.Hold]++
		for _, it := range p.Slots {
			floor[it]++
		}
		if p.M != nil {
			floor.Add(p.M.In)
			floor.Add(p.M.Out)
		}
		if p.Stock != nil {
			dock.Add(*p.Stock)
		}
	}
	floor[sim.None] = 0
	rows := make([]string, len(grid))
	for i, r := range grid {
		rows[i] = string(r)
	}
	v.Map = strings.Join(rows, "\n")
	for _, s := range w.Sessions {
		pv := portView{Session: s.ID, Row: -1, Open: s.Open, Ended: s.Ended, Queue: len(s.Queue)}
		for _, p := range w.Pieces {
			if p.Kind == sim.Intake && p.Session == s.ID {
				pv.Row = p.Y
			}
		}
		v.Ports = append(v.Ports, pv)
	}
	v.Floor, v.Dock, v.Shipped = list(floor), list(dock), list(w.Shipped)
	return v
}
