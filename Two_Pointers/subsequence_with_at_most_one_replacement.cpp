/*
{
    "problem_name": "Subsequence With At Most One Replacement",
    "category": "Two Pointers / 2-State Register DP",
    "time_complexity": "O(M) -> Single linear pass over t with immediate early exit once s is matched.",
    "space_complexity": "O(1) -> Strictly two integer registers (p0, p1). Zero prefix/suffix arrays or heap allocations."
}
*/
#include <string>

using namespace std;

class Solution {
public:
    bool canMakeSubsequence(const string& s, const string& t) {
        int n = s.size();
        int m = t.size();
        if (n > m) return false;

        int p0 = 0; // Longest prefix of s matched with 0 replacements
        int p1 = 0; // Longest prefix of s matched with at most 1 replacement

        for (char c : t) {
            // Advance p1 via exact match or by spending the 1 replacement on s[p0]
            if (p1 < n && s[p1] == c) {
                ++p1;
            }
            if (p0 + 1 > p1) {
                p1 = p0 + 1;
            }
            if (p1 == n) {
                return true;
            }

            // Advance p0 via exact match
            if (p0 < n && s[p0] == c) {
                ++p0;
            }
        }

        return false;
    }
};
