/*
{
    "problem_name": "Bulb Switcher II",
    "category": "Math / GF(2) State-Space Reduction",
    "time_complexity": "O(1) -> Branchless clamp + direct constexpr lookup table indexing.",
    "space_complexity": "O(1) -> Static 12-byte read-only lookup table. Zero loops or heap allocations."
}
*/
#include <algorithm>
#include <cstdint>

using namespace std;

class Solution {
public:
    int flipLights(int n, int presses) {
        // Button operations form a GF(2) vector space with B1 = B2 ^ B3, leaving at most
        // 3 independent basis toggles (even, odd, 3k+1) and at most 2^3 = 8 reachable states.
        // Bulbs 1..3 uniquely determine all bulbs i >= 4, and reachability saturates at presses >= 3.
        static constexpr uint8_t lut[3][4] = {
            {1, 2, 2, 2}, // n == 1
            {1, 3, 4, 4}, // n == 2
            {1, 4, 7, 8}  // n >= 3
        };

        return lut[min(n, 3) - 1][min(presses, 3)];
    }
};
