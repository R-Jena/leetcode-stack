/*
{
    "problem_name": "Toggle Light Bulbs",
    "category": "Bit Manipulation / 128-Bit Register Bitset",
    "time_complexity": "O(N + K) -> Single pass to XOR-toggle bits plus O(K) hardware TZCNT extraction of the K lit bulbs (zero sorting).",
    "space_complexity": "O(1) -> Fixed 16-byte stack bitset ([2]uint64) and zero-allocation reuse of the input slice backing array."
}
*/
package main

import "math/bits"

func toggleLightBulbs(bulbs []int) []int {
	// 128-bit stack bitset: mask[0] tracks bulbs 1..63, mask[1] tracks bulbs 64..100.
	var mask [2]uint64
	for _, b := range bulbs {
		// Masking index with &1 proves bounds [0, 1] for Go BCE and avoids branching.
		mask[(uint(b)>>6)&1] ^= 1 << (uint(b) & 63)
	}

	// Each lit bulb appeared at least once in bulbs, so len(result) <= len(bulbs) <= cap(bulbs).
	// Reusing bulbs[:0] guarantees zero heap allocations.
	res := bulbs[:0]

	// Extract lit bits from LSB to MSB via hardware TZCNT; output is inherently sorted.
	for m := mask[0]; m != 0; m &= m - 1 {
		res = append(res, bits.TrailingZeros64(m))
	}
	for m := mask[1]; m != 0; m &= m - 1 {
		res = append(res, 64+bits.TrailingZeros64(m))
	}

	return res
}
