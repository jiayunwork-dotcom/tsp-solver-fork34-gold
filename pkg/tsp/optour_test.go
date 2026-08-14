package tsp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOptimalTour_ZeroBased(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "opt.tour")
	if err := os.WriteFile(p, []byte("TOUR_SECTION\n1\n2\n3\n-1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadOptimalTour(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{0, 1, 2}
	if len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 2 {
		t.Fatalf("LoadOptimalTour=%v, want %v", got, want)
	}
}
