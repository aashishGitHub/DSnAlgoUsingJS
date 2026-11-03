// Package fastslowpointers covers Floyd's tortoise-and-hare and the pointer
// rewiring that goes with it.
//
// PATTERN         Fast & Slow Pointers (Floyd), pointer rewiring
// WHEN TO USE     cycle / middle / nth-from-end / palindrome / reorder, and
// any "find the repeated value with O(1) space".
// WASTE IT KILLS  Storing every visited node in a set just to detect a repeat.
//
// TWO HABITS THAT PREVENT MOST BUGS:
//  1. Draw three nodes and a nil. Every rewiring bug shows up in three nodes.
//  2. Use a dummy head when the FIRST node may change — it removes the
//     "am I at the head?" special case from every loop.
//
// WHY THIS PACKAGE OWNS ListNode: it mirrors the JavaScript tree, where
// FastSlowPointers/fastSlowPointers.ts defines the node class and
// LinkedList/linkedListPatterns.ts imports it. The linkedlist package here
// does the same, so the two trees have the same shape.
//
// See also mathbits.IsHappy — the JS tree keeps a copy of Happy Number in this
// folder because it is Floyd's cycle detection on a number sequence rather
// than a list. Rather than duplicate it here, read it there with this pattern
// in mind: "does this sequence repeat?" is the same question as "does this
// list loop?".
package fastslowpointers

// ListNode is a singly linked list node.
type ListNode struct {
	Val  int
	Next *ListNode
}

// FromSlice builds a list — test helper, and handy for dry-running by hand.
func FromSlice(vals []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

// ToSlice flattens a list. Loops forever on a cyclic list, by design.
func ToSlice(head *ListNode) []int {
	out := []int{}
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

// ---------------------------------------------------------------------------
// Rewiring
// ---------------------------------------------------------------------------

// ReverseList reverses a list iteratively (LC206). O(n) time, O(1) space.
//
// THE THREE-POINTER DANCE: save Next before overwriting it, or the rest of the
// list is lost. prev starts nil, and becomes the new head.
func ReverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for cur := head; cur != nil; {
		next := cur.Next // 1. remember
		cur.Next = prev  // 2. flip
		prev = cur       // 3. advance
		cur = next
	}
	return prev
}

// ReverseListRecursive is the same thing expressed as recursion. O(n) stack.
// Read it as: "reverse the rest, then make my successor point back at me."
func ReverseListRecursive(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head // empty or single node is already reversed
	}
	newHead := ReverseListRecursive(head.Next)
	head.Next.Next = head
	head.Next = nil // the old head becomes the new tail
	return newHead
}

// RemoveNthFromEnd deletes the nth node from the end in ONE pass (LC19).
//
// THE GAP TRICK: move `fast` n steps ahead, then advance both. When fast falls
// off the end, slow is exactly n from the end. The dummy head makes deleting
// the actual head require no special case.
func RemoveNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Next: head}
	fast, slow := dummy, dummy
	for i := 0; i < n; i++ {
		if fast.Next == nil {
			return head // n is larger than the list
		}
		fast = fast.Next
	}
	for fast.Next != nil {
		fast = fast.Next
		slow = slow.Next
	}
	slow.Next = slow.Next.Next
	return dummy.Next
}

// ---------------------------------------------------------------------------
// Fast & slow pointers
// ---------------------------------------------------------------------------

// MiddleNode returns the middle node, the second one if the length is even
// (LC876). fast moves twice per step, so when it exits slow is at the middle.
func MiddleNode(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	return slow
}

// HasCycle detects a cycle in O(1) space (LC141).
//
// WHY IT MUST MEET: inside a cycle, fast gains exactly one position per step on
// slow. A gap that shrinks by one every step cannot skip zero, so they collide.
func HasCycle(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

// DetectCycleStart returns the node where the cycle begins, or nil (LC142).
//
// PHASE 2 (the part people forget): after the meeting, reset one pointer to the
// head and advance BOTH one step at a time. The distance from head to the cycle
// entry equals the distance from the meeting point to the entry, so they meet
// exactly there.
func DetectCycleStart(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast { // phase 2
			for p := head; p != slow; p = p.Next {
				slow = slow.Next
			}
			return slow
		}
	}
	return nil
}

// IsPalindromeList checks a list in O(n) time, O(1) space (LC234).
// COMPOSITION OF THREE PRIMITIVES: find middle, reverse the second half,
// compare the halves. Mutates the list — say so in an interview, and note that
// restoring it afterwards is a one-line follow-up.
func IsPalindromeList(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	second := ReverseList(slow)
	for a, b := head, second; b != nil; a, b = a.Next, b.Next {
		if a.Val != b.Val {
			return false
		}
	}
	return true
}

// ReorderList interleaves L0 -> Ln -> L1 -> Ln-1 … in place (LC143).
// Again three primitives: split at the middle, reverse the tail, zip together.
func ReorderList(head *ListNode) {
	if head == nil || head.Next == nil {
		return
	}
	// 1. Find the node before the second half and cut the list in two.
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	second := ReverseList(slow.Next)
	slow.Next = nil

	// 2. Zip. The first half is never shorter, so it drives the loop.
	first := head
	for second != nil {
		fNext, sNext := first.Next, second.Next
		first.Next = second
		second.Next = fNext
		first, second = fNext, sNext
	}
}

// ---------------------------------------------------------------------------
// The same pattern on an ARRAY — the transfer that impresses interviewers
// ---------------------------------------------------------------------------

// FindDuplicate finds the one repeated value in nums, where every value is in
// [1, n-1] (LC287). O(n) time, O(1) space, WITHOUT modifying the input.
//
// THE REFRAME: read i -> nums[i] as "node i points to node nums[i]". Because
// values are in [1, n-1], no edge leads to index 0, so index 0 can never be
// re-entered — the walk must therefore enter a cycle, and the duplicate is the
// value two different indices point at: the cycle's entry node.
//
// Cyclic sort (see the cyclicsort package) also solves this, but it mutates the
// array. Floyd is the answer when "do not modify the input" is a constraint.
func FindDuplicate(nums []int) int {
	slow, fast := 0, 0
	for {
		slow = nums[slow]
		fast = nums[nums[fast]]
		if slow == fast {
			break
		}
	}
	slow = 0 // phase 2: walk to the cycle entry
	for slow != fast {
		slow = nums[slow]
		fast = nums[fast]
	}
	return slow
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/FastSlowPointers/fastSlowPointers.ts).
// ---------------------------------------------------------------------------

// CreateCycle links the tail back to the node at index pos, or leaves the list
// acyclic when pos is negative. Test helper. JS: createCycle.
//
// This exists so cycle tests can be written declaratively instead of by hand-
// wiring pointers. Note ToSlice loops forever on the result, by design — build
// the slice BEFORE introducing the cycle.
func CreateCycle(head *ListNode, pos int) *ListNode {
	if head == nil || pos < 0 {
		return head
	}

	var target *ListNode
	tail := head
	for i := 0; ; i++ {
		if i == pos {
			target = tail
		}
		if tail.Next == nil {
			break
		}
		tail = tail.Next
	}

	if target != nil {
		tail.Next = target // close the loop
	}
	return head
}

// CircularArrayLoop reports whether nums contains a cycle of length > 1 whose
// moves all go in the SAME direction (LC457). O(n) time, O(1) space.
// JS: circularArrayLoop.
//
// THE HARDEST VARIANT OF FLOYD IN THIS PACKAGE, because two extra rules turn a
// plain cycle check into a search:
//
//  1. DIRECTION MUST NOT FLIP. A valid loop is entirely forward or entirely
//     backward, so before every step we check that the sign of the value we
//     are standing on still matches the sign at the start index. A sign change
//     kills this candidate immediately.
//  2. A SELF-LOOP OF LENGTH 1 DOES NOT COUNT. nums[i] being a multiple of n
//     sends you straight back to i, which Floyd happily reports as a cycle —
//     so it is rejected explicitly.
//
// ⭐ WHY IT IS STILL O(n) DESPITE THE OUTER LOOP: after testing a start index,
// every cell along its same-direction chain is zeroed. A zero can never be
// part of a valid loop (it moves nowhere), so those cells are skipped forever.
// Each cell is therefore visited O(1) times across the whole sweep. Without
// that marking pass the algorithm is O(n²).
//
// GO NOTE — the index step is written ((i+nums[i])%n + n) % n, the double
// modulo. Go's % keeps the sign of the DIVIDEND, so -7 % 5 is -2, not 3 —
// exactly as in JavaScript, and unlike Python. Indexing a slice with -2
// panics, so the "+n then %n again" is mandatory in both languages. This is
// the single most common source of wrong answers on this problem.
//
// ⚠️ MUTATES ITS INPUT: the marking pass overwrites visited cells with 0.
// Pass slices.Clone(nums) if the caller still needs the data.
func CircularArrayLoop(nums []int) bool {
	n := len(nums)
	if n < 2 {
		return false
	}

	nextIndex := func(i int) int {
		return ((i+nums[i])%n + n) % n // double modulo — see GO NOTE
	}

	for i := 0; i < n; i++ {
		if nums[i] == 0 {
			continue // already visited, or a cell that moves nowhere
		}

		slow, fast := i, nextIndex(i)

		// Advance only while every step keeps the starting direction.
		// Same sign => the product is positive.
		for nums[i]*nums[fast] > 0 && nums[i]*nums[nextIndex(fast)] > 0 {
			if slow == fast {
				if slow == nextIndex(slow) {
					break // length-1 self loop — does not count (rule 2)
				}
				return true
			}
			slow = nextIndex(slow)
			fast = nextIndex(nextIndex(fast))
		}

		// Mark this whole same-direction chain as dead, so later start
		// indices skip it. This is what keeps the sweep linear.
		direction := nums[i]
		for j := i; nums[j]*direction > 0; {
			next := nextIndex(j)
			nums[j] = 0
			j = next
		}
	}

	return false
}
