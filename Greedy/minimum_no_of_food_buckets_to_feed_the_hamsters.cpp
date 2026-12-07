/*
{
    "problem_name": "Minimum Number of Food Buckets to Feed the Hamsters",
    "category": "Greedy / Single-Pass Lookahead",
    "time_complexity": "O(N) -> Single read-only linear pass with greedy index jumping.",
    "space_complexity": "O(1) -> Pure CPU register variables. Zero string mutations or heap allocations."
}
*/
#include <string>

using namespace std;

class Solution {
public:
    int minimumBuckets(const string& hamsters) {
        int n = hamsters.size();
        int buckets = 0;

        for (int i = 0; i < n; ++i) {
            if (hamsters[i] == 'H') {
                // Greedy choice: place bucket on the right to potentially feed hamster at i + 2
                if (i + 1 < n && hamsters[i + 1] == '.') {
                    ++buckets;
                    i += 2; // Loop increment will advance i to i + 3
                } else if (i > 0 && hamsters[i - 1] == '.') {
                    // Fallback: place bucket on the left
                    ++buckets;
                } else {
                    // Trapped hamster with no adjacent empty slot
                    return -1;
                }
            }
        }

        return buckets;
    }
};
