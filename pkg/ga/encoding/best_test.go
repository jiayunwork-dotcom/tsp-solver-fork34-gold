package encoding

import "testing"

func TestPopulationBest_HighestFitness(t *testing.T) {
	pop := Population{
		{Fitness: 0.2},
		{Fitness: 0.9},
		{Fitness: 0.4},
	}
	best := pop.Best()
	if best == nil || best.Fitness != 0.9 {
		got := 0.0
		if best != nil {
			got = best.Fitness
		}
		t.Fatalf("Best().Fitness=%v, want 0.9", got)
	}
}
