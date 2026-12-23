package guild

import (
	"fmt"
	"hash/fnv"
	"math"
	"sync"
)

// How a place looks for this guild (docs/design/progression-ideas.md 4): the server plays it a
// hundred times with today's guild and a made-up ordinary Claude, and the map says it in a word.

// Odds are the map's words, from the share of those hundred fights that was won.
const (
	Safe     = "safe"
	Even     = "even"
	Risky    = "risky"
	Hopeless = "hopeless"
)

const (
	oddsPlays = 100
	safeFrom  = 0.8
	evenFrom  = 0.5
	riskyFrom = 0.15
)

// OddsWord turns a chance (0 to 1) into the map's word.
func OddsWord(chance float64) string {
	switch {
	case chance >= safeFrom:
		return Safe
	case chance >= evenFrom:
		return Even
	case chance >= riskyFrom:
		return Risky
	}
	return Hopeless
}

type played struct {
	k  string
	ok bool
}

// ordinary is the made-up Claude's turns at a hundred places, the same ones every time, so that a
// place's word changes only when the guild does (guildfight.js turn() and CLAUDES.real).
var ordinary = sync.OnceValue(func() [][]played {
	const look, ally, fail, noTools, quiet = 0.28, 0.02, 0.02, 0.12, 0.15
	most := Pushes
	for _, r := range RuleSets {
		most = max(most, r.Pushes)
	}
	out := make([][]played, oddsPlays)
	for i := range out {
		r := mulberry32(hashN(int64(i), 4242))
		for range most {
			out[i] = append(out[i], played{Prompt, true})
			n := 0
			if r() >= noTools {
				n = max(1, jsRound(math.Exp(1.1+1.25*(r()+r()+r()-1.5)*1.6)))
			} else {
				out[i] = append(out[i], played{Quiet, true})
			}
			for range n {
				if r() < quiet {
					out[i] = append(out[i], played{Quiet, true})
				}
				k, x := Ally, r()
				switch {
				case x < look:
					k = Look
				case x < 1-ally-0.06:
					k = Strike
				case x < 1-ally:
					k = Other
				}
				out[i] = append(out[i], played{k, r() >= fail})
			}
			out[i] = append(out[i], played{End, true})
		}
	}
	return out
})

// The same guild asks about the same few enemies again and again: the answers are kept.
var (
	oddsMu   sync.Mutex
	oddsKept = map[string]float64{}
)

const oddsMost = 20000

// Chance is how often a guild with these numbers beats an enemy, with an ordinary Claude.
func Chance(s Stats, trait string, tier float64, rules string) float64 {
	h := fnv.New64a()
	for _, k := range sortedKeys(s) {
		fmt.Fprintf(h, "%s=%g;", k, s[k])
	}
	key := fmt.Sprintf("%x/%s/%g/%s", h.Sum64(), trait, tier, rules)
	oddsMu.Lock()
	c, ok := oddsKept[key]
	oddsMu.Unlock()
	if ok {
		return c
	}
	won := 0
	for i, events := range ordinary() {
		f := NewFight(s, trait, tier, int64(hashN(int64(i), 99)&0x7fffffff), rules)
		f.mute = true
		for _, e := range events {
			if f.Result != "" {
				break
			}
			f.Play("", e.k, e.ok)
		}
		if f.Result == "won" {
			won++
		}
	}
	c = float64(won) / oddsPlays
	oddsMu.Lock()
	if len(oddsKept) >= oddsMost {
		clear(oddsKept)
	}
	oddsKept[key] = c
	oddsMu.Unlock()
	return c
}

// OddsAt is the word for a place of the map.
func (st *State) OddsAt(w *World, p *Place) string { return OddsWord(st.chance(st.Stats(), w, p)) }

func (st *State) chance(s Stats, w *World, p *Place) float64 {
	rules := w.RulesAt(p)
	return Chance(s, p.Trait, tierAt(p, rules), rules)
}

// tierAt: an enemy is as strong as it stands far out, but a stronghold with rules is as strong as they say.
func tierAt(p *Place, rules string) float64 {
	if rules != "" {
		return RuleSets[rules].Tier
	}
	return TierFor(p.Danger)
}
