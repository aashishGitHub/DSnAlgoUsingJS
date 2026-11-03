package twopointers

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"A man, a plan, a canal: Panama", true},
		{"race a car", false},
		{" ", true},
		{"", true},
		{".,", true}, // all separators — the pointers must not run past each other
		{"0P", false},
	}
	for _, c := range cases {
		if got := IsPalindrome(c.s); got != c.want {
			t.Errorf("IsPalindrome(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestTwoSumSorted(t *testing.T) {
	if got := TwoSumSorted([]int{2, 7, 11, 15}, 9); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("TwoSumSorted = %v, want [1 2]", got)
	}
	if got := TwoSumSorted([]int{2, 3, 4}, 6); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("TwoSumSorted = %v, want [1 3]", got)
	}
	if got := TwoSumSorted([]int{-1, 0}, -1); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("TwoSumSorted = %v, want [1 2]", got)
	}
	if got := TwoSumSorted([]int{1, 2}, 99); got != nil {
		t.Errorf("TwoSumSorted = %v, want nil", got)
	}
}

func TestThreeSum(t *testing.T) {
	got := ThreeSum([]int{-1, 0, 1, 2, -1, -4})
	want := [][]int{{-1, -1, 2}, {-1, 0, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ThreeSum = %v, want %v", got, want)
	}
	if got := ThreeSum([]int{0, 0, 0, 0}); !reflect.DeepEqual(got, [][]int{{0, 0, 0}}) {
		t.Errorf("ThreeSum all zeros = %v (duplicate skipping failed)", got)
	}
	if got := ThreeSum([]int{1, 2, 3}); len(got) != 0 {
		t.Errorf("ThreeSum = %v, want empty", got)
	}
	if got := ThreeSum([]int{0}); len(got) != 0 {
		t.Errorf("ThreeSum short input = %v, want empty", got)
	}
}

func TestMaxArea(t *testing.T) {
	if got := MaxArea([]int{1, 8, 6, 2, 5, 4, 8, 3, 7}); got != 49 {
		t.Errorf("MaxArea = %d, want 49", got)
	}
	if got := MaxArea([]int{1, 1}); got != 1 {
		t.Errorf("MaxArea = %d, want 1", got)
	}
}

func TestTrap(t *testing.T) {
	cases := []struct {
		height []int
		want   int
	}{
		{[]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
		{[]int{4, 2, 0, 3, 2, 5}, 9},
		{[]int{3, 0, 2, 0, 4}, 7},
		{nil, 0},
		{[]int{5}, 0},
	}
	for _, c := range cases {
		if got := Trap(c.height); got != c.want {
			t.Errorf("Trap(%v) = %d, want %d", c.height, got, c.want)
		}
		// Cross-check the O(1)-space version against the obvious O(n²) one.
		if got, want := Trap(c.height), TrapBrute(c.height); got != want {
			t.Errorf("Trap disagrees with brute on %v: %d vs %d", c.height, got, want)
		}
	}
}

func TestMoveZeroes(t *testing.T) {
	nums := []int{0, 1, 0, 3, 12}
	MoveZeroes(nums)
	if !slices.Equal(nums, []int{1, 3, 12, 0, 0}) {
		t.Errorf("MoveZeroes = %v", nums)
	}
	nums = []int{0}
	MoveZeroes(nums)
	if !slices.Equal(nums, []int{0}) {
		t.Errorf("MoveZeroes = %v", nums)
	}
}

func TestRemoveDuplicates(t *testing.T) {
	nums := []int{1, 1, 2}
	if n := RemoveDuplicates(nums); n != 2 || !slices.Equal(nums[:n], []int{1, 2}) {
		t.Errorf("RemoveDuplicates = %d, %v", n, nums)
	}
	nums = []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	if n := RemoveDuplicates(nums); n != 5 || !slices.Equal(nums[:n], []int{0, 1, 2, 3, 4}) {
		t.Errorf("RemoveDuplicates = %d, %v", n, nums[:n])
	}
	if n := RemoveDuplicates(nil); n != 0 {
		t.Errorf("RemoveDuplicates(nil) = %d", n)
	}
}

func TestIsSubsequence(t *testing.T) {
	cases := []struct {
		s, t string
		want bool
	}{
		{"abc", "ahbgdc", true},
		{"axc", "ahbgdc", false},
		{"", "anything", true},
		{"abc", "", false},
	}
	for _, c := range cases {
		if got := IsSubsequence(c.s, c.t); got != c.want {
			t.Errorf("IsSubsequence(%q,%q) = %v", c.s, c.t, got)
		}
	}
}

func TestSortColors(t *testing.T) {
	nums := []int{2, 0, 2, 1, 1, 0}
	SortColors(nums)
	if !slices.Equal(nums, []int{0, 0, 1, 1, 2, 2}) {
		t.Errorf("SortColors = %v", nums)
	}
	nums = []int{2, 0, 1}
	SortColors(nums)
	if !slices.Equal(nums, []int{0, 1, 2}) {
		t.Errorf("SortColors = %v", nums)
	}
	nums = []int{2, 2, 2}
	SortColors(nums)
	if !slices.Equal(nums, []int{2, 2, 2}) {
		t.Errorf("SortColors = %v", nums)
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK tests — mirrored from the JavaScript side.
// ---------------------------------------------------------------------------

func TestRemoveElement(t *testing.T) {
	cases := []struct {
		nums []int
		val  int
		want []int
	}{
		{[]int{3, 2, 2, 3}, 3, []int{2, 2}},
		{[]int{0, 1, 2, 2, 3, 0, 4, 2}, 2, []int{0, 1, 3, 0, 4}},
		{[]int{1, 1, 1}, 1, []int{}},
		{[]int{1, 2, 3}, 9, []int{1, 2, 3}},
		{nil, 1, []int{}},
	}
	for _, c := range cases {
		in := slices.Clone(c.nums)
		k := RemoveElement(in, c.val)
		if got := in[:k]; !slices.Equal(got, c.want) {
			t.Errorf("RemoveElement(%v, %d) kept %v, want %v", c.nums, c.val, got, c.want)
		}
	}
}

func TestSortedSquares(t *testing.T) {
	cases := []struct {
		nums, want []int
	}{
		{[]int{-4, -1, 0, 3, 10}, []int{0, 1, 9, 16, 100}},
		{[]int{-7, -3, 2, 3, 11}, []int{4, 9, 9, 49, 121}},
		{[]int{1, 2, 3}, []int{1, 4, 9}},
		{[]int{-3, -2, -1}, []int{1, 4, 9}},
		{[]int{5}, []int{25}},
		{nil, []int{}},
	}
	for _, c := range cases {
		if got := SortedSquares(c.nums); !slices.Equal(got, c.want) {
			t.Errorf("SortedSquares(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}

// The two-pointer version must match "square then sort" on every input.
func TestSortedSquaresMatchesSquareThenSort(t *testing.T) {
	inputs := [][]int{
		{-4, -1, 0, 3, 10}, {-5, -5, 0, 5, 5}, {0}, {-1, 1}, {-9, -8, -7},
	}
	for _, nums := range inputs {
		naive := make([]int, len(nums))
		for i, v := range nums {
			naive[i] = v * v
		}
		slices.Sort(naive)
		if got := SortedSquares(nums); !slices.Equal(got, naive) {
			t.Errorf("SortedSquares(%v) = %v, square-then-sort says %v", nums, got, naive)
		}
	}
}

func TestPairsWithSumZero(t *testing.T) {
	got := PairsWithSumZero([]int{-3, -2, -1, 0, 1, 2, 3})
	want := [][]int{{-3, 3}, {-2, 2}, {-1, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PairsWithSumZero = %v, want %v", got, want)
	}

	if got := PairsWithSumZero([]int{1, 2, 3}); len(got) != 0 {
		t.Errorf("no zero pairs = %v, want empty", got)
	}
	if got := PairsWithSumZero(nil); len(got) != 0 {
		t.Errorf("nil input = %v, want empty", got)
	}
}

func TestThreeSumClosest(t *testing.T) {
	cases := []struct {
		nums   []int
		target int
		want   int
	}{
		{[]int{-1, 2, 1, -4}, 1, 2},
		{[]int{0, 0, 0}, 1, 0},
		{[]int{1, 1, 1, 0}, -100, 2},
		{[]int{4, 0, 5, -5, 3, 3, 0, -4, -5}, -2, -2}, // exact hit
		{[]int{1, 2}, 3, 0},                           // fewer than 3 elements
	}
	for _, c := range cases {
		if got := ThreeSumClosest(c.nums, c.target); got != c.want {
			t.Errorf("ThreeSumClosest(%v, %d) = %d, want %d", c.nums, c.target, got, c.want)
		}
	}
}

func TestThreeSumClosestDoesNotMutate(t *testing.T) {
	nums := []int{-1, 2, 1, -4}
	ThreeSumClosest(nums, 1)
	if want := []int{-1, 2, 1, -4}; !slices.Equal(nums, want) {
		t.Errorf("input was sorted in place: %v, want %v", nums, want)
	}
}

func TestFourSum(t *testing.T) {
	got := FourSum([]int{1, 0, -1, 0, -2, 2}, 0)
	want := [][]int{{-2, -1, 1, 2}, {-2, 0, 0, 2}, {-1, 0, 0, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FourSum = %v, want %v", got, want)
	}

	got = FourSum([]int{2, 2, 2, 2, 2}, 8)
	want = [][]int{{2, 2, 2, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FourSum all-2s = %v, want %v", got, want)
	}

	if got := FourSum([]int{1, 2, 3}, 6); len(got) != 0 {
		t.Errorf("fewer than 4 elements = %v, want empty", got)
	}
	if got := FourSum(nil, 0); len(got) != 0 {
		t.Errorf("nil input = %v, want empty", got)
	}
}

// No quadruple may be reported twice.
func TestFourSumHasNoDuplicates(t *testing.T) {
	got := FourSum([]int{-2, -1, -1, 1, 1, 2, 2}, 0)
	seen := map[string]bool{}
	for _, quad := range got {
		key := fmt.Sprint(quad)
		if seen[key] {
			t.Fatalf("duplicate quadruple %v in %v", quad, got)
		}
		seen[key] = true
	}
}

// ---- the stock family ----

func TestMaxProfitTwoTransactions(t *testing.T) {
	cases := []struct {
		prices []int
		want   int
	}{
		{[]int{3, 3, 5, 0, 0, 3, 1, 4}, 6}, // (0->3) + (1->4)
		{[]int{1, 2, 3, 4, 5}, 4},          // one rising run
		{[]int{7, 6, 4, 3, 1}, 0},          // only falls
		{[]int{1}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := MaxProfitTwoTransactions(c.prices); got != c.want {
			t.Errorf("MaxProfitTwoTransactions(%v) = %d, want %d", c.prices, got, c.want)
		}
	}
}

func TestMaxProfitKTransactions(t *testing.T) {
	cases := []struct {
		prices []int
		k      int
		want   int
	}{
		{[]int{2, 4, 1}, 2, 2},
		{[]int{3, 2, 6, 5, 0, 3}, 2, 7},
		{[]int{1, 2, 3, 4, 5}, 0, 0}, // no transactions allowed
		{[]int{1, 2, 3, 4, 5}, 1, 4},
		{[]int{7, 6, 4, 3, 1}, 2, 0},
		{[]int{1, 2, 3, 4, 5}, 1000000000, 4}, // huge k must short-circuit
		{nil, 2, 0},
	}
	for _, c := range cases {
		if got := MaxProfitKTransactions(c.prices, c.k); got != c.want {
			t.Errorf("MaxProfitKTransactions(%v, %d) = %d, want %d",
				c.prices, c.k, got, c.want)
		}
	}
}

// k = 2 must agree with the dedicated two-transaction solver, and k = 1 with
// the single-transaction one.
func TestMaxProfitKTransactionsAgreesWithSpecialCases(t *testing.T) {
	inputs := [][]int{
		{3, 3, 5, 0, 0, 3, 1, 4}, {1, 2, 3, 4, 5}, {7, 6, 4, 3, 1}, {2, 4, 1},
		{6, 1, 3, 2, 4, 7},
	}
	for _, prices := range inputs {
		if got, want := MaxProfitKTransactions(prices, 2), MaxProfitTwoTransactions(prices); got != want {
			t.Errorf("k=2 on %v: got %d, two-transaction solver says %d", prices, got, want)
		}
	}
}

// More transactions can never be worse than fewer.
func TestMaxProfitKTransactionsIsMonotoneInK(t *testing.T) {
	prices := []int{3, 2, 6, 5, 0, 3, 8, 1, 9}
	previous := 0
	for k := 0; k <= 6; k++ {
		got := MaxProfitKTransactions(prices, k)
		if got < previous {
			t.Errorf("k=%d gave %d, less than k=%d's %d", k, got, k-1, previous)
		}
		previous = got
	}
}

func TestMaxProfitWithFee(t *testing.T) {
	cases := []struct {
		prices []int
		fee    int
		want   int
	}{
		{[]int{1, 3, 2, 8, 4, 9}, 2, 8},
		{[]int{1, 3, 7, 5, 10, 3}, 3, 6},
		{[]int{1, 2, 3, 4, 5}, 0, 4}, // no fee: every step is worth taking
		{[]int{1, 3, 2, 8}, 100, 0},  // fee swamps every gain
		{[]int{1}, 1, 0},
		{nil, 1, 0},
	}
	for _, c := range cases {
		if got := MaxProfitWithFee(c.prices, c.fee); got != c.want {
			t.Errorf("MaxProfitWithFee(%v, %d) = %d, want %d", c.prices, c.fee, got, c.want)
		}
	}
}

// A larger fee can never yield a larger profit.
func TestMaxProfitWithFeeIsMonotoneInFee(t *testing.T) {
	prices := []int{1, 3, 2, 8, 4, 9, 2, 7}
	previous := math.MaxInt
	for fee := 0; fee <= 10; fee++ {
		got := MaxProfitWithFee(prices, fee)
		if got > previous {
			t.Errorf("fee=%d gave %d, more than fee=%d's %d", fee, got, fee-1, previous)
		}
		previous = got
	}
}
