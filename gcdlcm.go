package main

import (
	"errors"
	"fmt"
	"math"
)

// ErrNoValues reports an empty argument list.
var ErrNoValues = errors.New("at least one integer is required")

// Result holds both answers for one list of integers.
type Result struct {
	GCD int64 `json:"gcd"`
	LCM int64 `json:"lcm"`
}

// Abs returns the absolute value of v.
func Abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// GCD returns the greatest common divisor of a and b.
func GCD(a, b int64) int64 {
	a, b = Abs(a), Abs(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns the least common multiple of a and b.
// It reports an error when the product would overflow an int64.
func LCM(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	g := GCD(a, b)
	return mulChecked(Abs(a)/g, Abs(b))
}

// mulChecked multiplies two non-negative values, reporting overflow.
func mulChecked(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	if a > math.MaxInt64/b {
		return 0, fmt.Errorf("%d * %d overflows int64", a, b)
	}
	return a * b, nil
}

// Solve folds GCD and LCM over values from left to right.
func Solve(values []int64) (Result, error) {
	if len(values) == 0 {
		return Result{}, ErrNoValues
	}
	g := Abs(values[0])
	l := Abs(values[0])
	for _, v := range values[1:] {
		g = GCD(g, v)
		next, err := LCM(l, v)
		if err != nil {
			return Result{}, fmt.Errorf("lcm near %d: %w", v, err)
		}
		l = next
	}
	return Result{GCD: g, LCM: l}, nil
}
