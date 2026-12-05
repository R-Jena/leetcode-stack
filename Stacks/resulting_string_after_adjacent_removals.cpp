/*
{
    "problem_name": "Resulting String After Adjacent Removals",
    "category": "Stacks / In-Place Two-Pointer Stack",
    "time_complexity": "O(N) -> Single linear pass; each character is pushed and popped at most once.",
    "space_complexity": "O(1) -> In-place stack directly inside the input string buffer. Zero extra heap allocations."
}
*/
#include <string>
#include <cstdlib>

using namespace std;

class Solution {
public:
    string resultingString(string s) {
        int top = 0;

        for (char c : s) {
            if (top > 0) {
                int diff = abs(s[top - 1] - c);
                // Consecutive in circular alphabet iff ASCII difference is 1 or 25 ('a' <-> 'z')
                if (diff == 1 || diff == 25) {
                    --top;
                    continue;
                }
            }
            s[top++] = c;
        }

        s.resize(top);
        return s;
    }
};
