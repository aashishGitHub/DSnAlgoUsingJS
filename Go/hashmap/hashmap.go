// Package hashmap holds the "remember what you've already seen" family.
//
// PATTERN         Hash Map / Set — trade O(n) space for O(1) recall.
// WHEN TO USE     "have I seen…", "group by…", "count of…", complement lookups.
// WASTE IT KILLS  Re-scanning the collection to find a partner or a duplicate.
package hashmap

import (
	"slices"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Two Sum (LC1) — the archetype of the whole pattern
// ---------------------------------------------------------------------------

// TwoSumBrute tries every pair. O(n²) time, O(1) space.
// Kept on purpose: it is the correctness oracle for TwoSum in the tests.
func TwoSumBrute(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}

// TwoSum remembers each value's index as it walks, so looking for the partner
// is O(1) instead of a rescan. O(n) time, O(n) space.
//
// The one trick: check BEFORE inserting, else nums[i]+nums[i] matches itself.
func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums)) // value -> index
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			return []int{j, i}
		}
		seen[n] = i
	}
	return nil
}

// ---------------------------------------------------------------------------
// Set membership
// ---------------------------------------------------------------------------

// ContainsDuplicate answers "have I seen this?" in one pass. O(n)/O(n).
// map[T]struct{} is the idiomatic Go set: struct{} occupies zero bytes.
func ContainsDuplicate(nums []int) bool {
	seen := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		if _, ok := seen[n]; ok {
			return true
		}
		seen[n] = struct{}{}
	}
	return false
}

// ---------------------------------------------------------------------------
// Frequency counting
// ---------------------------------------------------------------------------

// Frequency is the generic tally every counting problem starts from.
func Frequency[T comparable](xs []T) map[T]int {
	freq := make(map[T]int, len(xs))
	for _, x := range xs {
		freq[x]++
	}
	return freq
}

// IsAnagram compares letter tallies. O(n) time, O(1) space (26 slots).
//
// Assumes lowercase a-z (the LC242 constraint). A fixed array beats a map
// here: no hashing, no allocation, and Go compares arrays with ==.
func IsAnagram(s, t string) bool {
	if len(s) != len(t) {
		return false
	}
	var count [26]int
	for i := 0; i < len(s); i++ {
		count[s[i]-'a']++
		count[t[i]-'a']--
	}
	return count == [26]int{}
}

// IsAnagramUnicode is the version to reach for when the interviewer says
// "what if the input is not ASCII?" — range over a string yields runes.
func IsAnagramUnicode(s, t string) bool {
	count := map[rune]int{}
	for _, r := range s {
		count[r]++
	}
	for _, r := range t {
		count[r]--
		if count[r] == 0 {
			delete(count, r)
		}
	}
	return len(count) == 0
}

// GroupAnagrams buckets words by their letter tally. O(n·k) time.
//
// KEY IDEA: [26]int is comparable, so it can be a map key directly — no
// sorting each word (that would cost O(n·k log k)) and no string building.
// Group order is unspecified: Go randomises map iteration on purpose.
func GroupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string)
	for _, s := range strs {
		var key [26]int
		for i := 0; i < len(s); i++ {
			key[s[i]-'a']++
		}
		groups[key] = append(groups[key], s)
	}
	out := make([][]string, 0, len(groups))
	for _, g := range groups {
		out = append(out, g)
	}
	return out
}

// TopKFrequent returns the k most frequent values. O(n) time — no sort, no heap.
//
// WHY BUCKETS BEAT A HEAP: a count can never exceed n, so counts are a bounded
// key. Bucket by count and read the buckets from the top: O(n) beats O(n log k).
func TopKFrequent(nums []int, k int) []int {
	freq := Frequency(nums)
	buckets := make([][]int, len(nums)+1) // buckets[c] = values seen c times
	for n, c := range freq {
		buckets[c] = append(buckets[c], n)
	}
	out := make([]int, 0, k)
	for c := len(buckets) - 1; c >= 1 && len(out) < k; c-- {
		for _, n := range buckets[c] {
			out = append(out, n)
			if len(out) == k {
				break
			}
		}
	}
	return out
}

// FirstUniqChar returns the index of the first non-repeating character, or -1.
// Two passes: tally, then re-walk in order. O(n)/O(1).
func FirstUniqChar(s string) int {
	var count [26]int
	for i := 0; i < len(s); i++ {
		count[s[i]-'a']++
	}
	for i := 0; i < len(s); i++ {
		if count[s[i]-'a'] == 1 {
			return i
		}
	}
	return -1
}

// ---------------------------------------------------------------------------
// Set as a graph substitute
// ---------------------------------------------------------------------------

// LongestConsecutive finds the longest run of consecutive integers. O(n)/O(n).
//
// Sorting gives O(n log n); the set gives O(n). The trick that makes it linear:
// only start counting from a value whose predecessor is absent, so every run is
// walked exactly once no matter how many members it has.
func LongestConsecutive(nums []int) int {
	set := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		set[n] = struct{}{}
	}
	best := 0
	for n := range set {
		if _, ok := set[n-1]; ok {
			continue // not the start of a run — someone else will count it
		}
		length := 1
		for {
			if _, ok := set[n+length]; !ok {
				break
			}
			length++
		}
		best = max(best, length)
	}
	return best
}

// ---------------------------------------------------------------------------
// Encode / Decode Strings — the "design a wire format" question
// ---------------------------------------------------------------------------

// Encode joins strings so they can be recovered even if they contain the
// delimiter. Length-prefixing ("5#hello") is the answer; any single separator
// character can appear in the payload and would break round-tripping.
func Encode(strs []string) string {
	var b strings.Builder
	for _, s := range strs {
		b.WriteString(strconv.Itoa(len(s)))
		b.WriteByte('#')
		b.WriteString(s)
	}
	return b.String()
}

// Decode reverses Encode. O(total length).
func Decode(s string) []string {
	out := []string{}
	for i := 0; i < len(s); {
		j := i
		for s[j] != '#' {
			j++
		}
		n, _ := strconv.Atoi(s[i:j])
		out = append(out, s[j+1:j+1+n])
		i = j + 1 + n
	}
	return out
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/HashMap/).
// The narrative lives in the JS files; only "GO NOTE" material is added here.
// ---------------------------------------------------------------------------

// Intersection returns the distinct values present in both slices (LC349).
// O(n+m) time, O(n) space. JS: intersection.
//
// A SET IS THE WHOLE ALGORITHM: membership testing is what turns the O(n·m)
// nested scan into two linear passes. Deduplication comes free because a set
// cannot hold a value twice.
//
// GO NOTE — Go has no set type; the idiom is map[T]struct{} or map[T]bool.
// struct{} occupies ZERO bytes, so map[int]struct{} stores only keys, while
// map[int]bool wastes one byte per entry. bool reads better (`if seen[x]`)
// and is used elsewhere in this package; struct{} is the choice when the set
// is large enough for that byte to matter.
//
// The result order is UNSPECIFIED, because Go deliberately randomises map
// iteration order to stop code depending on it. The JS twin happens to be
// deterministic (Set preserves insertion order) — so a test that asserts an
// exact order passes there and fails here. Sorting before returning is what
// makes the two comparable, and it is done below for exactly that reason.
func Intersection(nums1, nums2 []int) []int {
	set1 := make(map[int]struct{}, len(nums1))
	for _, n := range nums1 {
		set1[n] = struct{}{}
	}

	out := []int{}
	seen := make(map[int]struct{}, len(nums2))
	for _, n := range nums2 {
		if _, inFirst := set1[n]; !inFirst {
			continue
		}
		if _, already := seen[n]; already {
			continue // keep the result distinct
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}

	slices.Sort(out) // deterministic order — see GO NOTE
	return out
}

// IsIsomorphic reports whether s can be mapped onto t character-by-character
// (LC205). O(n) time, O(1) space (bounded alphabet). JS: isIsomorphic.
//
// ⭐ WHY TWO MAPS, NOT ONE — the mistake worth understanding. A single s->t map
// enforces "each s character maps to one t character" but permits TWO s
// characters mapping to the SAME t character. With s = "badc", t = "baba" the
// one-map version wrongly says true: d->a and b->a both pass, but then 'a' has
// two pre-images and the mapping is not reversible.
//
// An isomorphism must be a BIJECTION, so the constraint has to be checked in
// both directions. That is the whole problem.
func IsIsomorphic(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sToT := make(map[byte]byte, len(s))
	tToS := make(map[byte]byte, len(t))

	for i := 0; i < len(s); i++ {
		a, b := s[i], t[i]

		if mapped, ok := sToT[a]; ok && mapped != b {
			return false // a already maps somewhere else
		}
		if mapped, ok := tToS[b]; ok && mapped != a {
			return false // b already has a different pre-image
		}

		sToT[a] = b
		tToS[b] = a
	}
	return true
}

// WordPattern reports whether the words of s follow `pattern` (LC290).
// O(n) time. JS: wordPattern.
//
// IsIsomorphic with words instead of characters — the identical bijection
// check, which is the point of reading them together. If you can state
// "these are the same problem over a different alphabet", you have understood
// both.
//
// GO NOTE — strings.Fields is used rather than strings.Split(s, " "). Split on
// a single space produces EMPTY strings for runs of spaces (and for leading or
// trailing ones), which would silently be treated as words; Fields splits on
// any run of whitespace and discards the empties. JS's s.split(' ') behaves
// like Split, so the JS twin is fragile on doubled spaces in a way this is not.
func WordPattern(pattern, s string) bool {
	words := strings.Fields(s) // NOT Split — see GO NOTE
	if len(pattern) != len(words) {
		return false
	}

	charToWord := make(map[byte]string, len(pattern))
	wordToChar := make(map[string]byte, len(words))

	for i := 0; i < len(pattern); i++ {
		ch, word := pattern[i], words[i]

		if mapped, ok := charToWord[ch]; ok && mapped != word {
			return false
		}
		if mapped, ok := wordToChar[word]; ok && mapped != ch {
			return false
		}

		charToWord[ch] = word
		wordToChar[word] = ch
	}
	return true
}

// NumJewelsInStones counts characters of `stones` that appear in `jewels`
// (LC771). O(n+m) time, O(1) space. JS: numJewelsInStones.
//
// The simplest possible set lookup, and worth having as the baseline: the
// naive version is a nested loop over both strings at O(n·m), and building the
// set first collapses it to two passes. Every problem in this package is a
// variation on that one trade.
func NumJewelsInStones(jewels, stones string) int {
	isJewel := make(map[byte]struct{}, len(jewels))
	for i := 0; i < len(jewels); i++ {
		isJewel[jewels[i]] = struct{}{}
	}

	count := 0
	for i := 0; i < len(stones); i++ {
		if _, ok := isJewel[stones[i]]; ok {
			count++
		}
	}
	return count
}

// NumUniqueEmails counts distinct delivery addresses (LC929).
// O(total input length) time. JS: numUniqueEmails.
//
// THE RULES: in the LOCAL part (before the @), dots are ignored and everything
// from the first plus sign onward is discarded. The domain is untouched. So the
// problem is "canonicalise, then count distinct" — the set is trivial and the
// canonicalisation is where the bugs live.
//
// ⚠️ THE TWO TRAPS: apply the rules ONLY to the local part (a dot in the
// domain is significant), and split on the FIRST '@' only.
//
// GO NOTE — the JS twin uses a regex (/\./g) to strip dots. Go's
// strings.ReplaceAll does the same without compiling a pattern, and is both
// faster and clearer. Reach for regexp in Go only when the pattern is genuinely
// variable; for fixed substrings the strings package is the better answer.
func NumUniqueEmails(emails []string) int {
	unique := make(map[string]struct{}, len(emails))

	for _, email := range emails {
		at := strings.Index(email, "@")
		if at < 0 {
			continue // not an address; skip rather than panic
		}

		local, domain := email[:at], email[at+1:]

		if plus := strings.Index(local, "+"); plus >= 0 {
			local = local[:plus] // everything from '+' onward is ignored
		}
		local = strings.ReplaceAll(local, ".", "") // dots are ignored

		unique[local+"@"+domain] = struct{}{}
	}
	return len(unique)
}

// FindMaxLength returns the longest subarray with equal numbers of 0s and 1s
// (LC525). O(n) time, O(n) space. JS: findMaxLength.
//
// ⭐ THE REFRAME THAT MAKES IT A PREFIX-SUM PROBLEM: read every 0 as -1. Then
// "equal counts of 0 and 1" becomes "sums to zero", and a subarray sums to
// zero exactly when the running total is THE SAME at both of its ends. So
// record the FIRST index at which each running total appeared; when that total
// recurs, the stretch between the two is balanced.
//
// ⚠️ SEED THE MAP WITH {0: -1}. Without it, a subarray that is balanced from
// index 0 is missed entirely — the running total hits 0 with nothing to
// compare against. The -1 encodes "the empty prefix, just before the array
// starts", so a total of 0 at index i yields a length of i-(-1) = i+1.
//
// Keep only the EARLIEST index per total, never overwrite: the earliest gives
// the longest span.
func FindMaxLength(nums []int) int {
	firstIndexOf := map[int]int{0: -1} // MANDATORY seed — see above
	best, running := 0, 0

	for i, v := range nums {
		if v == 1 {
			running++
		} else {
			running-- // every 0 counts as -1
		}

		if start, seen := firstIndexOf[running]; seen {
			best = max(best, i-start)
		} else {
			firstIndexOf[running] = i // earliest only
		}
	}
	return best
}
