package guild

import (
	"fmt"
	"hash/fnv"
	"math"
	"sync"
)

// How a place looks for this guild (docs/design/progression-ideas.md 4): the server plays it a
// hundred times with today's guild and a made-up Claude that works like the guild's own of late, and
// the map says it in a word.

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

// Way is how a Claude works: what its actions are, how often one fails, how often a turn has none,
// and how long its turns are next to an ordinary one's (guildfight.js CLAUDES and turn()).
type Way struct {
	Look    float64 `json:"look"`
	Ally    float64 `json:"ally"`
	Other   float64 `json:"other"`
	Fail    float64 `json:"fail"`
	NoTools float64 `json:"noTools"`
	Quiet   float64 `json:"quiet"`
	Size    float64 `json:"size"`
}

// ordinaryWay is CLAUDES.real.
var ordinaryWay = Way{Look: 0.28, Ally: 0.02, Other: 0.06, Fail: 0.02, NoTools: 0.12, Quiet: 0.15, Size: 1}

// Habits count what the guild's sessions do, the old turns fading, so the odds fit the Claude that
// plays. They only change what the map says: no fight looks at them.
type Habits struct {
	Turns   float64 `json:"turns"`
	Empty   float64 `json:"empty"` // turns without tools
	Actions float64 `json:"actions"`
	Looks   float64 `json:"looks"`
	Allies  float64 `json:"allies"`
	Others  float64 `json:"others"`
	Fails   float64 `json:"fails"`
	Quiets  float64 `json:"quiets"`
}

const (
	habitsFade = 0.97 // a turn counts for this much less after each later one: about the last 30 matter
	habitsFrom = 5.0  // the ordinary Claude counts for this many turns, so the first few don't decide it
)

func (h *Habits) add(kind string, ok bool) {
	switch kind {
	case Quiet:
		h.Quiets++
		return
	case Look:
		h.Looks++
	case Ally:
		h.Allies++
	case Other:
		h.Others++
	case Strike:
	default:
		return
	}
	h.Actions++
	if !ok {
		h.Fails++
	}
}

func (h *Habits) endTurn(empty bool) {
	h.Turns++
	if empty {
		h.Empty++
	}
	for _, v := range []*float64{&h.Turns, &h.Empty, &h.Actions, &h.Looks, &h.Allies, &h.Others, &h.Fails, &h.Quiets} {
		*v *= habitsFade
	}
}

// way is what the habits say, in coarse steps, so the map's words don't flicker with every turn.
func (h *Habits) way() Way {
	o, n := ordinaryWay, habitsFrom
	perTurn := ordinaryActions()
	acts := n * (1 - o.NoTools) * perTurn // the ordinary Claude's share of the actions
	turns, actions := h.Turns+n, h.Actions+acts
	step := func(x, by float64) float64 { return math.Round(x/by) * by }
	w := Way{
		Look: step((h.Looks+acts*o.Look)/actions, 0.1), Ally: step((h.Allies+acts*o.Ally)/actions, 0.05),
		Other: step((h.Others+acts*o.Other)/actions, 0.05), Fail: step((h.Fails+acts*o.Fail)/actions, 0.02),
		NoTools: step((h.Empty+n*o.NoTools)/turns, 0.1),
		Quiet:   step(min(0.9, (max(0, h.Quiets-h.Empty)+acts*o.Quiet)/actions), 0.1),
	}
	w.Size = max(0.2, step(actions/max(1, turns-h.Empty-n*o.NoTools)/perTurn, 0.2))
	return w
}

// actionsIn is how many actions a turn with tools has.
func actionsIn(r func() float64, size float64) int {
	return max(1, jsRound(size*math.Exp(1.1+1.25*(r()+r()+r()-1.5)*1.6)))
}

// ordinaryActions is how many that is on average for an ordinary Claude.
var ordinaryActions = sync.OnceValue(func() float64 {
	r, sum := mulberry32(4242), 0
	for range 4000 {
		sum += actionsIn(r, 1)
	}
	return float64(sum) / 4000
})

var (
	turnsMu   sync.Mutex
	turnsKept = map[Way][][]played{}
)

// turnsOf is a Claude's turns at a hundred places, the same ones every time, so that a place's word
// changes only when the guild or its Claude does.
func turnsOf(c Way) [][]played {
	turnsMu.Lock()
	defer turnsMu.Unlock()
	if out := turnsKept[c]; out != nil {
		return out
	}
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
			if r() >= c.NoTools {
				n = actionsIn(r, c.Size)
			} else {
				out[i] = append(out[i], played{Quiet, true})
			}
			for range n {
				if r() < c.Quiet {
					out[i] = append(out[i], played{Quiet, true})
				}
				k, x := Ally, r()
				switch {
				case x < c.Look:
					k = Look
				case x < 1-c.Ally-c.Other:
					k = Strike
				case x < 1-c.Ally:
					k = Other
				}
				out[i] = append(out[i], played{k, r() >= c.Fail})
			}
			out[i] = append(out[i], played{End, true})
		}
	}
	if len(turnsKept) >= 20 {
		clear(turnsKept)
	}
	turnsKept[c] = out
	return out
}

// The same guild asks about the same few enemies again and again: the answers are kept.
var (
	oddsMu   sync.Mutex
	oddsKept = map[string]float64{}
)

const oddsMost = 20000

// Chance is how often a guild with these numbers beats an enemy, with a Claude that works this way.
func Chance(s Stats, c Way, trait string, tier float64, rules string) float64 {
	h := fnv.New64a()
	for _, k := range sortedKeys(s) {
		fmt.Fprintf(h, "%s=%g;", k, s[k])
	}
	key := fmt.Sprintf("%x/%v/%s/%g/%s", h.Sum64(), c, trait, tier, rules)
	oddsMu.Lock()
	kept, ok := oddsKept[key]
	oddsMu.Unlock()
	if ok {
		return kept
	}
	won := 0
	for i, events := range turnsOf(c) {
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
	chance := float64(won) / oddsPlays
	oddsMu.Lock()
	if len(oddsKept) >= oddsMost {
		clear(oddsKept)
	}
	oddsKept[key] = chance
	oddsMu.Unlock()
	return chance
}

// OddsAt is the word for a place of the map.
func (st *State) OddsAt(w *World, p *Place) string { return OddsWord(st.chance(st.Stats(), w, p)) }

func (st *State) chance(s Stats, w *World, p *Place) float64 {
	rules := w.RulesAt(p)
	way := ordinaryWay
	if st.Way != nil {
		way = *st.Way
	}
	return Chance(s, way, p.Trait, tierAt(p, rules), rules)
}

// tierAt: an enemy is as strong as it stands far out, but a stronghold with rules is as strong as they say.
func tierAt(p *Place, rules string) float64 {
	if rules != "" {
		return RuleSets[rules].Tier
	}
	return TierFor(p.Danger)
}
