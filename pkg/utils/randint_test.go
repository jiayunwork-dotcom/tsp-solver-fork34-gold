package utils

import "testing"

func TestRandInt_IncludesMax(t *testing.T) {
	SetSeed(1)
	sawMax := false
	for i := 0; i < 200; i++ {
		n := RandInt(0, 1)
		if n == 1 {
			sawMax = true
			break
		}
		if n < 0 || n > 1 {
			t.Fatalf("RandInt(0,1)=%d out of range", n)
		}
	}
	if !sawMax {
		t.Fatal("RandInt(0,1) never returned 1")
	}
}
