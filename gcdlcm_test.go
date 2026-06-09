package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestGCD(t *testing.T) {
	cases := []struct {
		a    int64
		b    int64
		want int64
	}{
		{12, 18, 6},
		{0, 5, 5},
		{-24, 36, 12},
		{7, 13, 1},
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := GCD(c.a, c.b); got != c.want {
			t.Errorf("GCD(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLCM(t *testing.T) {
	cases := []struct {
		a    int64
		b    int64
		want int64
	}{
		{12, 18, 36},
		{7, 13, 91},
		{0, 5, 0},
		{-4, 6, 12},
	}
	for _, c := range cases {
		got, err := LCM(c.a, c.b)
		if err != nil {
			t.Fatalf("LCM(%d, %d) returned error: %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("LCM(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLCMOverflow(t *testing.T) {
	if _, err := LCM(math.MaxInt64, 2); err == nil {
		t.Fatal("expected overflow error, got nil")
	}
}

func TestSolve(t *testing.T) {
	got, err := Solve([]int64{12, 18, 24})
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}
	if got.GCD != 6 || got.LCM != 72 {
		t.Errorf("Solve = %+v, want gcd 6 lcm 72", got)
	}
	if _, err := Solve(nil); err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestRunPlain(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"12", "18", "24"}, &out, &errOut); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	want := "gcd: 6\nlcm: 72\n"
	if out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}

func TestRunJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"-json", "7", "13"}, &out, &errOut); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(out.String(), "\"lcm\":91") {
		t.Errorf("output = %q, want lcm 91", out.String())
	}
}

func TestRunBadInput(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"12", "x"}, &out, &errOut); err == nil {
		t.Fatal("expected error for non-numeric argument")
	}
}
