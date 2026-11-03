import java.util.*;

/**
 * ============================================================================
 * CLONE GRAPH (LeetCode 133)
 * ============================================================================
 *
 * PROBLEM STATEMENT:
 * Given a reference to a node in a connected undirected graph, return a deep
 * copy (clone) of the graph — every node and every edge duplicated, with no
 * shared references to the original.
 *
 * PATTERN:
 * - **BFS/DFS + visited map used as a "clone registry"**: the hard part isn't
 *   traversal, it's not cloning the same node twice when a cycle brings you
 *   back to it. `Map<Node, Node>` maps ORIGINAL node -> its CLONE, so any time
 *   we meet a node again we reuse the clone instead of making a new one.
 *
 * WHEN TO USE:
 * - "Deep copy a graph / linked structure with cycles" → visited map keyed by
 *   original reference, value = the corresponding clone. Same idea as
 *   deep-cloning a linked list with random pointers.
 *
 * REAL-WORLD ANALOGIES:
 * - Serialization/deserialization of object graphs (e.g. JSON.parse with
 *   circular refs, or Java's deep clone of a linked object model).
 * - Copying a social network graph for a sandboxed test environment without
 *   aliasing the production objects.
 *
 * COMPLEXITY:
 *   Time:  O(V + E) — every node visited once, every edge processed once.
 *   Space: O(V) — visited map + BFS queue.
 *
 * DRY-RUN on a 3-node triangle 1-2-3-1:
 *   start at node(1): clone(1) created, queued
 *   pop node(1): neighbors [2,3] → clone(2), clone(3) created & queued;
 *                clone(1).neighbors = [clone(2), clone(3)]
 *   pop node(2): neighbor [1,3] → clone(1) already exists (reuse), clone(3) exists (reuse)
 *                clone(2).neighbors = [clone(1), clone(3)]
 *   pop node(3): similarly wires up using existing clones
 *   → fully cloned graph, no infinite loop despite the cycle
 * ============================================================================
 */
class Node {
    public int val;
    public List<Node> neighbors;
    public Node(int val) {
        this.val = val;
        this.neighbors = new ArrayList<>();
    }
}

class CloneGraph {
    public Node cloneGraph(Node node) {
        if (node == null) return null;

        // visited doubles as: (1) cycle guard, (2) lookup from original -> clone
        Map<Node, Node> visited = new HashMap<>();
        Queue<Node> queue = new ArrayDeque<>();

        queue.offer(node);
        visited.put(node, new Node(node.val)); // clone the start node up front

        while (!queue.isEmpty()) {
            Node current = queue.poll(); // an ORIGINAL node whose clone already exists in `visited`
            for (Node neighbor : current.neighbors) {
                if (!visited.containsKey(neighbor)) {
                    // first time seeing this original neighbor — clone it and queue
                    // it so its own neighbors get processed later
                    visited.put(neighbor, new Node(neighbor.val));
                    queue.offer(neighbor);
                }
                // wire the edge on the CLONE side: clone(current) -> clone(neighbor).
                // Whether neighbor was just created or already existed, this line
                // is what actually rebuilds the edge in the copy.
                visited.get(current).neighbors.add(visited.get(neighbor));
            }
        }

        return visited.get(node); // the clone corresponding to the original start node
    }
}
