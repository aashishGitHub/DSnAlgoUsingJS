package intervals

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	cases := []struct {
		in, want [][]int
	}{
		{[][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][]int{{1, 6}, {8, 10}, {15, 18}}},
		{[][]int{{1, 4}, {4, 5}}, [][]int{{1, 5}}},         // touching counts as overlap
		{[][]int{{1, 4}, {2, 3}}, [][]int{{1, 4}}},         // fully nested needs max()
		{[][]int{{5, 6}, {1, 2}}, [][]int{{1, 2}, {5, 6}}}, // unsorted input
		{[][]int{{1, 4}}, [][]int{{1, 4}}},
	}
	for _, c := range cases {
		if got := Merge(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Merge(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	if got := Merge(nil); got != nil {
		t.Errorf("Merge(nil) = %v, want nil", got)
	}
}

func TestMergeDoesNotMutateCaller(t *testing.T) {
	// copy() on [][]int is shallow — this guards the aliasing trap.
	in := [][]int{{1, 3}, {2, 6}}
	want := [][]int{{1, 3}, {2, 6}}
	Merge(in)
	if !reflect.DeepEqual(in, want) {
		t.Errorf("Merge mutated its input: %v, want %v", in, want)
	}
}

func TestInsert(t *testing.T) {
	cases := []struct {
		in       [][]int
		newIv    []int
		want     [][]int
		scenario string
	}{
		{[][]int{{1, 3}, {6, 9}}, []int{2, 5}, [][]int{{1, 5}, {6, 9}}, "overlaps the first"},
		{
			[][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16}},
			[]int{4, 8},
			[][]int{{1, 2}, {3, 10}, {12, 16}},
			"swallows three intervals",
		},
		{nil, []int{5, 7}, [][]int{{5, 7}}, "empty list"},
		{[][]int{{1, 5}}, []int{6, 8}, [][]int{{1, 5}, {6, 8}}, "appends after"},
		{[][]int{{3, 5}}, []int{1, 2}, [][]int{{1, 2}, {3, 5}}, "prepends before"},
		{[][]int{{1, 5}}, []int{2, 3}, [][]int{{1, 5}}, "already contained"},
	}
	for _, c := range cases {
		if got := Insert(c.in, c.newIv); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Insert(%v,%v) [%s] = %v, want %v", c.in, c.newIv, c.scenario, got, c.want)
		}
	}
}

func TestEraseOverlapIntervals(t *testing.T) {
	cases := []struct {
		in   [][]int
		want int
	}{
		{[][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}, 1},
		{[][]int{{1, 2}, {1, 2}, {1, 2}}, 2},
		{[][]int{{1, 2}, {2, 3}}, 0}, // touching is not overlapping here
		{[][]int{{1, 100}, {11, 22}, {1, 11}, {2, 12}}, 2},
		{nil, 0},
	}
	for _, c := range cases {
		if got := EraseOverlapIntervals(c.in); got != c.want {
			t.Errorf("EraseOverlapIntervals(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestCanAttendMeetings(t *testing.T) {
	if CanAttendMeetings([][]int{{0, 30}, {5, 10}, {15, 20}}) {
		t.Error("expected a conflict")
	}
	if !CanAttendMeetings([][]int{{7, 10}, {2, 4}}) {
		t.Error("expected no conflict")
	}
	if !CanAttendMeetings([][]int{{1, 2}, {2, 3}}) {
		t.Error("back-to-back meetings are attendable")
	}
	if !CanAttendMeetings(nil) {
		t.Error("no meetings is attendable")
	}
}

func TestMinMeetingRooms(t *testing.T) {
	cases := []struct {
		in   [][]int
		want int
	}{
		{[][]int{{0, 30}, {5, 10}, {15, 20}}, 2},
		{[][]int{{7, 10}, {2, 4}}, 1},
		{[][]int{{1, 5}, {2, 6}, {3, 7}}, 3},
		{[][]int{{1, 2}, {2, 3}, {3, 4}}, 1}, // a room freed at 2 is reusable at 2
		{[][]int{{9, 10}, {4, 9}, {4, 17}}, 2},
		{nil, 0},
	}
	for _, c := range cases {
		if got := MinMeetingRooms(c.in); got != c.want {
			t.Errorf("MinMeetingRooms(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestIntervalIntersection(t *testing.T) {
	a := [][]int{{0, 2}, {5, 10}, {13, 23}, {24, 25}}
	b := [][]int{{1, 5}, {8, 12}, {15, 24}, {25, 26}}
	want := [][]int{{1, 2}, {5, 5}, {8, 10}, {15, 23}, {24, 24}, {25, 25}}
	if got := IntervalIntersection(a, b); !reflect.DeepEqual(got, want) {
		t.Errorf("IntervalIntersection = %v, want %v", got, want)
	}
	if got := IntervalIntersection(nil, b); len(got) != 0 {
		t.Errorf("IntervalIntersection(nil,b) = %v", got)
	}
	// Disjoint lists intersect nowhere.
	if got := IntervalIntersection([][]int{{1, 2}}, [][]int{{5, 6}}); len(got) != 0 {
		t.Errorf("disjoint = %v", got)
	}
}

func TestIntervalsOverlap(t *testing.T) {
	cases := []struct {
		a, b []int
		want bool
	}{
		{[]int{1, 3}, []int{2, 4}, true},  // partial
		{[]int{1, 5}, []int{2, 3}, true},  // containment
		{[]int{1, 2}, []int{2, 3}, true},  // touching counts (closed intervals)
		{[]int{1, 2}, []int{3, 4}, false}, // disjoint, a first
		{[]int{3, 4}, []int{1, 2}, false}, // disjoint, b first
		{[]int{1, 1}, []int{1, 1}, true},  // degenerate points
	}
	for _, c := range cases {
		if got := IntervalsOverlap(c.a, c.b); got != c.want {
			t.Errorf("IntervalsOverlap(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
		// The predicate must be symmetric.
		if got := IntervalsOverlap(c.b, c.a); got != c.want {
			t.Errorf("IntervalsOverlap is asymmetric for %v / %v", c.a, c.b)
		}
	}
}

func TestIsIntervalCovered(t *testing.T) {
	cases := []struct {
		covered, covering []int
		want              bool
	}{
		{[]int{2, 3}, []int{1, 5}, true},
		{[]int{1, 5}, []int{1, 5}, true},  // identical counts as covered
		{[]int{1, 6}, []int{1, 5}, false}, // extends past the right edge
		{[]int{0, 3}, []int{1, 5}, false}, // starts before the left edge
		{[]int{2, 4}, []int{3, 9}, false}, // overlaps but is not contained
	}
	for _, c := range cases {
		if got := IsIntervalCovered(c.covered, c.covering); got != c.want {
			t.Errorf("IsIntervalCovered(%v, %v) = %v, want %v",
				c.covered, c.covering, got, c.want)
		}
	}
}

// Containment must imply overlap, but never the reverse.
func TestCoveredImpliesOverlap(t *testing.T) {
	covered, covering := []int{2, 3}, []int{1, 5}
	if IsIntervalCovered(covered, covering) && !IntervalsOverlap(covered, covering) {
		t.Error("an interval covered by another must also overlap it")
	}
	a, b := []int{1, 3}, []int{2, 4}
	if IntervalsOverlap(a, b) && IsIntervalCovered(a, b) {
		t.Error("overlapping is weaker than covering; this pair is not contained")
	}
}

func TestSortIntervalsByStartAndEnd(t *testing.T) {
	input := [][]int{{5, 6}, {1, 9}, {3, 4}}

	byStart := SortIntervalsByStart(input)
	if want := [][]int{{1, 9}, {3, 4}, {5, 6}}; !reflect.DeepEqual(byStart, want) {
		t.Errorf("SortIntervalsByStart = %v, want %v", byStart, want)
	}

	byEnd := SortIntervalsByEnd(input)
	if want := [][]int{{3, 4}, {5, 6}, {1, 9}}; !reflect.DeepEqual(byEnd, want) {
		t.Errorf("SortIntervalsByEnd = %v, want %v", byEnd, want)
	}
}

// Unlike the JS twin (Array.sort mutates), the Go versions must not disturb
// the caller's slice — the doc comment promises this.
func TestSortIntervalsDoesNotMutateInput(t *testing.T) {
	input := [][]int{{5, 6}, {1, 9}, {3, 4}}
	SortIntervalsByStart(input)
	SortIntervalsByEnd(input)
	if want := [][]int{{5, 6}, {1, 9}, {3, 4}}; !reflect.DeepEqual(input, want) {
		t.Errorf("input was reordered: got %v, want %v", input, want)
	}
}

func TestFindMinArrowShots(t *testing.T) {
	cases := []struct {
		points [][]int
		want   int
	}{
		{[][]int{{10, 16}, {2, 8}, {1, 6}, {7, 12}}, 2},
		{[][]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}}, 4}, // all disjoint
		{[][]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}}, 2}, // touching share arrows
		{[][]int{{1, 10}, {2, 9}, {3, 8}}, 1},        // nested: one arrow
		{[][]int{{1, 2}}, 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := FindMinArrowShots(c.points); got != c.want {
			t.Errorf("FindMinArrowShots(%v) = %d, want %d", c.points, got, c.want)
		}
	}
}

func TestRemoveCoveredIntervals(t *testing.T) {
	cases := []struct {
		intervals [][]int
		want      int
	}{
		{[][]int{{1, 4}, {3, 6}, {2, 8}}, 2},
		{[][]int{{1, 4}, {2, 3}}, 1},
		{[][]int{{1, 2}, {1, 4}, {3, 4}}, 1},
		{[][]int{{1, 2}, {3, 4}, {5, 6}}, 3}, // nothing covers anything
		{[][]int{{1, 5}}, 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := RemoveCoveredIntervals(c.intervals); got != c.want {
			t.Errorf("RemoveCoveredIntervals(%v) = %d, want %d", c.intervals, got, c.want)
		}
	}
}

// The tie-break must sort equal starts by DESCENDING end. With the wrong tie
// break, [1,4] would be judged covered by [1,2] and this would return 1.
func TestRemoveCoveredIntervalsTieBreak(t *testing.T) {
	if got := RemoveCoveredIntervals([][]int{{1, 2}, {1, 4}}); got != 1 {
		t.Errorf("got %d, want 1 — [1,2] is covered by [1,4]", got)
	}
	if got := RemoveCoveredIntervals([][]int{{1, 4}, {1, 4}}); got != 1 {
		t.Errorf("got %d, want 1 — identical intervals cover each other", got)
	}
}

func TestEmployeeFreeTime(t *testing.T) {
	cases := []struct {
		schedule [][][]int
		want     [][]int
	}{
		{
			[][][]int{{{1, 2}, {5, 6}}, {{1, 3}}, {{4, 10}}},
			[][]int{{3, 4}},
		},
		{
			[][][]int{{{1, 3}, {6, 7}}, {{2, 4}}, {{2, 5}, {9, 12}}},
			[][]int{{5, 6}, {7, 9}},
		},
		{ // one employee, gaps are their own idle time
			[][][]int{{{1, 2}, {4, 5}}},
			[][]int{{2, 4}},
		},
		{ // touching intervals leave no free time
			[][][]int{{{1, 2}}, {{2, 3}}},
			[][]int{},
		},
		{nil, [][]int{}},
	}
	for _, c := range cases {
		got := EmployeeFreeTime(c.schedule)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("EmployeeFreeTime(%v) = %v, want %v", c.schedule, got, c.want)
		}
	}
}
