package sim

import "fmt"

// Order kinds.
const (
	OrderShip    = "ship"    // ship Target of Item
	OrderRecycle = "recycle" // recycle Target slag
)

// Order is one offered order. All offered orders count at once; there is no "take" step.
type Order struct {
	ID       int    `json:"id"`
	Kind     string `json:"kind"`
	Item     Item   `json:"item"`
	Target   int    `json:"target"`
	Progress int    `json:"progress"`
	Turns    int    `json:"turns"` // turn ends left, this one included
	Credits  int    `json:"credits"`
	RP       int    `json:"rp"`
}

// Ready says whether the order is filled and pays at the next turn end.
func (o *Order) Ready() bool { return o.Progress >= o.Target }

// OrderResult is what a turn end did to one order.
type OrderResult struct {
	Order   Order `json:"order"`   // as it stands after the shipment counted
	Before  int   `json:"before"`  // progress before this turn end's shipment
	Paid    bool  `json:"paid"`    // filled: paid and replaced
	Expired bool  `json:"expired"` // out of turns: gone, no penalty
}

// Settlement is what a turn end did to the orders.
type Settlement struct {
	Orders  []OrderResult `json:"orders"`
	Credits int           `json:"credits"` // paid by filled orders
	RP      int           `json:"rp"`
}

// settle runs at the end of a turn, after the docks shipped: the shipment counts
// toward ship orders (oldest first, each item once), filled orders pay and go, the
// rest lose a turn and those out of turns expire. Then the slots are filled again.
func (w *World) settle(shipped Counts) (s Settlement) {
	avail := shipped
	kept := w.Orders[:0]
	for _, o := range w.Orders {
		r := OrderResult{Before: o.Progress}
		if o.Kind == OrderShip && !o.Ready() {
			take := min(o.Target-o.Progress, avail[o.Item])
			o.Progress += take
			avail[o.Item] -= take
		}
		switch {
		case o.Ready():
			r.Paid = true
			w.Credits += o.Credits
			w.RP += o.RP
			s.Credits += o.Credits
			s.RP += o.RP
		case o.Turns <= 1:
			o.Turns = 0
			r.Expired = true
		default:
			o.Turns--
			kept = append(kept, o)
		}
		r.Order = *o
		s.Orders = append(s.Orders, r)
	}
	for i := len(kept); i < len(w.Orders); i++ {
		w.Orders[i] = nil
	}
	w.Orders = kept
	w.fillOrders()
	return s
}

// countRecycled gives one recycled slag to the oldest recycle order still short.
func (w *World) countRecycled() {
	for _, o := range w.Orders {
		if o.Kind == OrderRecycle && !o.Ready() {
			o.Progress++
			return
		}
	}
}

// fillOrders offers new orders until every slot has one.
func (w *World) fillOrders() {
	for len(w.Orders) < w.OrderSlots() {
		w.Orders = append(w.Orders, w.newOrder())
	}
}

// orderGoods lists what an order may ask for now, by unlocks, with how many per turn.
func (w *World) orderGoods() (items []Item, perTurn []int) {
	add := func(it Item, n int) { items, perTurn = append(items, it), append(perTurn, n) }
	add(Gear, OrderPerTurn[Gear])
	add(IronPlate, OrderPerTurn[IronPlate])
	add(CopperWire, OrderPerTurn[CopperWire])
	add(Slag, OrderPerTurn[Slag])
	if w.Has(Circuits) {
		add(Circuit, OrderPerTurn[Circuit])
	}
	if w.Has(CrystalLens) {
		add(Lens, OrderPerTurn[Lens])
	}
	return items, perTurn
}

// newOrder draws an order from the world's generator: an item no current order asks
// for if there is one, 3–6 turns, a target sized to the turns, a reward sized to it.
func (w *World) newOrder() *Order {
	items, perTurn := w.orderGoods()
	taken := map[Item]bool{}
	for _, o := range w.Orders {
		taken[o.Item] = true
	}
	var free []int
	for i, it := range items {
		if !taken[it] {
			free = append(free, i)
		}
	}
	if len(free) == 0 {
		for i := range items {
			free = append(free, i)
		}
	}
	i := free[w.rand(len(free))]
	it := items[i]
	turns := OrderMinTurns + w.rand(OrderMaxTurns-OrderMinTurns+1)
	target := perTurn[i] * turns
	if target >= 10 {
		target = (target + 4) / 5 * 5
	}
	w.NextOrder++
	o := &Order{ID: w.NextOrder, Kind: OrderShip, Item: it, Target: target, Turns: turns}
	if it == Slag {
		o.Kind = OrderRecycle
		o.Credits = target * OrderSlagCredits
		o.RP = OrderMinRP + target/OrderSlagPerRP
	} else {
		v := target * Prices[it]
		o.Credits = round10(v * OrderBonusPct / 100)
		o.RP = OrderMinRP + v/OrderValuePerRP
	}
	return o
}

func round10(n int) int { return (n + 5) / 10 * 10 }

// rand returns a number in [0, n) from the world's xorshift generator, so orders are
// the same for the same history.
func (w *World) rand(n int) int {
	if w.Rand == 0 {
		w.Rand = OrderSeed
	}
	x := w.Rand
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	w.Rand = x
	return int(x % uint64(n))
}

func (o *Order) check() error {
	if o == nil || o.ID <= 0 || o.Target <= 0 || o.Progress < 0 || o.Turns < 0 || o.Credits < 0 || o.RP < 0 ||
		o.Item == None || o.Item >= numItems ||
		(o.Kind != OrderShip && o.Kind != OrderRecycle) || (o.Kind == OrderRecycle) != (o.Item == Slag) {
		return fmt.Errorf("%w: bad order %+v", ErrBadState, o)
	}
	return nil
}
