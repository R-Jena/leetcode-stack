/*
{
    "problem_name": "Minimum Average Difference",
    "category": "Prefix Sum / Running Sum",
    "time_complexity": "O(N) -> Two linear passes with immediate early exit if average difference hits 0.",
    "space_complexity": "O(1) -> Strictly register variables (int64). Zero heap allocations."
}
*/
package main

func minimumAverageDifference(nums []int) int {
	n := len(nums)
	var total int64
	for _, v := range nums {
		total += int64(v)
	}

	var leftSum int64
	minDiff := int64(1<<63 - 1)
	ans := 0

	for i, v := range nums {
		leftSum += int64(v)
		leftAvg := leftSum / int64(i+1)

		var rightAvg int64
		if i < n-1 {
			rightAvg = (total - leftSum) / int64(n-1-i)
		}

		diff := leftAvg - rightAvg
		if diff < 0 {
			diff = -diff
		}

		if diff < minDiff {
			minDiff = diff
			ans = i
			// Absolute difference cannot be smaller than 0; early exit guarantees smallest index
			if minDiff == 0 {
				return ans
			}
		}
	}

	return ans
}
