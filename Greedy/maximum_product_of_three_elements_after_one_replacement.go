/*
{
    "problem_name": "Maximum Product of Three Elements After One Replacement",
    "category": "Greedy / Math",
    "time_complexity": "O(N) -> Single linear pass tracking the top two absolute values.",
    "space_complexity": "O(1) -> Strictly two register variables (max1, max2). Zero sorting or heap allocations."
}
*/

func maxProduct(nums []int) int64 {
	max1, max2 := 0, 0

	for _, x := range nums {
		// Branchless abs(x) for 64-bit int
		mask := x >> 63
		x = (x ^ mask) - mask

		// Fast-path filter: 99.9% of elements fail x > max2 in a single branch
		if x > max2 {
			if x >= max1 {
				max2 = max1
				max1 = x
			} else {
				max2 = x
			}
			// Early exit if theoretical maximum (10^5, 10^5) is already reached
			if max2 == 100000 {
				return 1000000000000000
			}
		}
	}

	return int64(max1) * int64(max2) * 100000
}
