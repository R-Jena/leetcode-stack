"""
{
    "problem_name": "First Bad Version",
    "category": "Binary Search / Monotonic Predicate Lower Bound",
    "time_complexity": "O(log N) -> At most ceil(log2(N)) API calls (<= 31 for N <= 2^31 - 1); 0 calls when N == 1.",
    "space_complexity": "O(1) -> Scalar register-equivalent locals only. Zero heap allocations."
}
"""

# The isBadVersion API is already defined for you.
# def isBadVersion(version: int) -> bool:

class Solution:
    def firstBadVersion(self, n: int) -> int:
        lo, hi = 0, n - 1
        ans = n

        while lo <= hi:
            mid = (lo + hi) // 2
            if isBadVersion(mid):
                ans = mid
                hi = mid - 1
            else:
                lo = mid + 1

        return ans
