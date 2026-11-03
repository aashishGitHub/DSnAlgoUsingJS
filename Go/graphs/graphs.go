// Package graphs covers traversal of a real graph — adjacency lists and node
// pointers, as opposed to a grid.
//
// PATTERN         DFS / BFS with a visited set
// WHEN TO USE     "clone this graph", "are these connected", "shortest hop
// count", bipartite checks, word ladders.
// WASTE IT KILLS  Re-exploring nodes already accounted for — and, when
// cloning, creating a second copy of a node you have already copied.
//
// DFS OR BFS? Same rule as everywhere: DFS for connectivity and enumeration,
// BFS when the answer is a DISTANCE in edges, because BFS visits in order of
// distance and the first arrival is therefore the shortest.
//
// THE VISITED SET IS THE WHOLE ALGORITHM in a cyclic graph. Without it, a
// cycle makes any traversal loop forever; with it, every node is handled once
// and the traversal is O(V + E).
//
// WHERE THE RELATED PROBLEMS LIVE (this tree splits by pattern, not by shape):
//   - grid problems (islands, flood fill, spreading) -> islandsmatrix
//   - dependency ordering (course schedule, alien dictionary) -> toposort
//   - connectivity via disjoint sets (components, redundant edge) -> unionfind
//   - weighted shortest paths (Dijkstra, Bellman-Ford) -> shortestpath
package graphs

// ---------------------------------------------------------------------------
// General graphs
// ---------------------------------------------------------------------------

// Node is an adjacency-list graph node (LC133).
type Node struct {
	Val       int
	Neighbors []*Node
}

// CloneGraph deep-copies a connected undirected graph (LC133). O(V+E).
//
// THE ONE LINE THAT MATTERS: register the clone in the map BEFORE recursing into
// neighbours. A graph has cycles, so a neighbour will point back at this node;
// if it is not registered yet the recursion loops forever. The map serves as
// both the visited set and the original -> clone lookup.
func CloneGraph(node *Node) *Node {
	clones := map[*Node]*Node{}
	var dfs func(*Node) *Node
	dfs = func(n *Node) *Node {
		if n == nil {
			return nil
		}
		if c, ok := clones[n]; ok {
			return c // already cloned: return the same instance, do not re-copy
		}
		clone := &Node{Val: n.Val}
		clones[n] = clone // register FIRST, then recurse
		for _, nb := range n.Neighbors {
			clone.Neighbors = append(clone.Neighbors, dfs(nb))
		}
		return clone
	}
	return dfs(node)
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/Graph/graphPatterns.ts).
// The narrative lives in the JS file; only "GO NOTE" material is added here.
// ---------------------------------------------------------------------------

// BuildAdjacencyList turns an edge list into an adjacency list over nodes
// 0..n-1. O(V + E). JS: buildAdjacencyList.
//
// THE STEP PEOPLE SKIP AND THEN REGRET: almost every graph problem hands you
// an edge list, and almost every algorithm wants an adjacency list. Doing this
// conversion first, as its own named step, is what stops the traversal from
// being tangled up with input parsing.
//
// The `directed` flag is the entire difference between a one-way and a two-way
// graph: an undirected graph is just a directed one where every edge is added
// in both directions.
//
// GO NOTE — a map[int][]int is used to mirror the JS shape, but for nodes
// numbered 0..n-1 a [][]int is strictly better in Go: contiguous, no hashing,
// and indexable directly. The map earns its place only when node IDs are
// sparse or not integers. Note also that appending to a missing map key WORKS
// without initialisation — append(nil, v) allocates — which is why no
// "if the key is absent, create the slice" guard is needed here.
func BuildAdjacencyList(n int, edges [][]int, directed bool) map[int][]int {
	adj := make(map[int][]int, n)
	for i := 0; i < n; i++ {
		adj[i] = []int{} // ensure isolated nodes still appear as keys
	}
	for _, e := range edges {
		u, v := e[0], e[1]
		adj[u] = append(adj[u], v)
		if !directed {
			adj[v] = append(adj[v], u)
		}
	}
	return adj
}

// BFSTraversal returns nodes in breadth-first order from start.
// O(V + E) time, O(V) space. JS: bfsTraversal.
//
// ⭐ MARK ON ENQUEUE, NOT ON DEQUEUE. This is the one detail that matters. If
// you only mark a node when you pop it, a node reachable from two different
// neighbours gets pushed twice and appears twice in the output — and in a
// dense graph the queue can blow up to O(E). Marking as it enters the queue
// makes "in the queue" and "visited" the same thing.
//
// GO NOTE — `queue = queue[1:]` pops in O(1) by advancing the slice header,
// where JS's queue.shift() re-indexes the whole array and is O(n), making the
// JS twin quietly O(V²) on a large graph. The trade-off is that the popped
// elements stay reachable in the backing array until the slice is collected —
// irrelevant here, but worth knowing for a long-lived queue.
func BFSTraversal(adj map[int][]int, start int) []int {
	order := []int{}
	visited := map[int]bool{start: true} // marked on ENQUEUE — see above
	queue := []int{start}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		order = append(order, node)

		for _, next := range adj[node] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return order
}

// DFSTraversal returns nodes in depth-first order from start.
// O(V + E) time, O(V) space. JS: dfsTraversal.
//
// The visited check sits at the TOP of the recursion rather than before each
// call, so a node reached by several paths is handled once and the cycle case
// needs no separate guard.
//
// ⚠️ BOTH TRAVERSALS ONLY REACH start'S COMPONENT. To cover a disconnected
// graph you must loop over every node and traverse from each unvisited one —
// which is exactly what IsBipartite below does, and why it has an outer loop.
func DFSTraversal(adj map[int][]int, start int) []int {
	order := []int{}
	visited := map[int]bool{}

	var dfs func(node int)
	dfs = func(node int) {
		if visited[node] {
			return
		}
		visited[node] = true
		order = append(order, node)
		for _, next := range adj[node] {
			dfs(next)
		}
	}

	dfs(start)
	return order
}

// IsBipartite reports whether the graph can be 2-coloured (LC785).
// O(V + E) time, O(V) space. JS: isBipartite.
//
// THE EQUIVALENCE THAT MAKES IT EASY: a graph is bipartite iff it contains no
// ODD-LENGTH cycle. You never have to look for cycles though — just try to
// 2-colour it. Give a start node colour 0, every neighbour the opposite
// colour, and if you ever meet an edge whose two ends already share a colour,
// an odd cycle exists and the answer is false.
//
// THE OUTER LOOP IS NOT OPTIONAL: the graph may be disconnected, and each
// component must be coloured from its own seed. Colouring only from node 0 is
// the standard wrong answer.
//
// GO NOTE — the colour slice is initialised to -1 for "uncoloured", because
// Go zero-initialises to 0 and 0 is a real colour here. Any sentinel scheme
// that collides with a valid value is a bug waiting to happen; the alternative
// is a separate []bool "coloured" slice.
func IsBipartite(graph [][]int) bool {
	n := len(graph)
	colour := make([]int, n)
	for i := range colour {
		colour[i] = -1 // -1 = not yet coloured; 0 is a real colour
	}

	for start := 0; start < n; start++ {
		if colour[start] != -1 {
			continue // this component is already done
		}

		colour[start] = 0
		queue := []int{start}

		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]

			for _, neighbour := range graph[node] {
				switch {
				case colour[neighbour] == -1:
					colour[neighbour] = 1 - colour[node] // flip 0<->1
					queue = append(queue, neighbour)
				case colour[neighbour] == colour[node]:
					return false // same colour across an edge => odd cycle
				}
			}
		}
	}
	return true
}

// LadderLength is Word Ladder (LC127): the number of words in the shortest
// transformation chain from beginWord to endWord, changing one letter at a
// time and staying inside wordList. Returns 0 when unreachable.
// O(N·L²) time where N = len(wordList) and L = word length.
// JS: ladderLength.
//
// ⭐ TWO IDEAS, AND THE SECOND IS THE INTERESTING ONE:
//
//  1. This is BFS, because the question is a DISTANCE ("shortest chain"). The
//     graph is implicit: words are nodes, and an edge joins two words that
//     differ in exactly one letter.
//
//  2. DO NOT BUILD THAT GRAPH BY COMPARING EVERY PAIR — that is O(N²·L) and
//     is the answer that runs out of time. Instead bucket words by WILDCARD
//     PATTERN: "hot" files under "*ot", "h*t" and "ho*". Two words are
//     neighbours exactly when they share a bucket, so neighbours are found in
//     O(L) lookups instead of O(N) comparisons. Precomputing a cheap key that
//     groups related items is the transferable move — the same trick as
//     grouping anagrams by their sorted letters.
//
// The level-by-level loop (rather than a per-node queue) is what makes the
// step count easy to reason about: one full level consumed = one more word in
// the chain.
func LadderLength(beginWord, endWord string, wordList []string) int {
	dictionary := make(map[string]bool, len(wordList))
	for _, w := range wordList {
		dictionary[w] = true
	}
	if !dictionary[endWord] {
		return 0 // not in the dictionary, so unreachable by definition
	}

	// Bucket every word under each of its wildcard patterns — see idea 2.
	buckets := map[string][]string{}
	for word := range dictionary {
		for i := 0; i < len(word); i++ {
			pattern := word[:i] + "*" + word[i+1:]
			buckets[pattern] = append(buckets[pattern], word)
		}
	}

	visited := map[string]bool{beginWord: true} // mark on ENQUEUE
	queue := []string{beginWord}
	steps := 1 // the chain length counts beginWord itself

	for len(queue) > 0 {
		nextLevel := []string{}

		for _, word := range queue {
			if word == endWord {
				return steps
			}
			for i := 0; i < len(word); i++ {
				pattern := word[:i] + "*" + word[i+1:]
				for _, neighbour := range buckets[pattern] {
					if !visited[neighbour] {
						visited[neighbour] = true
						nextLevel = append(nextLevel, neighbour)
					}
				}
			}
		}

		queue = nextLevel
		steps++ // one whole level consumed = one more word in the chain
	}

	return 0 // queue drained without reaching endWord
}
