"""
{
    "problem_name": "Minimum Lights to Illuminate a Road",
    "category": "Greedy / In-Place Bidirectional Sweep",
    "time_complexity": "O(N) -> Two linear sweeps with early termination when leftward reach covers index 0.",
    "space_complexity": "O(1) -> In-place sentinel marking (-1) inside the input list. Zero auxiliary arrays or heap allocations."
}
"""


class Solution:
    def minLights(self, lights: list[int]) -> int:
        n = len(lights)

        # Pass 1 (Left-to-Right): track farthest rightward illumination.
        # Mark empty positions (v == 0) covered from the left with sentinel -1,
        # preserving all original working bulbs (v > 0) for the reverse sweep.
        reach = -1
        for i, v in enumerate(lights):
            if v > 0:
                r = i + v
                if r > reach:
                    reach = r
            elif i <= reach:
                lights[i] = -1

        # Pass 2 (Right-to-Left): track farthest leftward illumination and accumulate dark runs.
        # Any interior lit segment between two dark runs has length >= 3 (since v >= 1),
        # so a radius-1 additional bulb (span 2) can never bridge separate dark runs.
        # Each maximal dark run of length L independently requires ceil(L / 3) bulbs.
        ans = 0
        dark = 0
        reach = n

        for i in range(n - 1, -1, -1):
            v = lights[i]
            if v > 0:
                if dark:
                    ans += (dark + 2) // 3
                    dark = 0
                left_bound = i - v
                if left_bound < reach:
                    reach = left_bound
                    if reach <= 0:
                        break
            elif v < 0 or i >= reach:
                if dark:
                    ans += (dark + 2) // 3
                    dark = 0
            else:
                dark += 1

        if dark:
            ans += (dark + 2) // 3

        return ans
