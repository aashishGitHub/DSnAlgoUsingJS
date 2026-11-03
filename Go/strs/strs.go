// Package strs covers string manipulation: digit-wise addition, reversal,
// searching, and character-frequency reasoning.
//
// PATTERN         Two pointers over characters; frequency tallies; carrying
// WHEN TO USE     "add these as strings", "reverse the words", "find the
// substring", "longest palindrome you can build".
//
// GO NOTE — WHY THIS PACKAGE IS CALLED strs AND NOT strings: a package named
// `strings` inside this module would shadow the standard library's `strings`
// for anything that imports both, forcing an import alias at every call site.
// Naming a package after a stdlib package is legal but hostile; `strs` keeps
// `strings.Builder` and friends usable inside the file.
//
// THE THREE STRING FACTS THAT MATTER IN GO, and that differ from JavaScript:
//
//  1. A string is IMMUTABLE bytes. s[i] gives a byte (uint8), not a
//     one-character string, so compare against byte/rune literals ('a'), never
//     against "a".
//  2. len(s) is the BYTE length, not the character count. For ASCII they
//     coincide; for UTF-8 they do not. Use []rune(s) when you need characters,
//     or utf8.RuneCountInString for just the count.
//  3. Concatenating in a loop with += is O(n²), because each += allocates a new
//     string. strings.Builder appends into one growing buffer instead. JS
//     engines optimise += internally, which is why the JS twins get away with
//     it and these do not.
//
// This package mirrors the JavaScript tree's Strings/ and easy/ folders.
package strs

import (
	"strings"
	"unicode/utf8"
)

// ReverseString reverses a string, correctly handling multi-byte characters.
// O(n) time and space. JS: reverseString.
//
// ⚠️ THE BUG THIS FUNCTION EXISTS TO AVOID: reversing s BYTE by byte corrupts
// any multi-byte UTF-8 character, because its bytes end up backwards and no
// longer form a valid sequence. Converting to []rune first reverses whole
// CHARACTERS.
//
// JavaScript has the mirror-image version of this trap: "abc".split("") splits
// by UTF-16 code unit, so it breaks on characters outside the Basic
// Multilingual Plane (emoji, some CJK). [...str] or Array.from(str) is the
// correct JS spelling. Neither language reverses text safely by default.
func ReverseString(s string) string {
	runes := []rune(s) // CHARACTERS, not bytes — see the warning
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// AddBinary adds two binary strings and returns their binary sum (LC67).
// O(max(m,n)) time. JS: addBinary.
//
// SCHOOLBOOK ADDITION, right to left, carrying. The same algorithm as
// mathbits.GetSum (which does it with XOR and AND on the bits of an int) and
// as bitPatterns' plusOne in base 10 — worth reading together, because "add
// digits and carry" is the shared idea and the base is a detail.
//
// ⚠️ DO NOT PARSE TO AN INTEGER FIRST. LC67 allows 10⁴ digits, far beyond
// int64, and the whole reason the input is a string is that it does not fit.
// strconv.ParseInt would overflow; digit-wise carrying has no size limit.
//
// GO NOTE — the result is built with strings.Builder and reversed at the end,
// rather than prepending. Prepending (result = digit + result) is O(n²) in Go
// because strings are immutable and every step reallocates. The JS twin
// prepends and gets away with it only because engines optimise short strings.
func AddBinary(a, b string) string {
	var sb strings.Builder
	carry := 0

	for i, j := len(a)-1, len(b)-1; i >= 0 || j >= 0 || carry > 0; i, j = i-1, j-1 {
		sum := carry
		if i >= 0 {
			sum += int(a[i] - '0')
		}
		if j >= 0 {
			sum += int(b[j] - '0')
		}

		sb.WriteByte(byte('0' + sum%2))
		carry = sum / 2
	}

	// Built backwards (cheaply); flip it once at the end.
	return ReverseString(sb.String())
}

// StrStr returns the index of the first occurrence of needle in haystack, or
// -1 (LC28). O(n·m) worst case, O(1) space. JS: strStr.
//
// ⚠️ THE OFF-BY-ONE THAT DEFINES THIS PROBLEM: the last possible start index
// is len(haystack) - len(needle), and the loop bound must be `<=` not `<`.
// With `<` the function misses a match sitting exactly at the end — the single
// most common bug here, and the reason the JS twin has a comment on that line.
//
// An empty needle returns 0 by convention, matching strings.Index and JS's
// indexOf.
//
// GO NOTE — the stdlib answer is strings.Index(haystack, needle), which uses
// Rabin-Karp with a Boyer-Moore-style skip and is what you should reach for in
// real code. This spelled-out version is here because the interview question
// is the naive scan, and because the O(n+m) upgrades (KMP, Rabin-Karp) are the
// natural follow-up to mention.
func StrStr(haystack, needle string) int {
	n, m := len(haystack), len(needle)
	if m == 0 {
		return 0 // convention, matching strings.Index
	}
	if m > n {
		return -1
	}

	for i := 0; i <= n-m; i++ { // <= — see the warning
		j := 0
		for j < m && haystack[i+j] == needle[j] {
			j++
		}
		if j == m {
			return i
		}
	}
	return -1
}

// ReverseWords reverses the word order, collapsing runs of whitespace and
// trimming the ends (LC151). O(n) time and space. JS: reverseWords.
//
// THE THREE RULES that make this more than a one-liner: leading and trailing
// spaces are dropped, runs of spaces between words collapse to one, and the
// words themselves keep their internal order.
//
// GO NOTE — strings.Fields does all three for free, which is why this is
// short. strings.Split(s, " ") would NOT: it emits an empty string for every
// extra space, and those empties would reappear in the output as doubled
// spaces. The JS twin hand-rolls a scanner with a sentinel space precisely
// because JS's split(" ") has the same flaw. Choosing Fields over Split is the
// entire Go-specific lesson here.
func ReverseWords(s string) string {
	words := strings.Fields(s) // handles all three rules — see GO NOTE
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return strings.Join(words, " ")
}

// GcdOfStrings returns the largest string that divides both inputs, or ""
// (LC1071). O(m+n) time. JS: gcdOfStrings.
//
// ⭐ TWO NON-OBVIOUS FACTS, and the problem is nothing but these two:
//
//  1. A common divisor exists IF AND ONLY IF a+b == b+a. If some string x
//     tiles both, then both are repetitions of x and concatenating them in
//     either order gives the same repetition of x. The converse holds too, so
//     this single string comparison decides feasibility with no searching.
//  2. When it exists, its LENGTH is gcd(len(a), len(b)) — the string problem
//     reduces exactly to the numeric gcd, and the answer is that prefix of a.
//
// Being able to state fact 1 is the whole interview; the rest is Euclid.
func GcdOfStrings(a, b string) string {
	if a+b != b+a {
		return "" // fact 1: no common divisor exists
	}

	// Euclid's algorithm on the lengths (fact 2).
	x, y := len(a), len(b)
	for y != 0 {
		x, y = y, x%y
	}
	return a[:x]
}

// MergeAlternately interleaves two strings, appending whatever remains of the
// longer one (LC1768). O(m+n) time. JS: mergeAlternately.
//
// GO NOTE — indexing by BYTE is correct here only because LC1768 guarantees
// lowercase ASCII. For arbitrary text you would range over the strings (which
// yields runes) or convert with []rune first; byte interleaving would split
// multi-byte characters down the middle. See ReverseString above for the same
// distinction.
//
// strings.Builder is preallocated with Grow, since the final size is known
// exactly — one allocation instead of several as the buffer doubles.
func MergeAlternately(word1, word2 string) string {
	var sb strings.Builder
	sb.Grow(len(word1) + len(word2)) // exact size is known up front

	i := 0
	for ; i < len(word1) && i < len(word2); i++ {
		sb.WriteByte(word1[i])
		sb.WriteByte(word2[i])
	}

	// At most one tail remains.
	sb.WriteString(word1[i:])
	sb.WriteString(word2[i:])
	return sb.String()
}

// LongestPalindromeFromPairs returns the length of the longest palindrome that
// can be built by concatenating some of the given equal-length words (LC2131).
// O(total length) time. JS: longestPalindromeFromPairs.
//
// ⭐ THE COUNTING ARGUMENT, which is the whole problem:
//
//   - A word and its REVERSE can sit at mirrored ends, contributing
//     2 * len(word) for each such pair. Pair each word with the reverse
//     partner min(count[word], count[reverse]) times.
//   - A SELF-PALINDROMIC word ("gg") pairs with copies of ITSELF, so it
//     contributes floor(count/2) pairs.
//   - At most ONE self-palindromic word may be left over, and it goes in the
//     MIDDLE. Choose the longest such leftover.
//
// ⚠️ THE DOUBLE-COUNTING GUARD: when walking the counts, only handle a
// non-palindromic pair from ONE side (the `word < reverse` test below).
// Without it, "ab" pairs with "ba" and then "ba" pairs with "ab" again, and
// the answer doubles.
//
// GO NOTE — map iteration order is randomised in Go, so the "pick the best
// middle" step must be a MAX over all candidates rather than "the first one
// found". The JS twin happens to be deterministic because Map preserves
// insertion order — a difference that would make a first-match implementation
// pass there and fail here intermittently. When porting from JS, any reliance
// on map order is a latent bug.
func LongestPalindromeFromPairs(words []string) int {
	count := make(map[string]int, len(words))
	for _, w := range words {
		count[w]++
	}

	length := 0
	middleAvailable := false

	for word, c := range count {
		reversed := ReverseString(word)

		if word == reversed {
			// Self-palindromic: pairs with copies of itself.
			length += (c / 2) * 2 * len(word)
			if c%2 == 1 {
				middleAvailable = true // one copy may sit in the middle
			}
		} else if word < reversed {
			// Handle each unordered pair ONCE — see the warning.
			if partner, ok := count[reversed]; ok {
				pairs := min(c, partner)
				length += pairs * 2 * len(word)
			}
		}
	}

	if middleAvailable {
		best := 0
		for word, c := range count {
			if c%2 == 1 && word == ReverseString(word) {
				best = max(best, len(word)) // MAX, not first — see GO NOTE
			}
		}
		length += best
	}

	return length
}

// RuneLength returns the CHARACTER count of s, as opposed to len(s)'s byte
// count. O(n).
//
// Included because the byte/character distinction is the most common source of
// wrong answers when a string problem is ported from JavaScript, and having a
// named function makes the intent explicit at the call site.
func RuneLength(s string) int {
	return utf8.RuneCountInString(s)
}
