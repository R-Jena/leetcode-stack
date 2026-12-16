/*
	{
	    "problem_name": "Longest Non-Decreasing Subarray After Replacing at Most One Element",
	    "category": "Dynamic Programming / 3-Register State Machine",
	    "time_complexity": "O(N) -> Single linear pass with Go Bounds Check Elimination (BCE).",
	    "space_complexity": "O(1) -> Strictly three integer registers. Zero prefix/suffix slices or heap allocations."
	}
*/
package main

func longestSubarray(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return n
	}

	// Go BCE hint: eliminate bounds checks inside the loop
	_ = nums[n-1]

	// Base state at index 1
	dp0 := 1
	if nums[1] >= nums[0] {
		dp0 = 2
	}
	dp1Curr := 2 // Replace nums[1] with nums[0]
	dp1Prev := 2 // Replace nums[0] with nums[1]
	ans := 2

	for i := 2; i < n; i++ {
		cur, prev, prev2 := nums[i], nums[i-1], nums[i-2]

		// 1. Subarray ending at i with 0 replacements
		newDp0 := 1
		if cur >= prev {
			newDp0 = dp0 + 1
		}

		// 2. Subarray ending at i where nums[i] itself is replaced with nums[i-1]
		newDp1Curr := dp0 + 1

		// 3. Subarray ending at i where the single replacement occurred strictly before i
		// Minimum is always 2 (by replacing nums[i-1] with nums[i])
		newDp1Prev := 2
		if cur >= prev && dp1Prev+1 > newDp1Prev {
			newDp1Prev = dp1Prev + 1
		}
		if cur >= prev2 && dp1Curr+1 > newDp1Prev {
			newDp1Prev = dp1Curr + 1
		}

		dp0, dp1Curr, dp1Prev = newDp0, newDp1Curr, newDp1Prev

		if dp1Curr > ans {
			ans = dp1Curr
		}
		if dp1Prev > ans {
			ans = dp1Prev
		}
	}

	return ans
}
