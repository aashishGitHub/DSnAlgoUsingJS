package linkedlist

import (
	"slices"
	"testing"
)

func TestMergeTwoLists(t *testing.T) {
	got := ToSlice(MergeTwoLists(FromSlice([]int{1, 2, 4}), FromSlice([]int{1, 3, 4})))
	if !slices.Equal(got, []int{1, 1, 2, 3, 4, 4}) {
		t.Errorf("MergeTwoLists = %v", got)
	}
	if got := ToSlice(MergeTwoLists(nil, FromSlice([]int{0}))); !slices.Equal(got, []int{0}) {
		t.Errorf("MergeTwoLists with nil = %v", got)
	}
	if got := MergeTwoLists(nil, nil); got != nil {
		t.Errorf("MergeTwoLists(nil,nil) = %v, want nil", got)
	}
}

func TestMergeKLists(t *testing.T) {
	lists := []*ListNode{
		FromSlice([]int{1, 4, 5}),
		FromSlice([]int{1, 3, 4}),
		FromSlice([]int{2, 6}),
	}
	got := ToSlice(MergeKLists(lists))
	if !slices.Equal(got, []int{1, 1, 2, 3, 4, 4, 5, 6}) {
		t.Errorf("MergeKLists = %v", got)
	}
	if got := MergeKLists(nil); got != nil {
		t.Errorf("MergeKLists(nil) = %v, want nil", got)
	}
	// An odd count exercises the "carry the last list forward" branch.
	odd := []*ListNode{FromSlice([]int{1}), FromSlice([]int{2}), FromSlice([]int{3})}
	if got := ToSlice(MergeKLists(odd)); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("MergeKLists odd count = %v", got)
	}
	if got := ToSlice(MergeKLists([]*ListNode{nil, nil})); len(got) != 0 {
		t.Errorf("MergeKLists of empty lists = %v", got)
	}
}
