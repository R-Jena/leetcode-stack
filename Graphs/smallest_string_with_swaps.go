/*
{
    "problem_name": "Smallest String With Swaps",
    "category": "Graphs / DSU & Linear Counting Sort",
    "time_complexity": "O(P * alpha(N) + N) -> Path-compressed DSU + O(N) counting sort replacing O(N log N) sorting.",
    "space_complexity": "O(N) -> Flat contiguous slices only. Zero hash maps or slice-of-slices GC overhead."
}
*/
package main

func smallestStringWithSwaps(s string, pairs [][]int) string {
	if len(pairs) == 0 {
		return s
	}

	n := len(s)
	// Single-array DSU: parent[i] < 0 indicates a root with component size = -parent[i]
	parent := make([]int, n)
	for i := range parent {
		parent[i] = -1
	}

	find := func(x int) int {
		root := x
		for parent[root] >= 0 {
			root = parent[root]
		}
		for parent[x] >= 0 {
			next := parent[x]
			parent[x] = root
			x = next
		}
		return root
	}

	// Pass 1: Union all swappable index pairs by size
	for _, p := range pairs {
		ru, rv := find(p[0]), find(p[1])
		if ru != rv {
			if parent[ru] > parent[rv] {
				ru, rv = rv, ru
			}
			parent[ru] += parent[rv]
			parent[rv] = ru
		}
	}

	// Pass 2: Assign compact IDs only to components of size >= 2
	compID := make([]int, n)
	numComps := 0
	for i := 0; i < n; i++ {
		if parent[i] < -1 {
			compID[i] = numComps
			numComps++
		} else {
			compID[i] = -1
		}
	}

	// Flat contiguous frequency matrix and character pointers for each multi-node component
	counts := make([][26]int, numComps)
	ptrs := make([]int, numComps)
	roots := make([]int, n)

	// Pass 3: Cache root per index and populate character frequencies
	for i := 0; i < n; i++ {
		r := find(i)
		roots[i] = r
		if cid := compID[r]; cid != -1 {
			counts[cid][s[i]-'a']++
		}
	}

	// Pass 4: Reconstruct lexicographically smallest string in O(N)
	res := make([]byte, n)
	for i := 0; i < n; i++ {
		cid := compID[roots[i]]
		if cid == -1 {
			// Singleton component; character stays in place
			res[i] = s[i]
			continue
		}
		p := ptrs[cid]
		for counts[cid][p] == 0 {
			p++
		}
		counts[cid][p]--
		ptrs[cid] = p
		res[i] = byte('a' + p)
	}

	return string(res)
}
