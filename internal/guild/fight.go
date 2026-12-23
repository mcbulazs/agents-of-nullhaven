// Package guild holds the guild core's rules (docs/design/guild.md, docs/plans/guild-p1.md): the
// fight a place is decided by, the buildings' trees and the endless map. Pure: no database, no
// clock; the same calls always give the same results.
//
// The fight is a port of proto/battle/js/guildfight.js, which stays the reference (and where the
// tuners run) until phase 1 ends; testdata/fight.json holds what the JS played, and the tests
// play the same events here. The combos' shared things (weak spots, the row of strikes, calm, the
// barrier, wounds) are described in proto/battle/js/trees.js.
package guild

import (
	"fmt"
	"math"
)

// Pushes is how many pushes (finished turns) a place takes at most: the enemy falls to the last
// blow of whichever push beats it.
const Pushes = 5

const maxOpen = 16 // pushes open at once

// Tuning of the fight (guildfight.js T). A push always weighs 1: each action spends a share of
// what's left, a quiet spell a smaller one, the last blow the rest; the enemy answers in the same
// shares.
var T = struct {
	Health, Foe, Spend, Quiet, Power, Answer                  float64
	Weak, Exposed, Fall, RiseHeal, Fury, Legs, Swing, Wounded float64
	Cruel, Hide, HPGrow                                       float64
}{
	Health: 100, Foe: 100, Spend: 0.16, Quiet: 0.08, Power: 22.5, Answer: 25,
	Weak: 1.09, Exposed: 1.12, Fall: 5, RiseHeal: 3, Fury: 0.1, Legs: 0.6, Swing: 4,
	Wounded: 0, Cruel: 2, Hide: 0.05, HPGrow: 1.4,
}

// Rules are what a stronghold's fight does differently (guildfight.js RULESETS, where each is explained).
type Rules struct {
	Text               []string // what the map says about them
	Relic              string   // what taking it gives (trees.go)
	Name               string
	Tier               float64 // its strength is its own, not the distance's
	Pushes             int
	Health             float64
	Grow, Row          int
	Shell, Crack, Mend float64
	Spot               float64 // how much of a blow on a weak spot gets through the shell
	Clear              int
}

// Gate is the first stronghold's rules, the Shut Gate.
const Gate = "gate"

var ground = Rules{Pushes: Pushes, Health: 1, Grow: math.MaxInt32, Row: math.MaxInt32, Spot: 1}

// RuleSets are the strongholds' rules by key.
var RuleSets = map[string]Rules{
	Gate: {Text: []string{
		"A shell closes over the gate before every push.",
		"Three things get through: most of a blow on a weak spot, wounds at the end of a push, and one great blow, which cracks the shell until the next push.",
		"The gate remembers nothing: rows of strikes, and strength that grows from push to push, don't count.",
		"What heals you mends the gate, six times over, until it is beaten.",
		"Bring it down within ten pushes, or it holds. Once beaten, it falls at the end of that push.",
		"Both sides have twice the health. After the fifth push, wounds and barriers are gone.",
	}, Relic: "hinge", Name: "The Shut Gate", Tier: 1.45, Pushes: 10, Health: 2, Grow: 0, Row: 0, Shell: 20, Spot: 0.8, Crack: 20, Mend: 6, Clear: 5},
}

// RulesOf a fight: the ground's, unless the place has its own.
func RulesOf(key string) Rules {
	if r, ok := RuleSets[key]; ok {
		return r
	}
	return ground
}

// Traits of an enemy.
const (
	Relentless = "relentless" // hits more often, and a little harder overall
	Cruel      = "cruel"      // being knocked down hurts far more
	ThickHide  = "hide"       // blows do less, unless a weak spot was found first
)

// Event kinds a session sends.
const (
	Prompt = "prompt" // sets out (opens a push)
	Look   = "look"   // reads, searches
	Strike = "strike" // edits, runs something
	Other  = "other"  // any other tool
	Ally   = "ally"   // starts a subagent
	Quiet  = "quiet"  // thinks without tools
	End    = "end"    // finishes the turn: the last blow
)

// Stats are the guild's numbers the fight reads, by effect name (trees.json "fx").
type Stats map[string]float64

func (s Stats) pct(k string) float64 { return s[k] / 100 }

// Beat is one thing that happened, for the lane and the recap.
type Beat struct {
	B     string  `json:"b"`
	N     float64 `json:"n"`
	Adv   string  `json:"adv,omitempty"`
	Push  int     `json:"push"`
	HP    float64 `json:"hp"`
	Max   float64 `json:"max"`
	Foe   float64 `json:"foe"`
	Down  bool    `json:"down"`
	Marks int     `json:"marks"`
	Shell float64 `json:"shell,omitempty"` // what is left of a stronghold's shell in this push
}

// Fight is one place being fought. It is plain data so it can be stored between events.
// Sessions running at once each fight their own push against the same enemy with the same
// health; the place is decided when the enemy falls or the last push ends.
type Fight struct {
	S                                   Stats   `json:"s"`
	Trait                               string  `json:"trait"`
	Tier                                float64 `json:"tier"`
	Seed                                int64   `json:"seed"`
	Tough, Max, HP, Foe, FoeRaw, FoeMax float64
	Opened, Ended                       int              // pushes begun and finished
	Open                                map[string]*Push `json:"open"` // by adventurer
	N                                   int
	SecondUsed                          bool
	// what lasts from push to push: the barrier, the enemy's wounds, how many pushes had a look in
	// them, and the row of strikes and weak spots some nodes carry over
	Barrier, Wound                float64
	Studied, ChainKept, MarksKept int
	Given                         map[string]int // what is given once a push: the finished pushes when it last was, plus 1
	Result                        string         // "", "won" or "lost"
	Rules                         string         `json:",omitempty"` // a stronghold's (RuleSets), "" on open ground
	// for the line that says why a stronghold was lost: the guild's blows, those the shell took
	// most of, and what the enemy was mended
	Blows, Shut int     `json:",omitempty"`
	Mended      float64 `json:",omitempty"`
	// the same for any lost place: blows a thick hide dulled, and times the guild was knocked down
	Dulled, Downs int  `json:",omitempty"`
	mute          bool // no beats: for playing a place a hundred times (odds.go)
}

// Push is one adventurer's turn at a place.
type Push struct {
	Num            int // which push of the place it is
	Before         int // pushes finished when it began: what grows from push to push counts these, so open or idle sessions add nothing
	Left, Gathered float64
	Marks, Chain   int
	Struck         bool
	Stored         float64
	Down           bool
	Falls          int
	Fury, Owed     float64
	Focus          bool // a quiet spell since the last blow
	// once a push: the first look, quiet spell, blow on a weak spot and help of an ally
	Looked, Quieted, Ambushed, Helped bool
	Rowed                             bool    // the row of strikes raised its barrier
	Ripe                              bool    // a blow was just taken (riposte)
	Fell                              float64 // what the last fall took
	Shell                             float64 `json:",omitempty"` // what is left of the enemy's shell: every push meets its own
}

func roll(seed int64, n int) float64 {
	x := uint32(int32(seed)) ^ uint32(n+1)*0x9e3779b1
	x = (x ^ x>>16) * 0x45d9f3b
	x = (x ^ x>>16) * 0x45d9f3b
	return 0.85 + 0.3*float64(x^x>>16)/(1<<32)
}

// NewFight starts a place: s the guild's stats, trait a trait, tier the enemy's strength (1 = the
// live test's), seed from the place, rules a stronghold's ("" on open ground).
func NewFight(s Stats, trait string, tier float64, seed int64, rules string) *Fight {
	R := RulesOf(rules)
	max := R.Health * math.Max(40, T.Health+s["hp"])
	hp := max
	if s["door"] != 0 {
		hp = max / 2
	}
	foe := R.Health * T.Foe * math.Pow(tier, T.HPGrow)
	return &Fight{S: s, Trait: trait, Tier: tier, Seed: seed, Tough: roll(seed, 99999), Max: max, HP: hp,
		Foe: foe, FoeRaw: foe, FoeMax: foe, Open: map[string]*Push{}, Rules: rules}
}

// Play plays one event of an adventurer (ok false: a failed call) and returns what happened.
func (f *Fight) Play(adv, k string, ok bool) []Beat {
	var beats []Beat
	s, trait := f.S, f.Trait
	R, hard := RulesOf(f.Rules), math.Pow(f.Tier, T.HPGrow)
	p := f.Open[adv]
	beat := func(b string, n float64) {
		if f.mute {
			return
		}
		beats = append(beats, Beat{b, n, adv, p.Num, f.HP, f.Max, f.Foe, p.Down, p.Marks, p.Shell})
	}
	if f.Result != "" {
		return beats
	}
	f.N++
	// the shell stops what doesn't go through it (weak spots and wounds do)
	strikeFoe := func(n float64, last, through bool) {
		if p.Shell > 0 && !through && n > 0 {
			k := math.Min(p.Shell, n)
			p.Shell -= k
			n -= k
		}
		f.FoeRaw -= n
		floor := 2.0
		// once beaten (0), nothing after the last blow (thorns in the answer) stands it up again
		if last || f.Foe == 0 { // the enemy falls only to a push's last blow
			floor = 0
		}
		f.Foe = math.Max(floor, f.FoeRaw)
	}
	hitFoe := func(n float64, last bool) { strikeFoe(n, last, false) }
	// what builds up from push to push, as far as the place lets it count
	before := func() float64 { return float64(min(R.Grow, p.Before)) }
	// what a node gives once a push, the place gets once however many pushes are open at the time
	once := func(what string) bool {
		if f.Given[what] > f.Ended {
			return false
		}
		if f.Given == nil {
			f.Given = map[string]int{}
		}
		f.Given[what] = f.Ended + 1
		return true
	}
	stopped := 0.0 // what the barrier took of the last blow
	isLow := func() bool { return s["door"] != 0 || f.HP < f.Max/2 }
	row := 5 + int(s["chainMax"])
	mark := func(n int) { p.Marks = min(1+int(s["stack"]), p.Marks+n) }
	// rising: getting back up never heals more than three fifths of what the fall took, and feeds nothing else, so a
	// failure can't pay
	heal := func(n float64, rising bool) float64 {
		if n <= 0 || s["berserk"] != 0 || s["ironWill"] != 0 {
			return 0
		}
		if rising {
			n = math.Min(n, 0.6*p.Fell)
		}
		if s["martyr"] != 0 {
			if !rising {
				hitFoe(n*s.pct("martyr"), false)
			}
			return 0
		}
		was, top := f.HP, f.Max
		if s["door"] != 0 {
			top = f.Max / 2
		}
		f.HP = math.Max(was, math.Min(top, was+n))
		got := f.HP - was
		if R.Mend > 0 && !rising && got > 0 && f.FoeRaw > 0 { // an enemy that is beaten stays beaten
			had := f.FoeRaw
			f.FoeRaw = math.Min(f.FoeMax, f.FoeRaw+R.Mend*got)
			f.Foe = math.Max(2, f.FoeRaw)
			f.Mended += f.FoeRaw - had
			beat("mend", f.FoeRaw-had)
		}
		if !rising {
			if s["overheal"] != 0 {
				f.Barrier += n - got
			}
			if s["healHit"] != 0 {
				hitFoe(got*s.pct("healHit"), false)
			}
		}
		return got
	}
	hurt := func(n float64, how string) float64 {
		raw := n
		n *= 1 - math.Min(0.6, s.pct("armour")+s.pct("temper")*before())
		if how == Look || how == Quiet {
			g := s.pct("guard")
			if how == Quiet {
				g += s.pct("still")
			}
			n *= 1 - math.Min(0.6, g)
		}
		if how == End {
			n *= 1 - math.Min(0.6, s.pct("lastGuard"))
		}
		if isLow() {
			n *= 1 - math.Min(0.5, s.pct("low"))
		}
		kept := math.Min(f.Barrier, n)
		f.Barrier -= kept
		n -= kept
		stopped = kept
		if how != "fall" {
			if kept > 0 && f.Barrier <= 0 && s["shatter"] != 0 {
				hitFoe(s["shatter"], false)
				beat("shatter", s["shatter"])
			}
			if s["soak"] != 0 {
				hitFoe(math.Max(0, raw-n)*s.pct("soak"), false)
			}
		}
		f.HP = math.Max(0, f.HP-n)
		if f.HP == 0 && s["second"] != 0 && !f.SecondUsed {
			f.SecondUsed = true
			f.HP = s["second"]
			beat("second", s["second"])
		}
		if f.HP == 0 {
			f.Result = "lost"
		}
		return n
	}
	// a blow and its answer trade at once: the answer meets the enemy halfway through the blow
	mid, hasMid, friend := 0.0, false, false
	// A blow is w times these, each a sum of its own: what the guild is, the weak spot, the strike,
	// the ally, the calm, the riposte, the last blow. Nodes of one kind add up, kinds multiply.
	strike := func(w float64, b string) {
		last := b == "last"
		looked := f.Studied
		if p.Looked {
			looked++
		}
		studied := float64(min(R.Grow, looked))
		sum := s.pct("power") + s.pct("armourBlow")*math.Min(60, math.Max(0, s["armour"]+s["temper"]*before())) +
			s.pct("hpBlow")*math.Max(0, s["hp"])/10 + s.pct("crescendo")*before() + s.pct("study")*studied
		if f.Barrier > 0 {
			sum += s.pct("barrierBlow")
		}
		if isLow() {
			sum += s.pct("lowBlow")
		}
		if f.HP >= 0.8*f.Max {
			sum += s.pct("fullBlow")
		}
		if f.FoeRaw < 0.5*f.FoeMax {
			sum += s.pct("execute")
		}
		if f.SecondUsed {
			sum += s.pct("secondBlow")
		}
		luck := roll(f.Seed, f.N)
		n := w * T.Power * luck * math.Max(0.2, 1+sum)
		marked := p.Marks > 0
		if marked {
			m := 1 + s.pct("mark") + s.pct("volley")*float64(p.Marks-1)
			if !p.Ambushed {
				m += s.pct("ambush")
			}
			m += s.pct("studyMark") * studied
			n *= T.Weak * m
			if last && s["lastMarks"] != 0 {
				n *= 1 + s.pct("lastMarks")*float64(p.Marks)
			}
		}
		if trait == ThickHide {
			if marked {
				n *= 1.05
			} else {
				n *= 1 - T.Hide*(1-math.Min(1, s.pct("hide")))
				if s.pct("hide") < 1 {
					f.Dulled++
				}
			}
		}
		chain := float64(min(row, R.Row, p.Chain))
		if !last {
			friend = b == Ally || s["warband"] != 0 && !p.Struck
			m := 1 + s.pct("strike") + s.pct("chain")*chain
			if !p.Struck {
				m += s.pct("first")
			}
			n *= math.Max(0.2, m)
			if s["hunter"] != 0 && !marked {
				n *= 0.65
			}
			if friend {
				if b == Ally {
					n *= 1 + s.pct("ally")
				} else {
					n *= 1 + s.pct("ally")*0.25
				}
			}
			if s["storm"] != 0 {
				p.Stored += n * 0.5 * 1.5
				n *= 0.5
			}
		}
		if p.Focus && (last || s["keepFocus"] == 0) {
			n *= 1 + s.pct("gather")
			p.Focus = false
		}
		if p.Ripe {
			n *= 1 + s.pct("riposte")
			p.Ripe = false
		}
		if last {
			m := 1 + s.pct("last") + s.pct("chainLast")*chain
			if !p.Struck {
				m += s.pct("peace")
			}
			if p.Falls == 0 {
				m += s.pct("unbroken")
			}
			if f.Wound > 0 {
				m += s.pct("woundHit")
			}
			n = n*math.Max(0.2, m) + p.Stored
			p.Stored = 0
			if s["lastWound"] != 0 {
				deep := 1.0
				if marked {
					deep += s.pct("woundMark")
				}
				f.Wound += n * s.pct("wound") * deep
			}
		} else {
			deep := 1.0
			if marked {
				deep += s.pct("woundMark")
			}
			f.Wound += n * s.pct("wound") * deep
			if b == Ally {
				f.Wound += n * s.pct("allyWound")
			}
			p.Struck = true
			p.Chain++
			if friend && s["allyChain"] != 0 {
				p.Chain += 2
			}
			if marked && s["markChain"] != 0 {
				p.Chain++
			}
			if s["rowBarrier"] != 0 && !p.Rowed && p.Chain >= 3 {
				p.Rowed = true
				if once("row") {
					f.Barrier += s["rowBarrier"]
				}
			}
		}
		// anger is a blow of its own that no node makes bigger: else failing would pay in a strong guild
		n += p.Fury * T.Power * luck
		p.Fury = 0
		if s["bulwark"] != 0 {
			n *= 0.8
		}
		was := math.Max(0, f.FoeRaw)
		if marked {
			p.Marks--
			if last && s["lastMarks"] != 0 {
				p.Marks = 0
			}
		}
		f.Blows++
		if p.Shell > 0 && marked {
			n *= R.Spot
		}
		if p.Shell > 0 && !marked {
			if n >= R.Crack*hard {
				p.Shell = 0
				beat("crack", n)
			} else if p.Shell >= n/2 {
				f.Shut++
			}
		}
		strikeFoe(n, last, marked)
		beat(b, n)
		if last && s["echo"] != 0 {
			e := n * s.pct("echo")
			hitFoe(e, true)
			f.Wound += e * s.pct("echoWound")
			beat("echo", e)
		}
		mid, hasMid = (was+math.Max(0, f.FoeRaw))/2, true
		if marked && !p.Ambushed {
			p.Ambushed = true
			if once("mark") {
				heal(s["markHeal"], false)
			}
		}
		if friend && !last {
			if s["allyMark"] != 0 {
				mark(1)
			}
			if !p.Helped {
				p.Helped = true
				if once("ally") {
					heal(s["allyHeal"], false)
				}
			}
		}
		if last && s["leech"] != 0 {
			heal(n*s.pct("leech"), false)
		}
	}
	answer := func(w float64, how string) {
		n := w * T.Answer * f.Tier * f.Tough * roll(f.Seed, f.N+5000)
		if trait == Relentless {
			n *= 1.1
		}
		if how == Look {
			n *= 1 + (T.Exposed-1)*(1-math.Min(1, s.pct("lookCost")))
		}
		if friend {
			n *= 1 - math.Min(1, s.pct("allyGuard"))*0.5
		}
		foeNow := math.Max(0, f.FoeRaw)
		if hasMid {
			foeNow = mid
		}
		hasMid = false
		n *= T.Wounded + (1-T.Wounded)*foeNow/f.FoeMax/0.6
		if foeNow <= 2 {
			n *= T.Legs
		}
		p.Owed += n
		swing := T.Swing
		if how == End {
			swing = 0.01
		} else if trait == Relentless {
			swing = T.Swing * 0.6
		}
		if p.Owed < swing {
			return
		}
		marked := p.Marks > 0
		n = hurt(p.Owed, how)
		p.Owed = 0
		p.Ripe = true
		if s["calmBlow"] != 0 {
			p.Focus = true
		}
		if s["thorns"] != 0 {
			m, took := 1.0, n
			if marked {
				m += s.pct("thornsMark")
			}
			if s["barrierThorns"] != 0 {
				took += stopped
			}
			t := took * s.pct("thorns") * m
			hitFoe(t, false)
			f.Wound += t * s.pct("thornWound")
		}
		beat("blow", n)
	}

	if p == nil {
		if len(f.Open) >= maxOpen { // a session that never finished its turn gives way
			oldest := ""
			for a, q := range f.Open {
				if oldest == "" || q.Num < f.Open[oldest].Num {
					oldest = a
				}
			}
			delete(f.Open, oldest)
		}
		f.Opened++
		p = &Push{Num: f.Opened, Before: f.Ended, Left: 1, Focus: s["startCalm"] != 0, Shell: R.Shell * hard}
		f.Open[adv] = p
		if s["keepMarks"] != 0 {
			p.Marks = f.MarksKept
		}
		if s["everyMark"] != 0 || s["firstMark"] != 0 && p.Before%2 == 0 {
			mark(1)
		}
		if s["bleedMark"] != 0 && f.Wound > 0 {
			mark(1)
		}
		if s["lowMark"] != 0 && isLow() {
			mark(1)
		}
		if s["chainKeep"] != 0 {
			p.Chain = f.ChainKept
		}
		if s["barrier"] != 0 && once("barrier") {
			if s["keepBarrier"] != 0 {
				f.Barrier += s["barrier"]
			} else {
				f.Barrier = math.Max(f.Barrier, s["barrier"])
			}
		}
		beat("out", 0)
		if p.Shell > 0 {
			beat("shell", p.Shell)
		}
	}
	if k == Prompt {
		return beats
	}

	if !ok {
		sc := math.Pow(0.5, float64(p.Falls))
		p.Falls++
		if s["fallChain"] == 0 {
			p.Chain = 0
		}
		if p.Down {
			beat("stumble", 0)
			return beats
		}
		f.Downs++
		cruel := 1.0
		if trait == Cruel {
			cruel = T.Cruel
		}
		n := T.Fall * f.Tier * sc * cruel * (1 - math.Min(1, s.pct("fallGuard")))
		p.Down = true
		if n > 0 {
			n = hurt(n, "fall")
		} else {
			n = 0
		}
		p.Fell = n
		beat("fall", n)
	} else {
		if p.Down && k != Quiet {
			p.Down = false
			if k != End {
				sc := math.Pow(0.5, float64(p.Falls-1))
				beat("rise", heal((T.RiseHeal+s["rise"])*sc, true))
				// the anger is worth less than the health a fall costs, is only as big as the hurt,
				// and no node adds to it: nodes about falling only give back what a fall takes, so
				// failing on purpose never pays (failcheck.mjs)
				p.Fury = T.Fury * sc * math.Min(1, p.Fell/(T.Fall*f.Tier*sc))
			}
		}
		var w float64
		switch k {
		case End:
			w = p.Left
		case Quiet:
			w = p.Left * T.Quiet
		default:
			w = p.Left * T.Spend
		}
		p.Left -= w
		switch k {
		case Strike, Ally:
			strike(w+p.Gathered, k)
			p.Gathered = 0
			answer(w, k)
		case End:
			// the wounds of the whole place bleed first; only a push's last blow can fell the enemy
			if f.Wound > 0 {
				strikeFoe(f.Wound, false, true)
				beat("bleed", f.Wound)
			}
			strike(w+p.Gathered, "last")
			p.Gathered = 0
			answer(w, k)
		default:
			// looks, quiet spells and other tools gather strength for the next blow
			p.Gathered += w
			if k == Look {
				mark(1)
				if s["chainLook"] == 0 {
					p.Chain = 0
				}
				p.Looked = true
			}
			if k == Quiet {
				if s["chainQuiet"] == 0 {
					p.Chain = 0
				}
				p.Focus = true
				if !p.Quieted {
					p.Quieted = true
					if s["quietMark"] != 0 {
						mark(1)
					}
					if once("quiet") {
						f.Barrier += s["quietBarrier"]
						heal(s["quietHeal"], false)
					}
				}
			}
			beat(k, p.Gathered)
			answer(w, k)
		}
	}
	if f.Result != "" {
		beat("lost", 0)
		f.Open = map[string]*Push{}
		return beats
	}
	if k == End {
		if f.FoeRaw <= 0 { // beaten, even if the guild lies on the ground for the last blow
			f.Foe = 0
		}
		p.Down = false
		delete(f.Open, adv)
		f.ChainKept, f.MarksKept = p.Chain, p.Marks
		if p.Looked {
			f.Studied++
		}
		f.Ended++
		if f.Ended == R.Pushes || f.Foe <= 0 {
			f.Result = "lost"
			if f.Foe <= 0 {
				f.Result = "won"
			}
			beat(f.Result, 0)
			return beats
		}
		if f.Ended == R.Clear {
			f.Wound, f.Barrier = 0, 0
		}
		if r := heal(s["regen"], false); r > 0 {
			beat("rest", r)
		}
		beat("home", 0)
	}
	return beats
}

// Why says in a line or two what decided a lost place; "" for a won one.
func (f *Fight) Why() string {
	if f.Result != "lost" {
		return ""
	}
	left := int(math.Ceil(100 * f.Foe / f.FoeMax))
	why := fmt.Sprintf("Your guild fell in push %d, with %d%% of the enemy's health still to go.", min(f.Ended+1, RulesOf(f.Rules).Pushes), left)
	if f.HP > 0 {
		why = fmt.Sprintf("You ran out of pushes: after %d, the enemy still had %d%% of its health.", f.Ended, left)
	}
	if f.HP <= 0 && left <= 0 {
		why = fmt.Sprintf("Your guild and the enemy fell together in push %d: its answer to your last blow brought your guild down.", min(f.Ended+1, RulesOf(f.Rules).Pushes))
	}
	switch {
	case f.Blows > 0 && f.Shut*2 >= f.Blows:
		why += fmt.Sprintf(" The shell took %d of %d blows.", f.Shut, f.Blows)
	case f.Mended >= 0.2*f.FoeMax:
		why += fmt.Sprintf(" What healed you mended it by %d%% of its health.", int(math.Round(100*f.Mended/f.FoeMax)))
	case f.Rules != "":
	case f.Blows > 0 && f.Dulled*2 >= f.Blows:
		why += fmt.Sprintf(" Its thick hide dulled %d of %d blows: known weak spots get through.", f.Dulled, f.Blows)
	case f.Downs > 1:
		why += fmt.Sprintf(" Your adventurers were knocked down %d times.", f.Downs)
	}
	return why
}

// ShellMost is what a stronghold's shell takes in every push while it is whole (0: no shell).
func (f *Fight) ShellMost() float64 {
	return RulesOf(f.Rules).Shell * math.Pow(f.Tier, T.HPGrow)
}
