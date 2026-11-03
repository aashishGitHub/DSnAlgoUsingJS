import java.util.*;

/**
 * ============================================================================
 * COURSE SCHEDULE (LeetCode 207)
 * ============================================================================
 *
 * PROBLEM STATEMENT:
 * There are `numCourses` courses labeled 0..n-1. `prerequisites[i] = [a, b]`
 * means you must take course b before course a. Return true if you can
 * finish all courses (i.e., the prerequisite graph has no cycle).
 *
 *   Input:  numCourses=2, prerequisites=[[1,0]]
 *   Output: true  (take 0, then 1)
 *
 * PATTERN:
 * - **Topological sort via Kahn's algorithm (BFS)**: build a directed graph
 *   from prerequisites, track each node's in-degree (# of unfinished
 *   prerequisites). Start BFS from every node with in-degree 0 (no
 *   prerequisites needed). Each time we "finish" a course, decrement its
 *   neighbors' in-degree; a neighbor becomes eligible (enqueued) once its
 *   in-degree hits 0. If we can visit ALL courses this way, there's no
 *   cycle. If some courses never reach in-degree 0, a cycle is blocking them.
 *
 * WHEN TO USE:
 * - "Detect a cycle in a directed graph" or "find a valid ordering of tasks
 *   with dependencies" → topological sort. BFS version (Kahn's) is often
 *   preferred over DFS because it avoids recursion depth issues and directly
 *   answers "is there a cycle?" via the final visited count.
 *
 * REAL-WORLD ANALOGIES:
 * - Build systems (Makefile/Gradle/npm): can't build target A before its
 *   dependencies finish — a circular dependency means the build can never start.
 * - Task schedulers with dependency chains (CI pipelines, workflow engines).
 *
 * COMPLEXITY:
 *   Time:  O(V + E) — build graph O(E), BFS visits every node/edge once.
 *   Space: O(V + E) — adjacency list + in-degree array + queue.
 *
 * DRY-RUN on numCourses=4, prerequisites=[[1,0],[2,0],[3,1],[3,2]]:
 *   graph: 0->[1,2], 1->[3], 2->[3]
 *   inDegree: [0,1,1,2]
 *   queue starts with [0] (only in-degree 0)
 *   pop 0, visited=1 → decrement 1,2 → both hit 0 → queue=[1,2]
 *   pop 1, visited=2 → decrement 3 → inDegree[3]=1 (not 0 yet)
 *   pop 2, visited=3 → decrement 3 → inDegree[3]=0 → queue=[3]
 *   pop 3, visited=4 → visited == numCourses → true (no cycle)
 * ============================================================================
 */
class CourseSchedule {
    public boolean canFinish(int numCourses, int[][] prerequisites) {
        // adjacency list: graph.get(pre) = list of courses that need `pre` finished first
        List<List<Integer>> graph = new ArrayList<>();
        for (int i = 0; i < numCourses; i++) {
            graph.add(new ArrayList<>());
        }

        int[] inDegree = new int[numCourses]; // inDegree[course] = # of prerequisites not yet taken

        for (int[] prereq : prerequisites) {
            int course = prereq[0];
            int pre = prereq[1];
            graph.get(pre).add(course); // edge: pre -> course
            inDegree[course]++;
        }

        // seed the queue with every course that has NO prerequisites — these
        // are safe to "take" immediately, same idea as multi-source BFS.
        Queue<Integer> queue = new ArrayDeque<>();
        for (int i = 0; i < numCourses; i++) {
            if (inDegree[i] == 0) {
                queue.offer(i);
            }
        }

        int visited = 0; // count of courses successfully "taken" in topological order
        while (!queue.isEmpty()) {
            int course = queue.poll();
            visited++;
            for (int next : graph.get(course)) {
                inDegree[next]--; // one of `next`'s prerequisites is now satisfied
                if (inDegree[next] == 0) {
                    queue.offer(next); // all of `next`'s prerequisites are done — it's unlockable now
                }
            }
        }

        // If a cycle exists, the courses inside it never reach in-degree 0,
        // so they're never enqueued — visited ends up short of numCourses.
        return visited == numCourses;
    }
}
