/*
{
    "problem_name": "Match Substring After Replacement",
    "category": "Strings / Direct-Address Lookup Matrix",
    "time_complexity": "O(N * M + K) -> K = mappings.size(). Tight L1-cache sliding match with immediate mismatch break.",
    "space_complexity": "O(1) -> Fixed 16KB stack-allocated ASCII transition table (bool[128][128]). Zero heap allocations."
}
*/
#include <string>
#include <vector>

using namespace std;

class Solution {
public:
    bool matchReplacement(string s, string sub, vector<vector<char>>& mappings) {
        // Stack-allocated 128x128 ASCII lookup matrix (fits cleanly in L1 CPU cache)
        bool canMap[128][128] = {};

        // Every character can match itself without replacement
        for (int c = 0; c < 128; ++c) {
            canMap[c][c] = true;
        }

        // Register all allowed one-way character replacements
        for (const auto& mp : mappings) {
            canMap[(unsigned char)mp[0]][(unsigned char)mp[1]] = true;
        }

        int n = s.size();
        int m = sub.size();
        int limit = n - m;
        unsigned char firstSub = (unsigned char)sub[0];

        // Slide sub across s with fast-path filtering on the first character
        for (int i = 0; i <= limit; ++i) {
            if (!canMap[firstSub][(unsigned char)s[i]]) {
                continue;
            }

            int j = 1;
            while (j < m && canMap[(unsigned char)sub[j]][(unsigned char)s[i + j]]) {
                ++j;
            }
            if (j == m) {
                return true;
            }
        }

        return false;
    }
};
