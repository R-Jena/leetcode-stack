"""
{
    "problem_name": "Traffic Signal State",
    "category": "Simulation / Conditional Branching",
    "time_complexity": "O(1) -> At most three scalar integer comparisons with direct interned string returns.",
    "space_complexity": "O(1) -> Constant space using only pre-interned string literals. Zero runtime allocations."
}
"""


class Solution:
    def trafficSignal(self, timer: int) -> str:
        # Check exact boundary states first
        if timer == 0:
            return "Green"
        if timer == 30:
            return "Orange"

        # Python chained comparison evaluates (30 < timer) and (timer <= 90) without re-evaluating timer
        if 30 < timer <= 90:
            return "Red"

        # All other values in [1, 29] and [91, 1000] are invalid
        return "Invalid"
