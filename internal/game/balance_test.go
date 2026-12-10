package game

import (
	"fmt"
	"os"
	"sync"
	"testing"
)

// TestBalance plays whole runs with the attentive bot, in parallel.
// INKWELL_BALANCE=1 go test -run Balance -v ./internal/game
func TestBalance(t *testing.T) {
	if os.Getenv("INKWELL_BALANCE") == "" {
		t.Skip("set INKWELL_BALANCE=1")
	}
	const runs = 8
	lines := make([]string, runs)
	won := make([]bool, runs)
	var wg sync.WaitGroup
	for i := range runs {
		wg.Go(func() {
			seed := uint64(i+1) * 7919
			r := NewRun(seed)
			play := Bot
			if os.Getenv("INKWELL_BALANCE") == "human" {
				play = NewHuman(seed).Play
			}
			line := ""
			for r.Phase != Lost && r.Phase != Won {
				start, hp, k := r.Time, r.P.HP, r.Kills
				for j := 0; j < 60*300 && r.Phase == Playing; j++ {
					r.Step(play(r))
				}
				line += fmt.Sprintf(" p%d:%.0fs/%dk/-%.0f", r.Page, r.Time-start, r.Kills-k, hp-r.P.HP)
				if r.Phase == Playing {
					line += " STUCK"
					break
				}
				if r.Phase == Choosing {
					r.Choose(i % len(r.Offer))
				}
			}
			won[i] = r.Phase == Won
			lines[i] = fmt.Sprintf("seed %d: %v page %d score %d |%s", seed, map[Phase]string{Won: "WON", Lost: "lost", Playing: "stuck"}[r.Phase], r.Page, r.Score, line)
			fmt.Fprintln(os.Stderr, lines[i])
		})
	}
	wg.Wait()
	n := 0
	for _, w := range won {
		if w {
			n++
		}
	}
	t.Logf("wins %d of %d", n, runs)
}
