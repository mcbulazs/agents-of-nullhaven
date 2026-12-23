package guild

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"time"
)

// A guild's state between events (stored as JSON), and what an event does to it: the open place
// is fought push by push; a decided place gives XP and gold, a won one is held; then the guild
// moves on to the place the player pointed at, or the nearest open one.

// Starting numbers (docs/plans/guild-p1.md), to be measured, not tuned up front.
const (
	Radius         = 450 // a watchtower's sight
	Sight          = 2   // steps seen ahead of held land
	GoldWon        = 3
	GoldLost       = 1
	RefundGold     = 2  // giving one node back
	WinsToRetry    = 5  // places to win after losing a stronghold with rules
	recentKept     = 20 // decided places kept for the page
	beatsKept      = 600
	daysKept       = 60
	maxAdventurers = 200
	forgetAfter    = 30 * 24 * time.Hour
	minTier        = 0.9
	tierPerStep    = 0.05
	// Silence is thinking: before an action, the time since the adventurer's last one is played
	// as quiet beats, the first after 12 s, then slower and slower, at most 8 (as in the live
	// test). No hook can send silence, so the server reads it from the gaps.
	quietAfter      = 12 * time.Second
	quietMax        = 8
	quietBeforeTool = 2
)

// XPNeeded is the XP from level n to n+1: it grows, so points slow down without stopping.
func XPNeeded(level int) int { return 20 + 10*level }

// XPFor a decided place: more further out, a fifth for a lost one, so losing is never the better way.
func XPFor(danger int, won bool) int {
	xp := 10 + danger - 1
	if !won {
		xp /= 5
	}
	return xp
}

// TierFor is the enemy's strength at a danger (1 = next to the hall).
func TierFor(danger int) float64 { return minTier + tierPerStep*float64(danger-1) }

// State is one guild.
type State struct {
	Seed        uint32                 `json:"seed"`
	Level       int                    `json:"level"`
	XP          int                    `json:"xp"`
	Gold        int                    `json:"gold"`
	Taken       []string               `json:"taken"`  // tree nodes
	Held        []string               `json:"held"`   // places taken, in order
	Target      string                 `json:"target"` // where the player pointed ("" = nearest)
	Place       *AtPlace               `json:"place"`  // being fought
	Adventurers map[string]*Adventurer `json:"adventurers"`
	Recent      []Decided              `json:"recent"`
	Tally       Tally                  `json:"tally"`
	Town        map[string]Standing    `json:"town,omitempty"`     // building → where it stands (town.go)
	Returned    int                    `json:"returned,omitempty"` // points new trees gave back, until the next build is saved
	Growth      map[string]float64     `json:"growth,omitempty"`   // building → how far it has grown (growth.go)
	Order       string                 `json:"order,omitempty"`    // what ground to take with no place pointed at: safe, even (""), risky
	Shy         string                 `json:"shy,omitempty"`      // the place just lost: the next one is another
	Barred      map[string]int         `json:"barred,omitempty"`   // lost stronghold → places to win before the next try
	Habits      *Habits                `json:"habits,omitempty"`   // what its sessions do of late (odds.go)
	Way         *Way                   `json:"way,omitempty"`      // the same as the odds use it, taken when a place is decided
	Relics      []string               `json:"relics,omitempty"`   // won at strongholds (trees.go)
}

// AtPlace is the place being fought.
type AtPlace struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Trait  string  `json:"trait"`
	Danger int     `json:"danger"`
	Pushes int     `json:"pushes,omitempty"` // that decide it (0: stored before places had rules, see Settle)
	Fight  *Fight  `json:"fight"`
	Shell  float64 `json:"shell,omitempty"` // a stronghold's shell when it is whole
	Beats  []Beat  `json:"beats"`           // the last of them, for the lane and the recap
}

// Adventurer is a session. Its strength is the guild's; it has only a name and a count.
type Adventurer struct {
	Name   string    `json:"name"`
	Since  time.Time `json:"since"`
	Last   time.Time `json:"last"`
	Pushes int       `json:"pushes"`
	InTurn bool      `json:"inTurn,omitempty"` // between its prompt and its end
	Mix    Mix       `json:"mix"`              // what this turn has held so far (growth.go)
}

// Decided is a place won or lost.
type Decided struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Won    bool      `json:"won"`
	XP     int       `json:"xp"`
	Gold   int       `json:"gold"`
	Levels int       `json:"levels"` // level-ups it gave
	At     time.Time `json:"at"`
	HP     float64   `json:"hp"`
	Foe    float64   `json:"foe"`
	Why    string    `json:"why,omitempty"`   // a lost place: what decided it
	Relic  string    `json:"relic,omitempty"` // the relic it gave
}

// Tally is what phase 1 measures for the limit and loot design.
type Tally struct {
	Won, Lost, Pushes, Falls, Events int
	XP, Gold                         int            // ever earned: the page adds up an absence from these
	Land                             map[string]int `json:",omitempty"` // building → growth from places won
	Days                             map[string]int `json:"days"`       // places decided per day
}

// NewState is a new guild: level 1, the town hall, nothing taken.
func NewState(seed uint32) *State {
	return &State{Seed: seed, Level: 1, Adventurers: map[string]*Adventurer{}, Tally: Tally{Days: map[string]int{}}}
}

// Points is how many tree points are left to spend.
func (st *State) Points() int { return st.Level - 1 - len(st.Taken) }

// Stats are the guild's numbers from its trees.
func (st *State) Stats() Stats { return TheTrees.Stats(st.Taken) }

// Realm is what the guild holds and sees of its world.
func (st *State) Realm(w *World) *Realm {
	radius, sight := st.Sees()
	return NewRealm(w, radius, sight, st.Held)
}

// Sees is how far a watchtower and the guild itself see, with what its trees add.
func (st *State) Sees() (radius float64, sight int) {
	s := st.Stats()
	return Radius * (1 + s.pct("towers")), Sight + int(s["sight"])
}

// Outcome is what an event did.
type Outcome struct {
	Beats   []Beat
	New     bool     // a new adventurer arrived
	Decided *Decided // the place was decided
	Next    *AtPlace // and the guild moved on
	Grew    []Grew   // buildings that gained a level
}

// Event plays one action of an adventurer (a hashed session id) on the open place. world gives
// the guild's map; it is called only when the guild moves to another place.
func (st *State) Event(adv, kind string, ok bool, now time.Time, world func() (*World, error)) (Outcome, error) {
	var out Outcome
	if !ValidKind(kind) {
		return out, fmt.Errorf("guild: unknown event %q", kind)
	}
	if st.Place == nil {
		w, err := world()
		if err != nil {
			return out, err
		}
		if out.Next = st.moveOn(w); out.Next == nil {
			return out, nil // nowhere to go: the action is played nowhere, the next one tries again
		}
	} else if st.Place.Pushes == 0 {
		w, err := world()
		if err != nil {
			return out, err
		}
		if out.Next = st.Settle(w); st.Place == nil {
			return out, nil
		}
	}
	a := st.Adventurers[adv]
	// Each hook call is its own process, so an action can arrive after its turn's end (a big
	// tool output parsed slowly): outside a turn only a prompt counts, or it would open a push
	// that never happened.
	if kind != Prompt && (a == nil || !a.InTurn) {
		return out, nil
	}
	if a == nil {
		st.forget(now)
		a = &Adventurer{Name: AdventurerName(adv, st.names()), Since: now, Last: now}
		st.Adventurers[adv] = a
		out.New = true
	}
	f := st.Place.Fight
	if f.Open[adv] != nil && kind != Prompt {
		gap, most := now.Sub(a.Last), quietMax
		if kind != End {
			// before a tool's action the gap also holds the tool's own run and any wait for
			// the user (a permission prompt, a question): how fast you answer mustn't count
			most = quietBeforeTool
		}
		for q := 0; q < most && gap > quietAfter*time.Duration(1+q*(q+1)/2); q++ {
			out.Beats = append(out.Beats, f.Play(adv, Quiet, true)...)
			st.habits().add(Quiet, true)
		}
	}
	a.Last = now
	a.InTurn = kind != End
	switch kind {
	case Prompt:
		// a turn that was interrupted goes on with the next prompt; one that ended starts over
	case End:
		st.habits().endTurn(a.Mix.Looks+a.Mix.Works+a.Mix.Others == 0)
		out.Grew = st.grow(a.Mix.split())
		a.Mix = Mix{}
	default:
		a.Mix.add(kind, ok)
		st.habits().add(kind, ok)
	}
	st.Tally.Events++
	out.Beats = append(out.Beats, f.Play(adv, kind, ok)...)
	for _, b := range out.Beats {
		switch b.B {
		case "fall":
			st.Tally.Falls++
		case "out":
			a.Pushes++
			st.Tally.Pushes++
		}
	}
	st.Place.Beats = append(st.Place.Beats, out.Beats...)
	if n := len(st.Place.Beats); n > beatsKept {
		st.Place.Beats = st.Place.Beats[n-beatsKept:]
	}
	if f.Result == "" {
		return out, nil
	}
	w, err := world()
	if err != nil {
		return out, err
	}
	out.Decided = st.decide(w, now)
	if p := w.Place(out.Decided.ID); out.Decided.Won && p != nil { // a lost place helps nobody
		h := st.Feeds(p)
		out.Grew = append(out.Grew, st.grow(map[string]float64{h: 1})...)
		if st.Tally.Land == nil {
			st.Tally.Land = map[string]int{}
		}
		st.Tally.Land[h]++
	}
	out.Next = st.moveOn(w) // nil: nowhere to go yet; the next action tries again
	return out, nil
}

// forget makes room for a new adventurer: the ones gone longest give way (until staff, phase 2,
// an adventurer is only a name and a count).
func (st *State) forget(now time.Time) {
	for id, a := range st.Adventurers {
		if now.Sub(a.Last) > forgetAfter {
			delete(st.Adventurers, id)
		}
	}
	for len(st.Adventurers) >= maxAdventurers {
		oldest := ""
		for id, a := range st.Adventurers {
			if oldest == "" || a.Last.Before(st.Adventurers[oldest].Last) {
				oldest = id
			}
		}
		delete(st.Adventurers, oldest)
	}
}

// ValidKind: a kind of event the hook sends.
func ValidKind(k string) bool {
	switch k {
	case Prompt, Look, Strike, Other, Ally, Quiet, End:
		return true
	}
	return false
}

func (st *State) habits() *Habits {
	if st.Habits == nil {
		st.Habits = &Habits{}
	}
	return st.Habits
}

func (st *State) names() map[string]bool {
	m := map[string]bool{}
	for _, a := range st.Adventurers {
		m[a.Name] = true
	}
	return m
}

func (st *State) decide(w *World, now time.Time) *Decided {
	p, f := st.Place, st.Place.Fight
	won := f.Result == "won"
	R := RulesOf(f.Rules)
	long := R.Pushes / Pushes // a place that takes twice the turns pays twice
	d := Decided{ID: p.ID, Name: p.Name, Won: won, XP: long * XPFor(p.Danger, won), Gold: GoldLost, At: now, HP: f.HP, Foe: f.Foe, Why: f.Why()}
	st.Shy = ""
	if won {
		d.Gold = long * GoldWon
		for id := range st.Barred {
			if st.Barred[id]--; st.Barred[id] <= 0 {
				delete(st.Barred, id)
			}
		}
		pl := w.Place(p.ID)
		if pl != nil {
			d.Relic = st.earn(w, pl)
		}
		st.Tally.Won++
		if pl != nil && st.Realm(w).Take(pl) != nil {
			st.Held = append(st.Held, p.ID)
		}
		if st.Target == p.ID {
			st.Target = ""
		}
	} else {
		st.Tally.Lost++
		st.Shy = p.ID
		if f.Rules != "" {
			if st.Barred == nil {
				st.Barred = map[string]int{}
			}
			st.Barred[p.ID] = WinsToRetry
		}
		if pl := w.Place(p.ID); pl != nil && pl.Type == "stronghold" && st.Target == p.ID { // the next try is the player's to start
			st.Target = ""
		}
	}
	st.Gold += d.Gold
	st.XP += d.XP
	st.Tally.Gold += d.Gold
	st.Tally.XP += d.XP
	for st.XP >= XPNeeded(st.Level) {
		st.XP -= XPNeeded(st.Level)
		st.Level++
		d.Levels++
	}
	day := now.UTC().Format("2006-01-02")
	st.Tally.Days[day]++
	if len(st.Tally.Days) > daysKept {
		var days []string
		for k := range st.Tally.Days {
			days = append(days, k)
		}
		slices.Sort(days)
		for _, k := range days[:len(days)-daysKept] {
			delete(st.Tally.Days, k)
		}
	}
	st.Recent = append(st.Recent, d)
	if n := len(st.Recent); n > recentKept {
		st.Recent = st.Recent[n-recentKept:]
	}
	if st.Habits != nil {
		way := st.Habits.way()
		st.Way = &way
	}
	st.Place = nil
	return &d
}

// earn gives the relic a won place holds and returns its name ("": none, or the guild has it).
func (st *State) earn(w *World, p *Place) string {
	key := RulesOf(w.RulesAt(p)).Relic
	if key == "" || slices.Contains(st.Relics, key) {
		return ""
	}
	st.Relics = append(st.Relics, key)
	return TheTrees.Relics[key].Name
}

// Settle fits a guild stored before strongholds had rules to today's: one that holds a stronghold
// with a relic gets the relic, and one that waits at a stronghold it wasn't sent to, or that has rules
// its fight doesn't know, chooses again. A fight that has begun ends as it began. It returns the
// place the guild moved to, if it did.
func (st *State) Settle(w *World) *AtPlace {
	for _, id := range st.Held {
		if p := w.Place(id); p != nil {
			st.earn(w, p)
		}
	}
	at := st.Place
	if at == nil || at.Pushes != 0 {
		return nil
	}
	at.Pushes = RulesOf(at.Fight.Rules).Pushes
	p := w.Place(at.ID)
	if at.Fight.Opened > 0 || p == nil || p.Type != "stronghold" || st.Target == at.ID && w.RulesAt(p) == at.Fight.Rules {
		return nil
	}
	st.Place = nil
	return st.moveOn(w)
}

// moveOn starts the next place.
func (st *State) moveOn(w *World) *AtPlace {
	n := st.next(w)
	if n == nil {
		return nil
	}
	h := fnv.New64a()
	fmt.Fprintf(h, "%d/%s/%d", st.Seed, n.ID, st.Tally.Won+st.Tally.Lost)
	seed := int64(h.Sum64() & 0x7fffffff)
	rules, name := w.RulesAt(n), n.Name
	if rules != "" {
		name = RuleSets[rules].Name
	}
	st.Place = &AtPlace{ID: n.ID, Name: name, Trait: n.Trait, Danger: n.Danger, Pushes: RulesOf(rules).Pushes,
		Fight: NewFight(st.Stats(), n.Trait, tierAt(n, rules), seed, rules)}
	st.Place.Shell = st.Place.Fight.ShellMost()
	return st.Place
}

// next is where the guild goes: on the way to the target, else what the standing order says. After
// a loss it steps back: the next place is another one, and a safe one if there is any.
func (st *State) next(w *World) *Place {
	r := st.Realm(w)
	order := st.Order
	if st.Target != "" {
		var n *Place
		if t := w.Place(st.Target); t != nil {
			n = r.Toward(t)
		}
		if n == nil {
			st.Target = ""
		} else if n.ID != st.Shy {
			return n
		}
	}
	if st.Shy != "" {
		order = Safe
	}
	if n := st.byOrder(w, r, order); n != nil {
		return n
	}
	// nothing else is open: the lost place again, but never a stronghold unasked
	if p := w.Place(st.Shy); p != nil && p.Type != "stronghold" && r.Open(p) {
		return p
	}
	return nil
}

// orders are the words a standing order looks for, the best first.
var orders = map[string][]string{
	Safe:  {Safe, Even, Risky, Hopeless},
	Even:  {Even, Safe, Risky, Hopeless},
	Risky: {Risky, Even, Safe, Hopeless},
}

// byOrder is the open place nearest the hall that looks the way the order wants. A guild that wants
// harder ground but sees only safe places takes the hardest of them, not one it has long outgrown.
// It never picks a stronghold: those only start when the player says so.
func (st *State) byOrder(w *World, r *Realm, order string) *Place {
	if orders[order] == nil {
		order = Even
	}
	s, best := st.Stats(), map[string]*Place{}
	for _, id := range r.SeenIDs() {
		p := w.Place(id)
		if p.Type == "stronghold" || id == st.Shy || !r.Open(p) {
			continue
		}
		word := OddsWord(st.chance(s, w, p))
		b := best[word]
		better := b == nil || math.Hypot(p.X, p.Y) < math.Hypot(b.X, b.Y)
		if b != nil && word == Safe && order != Safe && p.Danger != b.Danger {
			better = p.Danger > b.Danger
		}
		if better {
			best[word] = p
		}
	}
	for _, word := range orders[order] {
		if best[word] != nil {
			return best[word]
		}
	}
	return nil
}

// SetTarget points the guild at a seen place ("" = follow the standing order). If no push has begun
// at the open place, the guild turns there at once.
func (st *State) SetTarget(id string, w *World) error {
	r := st.Realm(w)
	if id != "" {
		p := w.Place(id)
		if p == nil || !r.IsSeen(id) || r.Held[id] {
			return fmt.Errorf("%w: you can't go there", ErrTarget)
		}
		if n := st.Barred[id]; n > 0 {
			return fmt.Errorf("%w: win %s first", ErrTarget, places(n))
		}
		if r.Toward(p) == nil {
			return fmt.Errorf("%w: there is no way there yet that keeps clear of the other strongholds", ErrTarget)
		}
		if st.Shy == id { // the player wants it again
			st.Shy = ""
		}
	}
	st.Target = id
	st.turn(w)
	return nil
}

// ErrTarget: the guild can't be sent there.
var ErrTarget = errors.New("guild: no way there")

func places(n int) string {
	if n == 1 {
		return "one more place"
	}
	return fmt.Sprintf("%d more places", n)
}

// SetOrder sets the standing order: what ground the guild takes while no place is pointed at.
func (st *State) SetOrder(order string, w *World) error {
	if orders[order] == nil {
		return fmt.Errorf("%w: unknown order", ErrTarget)
	}
	st.Order = order
	st.turn(w)
	return nil
}

// turn goes to the next place at once, unless a push has begun at the open one.
func (st *State) turn(w *World) {
	if st.Place == nil || st.Place.Fight.Opened == 0 {
		st.moveOn(w)
	}
}

// ErrTrees: a build that can't be saved.
var ErrTrees = errors.New("guild: that build can't be saved")

// SaveTrees sets the taken nodes. Every node given back costs RefundGold; changes count from the
// next place, or from this one if no push has begun.
func (st *State) SaveTrees(taken []string) error {
	if len(taken) > st.Level-1 {
		return fmt.Errorf("%w: it needs %d points and the guild has %d", ErrTrees, len(taken), st.Level-1)
	}
	if !TheTrees.Valid(taken) {
		return fmt.Errorf("%w: every node needs a way to it from the town hall", ErrTrees)
	}
	for _, id := range taken {
		n := TheTrees.Node(id)
		if !st.hasRelic(n) {
			return fmt.Errorf("%w: %s has to be won first", ErrTrees, n.Name)
		}
		if !st.Grown(id) {
			return fmt.Errorf("%w: %s opens when the %s reaches level %d", ErrTrees, n.Name, TheTrees.Trees[n.Tree].Name, Rings[n.Ring])
		}
	}
	cost := 0
	for _, id := range st.Taken {
		if !slices.Contains(taken, id) {
			cost += RefundGold
		}
	}
	if cost > st.Gold {
		return fmt.Errorf("%w: giving back costs %d gold", ErrTrees, cost)
	}
	st.Gold -= cost
	st.Taken = slices.Clone(taken)
	st.Returned = 0
	st.tidyTown()
	if p := st.Place; p != nil && p.Fight.Opened == 0 { // nobody has gone in yet: they go in as the guild is now
		p.Fight = NewFight(st.Stats(), p.Trait, p.Fight.Tier, p.Fight.Seed, p.Fight.Rules)
	}
	return nil
}

// hasRelic: the node isn't a relic's socket, or the guild has won the relic.
func (st *State) hasRelic(n *Node) bool { return n.Relic == "" || slices.Contains(st.Relics, n.Relic) }

// Renew makes a stored guild fit today's trees. If its build has nodes that are gone, moved to a
// ring that isn't open or no longer hang together, the points in the houses come back, free, to be
// spent again. What still fits in the town hall stays, so the buildings it opened keep standing.
func (st *State) Renew() {
	ok := TheTrees.Valid(st.Taken)
	for _, id := range st.Taken {
		ok = ok && st.Grown(id) && st.hasRelic(TheTrees.Node(id))
	}
	if ok {
		return
	}
	var hall []string
	for _, id := range st.Taken {
		if n := TheTrees.Node(id); n != nil && n.Tree == "hall" {
			hall = append(hall, id)
		}
	}
	if !TheTrees.Valid(hall) {
		hall = nil
	}
	st.Returned += len(st.Taken) - len(hall)
	st.Taken = hall
	st.tidyTown()
}

var advFirst = []string{"Maren", "Tobin", "Elske", "Rurik", "Ansel", "Brida", "Corwin", "Dagny", "Edric", "Fenna",
	"Garrick", "Hilde", "Ivo", "Jorun", "Kestrel", "Liesel", "Matthis", "Nell", "Osric", "Pella", "Quill", "Roswitha",
	"Sigrun", "Tamsin", "Ulf", "Vesna", "Wendel", "Ysolde", "Alard", "Berit", "Cael", "Doran"}
var advSecond = []string{"the Patient", "of the Ford", "Ashborn", "the Quiet", "Greycloak", "of the Marsh", "Ironhand",
	"the Wanderer", "Longstep", "of the Old Road", "the Steady", "Brightwater"}

// AdventurerName gives a session a name from its hash, not one the guild already has.
func AdventurerName(adv string, taken map[string]bool) string {
	h := fnv.New32a()
	h.Write([]byte(adv))
	x := int(h.Sum32() & 0x7fffffff)
	for i := 0; ; i++ {
		n := advFirst[(x+i)%len(advFirst)] + " " + advSecond[(x/len(advFirst)+i/len(advFirst))%len(advSecond)]
		if i >= len(advFirst)*len(advSecond) {
			n = fmt.Sprintf("%s %d", n, i)
		}
		if !taken[n] {
			return n
		}
	}
}
