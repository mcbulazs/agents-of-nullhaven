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
	Push  int     `json:"push"`
	HP    float64 `json:"hp"`
	Max   float64 `json:"max"`
	Foe   float64 `json:"foe"`
	Down  bool    `json:"down"`
	Marks int     `json:"marks"`
}

// Fight is one place being fought. It is plain data so it can be stored between events.
type Fight struct {
	S                                   Stats   `json:"s"`
	Trait                               string  `json:"trait"`
	Tier                                float64 `json:"tier"`
	Seed                                int64   `json:"seed"`
	Tough, Max, HP, Foe, FoeRaw, FoeMax float64
	Push                                int
	Open                                bool
	Left, Gathered                      float64
	Marks, Chain                        int
	Struck                              bool
	Stored                              float64
	Down                                bool
	Falls                               int
	Fury, Owed                          float64
	N                                   int
	SecondUsed                          bool
	Result                              string // "", "won" or "lost"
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
		Foe: foe, FoeRaw: foe, FoeMax: foe}
}

// Play plays one event (ok false: a failed call) and returns what happened.
func (f *Fight) Play(k string, ok bool) []Beat {
	var beats []Beat
	s, trait := f.S, f.Trait
	beat := func(b string, n float64) {
		beats = append(beats, Beat{b, n, f.Push, f.HP, f.Max, f.Foe, f.Down, f.Marks})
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
		if last && f.Push == Pushes {
			floor = 0
		}
		f.Foe = math.Max(floor, f.FoeRaw)
	}
	// a blow and its answer trade at once: the answer meets the enemy halfway through the blow
	mid, hasMid := 0.0, false
	strike := func(w float64, b string) {
		n := w * T.Power * roll(f.Seed, f.N) * (1 + s.pct("power"))
		marked := f.Marks > 0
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
			n *= 1 + s.pct("strike") + s.pct("chain")*float64(min(5, f.Chain))
			if !f.Struck {
				n *= 1 + s.pct("first")
			}
			if s["hunter"] != 0 && !marked {
				n *= 0.65
			}
			if b == Ally {
				n *= 1 + s.pct("ally")
			}
			if s["storm"] != 0 {
				f.Stored += n * 0.5 * 1.5
				n *= 0.5
			}
			f.Struck = true
			f.Chain++
		}
		if b == "last" {
			n *= 1 + s.pct("last")
			n += f.Stored
			f.Stored = 0
		}
		if s["bulwark"] != 0 {
			n *= 0.8
		}
		if marked {
			f.Marks--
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
		f.Owed += n
		swing := T.Swing
		if how == End {
			swing = 0.01
		} else if trait == Relentless {
			swing = T.Swing * 0.6
		}
		if f.Owed < swing {
			return
		}
		n = hurt(f.Owed, how)
		f.Owed = 0
		if s["thorns"] != 0 {
			hitFoe(n*s.pct("thorns"), false)
		}
		beat("blow", n)
	}

	if !f.Open {
		f.Open, f.Left, f.Gathered, f.Falls, f.Down, f.Marks, f.Fury = true, 1, 0, 0, false, 0, 0
		f.Push++
		f.Chain, f.Struck, f.Stored = 0, false, 0
		beat("out", 0)
	}
	if k == Prompt {
		return beats
	}

	if !ok {
		sc := math.Pow(0.5, float64(f.Falls))
		f.Falls++
		f.Chain = 0
		if f.Down {
			beat("stumble", 0)
			return beats
		}
		cruel := 1.0
		if trait == Cruel {
			cruel = T.Cruel
		}
		n := T.Fall * sc * cruel * (1 - math.Min(1, s.pct("fallGuard")))
		f.Down = true
		if n > 0 {
			n = hurt(n, "fall")
		} else {
			n = 0
		}
		beat("fall", n)
	} else {
		if f.Down && k != Quiet {
			f.Down = false
			if k != End {
				sc := math.Pow(0.5, float64(f.Falls-1))
				beat("rise", heal((T.RiseHeal+s["rise"])*sc))
				f.Fury = (T.Fury + s.pct("grit")) * sc
			}
		}
		var w float64
		switch k {
		case End:
			w = f.Left
		case Quiet:
			w = f.Left * T.Quiet
		default:
			w = f.Left * T.Spend
		}
		f.Left -= w
		switch k {
		case Strike, Ally:
			strike(w+f.Gathered+f.Fury, k)
			f.Gathered, f.Fury = 0, 0
			answer(w, k)
		case End:
			strike(w+f.Gathered+f.Fury, "last")
			f.Gathered = 0
			answer(w, k)
		default:
			// looks, quiet spells and other tools gather strength for the next blow
			if k == Quiet {
				f.Gathered += w * (1 + s.pct("gather"))
			} else {
				f.Gathered += w
			}
			if k == Look {
				f.Marks = min(max(1, int(stackOr1(s["stack"]))), f.Marks+1)
				f.Chain = 0
			}
			if k == Quiet {
				f.Chain = 0
			}
			beat(k, f.Gathered)
			answer(w, k)
		}
	}
	if f.Result != "" {
		f.Open = false
		beat("lost", 0)
		return beats
	}
	if k == End {
		f.Open, f.Down = false, false
		if f.Push == Pushes {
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
