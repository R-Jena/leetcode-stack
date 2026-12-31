/*
	{
	    "problem_name": "Find Center of Star Graph",
	    "category": "Graphs / O(1) Star-Invariant Intersection",
	    "time_complexity": "O(1) -> At most two integer comparisons across the first two edges; ignores remaining N-3 edges.",
	    "space_complexity": "O(1) -> Register-only slice header and scalar loads with BCE. Zero heap allocations."
	}
*/
package main

func findCenter(edges [][]int) int {
	// Reverse-index loading allows Go's compiler to eliminate redundant bounds checks (BCE)
	e1 := edges[1]
	e0 := edges[0]
	v1 := e1[1]

	// Every edge in a star graph contains the center node, so the unique vertex
	// shared between edges[0] and edges[1] is guaranteed to be the center.
	if u := e0[0]; u == e1[0] || u == v1 {
		return u
	}
	return e0[1]
}
