package guild

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// The town (docs/design/guild.md 3.1): one big map whose plots open as the guild levels, and the
// player picks the plot of every building. town.json is written with the map's pictures
// (proto/town3d/to_game.py); the server only needs the plots and the room each building takes.

//go:embed town.json
var townJSON []byte

// Plot is a place for one building. Its size is S, M or L; it opens at a guild level.
type Plot struct {
	ID    string `json:"id"`
	Size  string `json:"size"`
	Level int    `json:"level"`
	Hall  bool   `json:"hall"` // the town hall's, always
}

// Standing is where a building stands. Turned: it looks the other way than its plot does.
type Standing struct {
	Plot   string `json:"plot"`
	Turned bool   `json:"turned,omitempty"`
}

// TownMap is everything town.json holds.
type TownMap struct {
	Plots []Plot            `json:"plots"`
	Need  map[string]string `json:"need"` // building → the smallest plot with room for it

	byID map[string]*Plot
}

// TheTown is the game's town.
var TheTown = func() *TownMap {
	var t TownMap
	if err := json.Unmarshal(townJSON, &t); err != nil {
		panic(err)
	}
	t.byID = map[string]*Plot{}
	for i := range t.Plots {
		t.byID[t.Plots[i].ID] = &t.Plots[i]
	}
	return &t
}()

// Fits: a building has room on a plot.
func (t *TownMap) Fits(kind string, p *Plot) bool {
	need, ok := t.Need[kind]
	return ok && strings.Index("SML", need) <= strings.Index("SML", p.Size)
}

// ErrTown: a building that can't stand there. The text after the colon is for the player.
var ErrTown = errors.New("guild: town")

// Opened: the guild may have this building. One with a tree is opened in the town hall's tree;
// the others have no use yet and are free.
func (st *State) Opened(kind string) bool {
	if _, ok := TheTown.Need[kind]; !ok {
		return false
	}
	t, ok := TheTrees.Trees[kind]
	return !ok || t.Unlock == "" || TheTrees.Held(st.Taken)[t.Unlock]
}

// Build puts a building on a plot, moves it there or turns it; plot "" takes it down.
func (st *State) Build(kind, plot string, turned bool) error {
	if _, ok := TheTown.Need[kind]; !ok {
		return fmt.Errorf("%w: there is no such building", ErrTown)
	}
	if plot == "" {
		if _, ok := TheTrees.Trees[kind]; ok {
			return fmt.Errorf("%w: this building stays in the town", ErrTown)
		}
		delete(st.Town, kind)
		return nil
	}
	p := TheTown.byID[plot]
	switch {
	case p == nil || p.Hall != (kind == "hall"):
		return fmt.Errorf("%w: it can't stand there", ErrTown)
	case !st.Opened(kind):
		return fmt.Errorf("%w: open it in the town hall first", ErrTown)
	case p.Level > st.Level:
		return fmt.Errorf("%w: that plot opens at level %d", ErrTown, p.Level)
	case !TheTown.Fits(kind, p):
		return fmt.Errorf("%w: that plot is too small", ErrTown)
	}
	for k, s := range st.Town {
		if k != kind && s.Plot == plot {
			return fmt.Errorf("%w: that plot is taken", ErrTown)
		}
	}
	if st.Town == nil {
		st.Town = map[string]Standing{}
	}
	st.Town[kind] = Standing{Plot: plot, Turned: turned}
	return nil
}

// tidyTown takes down what the guild can't have any more (its node was given back) and what
// stood on a plot the map no longer has.
func (st *State) tidyTown() {
	for k, s := range st.Town {
		if p := TheTown.byID[s.Plot]; !st.Opened(k) || p == nil || !TheTown.Fits(k, p) {
			delete(st.Town, k)
		}
	}
}
