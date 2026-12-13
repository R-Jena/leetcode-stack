/*
{
    "problem_name": "Replace All Digits with Characters",
    "category": "Strings / In-Place Byte Manipulation",
    "time_complexity": "O(N) -> Single pass stepping by 2 over odd indices only.",
    "space_complexity": "O(1) -> Fixed [100]byte stack buffer. Zero intermediate heap allocations."
}
*/
package main

func replaceDigits(s string) string {
	n := len(s)
	// Stack-allocated buffer eliminates intermediate []byte heap allocation
	var buf [100]byte
	copy(buf[:], s)

	// Step by 2 to process only odd indices directly via ASCII arithmetic
	for i := 1; i < n; i += 2 {
		buf[i] = buf[i-1] + buf[i] - '0'
	}

	return string(buf[:n])
}
