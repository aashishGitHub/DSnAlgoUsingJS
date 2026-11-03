package hashmap

import (
	"reflect"
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	cases := []struct {
		nums   []int
		target int
		want   []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
		{[]int{1, 2, 3}, 99, nil},
	}
	for _, c := range cases {
		if got := TwoSum(c.nums, c.target); !slices.Equal(got, c.want) {
			t.Errorf("TwoSum(%v, %d) = %v, want %v", c.nums, c.target, got, c.want)
		}
		// The brute force is the oracle: both must agree.
		if got, want := TwoSum(c.nums, c.target), TwoSumBrute(c.nums, c.target); !slices.Equal(got, want) {
			t.Errorf("TwoSum disagrees with brute on %v/%d: %v vs %v", c.nums, c.target, got, want)
		}
	}
}

func TestContainsDuplicate(t *testing.T) {
	if !ContainsDuplicate([]int{1, 2, 3, 1}) {
		t.Error("expected duplicate")
	}
	if ContainsDuplicate([]int{1, 2, 3, 4}) {
		t.Error("expected no duplicate")
	}
	if ContainsDuplicate(nil) {
		t.Error("empty slice has no duplicate")
	}
}

func TestIsAnagram(t *testing.T) {
	cases := []struct {
		s, t string
		want bool
	}{
		{"anagram", "nagaram", true},
		{"rat", "car", false},
		{"a", "ab", false},
		{"", "", true},
	}
	for _, c := range cases {
		if got := IsAnagram(c.s, c.t); got != c.want {
			t.Errorf("IsAnagram(%q,%q) = %v", c.s, c.t, got)
		}
		if got := IsAnagramUnicode(c.s, c.t); got != c.want {
			t.Errorf("IsAnagramUnicode(%q,%q) = %v", c.s, c.t, got)
		}
	}
	// Unicode variant must handle multi-byte runes the [26]int version cannot.
	if !IsAnagramUnicode("héllo", "olléh") {
		t.Error("IsAnagramUnicode should handle accented runes")
	}
}

func TestGroupAnagrams(t *testing.T) {
	got := GroupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})
	// Map iteration order is random, so normalise before comparing.
	for _, g := range got {
		slices.Sort(g)
	}
	slices.SortFunc(got, func(a, b []string) int { return slices.Compare(a, b) })
	want := [][]string{{"ate", "eat", "tea"}, {"bat"}, {"nat", "tan"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GroupAnagrams = %v, want %v", got, want)
	}
}

func TestTopKFrequent(t *testing.T) {
	got := TopKFrequent([]int{1, 1, 1, 2, 2, 3}, 2)
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("TopKFrequent = %v, want [1 2]", got)
	}
	if got := TopKFrequent([]int{1}, 1); !slices.Equal(got, []int{1}) {
		t.Errorf("TopKFrequent single = %v", got)
	}
}

func TestFirstUniqChar(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"leetcode", 0},
		{"loveleetcode", 2},
		{"aabb", -1},
	}
	for _, c := range cases {
		if got := FirstUniqChar(c.s); got != c.want {
			t.Errorf("FirstUniqChar(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestLongestConsecutive(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{100, 4, 200, 1, 3, 2}, 4},
		{[]int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}, 9},
		{nil, 0},
		{[]int{1, 1, 1}, 1},
	}
	for _, c := range cases {
		if got := LongestConsecutive(c.nums); got != c.want {
			t.Errorf("LongestConsecutive(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	// The payloads deliberately contain the '#' delimiter and empty strings —
	// exactly what a naive "join with a separator" solution gets wrong.
	inputs := [][]string{
		{"hello", "world"},
		{"", ""},
		{"a#b", "3#c", ""},
		{},
	}
	for _, in := range inputs {
		got := Decode(Encode(in))
		if len(in) == 0 && len(got) == 0 {
			continue
		}
		if !slices.Equal(got, in) {
			t.Errorf("round trip of %q gave %q", in, got)
		}
	}
}

func TestFrequency(t *testing.T) {
	got := Frequency([]string{"a", "b", "a"})
	if got["a"] != 2 || got["b"] != 1 {
		t.Errorf("Frequency = %v", got)
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK tests — mirrored from the JavaScript side.
// ---------------------------------------------------------------------------

func TestIntersection(t *testing.T) {
	cases := []struct {
		a, b, want []int
	}{
		{[]int{1, 2, 2, 1}, []int{2, 2}, []int{2}},
		{[]int{4, 9, 5}, []int{9, 4, 9, 8, 4}, []int{4, 9}},
		{[]int{1, 2}, []int{3, 4}, []int{}},
		{nil, []int{1}, []int{}},
	}
	for _, c := range cases {
		if got := Intersection(c.a, c.b); !slices.Equal(got, c.want) {
			t.Errorf("Intersection(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// The result must be distinct even when both inputs repeat a value.
func TestIntersectionIsDistinct(t *testing.T) {
	got := Intersection([]int{1, 1, 1, 2, 2}, []int{1, 1, 2, 2, 2})
	if want := []int{1, 2}; !slices.Equal(got, want) {
		t.Errorf("Intersection = %v, want %v (distinct values only)", got, want)
	}
}

func TestIsIsomorphic(t *testing.T) {
	cases := []struct {
		s, t string
		want bool
	}{
		{"egg", "add", true},
		{"foo", "bar", false},
		{"paper", "title", true},
		{"ab", "aa", false}, // two s chars would map to one t char
		// "badc" -> "baba" needs b->b AND d->b, so 'b' would have two
		// pre-images. This is the exact case a single-map version gets wrong.
		{"badc", "baba", false},
		{"", "", true},
		{"ab", "abc", false}, // length mismatch
	}
	for _, c := range cases {
		if got := IsIsomorphic(c.s, c.t); got != c.want {
			t.Errorf("IsIsomorphic(%q, %q) = %v, want %v", c.s, c.t, got, c.want)
		}
	}
}

// The reverse map is what rejects two characters collapsing onto one. A
// single-map implementation would wrongly accept "ab" -> "aa".
func TestIsIsomorphicNeedsBothDirections(t *testing.T) {
	if IsIsomorphic("ab", "aa") {
		t.Error("'a' and 'b' both mapping to 'a' is not a bijection")
	}
	if IsIsomorphic("aa", "ab") {
		t.Error("'a' cannot map to both 'a' and 'b'")
	}
}

func TestWordPattern(t *testing.T) {
	cases := []struct {
		pattern, s string
		want       bool
	}{
		{"abba", "dog cat cat dog", true},
		{"abba", "dog cat cat fish", false},
		{"aaaa", "dog cat cat dog", false},
		{"abba", "dog dog dog dog", false},
		{"a", "dog", true},
		{"ab", "dog", false}, // count mismatch
	}
	for _, c := range cases {
		if got := WordPattern(c.pattern, c.s); got != c.want {
			t.Errorf("WordPattern(%q, %q) = %v, want %v", c.pattern, c.s, got, c.want)
		}
	}
}

// strings.Fields makes doubled spaces harmless, where a plain Split would
// produce phantom empty words.
func TestWordPatternHandlesExtraSpaces(t *testing.T) {
	if !WordPattern("abba", "dog  cat cat  dog") {
		t.Error("runs of spaces must not create phantom words")
	}
	if !WordPattern("ab", " dog cat ") {
		t.Error("leading and trailing spaces must be ignored")
	}
}

func TestNumJewelsInStones(t *testing.T) {
	cases := []struct {
		jewels, stones string
		want           int
	}{
		{"aA", "aAAbbbb", 3},
		{"z", "ZZ", 0},
		{"", "abc", 0},
		{"abc", "", 0},
	}
	for _, c := range cases {
		if got := NumJewelsInStones(c.jewels, c.stones); got != c.want {
			t.Errorf("NumJewelsInStones(%q, %q) = %d, want %d",
				c.jewels, c.stones, got, c.want)
		}
	}
}

func TestNumUniqueEmails(t *testing.T) {
	cases := []struct {
		emails []string
		want   int
	}{
		{[]string{
			"test.email+alex@leetcode.com",
			"test.e.mail+bob.cathy@leetcode.com",
			"testemail+david@lee.tcode.com",
		}, 2},
		{[]string{"a@leetcode.com", "b@leetcode.com", "c@leetcode.com"}, 3},
		{[]string{"a.b+c@x.com", "ab@x.com"}, 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := NumUniqueEmails(c.emails); got != c.want {
			t.Errorf("NumUniqueEmails(%v) = %d, want %d", c.emails, got, c.want)
		}
	}
}

// Dots and pluses are significant in the DOMAIN — only the local part is
// canonicalised.
func TestNumUniqueEmailsDomainIsUntouched(t *testing.T) {
	got := NumUniqueEmails([]string{"a@x.y.com", "a@xy.com"})
	if got != 2 {
		t.Errorf("got %d, want 2 — dots in the domain are significant", got)
	}
}

func TestFindMaxLength(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{0, 1}, 2},
		{[]int{0, 1, 0}, 2},
		{[]int{0, 1, 0, 1}, 4},
		{[]int{0, 0, 1, 0, 0, 0, 1, 1}, 6},
		{[]int{0, 0, 0}, 0}, // never balances
		{[]int{1, 1, 1}, 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := FindMaxLength(c.nums); got != c.want {
			t.Errorf("FindMaxLength(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

// The {0: -1} seed is what lets a subarray balanced from index 0 be found.
func TestFindMaxLengthSeedsTheEmptyPrefix(t *testing.T) {
	if got := FindMaxLength([]int{0, 1}); got != 2 {
		t.Errorf("got %d, want 2 — the whole array balances from index 0", got)
	}
	if got := FindMaxLength([]int{1, 0, 1, 0}); got != 4 {
		t.Errorf("got %d, want 4", got)
	}
}
