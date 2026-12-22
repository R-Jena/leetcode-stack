/*
{
    "problem_name": "Minimum Deletions for At Most K Distinct Characters",
    "category": "Greedy / Counting Sort",
    "time_complexity": "O(N + Sigma) -> Single pass over s plus fixed 26-letter frequency bucketing (zero comparison sorting).",
    "space_complexity": "O(1) -> Fixed stack-allocated [26]uint8 and [17]uint8 buffers (43 bytes total). Zero heap allocations."
}
*/
package main

func minDeletion(s string, k int) int {
	n := len(s)
	// Number of distinct characters cannot exceed string length
	if n <= k {
		return 0
	}

	// Count character frequencies and distinct characters on the stack
	var freq [26]uint8
	distinct := 0
	for i := 0; i < n; i++ {
		idx := s[i] - 'a'
		if freq[idx] == 0 {
			distinct++
		}
		freq[idx]++
	}

	need := distinct - k
	if need <= 0 {
		return 0
	}

	// Bucket frequencies (max possible frequency is 16); buckets[0] collects unused letters branchlessly
	var buckets [17]uint8
	for _, f := range freq {
		buckets[f]++
	}

	// Greedily delete the smallest-frequency distinct characters until at most k remain
	deletions := 0
	for f := 1; need > 0; f++ {
		if c := int(buckets[f]); c > 0 {
			if c >= need {
				return deletions + need*f
			}
			deletions += c * f
			need -= c
		}
	}

	return deletions
}
