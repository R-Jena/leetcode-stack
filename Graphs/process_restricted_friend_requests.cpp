/*
{
    "problem_name": "Process Restricted Friend Requests",
    "category": "Graphs / Bitset-Accelerated DSU",
    "time_complexity": "O(Q * (N / 64)) -> 64-bit word-level bitwise AND/OR replaces O(Q * R) restriction scans.",
    "space_complexity": "O(N * (N / 64)) -> Compact bitsets (~256KB max) fitting cleanly inside L2 CPU cache."
}
*/
#include <vector>
#include <bitset>
#include <numeric>

using namespace std;

class Solution {
public:
    vector<bool> friendRequests(int n, vector<vector<int>>& restrictions, vector<vector<int>>& requests) {
        // Stack-allocated DSU parent array (zero heap overhead)
        int parent[1000];
        iota(parent, parent + n, 0);

        // members[r]: bitmask of all nodes in component r
        // enemies[r]: bitmask of all nodes restricted from being friends with component r
        vector<bitset<1000>> members(n);
        vector<bitset<1000>> enemies(n);

        for (int i = 0; i < n; ++i) {
            members[i].set(i);
        }

        // Register symmetric restrictions in O(R)
        for (const auto& r : restrictions) {
            enemies[r[0]].set(r[1]);
            enemies[r[1]].set(r[0]);
        }

        // Iterative path-halving DSU find (avoids recursion stack overhead)
        auto find = [&](int x) {
            while (parent[x] != x) {
                parent[x] = parent[parent[x]];
                x = parent[x];
            }
            return x;
        };

        vector<bool> res;
        res.reserve(requests.size());

        for (const auto& req : requests) {
            int ru = find(req[0]);
            int rv = find(req[1]);

            if (ru == rv) {
                res.push_back(true);
                continue;
            }

            // HFT Trick: Single bitwise AND checks all 1000 possible restriction conflicts in ~16 CPU instructions
            if ((enemies[ru] & members[rv]).any()) {
                res.push_back(false);
            } else {
                // Merge rv into ru and combine their member and enemy bitmasks
                parent[rv] = ru;
                members[ru] |= members[rv];
                enemies[ru] |= enemies[rv];
                res.push_back(true);
            }
        }

        return res;
    }
};
