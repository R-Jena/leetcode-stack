/*
{
    "problem_name": "Sum of Subarray Ranges",
    "category": "Stacks / Dual Monotonic Stack",
    "time_complexity": "O(N) -> Single linear pass; each index is pushed and popped at most once per stack.",
    "space_complexity": "O(N) -> Fixed stack-allocated C-arrays (8KB total, L1 cache resident). Zero heap allocations."
}
*/
#include <vector>

using namespace std;

class Solution {
public:
    long long subArrayRanges(const vector<int>& nums) {
        const int n = nums.size();
        const int* a = nums.data();

        // Uninitialized stack buffers (8KB total); indices are always written before read
        int maxSt[1000], minSt[1000];
        int maxTop = 0, minTop = 0;

        long long ans = 0;

        for (int i = 0; i < n; ++i) {
            const int x = a[i];

            // Monotonic decreasing stack: accumulate +sum(max)
            while (maxTop > 0 && a[maxSt[maxTop - 1]] <= x) {
                const int mid = maxSt[--maxTop];
                const int left = (maxTop == 0) ? -1 : maxSt[maxTop - 1];
                ans += static_cast<long long>(a[mid]) * (mid - left) * (i - mid);
            }
            maxSt[maxTop++] = i;

            // Monotonic increasing stack: accumulate -sum(min)
            while (minTop > 0 && a[minSt[minTop - 1]] >= x) {
                const int mid = minSt[--minTop];
                const int left = (minTop == 0) ? -1 : minSt[minTop - 1];
                ans -= static_cast<long long>(a[mid]) * (mid - left) * (i - mid);
            }
            minSt[minTop++] = i;
        }

        // Flush remaining elements whose right boundary extends to n
        while (maxTop > 0) {
            const int mid = maxSt[--maxTop];
            const int left = (maxTop == 0) ? -1 : maxSt[maxTop - 1];
            ans += static_cast<long long>(a[mid]) * (mid - left) * (n - mid);
        }

        while (minTop > 0) {
            const int mid = minSt[--minTop];
            const int left = (minTop == 0) ? -1 : minSt[minTop - 1];
            ans -= static_cast<long long>(a[mid]) * (mid - left) * (n - mid);
        }

        return ans;
    }
};
