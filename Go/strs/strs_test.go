package strs

import "testing"

func TestReverseString(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "olleh"},
		{"a", "a"},
		{"", ""},
		{"ab", "ba"},
	}
	for _, c := range cases {
		if got := ReverseString(c.in); got != c.want {
			t.Errorf("ReverseString(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Reversing by BYTE would corrupt multi-byte characters; reversing by RUNE
// must not.
func TestReverseStringHandlesMultiByte(t *testing.T) {
	if got, want := ReverseString("héllo"), "olléh"; got != want {
		t.Errorf("ReverseString(%q) = %q, want %q", "héllo", got, want)
	}
	if got, want := ReverseString("日本語"), "語本日"; got != want {
		t.Errorf("ReverseString(%q) = %q, want %q", "日本語", got, want)
	}
	// Reversing twice must restore the original exactly.
	for _, s := range []string{"héllo", "日本語", "aé日z"} {
		if got := ReverseString(ReverseString(s)); got != s {
			t.Errorf("double reverse of %q gave %q", s, got)
		}
	}
}

func TestAddBinary(t *testing.T) {
	cases := []struct{ a, b, want string }{
		{"11", "1", "100"},
		{"1010", "1011", "10101"},
		{"0", "0", "0"},
		{"1", "1", "10"},
		{"0", "1", "1"},
		{"1111", "1", "10000"}, // carry ripples the whole way
	}
	for _, c := range cases {
		if got := AddBinary(c.a, c.b); got != c.want {
			t.Errorf("AddBinary(%q, %q) = %q, want %q", c.a, c.b, got, c.want)
		}
	}
}

// The point of string arithmetic: inputs far beyond int64 must still work.
func TestAddBinaryBeyondInt64(t *testing.T) {
	// 80 ones plus 1 = 1 followed by 80 zeros.
	a := ""
	for i := 0; i < 80; i++ {
		a += "1"
	}
	want := "1"
	for i := 0; i < 80; i++ {
		want += "0"
	}
	if got := AddBinary(a, "1"); got != want {
		t.Errorf("AddBinary on 80-bit input = %q, want %q", got, want)
	}
}

func TestStrStr(t *testing.T) {
	cases := []struct {
		haystack, needle string
		want             int
	}{
		{"sadbutsad", "sad", 0},
		{"leetcode", "leeto", -1},
		{"hello", "ll", 2},
		{"abc", "", 0}, // empty needle: convention
		{"", "a", -1},
		{"a", "a", 0},
		{"mississippi", "issip", 4},
	}
	for _, c := range cases {
		if got := StrStr(c.haystack, c.needle); got != c.want {
			t.Errorf("StrStr(%q, %q) = %d, want %d", c.haystack, c.needle, got, c.want)
		}
	}
}

// The `<=` loop bound is what finds a match sitting exactly at the end.
func TestStrStrMatchAtTheVeryEnd(t *testing.T) {
	if got := StrStr("abcdef", "def"); got != 3 {
		t.Errorf("StrStr = %d, want 3 — a match at the end must be found", got)
	}
	if got := StrStr("aaa", "aaa"); got != 0 {
		t.Errorf("StrStr = %d, want 0 — needle equal to haystack", got)
	}
}

func TestReverseWords(t *testing.T) {
	cases := []struct{ in, want string }{
		{"the sky is blue", "blue is sky the"},
		{"  hello world  ", "world hello"},     // trims the ends
		{"a good   example", "example good a"}, // collapses runs of spaces
		{"single", "single"},
		{"", ""},
		{"   ", ""}, // only whitespace
	}
	for _, c := range cases {
		if got := ReverseWords(c.in); got != c.want {
			t.Errorf("ReverseWords(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestGcdOfStrings(t *testing.T) {
	cases := []struct{ a, b, want string }{
		{"ABCABC", "ABC", "ABC"},
		{"ABABAB", "ABAB", "AB"},
		{"LEET", "CODE", ""},
		{"ABCDEF", "ABC", ""},
		{"AA", "A", "A"},
		{"A", "A", "A"},
	}
	for _, c := range cases {
		if got := GcdOfStrings(c.a, c.b); got != c.want {
			t.Errorf("GcdOfStrings(%q, %q) = %q, want %q", c.a, c.b, got, c.want)
		}
	}
}

// Whatever is returned must actually tile both inputs.
func TestGcdOfStringsResultReallyDivides(t *testing.T) {
	pairs := [][2]string{{"ABCABC", "ABC"}, {"ABABAB", "ABAB"}, {"AAAA", "AA"}}
	for _, p := range pairs {
		d := GcdOfStrings(p[0], p[1])
		if d == "" {
			t.Fatalf("expected a divisor for %q / %q", p[0], p[1])
		}
		for _, s := range p {
			if len(s)%len(d) != 0 {
				t.Errorf("%q does not divide %q evenly", d, s)
				continue
			}
			rebuilt := ""
			for i := 0; i < len(s)/len(d); i++ {
				rebuilt += d
			}
			if rebuilt != s {
				t.Errorf("%q repeated does not rebuild %q (got %q)", d, s, rebuilt)
			}
		}
	}
}

func TestMergeAlternately(t *testing.T) {
	cases := []struct{ a, b, want string }{
		{"abc", "pqr", "apbqcr"},
		{"ab", "pqrs", "apbqrs"}, // b is longer
		{"abcd", "pq", "apbqcd"}, // a is longer
		{"", "xyz", "xyz"},
		{"xyz", "", "xyz"},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := MergeAlternately(c.a, c.b); got != c.want {
			t.Errorf("MergeAlternately(%q, %q) = %q, want %q", c.a, c.b, got, c.want)
		}
	}
}

func TestLongestPalindromeFromPairs(t *testing.T) {
	cases := []struct {
		words []string
		want  int
	}{
		{[]string{"lc", "cl", "gg"}, 6}, // "lc" + "gg" + "cl"
		{[]string{"ab", "ty", "yt", "lc", "cl", "ab"}, 8},
		{[]string{"cc", "ll", "xx"}, 2}, // one self-palindrome only
		{[]string{"ab", "cd"}, 0},       // nothing pairs
		{[]string{"aa", "aa"}, 4},       // self-palindrome pair
		{nil, 0},
	}
	for _, c := range cases {
		if got := LongestPalindromeFromPairs(c.words); got != c.want {
			t.Errorf("LongestPalindromeFromPairs(%v) = %d, want %d", c.words, got, c.want)
		}
	}
}

// Each unordered pair must be counted once; without the word < reverse guard
// the answer would double.
func TestLongestPalindromeFromPairsNoDoubleCount(t *testing.T) {
	if got := LongestPalindromeFromPairs([]string{"ab", "ba"}); got != 4 {
		t.Errorf("got %d, want 4 — 'ab'+'ba' is one pair, not two", got)
	}
}

// The middle slot takes the LONGEST leftover self-palindrome, and map order
// must not decide it. All words are the same length in LC2131, so this checks
// that at most one middle is used.
func TestLongestPalindromeFromPairsUsesOneMiddle(t *testing.T) {
	// Three self-palindromic words, each appearing once: only one can sit in
	// the middle, contributing 2.
	if got := LongestPalindromeFromPairs([]string{"aa", "bb", "cc"}); got != 2 {
		t.Errorf("got %d, want 2 — only one leftover may go in the middle", got)
	}
}

func TestRuneLength(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"hello", 5},
		{"héllo", 5}, // 6 BYTES, 5 characters
		{"日本語", 3},   // 9 bytes, 3 characters
		{"", 0},
	}
	for _, c := range cases {
		if got := RuneLength(c.s); got != c.want {
			t.Errorf("RuneLength(%q) = %d, want %d", c.s, got, c.want)
		}
	}
	// The distinction this function exists for.
	if len("héllo") == RuneLength("héllo") {
		t.Error("len() and RuneLength() should differ on multi-byte input")
	}
}
