/*
{
    "problem_name": "Smallest Matching Mirror Index",
    "category": "Strings / Linear Scan",
    "time_complexity": "O(N) -> Single linear pass with immediate early exit on the first mirror match.",
    "space_complexity": "O(1) -> Constant space using only a loop index. Zero heap allocations."
}
*/
package main

func firstMatchingIndex(s string) int {
	// Iterate from left to right to guarantee the smallest valid index is found first
	for i := 0; i < len(s); i++ {
		// Check if the character at index i matches its mirror position from the end
		if s[i] == s[len(s)-1-i] {
			return i
		}
	}

	// No index satisfies the mirror equality condition
	return -1
}
