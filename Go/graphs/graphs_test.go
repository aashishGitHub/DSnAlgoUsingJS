package graphs

import (
	"slices"
	"testing"
)

func TestCloneGraph(t *testing.T) {
	// Build 1-2, 1-4, 2-3, 3-4 (a square).
	n1 := &Node{Val: 1}
	n2 := &Node{Val: 2}
	n3 := &Node{Val: 3}
	n4 := &Node{Val: 4}
	n1.Neighbors = []*Node{n2, n4}
	n2.Neighbors = []*Node{n1, n3}
	n3.Neighbors = []*Node{n2, n4}
	n4.Neighbors = []*Node{n1, n3}

	clone := CloneGraph(n1)
	if clone == nil || clone.Val != 1 {
		t.Fatalf("CloneGraph = %v", clone)
	}
	if clone == n1 {
		t.Fatal("clone must be a distinct node, not the original")
	}
	// Walk the clone and verify shape, values, and that no original leaked in.
	seen := map[*Node]bool{}
	originals := map[*Node]bool{n1: true, n2: true, n3: true, n4: true}
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil || seen[n] {
			return
		}
		seen[n] = true
		if originals[n] {
			t.Errorf("clone references an original node with Val %d", n.Val)
		}
		if len(n.Neighbors) != 2 {
			t.Errorf("node %d has %d neighbours, want 2", n.Val, len(n.Neighbors))
		}
		for _, nb := range n.Neighbors {
			walk(nb)
		}
	}
	walk(clone)
	if len(seen) != 4 {
		t.Errorf("clone has %d nodes, want 4", len(seen))
	}

	if got := CloneGraph(nil); got != nil {
		t.Error("CloneGraph(nil) must be nil")
	}
	// A lone node with a self-loop is the tightest cycle the map must survive.
	solo := &Node{Val: 1}
	solo.Neighbors = []*Node{solo}
	c := CloneGraph(solo)
	if c == solo || c.Neighbors[0] != c {
		t.Error("self-loop was not cloned correctly")
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK tests — mirrored from the JavaScript side.
// ---------------------------------------------------------------------------

func TestBuildAdjacencyList(t *testing.T) {
	adj := BuildAdjacencyList(3, [][]int{{0, 1}, {1, 2}}, false)
	if got, want := adj[0], []int{1}; !slices.Equal(got, want) {
		t.Errorf("adj[0] = %v, want %v", got, want)
	}
	if got, want := adj[1], []int{0, 2}; !slices.Equal(got, want) {
		t.Errorf("adj[1] = %v, want %v (undirected adds both ways)", got, want)
	}

	directed := BuildAdjacencyList(3, [][]int{{0, 1}, {1, 2}}, true)
	if got := directed[1]; !slices.Equal(got, []int{2}) {
		t.Errorf("directed adj[1] = %v, want [2]", got)
	}
	if got := directed[2]; len(got) != 0 {
		t.Errorf("directed adj[2] = %v, want empty", got)
	}
}

// An isolated node must still be a key, so traversals can find it.
func TestBuildAdjacencyListKeepsIsolatedNodes(t *testing.T) {
	adj := BuildAdjacencyList(4, [][]int{{0, 1}}, false)
	if len(adj) != 4 {
		t.Errorf("got %d keys, want 4 — isolated nodes must appear", len(adj))
	}
	if got, ok := adj[3]; !ok || len(got) != 0 {
		t.Errorf("adj[3] = %v (present=%v), want an empty slice", got, ok)
	}
}

func TestBFSTraversal(t *testing.T) {
	// 0 - 1 - 3
	// |
	// 2
	adj := BuildAdjacencyList(4, [][]int{{0, 1}, {0, 2}, {1, 3}}, false)
	got := BFSTraversal(adj, 0)
	if want := []int{0, 1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("BFSTraversal = %v, want %v", got, want)
	}
}

// Marking on enqueue means no node can appear twice, even in a cycle.
func TestBFSTraversalNoDuplicatesInCycle(t *testing.T) {
	adj := BuildAdjacencyList(3, [][]int{{0, 1}, {1, 2}, {2, 0}}, false)
	got := BFSTraversal(adj, 0)
	if len(got) != 3 {
		t.Errorf("BFSTraversal on a triangle = %v, want 3 distinct nodes", got)
	}
	seen := map[int]bool{}
	for _, n := range got {
		if seen[n] {
			t.Fatalf("node %d visited twice: %v", n, got)
		}
		seen[n] = true
	}
}

func TestDFSTraversal(t *testing.T) {
	adj := BuildAdjacencyList(4, [][]int{{0, 1}, {0, 2}, {1, 3}}, false)
	got := DFSTraversal(adj, 0)
	if want := []int{0, 1, 3, 2}; !slices.Equal(got, want) {
		t.Errorf("DFSTraversal = %v, want %v", got, want)
	}
}

// Both traversals cover exactly the start node's component, and terminate on
// a cyclic graph.
func TestTraversalsCoverOneComponent(t *testing.T) {
	// Two components: {0,1} and {2,3}
	adj := BuildAdjacencyList(4, [][]int{{0, 1}, {2, 3}}, false)
	for name, got := range map[string][]int{
		"BFS": BFSTraversal(adj, 0),
		"DFS": DFSTraversal(adj, 0),
	} {
		if len(got) != 2 {
			t.Errorf("%s from node 0 = %v, want only its 2-node component", name, got)
		}
	}
}

func TestIsBipartite(t *testing.T) {
	cases := []struct {
		graph [][]int
		want  bool
	}{
		{[][]int{{1, 3}, {0, 2}, {1, 3}, {0, 2}}, true},        // even cycle
		{[][]int{{1, 2, 3}, {0, 2}, {0, 1, 3}, {0, 2}}, false}, // triangle inside
		{[][]int{{1}, {0}}, true},                              // single edge
		{[][]int{{}, {}}, true},                                // no edges at all
		{[][]int{{1, 2}, {0, 2}, {0, 1}}, false},               // triangle: odd cycle
		{nil, true},                                            // empty graph
	}
	for _, c := range cases {
		if got := IsBipartite(c.graph); got != c.want {
			t.Errorf("IsBipartite(%v) = %v, want %v", c.graph, got, c.want)
		}
	}
}

// The outer loop must colour every component, not just node 0's.
func TestIsBipartiteChecksEveryComponent(t *testing.T) {
	// Component {0,1} is fine; component {2,3,4} is a triangle.
	graph := [][]int{
		{1},    // 0
		{0},    // 1
		{3, 4}, // 2
		{2, 4}, // 3
		{2, 3}, // 4
	}
	if IsBipartite(graph) {
		t.Error("a bad component away from node 0 must still be detected")
	}
}

func TestLadderLength(t *testing.T) {
	cases := []struct {
		begin, end string
		words      []string
		want       int
	}{
		{"hit", "cog", []string{"hot", "dot", "dog", "lot", "log", "cog"}, 5},
		{"hit", "cog", []string{"hot", "dot", "dog", "lot", "log"}, 0}, // end absent
		{"a", "c", []string{"a", "b", "c"}, 2},
		{"hot", "dog", []string{"hot", "dog"}, 0}, // no single-letter bridge
		{"hit", "hot", []string{"hot"}, 2},
	}
	for _, c := range cases {
		if got := LadderLength(c.begin, c.end, c.words); got != c.want {
			t.Errorf("LadderLength(%q, %q, %v) = %d, want %d",
				c.begin, c.end, c.words, got, c.want)
		}
	}
}
