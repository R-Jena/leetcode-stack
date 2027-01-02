# LeetCode Stack Index

Automated problem index categorized by algorithmic taxonomy.

## Execution Stack

* **`C++`** (C++17): Direct memory manipulation and deterministic performance.
* **`Python 3`**: Standard library data structures and mathematical routines.
* **`Golang`** (Go 1.22): Static compilation, pre-allocated slices, and minimal runtime overhead.

## Arrays

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Distribute Elements I | `O(N)` | `O(1)` | [distribute_elements_i.go](../Arrays/distribute_elements_i.go) |
| Largest Almost Missing Integer | `O(N)` | `O(1)` | [largest_almost_missing_integer.py](../Arrays/largest_almost_missing_integer.py) |
| Lexicographically Smallest Array | `O(N)` | `O(1)` | [lexicographically_smallest_array.py](../Arrays/lexicographically_smallest_array.py) |

## Arrays / Binary Search

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find the Distance Value Between Two Arrays | `O(M log M + N log M) -> In-place sort of arr2 followed by O(log M) binary search per element in arr1.` | `O(1) auxiliary -> Pure scalar variables and pointers, zero heap allocations.` | [distance_values_between_two_arrays.go](../Arrays/distance_values_between_two_arrays.go) |

## Arrays / Direct-Address Table

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Replace Elements in an Array | `O(N + M) -> Single pass to index values and single pass to apply operations in O(1) each.` | `O(V) -> Static BSS int32 array (4MB) reused across calls. Zero heap allocations or memset overhead.` | [replace_elements_in_an_array.go](../Arrays/replace_elements_in_an_array.go) |

## Arrays / Math

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Operations to Sort a Permutation | `O(N) -> Pure linear state-space evaluation. Bypasses hardware modulo division with arithmetic jumps.` | `O(1) -> Strict constant space, zero dynamic memory allocations.` | [min_op_to_sort_permutation.go](../Arrays/min_op_to_sort_permutation.go) |

## Arrays / Math (Counting)

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find Target Indices After Sorting Array | `O(N) - Single linear pass bypassing standard sorting overhead` | `O(1) - Zero extra allocation besides the required return slice` | [target_indices_after_sorting.go](../Arrays/target_indices_after_sorting.go) |

## Arrays / Matrix / Counting

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Count Servers that Communicate | `O(M * N) -> Two ultra-fast linear passes through the grid.` | `O(M + N) -> Two flat 1D frequency arrays. Absolute zero dynamic allocations inside the loop.` | [count_servers_that_communicate.go](../Matrices/count_servers_that_communicate.go) |

## Arrays / Micro-Optimized Prefix Sum

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Positive Sum Subarray | `O(N^2) -> Strictly bounded nested loops. Zero wasted iterations.` | `O(1) -> 105-element array allocated entirely on the CPU stack (zero GC heap allocation).` | [minimum_positive_sum_subarray.go](../Arrays/minimum_positive_sum_subarray.go) |

## Arrays / State Machine

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Longest Strictly Increasing or Strictly Decreasing Subarray | `O(N) -> Single bare-metal linear scan.` | `O(1) -> Only 3 CPU registers used (maxLen, inc, dec). Absolute zero allocations.` | [longest_strictly_increasing_or_decreasing_subarray.go](../Arrays/longest_strictly_increasing_or_decreasing_subarray.go) |

## Backtracking

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Combination Sum | `O(2^N)` | `O(N)` | [combination_sum.py](../Backtracking/combination_sum.py) |
| Combination Sum Ii | `O(2^N)` | `O(N)` | [combination_sum_ii.go](../Backtracking/combination_sum_ii.go) |
| Gen Parentheses | `O(2^N)` | `O(N)` | [generate_parentheses.go](../Backtracking/generate_parentheses.go) |
| Letter Combinations | `O(2^N)` | `O(N)` | [letter_combinations.py](../Backtracking/letter_combinations.py) |
| N Queens | `O(2^N)` | `O(N)` | [n_queens.py](../Backtracking/n_queens.py) |
| N Queens Ii | `O(2^N)` | `O(N)` | [n_queens_ii.go](../Backtracking/n_queens_ii.go) |
| Permutations | `O(2^N)` | `O(N)` | [permutations.go](../Backtracking/permutations.go) |
| Permutations Ii | `O(2^N)` | `O(N)` | [permutations_ii.go](../Backtracking/permutations_ii.go) |
| Sudoku Solver | `O(2^N)` | `O(N)` | [sudoku_solver.py](../Backtracking/sudoku_solver.py) |

## Binary Search / Double Rolling Hash

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Smallest Unique Subarray | `O(N log^2 N) -> Precomputed O(N) prefix hashes + Binary Search with flat uint64_t sort.` | `O(N) -> Pre-allocated flat arrays and single reused hash buffer. Zero unordered_map overhead.` | [smallest_unique_subarray.cpp](../Binary_Search/smallest_unique_subarray.cpp) |

## Binary Search / Inclusion-Exclusion Principle

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Ugly Number III | `O(log(2 * 10^9)) -> At most 31 binary search iterations with O(1) inclusion-exclusion.` | `O(1) -> Strictly 64-bit CPU registers. Absolute zero heap allocations.` | [ugly_number_iii.cpp](../Binary_Search/ugly_number_iii.cpp) |

## Binary Search / Monotonic Predicate Lower Bound

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| First Bad Version | `O(log N) -> At most ceil(log2(N)) API calls (<= 31 for N <= 2^31 - 1); 0 calls when N == 1.` | `O(1) -> Scalar register-equivalent locals only. Zero heap allocations.` | [first_bad_version.py](../Binary_Search/first_bad_version.py) |

## Binary_Search

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find First Last Position | `O(log N)` | `O(1)` | [find_first_last_position.py](../Binary_Search/find_first_last_position.py) |
| Kth Smallest Amount | `O(log N)` | `O(1)` | [kth_smallest_amount.py](../Binary_Search/kth_smallest_amount.py) |
| Median Of Two Sorted Arrays | `O(log(min(M, N)))` | `O(1)` | [median_of_two_sorted_arrays.cpp](../Binary_Search/median_of_two_sorted_arrays.cpp) |
| Search Insert Position | `O(log N)` | `O(1)` | [search_insert_position.py](../Binary_Search/search_insert_position.py) |
| Search Rotated Array | `O(log N)` | `O(1)` | [search_rotated_array.py](../Binary_Search/search_rotated_array.py) |

## Bit Manipulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum K to Sort a Permutation | `O(N) -> Pure linear scan with zero-state short-circuiting.` | `O(1) -> Strict constant space using a single scalar accumulator.` | [max_k_to_sort_permutation.go](../Bit_Manipulation/max_k_to_sort_permutation.go) |

## Bit Manipulation / 128-Bit Register Bitset

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Toggle Light Bulbs | `O(N + K) -> Single pass to XOR-toggle bits plus O(K) hardware TZCNT extraction of the K lit bulbs (zero sorting).` | `O(1) -> Fixed 16-byte stack bitset ([2]uint64) and zero-allocation reuse of the input slice backing array.` | [toggle_light_bulbs.go](../Bit_Manipulation/toggle_light_bulbs.go) |

## Bit Manipulation / Cycle Sort

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Swaps to Sort by Digit Sum | `O(N log N) - 64-bit Primitive Sorting` | `O(N) - Single 64-bit array, Zero Struct Overhead` | [min_swaps_to_sort.cpp](../Sorting/min_swaps_to_sort.cpp) |

## Bit_Manipulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Cinema Seat Allocation | `O(N)` | `O(1)` | [cinema_seat_allocation.py](../Bit_Manipulation/cinema_seat_allocation.py) |
| Longest Nonzero Xor | `O(N)` | `O(1)` | [longest_nonzero_xor.go](../Bit_Manipulation/longest_nonzero_xor.go) |

## Bitwise Math / Memory Allocation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Nesting Depth of Two Valid Parentheses Strings | `O(N)` | `O(1) auxiliary` | [max_nesting_depth_two_vps.cpp](../Strings/max_nesting_depth_two_vps.cpp) |

## Cyclic_Sort

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| First Missing Positive | `O(N)` | `O(1)` | [first_missing_positive.go](../Sorting/first_missing_positive.go) |

## DFS / Bidirectional Scan

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Remove Invalid Parentheses | `O(N^2) - Absolute minimal branching` | `O(N) - Zero Hash Sets Allocation` | [remove_invalid_parentheses.cpp](../Backtracking/remove_invalid_parentheses.cpp) |

## DFS / Explicit State Routing

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Generate Parentheses | `O(4^N / sqrt(N)) - Catalan Number Bound` | `O(N) - Recursion Stack depth bound` | [generate_parentheses.py](../Backtracking/generate_parentheses.py) |

## DP / Fenwick Tree (BIT) / Binary Lifting

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Operations to Make k Subarrays Equal | `O(N log(N) + K * N) -> N log N for coordinate compressed BIT sliding window, and K*N for the DP transitions.` | `O(N) -> Purely flat 1D arrays for DP, BIT, and frequency counting. Zero 2D grid bloat.` | [min_ops_k_equal_subarrays.go](../Dynamic_Programming/min_ops_k_equal_subarrays.go) |

## Design / Direct-Address Table

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Apply Discount Every n Orders | `O(M) -> O(P) constructor + O(M) per GetBill() with O(1) array indexing and zero modulo.` | `O(1) -> Fixed [201]int array embedded directly in the struct. Absolute zero heap allocations.` | [apply_discount_every_n_orders.go](../Arrays/apply_discount_every_n_orders.go) |

## Dynamic Programming

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find X-Values of Subarrays Modulo K | `O(N * K)` | `O(K)` | [find_x_values_modulo_k.cpp](../Dynamic_Programming/find_x_values_modulo_k.cpp) |

## Dynamic Programming / 0-1 Knapsack & Harmonic Sieve

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Item Copies With Free Bonuses | `O(M log M + N * B) -> Harmonic sieve for divisor counts + bounded 0/1 knapsack.` | `O(M + B) -> Strictly stack-allocated fixed arrays ([1501]int). Zero heap allocations.` | [maximum_item_copies_with_free_bonuses.go](../Dynamic_Programming/maximum_item_copies_with_free_bonuses.go) |

## Dynamic Programming / 3-Register State Machine

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Longest Non-Decreasing Subarray After Replacing at Most One Element | `O(N) -> Single linear pass with Go Bounds Check Elimination (BCE).` | `O(1) -> Strictly three integer registers. Zero prefix/suffix slices or heap allocations.` | [longest_non_decreasing_subarray_after_replacing_at_most_one_element.go](../Dynamic_Programming/longest_non_decreasing_subarray_after_replacing_at_most_one_element.go) |

## Dynamic Programming / Bit Manipulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum XOR Path in a Grid | `O(m * n * 1024) -> Fully unrolled contiguous memory traversal evaluating all state sets natively.` | `O(n * 1024) -> Strictly stack-allocated C-style arrays. Zero heap allocations. L1/L2 cache optimized.` | [palindrome_path_queries_in_a_tree.go](../Trees/palindrome_path_queries_in_a_tree.go) |
| Minimum XOR Path in a Grid | `O(m * n * min(1024, path_length)) -> Highly optimized state evaluation using Python's native Hash Sets.` | `O(n * 1024) -> Strictly 1D array of sets. Automatically garbage collected and dynamically sized.` | [min_path_xor_cost.py](../Dynamic_Programming/min_path_xor_cost.py) |

## Dynamic Programming / Bitmask DAG + Twin-Symmetry Pruning

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Profit from Valid Topological Order in DAG | `O(R * N) -> Visits only R reachable valid downsets (aggressively collapsed via twin-node chaining) with zero-multiply transitions.` | `O(2^N) -> Static generation-packed 32-bit BSS table (16MB) + bounded level-BFS buffers (5.6MB). Zero heap allocations and zero per-call memset.` | [max_profit_from_valid_topological_order_in_dag.cpp](../Dynamic_Programming/max_profit_from_valid_topological_order_in_dag.cpp) |

## Dynamic Programming / Bitset Memoized DFS with Bounds Pruning

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Check if an Original String Exists Given Two Encoded Strings | `O(N1 * N2 * D) -> D <= 1999 reachable offset range, aggressively pruned via suffix length bounds and letter fast-forwarding.` | `O(N1 * N2 * D / 64) -> Static BSS bitset (~420KB max, partially cleared per call). Zero heap allocations.` | [check_if_an_original_string_exists_given_two_encoded_strings.cpp](../Dynamic_Programming/check_if_an_original_string_exists_given_two_encoded_strings.cpp) |

## Dynamic Programming / Branchless Bit Manipulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Number of Unique Valid Paths (Grid with Mirrors) | `O(m * n) -> Flawless branchless execution. CPU pipelining is never interrupted by if-else jumps.` | `O(1) auxiliary -> Relies on a globally pre-allocated fixed-size array. Zero runtime heap allocations.` | [unique_paths_with_mirrors.go](../Dynamic_Programming/unique_paths_with_mirrors.go) |

## Dynamic Programming / Contribution Technique

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Total Appeal of A String | `O(N) -> Single linear pass summing each character's unique substring contribution.` | `O(1) -> Fixed stack-allocated int[26] array (104 bytes) for last-seen indices. Zero heap allocations.` | [total_appeal_of_a_string.cpp](../Dynamic_Programming/total_appeal_of_a_string.cpp) |

## Dynamic Programming / Convex Hull Trick (Vector Lower Hull)

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Cost to Divide Array Into Subarrays | `O(N) -> Single pass maintaining a monotonic lower convex hull queue with amortized O(1) pops.` | `O(N) -> Stores lower hull candidate points (preCost[j], dp[j]) in slice q.` | [minimum_cost_to_divide_array_into_subarrays.go](../Dynamic_Programming/minimum_cost_to_divide_array_into_subarrays.go) |

## Dynamic Programming / In-Place Grid DP

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Count Fertile Pyramids in a Land | `O(M * N) -> Two in-place passes with Go Bounds Check Elimination (BCE).` | `O(1) -> Strictly in-place mutation of input grid. Absolute zero extra memory.` | [count_fertile_pyramids_in_a_land.go](../Dynamic_Programming/count_fertile_pyramids_in_a_land.go) |

## Dynamic Programming / Math Expansion

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Sum of Squares of Distinct Counts | `O(N^2)` | `O(N) - Strictly bounded state arrays` | [sum_squares_distinct_counts.py](../Dynamic_Programming/sum_squares_distinct_counts.py) |

## Dynamic Programming / Rolling State Machine

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximize Consecutive Elements in an Array After Modification | `O(N log N) -> Zero-boxing slices.Sort + single linear state-machine pass.` | `O(1) -> Pure 3-register rolling window (a, b, c). Absolute zero heap allocations.` | [maximize_consecutive_elements_in_an_array_after_modification.go](../Dynamic_Programming/maximize_consecutive_elements_in_an_array_after_modification.go) |

## Dynamic Programming / State Machine

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Climbing Stairs II | `O(N) -> Single linear scan calculating 3 transitions per step.` | `O(1) -> Only 3 integer registers used. Absolute zero heap/slice allocations.` | [climbing_stairs_ii.go](../Dynamic_Programming/climbing_stairs_ii.go) |

## Dynamic Programming / Substring Partitioning

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Changes to Make K Semi-palindromes | `O(N^3) -> O(N log N) divisor sieve + O(N^3) palindrome match + O(N^2 * K) partition DP.` | `O(N^2) -> Heap allocation for DP matrices (acceptable for dynamic scaling).` | [min_changes_to_make_k_semi_palindromes.go](../Dynamic_Programming/min_changes_to_make_k_semi_palindromes.go) |

## Dynamic_Programming

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Distinct Subsequences | `O(N^2)` | `O(N)` | [distinct_subsequences.go](../Dynamic_Programming/distinct_subsequences.go) |
| Distinct Subsequences Ii | `O(N^2)` | `O(N)` | [distinct_subsequences_ii.go](../Dynamic_Programming/distinct_subsequences_ii.go) |
| Maximum Subarray | `O(N^2)` | `O(N)` | [maximum_subarray.go](../Dynamic_Programming/maximum_subarray.go) |
| Maximum Weight 4 Intervals | `O(N^2)` | `O(N)` | [maximum_weight_4_intervals.py](../Dynamic_Programming/maximum_weight_4_intervals.py) |
| Regular Expressions Matching | `O(N^2)` | `O(N)` | [regular_expressions_matching.go](../Dynamic_Programming/regular_expressions_matching.go) |

## Fenwick Tree (Dual-BIT) / DP Math Expansion

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Sum of Squares of Distinct Counts II | `O(N log N) - Bare-metal bitwise hardware jumps` | `O(N) - Strictly 2N memory, destroying Segment Tree's 4N allocation` | [sum_squares_distinct_counts_hard.cpp](../Binary_Indexed_Tree/sum_squares_distinct_counts_hard.cpp) |

## Game_Theory

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Stone Game Ix | `O(N)` | `O(1)` | [stone_game_ix.py](../Game_Theory/stone_game_ix.py) |
| Stone Game V | `O(N)` | `O(1)` | [stone_game_v.py](../Game_Theory/stone_game_v.py) |
| Sum Game | `O(N)` | `O(1)` | [sum_game.go](../Game_Theory/sum_game.go) |

## Graphs

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Shortest Path Cleanup Bitmask | `O(V + E)` | `O(V + E)` | [shortest_path_cleanup_bitmask.cpp](../Graphs/shortest_path_cleanup_bitmask.cpp) |

## Graphs / Bitset-Accelerated DSU

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Process Restricted Friend Requests | `O(Q * (N / 64)) -> 64-bit word-level bitwise AND/OR replaces O(Q * R) restriction scans.` | `O(N * (N / 64)) -> Compact bitsets (~256KB max) fitting cleanly inside L2 CPU cache.` | [process_restricted_friend_requests.cpp](../Graphs/process_restricted_friend_requests.cpp) |

## Graphs / DFS

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Number of Closed Islands | `O(R * C) -> Bare-metal matrix traversal. Each land cell is visited and mutated exactly once.` | `O(1) auxiliary -> In-place grid mutation completely bypasses external visited array allocations.` | [number_of_closed_islands.go](../Graphs/number_of_closed_islands.go) |

## Graphs / DP / State Space Pruning

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Check if There Is a Valid Parentheses String Path | `O(m * n * (m + n))` | `O(m * n * (m + n))` | [check_valid_parentheses_path.cpp](../Graphs/check_valid_parentheses_path.cpp) |

## Graphs / DSU & Linear Counting Sort

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Smallest String With Swaps | `O(P * alpha(N) + N) -> Path-compressed DSU + O(N) counting sort replacing O(N log N) sorting.` | `O(N) -> Flat contiguous slices only. Zero hash maps or slice-of-slices GC overhead.` | [smallest_string_with_swaps.go](../Graphs/smallest_string_with_swaps.go) |

## Graphs / Dijkstra / State-Space DP

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Total Edge Weight Valid Path | `O(E log (N*K)) -> Custom bare-metal min-heap with CSR graph for 0ms overhead.` | `O(N * K + E) -> Flattened 1D distance array and flat edges. Strictly zero heap re-allocations during traversal.` | [minimum_weight_valid_path.go](../Graphs/minimum_weight_valid_path.go) |

## Graphs / Dual Topological Sort (Kahn's BFS, Flat Adjacency Arrays)

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Sort Items by Groups Respecting Dependencies | `O(N + M + E) -> Two linear passes of Kahn's algorithm over item and group graphs.` | `O(N + M + E) -> Contiguous flat arrays and one shared array queue. No vector-of-vectors for the internal graphs.` | [sort_items_by_groups_respecting_dependencies.cpp](../Graphs/sort_items_by_groups_respecting_dependencies.cpp) |

## Graphs / Eulerian Path (Hierholzer's Algorithm)

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Valid Arrangement of Pairs | `O(E) -> Single linear pass to build flat graph + iterative Hierholzer traversal.` | `O(E) -> Flat forward-star edge array and zero-copy reuse of input pair slices.` | [valid_arrangement_of_pairs.go](../Graphs/valid_arrangement_of_pairs.go) |

## Graphs / Iterative DFS

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Count Islands With Total Value Divisible by K | `O(m * n) -> Pure bare-metal iterative traversal. Bypasses all recursive call stack allocations.` | `O(m * n) worst-case for the stack slice, but completely eliminates deep recursion memory bloat. Immediate sinking prevents duplicate pushes.` | [count_islands_with_total_value_divisible_by_k.go](../Graphs/count_islands_with_total_value_divisible_by_k.go) |

## Graphs / O(1) Star-Invariant Intersection

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find Center of Star Graph | `O(1) -> At most two integer comparisons across the first two edges; ignores remaining N-3 edges.` | `O(1) -> Register-only slice header and scalar loads with BCE. Zero heap allocations.` | [find_center_of_star_graph.go](../Graphs/find_center_of_star_graph.go) |

## Greedy

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Jump Game | `O(N)` | `O(1)` | [jump_game.py](../Greedy/jump_game.py) |
| Jump Game Ii | `O(N)` | `O(1)` | [jump_game_ii.cpp](../Greedy/jump_game_ii.cpp) |
| Lex Greater Permutation | `O(N)` | `O(1)` | [lex_greater_permutation.py](../Greedy/lex_greater_permutation.py) |
| Lexicographically Smallest Valid Sequence | `O(N)` | `O(1)` | [lexicographically_smallest_valid_sequence.cpp](../Greedy/lexicographically_smallest_valid_sequence.cpp) |
| Maximum Number of Non-Overlapping Substrings | `O(N)` | `O(1)` | [max_non_overlapping_substrings.py](../Greedy/max_non_overlapping_substrings.py) |
| Maximum Number of Non-overlapping Palindrome Substrings | `O(N * K)` | `O(1)` | [max_no_of_non_overlapping_palindrome_substrings.cpp](../Greedy/max_no_of_non_overlapping_palindrome_substrings.cpp) |
| Maximum Sum of Squares of K Elements | `O(N + K)` | `O(1)` | [maximum_sum_of_squares_of_k_elements.py](../Greedy/maximum_sum_of_squares_of_k_elements.py) |
| Min Deletions Min Max | `O(N)` | `O(1)` | [min_deletions_min_max.cpp](../Greedy/min_deletions_min_max.cpp) |
| Next Permutation | `O(N)` | `O(1)` | [next_permutation.py](../Greedy/next_permutation.py) |

## Greedy / Bucket Sort

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Sum of Squared Difference | `O(N + max_diff)` | `O(max_diff) - Zero Heap Allocation` | [min_sum_squared_diff.py](../Greedy/min_sum_squared_diff.py) |

## Greedy / Counting Sort

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Deletions for At Most K Distinct Characters | `O(N + Sigma) -> Single pass over s plus fixed 26-letter frequency bucketing (zero comparison sorting).` | `O(1) -> Fixed stack-allocated [26]uint8 and [17]uint8 buffers (43 bytes total). Zero heap allocations.` | [min_deletions_for_at_most_k_distinct_chars.go](../Greedy/min_deletions_for_at_most_k_distinct_chars.go) |

## Greedy / In-Place Bidirectional Sweep

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Lights to Illuminate a Road | `O(N) -> Two linear sweeps with early termination when leftward reach covers index 0.` | `O(1) -> In-place sentinel marking (-1) inside the input list. Zero auxiliary arrays or heap allocations.` | [min_additional_bulbs_to_illuminate_road.py](../Greedy/min_additional_bulbs_to_illuminate_road.py) |

## Greedy / Math

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Product of Three Elements After One Replacement | `O(N) -> Single linear pass tracking the top two absolute values.` | `O(1) -> Strictly two register variables (max1, max2). Zero sorting or heap allocations.` | [maximum_product_of_three_elements_after_one_replacement.go](../Greedy/maximum_product_of_three_elements_after_one_replacement.go) |

## Greedy / Ordered Map & Multiple Counting

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Number of Items From Sale II | `O(N log N) -> Multiple counting bounded by maxFact + ordered map aggregation by price.` | `O(N) -> Frequency array sized to maxFact and ordered map for valid bonus deals.` | [maximum_number_of_items_from_sale_ii.cpp](../Greedy/maximum_number_of_items_from_sale_ii.cpp) |

## Greedy / Single-Pass Extremes

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Score by Changing Two Elements | `O(N) -> Bypasses O(N log N) sorting by tracking top-3 and bottom-3 in one linear scan.` | `O(1) -> Strictly 6 integer registers. Absolute zero heap allocations.` | [minimum_score_by_changing_two_elements.go](../Greedy/minimum_score_by_changing_two_elements.go) |

## Greedy / Single-Pass Lookahead

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Number of Food Buckets to Feed the Hamsters | `O(N) -> Single read-only linear pass with greedy index jumping.` | `O(1) -> Pure CPU register variables. Zero string mutations or heap allocations.` | [minimum_no_of_food_buckets_to_feed_the_hamsters.cpp](../Greedy/minimum_no_of_food_buckets_to_feed_the_hamsters.cpp) |

## Greedy / State Space

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Valid Parenthesis String | `O(N)` | `O(1)` | [valid_parenthesis_string.cpp](../Greedy/valid_parenthesis_string.cpp) |

## Greedy / State Tracking

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Add to Make Parentheses Valid | `O(N)` | `O(1) - Zero Stack Allocation` | [minimum_add_to_make_valid.py](../Greedy/minimum_add_to_make_valid.py) |
| Minimum Insertions to Balance a Parentheses String | `O(N)` | `O(1) - Pure Register Tracking` | [minimum_insertions_to_balance.cpp](../Greedy/minimum_insertions_to_balance.cpp) |

## Hashing

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Group Anagrams | `O(N)` | `O(1)` | [group_anagrams.py](../Hashing/group_anagrams.py) |
| Two Sum | `O(N)` | `O(N)` | [two_sum.py](../Hashing/two_sum.py) |
| Valid Sudoku | `O(N)` | `O(1)` | [valid_sudoku.py](../Hashing/valid_sudoku.py) |

## Hashing / Generation-Packed Open Addressing

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Kth Distinct String in an Array | `O(N * L) -> Single pass with 25-bit integer packing (L <= 5) and O(1) slot-cached lookup on pass 2 (early exit if distinct < k).` | `O(1) -> Static 10KB BSS buffers ([2048]uint32 table + [1000]uint16 slot cache). Zero heap allocations and amortized zero clearing.` | [kth_distinct_string_in_an_array.go](../Hashing/kth_distinct_string_in_an_array.go) |

## Intervals

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Insert Interval | `O(N)` | `O(1)` | [insert_interval.py](../Intervals/insert_interval.py) |
| Merge Intervals | `O(N)` | `O(1)` | [merge_intervals.py](../Intervals/merge_intervals.py) |

## Intervals / Math

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Count Days Spent Together | `O(1) -> Bare-metal byte parsing and direct arithmetic lookups. Bypasses all standard string/time library overheads.` | `O(1) -> Strict constant space. Zero dynamic memory allocations, using a static prefix array.` | [count_days_together.go](../Intervals/count_days_together.go) |

## Linked_Lists

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Add Two Numbers | `O(N)` | `O(1)` | [add_two_numbers.cpp](../Linked_Lists/add_two_numbers.cpp) |
| Critical Points Distance | `O(N)` | `O(1)` | [critical_points_distance.cpp](../Linked_Lists/critical_points_distance.cpp) |
| Merge K Lists | `O(N)` | `O(1)` | [merge_k_lists.go](../Linked_Lists/merge_k_lists.go) |
| Merge Two Lists | `O(N)` | `O(1)` | [merge_two_lists.go](../Linked_Lists/merge_two_lists.go) |
| Remove Nth Node | `O(N)` | `O(1)` | [remove_nth_node.py](../Linked_Lists/remove_nth_node.py) |
| Reverse K Group | `O(N)` | `O(1)` | [reverse_k_group.py](../Linked_Lists/reverse_k_group.py) |
| Rotate List | `O(N)` | `O(1)` | [rotate_list.cpp](../Linked_Lists/rotate_list.cpp) |
| Swap Pairs | `O(N)` | `O(1)` | [swap_pairs.py](../Linked_Lists/swap_pairs.py) |

## Math

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Array Parity Construct | `O(N)` | `O(1)` | [array_parity_construct.go](../Math/array_parity_construct.go) |
| Circle and Rectangle Overlapping | `O(1)` | `O(1)` | [circle_and_rectangle_overlapping.cpp](../Math/circle_and_rectangle_overlapping.cpp) |
| Count Commas In Line Ii | `O(N)` | `O(1)` | [count_commas_in_line_ii.py](../Math/count_commas_in_line_ii.py) |
| Divide Integers Alu | `O(N)` | `O(1)` | [divide_integers_alu.go](../Math/divide_integers_alu.go) |
| Divisible By Sum Product | `O(N)` | `O(1)` | [divisible_by_sum_product.cpp](../Math/divisible_by_sum_product.cpp) |
| Integer To Roman | `O(N)` | `O(1)` | [integer_to_roman.go](../Math/integer_to_roman.go) |
| Missing Multiple | `O(N)` | `O(1)` | [missing_multiple.cpp](../Math/missing_multiple.cpp) |
| Number Of Commas | `O(N)` | `O(1)` | [number_of_commas.py](../Math/number_of_commas.py) |
| Number of Sets of K Non-Overlapping Line Segments | `O(K)` | `O(1)` | [k_non_overlapping_line_segments.cpp](../Math/k_non_overlapping_line_segments.cpp) |
| Palindrome No | `O(N)` | `O(1)` | [palindrome_no.cpp](../Math/palindrome_no.cpp) |
| Permutation Sequence | `O(N)` | `O(1)` | [permutation_sequence.cpp](../Math/permutation_sequence.cpp) |
| Pow X N | `O(N)` | `O(1)` | [pow_x_n.py](../Math/pow_x_n.py) |
| Rectangle Overlap | `O(1)` | `O(1)` | [rectangle_overlap.py](../Math/rectangle_overlap.py) |
| Reverse Integer | `O(N)` | `O(1)` | [reverse_integer.cpp](../Math/reverse_integer.cpp) |
| Roman To Integer | `O(N)` | `O(1)` | [roman_to_integer.py](../Math/roman_to_integer.py) |
| Smallest Index With Equal Sum | `O(1)` | `O(1)` | [smallest_index_with_equal_sum.py](../Math/smallest_index_with_equal_sum.py) |
| Three Digit Even Count | `O(N)` | `O(1)` | [three_digit_even_count.py](../Math/three_digit_even_count.py) |
| Uniform Parity Array Ii | `O(N)` | `O(1)` | [uniform_parity_array_ii.go](../Math/uniform_parity_array_ii.go) |
| Unique Paths | `O(N)` | `O(1)` | [unique_paths.py](../Math/unique_paths.py) |

## Math / Arrays

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Sum of Squares of Special Elements | `O(N)` | `O(1) - Zero Auxiliary Memory` | [sum_of_squares_special_elements.py](../Arrays/sum_of_squares_special_elements.py) |

## Math / Arrays / Prefix Sums

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Sortable Integers | `O(N + σ(N)) - Linear precomputation + O(1) block evaluations. Completely bypasses TLE.` | `O(N) - State tracking arrays for prefix max, suffix min, and drops.` | [sum_sortable_divisors.go](../Math/sum_sortable_divisors.go) |

## Math / Bitwise

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Score of Parentheses | `O(N)` | `O(1) - Zero Stack Allocation` | [score_of_parentheses.py](../Math/score_of_parentheses.py) |

## Math / Brainteaser

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Moves to Equal Array Elements | `O(N) -> Two pure cache-friendly linear scans. Zero branching inside the sum.` | `O(1) auxiliary -> No extra memory allocated, executed directly on CPU registers.` | [min_moves_to_equal_array.go](../Math/min_moves_to_equal_array.go) |

## Math / Combinatorics / Doubly Linked List (Interval Merging)

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Number of Ways to Reorder Array to Get Same BST | `O(N) - Bare-metal linear pass` | `O(N) - 1D State Tracking Arrays` | [ways_to_reorder_bst.py](../Math/ways_to_reorder_bst.py) |

## Math / GF(2) State-Space Reduction

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Bulb Switcher II | `O(1) -> Branchless clamp + direct constexpr lookup table indexing.` | `O(1) -> Static 12-byte read-only lookup table. Zero loops or heap allocations.` | [bulb_switcher_ii.cpp](../Math/bulb_switcher_ii.cpp) |

## Math / Game Theory Simulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Stone Removal Game | `O(1) -> Bounded to at most 7 iterations since 1 <= n <= 50.` | `O(1) -> Strictly 2 CPU registers (take, aliceTurn). Zero heap allocations.` | [stone_removal_game.cpp](../Math/stone_removal_game.cpp) |

## Math / Greedy Optimization

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Total Cost of Items | `O(1) -> Absolute bare-metal mathematical calculation. Zero loops.` | `O(1) -> Zero heap allocations, purely 64-bit CPU registers.` | [minimum_cost_to_acquire_required_items.go](../Math/minimum_cost_to_acquire_required_items.go) |

## Math / Greedy String Construction

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Good Integer (maxSumOfSquares) | `O(N) - Hardware-level memory fill` | `O(N) - Pre-allocated contiguous memory` | [max_good_integer.cpp](../Strings/max_good_integer.cpp) |

## Math / L1 Norm Minimization

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Moves to Equal Array Elements II | `O(N log N) -> Execution is dominated by the sorting algorithm. The distance calculation is a pure O(N) scan.` | `O(1) auxiliary -> Relies on in-place sorting and scalar accumulators. Zero extra heap overhead.` | [min_moves_to_equal_array_ii.go](../Math/min_moves_to_equal_array_ii.go) |

## Math / Number Theory

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Bulb Switcher | `O(1) -> Compiles to a single hardware square-root instruction (SQRTSD).` | `O(1) -> Register-only scalar arithmetic. Zero heap allocations.` | [bulb_switcher.go](../Math/bulb_switcher.go) |

## Math / Quickselect (Vectorized)

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Alternating Score | `O(N) Expected - via np.partition` | `O(N) - NumPy C-array allocation` | [max_alternating_score.py](../Greedy/max_alternating_score.py) |

## Math / Single Pass

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Total Moves to Equal Array Elements (Single Increment) | `O(N) -> Pure single-pass scan evaluating Sum and Max simultaneously.` | `O(1) -> Strictly scalar register variables, zero allocations.` | [min_moves_to_equal_array_iii.go](../Math/min_moves_to_equal_array_iii.go) |

## Matrices

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Image Overlap | `O(M * N)` | `O(M * N)` | [image_overlap.py](../Matrices/image_overlap.py) |
| Rotate Image | `O(M * N)` | `O(M * N)` | [rotate_image.cpp](../Matrices/rotate_image.cpp) |
| Spiral Matrix | `O(M * N)` | `O(M * N)` | [spiral_matrix.py](../Matrices/spiral_matrix.py) |
| Spiral Matrix Ii | `O(M * N)` | `O(M * N)` | [spiral_matrix_ii.py](../Matrices/spiral_matrix_ii.py) |

## Matrices / Constructive

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Create Grid With Exactly One Path | `O(m * n) -> Zero string concatenations. Direct memory assignment and fast I/O detachment.` | `O(1) auxiliary -> Single obstacle template copied directly. Overwrites memory block in-place.` | [create_grid_exactly_one_path.cpp](../Matrices/create_grid_exactly_one_path.cpp) |

## Matrices / Read-Only Boundary Scan

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find All Groups of Farmland | `O(M * N) -> Single read-only scan with column-skipping jumps. Zero DFS/BFS overhead.` | `O(1) -> Strictly auxiliary register variables (excluding output slice). Zero grid mutations.` | [find_all_groups_of_farmland.go](../Matrices/find_all_groups_of_farmland.go) |

## Prefix Sum / Bit Manipulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Number of Subarrays With Odd Sum | `O(N) -> Pure linear scan, bitwise parity tracking.` | `O(1) -> Only 4 CPU registers. Absolute zero allocations.` | [number_of_subarrays_with_odd_sum.go](../Prefix_Sum/number_of_subarrays_with_odd_sum.go) |

## Prefix Sum / Multiplicative Prefix Array

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Product of the Last K Numbers | `O(1) -> Amortized constant time for add() and strict O(1) for getProduct().` | `O(N) -> Stores cumulative non-zero prefix products since the last zero.` | [product_of_the_last_k_numbers.cpp](../Prefix_Sum/product_of_the_last_k_numbers.cpp) |

## Prefix Sum / Running Sum

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Average Difference | `O(N) -> Two linear passes with immediate early exit if average difference hits 0.` | `O(1) -> Strictly register variables (int64). Zero heap allocations.` | [minimum_average_difference.go](../Prefix_Sum/minimum_average_difference.go) |

## Prefix_Sum

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| First Stable Index | `O(N)` | `O(1)` | [first_stable_index.go](../Prefix_Sum/first_stable_index.go) |
| Sequential Prefix Sum | `O(N)` | `O(1)` | [sequential_prefix_sum.py](../Prefix_Sum/sequential_prefix_sum.py) |
| Smallest Stable Index | `O(N)` | `O(1)` | [smallest_stable_index.go](../Prefix_Sum/smallest_stable_index.go) |

## SIMD / Custom Radix Sort / Extreme Memory Aliasing

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Count the Number of Servers that Did Not Receive Any Requests | `O(M + Q) -> Bypasses O(N log N) via AVX2 hardware-accelerated Radix Sort.` | `O(1) auxiliary -> Dangerously brilliant memory aliasing. Reuses input vectors completely. Zero GC overhead.` | [count_zero_request_servers.cpp](../Sliding_Window/count_zero_request_servers.cpp) |

## Segment Tree

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find X-Values of Subarrays Modulo K (Range Queries) | `O(N + Q \log N)` | `O(N * K)` | [x_values_modulo_k_queries.cpp](../Segment_Tree/x_values_modulo_k_queries.cpp) |

## Segment Tree / Priority Queue

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find Servers That Handled Most Number of Requests | `O(N log K) -> Custom slice-based Min-Heap for busy servers and Segment Tree for O(log K) next-available server queries.` | `O(K) -> Strictly pre-allocated arrays. Zero runtime GC spikes.` | [find_servers_that_handled_most_no_of_requests.go](../Segment_Tree/find_servers_that_handled_most_no_of_requests.go) |

## Segment_Tree

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Longest Repeat Substr | `O(N)` | `O(1)` | [longest_repeat_substr.go](../Segment_Tree/longest_repeat_substr.go) |

## Simulation / Conditional Branching

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Traffic Signal State | `O(1) -> At most three scalar integer comparisons with direct interned string returns.` | `O(1) -> Constant space using only pre-interned string literals. Zero runtime allocations.` | [traffic_signal_state.py](../Simulation/traffic_signal_state.py) |

## Sliding Window

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find Two Non-overlapping Sub-arrays Each With Target Sum | `O(N)` | `O(N)` | [min_sum_of_lengths.cpp](../Sliding_Window/min_sum_of_lengths.cpp) |
| Minimum Operations to Reduce X to Zero | `O(N)` | `O(1)` | [min_operations_reduce_x_to_zero.py](../Sliding_Window/min_operations_reduce_x_to_zero.py) |

## Sliding Window / Bit Manipulation & Number Theory

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Subarray With Equal Products | `O(N) -> Single sliding window pass using 4-bit prime factor masks. Zero GCD/LCM calls.` | `O(1) -> Constant 11-byte lookup table and integer registers. Zero heap allocations.` | [maximum_subarray_with_equal_products.cpp](../Sliding_Window/maximum_subarray_with_equal_products.cpp) |

## Sliding Window / Monotonic Deque

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Number of Subarrays That Can Be Made Non-Decreasing | `O(N) -> Pure linear scan. Each element pushed/popped at most once.` | `O(N) -> Single pre-allocated slice acting as a ring-free Deque. Absolute zero runtime allocations.` | [count_non_decreasing_subarrays.go](../Sliding_Window/count_non_decreasing_subarrays.go) |

## Sliding_Window

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Longest Subarray K Freq | `O(N)` | `O(1)` | [longest_subarray_k_freq.py](../Sliding_Window/longest_subarray_k_freq.py) |
| Longest Substring Without Rep Chars | `O(N)` | `O(1)` | [longest_substring_without_rep_chars.cpp](../Sliding_Window/longest_substring_without_rep_chars.cpp) |
| Max Len Substr 2 Occ | `O(N)` | `O(1)` | [max_len_substr_2_occ.py](../Sliding_Window/max_len_substr_2_occ.py) |
| Substring Concat Words | `O(N)` | `O(1)` | [substring_concat_words.go](../Sliding_Window/substring_concat_words.go) |

## Stack

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Valid Parentheses | `O(N)` | `O(N)` | [valid_parentheses.py](../Stacks/valid_parentheses.py) |

## Stack / O(N) Wormhole Traversal

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Reverse Substrings Between Each Pair of Parentheses | `O(N)` | `O(N)` | [reverse_substrings_parentheses.py](../Stacks/reverse_substrings_parentheses.py) |

## Stack / Parser

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Brace Expansion II | `O(N + K log K) - N is string len, K is output size` | `O(K) - Minimal memory footprint` | [brace_expansion_compiler.py](../Stacks/brace_expansion_compiler.py) |

## Stacks

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Longest Valid Parentheses | `O(N)` | `O(1)` | [longest_valid_parentheses_stack_bypass.py](../Two_Pointers/longest_valid_parentheses_stack_bypass.py) |
| Valid Parentheses | `O(N)` | `O(1)` | [valid_parentheses.go](../Stacks/valid_parentheses.go) |

## Stacks / Dual Monotonic Stack

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Sum of Subarray Ranges | `O(N) -> Single linear pass; each index is pushed and popped at most once per stack.` | `O(N) -> Fixed stack-allocated C-arrays (8KB total, L1 cache resident). Zero heap allocations.` | [sum_of_subarray_ranges.cpp](../Stacks/sum_of_subarray_ranges.cpp) |

## Stacks / In-Place Two-Pointer Stack

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Resulting String After Adjacent Removals | `O(N) -> Single linear pass; each character is pushed and popped at most once.` | `O(1) -> In-place stack directly inside the input string buffer. Zero extra heap allocations.` | [resulting_string_after_adjacent_removals.cpp](../Stacks/resulting_string_after_adjacent_removals.cpp) |

## String Manipulation / Hash Map

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Evaluate the Bracket Pairs of a String | `O(N + K)` | `O(N + K)` | [evaluate_bracket_pairs.cpp](../Strings/evaluate_bracket_pairs.cpp) |

## Strings

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Count And Say | `O(N)` | `O(1)` | [count_and_say.py](../Strings/count_and_say.py) |
| First Occurrence Str | `O(N)` | `O(1)` | [first_occurrence_str.go](../Strings/first_occurrence_str.go) |
| Length Of Last Word | `O(N)` | `O(1)` | [length_of_last_word.py](../Strings/length_of_last_word.py) |
| Longest Common Prefix | `O(N)` | `O(1)` | [longest_common_prefix.py](../Strings/longest_common_prefix.py) |
| Multiply Strings | `O(N)` | `O(1)` | [multiply_strings.py](../Strings/multiply_strings.py) |
| Next Greater Palindrome | `O(N)` | `O(1)` | [next_greater_palindrome.py](../Strings/next_greater_palindrome.py) |
| Reverse Degree of a String | `O(N)` | `O(1)` | [reverse_degree_of_a_string.cpp](../Strings/reverse_degree_of_a_string.cpp) |
| Shortest Beautiful Substring | `O(N)` | `O(1)` | [shortest_beautiful_substring.go](../Strings/shortest_beautiful_substring.go) |
| String To Integer Atoi | `O(N)` | `O(1)` | [string_to_integer_atoi.cpp](../Strings/string_to_integer_atoi.cpp) |
| Wildcard Matching | `O(N)` | `O(1)` | [wildcard_matching.cpp](../Strings/wildcard_matching.cpp) |
| Zigzag Conversion | `O(N)` | `O(1)` | [zigzag_conversion.cpp](../Strings/zigzag_conversion.cpp) |

## Strings / 10-Bit Register Bitmask

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Second Largest Digit in a String | `O(N) -> Single byte scan with O(1) short-circuit on {'8', '9'}, followed by two hardware BSR/LZCNT ops.` | `O(1) -> Single uint16 register bitmask. Zero heap allocations and zero sorting.` | [2nd_largest_digit_in_a_string.go](../Strings/2nd_largest_digit_in_a_string.go) |

## Strings / Byte Manipulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Calculate Digit Sum of a String | `O(N log N) -> At each round, the string size shrinks. Max rounds is logarithmic.` | `O(N) -> Reusing a single byte slice buffer for the next round. Minimal GC overhead.` | [digit_sum_of_string.go](../Strings/digit_sum_of_string.go) |

## Strings / Direct-Address Lookup Matrix

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Match Substring After Replacement | `O(N * M + K) -> K = mappings.size(). Tight L1-cache sliding match with immediate mismatch break.` | `O(1) -> Fixed 16KB stack-allocated ASCII transition table (bool[128][128]). Zero heap allocations.` | [match_substring_after_replacement.cpp](../Strings/match_substring_after_replacement.cpp) |

## Strings / Greedy

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Operations to Make String Sorted | `O(N) -> Pure linear scans using STL is_sorted and bare-metal loops.` | `O(1) -> Strict constant space, purely tracking min/max chars and state flags.` | [minimum_operations_to_sort_string.cpp](../Strings/minimum_operations_to_sort_string.cpp) |

## Strings / Greedy Optimization

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Minimum Number of Changes to Make Binary String Beautiful | `O(N) -> Pure linear scan jumping 2 bytes at a time.` | `O(1) -> Absolute zero heap allocations, pure CPU register logic.` | [min_changes_to_make_binary_string_beautiful.go](../Strings/min_changes_to_make_binary_string_beautiful.go) |

## Strings / In-Place Byte Manipulation

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Replace All Digits with Characters | `O(N) -> Single pass stepping by 2 over odd indices only.` | `O(1) -> Fixed [100]byte stack buffer. Zero intermediate heap allocations.` | [replace_all_digits_with_characters.go](../Strings/replace_all_digits_with_characters.go) |

## Strings / Linear Scan

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Smallest Matching Mirror Index | `O(N) -> Single linear pass with immediate early exit on the first mirror match.` | `O(1) -> Constant space using only a loop index. Zero heap allocations.` | [smallest_matching_mirror_index.go](../Strings/smallest_matching_mirror_index.go) |

## Strings / Single-Pass Scan

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Check if All A's Appears Before All B's | `O(N) -> Single linear pass with immediate early exit on 'ba' transition.` | `O(1) -> Pure CPU register loop. Absolute zero heap allocations.` | [check_if_all_as_appears_before_all_bs.cpp](../Strings/check_if_all_as_appears_before_all_bs.cpp) |

## Strings / State Machine

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Maximum Nesting Depth of the Parentheses | `O(N)` | `O(1)` | [maximum_nesting_depth.cpp](../Strings/maximum_nesting_depth.cpp) |

## Strings / State Tracking

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Remove Outermost Parentheses | `O(N)` | `O(N) - Result string allocation` | [remove_outermost_parentheses.cpp](../Strings/remove_outermost_parentheses.cpp) |

## Strings / Zero-Allocation Prefix Matching

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Check If String Is a Prefix of Array | `O(N) -> Linear in len(s); exits immediately on first mismatch or full match.` | `O(1) -> Reuses input string backing memory via header reslicing. Zero heap allocations.` | [check_if_string_is_a_prefix_of_array.go](../Strings/check_if_string_is_a_prefix_of_array.go) |

## Time Wheel / Hierarchical Bitset / Bucket Sort

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Process Tasks Using Servers | `O(N + M) -> Strictly linear. Bypasses O(log N) heaps entirely using O(1) bitwise trailing zeros and O(1) time-wheel lookups.` | `O(max(N, W)) -> Massive static arrays pre-allocated globally. Zero heap allocations during runtime.` | [process_tasks_using_servers_bitset.go](../Heaps/process_tasks_using_servers_bitset.go) |

## Trees

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Subtree Average | `O(N)` | `O(H)` | [subtree_average.py](../Trees/subtree_average.py) |

## Trees / Single-Pass Post-Order DFS

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Find Subtree Sizes After Changes | `O(N) -> Single DFS pass with O(1) ancestor lookup via 26-element stack array.` | `O(N) -> Flat forward-star arrays (head/nxt) bypassing vector<vector<int>> heap fragmentation.` | [find_subtree_sizes_after_changes.cpp](../Trees/find_subtree_sizes_after_changes.cpp) |

## Two Pointers

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Longest Valid Parentheses | `O(N)` | `O(1) - Pure Bare-Metal Execution` | [longest_valid_parentheses.cpp](../Two_Pointers/longest_valid_parentheses.cpp) |

## Two Pointers / 2-State Register DP

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Subsequence With At Most One Replacement | `O(M) -> Single linear pass over t with immediate early exit once s is matched.` | `O(1) -> Strictly two integer registers (p0, p1). Zero prefix/suffix arrays or heap allocations.` | [subsequence_with_at_most_one_replacement.cpp](../Two_Pointers/subsequence_with_at_most_one_replacement.cpp) |

## Two Pointers / Single-Pass Run Tracking

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Longest Arithmetic Subarray After Replacing at Most One Element | `O(N) -> Single linear pass tracking maximal arithmetic runs and 1-replacement bridges.` | `O(1) -> Constant scalar variables with rolling run-length history (p1, p2, p3). Zero allocations.` | [longest_arithmetic_subarray_after_replacing_at_most_one_element.go](../Two_Pointers/longest_arithmetic_subarray_after_replacing_at_most_one_element.go) |

## Two_Pointers

| Problem | Time Complexity | Space Complexity | File |
|---|---|---|---|
| Container With Most Water | `O(N)` | `O(1)` | [container_with_most_water.go](../Two_Pointers/container_with_most_water.go) |
| Four Sum | `O(N)` | `O(1)` | [four_sum.py](../Two_Pointers/four_sum.py) |
| Longest Palindromic Substring | `O(N^2)` | `O(1)` | [longest_palindromic_substring.cpp](../Two_Pointers/longest_palindromic_substring.cpp) |
| Rm Duplicates | `O(N)` | `O(1)` | [rm_duplicates.py](../Two_Pointers/rm_duplicates.py) |
| Rm Element | `O(N)` | `O(1)` | [rm_element.py](../Two_Pointers/rm_element.py) |
| Three Sum | `O(N)` | `O(1)` | [three_sum.py](../Two_Pointers/three_sum.py) |
| Three Sum Closest | `O(N)` | `O(1)` | [three_sum_closest.py](../Two_Pointers/three_sum_closest.py) |
| Trapping Rain Water | `O(N)` | `O(1)` | [trapping_rain_water.py](../Two_Pointers/trapping_rain_water.py) |

