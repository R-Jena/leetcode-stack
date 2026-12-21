/*
{
    "problem_name": "Check if an Original String Exists Given Two Encoded Strings",
    "category": "Dynamic Programming / Bitset Memoized DFS with Bounds Pruning",
    "time_complexity": "O(N1 * N2 * D) -> D <= 1999 reachable offset range, aggressively pruned via suffix length bounds and letter fast-forwarding.",
    "space_complexity": "O(N1 * N2 * D / 64) -> Static BSS bitset (~420KB max, partially cleared per call). Zero heap allocations."
}
*/
#include <cstdint>
#include <cstring>
#include <string>

using namespace std;

// Package-level BSS bitset: 41*41 states x 2048 bits (32 uint64_t words) for diff in [-999, +999].
static uint64_t vis[41 * 41][32];

class Solution {
    const char* a;
    const char* b;
    int n1, n2, stride;
    int min1[41], max1[41];
    int min2[41], max2[41];

    static void buildBounds(const char* s, int n, int* mn, int* mx) {
        mn[n] = 0;
        mx[n] = 0;
        int p10 = 1;
        for (int i = n - 1; i >= 0; --i) {
            if (s[i] <= '9') {
                int d = s[i] - '0';
                // Minimum length splits every digit; maximum merges consecutive digits
                mn[i] = d + mn[i + 1];
                mx[i] = d * p10 + mx[i + 1];
                p10 *= 10;
            } else {
                mn[i] = 1 + mn[i + 1];
                mx[i] = 1 + mx[i + 1];
                p10 = 1;
            }
        }
    }

    bool dfs(int i, int j, int diff) {
        // Deterministically consume non-branching literal characters before touching memoization
        while (true) {
            if (diff < 0) {
                while (diff < 0 && i < n1 && a[i] > '9') {
                    ++i;
                    ++diff;
                }
                if (diff < 0) break;
            } else if (diff > 0) {
                while (diff > 0 && j < n2 && b[j] > '9') {
                    ++j;
                    --diff;
                }
                if (diff > 0) break;
            } else {
                while (i < n1 && j < n2 && a[i] > '9' && b[j] > '9') {
                    if (a[i] != b[j]) return false;
                    ++i;
                    ++j;
                }
                break;
            }
        }

        if (i == n1 && j == n2) return diff == 0;

        // Suffix length reachability pruning: require diff + rem1 == rem2
        if (diff + max1[i] < min2[j] || diff + min1[i] > max2[j]) {
            return false;
        }

        // Check and mark 1-bit visited state (any true result returns immediately without caching)
        const int idx = i * stride + j;
        const int d = diff + 1000;
        uint64_t& word = vis[idx][d >> 6];
        const uint64_t mask = 1ULL << (d & 63);
        if (word & mask) return false;
        word |= mask;

        // Advance s1 when s1 is behind (diff < 0) or aligned on a digit in s1
        if (diff < 0 || (diff == 0 && a[i] <= '9')) {
            int val = 0;
            for (int k = i; k < n1 && a[k] <= '9'; ++k) {
                val = val * 10 + (a[k] - '0');
                if (dfs(k + 1, j, diff + val)) return true;
            }
            return false;
        }

        // Otherwise diff > 0, or diff == 0 with b[j] guaranteed to be a digit
        int val = 0;
        for (int k = j; k < n2 && b[k] <= '9'; ++k) {
            val = val * 10 + (b[k] - '0');
            if (dfs(i, k + 1, diff - val)) return true;
        }
        return false;
    }

public:
    bool possiblyEquals(const string& s1, const string& s2) {
        a = s1.data();
        b = s2.data();
        n1 = s1.size();
        n2 = s2.size();

        buildBounds(a, n1, min1, max1);
        buildBounds(b, n2, min2, max2);

        // Instant O(N) rejection if decoded length intervals do not overlap
        if (min1[0] > max2[0] || min2[0] > max1[0]) {
            return false;
        }

        stride = n2 + 1;
        memset(vis, 0, sizeof(vis[0]) * (n1 + 1) * stride);

        return dfs(0, 0, 0);
    }
};
