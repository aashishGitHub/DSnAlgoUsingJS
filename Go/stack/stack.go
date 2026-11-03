// Package stack covers LIFO problems and the monotonic-stack pattern.
//
// PATTERN         Stack / Monotonic Stack
// WHEN TO USE     Matching pairs, undo/nesting, "evaluate an expression";
//
//	and the monotonic flavour: "next greater/smaller element",
//	"how far until something bigger", "largest rectangle".
//
// WASTE IT KILLS  Re-scanning forward from every element to find its next
//
//	greater/smaller neighbour (the O(n²) double loop).
//
// GO NOTE: there is no stack type — a slice IS the stack.
//
//	push: s = append(s, v)
//	peek: s[len(s)-1]
//	pop:  s = s[:len(s)-1]      // always check len(s) > 0 first
package stack

import (
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Plain stacks
// ---------------------------------------------------------------------------

// closeToOpen maps each closer to the opener it demands. Driving the logic from
// a table beats a chain of if/else and generalises to new bracket types.
var closeToOpen = map[byte]byte{')': '(', ']': '[', '}': '{'}

// IsValid checks bracket matching (LC20). O(n) time, O(n) space.
//
// WHY A STACK: the most recently opened bracket must close first — that is the
// definition of LIFO. A counter works for one bracket type but cannot tell
// "([)]" from "([])".
func IsValid(s string) bool {
	stack := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if open, isCloser := closeToOpen[c]; isCloser {
			if len(stack) == 0 || stack[len(stack)-1] != open {
				return false // nothing to close, or closing the wrong thing
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, c)
		}
	}
	return len(stack) == 0 // leftover openers mean unbalanced
}

// MinStack supports Push/Pop/Top/GetMin all in O(1) (LC155).
//
// THE IDEA: you cannot recompute the min after a pop in O(1), so store the min
// ALONGSIDE each element. Every level remembers "the min of everything at or
// below me", which pops away for free with its element.
type MinStack struct {
	vals []int
	mins []int
}

func NewMinStack() *MinStack { return &MinStack{} }

func (s *MinStack) Push(v int) {
	s.vals = append(s.vals, v)
	if len(s.mins) == 0 || v < s.mins[len(s.mins)-1] {
		s.mins = append(s.mins, v)
	} else {
		s.mins = append(s.mins, s.mins[len(s.mins)-1])
	}
}

func (s *MinStack) Pop() {
	if len(s.vals) == 0 {
		return
	}
	s.vals = s.vals[:len(s.vals)-1]
	s.mins = s.mins[:len(s.mins)-1]
}

func (s *MinStack) Top() int    { return s.vals[len(s.vals)-1] }
func (s *MinStack) GetMin() int { return s.mins[len(s.mins)-1] }
func (s *MinStack) Len() int    { return len(s.vals) }

// EvalRPN evaluates reverse Polish notation (LC150). O(n).
//
// Postfix needs no precedence rules and no parentheses: an operator always
// applies to the two most recent values. Order matters for - and / — the
// SECOND pop is the left operand.
//
// GO NOTE: Go's integer division truncates toward zero (-7/2 == -3), which is
// exactly what LC150 specifies. Languages that floor (Python) need extra care.
func EvalRPN(tokens []string) int {
	stack := make([]int, 0, len(tokens))
	for _, tok := range tokens {
		switch tok {
		case "+", "-", "*", "/":
			b := stack[len(stack)-1]
			a := stack[len(stack)-2]
			stack = stack[:len(stack)-2]
			var r int
			switch tok {
			case "+":
				r = a + b
			case "-":
				r = a - b
			case "*":
				r = a * b
			case "/":
				r = a / b
			}
			stack = append(stack, r)
		default:
			n, _ := strconv.Atoi(tok)
			stack = append(stack, n)
		}
	}
	if len(stack) == 0 {
		return 0
	}
	return stack[0]
}

// ---------------------------------------------------------------------------
// Monotonic stacks
// ---------------------------------------------------------------------------

// DailyTemperaturesBrute looks forward from every day. O(n²) — the baseline.
func DailyTemperaturesBrute(temps []int) []int {
	out := make([]int, len(temps))
	for i := range temps {
		for j := i + 1; j < len(temps); j++ {
			if temps[j] > temps[i] {
				out[i] = j - i
				break
			}
		}
	}
	return out
}

// DailyTemperatures answers "days until a warmer day" for every day (LC739).
// O(n) time, O(n) space.
//
// NAME THE WASTE: the brute force rescans the same warm stretch again and again.
//
// THE FIX: hold a stack of indices whose temperatures DECREASE. A new warmer
// day resolves every colder day still waiting — each index is pushed once and
// popped once, so the total work is linear despite the nested loop.
//
// This is the template for every "next greater element" question.
func DailyTemperatures(temps []int) []int {
	out := make([]int, len(temps))
	stack := make([]int, 0, len(temps)) // indices, temperatures decreasing
	for i, t := range temps {
		for len(stack) > 0 && temps[stack[len(stack)-1]] < t {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			out[j] = i - j // i is j's answer: the first warmer day
		}
		stack = append(stack, i)
	}
	return out // days left on the stack keep 0 — no warmer day ever came
}

// NextGreaterElements returns, for each index, the next strictly greater value
// to its right, or -1. The same template with values instead of distances.
func NextGreaterElements(nums []int) []int {
	out := make([]int, len(nums))
	for i := range out {
		out[i] = -1
	}
	stack := make([]int, 0, len(nums))
	for i, n := range nums {
		for len(stack) > 0 && nums[stack[len(stack)-1]] < n {
			out[stack[len(stack)-1]] = n
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, i)
	}
	return out
}

// LargestRectangleArea is LC84 — the hardest standard monotonic stack. O(n).
//
// EVERY BAR ASKS: "how far left and right can I extend at my own height?"
// The answer is bounded by the first strictly shorter bar on each side.
//
// Keep a stack of indices with INCREASING heights. When bar i is shorter than
// the top, that top has found its right boundary (i) and its left boundary (the
// new stack top after popping) — so its widest rectangle is fixed, and the
// width is i - left - 1.
//
// The i == len(heights) iteration uses a virtual height of 0 as a sentinel that
// flushes everything still on the stack; without it, an increasing input like
// [1,2,3] would never be settled.
func LargestRectangleArea(heights []int) int {
	best := 0
	stack := make([]int, 0, len(heights)+1) // indices, heights increasing
	for i := 0; i <= len(heights); i++ {
		h := 0 // sentinel on the final pass
		if i < len(heights) {
			h = heights[i]
		}
		for len(stack) > 0 && heights[stack[len(stack)-1]] >= h {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			left := -1
			if len(stack) > 0 {
				left = stack[len(stack)-1]
			}
			best = max(best, heights[top]*(i-left-1))
		}
		stack = append(stack, i)
	}
	return best
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/Stack/stackPatterns.ts).
// The narrative lives in the JS file; only "GO NOTE" material is added here.
// ---------------------------------------------------------------------------

// NextGreaterElement is LC496: for each value in nums1 (a subset of nums2),
// find its next greater element to the right WITHIN nums2, or -1.
// O(n+m) time, O(n) space. JS: nextGreaterElement.
//
// THE DIFFERENCE FROM NextGreaterElements ABOVE (LC503): that one works on
// indices of a single circular array; this one answers queries for a SUBSET,
// so the monotonic stack holds VALUES and the answers go into a map keyed by
// value. That is only sound because LC496 guarantees the values are DISTINCT —
// with duplicates, a value would not identify a position and you would have to
// go back to stacking indices. Saying that out loud is the point of the
// problem.
//
// GO NOTE — the lookup is `v, ok := nextGreater[n]`, the two-value map read.
// A one-value read of a missing key returns the ZERO VALUE (0 here), which is
// indistinguishable from a genuine answer of 0 — so it would silently report 0
// instead of -1. JS's `map.get(x) ?? -1` works because a missing key gives
// `undefined`, a value no real answer can take. Go has no such sentinel, which
// makes `, ok` mandatory rather than stylistic.
func NextGreaterElement(nums1, nums2 []int) []int {
	nextGreater := make(map[int]int, len(nums2))
	stack := []int{} // VALUES, decreasing from the bottom up

	for _, n := range nums2 {
		// Everything smaller than n has just found its answer.
		for len(stack) > 0 && n > stack[len(stack)-1] {
			nextGreater[stack[len(stack)-1]] = n
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, n)
	}
	// Whatever is left on the stack has nothing greater to its right.

	out := make([]int, len(nums1))
	for i, n := range nums1 {
		if v, ok := nextGreater[n]; ok { // ", ok" is required — see GO NOTE
			out[i] = v
		} else {
			out[i] = -1
		}
	}
	return out
}

// DecodeString expands a run-length encoding like "3[a2[c]]" -> "accaccacc"
// (LC394). O(total output length) time and space. JS: decodeString.
//
// WHY A STACK IS THE RIGHT SHAPE: the brackets NEST, so when you meet '[' the
// work in progress is not finished — it is SUSPENDED. Two stacks hold the
// suspended state (the prefix built so far, and the repeat count that will
// apply to what comes next); ']' resumes the outer context and splices the
// repeated inner result into it. Any time a problem has nesting, ask what has
// to be suspended and what resumes it — that question is the algorithm.
//
// The digit branch accumulates count*10+d so multi-digit repeats ("12[ab]")
// work; forgetting that is the usual bug.
//
// GO NOTE — two Go specifics, both about strings:
//   - Go has no s.repeat(n); use strings.Repeat(s, n).
//   - Ranging over a string yields RUNES with byte offsets, not bytes. Here
//     the input is ASCII so it makes no difference, but for the digit test we
//     compare against rune literals ('0', '9') accordingly. If you needed byte
//     indexing you would range over []byte(s) instead.
//
// Building the result by += on a string is O(n²) in principle because strings
// are immutable; for LeetCode sizes it is fine, and strings.Builder is the fix
// if the output is large.
func DecodeString(s string) string {
	stringStack := []string{} // suspended prefixes
	countStack := []int{}     // the repeat count each one is waiting on
	current := ""
	count := 0

	for _, ch := range s {
		switch {
		case ch >= '0' && ch <= '9':
			count = count*10 + int(ch-'0') // multi-digit counts

		case ch == '[':
			// Suspend the outer context; start a fresh inner one.
			stringStack = append(stringStack, current)
			countStack = append(countStack, count)
			current, count = "", 0

		case ch == ']':
			// Resume the outer context, splicing in the repeated inner result.
			repeat := countStack[len(countStack)-1]
			countStack = countStack[:len(countStack)-1]
			previous := stringStack[len(stringStack)-1]
			stringStack = stringStack[:len(stringStack)-1]
			current = previous + strings.Repeat(current, repeat)

		default:
			current += string(ch)
		}
	}

	return current
}
