package sim

import (
	"errors"
	"fmt"
)

var (
	ErrUnknownNode = errors.New("unknown research")
	ErrResearched  = errors.New("already researched")
	ErrNeeds       = errors.New("needs another research first")
	ErrLater       = errors.New("not in this version")
	ErrNoRP        = errors.New("not enough RP")
	ErrLocked      = errors.New("locked: research it first")
)

// Research node ids.
const (
	SorterFilters = "sorter_filters"
	Circuits      = "circuits"
	CrystalLens   = "crystal_lens"
	FasterBelts1  = "faster_belts_1"
	Recycler2     = "recycler_2"
	OverflowValve = "overflow_valve"
	Expansion1    = "expansion_1"
	OrderSlot4    = "order_slot_4"
	NewSite       = "new_site"
)

// Node is one research in the tree (Penpot 02 · Research). Later nodes are shown but
// can't be bought yet.
type Node struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Text  string   `json:"text"`
	Cost  int      `json:"cost"`
	Needs []string `json:"needs,omitempty"`
	Later bool     `json:"later,omitempty"`
}

// Tree is the research tree in display order: rows of Penpot's screen, left to right.
var Tree = []Node{
	{ID: SorterFilters, Name: "Sorter filters", Text: "Pick which resource each splitter output takes.", Cost: CostSorterFilters},
	{ID: Circuits, Name: "Circuits", Text: "Assembler recipe: wire + plate → circuit.", Cost: CostCircuits, Needs: []string{SorterFilters}},
	{ID: CrystalLens, Name: "Crystal lens", Text: "Crystal + circuit → lens. Worth more than anything else you ship.", Cost: CostCrystalLens, Needs: []string{Circuits}},
	{ID: FasterBelts1, Name: "Faster belts I", Text: "Belts move 50% faster.", Cost: CostFasterBelts1},
	{ID: Recycler2, Name: "Recycler II", Text: "Your recyclers return half of every slag's weight as iron ore. Turns a messy debugging session into building material.", Cost: CostRecycler2, Needs: []string{FasterBelts1}},
	{ID: OverflowValve, Name: "Overflow valve", Text: "Full belts spill into the nearest storage.", Cost: CostOverflowValve, Needs: []string{Recycler2}},
	{ID: NewSite, Name: "New site", Text: "Prestige: start a new map with a permanent bonus.", Cost: CostNewSite, Needs: []string{CrystalLens, OverflowValve}, Later: true},
	{ID: Expansion1, Name: "Expansion I", Text: "Floor grows to 20 × 16.", Cost: CostExpansion1},
	{ID: OrderSlot4, Name: "4th order slot", Text: "See and take one more order at a time.", Cost: CostOrderSlot4, Needs: []string{Expansion1}},
}

// recipeNeeds is the research an assembler recipe needs.
var recipeNeeds = map[string]string{"circuit": Circuits, "lens": CrystalLens}

// RecipeNeeds is the research node an assembler recipe needs, or "".
func RecipeNeeds(recipe string) string { return recipeNeeds[recipe] }

func node(id string) (Node, bool) {
	for _, n := range Tree {
		if n.ID == id {
			return n, true
		}
	}
	return Node{}, false
}

// Has says whether research id is unlocked.
func (w *World) Has(id string) bool {
	for _, u := range w.Unlocked {
		if u == id {
			return true
		}
	}
	return false
}

// Research buys node id with RP. It is instant; its effect applies at once.
func (w *World) Research(id string) error {
	n, ok := node(id)
	switch {
	case !ok:
		return fmt.Errorf("%w %q", ErrUnknownNode, id)
	case n.Later:
		return ErrLater
	case w.Has(id):
		return ErrResearched
	}
	for _, need := range n.Needs {
		if !w.Has(need) {
			return ErrNeeds
		}
	}
	if w.RP < n.Cost {
		return ErrNoRP
	}
	w.RP -= n.Cost
	w.Unlocked = append(w.Unlocked, id)
	if id == Expansion1 {
		w.grow(ExpandW, ExpandH)
	}
	w.fillOrders()
	return nil
}

// recipeUnlocked says whether assemblers may be set to recipe.
func (w *World) recipeUnlocked(recipe string) bool {
	need, ok := recipeNeeds[recipe]
	return !ok || w.Has(need)
}

// grow makes the floor at least width × height; pieces keep their cells.
func (w *World) grow(width, height int) {
	w.W, w.H = max(w.W, width), max(w.H, height)
	w.reindex()
}

// BeltSpeed is how far belt items move per tick, with research.
func (w *World) BeltSpeed() int {
	if w.Has(FasterBelts1) {
		return BeltSpeedFast
	}
	return BeltSpeed
}

// OrderSlots is how many orders are offered at once.
func (w *World) OrderSlots() int {
	if w.Has(OrderSlot4) {
		return 4
	}
	return 3
}
