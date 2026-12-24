/*
	{
	    "problem_name": "Bulb Switcher",
	    "category": "Math / Number Theory",
	    "time_complexity": "O(1) -> Compiles to a single hardware square-root instruction (SQRTSD).",
	    "space_complexity": "O(1) -> Register-only scalar arithmetic. Zero heap allocations."
	}
*/
package main

import "math"

func bulbSwitch(n int) int {
	// A bulb at position k ends up ON iff it is toggled an odd number of times,
	// which occurs iff k has an odd number of divisors (i.e., k is a perfect square).
	// The count of perfect squares in [1, n] is floor(sqrt(n)).
	// IEEE-754 float64 (53-bit significand) guarantees exact truncation for all n <= 10^9.
	return int(math.Sqrt(float64(n)))
}
