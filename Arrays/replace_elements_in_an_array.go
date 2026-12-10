/*
{
    "problem_name": "Replace Elements in an Array",
    "category": "Arrays / Direct-Address Table",
    "time_complexity": "O(N + M) -> Single pass to index values and single pass to apply operations in O(1) each.",
    "space_complexity": "O(V) -> Static BSS int32 array (4MB) reused across calls. Zero heap allocations or memset overhead."
}
*/
package main

// Package-level BSS direct-address table mapping value -> index in nums.
// Guaranteed existence of operations[i][0] ensures stale entries from prior test cases are never read.
var pos [1000001]int32

func arrayChange(nums []int, operations [][]int) []int {
	// Record initial value-to-index mapping
	for i, v := range nums {
		pos[v] = int32(i)
	}

	// Apply replacements in-place via O(1) direct array indexing
	for _, op := range operations {
		oldVal, newVal := op[0], op[1]
		idx := pos[oldVal]
		nums[idx] = newVal
		pos[newVal] = idx
	}

	return nums
}
