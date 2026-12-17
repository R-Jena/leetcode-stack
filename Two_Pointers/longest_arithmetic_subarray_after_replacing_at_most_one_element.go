/*
	{
	    "problem_name": "Longest Arithmetic Subarray After Replacing at Most One Element",
	    "category": "Two Pointers / Single-Pass Run Tracking",
	    "time_complexity": "O(N) -> Single linear pass tracking maximal arithmetic runs and 1-replacement bridges.",
	    "space_complexity": "O(1) -> Constant scalar variables with rolling run-length history (p1, p2, p3). Zero allocations."
	}
*/
package main

func longestArithmetic(nums []int) int {
	// best: max valid subarray length found so far
	// diff: common difference of the active arithmetic run
	// extra: elements gainable on the left via replacing nums[l-1] (default 1 for single-element extension)
	best, diff, extra := 2, 0, 1

	// l, r: boundaries of the active arithmetic run
	// p1, p2, p3: lengths of the arithmetic runs ending at r-1, r-2, and r-3 respectively
	for l, r, p1, p2, p3 := 0, 1, 1, 0, 0; r < len(nums); r++ {
		if x := nums[r] - nums[r-1]; x != diff {
			// Start a new arithmetic run at l = r-1 with the new common difference
			diff, l, extra = x, r-1, 1

			// Left bridge: check if replacing nums[l-1] connects nums[l-2] into this new run
			if l >= 2 && nums[l]-nums[l-2] == 2*diff {
				extra = 2 // Include nums[l-2] and the replaced nums[l-1]

				// If the run ending at l-2 (i.e., r-3) shares the same difference, attach its full length (p3)
				if l >= 3 && nums[l-2]-nums[l-3] == diff {
					extra = p3 + 1
				}
			}
		}

		// Extend the active run length with the available left-side bonus (or +1 adjacent replacement)
		curr := r - l + 1
		best = max(best, curr+extra)

		// Right bridge: check if replacing nums[r-1] extends the run ending at r-2 (length p2) to include nums[r]
		// Since best >= 3 after r = 1, p2+2 > best implies p2 >= 2 and implicitly keeps r-3 >= 0 in bounds
		if p2+2 > best && nums[r]-nums[r-2] == 2*(nums[r-2]-nums[r-3]) {
			best = p2 + 2
		}

		// Shift rolling run-length history forward by one index
		p1, p2, p3 = curr, p1, p2
	}

	// Cap at len(nums) in case extra = 1 over-counted an array that is already arithmetic
	return min(best, len(nums))
}
