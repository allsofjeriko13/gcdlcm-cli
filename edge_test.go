package main

import "testing"

func TestSolveWithZero(t *testing.T) {
	got, err := Solve([]int64{0, 5, 10})
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}
	if got.GCD != 5 || got.LCM != 0 {
		t.Errorf("Solve = %+v, want gcd 5 lcm 0", got)
	}
}

func TestSolveSingleValue(t *testing.T) {
	got, err := Solve([]int64{-9})
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}
	if got.GCD != 9 || got.LCM != 9 {
		t.Errorf("Solve = %+v, want gcd 9 lcm 9", got)
	}
}
