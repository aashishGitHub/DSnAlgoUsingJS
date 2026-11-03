// Package twopointers holds problems solved by two indices moving with purpose.
//
// PATTERN         Two Pointers
// WHEN TO USE     Sorted input + pair/triplet target; "in place"; palindromes.
// WASTE IT KILLS  Checking pairs that sortedness already proves hopeless.
//
// THREE SUB-SHAPES — know which one you are in:
//  1. Converging   (ends -> middle): pair sums, 3Sum, container, palindrome.
//  2. Fast/slow    (same direction): MoveZeroes, RemoveDuplicates — slow marks
//     the boundary of kept elements, fast scans ahead.
//  3. Partition    (three regions):  SortColors / Dutch National Flag.
package twopointers

import (
	"math"
	"slices"
)

// ---------------------------------------------------------------------------
// Shape 1: converging pointers
// ---------------------------------------------------------------------------

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func toLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

// IsPalindrome checks a string ignoring case and non-alphanumerics (LC125).
// O(n) time, O(1) space — no cleaned copy of the string is built.
func IsPalindrome(s string) bool {
	l, r := 0, len(s)-1
	for l < r {
		for l < r && !isAlnum(s[l]) {
			l++
		}
		for l < r && !isAlnum(s[r]) {
			r--
		}
		if toLower(s[l]) != toLower(s[r]) {
			return false
		}
		l++
		r--
	}
	return true
}

// TwoSumSorted finds the pair summing to target in a SORTED array (LC167).
// Returns 1-based indices, as the problem asks. O(n) time, O(1) space.
//
// WHY IT IS SAFE TO DISCARD: if the sum is too small, no smaller left element
// can help, so left must move. Each step eliminates one candidate forever.
func TwoSumSorted(nums []int, target int) []int {
	l, r := 0, len(nums)-1
	for l < r {
		switch sum := nums[l] + nums[r]; {
		case sum == target:
			return []int{l + 1, r + 1}
		case sum < target:
			l++
		default:
			r--
		}
	}
	return nil
}

// ThreeSum returns all unique triplets summing to zero (LC15). O(n²) time.
// NOTE: sorts nums in place — sortedness is what enables the inner two-pointer
// scan, and it is also what makes duplicate-skipping possible.
func ThreeSum(nums []int) [][]int {
	slices.Sort(nums)
	res := [][]int{}
	for i := 0; i < len(nums)-2; i++ {
		if nums[i] > 0 {
			break // sorted: the smallest of the three is positive, so is the sum
		}
		if i > 0 && nums[i] == nums[i-1] {
			continue // same anchor as last round would repeat its triplets
		}
		l, r := i+1, len(nums)-1
		for l < r {
			switch sum := nums[i] + nums[l] + nums[r]; {
			case sum < 0:
				l++
			case sum > 0:
				r--
			default:
				res = append(res, []int{nums[i], nums[l], nums[r]})
				l++
				r-- // move BOTH: reusing either element repeats this triplet
				for l < r && nums[l] == nums[l-1] {
					l++
				}
				for l < r && nums[r] == nums[r+1] {
					r--
				}
			}
		}
	}
	return res
}

// MaxArea is Container With Most Water (LC11). O(n) time, O(1) space.
//
// GREEDY JUSTIFICATION: area is limited by the SHORTER wall. Moving the taller
// wall inward can never beat the current area (width shrinks, height is still
// capped by the short wall), so the only move that can help is the short side.
func MaxArea(height []int) int {
	l, r, best := 0, len(height)-1, 0
	for l < r {
		best = max(best, (r-l)*min(height[l], height[r]))
		if height[l] < height[r] {
			l++
		} else {
			r--
		}
	}
	return best
}

// TrapBrute computes trapped rain water by rescanning for each bar. O(n²).
func TrapBrute(height []int) int {
	total := 0
	for i := range height {
		leftMax, rightMax := 0, 0
		for j := 0; j <= i; j++ {
			leftMax = max(leftMax, height[j])
		}
		for j := i; j < len(height); j++ {
			rightMax = max(rightMax, height[j])
		}
		total += min(leftMax, rightMax) - height[i]
	}
	return total
}

// Trap is Trapping Rain Water (LC42) in O(n) time, O(1) space.
//
// Water above bar i is min(maxLeft, maxRight) - height[i]. The insight: we do
// not need both maxima exactly — we only need the SMALLER one, and whichever
// side currently has the smaller running max is guaranteed to be the limiter.
// So advance that side and settle its water immediately.
func Trap(height []int) int {
	if len(height) == 0 {
		return 0
	}
	l, r := 0, len(height)-1
	leftMax, rightMax := height[l], height[r]
	water := 0
	for l < r {
		if leftMax < rightMax {
			l++
			leftMax = max(leftMax, height[l])
			water += leftMax - height[l]
		} else {
			r--
			rightMax = max(rightMax, height[r])
			water += rightMax - height[r]
		}
	}
	return water
}

// ---------------------------------------------------------------------------
// Shape 2: fast / slow write pointer
// ---------------------------------------------------------------------------

// MoveZeroes pushes zeros to the end, keeping the order of non-zeros (LC283).
// O(n) time, O(1) space. slow = where the next kept element belongs.
func MoveZeroes(nums []int) {
	slow := 0
	for fast, n := range nums {
		if n != 0 {
			nums[slow], nums[fast] = nums[fast], nums[slow]
			slow++
		}
	}
}

// RemoveDuplicates compacts a SORTED slice in place and returns the new length
// (LC26). Duplicates are adjacent once sorted, so one comparison suffices.
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	slow := 0
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast]
		}
	}
	return slow + 1
}

// IsSubsequence reports whether s is a subsequence of t (LC392). O(len(t)).
// Two pointers over two different strings — advance s only on a match.
func IsSubsequence(s, t string) bool {
	i := 0
	for j := 0; i < len(s) && j < len(t); j++ {
		if s[i] == t[j] {
			i++
		}
	}
	return i == len(s)
}

// ---------------------------------------------------------------------------
// Shape 3: three-way partition
// ---------------------------------------------------------------------------

// SortColors sorts an array of 0s, 1s and 2s in ONE pass (LC75).
// Dutch National Flag: [0,low) are 0s, [low,mid) are 1s, (high,n) are 2s.
//
// Do NOT advance mid after swapping with high: the value pulled in from the
// right is unexamined and could itself be a 0 or a 2.
func SortColors(nums []int) {
	low, mid, high := 0, 0, len(nums)-1
	for mid <= high {
		switch nums[mid] {
		case 0:
			nums[low], nums[mid] = nums[mid], nums[low]
			low++
			mid++
		case 1:
			mid++
		default: // 2
			nums[mid], nums[high] = nums[high], nums[mid]
			high--
		}
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/2Pointers/).
// The narrative lives in the JS files; only "GO NOTE" material is added here.
// ---------------------------------------------------------------------------

// RemoveElement compacts nums so the first k entries omit every val, and
// returns k (LC27). O(n) time, O(1) space. JS: removeElement.
//
// THE READ/WRITE POINTER PAIR: `fast` reads every element, `slow` marks where
// the next KEPT element goes. They are the same pointer pair as
// RemoveDuplicates above — this one just has a different keep-test.
//
// ⚠️ MUTATES nums, and everything past the returned length is garbage. The
// caller is expected to use nums[:k], which is why returning k matters.
func RemoveElement(nums []int, val int) int {
	slow := 0
	for _, v := range nums {
		if v != val {
			nums[slow] = v
			slow++
		}
	}
	return slow
}

// SortedSquares returns the squares of a SORTED slice, in sorted order (LC977).
// O(n) time, O(n) output. JS: sortedSquares.
//
// ⭐ WHY TWO POINTERS BEAT SORTING: squaring destroys the input's order
// (negatives become large), so the naive answer is "square then sort" at
// O(n log n). But the LARGEST square must come from one of the two ENDS —
// the most negative or the most positive value. So compare the ends, take the
// bigger square, and write it at the BACK of the output, filling right to
// left. Linear, no sort.
//
// Filling the result backwards is the key move: you always know the largest
// remaining value, never the smallest.
func SortedSquares(nums []int) []int {
	out := make([]int, len(nums))
	left, right := 0, len(nums)-1

	for i := len(nums) - 1; i >= 0; i-- {
		if abs(nums[left]) > abs(nums[right]) {
			out[i] = nums[left] * nums[left]
			left++
		} else {
			out[i] = nums[right] * nums[right]
			right--
		}
	}
	return out
}

// PairsWithSumZero returns the pairs summing to zero from a SORTED slice.
// O(n) time, O(1) space beyond the output. JS: pairsWithSumZero.
//
// The plainest possible statement of the converging-pointers idea: a sum too
// small can only be raised by moving the left pointer right, and a sum too
// large can only be lowered by moving the right pointer left. Because the
// input is sorted, neither move can skip a valid pair.
//
// ⚠️ REQUIRES SORTED INPUT and does not check — the sortedness is what makes
// the movement rule sound. On unsorted data it silently returns nonsense,
// which is worth saying out loud when this is asked.
func PairsWithSumZero(nums []int) [][]int {
	out := [][]int{}
	start, end := 0, len(nums)-1

	for start < end {
		sum := nums[start] + nums[end]
		switch {
		case sum == 0:
			out = append(out, []int{nums[start], nums[end]})
			start++
			end--
		case sum < 0:
			start++ // need a bigger sum
		default:
			end-- // need a smaller sum
		}
	}
	return out
}

// ThreeSumClosest returns the triple sum nearest to target (LC16).
// O(n²) time, O(1) extra space. JS: threeSumClosest.
//
// ThreeSum above looks for sums equal to zero; this one tracks the smallest
// DISTANCE to a target. Same sort-then-converge skeleton, with two differences
// worth naming:
//   - there is no de-duplication, because the answer is a number rather than a
//     list of triples, so a repeated triple costs nothing;
//   - an exact hit is an early return — distance 0 cannot be beaten.
//
// GO NOTE — the seed is nums[0]+nums[1]+nums[2] rather than a sentinel like
// math.MaxInt. That is deliberate: any "impossibly far" sentinel has to be
// compared with abs(), and abs(math.MinInt) overflows back to itself in
// two's complement. Seeding from real data avoids the whole question.
func ThreeSumClosest(nums []int, target int) int {
	if len(nums) < 3 {
		return 0
	}

	sorted := slices.Clone(nums) // do not disturb the caller's slice
	slices.Sort(sorted)

	closest := sorted[0] + sorted[1] + sorted[2]

	for i := 0; i < len(sorted)-2; i++ {
		left, right := i+1, len(sorted)-1
		for left < right {
			sum := sorted[i] + sorted[left] + sorted[right]

			if abs(sum-target) < abs(closest-target) {
				closest = sum
			}

			switch {
			case sum < target:
				left++
			case sum > target:
				right--
			default:
				return sum // exact hit — distance 0 is unbeatable
			}
		}
	}
	return closest
}

// FourSum returns every unique quadruple summing to target (LC18).
// O(n³) time. JS: fourSum.
//
// ⭐ THE GENERALISATION WORTH SEEING: ThreeSum is "fix one index, then run a
// two-pointer scan". FourSum is "fix TWO indices, then run the same scan".
// k-Sum in general is k-2 nested loops around one converging pass, which is
// O(n^(k-1)) — being able to state that pattern is a better answer than
// having memorised this one function.
//
// THE DE-DUPLICATION RULE, in all three places it appears: after committing to
// a value at a position, skip every later element EQUAL to it. Sorting is what
// makes duplicates adjacent and therefore skippable in O(1).
//
// GO NOTE — the loop bounds are written `i < len(sorted)-3`, which is safe in
// Go even when the slice is shorter than 4: len()-3 goes negative and the loop
// simply never runs. The JS twin relies on the same arithmetic. What would NOT
// be safe is indexing before that check, so the guard stays at the top.
func FourSum(nums []int, target int) [][]int {
	out := [][]int{}
	if len(nums) < 4 {
		return out
	}

	sorted := slices.Clone(nums)
	slices.Sort(sorted)

	for i := 0; i < len(sorted)-3; i++ {
		if i > 0 && sorted[i] == sorted[i-1] {
			continue // skip a duplicate first element
		}
		for j := i + 1; j < len(sorted)-2; j++ {
			if j > i+1 && sorted[j] == sorted[j-1] {
				continue // skip a duplicate second element
			}

			left, right := j+1, len(sorted)-1
			need := target - sorted[i] - sorted[j]

			for left < right {
				sum := sorted[left] + sorted[right]
				switch {
				case sum == need:
					out = append(out, []int{sorted[i], sorted[j], sorted[left], sorted[right]})
					// Skip duplicates on BOTH sides before stepping in.
					for left < right && sorted[left] == sorted[left+1] {
						left++
					}
					for left < right && sorted[right] == sorted[right-1] {
						right--
					}
					left++
					right--
				case sum < need:
					left++
				default:
					right--
				}
			}
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// The stock family — one state machine, four constraint sets
// ---------------------------------------------------------------------------

// MaxProfitTwoTransactions allows AT MOST TWO buy/sell pairs (LC123).
// O(n) time, O(1) space. JS: maxProfitTwoTransactions.
//
// ⭐ FOUR STATES INSTEAD OF TWO. The unlimited version (slidingwindow.MaxProfit
// and MaxProfitUnlimited) needs only "holding" and "not holding". Capping the
// transaction count means you must also track WHICH transaction you are on:
//
//	buy1  — bought once, still holding
//	sell1 — completed one transaction
//	buy2  — bought a second time (funded by sell1's profit)
//	sell2 — completed both
//
// The chain buy1 -> sell1 -> buy2 -> sell2 is what enforces "at most two":
// buy2 can only ever draw on sell1's proceeds, so a third purchase has nowhere
// to come from. The answer is sell2 because completing fewer transactions is
// always available (each state keeps its own max), so sell2 >= sell1 >= 0.
//
// GO NOTE — unlike MaxProfitCooldown in the dp package, this deliberately does
// NOT snapshot yesterday's values. Reading the just-updated buy1 when
// computing sell1 is CORRECT here: it models buying and selling on the same
// day, which is a no-op worth zero profit and so cannot inflate the answer.
// The cooldown problem is different because same-day trading there would
// illegally skip the rest day. Knowing which of the two you are in is the
// whole subtlety of this family.
func MaxProfitTwoTransactions(prices []int) int {
	if len(prices) < 2 {
		return 0
	}

	buy1, sell1 := -prices[0], 0
	buy2, sell2 := -prices[0], 0

	for _, price := range prices[1:] {
		buy1 = max(buy1, -price)       // first purchase
		sell1 = max(sell1, buy1+price) // first sale
		buy2 = max(buy2, sell1-price)  // second purchase, funded by sell1
		sell2 = max(sell2, buy2+price) // second sale
	}
	return sell2
}

// MaxProfitKTransactions allows AT MOST k buy/sell pairs (LC188).
// O(n·k) time, O(k) space. JS: maxProfitKTransactions.
//
// The general case of MaxProfitTwoTransactions: instead of four named
// variables, keep buy[j] and sell[j] for each transaction level j.
//
// ⭐ THE k >= n/2 SHORT-CIRCUIT IS NOT AN OPTIMISATION — IT IS A CORRECTNESS
// AND FEASIBILITY GUARD. Each transaction needs at least two days, so more
// than n/2 transactions can never all be used; beyond that cap the answer is
// exactly the UNLIMITED one. Without the check, LC188's large k (up to 10⁹)
// would allocate a 10⁹-entry table and time out.
//
// ⚠️ THE LOOP MUST COUNT DOWN over j. Going upward would let sell[j-1] already
// include today's trade when buy[j] reads it, permitting two transactions to
// complete on the same day. This is the same backward-loop rule as 0/1
// knapsack in the dp package — the direction IS the constraint.
//
// GO NOTE — buy is seeded with math.MinInt/2, not math.MinInt. The halved
// value still behaves as "impossibly bad", but leaves headroom so that
// buy[j]+price cannot overflow into a large POSITIVE number and win the max.
// A sentinel you do arithmetic on must never sit at the type's edge.
func MaxProfitKTransactions(prices []int, k int) int {
	n := len(prices)
	if n < 2 || k <= 0 {
		return 0
	}

	// More than n/2 transactions is unreachable — fall back to unlimited.
	if k >= n/2 {
		profit := 0
		for i := 1; i < n; i++ {
			if gain := prices[i] - prices[i-1]; gain > 0 {
				profit += gain // take every upward step
			}
		}
		return profit
	}

	buy := make([]int, k+1)
	sell := make([]int, k+1)
	for j := range buy {
		buy[j] = math.MinInt / 2 // see GO NOTE: headroom against overflow
	}

	for _, price := range prices {
		for j := k; j >= 1; j-- { // DOWNWARD — see the warning above
			sell[j] = max(sell[j], buy[j]+price)
			buy[j] = max(buy[j], sell[j-1]-price)
		}
	}
	return sell[k]
}

// MaxProfitWithFee allows unlimited transactions but charges `fee` per
// completed sale (LC714). O(n) time, O(1) space. JS: maxProfitWithFee.
//
// Back to two states, because the transaction count is unlimited again — the
// fee is simply subtracted when a sale completes. That one subtraction is the
// whole difference from the unlimited version, and it changes the behaviour
// qualitatively: with a fee, small price wiggles are no longer worth trading,
// so the optimal strategy holds through them.
//
// Charging the fee on SALE (rather than on purchase) is a convention; charging
// it on purchase gives the same total for any completed round trip, but
// differs at the boundary if you end while still holding — and since you never
// profit by ending held, sale-side is the cleaner place for it.
func MaxProfitWithFee(prices []int, fee int) int {
	if len(prices) < 2 {
		return 0
	}

	hold, sold := -prices[0], 0

	for _, price := range prices[1:] {
		previousHold, previousSold := hold, sold
		hold = max(previousHold, previousSold-price)     // buy, or keep holding
		sold = max(previousSold, previousHold+price-fee) // sell and pay the fee
	}
	return sold
}

// abs is the int absolute value Go's stdlib does not provide (math.Abs is
// float64-only, and round-tripping large ints through float64 loses precision).
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
