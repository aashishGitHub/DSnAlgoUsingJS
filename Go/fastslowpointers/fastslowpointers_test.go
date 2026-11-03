package fastslowpointers

import (
	"slices"
	"testing"
)

func TestFromToSlice(t *testing.T) {
	if got := ToSlice(FromSlice([]int{1, 2, 3})); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("round trip = %v", got)
	}
	if got := ToSlice(FromSlice(nil)); len(got) != 0 {
		t.Errorf("empty round trip = %v", got)
	}
}

func TestReverseList(t *testing.T) {
	for _, in := range [][]int{{1, 2, 3, 4, 5}, {1, 2}, {1}, nil} {
		want := slices.Clone(in)
		slices.Reverse(want)

		if got := ToSlice(ReverseList(FromSlice(in))); !slices.Equal(got, want) {
			t.Errorf("ReverseList(%v) = %v, want %v", in, got, want)
		}
		if got := ToSlice(ReverseListRecursive(FromSlice(in))); !slices.Equal(got, want) {
			t.Errorf("ReverseListRecursive(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestRemoveNthFromEnd(t *testing.T) {
	cases := []struct {
		in   []int
		n    int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, []int{1, 2, 3, 5}},
		{[]int{1}, 1, nil},
		{[]int{1, 2}, 2, []int{2}}, // removing the head
		{[]int{1, 2}, 1, []int{1}},
	}
	for _, c := range cases {
		got := ToSlice(RemoveNthFromEnd(FromSlice(c.in), c.n))
		if len(c.want) == 0 && len(got) == 0 {
			continue
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("RemoveNthFromEnd(%v,%d) = %v, want %v", c.in, c.n, got, c.want)
		}
	}
}

func TestMiddleNode(t *testing.T) {
	if got := MiddleNode(FromSlice([]int{1, 2, 3, 4, 5})).Val; got != 3 {
		t.Errorf("MiddleNode odd = %d, want 3", got)
	}
	// Even length: the SECOND middle, per LC876.
	if got := MiddleNode(FromSlice([]int{1, 2, 3, 4, 5, 6})).Val; got != 4 {
		t.Errorf("MiddleNode even = %d, want 4", got)
	}
	if got := MiddleNode(FromSlice([]int{1})).Val; got != 1 {
		t.Errorf("MiddleNode single = %d", got)
	}
}

// withCycle builds a list whose tail points back to index `pos` (-1 for none).
func withCycle(vals []int, pos int) (head, entry *ListNode) {
	head = FromSlice(vals)
	if pos < 0 {
		return head, nil
	}
	var tail *ListNode
	i := 0
	for n := head; n != nil; n = n.Next {
		if i == pos {
			entry = n
		}
		tail = n
		i++
	}
	tail.Next = entry
	return head, entry
}

func TestHasCycle(t *testing.T) {
	head, _ := withCycle([]int{3, 2, 0, -4}, 1)
	if !HasCycle(head) {
		t.Error("expected a cycle")
	}
	head, _ = withCycle([]int{1, 2}, -1)
	if HasCycle(head) {
		t.Error("expected no cycle")
	}
	if HasCycle(nil) {
		t.Error("nil has no cycle")
	}
	// Self-loop: the tightest possible cycle.
	self, _ := withCycle([]int{1}, 0)
	if !HasCycle(self) {
		t.Error("expected a self-loop to count as a cycle")
	}
}

func TestDetectCycleStart(t *testing.T) {
	head, entry := withCycle([]int{3, 2, 0, -4}, 1)
	if got := DetectCycleStart(head); got != entry {
		t.Errorf("DetectCycleStart = %v, want the node with Val 2", got)
	}
	head, entry = withCycle([]int{1, 2}, 0)
	if got := DetectCycleStart(head); got != entry {
		t.Error("DetectCycleStart should find the head as the entry")
	}
	head, _ = withCycle([]int{1, 2, 3}, -1)
	if got := DetectCycleStart(head); got != nil {
		t.Errorf("DetectCycleStart = %v, want nil", got)
	}
}

func TestIsPalindromeList(t *testing.T) {
	cases := []struct {
		in   []int
		want bool
	}{
		{[]int{1, 2, 2, 1}, true},
		{[]int{1, 2, 3, 2, 1}, true}, // odd length
		{[]int{1, 2}, false},
		{[]int{1}, true},
	}
	for _, c := range cases {
		if got := IsPalindromeList(FromSlice(c.in)); got != c.want {
			t.Errorf("IsPalindromeList(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestReorderList(t *testing.T) {
	cases := []struct {
		in, want []int
	}{
		{[]int{1, 2, 3, 4}, []int{1, 4, 2, 3}},
		{[]int{1, 2, 3, 4, 5}, []int{1, 5, 2, 4, 3}},
		{[]int{1, 2}, []int{1, 2}},
		{[]int{1}, []int{1}},
	}
	for _, c := range cases {
		head := FromSlice(c.in)
		ReorderList(head)
		if got := ToSlice(head); !slices.Equal(got, c.want) {
			t.Errorf("ReorderList(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestFindDuplicate(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 3, 4, 2, 2}, 2},
		{[]int{3, 1, 3, 4, 2}, 3},
		{[]int{1, 1}, 1},
		{[]int{2, 2, 2, 2, 2}, 2},
	}
	for _, c := range cases {
		before := slices.Clone(c.nums)
		if got := FindDuplicate(c.nums); got != c.want {
			t.Errorf("FindDuplicate(%v) = %d, want %d", before, got, c.want)
		}
		// The selling point of Floyd here: the input is left untouched.
		if !slices.Equal(c.nums, before) {
			t.Errorf("FindDuplicate mutated its input: %v -> %v", before, c.nums)
		}
	}
}

func TestCreateCycle(t *testing.T) {
	// pos = -1 leaves the list acyclic.
	list := CreateCycle(FromSlice([]int{1, 2, 3}), -1)
	if HasCycle(list) {
		t.Error("pos = -1 must leave the list acyclic")
	}
	if got := ToSlice(list); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("acyclic list = %v, want [1 2 3]", got)
	}

	// A cycle back to the head.
	if !HasCycle(CreateCycle(FromSlice([]int{1, 2, 3}), 0)) {
		t.Error("pos = 0 must create a cycle")
	}

	// The reported cycle entry must be the node at pos.
	start := DetectCycleStart(CreateCycle(FromSlice([]int{3, 2, 0, -4}), 1))
	if start == nil || start.Val != 2 {
		t.Errorf("cycle start = %v, want the node holding 2", start)
	}

	// A self-loop on the last node.
	if !HasCycle(CreateCycle(FromSlice([]int{1, 2, 3}), 2)) {
		t.Error("pos = 2 (the tail pointing at itself) is still a cycle")
	}

	if CreateCycle(nil, 0) != nil {
		t.Error("CreateCycle(nil, 0) must be nil")
	}
}

func TestCircularArrayLoop(t *testing.T) {
	cases := []struct {
		nums []int
		want bool
	}{
		{[]int{2, -1, 1, 2, 2}, true}, // forward loop 0 -> 2 -> 3 -> 0
		{[]int{-1, 2}, false},         // direction flips
		{[]int{-2, 1, -1, -2, -2}, false},
		{[]int{1, 1, 2}, true},
		{[]int{-1, -2, -3, -4, -5, 6}, false},
		{[]int{1}, false}, // fewer than 2 elements
		{nil, false},
		{[]int{1, 1}, true}, // 0 -> 1 -> 0
	}
	for _, c := range cases {
		in := slices.Clone(c.nums)
		if got := CircularArrayLoop(in); got != c.want {
			t.Errorf("CircularArrayLoop(%v) = %v, want %v", c.nums, got, c.want)
		}
	}
}

// A value that is a multiple of n returns to its own index — Floyd sees a
// cycle, but rule 2 says length-1 loops do not count. Both cells here are
// self-loops, so there is no other candidate to rescue the answer.
func TestCircularArrayLoopRejectsSelfLoop(t *testing.T) {
	if CircularArrayLoop([]int{2, 2}) {
		// n = 2, so each cell steps straight back to itself.
		t.Error("length-1 self loops must not count as circular loops")
	}
	if CircularArrayLoop([]int{3, 3, 3}) {
		// n = 3, same thing with a larger multiple.
		t.Error("length-1 self loops must not count, whatever the multiple")
	}

	// ⚠️ Contrast: [3,1,2] DOES contain a loop. Index 0 self-loops and is
	// correctly rejected, but 1 -> 2 -> 1 is a genuine forward loop of
	// length 2, so the answer is true. Rejecting a self-loop must not make
	// the whole sweep give up.
	if !CircularArrayLoop([]int{3, 1, 2}) {
		t.Error("a rejected self loop must not mask a valid loop elsewhere")
	}

	if !CircularArrayLoop([]int{-1, -1, -1}) {
		// All backward, 0 -> 2 -> 1 -> 0: a genuine loop of length 3.
		t.Error("an all-backward loop of length 3 is valid")
	}
}

// The double modulo must handle a negative step without panicking.
func TestCircularArrayLoopNegativeIndexing(t *testing.T) {
	// nums[0] = -5 with n = 3: (0 + -5) % 3 = -2 in Go, which would panic as
	// an index. The double modulo maps it to 1.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked on a negative step: %v", r)
		}
	}()
	CircularArrayLoop([]int{-5, 1, 1})
}
