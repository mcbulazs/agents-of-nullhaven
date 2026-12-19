// Package sim is the factory simulation. It is pure: no clock, no I/O, no goroutines.
// World.Tick advances one tick (100 ms of factory time). All math is integer and every
// update runs in a fixed order, so the same layout and events always give the same result.
package sim

import (
	"encoding/json"
	"fmt"
	"sort"
)

// Item is a resource or good. The zero value is no item.
type Item uint8

const (
	None Item = iota
	IronOre
	CopperOre
	Coal
	Crystal
	Slag
	IronPlate
	CopperWire
	Gear
	Circuit
	Lens
	numItems
)

var itemNames = [numItems]string{"", "iron_ore", "copper_ore", "coal", "crystal", "slag",
	"iron_plate", "copper_wire", "gear", "circuit", "lens"}

func (it Item) String() string {
	if it < numItems {
		return itemNames[it]
	}
	return fmt.Sprintf("item(%d)", it)
}

func parseItem(s string) (Item, error) {
	for i := Item(1); i < numItems; i++ {
		if itemNames[i] == s {
			return i, nil
		}
	}
	return None, fmt.Errorf("unknown item %q", s)
}

// MarshalText encodes None as "".
func (it Item) MarshalText() ([]byte, error) {
	if it >= numItems {
		return nil, fmt.Errorf("cannot encode item %d", it)
	}
	return []byte(itemNames[it]), nil
}

func (it *Item) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		*it = None
		return nil
	}
	v, err := parseItem(string(b))
	*it = v
	return err
}

// Counts is an amount per item. It encodes as {"iron_ore": 3, ...}, zeros left out.
type Counts [numItems]int

// Total is the sum over all items.
func (c *Counts) Total() int {
	n := 0
	for _, v := range c {
		n += v
	}
	return n
}

// Add adds every count of o.
func (c *Counts) Add(o Counts) {
	for i, v := range o {
		c[i] += v
	}
}

func (c Counts) MarshalJSON() ([]byte, error) {
	m := map[string]int{}
	for i := Item(1); i < numItems; i++ {
		if c[i] != 0 {
			m[itemNames[i]] = c[i]
		}
	}
	return json.Marshal(m) // map keys are sorted: stable output
}

func (c *Counts) UnmarshalJSON(b []byte) error {
	var m map[string]int
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	*c = Counts{}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		it, err := parseItem(k)
		if err != nil {
			return err
		}
		c[it] = m[k]
	}
	return nil
}
