// Package arrays covers in-place array surgery: rotation, merging, permutation
// and inversion counting.
//
// PATTERN         Index arithmetic and controlled swapping
// WHEN TO USE     "rotate", "merge in place", "next permutation", "count pairs
// out of order", and anything asking for O(1) extra space on an array.
// WASTE IT KILLS  Allocating a second array when a reversal or a swap will do.
//
// ⭐ THE REVERSAL TRICK, worth knowing before you need it: reversing three
// ranges rotates an array in place. Reverse the whole thing, then reverse each
// of the two pieces, and the pieces come out in their original order but
// swapped positions. It appears in RotateArray below and in NextPermutation's
// final step, and it is the standard way to turn "shift everything" from O(n)
// space into O(1).
//
// ⚠️ MUTATION IS THE NORM IN THIS PACKAGE. A []int argument is a view onto the
// caller's array, so a function that swaps elements changes the caller's data.
// Every function below says whether it mutates; the ones that do not allocate
// explicitly and say so.
//
// This package mirrors the JavaScript tree's Arrays/ folder.
package arrays

import "slices"

// reverse reverses arr[start..end] in place. The primitive the rest of this
// package is built from.
func reverse(arr []int, start, end int) {
	for start < end {
		arr[start], arr[end] = arr[end], arr[start]
		start++
		end--
	}
}

// RotateArray rotates nums right by k positions, in place (LC189).
// O(n) time, O(1) space. JS: rotateArray.
//
// ⭐ THREE REVERSALS, NO EXTRA ARRAY:
//
//	[1,2,3,4,5,6,7], k = 3
//	reverse all      -> [7,6,5,4,3,2,1]
//	reverse first k  -> [5,6,7,4,3,2,1]
//	reverse the rest -> [5,6,7,1,2,3,4]   ✓
//
// The intuition: reversing everything puts the two blocks in the right
// PLACES but backwards; reversing each block individually fixes the order
// within them.
//
// GO NOTE — k is normalised with ((k % n) + n) % n, the double modulo. Go's %
// keeps the sign of the dividend, so -1 % 7 is -1, not 6, and a negative index
// would panic. This is the same guard as in fastslowpointers.CircularArrayLoop,
// and it is needed in JavaScript for the identical reason.
//
// ⚠️ MUTATES nums.
func RotateArray(nums []int, k int) {
	n := len(nums)
	if n == 0 {
		return
	}

	k = ((k % n) + n) % n // see GO NOTE
	if k == 0 {
		return
	}

	reverse(nums, 0, n-1) // 1. the whole array
	reverse(nums, 0, k-1) // 2. the first k
	reverse(nums, k, n-1) // 3. the rest
}

// MergeTwoSortedArrays returns a new sorted slice containing both inputs.
// O(m+n) time, O(m+n) space. JS: mergeTwoSortedArrays.
//
// The merge step of merge sort, on its own. Because both inputs are sorted, the
// smaller of the two front elements is the smallest remaining overall — so one
// pass with two pointers suffices and no comparison is ever repeated.
//
// Concatenating and sorting would be O((m+n) log(m+n)); exploiting the existing
// order is what buys the linear time. That is the whole point of the problem.
//
// Does NOT mutate its inputs. (LC88 asks for the in-place variant, where you
// fill the first array BACKWARDS from its end — going forwards would overwrite
// elements you have not read yet.)
func MergeTwoSortedArrays(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}

	// At most one input remains; append it wholesale.
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}

// NextPermutation rearranges nums into the next lexicographically greater
// permutation, or the smallest one if none exists (LC31).
// O(n) time, O(1) space. JS: nextPermutation.
//
// ⭐ THE ALGORITHM IS THREE STEPS, AND THE REASONING IS WORTH MORE THAN THE
// CODE. A suffix that is entirely DESCENDING is already the largest
// arrangement of those elements, so nothing inside it can be improved — the
// change must happen just before it.
//
//  1. Scan from the right for the first index i where nums[i] < nums[i+1].
//     That is the last position that can be increased. (If there is none, the
//     whole array is descending, i.e. the largest permutation — so wrap around
//     by reversing it into the smallest.)
//  2. Find the RIGHTMOST element greater than nums[i] and swap them. Because
//     the suffix is descending, that element is the smallest value that still
//     increases position i — any larger choice would overshoot the "next"
//     permutation.
//  3. The suffix is still descending, and it must now be as SMALL as possible,
//     so reverse it into ascending order.
//
// DRY-RUN [1,2,3] -> [1,3,2];  [3,2,1] -> [1,2,3];  [1,1,5] -> [1,5,1]
//
// ⚠️ MUTATES nums, matching LeetCode's signature.
func NextPermutation(nums []int) {
	n := len(nums)

	// 1. The last index that can be increased.
	i := n - 2
	for i >= 0 && nums[i] >= nums[i+1] {
		i--
	}

	if i < 0 {
		reverse(nums, 0, n-1) // entirely descending: wrap to the smallest
		return
	}

	// 2. The rightmost element greater than nums[i].
	j := n - 1
	for nums[j] <= nums[i] {
		j--
	}
	nums[i], nums[j] = nums[j], nums[i]

	// 3. Make the suffix as small as possible.
	reverse(nums, i+1, n-1)
}

// CountInversions counts pairs (i, j) with i < j and arr[i] > arr[j].
// O(n log n) time, O(n) space. JS: countInversions.
//
// ⭐ WHY MERGE SORT COUNTS THEM FOR FREE — the insight the problem exists to
// teach. During a merge, if the front of the RIGHT half is smaller than the
// front of the left half, then that right element is smaller than EVERY
// remaining element of the left half. So it forms an inversion with all of
// them at once, and you add `len(left) - i` in one step rather than counting
// them individually.
//
// That is what turns the obvious O(n²) double loop into O(n log n): the sort's
// own structure groups the inversions into batches.
//
// Does NOT mutate the input — it sorts a copy.
func CountInversions(arr []int) int {
	working := slices.Clone(arr) // keep the caller's slice intact
	buffer := make([]int, len(working))
	count := 0

	var mergeSort func(lo, hi int)
	mergeSort = func(lo, hi int) {
		if lo >= hi {
			return
		}
		mid := lo + (hi-lo)/2
		mergeSort(lo, mid)
		mergeSort(mid+1, hi)

		// Merge working[lo..mid] with working[mid+1..hi], counting as we go.
		copy(buffer[lo:hi+1], working[lo:hi+1])
		i, j, k := lo, mid+1, lo

		for i <= mid && j <= hi {
			if buffer[i] <= buffer[j] {
				working[k] = buffer[i]
				i++
			} else {
				// buffer[j] is smaller than every remaining left element.
				count += mid - i + 1
				working[k] = buffer[j]
				j++
			}
			k++
		}
		for i <= mid {
			working[k] = buffer[i]
			i++
			k++
		}
		for j <= hi {
			working[k] = buffer[j]
			j++
			k++
		}
	}

	mergeSort(0, len(working)-1)
	return count
}

// FindCelebrity finds the one person known by everyone who knows nobody, or
// -1 (LC277). O(n) calls to knows, O(1) space. JS: findCelebrity.
//
// ⭐ THE ELIMINATION PASS IS THE WHOLE TRICK. The naive solution asks knows()
// for all n² ordered pairs. Instead, note what ONE question eliminates:
//
//	knows(a, b) == true  -> a knows someone, so a is NOT the celebrity
//	knows(a, b) == false -> b is not known by a, so b is NOT the celebrity
//
// Either answer eliminates exactly one candidate, so n-1 questions leave a
// single survivor. That survivor is the only POSSIBLE celebrity — but it is
// not yet verified, because the elimination pass never asked about the pairs
// it skipped. A second pass of 2(n-1) checks confirms or rejects it.
//
// ⚠️ THE VERIFY PASS IS NOT OPTIONAL. If no celebrity exists, the first pass
// still produces a survivor; returning it unchecked is the standard wrong
// answer.
//
// GO NOTE — `knows` arrives as a func(int, int) bool. Functions are first-class
// values in Go exactly as in JS, so this needs no interface or callback object.
func FindCelebrity(n int, knows func(a, b int) bool) int {
	// Pass 1: eliminate down to one candidate.
	candidate := 0
	for i := 1; i < n; i++ {
		if knows(candidate, i) {
			candidate = i // the candidate knows someone, so i survives instead
		}
	}

	// Pass 2: verify — see the warning above.
	for i := 0; i < n; i++ {
		if i == candidate {
			continue
		}
		if knows(candidate, i) || !knows(i, candidate) {
			return -1
		}
	}
	return candidate
}
