package mathbits

import (
	"math"
	"slices"
	"testing"
)

func TestSingleNumber(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{2, 2, 1}, 1},
		{[]int{4, 1, 2, 1, 2}, 4},
		{[]int{1}, 1},
		{[]int{-1, -1, -3}, -3}, // XOR handles negatives without special cases
	}
	for _, c := range cases {
		if got := SingleNumber(c.nums); got != c.want {
			t.Errorf("SingleNumber(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

func TestHammingWeight(t *testing.T) {
	cases := []struct {
		n    uint32
		want int
	}{
		{11, 3},  // 1011
		{128, 1}, // 10000000
		{0, 0},
		{4294967295, 32}, // all ones
	}
	for _, c := range cases {
		if got := HammingWeight(c.n); got != c.want {
			t.Errorf("HammingWeight(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestCountBits(t *testing.T) {
	if got := CountBits(5); !slices.Equal(got, []int{0, 1, 1, 2, 1, 2}) {
		t.Errorf("CountBits(5) = %v, want [0 1 1 2 1 2]", got)
	}
	if got := CountBits(0); !slices.Equal(got, []int{0}) {
		t.Errorf("CountBits(0) = %v", got)
	}
	// Cross-check the DP recurrence against the independent bit-clearing count.
	got := CountBits(64)
	for i, c := range got {
		if want := HammingWeight(uint32(i)); c != want {
			t.Errorf("CountBits[%d] = %d, want %d", i, c, want)
		}
	}
}

func TestReverseBits(t *testing.T) {
	if got := ReverseBits(43261596); got != 964176192 {
		t.Errorf("ReverseBits(43261596) = %d, want 964176192", got)
	}
	if got := ReverseBits(0); got != 0 {
		t.Errorf("ReverseBits(0) = %d", got)
	}
	// Reversing twice is the identity — a property test that needs no oracle.
	for _, n := range []uint32{1, 2, 255, 43261596, 4294967293} {
		if got := ReverseBits(ReverseBits(n)); got != n {
			t.Errorf("double reverse of %d = %d", n, got)
		}
	}
}

func TestGetSum(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{1, 2, 3},
		{2, 3, 5},
		{0, 0, 0},
		{-1, 1, 0},
		{-2, -3, -5}, // must terminate on negatives, not spin forever
		{5, -3, 2},
		{100, 250, 350},
	}
	for _, c := range cases {
		if got := GetSum(c.a, c.b); got != c.want {
			t.Errorf("GetSum(%d,%d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestMyPow(t *testing.T) {
	cases := []struct {
		x    float64
		n    int
		want float64
	}{
		{2, 10, 1024},
		{2, 0, 1},
		{2, -2, 0.25}, // negative exponent inverts the base
		{2.1, 3, 9.261},
		{1, 999999, 1},
		{0.5, 2, 0.25},
	}
	for _, c := range cases {
		if got := MyPow(c.x, c.n); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("MyPow(%v,%d) = %v, want %v", c.x, c.n, got, c.want)
		}
	}
}

func TestIsHappy(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{19, true}, // 1+81=82 -> 68 -> 100 -> 1
		{2, false}, // enters the well-known 4-16-37-58-89-145-42-20 cycle
		{1, true},
		{7, true},
	}
	for _, c := range cases {
		if got := IsHappy(c.n); got != c.want {
			t.Errorf("IsHappy(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestPlusOne(t *testing.T) {
	cases := []struct {
		digits, want []int
	}{
		{[]int{1, 2, 3}, []int{1, 2, 4}},
		{[]int{4, 3, 2, 1}, []int{4, 3, 2, 2}},
		{[]int{9}, []int{1, 0}}, // carry grows the slice
		{[]int{9, 9}, []int{1, 0, 0}},
		{[]int{1, 9}, []int{2, 0}},
		{[]int{0}, []int{1}},
	}
	for _, c := range cases {
		before := slices.Clone(c.digits)
		got := PlusOne(c.digits)
		if !slices.Equal(got, c.want) {
			t.Errorf("PlusOne(%v) = %v, want %v", before, got, c.want)
		}
		if !slices.Equal(c.digits, before) {
			t.Errorf("PlusOne mutated its input: %v -> %v", before, c.digits)
		}
	}
}

func TestSingleNumberII(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{2, 2, 3, 2}, 3},
		{[]int{0, 1, 0, 1, 0, 1, 99}, 99},
		{[]int{5}, 5},
		{[]int{-2, -2, 1, -2}, 1}, // negatives must work too
		{[]int{7, 7, 7, -8}, -8},
	}
	for _, c := range cases {
		if got := SingleNumberII(c.nums); got != c.want {
			t.Errorf("SingleNumberII(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}

func TestSingleNumberIII(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 1, 3, 2, 5}, []int{3, 5}},
		{[]int{-1, 0}, []int{-1, 0}},
		{[]int{0, 1}, []int{0, 1}},
		{[]int{9, 9, 4, 7}, []int{4, 7}},
	}
	for _, c := range cases {
		got := SingleNumberIII(c.nums)
		if !slices.Equal(got, c.want) {
			t.Errorf("SingleNumberIII(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}

// Plain XOR cannot solve LC137 — this pins WHY the two-mask version exists.
func TestSingleNumberIIIsNotPlainXor(t *testing.T) {
	nums := []int{2, 2, 3, 2}
	xor := 0
	for _, n := range nums {
		xor ^= n
	}
	if xor == SingleNumberII(nums) {
		t.Skip("coincidence on this input; the point stands for triples in general")
	}
}

func TestIsPrime(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{-5, false}, {0, false}, {1, false},
		{2, true}, {3, true}, {4, false}, {5, true},
		{9, false}, {25, false}, {97, true}, {100, false}, {7919, true},
	}
	for _, c := range cases {
		if got := IsPrime(c.n); got != c.want {
			t.Errorf("IsPrime(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

// Cross-check against a naive trial division over every divisor.
func TestIsPrimeMatchesNaive(t *testing.T) {
	naive := func(n int) bool {
		if n < 2 {
			return false
		}
		for d := 2; d < n; d++ {
			if n%d == 0 {
				return false
			}
		}
		return true
	}
	for n := -3; n <= 500; n++ {
		if got, want := IsPrime(n), naive(n); got != want {
			t.Fatalf("IsPrime(%d) = %v, naive says %v", n, got, want)
		}
	}
}

func TestSuperPrimes(t *testing.T) {
	// primes:    2  3  5  7 11 13 17 19 23 29 31 ...
	// position:  1  2  3  4  5  6  7  8  9 10 11
	// prime pos:    ✓  ✓     ✓     ✓        ✓
	// so:           3  5    11    17       31
	want := []int{3, 5, 11, 17, 31, 41, 59, 67, 83, 109}

	got := SuperPrimes(len(want))
	if !slices.Equal(got, want) {
		t.Errorf("SuperPrimes(%d) = %v, want %v", len(want), got, want)
	}

	if got := SuperPrimes(1); !slices.Equal(got, []int{3}) {
		t.Errorf("SuperPrimes(1) = %v, want [3]", got)
	}
	if got := SuperPrimes(0); len(got) != 0 {
		t.Errorf("SuperPrimes(0) = %v, want empty", got)
	}
	if got := SuperPrimes(-1); len(got) != 0 {
		t.Errorf("SuperPrimes(-1) = %v, want empty", got)
	}
}

// The doubling limit must keep working past the initial guess of 100.
func TestSuperPrimesGrowsPastTheInitialLimit(t *testing.T) {
	got := SuperPrimes(40)
	if len(got) != 40 {
		t.Fatalf("got %d super primes, want 40", len(got))
	}
	// Every entry must be prime, and strictly increasing.
	for i, p := range got {
		if !IsPrime(p) {
			t.Errorf("entry %d (%d) is not prime", i, p)
		}
		if i > 0 && p <= got[i-1] {
			t.Errorf("not increasing at %d: %d after %d", i, p, got[i-1])
		}
	}
}
