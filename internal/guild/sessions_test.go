package guild

import (
	"fmt"
	"testing"
)

// Other sessions that only send a prompt, or never finish their turn, make the guild no stronger:
// the number of sessions gives nothing (guild.md 7).
func TestIdleSessionsGiveNothing(t *testing.T) {
	t.Parallel()
	turn := []string{Prompt, Look, Strike, Strike, Quiet, Strike, End}
	for name, s := range map[string]Stats{
		"grows with every push": {"crescendo": 14, "temper": 4},
		"barriers that add up":  {"barrier": 5, "keepBarrier": 1},
		"no nodes":              {},
		"study":                 {"study": 15, "studyMark": 10},
		"weak spots known":      {"firstMark": 1, "ambush": 40, "lastMarks": 20},
		"once a push": {"quietBarrier": 6, "quietHeal": 6, "allyHeal": 6, "markHeal": 6, "rowBarrier": 6, "warband": 1,
			"firstMark": 1, "chain": 1},
	} {
		wins := func(idle int) (won int) {
			for seed := int64(1); seed <= 4000; seed++ {
				f := NewFight(s, "", 1.12, seed, "")
				for i := range idle {
					f.Play(fmt.Sprint("idle", i), Prompt, true)
				}
				for f.Result == "" {
					for _, k := range turn {
						f.Play("a", k, true)
					}
				}
				if f.Result == "won" {
					won++
				}
			}
			return won
		}
		alone := wins(0)
		for _, n := range []int{2, 5, 12} {
			if got := wins(n); got > alone+100 { // 2.5%: the prompts shift the dice
				t.Errorf("%s: %d of 4000 won alone, %d with %d sessions that only sent a prompt", name, alone, got, n)
			}
		}
	}
	// what is given once a push is given once however many are open
	f := NewFight(Stats{"quietBarrier": 6, "barrier": 5, "keepBarrier": 1}, "", 0.01, 1, "")
	for i := range 15 {
		f.Play(fmt.Sprint(i), Prompt, true)
		f.Play(fmt.Sprint(i), Quiet, true)
	}
	if f.Barrier > 11 {
		t.Errorf("15 open pushes raised a barrier of %v, one raises 11", f.Barrier)
	}
}
