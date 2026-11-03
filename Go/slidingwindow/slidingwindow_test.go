package slidingwindow

import (
	"math"
	"slices"
	"testing"
)

func TestMaxSumSubarrayK(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{2, 1, 5, 1, 3, 2}, 3, 9},
		{[]int{2, 3, 4, 1, 5}, 2, 7},
		{[]int{-1, -2, -3}, 2, -3},
		{[]int{1, 2}, 5, 0}, // k longer than the input
	}
	for _, c := range cases {
		if got := MaxSumSubarrayK(c.nums, c.k); got != c.want {
			t.Errorf("MaxSumSubarrayK(%v,%d) = %d, want %d", c.nums, c.k, got, c.want)
		}
		// Sliding must agree with the O(n·k) re-summing version.
		if got, want := MaxSumSubarrayK(c.nums, c.k), MaxSumSubarrayKBrute(c.nums, c.k); got != want {
			t.Errorf("slide disagrees with brute on %v/%d: %d vs %d", c.nums, c.k, got, want)
		}
	}
}

func TestCheckInclusion(t *testing.T) {
	cases := []struct {
		s1, s2 string
		want   bool
	}{
		{"ab", "eidbaooo", true},
		{"ab", "eidboaoo", false},
		{"adc", "dcda", true},
		{"abcdxabcde", "abcdeabcdx", true},
		{"abc", "ab", false},
	}
	for _, c := range cases {
		if got := CheckInclusion(c.s1, c.s2); got != c.want {
			t.Errorf("CheckInclusion(%q,%q) = %v, want %v", c.s1, c.s2, got, c.want)
		}
	}
}

func TestMaxSlidingWindow(t *testing.T) {
	got := MaxSlidingWindow([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3)
	if !slices.Equal(got, []int{3, 3, 5, 5, 6, 7}) {
		t.Errorf("MaxSlidingWindow = %v", got)
	}
	if got := MaxSlidingWindow([]int{1}, 1); !slices.Equal(got, []int{1}) {
		t.Errorf("MaxSlidingWindow = %v", got)
	}
	if got := MaxSlidingWindow([]int{1, 2}, 5); got != nil {
		t.Errorf("k > len must be nil, got %v", got)
	}
	// Decreasing input: the front never gets popped by a bigger value, only by
	// sliding out of the window.
	if got := MaxSlidingWindow([]int{7, 6, 5, 4}, 2); !slices.Equal(got, []int{7, 6, 5}) {
		t.Errorf("MaxSlidingWindow decreasing = %v", got)
	}
}

func TestLengthOfLongestSubstring(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{"tmmzuxt", 5}, // the case that breaks a naive "l = last+1" without l guard
	}
	for _, c := range cases {
		if got := LengthOfLongestSubstring(c.s); got != c.want {
			t.Errorf("LengthOfLongestSubstring(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestLongestSubstringKDistinct(t *testing.T) {
	cases := []struct {
		s    string
		k    int
		want int
	}{
		{"eceba", 2, 3},
		{"aa", 1, 2},
		{"abcadcacacaca", 3, 11},
		{"abc", 0, 0},
	}
	for _, c := range cases {
		if got := LongestSubstringKDistinct(c.s, c.k); got != c.want {
			t.Errorf("LongestSubstringKDistinct(%q,%d) = %d, want %d", c.s, c.k, got, c.want)
		}
	}
}

func TestCharacterReplacement(t *testing.T) {
	cases := []struct {
		s    string
		k    int
		want int
	}{
		{"ABAB", 2, 4},
		{"AABABBA", 1, 4},
		{"AAAA", 0, 4},
		{"ABCDE", 0, 1},
	}
	for _, c := range cases {
		if got := CharacterReplacement(c.s, c.k); got != c.want {
			t.Errorf("CharacterReplacement(%q,%d) = %d, want %d", c.s, c.k, got, c.want)
		}
	}
}

func TestMinWindow(t *testing.T) {
	cases := []struct {
		s, t, want string
	}{
		{"ADOBECODEBANC", "ABC", "BANC"},
		{"a", "a", "a"},
		{"a", "aa", ""},
		{"ab", "b", "b"},
		{"", "a", ""},
	}
	for _, c := range cases {
		if got := MinWindow(c.s, c.t); got != c.want {
			t.Errorf("MinWindow(%q,%q) = %q, want %q", c.s, c.t, got, c.want)
		}
	}
}

func TestMaxProfit(t *testing.T) {
	cases := []struct {
		prices []int
		want   int
	}{
		{[]int{7, 1, 5, 3, 6, 4}, 5},
		{[]int{7, 6, 4, 3, 1}, 0},
		{[]int{1}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := MaxProfit(c.prices); got != c.want {
			t.Errorf("MaxProfit(%v) = %d, want %d", c.prices, got, c.want)
		}
	}
}

func TestMaxSubarray(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{[]int{1}, 1},
		{[]int{5, 4, -1, 7, 8}, 23},
		{[]int{-3, -1, -2}, -1}, // all negative: seeding with 0 would return 0
		{nil, 0},
	}
	for _, c := range cases {
		if got := MaxSubarray(c.nums); got != c.want {
			t.Errorf("MaxSubarray(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK tests — mirrored from the JavaScript side.
// ---------------------------------------------------------------------------

func TestAverageOfAllSubarrays(t *testing.T) {
	got := AverageOfAllSubarrays([]int{1, 3, 2, 6, -1, 4, 1, 8, 2}, 5)
	want := []float64{2.2, 2.8, 2.4, 3.6, 2.8}
	if len(got) != len(want) {
		t.Fatalf("AverageOfAllSubarrays len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("index %d = %v, want %v", i, got[i], want[i])
		}
	}
}

// The average must not truncate — 5/2 is 2.5, not 2.
func TestAverageOfAllSubarraysDoesNotTruncate(t *testing.T) {
	got := AverageOfAllSubarrays([]int{2, 3}, 2)
	if len(got) != 1 || math.Abs(got[0]-2.5) > 1e-9 {
		t.Errorf("AverageOfAllSubarrays([2,3], 2) = %v, want [2.5]", got)
	}
}

func TestAverageOfAllSubarraysEdgeCases(t *testing.T) {
	if got := AverageOfAllSubarrays([]int{1, 2}, 5); len(got) != 0 {
		t.Errorf("k > len = %v, want empty", got)
	}
	if got := AverageOfAllSubarrays(nil, 1); len(got) != 0 {
		t.Errorf("nil input = %v, want empty", got)
	}
	if got := AverageOfAllSubarrays([]int{1, 2}, 0); len(got) != 0 {
		t.Errorf("k = 0 gave %v, want empty", got)
	}
}

func TestFirstNegativeInWindow(t *testing.T) {
	cases := []struct {
		arr  []int
		k    int
		want []int
	}{
		{[]int{-8, 2, 3, -6, 10}, 2, []int{-8, 0, -6, -6}},
		{[]int{12, -1, -7, 8, -15, 30, 16, 28}, 3, []int{-1, -1, -7, -15, -15, 0}},
		{[]int{1, 2, 3}, 2, []int{0, 0}}, // no negatives at all
		{[]int{-1, -2, -3}, 2, []int{-1, -2}},
	}
	for _, c := range cases {
		if got := FirstNegativeInWindow(c.arr, c.k); !slices.Equal(got, c.want) {
			t.Errorf("FirstNegativeInWindow(%v, %d) = %v, want %v", c.arr, c.k, got, c.want)
		}
	}
}

func TestFindAnagrams(t *testing.T) {
	cases := []struct {
		s, p string
		want []int
	}{
		{"cbaebabacd", "abc", []int{0, 6}},
		{"abab", "ab", []int{0, 1, 2}},
		{"aaaaaaaaaa", "aaaaaaaaaaaaa", []int{}}, // p longer than s
		{"af", "be", []int{}},
		{"abc", "abc", []int{0}},
	}
	for _, c := range cases {
		got := FindAnagrams(c.s, c.p)
		if !slices.Equal(got, c.want) {
			t.Errorf("FindAnagrams(%q, %q) = %v, want %v", c.s, c.p, got, c.want)
		}
	}
}

func TestCountAnagramsMatchesFindAnagrams(t *testing.T) {
	cases := []struct{ s, p string }{
		{"cbaebabacd", "abc"}, {"abab", "ab"}, {"aaa", "aa"}, {"xyz", "ab"},
	}
	for _, c := range cases {
		if got, want := CountAnagrams(c.s, c.p), len(FindAnagrams(c.s, c.p)); got != want {
			t.Errorf("CountAnagrams(%q, %q) = %d, want %d", c.s, c.p, got, want)
		}
	}
}

func TestLongestSubstringTwoDistinct(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"eceba", 3}, // "ece"
		{"ccaabbb", 5},
		{"abc", 2},
		{"aaaa", 4},
		{"", 0},
	}
	for _, c := range cases {
		if got := LongestSubstringTwoDistinct(c.s); got != c.want {
			t.Errorf("LongestSubstringTwoDistinct(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestTotalFruit(t *testing.T) {
	cases := []struct {
		fruits []int
		want   int
	}{
		{[]int{1, 2, 1}, 3},
		{[]int{0, 1, 2, 2}, 3},
		{[]int{1, 2, 3, 2, 2}, 4},
		{[]int{3, 3, 3, 1, 2, 1, 1, 2, 3, 3, 4}, 5},
		{[]int{1}, 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := TotalFruit(c.fruits); got != c.want {
			t.Errorf("TotalFruit(%v) = %d, want %d", c.fruits, got, c.want)
		}
	}
}

// TotalFruit and LongestSubstringTwoDistinct are the same problem.
func TestTotalFruitIsTwoDistinct(t *testing.T) {
	if got, want := TotalFruit([]int{1, 2, 1, 3, 3}), LongestSubstringTwoDistinct("abacc"); got != want {
		t.Errorf("the two framings disagree: %d vs %d", got, want)
	}
}

func TestLongestSubarrayWithSumK(t *testing.T) {
	cases := []struct {
		arr  []int
		k    int
		want int
	}{
		{[]int{1, 2, 3, 1, 1, 1, 1}, 3, 3}, // [1,1,1]
		{[]int{10, 5, 2, 7, 1, 9}, 15, 4},  // [5,2,7,1]
		{[]int{-5, 8, -14, 2, 4, 12}, -5, 5},
		{[]int{1, 2, 3}, 6, 3},   // the whole array
		{[]int{1, 2, 3}, 100, 0}, // unreachable
		{nil, 0, 0},
	}
	for _, c := range cases {
		if got := LongestSubarrayWithSumK(c.arr, c.k); got != c.want {
			t.Errorf("LongestSubarrayWithSumK(%v, %d) = %d, want %d", c.arr, c.k, got, c.want)
		}
	}
}

// Negative values are exactly why this uses prefix sums, not a window.
func TestLongestSubarrayWithSumKHandlesNegatives(t *testing.T) {
	if got := LongestSubarrayWithSumK([]int{5, -2, 3, 1, -1, 2}, 3); got != 5 {
		t.Errorf("got %d, want 5 — [-2,3,1,-1,2] sums to 3", got)
	}
}

func TestLongestSubarrayWithSumAtMostK(t *testing.T) {
	cases := []struct {
		arr  []int
		k    int
		want int
	}{
		{[]int{1, 2, 1, 0, 1, 1, 0}, 4, 5},
		{[]int{4, 5, 6}, 3, 0},  // nothing fits
		{[]int{1, 1, 1}, 10, 3}, // everything fits
		{nil, 5, 0},
	}
	for _, c := range cases {
		if got := LongestSubarrayWithSumAtMostK(c.arr, c.k); got != c.want {
			t.Errorf("LongestSubarrayWithSumAtMostK(%v, %d) = %d, want %d",
				c.arr, c.k, got, c.want)
		}
	}
}

func TestNumSubarrayProductLessThanK(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{10, 5, 2, 6}, 100, 8},
		{[]int{1, 2, 3}, 0, 0},
		{[]int{1, 2, 3}, 1, 0}, // nothing is < 1
		{[]int{1, 1, 1}, 2, 6}, // every subarray qualifies: 3+2+1
		{nil, 10, 0},
	}
	for _, c := range cases {
		if got := NumSubarrayProductLessThanK(c.nums, c.k); got != c.want {
			t.Errorf("NumSubarrayProductLessThanK(%v, %d) = %d, want %d",
				c.nums, c.k, got, c.want)
		}
	}
}

// Cross-check the counting insight against an O(n²) brute force.
func TestNumSubarrayProductLessThanKMatchesBruteForce(t *testing.T) {
	brute := func(nums []int, k int) int {
		count := 0
		for i := range nums {
			product := 1
			for j := i; j < len(nums); j++ {
				product *= nums[j]
				if product < k {
					count++
				}
			}
		}
		return count
	}
	inputs := [][]int{{10, 5, 2, 6}, {1, 2, 3, 4}, {5, 5, 5}, {1, 1, 1, 1}}
	for _, nums := range inputs {
		for _, k := range []int{0, 1, 2, 10, 100, 1000} {
			if got, want := NumSubarrayProductLessThanK(nums, k), brute(nums, k); got != want {
				t.Errorf("nums=%v k=%d: got %d, brute force says %d", nums, k, got, want)
			}
		}
	}
}

func TestMaxScore(t *testing.T) {
	cases := []struct {
		cards []int
		k     int
		want  int
	}{
		{[]int{1, 2, 3, 4, 5, 6, 1}, 3, 12}, // 1 + 6 + 5
		{[]int{2, 2, 2}, 2, 4},
		{[]int{9, 7, 7, 9, 7, 7, 9}, 7, 55},         // take everything
		{[]int{1, 79, 80, 1, 1, 1, 200, 1}, 3, 202}, // 1 + 200 + 1
		{[]int{100}, 1, 100},
		{nil, 3, 0},
		{[]int{1, 2}, 0, 0},
	}
	for _, c := range cases {
		if got := MaxScore(c.cards, c.k); got != c.want {
			t.Errorf("MaxScore(%v, %d) = %d, want %d", c.cards, c.k, got, c.want)
		}
	}
}
