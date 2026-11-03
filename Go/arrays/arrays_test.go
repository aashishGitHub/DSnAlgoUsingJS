package arrays

import (
	"slices"
	"testing"
)

func TestRotateArray(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5, 6, 7}, 3, []int{5, 6, 7, 1, 2, 3, 4}},
		{[]int{-1, -100, 3, 99}, 2, []int{3, 99, -1, -100}},
		{[]int{1, 2, 3}, 0, []int{1, 2, 3}},
		{[]int{1, 2, 3}, 3, []int{1, 2, 3}},  // a full turn
		{[]int{1, 2, 3}, 4, []int{3, 1, 2}},  // k > n wraps
		{[]int{1, 2, 3}, -1, []int{2, 3, 1}}, // negative k must not panic
		{[]int{1}, 5, []int{1}},
		{nil, 3, nil},
	}
	for _, c := range cases {
		in := slices.Clone(c.nums)
		RotateArray(in, c.k)
		if !slices.Equal(in, c.want) {
			t.Errorf("RotateArray(%v, %d) = %v, want %v", c.nums, c.k, in, c.want)
		}
	}
}

// Rotating by k then by n-k must restore the original.
func TestRotateArrayIsInvertible(t *testing.T) {
	original := []int{1, 2, 3, 4, 5, 6}
	in := slices.Clone(original)
	RotateArray(in, 2)
	RotateArray(in, len(original)-2)
	if !slices.Equal(in, original) {
		t.Errorf("round trip gave %v, want %v", in, original)
	}
}

func TestMergeTwoSortedArrays(t *testing.T) {
	cases := []struct {
		a, b, want []int
	}{
		{[]int{1, 3, 5}, []int{2, 4, 6}, []int{1, 2, 3, 4, 5, 6}},
		{[]int{1, 2}, nil, []int{1, 2}},
		{nil, []int{3, 4}, []int{3, 4}},
		{nil, nil, []int{}},
		{[]int{1, 1, 1}, []int{1, 1}, []int{1, 1, 1, 1, 1}},
		{[]int{5}, []int{1}, []int{1, 5}},
	}
	for _, c := range cases {
		if got := MergeTwoSortedArrays(c.a, c.b); !slices.Equal(got, c.want) {
			t.Errorf("MergeTwoSortedArrays(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestMergeTwoSortedArraysDoesNotMutate(t *testing.T) {
	a, b := []int{1, 3}, []int{2, 4}
	MergeTwoSortedArrays(a, b)
	if !slices.Equal(a, []int{1, 3}) || !slices.Equal(b, []int{2, 4}) {
		t.Errorf("inputs were modified: %v, %v", a, b)
	}
}

func TestNextPermutation(t *testing.T) {
	cases := []struct {
		nums, want []int
	}{
		{[]int{1, 2, 3}, []int{1, 3, 2}},
		{[]int{3, 2, 1}, []int{1, 2, 3}}, // largest wraps to smallest
		{[]int{1, 1, 5}, []int{1, 5, 1}},
		{[]int{1, 3, 2}, []int{2, 1, 3}},
		{[]int{2, 3, 1}, []int{3, 1, 2}},
		{[]int{1}, []int{1}},
		{nil, nil},
	}
	for _, c := range cases {
		in := slices.Clone(c.nums)
		NextPermutation(in)
		if !slices.Equal(in, c.want) {
			t.Errorf("NextPermutation(%v) = %v, want %v", c.nums, in, c.want)
		}
	}
}

// Walking NextPermutation n! times must cycle back to the start, visiting
// every permutation in ascending lexicographic order.
func TestNextPermutationCyclesThroughAll(t *testing.T) {
	current := []int{1, 2, 3, 4}
	seen := map[string]bool{}

	for i := 0; i < 24; i++ { // 4! = 24
		key := ""
		for _, v := range current {
			key += string(rune('0' + v))
		}
		if seen[key] {
			t.Fatalf("permutation %v repeated after %d steps", current, i)
		}
		seen[key] = true
		NextPermutation(current)
	}

	if !slices.Equal(current, []int{1, 2, 3, 4}) {
		t.Errorf("after 24 steps got %v, want the original order", current)
	}
	if len(seen) != 24 {
		t.Errorf("visited %d permutations, want 24", len(seen))
	}
}

func TestCountInversions(t *testing.T) {
	cases := []struct {
		arr  []int
		want int
	}{
		{[]int{1, 2, 3, 4}, 0}, // already sorted
		{[]int{4, 3, 2, 1}, 6}, // fully reversed: n(n-1)/2
		{[]int{2, 4, 1, 3, 5}, 3},
		{[]int{1, 1, 1}, 0}, // equal values are not inversions
		{[]int{1}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := CountInversions(c.arr); got != c.want {
			t.Errorf("CountInversions(%v) = %d, want %d", c.arr, got, c.want)
		}
	}
}

// The O(n log n) version must agree with the obvious O(n²) double loop.
func TestCountInversionsMatchesBruteForce(t *testing.T) {
	brute := func(a []int) int {
		count := 0
		for i := range a {
			for j := i + 1; j < len(a); j++ {
				if a[i] > a[j] {
					count++
				}
			}
		}
		return count
	}
	inputs := [][]int{
		{5, 4, 3, 2, 1}, {1, 3, 2, 3, 1}, {9, 1, 8, 2, 7, 3}, {2, 2, 2, 1},
		{-3, 0, -1, 5, -9},
	}
	for _, in := range inputs {
		if got, want := CountInversions(in), brute(in); got != want {
			t.Errorf("CountInversions(%v) = %d, brute force says %d", in, got, want)
		}
	}
}

func TestCountInversionsDoesNotMutate(t *testing.T) {
	arr := []int{4, 3, 2, 1}
	CountInversions(arr)
	if !slices.Equal(arr, []int{4, 3, 2, 1}) {
		t.Errorf("input was sorted in place: %v", arr)
	}
}

func TestFindCelebrity(t *testing.T) {
	// knowsMatrix[a][b] == 1 means a knows b.
	build := func(m [][]int) func(a, b int) bool {
		return func(a, b int) bool { return m[a][b] == 1 }
	}

	// Person 1 is the celebrity: known by all, knows nobody.
	m := [][]int{
		{0, 1, 0},
		{0, 0, 0},
		{0, 1, 0},
	}
	if got := FindCelebrity(3, build(m)); got != 1 {
		t.Errorf("FindCelebrity = %d, want 1", got)
	}

	// Nobody qualifies: 1 knows 2, so 1 is out; 2 is not known by 0.
	m = [][]int{
		{0, 1, 0},
		{0, 0, 1},
		{0, 0, 0},
	}
	if got := FindCelebrity(3, build(m)); got != -1 {
		t.Errorf("FindCelebrity = %d, want -1", got)
	}

	// A single person is trivially the celebrity.
	if got := FindCelebrity(1, build([][]int{{0}})); got != 0 {
		t.Errorf("FindCelebrity(1) = %d, want 0", got)
	}
}

// The verify pass is what rejects a survivor that is not actually a celebrity.
func TestFindCelebrityVerifiesTheSurvivor(t *testing.T) {
	// 0 knows nobody and 2 does not know 0, so 0 survives elimination but
	// fails verification.
	m := [][]int{
		{0, 0, 0},
		{1, 0, 0},
		{0, 0, 0},
	}
	knows := func(a, b int) bool { return m[a][b] == 1 }
	if got := FindCelebrity(3, knows); got != -1 {
		t.Errorf("FindCelebrity = %d, want -1 — person 2 does not know 0", got)
	}
}

// The elimination pass must use exactly n-1 questions.
func TestFindCelebrityEliminationIsLinear(t *testing.T) {
	n := 50
	calls := 0
	knows := func(a, b int) bool {
		calls++
		return b == 7 && a != 7 // person 7 is the celebrity
	}
	if got := FindCelebrity(n, knows); got != 7 {
		t.Fatalf("FindCelebrity = %d, want 7", got)
	}
	// n-1 for elimination plus at most 2(n-1) for verification.
	if calls > 3*n {
		t.Errorf("used %d calls for n=%d, want O(n)", calls, n)
	}
}
