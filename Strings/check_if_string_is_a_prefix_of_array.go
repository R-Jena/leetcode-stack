/*
	{
	    "problem_name": "Check If String Is a Prefix of Array",
	    "category": "Strings / Zero-Allocation Prefix Matching",
	    "time_complexity": "O(N) -> Linear in len(s); exits immediately on first mismatch or full match.",
	    "space_complexity": "O(1) -> Reuses input string backing memory via header reslicing. Zero heap allocations."
	}
*/
package main

func isPrefixString(s string, words []string) bool {
	for _, w := range words {
		wl := len(w)

		// Fail fast if remaining string is shorter than w (prevents partial-word matches)
		// or if the next slice does not exactly match w.
		if len(s) < wl || s[:wl] != w {
			return false
		}

		// Advance the string header (pointer and length) without copying bytes
		s = s[wl:]
		if len(s) == 0 {
			return true
		}
	}

	// Exhausted words before matching the entire string s
	return false
}
