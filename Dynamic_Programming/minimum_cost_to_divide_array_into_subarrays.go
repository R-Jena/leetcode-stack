/*
	{
	    "problem_name": "Minimum Cost to Divide Array Into Subarrays",
	    "category": "Dynamic Programming / Convex Hull Trick (Vector Lower Hull)",
	    "time_complexity": "O(N) -> Single pass maintaining a monotonic lower convex hull queue with amortized O(1) pops.",
	    "space_complexity": "O(N) -> Stores lower hull candidate points (preCost[j], dp[j]) in slice q."
	}
*/
package main

// vec represents a 2D point (prefixCost, dp) on the lower convex hull, or a query/direction vector.
type vec struct{ x, y int }

// sub returns the displacement vector from b to a.
func (a vec) sub(b vec) vec { return vec{a.x - b.x, a.y - b.y} }

// det returns the 2D cross product (a x b) used to test turn orientation.
// Assumes 64-bit int architecture so intermediate products fit within ~1e18.
func (a vec) det(b vec) int { return a.x*b.y - a.y*b.x }

// dot returns the dot product (a . b), evaluating dp[j] - (sumNum + k) * preCost[j].
func (a vec) dot(b vec) int { return a.x*b.x + a.y*b.y }

func minimumCost(nums, cost []int, k int) int64 {
	// Precompute total cost for the suffix cost-shifting term: k * totalCost
	totalCost := 0
	for _, c := range cost {
		totalCost += c
	}

	// Lower convex hull queue of prior states (preCost[j], dp[j]), seeded with base state (0, 0)
	q := []vec{{}}
	sumNum, sumCost := 0, 0

	for i, x := range nums {
		sumNum += x
		sumCost += cost[i]

		// Query vector p = (-(sumNum + k), 1); dot(p, q[j]) = dp[j] - preCost[j] * (sumNum + k).
		// Since sumNum + k strictly increases (nums[i] >= 1), dominated front points stay suboptimal.
		p := vec{-sumNum - k, 1}
		for len(q) > 1 && p.dot(q[0]) >= p.dot(q[1]) {
			q = q[1:]
		}

		// Compute dp[i+1] from the optimal front state q[0] and construct hull point (sumCost, dp[i+1])
		p = vec{sumCost, p.dot(q[0]) + sumNum*sumCost + k*totalCost}

		// Maintain a strictly convex lower hull (strictly increasing slopes):
		// pop the last point if the turn (q[n-2] -> q[n-1] -> p) is collinear or clockwise (det <= 0)
		for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(p.sub(q[len(q)-1])) <= 0 {
			q = q[:len(q)-1]
		}
		q = append(q, p)
	}

	// The newest DP state dp[n] is appended last, so it resides at the tail of q
	return int64(q[len(q)-1].y)
}
