/*
{
    "problem_name": "Valid Arrangement of Pairs",
    "category": "Graphs / Eulerian Path (Hierholzer's Algorithm)",
    "time_complexity": "O(E) -> Single linear pass to build flat graph + iterative Hierholzer traversal.",
    "space_complexity": "O(E) -> Flat forward-star edge array and zero-copy reuse of input pair slices."
}
*/
package main

func validArrangement(pairs [][]int) [][]int {
	n := len(pairs)

	// Flat forward-star adjacency list using 1-based edge indices (0 = no edge)
	head := make(map[int]int, n)
	next := make([]int, n+1)
	deg := make(map[int]int, n) // outDegree - inDegree

	for i, p := range pairs {
		u, v := p[0], p[1]
		e := i + 1
		next[e] = head[u]
		head[u] = e
		deg[u]++
		deg[v]--
	}

	// Eulerian path starts at the unique node with outDegree - inDegree == 1 (or any node for a circuit)
	start := pairs[0][0]
	for u, d := range deg {
		if d == 1 {
			start = u
			break
		}
	}

	// Pre-allocated stacks for iterative Hierholzer's algorithm (avoids recursion overhead)
	nodeStack := make([]int, 0, n+1)
	edgeStack := make([]int, 0, n+1)
	nodeStack = append(nodeStack, start)
	edgeStack = append(edgeStack, 0)

	res := make([][]int, n)
	idx := n - 1

	for len(nodeStack) > 0 {
		u := nodeStack[len(nodeStack)-1]
		if e := head[u]; e != 0 {
			// Consume outgoing edge and advance
			head[u] = next[e]
			nodeStack = append(nodeStack, pairs[e-1][1])
			edgeStack = append(edgeStack, e)
		} else {
			// Dead end reached; backtrack and record edge in reverse order
			e := edgeStack[len(edgeStack)-1]
			nodeStack = nodeStack[:len(nodeStack)-1]
			edgeStack = edgeStack[:len(edgeStack)-1]
			if e != 0 {
				// Zero-copy reuse of the original input slice
				res[idx] = pairs[e-1]
				idx--
			}
		}
	}

	return res
}
