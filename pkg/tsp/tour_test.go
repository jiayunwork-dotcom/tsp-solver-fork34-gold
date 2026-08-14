package tsp

import "testing"

func TestTourLength_IncludesReturnToStart(t *testing.T) {
	p := &TSPProblem{
		NumCities: 3,
		Cities: []City{
			{ID: 0, X: 0, Y: 0},
			{ID: 1, X: 0, Y: 3},
			{ID: 2, X: 4, Y: 0},
		},
	}
	got := p.TourLength([]int{0, 1, 2})
	if got != 12 {
		t.Fatalf("TourLength(0-1-2)=%v, want 12 (3+5+4)", got)
	}
}
