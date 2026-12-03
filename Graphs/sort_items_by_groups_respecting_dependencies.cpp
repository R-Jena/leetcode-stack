/*
{
    "problem_name": "Sort Items by Groups Respecting Dependencies",
    "category": "Graphs / Dual Topological Sort (Kahn's BFS, Flat Adjacency Arrays)",
    "time_complexity": "O(N + M + E) -> Two linear passes of Kahn's algorithm over item and group graphs.",
    "space_complexity": "O(N + M + E) -> Contiguous flat arrays and one shared array queue. No vector-of-vectors for the internal graphs."
}
*/
#include <vector>
#include <iostream>
#include <algorithm>

using namespace std;

// Fast I/O: unties C++ streams from C stdio (a customary template; LeetCode handles input itself)
static const int _fast_io = []() {
    ios_base::sync_with_stdio(false);
    cin.tie(nullptr);
    return 0;
}();

class Solution {
public:
    vector<int> sortItems(int n, int m, vector<int>& group, vector<vector<int>>& beforeItems) {
        // STRATEGY: Each ungrouped (-1) item receives its own virtual group,
        // so that every item can be treated uniformly.
        int totalGroups = m;
        for (int i = 0; i < n; ++i)
            if (group[i] == -1) group[i] = totalGroups++;

        // Count edges so that buffers can be allocated exactly once
        int totalEdges = 0;
        for (const auto& b : beforeItems) totalEdges += b.size();

        // CONCEPT: Flat linked-list adjacency ("forward star")
        // head[u] = latest edge of u, to[e] = destination, next[e] = following edge, deg[v] = in-degree
        vector<int> itemHead(n, -1), itemTo(totalEdges), itemNext(totalEdges), itemDeg(n, 0);
        vector<int> grpHead(totalGroups, -1), grpTo(totalEdges), grpNext(totalEdges), grpDeg(totalGroups, 0);

        // STRATEGY: Build both graphs in a single pass
        int itemIdx = 0, grpIdx = 0;
        for (int curr = 0; curr < n; ++curr) {
            int currGrp = group[curr];
            for (int prev : beforeItems[curr]) {
                // Item graph: prev -> curr
                itemTo[itemIdx] = curr;
                itemNext[itemIdx] = itemHead[prev];
                itemHead[prev] = itemIdx++;
                itemDeg[curr]++;

                // Group graph: only cross-group dependencies (avoids self-loops).
                // Duplicate edges are harmless, as each is counted and later removed.
                int prevGrp = group[prev];
                if (prevGrp != currGrp) {
                    grpTo[grpIdx] = currGrp;
                    grpNext[grpIdx] = grpHead[prevGrp];
                    grpHead[prevGrp] = grpIdx++;
                    grpDeg[currGrp]++;
                }
            }
        }

        // Shared queue, sized for the LARGER of the two sorts (the earlier overflow fix)
        vector<int> q(max(n, totalGroups));

        // CONCEPT: Kahn's Algorithm (BFS topological sort)
        auto topoSort = [&](int numNodes, const vector<int>& head, const vector<int>& to,
                            const vector<int>& nxt, vector<int>& deg) -> bool {
            int front = 0, back = 0;
            // Seed the queue with nodes having no prerequisites
            for (int i = 0; i < numNodes; ++i)
                if (deg[i] == 0) q[back++] = i;
            // Process nodes and release their dependents
            while (front < back) {
                int u = q[front++];
                for (int e = head[u]; e != -1; e = nxt[e])
                    if (--deg[to[e]] == 0) q[back++] = to[e];
            }
            // Fewer processed nodes than expected implies a cycle
            return back == numNodes;
        };

        // STEP 1: Sort items; the queue itself then holds the order
        if (!topoSort(n, itemHead, itemTo, itemNext, itemDeg)) return {};
        vector<int> itemOrder(q.begin(), q.begin() + n); // saved before q is reused

        // STEP 2: Sort groups; q now holds the group order
        if (!topoSort(totalGroups, grpHead, grpTo, grpNext, grpDeg)) return {};

        // STEP 3: Bucket items by group; tail insertion preserves topological order
        vector<int> bHead(totalGroups, -1), bTail(totalGroups, -1), bNext(n, -1);
        for (int item : itemOrder) {
            int g = group[item];
            if (bHead[g] == -1) bHead[g] = item;
            else bNext[bTail[g]] = item;
            bTail[g] = item;
        }

        // STEP 4: Concatenate buckets in group order, keeping group members contiguous
        vector<int> ans;
        ans.reserve(n);
        for (int i = 0; i < totalGroups; ++i)
            for (int x = bHead[q[i]]; x != -1; x = bNext[x])
                ans.push_back(x);

        return ans;
    }
};
