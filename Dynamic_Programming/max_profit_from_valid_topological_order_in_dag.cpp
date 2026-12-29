/*
{
    "problem_name": "Maximum Profit from Valid Topological Order in DAG",
    "category": "Dynamic Programming / Bitmask DAG + Twin-Symmetry Pruning",
    "time_complexity": "O(R * N) -> Visits only R reachable valid downsets (aggressively collapsed via twin-node chaining) with zero-multiply transitions.",
    "space_complexity": "O(2^N) -> Static generation-packed 32-bit BSS table (16MB) + bounded level-BFS buffers (5.6MB). Zero heap allocations and zero per-call memset."
}
*/
#include <algorithm>
#include <cstdint>
#include <cstring>
#include <vector>

using namespace std;

// Max profit <= 10^5 * (22 * 23 / 2) = 25,300,000 < 2^25.
// Pack [7-bit generation (1..127) | 25-bit DP value] into a single uint32_t to eliminate
// per-call memset and keep visited check + DP value within one cache line.
static constexpr uint32_t VAL_BITS = 25;
static constexpr int MAX_LAYER = 705432; // Exact upper bound: C(22, 11)

static uint32_t tab[1 << 22];
static uint32_t q[2][MAX_LAYER];
static uint32_t gen = 0;

class Solution {
public:
    int maxProfit(int n, vector<vector<int>>& edges, vector<int>& score) {
        const int* s = score.data();

        // Fast path: unconstrained DAG sorts scores ascending by rearrangement inequality
        if (edges.empty()) {
            int tmp[22];
            for (int i = 0; i < n; ++i) tmp[i] = s[i];
            sort(tmp, tmp + n);
            int ans = 0;
            for (int i = 0; i < n; ++i) ans += (i + 1) * tmp[i];
            return ans;
        }

        uint32_t origPre[22] = {};
        uint32_t origOut[22] = {};
        for (const auto& e : edges) {
            const int u = e[0];
            const int v = e[1];
            origPre[v] |= (1u << u);
            origOut[u] |= (1u << v);
        }

        uint32_t pre[22];
        for (int i = 0; i < n; ++i) pre[i] = origPre[i];

        // Twin-node symmetry breaking: nodes with identical (in-set, out-set) are mutually
        // swappable in any valid topological order, so chaining them in non-decreasing score
        // order preserves optimality while collapsing 2^k equivalent states into k + 1 states.
        bool grouped[22] = {};
        int grp[22];
        for (int i = 0; i < n; ++i) {
            if (grouped[i]) continue;
            int gsz = 0;
            for (int j = i; j < n; ++j) {
                if (!grouped[j] && origPre[j] == origPre[i] && origOut[j] == origOut[i]) {
                    grouped[j] = true;
                    grp[gsz++] = j;
                }
            }
            if (gsz > 1) {
                sort(grp, grp + gsz, [&](int a, int b) {
                    return s[a] < s[b];
                });
                for (int k = 1; k < gsz; ++k) {
                    pre[grp[k]] |= (1u << grp[k - 1]);
                }
            }
        }

        // Advance generation counter; clear BSS table only once every 127 invocations
        if (++gen == 128u) {
            memset(tab, 0, sizeof(tab));
            gen = 1u;
        }
        const uint32_t genBase = gen << VAL_BITS;
        const uint32_t full = (1u << n) - 1u;

        // Level-by-level BFS over reachable topological prefixes
        tab[0] = genBase;
        q[0][0] = 0u;
        int curLen = 1;
        int parity = 0;

        for (int pos = 1; pos <= n; ++pos) {
            // Precompute position-weighted scores once per level to remove multiplies from hot loop
            uint32_t pScore[22];
            for (int i = 0; i < n; ++i) {
                pScore[i] = static_cast<uint32_t>(pos * s[i]);
            }

            const uint32_t* curQ = q[parity];
            uint32_t* nxtQ = q[parity ^ 1];
            int nxtLen = 0;

            for (int qi = 0; qi < curLen; ++qi) {
                const uint32_t mask = curQ[qi];
                const uint32_t cur = tab[mask]; // Already biased by genBase

                // Iterate only unset bits using hardware TZCNT/BSF
                for (uint32_t rem = full ^ mask; rem != 0u; rem &= rem - 1u) {
                    const int i = __builtin_ctz(rem);
                    if ((mask & pre[i]) == pre[i]) {
                        const uint32_t nxt = mask | (1u << i);
                        const uint32_t cand = cur + pScore[i];
                        uint32_t& slot = tab[nxt];
                        if (slot < genBase) {
                            slot = cand;
                            nxtQ[nxtLen++] = nxt;
                        } else if (cand > slot) {
                            slot = cand;
                        }
                    }
                }
            }

            curLen = nxtLen;
            parity ^= 1;
        }

        return static_cast<int>(tab[full] - genBase);
    }
};
