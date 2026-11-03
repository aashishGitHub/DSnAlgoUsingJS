// Package slidingwindow keeps a running aggregate over a contiguous range.
//
// PATTERN         Sliding Window
// WHEN TO USE     "contiguous subarray/substring", "of size k", "longest or
// shortest such that <condition> holds".
// WASTE IT KILLS  Recomputing an aggregate that overlaps the previous window.
//
// TWO FLAVOURS:
//   - FIXED size:    one element enters, one leaves, every step.
//   - VARIABLE size: grow right greedily; shrink left only while invalid.
//     Both pointers only move forward => O(n) amortised, even with the inner loop.
package slidingwindow

import "math"

// ---------------------------------------------------------------------------
// Fixed-size windows
// ---------------------------------------------------------------------------

// MaxSumSubarrayKBrute re-sums every window. O(n·k) — the thing to improve on.
func MaxSumSubarrayKBrute(nums []int, k int) int {
	if len(nums) < k || k <= 0 {
		return 0
	}
	best := math.MinInt
	for start := 0; start+k <= len(nums); start++ {
		sum := 0
		for i := start; i < start+k; i++ {
			sum += nums[i] // <- the waste: k-1 of these were just added
		}
		best = max(best, sum)
	}
	return best
}

// MaxSumSubarrayK slides: one add, one subtract per step. O(n) time, O(1) space.
func MaxSumSubarrayK(nums []int, k int) int {
	if len(nums) < k || k <= 0 {
		return 0
	}
	sum := 0
	for i := 0; i < k; i++ {
		sum += nums[i] // build the first window once
	}
	best := sum
	for i := k; i < len(nums); i++ {
		sum += nums[i] - nums[i-k] // enter right, leave left
		best = max(best, sum)
	}
	return best
}

// CheckInclusion reports whether s2 contains a permutation of s1 (LC567).
// A permutation is a fixed-size window whose letter tally matches. O(n).
//
// Go compares arrays with ==, so the whole "do the tallies match?" check is one
// comparison instead of a 26-slot loop.
func CheckInclusion(s1, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}
	var need, window [26]int
	for i := 0; i < len(s1); i++ {
		need[s1[i]-'a']++
	}
	for i := 0; i < len(s2); i++ {
		window[s2[i]-'a']++
		if i >= len(s1) {
			window[s2[i-len(s1)]-'a']-- // evict the element leaving the window
		}
		if window == need {
			return true
		}
	}
	return false
}

// MaxSlidingWindow returns the maximum of every window of size k (LC239).
// O(n) time with a monotonic deque of INDICES whose values decrease.
//
// This is the bridge from sliding window to the monotonic-stack pattern: the
// deque discards any element that a newer, larger one has made irrelevant.
func MaxSlidingWindow(nums []int, k int) []int {
	if k <= 0 || k > len(nums) {
		return nil
	}
	deque := make([]int, 0, len(nums)) // indices, values strictly decreasing
	out := make([]int, 0, len(nums)-k+1)
	for i, n := range nums {
		// Anyone smaller than the incoming value can never be a max again.
		for len(deque) > 0 && nums[deque[len(deque)-1]] <= n {
			deque = deque[:len(deque)-1]
		}
		deque = append(deque, i)
		if deque[0] <= i-k {
			deque = deque[1:] // front has slid out of the window
		}
		if i >= k-1 {
			out = append(out, nums[deque[0]]) // front is always the window max
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Variable-size windows
// ---------------------------------------------------------------------------

// LengthOfLongestSubstring is the longest substring with no repeats (LC3). O(n).
// The condition ("no duplicate") only breaks by ADDING, so shrink from the left
// until it holds again.
func LengthOfLongestSubstring(s string) int {
	last := make(map[byte]int, len(s)) // char -> most recent index
	l, best := 0, 0
	for r := 0; r < len(s); r++ {
		if j, ok := last[s[r]]; ok && j >= l {
			l = j + 1 // jump the left edge past the previous copy
		}
		last[s[r]] = r
		best = max(best, r-l+1)
	}
	return best
}

// LongestSubstringKDistinct is the longest substring with at most k distinct
// characters. O(n) time, O(k) space. The map size IS the constraint check.
func LongestSubstringKDistinct(s string, k int) int {
	count := make(map[byte]int)
	l, best := 0, 0
	for r := 0; r < len(s); r++ {
		count[s[r]]++
		for len(count) > k {
			count[s[l]]--
			if count[s[l]] == 0 {
				delete(count, s[l]) // must delete, or len(count) lies
			}
			l++
		}
		best = max(best, r-l+1)
	}
	return best
}

// CharacterReplacement is Longest Repeating Character Replacement (LC424).
// O(n) time, O(1) space.
//
// REFRAME: a window is valid when (length - count of its most common letter)
// <= k, i.e. the letters we would have to overwrite fit the budget.
//
// SUBTLETY WORTH SAYING OUT LOUD: maxFreq is never decreased when the window
// shrinks. That can leave it stale/too large, but a stale value can only ever
// stop the answer from growing — it can never produce a longer invalid window.
// Keeping it monotone is what preserves the single pass.
//
// GO GOTCHA: indexed by the raw byte, not by s[r]-'a'. LC424 uses UPPERCASE
// letters, and byte arithmetic is unsigned — 'A'-'a' wraps to 224 rather than
// going negative, so a [26]int tally panics instead of failing quietly.
func CharacterReplacement(s string, k int) int {
	var count [128]int // ASCII-indexed: no case assumption, still O(1) space
	l, maxFreq, best := 0, 0, 0
	for r := 0; r < len(s); r++ {
		count[s[r]]++
		maxFreq = max(maxFreq, count[s[r]])
		for r-l+1-maxFreq > k {
			count[s[l]]--
			l++
		}
		best = max(best, r-l+1)
	}
	return best
}

// MinWindow is Minimum Window Substring (LC76) — the hardest standard window.
// O(len(s) + len(t)) time, O(unique chars) space.
//
// SHAPE: expand right until the window is valid, then shrink left as far as it
// stays valid, recording the best. `missing` counts characters still owed, so
// validity is an int comparison rather than a map scan.
func MinWindow(s, t string) string {
	if len(t) == 0 || len(s) < len(t) {
		return ""
	}
	need := make(map[byte]int, len(t))
	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	missing := len(t)
	bestL, bestLen := 0, -1
	l := 0
	for r := 0; r < len(s); r++ {
		if need[s[r]] > 0 {
			missing-- // this char was actually owed, not a surplus
		}
		need[s[r]]--
		for missing == 0 { // valid: try to tighten
			if bestLen == -1 || r-l+1 < bestLen {
				bestL, bestLen = l, r-l+1
			}
			need[s[l]]++
			if need[s[l]] > 0 {
				missing++ // dropping this one breaks validity
			}
			l++
		}
	}
	if bestLen == -1 {
		return ""
	}
	return s[bestL : bestL+bestLen]
}

// ---------------------------------------------------------------------------
// Degenerate windows: one running value
// ---------------------------------------------------------------------------

// MaxProfit is Best Time to Buy and Sell Stock (LC121). O(n) time, O(1) space.
// A window whose left edge is simply "the cheapest day so far".
func MaxProfit(prices []int) int {
	best, cheapest := 0, math.MaxInt
	for _, p := range prices {
		cheapest = min(cheapest, p)
		best = max(best, p-cheapest)
	}
	return best
}

// MaxSubarray is Kadane's algorithm (LC53). O(n) time, O(1) space.
//
// ONE DECISION PER ELEMENT: extend the current streak, or start fresh here.
// Seed with nums[0], never 0 — an all-negative input must return its largest
// element, and seeding 0 would wrongly return 0.
func MaxSubarray(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	best, current := nums[0], nums[0]
	for _, n := range nums[1:] {
		current = max(n, current+n)
		best = max(best, current)
	}
	return best
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/SlidingWindow/).
// The narrative lives in the JS files; only "GO NOTE" material is added here.
// ---------------------------------------------------------------------------

// AverageOfAllSubarrays returns the average of every window of size k.
// O(n) time, O(n) output. JS: averageOfAllSubarrays.
//
// The "hello world" of fixed windows, and worth keeping precisely because the
// naive version is so tempting: recomputing each window's sum is O(n·k). Add
// the entering element, subtract the leaving one — the window's sum is carried,
// never rebuilt. Every other fixed-window problem is this with a different
// aggregate.
//
// GO NOTE — the division must be float64(windowSum)/float64(k). Dividing two
// ints truncates, so an average of 2.5 would silently come back as 2. JS has
// the opposite hazard: / is always float, so an "integer" average may arrive
// as 2.9999999999999996 and needs rounding if exactness matters.
func AverageOfAllSubarrays(arr []int, k int) []float64 {
	if k <= 0 || k > len(arr) {
		return []float64{}
	}

	out := make([]float64, 0, len(arr)-k+1)
	windowSum := 0
	start := 0

	for end := 0; end < len(arr); end++ {
		windowSum += arr[end]
		if end-start+1 == k {
			out = append(out, float64(windowSum)/float64(k)) // see GO NOTE
			windowSum -= arr[start]
			start++
		}
	}
	return out
}

// FirstNegativeInWindow returns, for each window of size k, its first negative
// number, or 0 when the window has none. O(n) time. JS: firstNegativeInWindow.
//
// A MONOTONIC QUEUE, in its simplest form: hold the indices of negatives in
// arrival order. The front is always the earliest negative still inside the
// window, so the answer is O(1) — no rescanning the window. Discard indices
// that have fallen behind the window's left edge before reading the front.
//
// GO NOTE — JS reaches for negativeIndices.shift(), which is O(n) per call
// because it re-indexes the whole array (so the JS version is technically
// O(n·k) in the worst case). Go's `queue = queue[1:]` merely advances the
// slice header — O(1), no copying. The cost is that the skipped elements stay
// alive in the backing array until the whole slice is garbage; for a bounded
// window that is irrelevant, but for a long-lived queue you would re-slice
// into a fresh allocation periodically.
func FirstNegativeInWindow(arr []int, k int) []int {
	if k <= 0 || k > len(arr) {
		return []int{}
	}

	out := make([]int, 0, len(arr)-k+1)
	negatives := []int{} // indices of negative values, in arrival order
	start := 0

	for end := 0; end < len(arr); end++ {
		if arr[end] < 0 {
			negatives = append(negatives, end)
		}

		if end-start+1 == k {
			// Drop negatives that have slid out of the window's left edge.
			for len(negatives) > 0 && negatives[0] < start {
				negatives = negatives[1:] // O(1) — see GO NOTE
			}

			firstNegative := 0 // the documented "none found" value
			if len(negatives) > 0 {
				firstNegative = arr[negatives[0]]
			}
			out = append(out, firstNegative)
			start++
		}
	}
	return out
}

// FindAnagrams returns every start index in s where an anagram of p begins
// (LC438). O(n) time, O(1) space (a 26-slot tally).
// JS: findAnagrams.
//
// A FIXED window of len(p) with a frequency tally. The window is an anagram
// exactly when its tally matches p's — and the point of the fixed size is that
// "matches" can be checked in O(1) amortised rather than by comparing maps.
//
// GO NOTE — this uses a [26]int ARRAY, not a map, and that buys two things
// JS cannot express as cleanly:
//   - Arrays are comparable with ==, so `window == target` compares all 26
//     counts in one expression. Go maps are NOT comparable (== on two maps is
//     a compile error, except against nil), which is why the JS twin needs a
//     hand-written isAnagram helper to walk the entries.
//   - A [26]int is a VALUE: assigning or passing it copies. A map would be a
//     reference, so the tally could be mutated from elsewhere by accident.
//
// This assumes lowercase ASCII, as LC438 guarantees. For arbitrary Unicode,
// switch to map[rune]int and compare with maps.Equal.
func FindAnagrams(s, p string) []int {
	out := []int{}
	if len(p) > len(s) || len(p) == 0 {
		return out
	}

	var target, window [26]int
	for i := 0; i < len(p); i++ {
		target[p[i]-'a']++
	}

	for end := 0; end < len(s); end++ {
		window[s[end]-'a']++

		if end >= len(p) { // window grew past size — evict the left element
			window[s[end-len(p)]-'a']--
		}
		if end >= len(p)-1 && window == target { // == on arrays: see GO NOTE
			out = append(out, end-len(p)+1)
		}
	}
	return out
}

// CountAnagrams counts (rather than locates) the anagram windows.
// O(n) time. JS: countAnagrams.
//
// Deliberately just len(FindAnagrams(...)): the JS tree keeps the two as
// separate implementations, but duplicating the sliding logic to return an int
// instead of a slice is exactly the kind of copy that rots. If you are asked
// this in an interview, say that out loud — "it is the same scan, I will
// return the count" — rather than writing it twice.
func CountAnagrams(text, pattern string) int {
	return len(FindAnagrams(text, pattern))
}

// LongestSubstringTwoDistinct is the k=2 case of LongestSubstringKDistinct
// (LC159). JS: longestSubstringWithTwoDistinct.
//
// Kept as a named function because it is asked for by name, and because it is
// the same problem as TotalFruit below with a different story wrapped round it.
func LongestSubstringTwoDistinct(s string) int {
	return LongestSubstringKDistinct(s, 2)
}

// TotalFruit is LC904: the longest run containing at most 2 distinct values.
// O(n) time, O(1) space. JS: totalFruit.
//
// ⭐ THE POINT OF THIS PROBLEM IS RECOGNITION, not technique: "two baskets,
// each holding one fruit type" is LongestSubstringTwoDistinct wearing a
// costume. Being able to say "this is at-most-k-distinct with k=2" is the
// whole answer; the sliding window is then routine.
//
// Implemented directly on ints (rather than delegating to the string version)
// because the input is a []int of fruit types, not text.
func TotalFruit(fruits []int) int {
	counts := map[int]int{}
	best, start := 0, 0

	for end := 0; end < len(fruits); end++ {
		counts[fruits[end]]++

		// Too many baskets — shrink from the left until only 2 types remain.
		for len(counts) > 2 {
			left := fruits[start]
			counts[left]--
			if counts[left] == 0 {
				delete(counts, left) // MUST delete: a 0 entry still counts in len()
			}
			start++
		}

		best = max(best, end-start+1)
	}
	return best
}

// LongestSubarrayWithSumK returns the length of the longest subarray summing
// to exactly k. O(n) time, O(n) space. JS: longestSubarrayWithSumK.
//
// ⚠️ NOT A SLIDING WINDOW, and knowing why is the lesson. A window can only
// slide when growing it moves the aggregate one way and shrinking moves it the
// other — which fails the moment NEGATIVE numbers are allowed, because adding
// an element can DECREASE the sum. So this uses PREFIX SUMS + a hash map:
// store the earliest index at which each prefix sum was seen, and when
// (sum - k) has been seen before, the stretch between them sums to k.
//
// Keep only the EARLIEST index for each prefix sum — that is what makes the
// answer the LONGEST such stretch rather than just any.
//
// (For strictly positive input, a genuine sliding window works and is O(1)
// space — see LongestSubarrayWithSumAtMostK below.)
func LongestSubarrayWithSumK(arr []int, k int) int {
	firstIndexOf := map[int]int{} // prefix sum -> earliest index producing it
	best, sum := 0, 0

	for i, v := range arr {
		sum += v

		if sum == k {
			best = i + 1 // the whole prefix works, and it is the longest so far
		}
		if start, ok := firstIndexOf[sum-k]; ok {
			best = max(best, i-start)
		}
		if _, seen := firstIndexOf[sum]; !seen {
			firstIndexOf[sum] = i // EARLIEST only — never overwrite
		}
	}
	return best
}

// LongestSubarrayWithSumAtMostK returns the longest subarray whose sum is <= k.
// O(n) time, O(1) space. JS: longestSubarrayWithSumLessThanK.
//
// ⚠️ CORRECT ONLY FOR NON-NEGATIVE INPUT. This is a genuine sliding window,
// which requires the aggregate to be monotone in the window's size: growing
// must never decrease the sum. With a negative element present, shrinking from
// the left could RAISE the sum and the loop's invariant breaks — that is the
// same boundary LongestSubarrayWithSumK above steps around with prefix sums.
// Stating that precondition is the difference between knowing the technique
// and knowing when it applies.
func LongestSubarrayWithSumAtMostK(arr []int, k int) int {
	best, windowSum, start := 0, 0, 0

	for end := 0; end < len(arr); end++ {
		windowSum += arr[end]

		for windowSum > k && start <= end {
			windowSum -= arr[start]
			start++
		}

		best = max(best, end-start+1)
	}
	return best
}

// NumSubarrayProductLessThanK counts subarrays whose product is strictly below
// k (LC713). O(n) time, O(1) space. JS: numSubarrayProductLessThanK.
//
// ⭐ THE COUNTING INSIGHT, which is the only hard part: when the window
// [start, end] is valid, it contributes (end - start + 1) NEW subarrays — every
// subarray that ENDS at `end` and starts anywhere inside the window. Summing
// that per position counts each subarray exactly once, with no double counting
// and no nested loop. "Count subarrays ending here" is the transferable move.
//
// k <= 1 returns 0 immediately: products of positive integers are at least 1,
// so nothing can be strictly less than 1.
//
// GO NOTE — the shrink step divides, and INTEGER division truncates. With
// positive integers the window arithmetic stays exact because we only ever
// divide by a factor we previously multiplied in, so the division is exact by
// construction. It is worth knowing that this is a guarantee about the
// algorithm, not about Go's `/` — if the input could contain a zero, the
// multiply-then-divide bookkeeping breaks entirely (LC713 forbids it).
func NumSubarrayProductLessThanK(nums []int, k int) int {
	if k <= 1 {
		return 0
	}

	count, product, start := 0, 1, 0

	for end := 0; end < len(nums); end++ {
		product *= nums[end]

		for product >= k && start <= end {
			product /= nums[start] // exact: we multiplied this in earlier
			start++
		}

		count += end - start + 1 // every subarray ending at `end`
	}
	return count
}

// MaxScore is LC1423: take exactly k cards from either END of the row, and
// maximise their total. O(k) time, O(1) space. JS: maxScore.
//
// ⭐ THE REFRAME THAT MAKES IT EASY: taking k cards from the two ends is the
// same as LEAVING a contiguous block of n-k cards in the middle. So either
//   - maximise the two ends directly, or
//   - minimise a fixed window of size n-k and subtract from the total.
//
// The version below is the first, done as a sliding boundary: start with the
// leftmost k cards, then repeatedly hand one back from the left and take one
// from the right. Both readings are O(k); mentioning the "minimise the middle"
// dual is what shows you saw the structure rather than pattern-matched.
func MaxScore(cardPoints []int, k int) int {
	n := len(cardPoints)
	if k <= 0 || n == 0 {
		return 0
	}
	if k >= n {
		total := 0
		for _, p := range cardPoints {
			total += p
		}
		return total // taking everything
	}

	// Start by taking the leftmost k cards.
	total := 0
	for i := 0; i < k; i++ {
		total += cardPoints[i]
	}

	best := total
	// Swap the i-th-from-the-left card for the i-th-from-the-right one.
	for i := 0; i < k; i++ {
		total = total - cardPoints[k-1-i] + cardPoints[n-1-i]
		best = max(best, total)
	}
	return best
}
