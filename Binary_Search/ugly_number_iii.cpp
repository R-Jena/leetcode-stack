/*
{
    "problem_name": "Ugly Number III",
    "category": "Binary Search / Inclusion-Exclusion Principle",
    "time_complexity": "O(log(2 * 10^9)) -> At most 31 binary search iterations with O(1) inclusion-exclusion.",
    "space_complexity": "O(1) -> Strictly 64-bit CPU registers. Absolute zero heap allocations."
}
*/
#include <numeric>
#include <algorithm>

using namespace std;

class Solution {
public:
    int nthUglyNumber(int n, int a, int b, int c) {
        // Cast to 64-bit integers; constraint a * b * c <= 10^18 guarantees no overflow
        long long A = a, B = b, C = c;

        // Precompute pairwise and triple LCMs once before binary search
        long long ab = lcm(A, B);
        long long bc = lcm(B, C);
        long long ac = lcm(A, C);
        long long abc = lcm(ab, C);

        // Tight upper bound: guaranteed <= 2 * 10^9 and <= n * min(a, b, c)
        long long lo = 1;
        long long hi = min(2000000000LL, (long long)n * min({A, B, C}));

        while (lo < hi) {
            long long mid = lo + ((hi - lo) >> 1);

            // Inclusion-Exclusion count of numbers <= mid divisible by a, b, or c
            long long cnt = mid / A + mid / B + mid / C
                          - mid / ab - mid / bc - mid / ac
                          + mid / abc;

            if (cnt < n) {
                lo = mid + 1;
            } else {
                hi = mid;
            }
        }

        return (int)lo;
    }
};
