/*
{
    "problem_name": "Second Largest Digit in a String",
    "category": "Strings / 10-Bit Register Bitmask",
    "time_complexity": "O(N) -> Single byte scan with O(1) short-circuit on {'8', '9'}, followed by two hardware BSR/LZCNT ops.",
    "space_complexity": "O(1) -> Single uint16 register bitmask. Zero heap allocations and zero sorting."
}
*/
package main

import "math/bits"

func secondHighest(s string) int {
	var mask uint16

	// Unsigned subtraction checks ASCII digits ['0'..'9'] in a single comparison.
	for i := 0; i < len(s); i++ {
		if d := s[i] - '0'; d <= 9 {
			mask |= 1 << d
			// For bits 0..9, mask >= 0x300 iff both bit 8 and bit 9 are set.
			if mask >= 0x300 {
				return 8
			}
		}
	}

	// Fewer than two distinct digits seen (covers both 0-bit and single-bit masks).
	if mask&(mask-1) == 0 {
		return -1
	}

	// Clear the highest set bit, then return the index of the remaining highest bit.
	mask &^= 1 << uint(bits.Len16(mask)-1)
	return bits.Len16(mask) - 1
}
