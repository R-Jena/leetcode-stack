/*
{
    "problem_name": "Find All Groups of Farmland",
    "category": "Matrices / Read-Only Boundary Scan",
    "time_complexity": "O(M * N) -> Single read-only scan with column-skipping jumps. Zero DFS/BFS overhead.",
    "space_complexity": "O(1) -> Strictly auxiliary register variables (excluding output slice). Zero grid mutations."
}
*/
package main

func findFarmland(land [][]int) [][]int {
	m := len(land)
	n := len(land[0])
	res := make([][]int, 0)

	for r := 0; r < m; r++ {
		row := land[r]
		for c := 0; c < n; c++ {
			if row[c] == 1 && (r == 0 || land[r-1][c] == 0) && (c == 0 || row[c-1] == 0) {
				// Walk right to find the rightmost boundary of this rectangle
				c2 := c
				for c2+1 < n && row[c2+1] == 1 {
					c2++
				}

				// Walk down to find the bottommost boundary of this rectangle
				r2 := r
				for r2+1 < m && land[r2+1][c] == 1 {
					r2++
				}

				res = append(res, []int{r, c, r2, c2})

				// Skip the entire width of this rectangle plus the guaranteed 0-separator
				c = c2 + 1
			}
		}
	}

	return res
}
