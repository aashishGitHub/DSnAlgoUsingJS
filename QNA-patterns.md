# QnA — How to spot the pattern (and the template)

Interviewers care more about *recognising* the pattern than recalling code. Each answer: signal → idea → complexity.

**1. When is it "hashing"?**
Signal: "find a pair/duplicate/count", "group by", O(n) expected. Idea: a Map from value (or derived key) to index/count. O(n) time, O(n) space.

**2. Two pointers — signals?**
Sorted array, or "pair/triplet with sum X", "in place", palindrome. Idea: `l=0, r=n-1`; move the side that improves the condition. O(n) after an O(n log n) sort.

**3. Sliding window — signals?**
"Longest/shortest *contiguous* subarray/substring with property P". Idea: expand `r`; while the window is invalid, shrink `l`; track the best. O(n).
```js
let l = 0, best = 0; const seen = new Map();
for (let r = 0; r < s.length; r++) {
  seen.set(s[r], (seen.get(s[r]) ?? 0) + 1);
  while (/* window invalid */ false) { /* shrink */ l++; }
  best = Math.max(best, r - l + 1);
}
```

**4. Fixed-size window vs variable window?**
Fixed size k: add the right element, remove the element at `r-k`. Variable: shrink while invalid. Ask "is k given?"

**5. Prefix sums — signals?**
"Sum of subarray", "count subarrays with sum K" (prefix sum + hashmap of counts), range queries. O(n).

**6. Monotonic stack — signals?**
"Next greater/smaller element", "days until warmer", histogram area. Keep the stack increasing or decreasing and pop while the rule breaks. O(n).

**7. Binary search beyond sorted arrays?**
"Minimum X such that condition(X) holds" where condition is monotonic (Koko bananas, ship capacity). Search the *answer space*. O(n log range).

**8. BFS vs DFS?**
BFS: shortest path in an unweighted graph, level order, "minimum steps". DFS: explore all paths, connected components, cycle detection, tree recursion. Both O(V+E).

**9. Grid problems?**
Treat cells as graph nodes; 4-direction deltas; mark visited (in place or a Set of `r,c`). Multi-source BFS for "rotting oranges / distance to nearest".

**10. Topological sort — signals?**
"Prerequisites", "order of tasks", dependency graph, detect cycle in a directed graph. Kahn's algorithm: indegree counts + queue. O(V+E).

**11. Heap / top-K — signals?**
"K largest/smallest/most frequent", "merge K sorted", streaming median. Use a size-K min-heap for K largest. O(n log k). JS has no built-in heap, so be ready to write a small one, or say you'd use a library.

**12. Intervals — signals?**
"Merge/insert overlapping", "meeting rooms". Sort by start; compare with the last merged end. Meeting rooms II: min-heap of end times, or sweep line. O(n log n).

**13. Union-find — signals?**
"Connected components", "redundant connection", dynamic connectivity. Path compression + union by rank make operations ≈ O(1) amortised.

**14. Backtracking — signals?**
"All subsets/permutations/combinations", "N-Queens", word search. Choose → recurse → un-choose; prune early. Usually exponential, so state it.

**15. When is it DP?**
"Number of ways", "min/max cost", choices that overlap (the same subproblem repeats). Steps: define the state, the recurrence, base cases, order; then optimise space. Start top-down with a memo if unsure.

**16. Linked list tricks?**
A dummy head for edge cases; fast/slow pointers for the middle or cycle detection (Floyd); reverse in place with prev/curr/next.

**17. Trie — signals?**
Prefix search, autocomplete, word dictionary with wildcards. Insert/search O(word length).

**18. How do you talk through a problem (the 45-minute script)?**
Clarify inputs and edge cases (2 min) → brute force + complexity (3) → optimal idea + why (5) → code (20) → dry-run on an example (5) → edge cases and tests (5) → follow-ups.

**19. What if you're stuck?**
Say what you know; try a smaller example; ask "can sorting help? can a hashmap help? is it a graph?"; offer brute force first. Silence is worse than a slow correct path.

**20. Common complexity facts to say without thinking?**
Sort O(n log n) · heap push/pop O(log n) · Map get/set O(1) average · BFS/DFS O(V+E) · binary search O(log n) · recursion depth = stack space.
