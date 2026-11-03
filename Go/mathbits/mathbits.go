// Package mathbits covers bit manipulation and number tricks.
//
// PATTERN         Bit manipulation; fast exponentiation; digit iteration
// WHEN TO USE     "without extra space", "without the + operator", parity and
// pairing tricks, powers, and anything about a number's digits.
//
// THE FIVE IDENTITIES WORTH MEMORISING:
//
//	x ^ x == 0        and  x ^ 0 == x     -> XOR cancels pairs
//	n & (n-1)                             -> clears the LOWEST set bit
//	n & -n                                -> isolates the lowest set bit
//	n >> 1                                -> divide by 2 (floor, for n >= 0)
//	n & 1                                 -> the last bit, i.e. parity
//
// GO NOTE: >> on a NEGATIVE signed int is an arithmetic shift — the sign bit is
// copied, so -8 >> 1 == -4, and shifting a negative number never reaches 0.
// Use an unsigned type (uint32/uint) whenever you loop over bits.
package mathbits

import "slices"

// ---------------------------------------------------------------------------
// XOR: pairing and cancellation
// ---------------------------------------------------------------------------

// SingleNumber finds the one value appearing once when all others appear twice
// (LC136). O(n) time, O(1) space.
//
// Every pair cancels itself, so the survivor is the loner. This is why XOR beats
// the hash-set solution: same time, but constant space.
func SingleNumber(nums []int) int {
	x := 0
	for _, n := range nums {
		x ^= n
	}
	return x
}

// ---------------------------------------------------------------------------
// Counting and moving bits
// ---------------------------------------------------------------------------

// HammingWeight counts set bits (LC191). O(number of SET bits), not O(32).
//
// n & (n-1) clears the lowest set bit: subtracting 1 flips that bit to 0 and
// everything below it to 1, so the AND wipes the whole tail. Looping until zero
// therefore runs once per set bit — the answer to "can you beat 32 iterations?".
func HammingWeight(n uint32) int {
	count := 0
	for n != 0 {
		n &= n - 1
		count++
	}
	return count
}

// CountBits returns the set-bit count for every value in 0..n (LC338). O(n).
//
// THE DP INSIGHT that beats calling HammingWeight n times: i>>1 is i with its
// last bit removed, and that value is smaller, so it is already computed.
// Therefore bits(i) == bits(i>>1) + (last bit of i).
func CountBits(n int) []int {
	out := make([]int, n+1)
	for i := 1; i <= n; i++ {
		out[i] = out[i>>1] + i&1
	}
	return out
}

// ReverseBits reverses the bits of a 32-bit unsigned integer (LC190).
// Shift the result left to make room, take n's lowest bit, shift n right.
// Exactly 32 iterations — the width must be fixed, hence uint32 not int.
func ReverseBits(n uint32) uint32 {
	var out uint32
	for range 32 {
		out = out<<1 | n&1
		n >>= 1
	}
	return out
}

// GetSum adds two integers without + or - (LC371).
//
// BINARY ADDITION FROM FIRST PRINCIPLES:
//   - a ^ b is the sum ignoring carries
//   - a & b finds the positions that generate a carry; << 1 moves it to where
//     it must be added
//
// Repeat until no carry remains. This terminates on negatives too, because the
// carry keeps shifting left and eventually leaves the fixed-width word — unlike
// arbitrary-precision languages, which need explicit masking.
func GetSum(a, b int) int {
	for b != 0 {
		carry := (a & b) << 1
		a ^= b
		b = carry
	}
	return a
}

// ---------------------------------------------------------------------------
// Number tricks
// ---------------------------------------------------------------------------

// MyPow computes x^n in O(log n) by exponentiation by squaring (LC50).
//
// THE IDEA: x^10 == (x²)^5, so halving the exponent squares the base. Read the
// exponent's binary digits — multiply into the result on a 1 bit, square every
// step. The naive loop is O(n), which times out for large n.
//
// CAVEAT: n == math.MinInt would overflow at -n. LC bounds n to int32, so this
// is safe there; in production code, widen or special-case it.
func MyPow(x float64, n int) float64 {
	if n < 0 {
		x = 1 / x
		n = -n
	}
	result := 1.0
	for n > 0 {
		if n&1 == 1 {
			result *= x // this binary digit is set
		}
		x *= x
		n >>= 1
	}
	return result
}

// IsHappy reports whether repeatedly summing squared digits reaches 1 (LC202).
//
// THE PATTERN TRANSFER WORTH NOTICING: "does this sequence loop?" is exactly
// linked-list cycle detection, and the successor function replaces node.Next. So
// Floyd's fast & slow pointers apply here with O(1) space — no visited set.
func IsHappy(n int) bool {
	next := func(x int) int {
		sum := 0
		for x > 0 {
			d := x % 10
			sum += d * d
			x /= 10
		}
		return sum
	}
	slow, fast := n, next(n)
	for fast != 1 && slow != fast {
		slow = next(slow)
		fast = next(next(fast))
	}
	return fast == 1
}

// PlusOne increments a number represented as a digit slice (LC66).
//
// THE ONLY INTERESTING CASE is all nines: the carry propagates past the front
// and the result is one digit longer. Everything else returns early.
func PlusOne(digits []int) []int {
	out := slices.Clone(digits) // do not mutate the caller's slice
	for i := len(out) - 1; i >= 0; i-- {
		if out[i] < 9 {
			out[i]++
			return out // no carry: done
		}
		out[i] = 0
	}
	return append([]int{1}, out...) // 999 -> 1000
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/BitManipulation/bitPatterns.ts).
// The narrative lives in the JS file; only "GO NOTE" material is repeated here.
// ---------------------------------------------------------------------------

// SingleNumberII finds the element appearing ONCE when every other element
// appears exactly THREE times (LC137). O(n) time, O(1) space.
// JS: singleNumberII.
//
// WHY PLAIN XOR FAILS, which is the whole point: XOR cancels PAIRS, so it only
// works when duplicates come in twos. With triples you need counting mod 3,
// and two masks give you exactly three states per bit position:
//
//	ones  — bits seen 1 time  (mod 3)
//	twos  — bits seen 2 times (mod 3)
//	both clear — seen 0 or 3 times
//
// A bit's third appearance clears it from both masks, returning it to zero,
// so only the lone number survives in `ones`.
//
// GO NOTE — the mask is written &^ (AND NOT), Go's dedicated bit-clear
// operator: x &^ y is the same as x & ~y in C or JavaScript. Go HAS no unary
// ~; ^y in prefix position is the bitwise complement, so `x & ^y` also works
// but reads badly. Preferring &^ is the idiomatic spelling, and it removes any
// ambiguity with ^ used as binary XOR on the same line.
func SingleNumberII(nums []int) int {
	ones, twos := 0, 0
	for _, n := range nums {
		ones = (ones ^ n) &^ twos // a bit already in twos cannot enter ones
		twos = (twos ^ n) &^ ones // then a bit now in ones cannot stay in twos
	}
	return ones
}

// SingleNumberIII finds the TWO elements appearing once when every other
// element appears twice (LC260). O(n) time, O(1) space.
// JS: singleNumberIII.
//
// TWO PASSES, one idea each:
//  1. XOR everything. The pairs cancel, leaving a ^ b for the two answers.
//     That combined value is useless on its own — but any bit set in it is a
//     bit where a and b DIFFER, which is enough to separate them.
//  2. Isolate the lowest such bit with n & -n, then XOR the input into two
//     buckets split on that bit. Every duplicate pair lands in the same
//     bucket as its twin and cancels; a and b are forced apart.
//
// GO NOTE — `xorBoth & -xorBoth` relies on two's-complement negation, which Go
// guarantees for signed ints, so the idiom is portable here. But note the
// package header's warning: this works because we only READ the isolated bit.
// If you were to LOOP over bits of a possibly-negative int, >> would sign-extend
// forever and never terminate — that is when you switch to uint.
func SingleNumberIII(nums []int) []int {
	xorBoth := 0
	for _, n := range nums {
		xorBoth ^= n
	}

	// Any bit where the two answers differ; the lowest one is easiest to get.
	differingBit := xorBoth & -xorBoth

	first, second := 0, 0
	for _, n := range nums {
		if n&differingBit != 0 {
			first ^= n
		} else {
			second ^= n
		}
	}

	// Sorted so the result is deterministic regardless of input order —
	// LC260 accepts any order, but a stable answer makes tests honest.
	if first > second {
		first, second = second, first
	}
	return []int{first, second}
}

// IsPrime reports whether n is prime by trial division up to √n.
// O(√n) time, O(1) space. JS: isPrime (in the Misc folder).
//
// ⭐ WHY √n IS ENOUGH: if n = a·b with a <= b, then a <= √n. So any factor
// pair has its smaller member at or below √n — finding none there proves there
// are none at all. Testing up to n/2, or up to n, is the common
// over-computation.
//
// The two small optimisations are worth naming: handle 2 and 3 directly, then
// skip all even divisors and step by 2. That halves the work for free.
//
// GO NOTE — the bound is written d*d <= n rather than d <= int(math.Sqrt(...)).
// Integer multiplication is exact, whereas a float64 square root can land just
// below a perfect square and skip the final divisor. Same reasoning as
// binarysearch.MySqrt.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n < 4 {
		return true // 2 and 3
	}
	if n%2 == 0 {
		return false
	}
	for d := 3; d*d <= n; d += 2 { // odd divisors only — see above
		if n%d == 0 {
			return false
		}
	}
	return true
}

// SuperPrimes returns the first n "super primes" — primes whose 1-BASED
// POSITION in the sequence of primes is itself prime.
// JS: superPrimes (in the Misc folder).
//
// The primes are 2, 3, 5, 7, 11, 13, … at positions 1, 2, 3, 4, 5, 6, …
// Positions 2, 3, 5, 7 are prime, so the super primes are 3, 5, 11, 17, …
//
// ⭐ THE SIEVE, AND WHY THE LIMIT DOUBLES: you cannot know in advance how far
// to sieve to collect n super primes, so the limit starts at a guess and
// DOUBLES until enough are found. Doubling keeps the total work proportional
// to the final sieve — geometric growth means the wasted passes sum to less
// than the last one, so the amortised cost is the same as if you had guessed
// right. Growing by a fixed step instead would be quadratic.
//
// A sieve beats calling IsPrime in a loop here because it finds every prime
// below the limit in O(limit log log limit) total, rather than O(√k) per
// candidate.
func SuperPrimes(n int) []int {
	if n <= 0 {
		return []int{}
	}

	for limit := 100; ; limit *= 2 { // doubling — see the note above
		primes := sievePrimes(limit)
		supers := []int{}

		for i, p := range primes {
			if IsPrime(i + 1) { // 1-based position
				supers = append(supers, p)
				if len(supers) == n {
					return supers
				}
			}
		}
		// Not enough primes below `limit` yet — widen and try again.
	}
}

// sievePrimes returns every prime below limit, via the sieve of Eratosthenes.
//
// GO NOTE — make([]bool, limit) zero-initialises to false, so the slice starts
// as "nothing is known composite" with no explicit fill loop. Go's zero values
// removing initialisation boilerplate is a small, constant pleasure.
func sievePrimes(limit int) []int {
	if limit < 2 {
		return []int{}
	}

	composite := make([]bool, limit) // all false — see GO NOTE
	primes := []int{}

	for p := 2; p < limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		// Start at p*p: any smaller multiple of p has a smaller prime factor
		// and was already crossed off.
		for multiple := p * p; multiple < limit; multiple += p {
			composite[multiple] = true
		}
	}
	return primes
}
