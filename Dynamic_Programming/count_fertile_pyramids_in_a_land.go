/*
	{
	    "problem_name": "Count Fertile Pyramids in a Land",
	    "category": "Dynamic Programming / In-Place Grid DP",
	    "time_complexity": "O(M * N) -> Two in-place passes with Go Bounds Check Elimination (BCE).",
	    "space_complexity": "O(1) -> Strictly in-place mutation of input grid. Absolute zero extra memory."
	}
*/
package main

func countPyramids(grid [][]int) int {
	m := len(grid)
	n := len(grid[0])
	if m < 2 || n < 3 {
		return 0
	}

	ans := 0

	// Pass 1: Upright pyramids (bottom-to-top, in-place)
	for r := m - 2; r >= 0; r-- {
		row := grid[r]
		below := grid[r+1]
		// Go BCE hints: eliminate bounds checks inside the inner loop
		_ = row[n-1]
		_ = below[n-1]

		for c := 1; c < n-1; c++ {
			if row[c] != 0 && below[c] != 0 {
				mn := below[c-1]
				if below[c+1] < mn {
					mn = below[c+1]
				}
				row[c] = mn + 1
				ans += mn
			}
		}
	}

	// Normalize top row back to binary (0 or 1) before inverse pass
	top := grid[0]
	_ = top[n-1]
	for c := 1; c < n-1; c++ {
		if top[c] > 1 {
			top[c] = 1
		}
	}

	// Pass 2: Inverse pyramids (top-to-bottom, in-place)
	for r := 1; r < m; r++ {
		row := grid[r]
		above := grid[r-1]
		_ = row[n-1]
		_ = above[n-1]

		for c := 1; c < n-1; c++ {
			if row[c] != 0 {
				if above[c] != 0 {
					mn := above[c-1]
					if above[c+1] < mn {
						mn = above[c+1]
					}
					row[c] = mn + 1
					ans += mn
				} else {
					row[c] = 1
				}
			}
		}
	}

	return ans
}
