// Package guild holds the guild core's rules (docs/design/guild.md, docs/plans/guild-p1.md): the
// fight a place is decided by, the buildings' trees and the endless map. Pure: no database, no
// clock; the same calls always give the same results.
//
// The fight is a port of proto/battle/js/guildfight.js, which stays the reference (and where the
// tuners run) until phase 1 ends; testdata/fight.json holds what the JS played, and the tests
// play the same events here.
package guild

import "math"

// Pushes is how many pushes (finished turns) decide a place.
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
	Weak: 1.09, Exposed: 1.12, Fall: 5, RiseHeal: 3, Fury: 0.35, Legs: 0.6, Swing: 4,
	Wounded: 0, Cruel: 3, Hide: 0.05, HPGrow: 1.4,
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
}

// Fight is one place being fought. It is plain data so it can be stored between events.
// Sessions running at once each fight their own push against the same enemy with the same
// health; the place is decided when the fifth push ends.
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
	Result                              string // "", "won" or "lost"
}

// Push is one adventurer's turn at a place.
type Push struct {
	Num            int // which push of the place it is
	Left, Gathered float64
	Marks, Chain   int
	Struck         bool
	Stored         float64
	Down           bool
	Falls          int
	Fury, Owed     float64
	Focus          bool // a quiet spell since the last blow
}

func roll(seed int64, n int) float64 {
	x := uint32(int32(seed)) ^ uint32(n+1)*0x9e3779b1
	x = (x ^ x>>16) * 0x45d9f3b
	x = (x ^ x>>16) * 0x45d9f3b
	return 0.85 + 0.3*float64(x^x>>16)/(1<<32)
}

// NewFight starts a place: s the guild's stats, trait a trait, tier the enemy's strength (1 = the
// live test's), seed from the place.
func NewFight(s Stats, trait string, tier float64, seed int64) *Fight {
	max := T.Health + s["hp"]
	foe := T.Foe * math.Pow(tier, T.HPGrow)
	return &Fight{S: s, Trait: trait, Tier: tier, Seed: seed, Tough: roll(seed, 99999), Max: max, HP: max,
		Foe: foe, FoeRaw: foe, FoeMax: foe, Open: map[string]*Push{}}
}

// Play plays one event of an adventurer (ok false: a failed call) and returns what happened.
func (f *Fight) Play(adv, k string, ok bool) []Beat {
	var beats []Beat
	s, trait := f.S, f.Trait
	p := f.Open[adv]
	beat := func(b string, n float64) {
		beats = append(beats, Beat{b, n, adv, p.Num, f.HP, f.Max, f.Foe, p.Down, p.Marks})
	}
	if f.Result != "" {
		return beats
	}
	f.N++
	heal := func(n float64) float64 {
		if s["berserk"] != 0 || s["ironWill"] != 0 {
			return 0
		}
		was := f.HP
		f.HP = math.Min(f.Max, f.HP+n)
		return f.HP - was
	}
	hurt := func(n float64, how string) float64 {
		n *= 1 - math.Min(0.8, s.pct("armour"))
		if how == Look || how == Quiet {
			g := s.pct("guard")
			if how == Quiet {
				g += s.pct("still")
			}
			n *= 1 - math.Min(0.8, g)
		}
		if f.HP < 40 {
			n *= 1 - math.Min(0.6, s.pct("low"))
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
	hitFoe := func(n float64, last bool) {
		f.FoeRaw -= n
		floor := 2.0
		// once beaten (0), nothing after the last blow (thorns in the answer) stands it up again
		if last && f.Ended == Pushes-1 || f.Foe == 0 { // the enemy falls only to the last blow of the deciding push
			floor = 0
		}
		f.Foe = math.Max(floor, f.FoeRaw)
	}
	// a blow and its answer trade at once: the answer meets the enemy halfway through the blow
	mid, hasMid := 0.0, false
	strike := func(w float64, b string) {
		n := w * T.Power * roll(f.Seed, f.N) * (1 + s.pct("power"))
		marked := p.Marks > 0
		if marked {
			n *= T.Weak * (1 + s.pct("mark"))
		}
		if trait == ThickHide {
			if marked {
				n *= 1.05
			} else {
				n *= 1 - T.Hide*(1-math.Min(1, s.pct("hide")))
			}
		}
		if b == Strike || b == Ally {
			n *= 1 + s.pct("strike") + s.pct("chain")*float64(min(5, p.Chain))
			if !p.Struck {
				n *= 1 + s.pct("first")
			}
			if s["hunter"] != 0 && !marked {
				n *= 0.65
			}
			if b == Ally {
				n *= 1 + s.pct("ally")
			}
			if s["storm"] != 0 {
				p.Stored += n * 0.5 * 1.5
				n *= 0.5
			}
			p.Struck = true
			p.Chain++
		}
		if p.Focus {
			n *= 1 + s.pct("gather")
			p.Focus = false
		}
		if b == "last" {
			n *= 1 + s.pct("last")
			n += p.Stored
			p.Stored = 0
		}
		if s["bulwark"] != 0 {
			n *= 0.8
		}
		if marked {
			p.Marks--
		}
		was := math.Max(0, f.FoeRaw)
		hitFoe(n, b == "last")
		mid, hasMid = (was+math.Max(0, f.FoeRaw))/2, true
		beat(b, n)
	}
	answer := func(w float64, how string) {
		n := w * T.Answer * f.Tier * f.Tough * roll(f.Seed, f.N+5000)
		if trait == Relentless {
			n *= 1.1
		}
		if how == Look {
			n *= 1 + (T.Exposed-1)*(1-math.Min(1, s.pct("lookCost")))
		}
		if how == Ally {
			n *= 1 - s.pct("allyGuard")*0.5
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
		n = hurt(p.Owed, how)
		p.Owed = 0
		if s["thorns"] != 0 {
			hitFoe(n*s.pct("thorns"), false)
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
		p = &Push{Num: f.Opened, Left: 1}
		f.Open[adv] = p
		beat("out", 0)
	}
	if k == Prompt {
		return beats
	}

	if !ok {
		sc := math.Pow(0.5, float64(p.Falls))
		p.Falls++
		p.Chain = 0
		if p.Down {
			beat("stumble", 0)
			return beats
		}
		cruel := 1.0
		if trait == Cruel {
			cruel = T.Cruel
		}
		n := T.Fall * sc * cruel * (1 - math.Min(1, s.pct("fallGuard")))
		p.Down = true
		if n > 0 {
			n = hurt(n, "fall")
		} else {
			n = 0
		}
		beat("fall", n)
	} else {
		if p.Down && k != Quiet {
			p.Down = false
			if k != End {
				sc := math.Pow(0.5, float64(p.Falls-1))
				beat("rise", heal((T.RiseHeal+s["rise"])*sc))
				p.Fury = (T.Fury + s.pct("grit")) * sc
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
			strike(w+p.Gathered+p.Fury, k)
			p.Gathered, p.Fury = 0, 0
			answer(w, k)
		case End:
			strike(w+p.Gathered+p.Fury, "last")
			p.Gathered = 0
			answer(w, k)
		default:
			// looks, quiet spells and other tools gather strength for the next blow
			p.Gathered += w
			if k == Look {
				p.Marks = min(max(1, int(stackOr1(s["stack"]))), p.Marks+1)
				p.Chain = 0
			}
			if k == Quiet {
				p.Chain, p.Focus = 0, true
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
		p.Down = false
		delete(f.Open, adv)
		f.Ended++
		if f.Ended == Pushes {
			f.Result = "lost"
			if f.Foe <= 0 {
				f.Result = "won"
			}
			beat(f.Result, 0)
			return beats
		}
		if r := heal(s["regen"]); r > 0 {
			beat("rest", r)
		}
		beat("home", 0)
	}
	return beats
}

func stackOr1(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}
