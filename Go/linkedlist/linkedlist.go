// Package linkedlist covers merging sorted lists.
//
// PATTERN         Dummy head + splice; divide and conquer for k lists
// WHEN TO USE     "merge sorted lists", "combine k streams in order".
// WASTE IT KILLS  Re-walking a growing accumulator once per input list.
//
// THE HABIT THAT PREVENTS MOST BUGS: use a dummy head whenever the FIRST node
// of the result may change — it removes the "is the result still empty?"
// special case from every loop.
//
// GO NOTE — ListNode lives in the fastslowpointers package, aliased below, so
// that this tree has the same shape as the JavaScript one (where
// LinkedList/linkedListPatterns.ts imports ListNode from
// FastSlowPointers/fastSlowPointers.ts). The alias means
// linkedlist.ListNode and fastslowpointers.ListNode are the SAME type, not two
// convertible ones — a plain `type ListNode fastslowpointers.ListNode`
// (no `=`) would have created a distinct type and forced conversions at every
// call site. That single character is the whole difference.
package linkedlist

import "dsa/fastslowpointers"

// ListNode is an alias for fastslowpointers.ListNode — the same type.
type ListNode = fastslowpointers.ListNode

// FromSlice builds a list. Re-exported for convenience; see fastslowpointers.
func FromSlice(vals []int) *ListNode { return fastslowpointers.FromSlice(vals) }

// ToSlice flattens a list. Re-exported for convenience; see fastslowpointers.
func ToSlice(head *ListNode) []int { return fastslowpointers.ToSlice(head) }

// MergeTwoLists merges two sorted lists (LC21). O(m+n) time, O(1) space.
// The dummy head is what makes this loop free of "is the result empty?" checks.
func MergeTwoLists(a, b *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for a != nil && b != nil {
		if a.Val <= b.Val {
			tail.Next, a = a, a.Next
		} else {
			tail.Next, b = b, b.Next
		}
		tail = tail.Next
	}
	if a != nil { // at most one list remains; splice it wholesale
		tail.Next = a
	} else {
		tail.Next = b
	}
	return dummy.Next
}

// MergeKLists merges k sorted lists by divide and conquer (LC23).
// O(N log k) where N is the total node count.
//
// WHY PAIRWISE BEATS SEQUENTIAL: merging one list at a time re-walks the
// growing accumulator k times => O(N·k). Halving the number of lists each round
// means every node is touched only log k times. (A k-way min-heap gives the
// same complexity — see the heaptopk package.)
func MergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}
	for len(lists) > 1 {
		merged := make([]*ListNode, 0, (len(lists)+1)/2)
		for i := 0; i < len(lists); i += 2 {
			if i+1 < len(lists) {
				merged = append(merged, MergeTwoLists(lists[i], lists[i+1]))
			} else {
				merged = append(merged, lists[i])
			}
		}
		lists = merged
	}
	return lists[0]
}
