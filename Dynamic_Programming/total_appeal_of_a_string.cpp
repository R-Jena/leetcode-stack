/*
{
    "problem_name": "Total Appeal of A String",
    "category": "Dynamic Programming / Contribution Technique",
    "time_complexity": "O(N) -> Single linear pass summing each character's unique substring contribution.",
    "space_complexity": "O(1) -> Fixed stack-allocated int[26] array (104 bytes) for last-seen indices. Zero heap allocations."
}
*/
#include <algorithm>
#include <string>

using namespace std;

// I_A_W
class Solution {
public:
    long long appealSum(const string& s) {
        // Track the most recent 0-based index of each lowercase letter (-1 denotes unseen)
        int last[26];
        fill_n(last, 26, -1);

        const int n = static_cast<int>(s.size());
        long long ans = 0;

        for (int i = 0; i < n; ++i) {
            const int c = static_cast<unsigned char>(s[i]) - 'a';

            // s[i] is the leftmost occurrence of character c in every substring
            // starting in (last[c], i] (i - last[c] choices) and ending in [i, n - 1] (n - i choices)
            ans += static_cast<long long>(n - i) * (i - last[c]);

            // Update last-seen index for character c
            last[c] = i;
        }

        return ans;
    }
};
