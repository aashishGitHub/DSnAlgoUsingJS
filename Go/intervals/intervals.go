// Package intervals sorts ranges so overlaps become adjacent.
//
// PATTERN         Merge Intervals (sort + single sweep)
// WHEN TO USE     meetings, bookings, ranges, "merge", "how many rooms".
// WASTE IT KILLS  Comparing all O(n²) interval pairs.
//
// THE ONE DECISION THAT DEFINES THE PROBLEM: sort by START or by END?
//   - by START: you are building/merging a combined range  (Merge, Insert)
//   - by END:   you are greedily keeping as many as possible (EraseOverlap)
//
// Getting this backwards is the single most common failure on this pattern.
package intervals

import (
	"cmp"
	"slices"
)

// sortedCopy returns intervals sorted by the chosen field without disturbing
// the caller's slice.
//
// GO GOTCHA: copy() on a [][]int is SHALLOW — it duplicates the outer headers
// but the inner slices are still shared. Sorting the copy is therefore safe
// (only headers move), but writing to iv[1] would be visible to the caller. So
// every function below allocates fresh inner slices before mutating one.
func sortedCopy(intervals [][]int, byIndex int) [][]int {
	out := make([][]int, len(intervals))
	copy(out, intervals)
	slices.SortFunc(out, func(a, b []int) int { return cmp.Compare(a[byIndex], b[byIndex]) })
	return out
}

// Merge combines all overlapping intervals (LC56). O(n log n) time.
//
// AFTER SORTING BY START, an interval can only overlap its immediate
// predecessor in the output — so one sweep suffices and no lookback is needed.
// Touching ranges ([1,4] and [4,5]) count as overlapping here; ask which
// convention the interviewer wants, since `<` vs `<=` is the whole difference.
func Merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return nil
	}
	sorted := sortedCopy(intervals, 0)
	out := [][]int{{sorted[0][0], sorted[0][1]}} // fresh copy: safe to mutate
	for _, iv := range sorted[1:] {
		last := out[len(out)-1]
		if iv[0] <= last[1] {
			last[1] = max(last[1], iv[1]) // extend; nested intervals need max
		} else {
			out = append(out, []int{iv[0], iv[1]})
		}
	}
	return out
}

// Insert adds one interval into an already sorted, non-overlapping list (LC57).
// O(n) — no sort needed, which is the point of the exercise.
//
// THREE PHASES: copy everything strictly before, absorb everything that
// touches, copy everything strictly after.
func Insert(intervals [][]int, newInterval []int) [][]int {
	out := [][]int{}
	i, n := 0, len(intervals)

	for i < n && intervals[i][1] < newInterval[0] {
		out = append(out, intervals[i]) // ends before the new one starts
		i++
	}
	merged := []int{newInterval[0], newInterval[1]}
	for i < n && intervals[i][0] <= merged[1] {
		merged[0] = min(merged[0], intervals[i][0])
		merged[1] = max(merged[1], intervals[i][1])
		i++
	}
	out = append(out, merged)
	for i < n {
		out = append(out, intervals[i])
		i++
	}
	return out
}

// EraseOverlapIntervals returns the minimum removals to make the rest
// non-overlapping (LC435). O(n log n).
//
// SORT BY END, and the greedy choice is provably optimal: among intervals that
// conflict, keeping the one that finishes earliest leaves the most room for
// everything after it. This is the classic activity-selection argument.
func EraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}
	sorted := sortedCopy(intervals, 1) // by END
	kept, end := 1, sorted[0][1]
	for _, iv := range sorted[1:] {
		if iv[0] >= end { // starts after the last kept one finished
			kept++
			end = iv[1]
		}
	}
	return len(intervals) - kept
}

// CanAttendMeetings reports whether no two meetings overlap (LC252).
func CanAttendMeetings(intervals [][]int) bool {
	sorted := sortedCopy(intervals, 0)
	for i := 1; i < len(sorted); i++ {
		if sorted[i][0] < sorted[i-1][1] {
			return false
		}
	}
	return true
}

// MinMeetingRooms returns the peak number of concurrent meetings (LC253).
// O(n log n) time, O(n) space. Also known as "minimum platforms".
//
// THE REFRAME THAT MAKES IT EASY: you do not care WHICH meeting is in which
// room, only how many are running at once. So decouple the endpoints: sort all
// starts and all ends separately, then sweep chronologically. Every start adds
// a room, every end frees one, and the answer is the high-water mark.
//
// `ends[j] <= starts[i]` treats a room freed at 10:00 as reusable at 10:00.
// Flip to `<` if the interviewer wants cleanup time between meetings.
func MinMeetingRooms(intervals [][]int) int {
	starts := make([]int, 0, len(intervals))
	ends := make([]int, 0, len(intervals))
	for _, iv := range intervals {
		starts = append(starts, iv[0])
		ends = append(ends, iv[1])
	}
	slices.Sort(starts)
	slices.Sort(ends)

	rooms, best, j := 0, 0, 0
	for i := 0; i < len(starts); i++ {
		for j < len(ends) && ends[j] <= starts[i] {
			rooms-- // a meeting finished before this one starts
			j++
		}
		rooms++
		best = max(best, rooms)
	}
	return best
}

// IntervalIntersection intersects two sorted interval lists (LC986). O(m+n).
//
// TWO POINTERS OVER TWO LISTS: the overlap of the two front intervals is
// [max(starts), min(ends)], non-empty only when lo <= hi. Then advance whichever
// interval ends first — it can have no further intersections.
func IntervalIntersection(a, b [][]int) [][]int {
	out := [][]int{}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		lo := max(a[i][0], b[j][0])
		hi := min(a[i][1], b[j][1])
		if lo <= hi {
			out = append(out, []int{lo, hi})
		}
		if a[i][1] < b[j][1] {
			i++
		} else {
			j++
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/MergeIntervals/).
// The narrative lives in the JS files; only "GO NOTE" material is added here.
// ---------------------------------------------------------------------------

// IntervalsOverlap reports whether two closed intervals share any point.
// O(1). JS: intervalsOverlap.
//
// ⭐ THE PREDICATE THE WHOLE PATTERN IS BUILT ON, and it is worth deriving
// once rather than memorising: two intervals overlap iff
//
//	a.start <= b.end  AND  b.start <= a.end
//
// The reason that is easier to get right than the alternatives: there are only
// TWO ways NOT to overlap — a entirely left of b, or a entirely right of b.
// Negating "a.end < b.start OR b.end < a.start" gives exactly the form above.
// Enumerating the four overlap arrangements instead is where people slip.
func IntervalsOverlap(a, b []int) bool {
	return a[0] <= b[1] && b[0] <= a[1]
}

// IsIntervalCovered reports whether `covered` sits entirely inside `covering`.
// O(1). JS: isIntervalCovered.
//
// Note this is CONTAINMENT, strictly stronger than IntervalsOverlap above:
// both endpoints must be inside, not merely one point in common.
func IsIntervalCovered(covered, covering []int) bool {
	return covering[0] <= covered[0] && covered[1] <= covering[1]
}

// SortIntervalsByStart returns a copy sorted by start. JS: sortIntervalsByStart.
//
// GO NOTE — ⚠️ THE JS TWIN MUTATES, THIS ONE DOES NOT. JavaScript's
// Array.prototype.sort sorts IN PLACE and returns the same array, so the JS
// `sortIntervalsByStart` reorders the caller's data as a side effect. Go's
// slices.SortFunc also sorts in place, so the equivalent-looking code would
// have the same side effect — which is why this returns a sortedCopy instead.
// See sortedCopy's own note about copy() on a [][]int being shallow.
func SortIntervalsByStart(intervals [][]int) [][]int {
	return sortedCopy(intervals, 0)
}

// SortIntervalsByEnd returns a copy sorted by end. JS: sortIntervalsByEnd.
//
// Which of these two you reach for IS the problem, per the package header:
// sort by start to build a combined range, by end to keep as many as possible.
func SortIntervalsByEnd(intervals [][]int) [][]int {
	return sortedCopy(intervals, 1)
}

// FindMinArrowShots is LC452: the fewest arrows to burst every balloon, where
// one arrow at position x bursts any balloon whose range contains x.
// O(n log n) time. JS: findMinArrowShots.
//
// SORT BY END — this is the "keep as many as possible" family, the same greedy
// as EraseOverlapIntervals above. Shoot at the EARLIEST end among the
// remaining balloons: that arrow bursts every balloon that starts before it,
// and no other single position can do better. Any balloon starting after it
// needs a new arrow.
//
// Note the comparison is `start > end` and not `>=`: the intervals are CLOSED,
// so a balloon starting exactly where the arrow flew is still burst by it.
// Using >= over-counts arrows on touching intervals.
func FindMinArrowShots(points [][]int) int {
	if len(points) == 0 {
		return 0
	}

	sorted := sortedCopy(points, 1) // by END
	arrows := 1
	arrowAt := sorted[0][1]

	for _, p := range sorted[1:] {
		if p[0] > arrowAt { // starts strictly after the last arrow → need another
			arrows++
			arrowAt = p[1]
		}
	}
	return arrows
}

// RemoveCoveredIntervals is LC1288: how many intervals remain after deleting
// every interval covered by another. O(n log n) time. JS: removeCoveredIntervals.
//
// ⭐ THE TWO-KEY SORT IS THE WHOLE TRICK: sort by start ASCENDING, and on ties
// by end DESCENDING. That tie-break puts the LONGEST interval first among
// those sharing a start, so a shorter one with the same start is correctly
// seen as covered. Sort ties the other way and [1,4] would be judged covered
// by [1,2] — the classic wrong answer here.
//
// After that sort, start is non-decreasing, so an interval survives exactly
// when its end EXCEEDS every end seen so far.
//
// GO NOTE — slices.SortFunc takes a three-way comparison returning a negative
// number, zero, or a positive number, not a boolean "less" as sort.Slice does.
// cmp.Compare produces it, and cmp.Or chains the keys: the first non-zero
// result wins, which is the idiomatic way to express a multi-key sort.
func RemoveCoveredIntervals(intervals [][]int) int {
	if len(intervals) <= 1 {
		return len(intervals)
	}

	sorted := make([][]int, len(intervals))
	copy(sorted, intervals)
	slices.SortFunc(sorted, func(a, b []int) int {
		return cmp.Or(
			cmp.Compare(a[0], b[0]), // start ascending
			cmp.Compare(b[1], a[1]), // ...then end DESCENDING (note the swap)
		)
	})

	count := 1
	previousEnd := sorted[0][1]
	for _, iv := range sorted[1:] {
		if iv[1] > previousEnd { // reaches further than anything so far → survives
			count++
			previousEnd = iv[1]
		}
	}
	return count
}

// EmployeeFreeTime is LC759: given each employee's sorted busy intervals,
// return the intervals when EVERYONE is free. O(n log n) time.
// JS: employeeFreeTime.
//
// THE REDUCTION, which is the point of the problem: "when is everyone free?"
// is the complement of "when is anyone busy". So flatten every employee's
// intervals into one pile, Merge them (a solved problem), and the answer is
// the GAPS between consecutive merged blocks. Do not try to intersect the
// free time of each employee pairwise — that is the trap, and it is both
// harder and slower.
//
// Only gaps strictly greater than zero count, so intervals that merely touch
// ([1,2] and [2,3]) produce no free time.
func EmployeeFreeTime(schedule [][][]int) [][]int {
	all := [][]int{}
	for _, employee := range schedule {
		all = append(all, employee...)
	}
	if len(all) == 0 {
		return [][]int{}
	}

	merged := Merge(all) // reuse the solved problem

	free := [][]int{}
	for i := 1; i < len(merged); i++ {
		gapStart, gapEnd := merged[i-1][1], merged[i][0]
		if gapStart < gapEnd { // strictly positive gap only
			free = append(free, []int{gapStart, gapEnd})
		}
	}
	return free
}
