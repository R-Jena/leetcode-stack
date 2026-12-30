/*
{
    "problem_name": "Kth Distinct String in an Array",
    "category": "Hashing / Generation-Packed Open Addressing",
    "time_complexity": "O(N * L) -> Single pass with 25-bit integer packing (L <= 5) and O(1) slot-cached lookup on pass 2 (early exit if distinct < k).",
    "space_complexity": "O(1) -> Static 10KB BSS buffers ([2048]uint32 table + [1000]uint16 slot cache). Zero heap allocations and amortized zero clearing."
}
*/
package main

const (
	tableSize = 2048
	tableMask = tableSize - 1
	dupFlag   = uint32(1) << 25 // Bit 25 marks strings seen >= 2 times
	genShift  = 26              // Bits 26..31 hold generation tag (1..63)
	maxGen    = 63
)

// Package-level BSS buffers (10KB total, L1 cache resident) reused across calls.
var (
	table [tableSize]uint32
	slots [1000]uint16
	gen   uint32
)

func kthDistinct(arr []string, k int) string {
	n := len(arr)
	if k > n || n == 0 {
		return ""
	}

	// BCE hints for hot loops
	_ = arr[n-1]
	_ = slots[n-1]

	// Advance 6-bit generation tag; zero-clear BSS table only once every 63 calls
	if gen == maxGen {
		clear(table[:])
		gen = 0
	}
	gen++
	genTag := gen << genShift

	distinct := 0

	// Pass 1: Bijectively pack each 1..5 char lowercase string into 25 bits and insert into open-addressing table
	for i := 0; i < n; i++ {
		s := arr[i]
		var key uint32
		for j := 0; j < len(s); j++ {
			key = (key << 5) | uint32(s[j]-'a'+1)
		}

		keyAndGen := genTag | key
		dupEntry := keyAndGen | dupFlag

		// Fibonacci multiplicative hash mapped to [0, 2047]
		h := (key * 0x9e3779b1) >> 21
		for {
			e := table[h]
			if e < genTag {
				table[h] = keyAndGen
				distinct++
				break
			}
			if e == keyAndGen {
				table[h] = dupEntry
				distinct--
				break
			}
			if e == dupEntry {
				break
			}
			h = (h + 1) & tableMask
		}
		slots[i] = uint16(h)
	}

	// Fail fast without running pass 2 if fewer than k distinct strings exist
	if distinct < k {
		return ""
	}

	// Pass 2: Check cached slot flags directly with zero re-hashing or string reads
	for i := 0; i < n; i++ {
		if table[slots[i]&tableMask]&dupFlag == 0 {
			k--
			if k == 0 {
				return arr[i]
			}
		}
	}

	return ""
}
