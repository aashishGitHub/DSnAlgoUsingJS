import java.util.*;

/**
 * ============================================================================
 * ROTTING ORANGES (LeetCode 994)
 * ============================================================================
 *
 * PROBLEM STATEMENT:
 * A grid cell is 0 (empty), 1 (fresh orange), or 2 (rotten orange). Every
 * minute, any fresh orange adjacent (4-directionally) to a rotten orange
 * becomes rotten. Return the minimum minutes until no cell is fresh, or -1
 * if that's impossible.
 *e
 *   Input:  [[2,1,1],[1,1,0],[0,1,1]]
 *   Output: 4
 *
 * PATTERN:
 * - **Multi-source BFS**. Instead of starting BFS from one node, seed the
 *   queue with EVERY rotten orange at once. BFS naturally expands level by
 *   level — each level = one minute, because rot spreads simultaneously
 *   from all rottn sources, not one at a time.
 *
 * WHEN TO USE:
 * - "Spread/infection/fire spreads simultaneously from multiple starting
 *   points, find time until fully spread" → multi-source BFS, level = time step.
 *   Same shape as "walls and gates" or "shortest distance from any exit".
 *
 * REAL-WORLD ANALOGIES:    
 * - Epidemiology: simulate infection spreading from multiple patient-zero
 *   locations simultaneously, minute by minute.
 * - Network outage propagation: multiple failed nodes cascade failure to
 *   neighbors over time.
 *
 * COMPLEXITY:
 *   Time:  O(rows * cols) — every cell enqueued/dequeued at most once.
 *   Space: O(rows * cols) — queue can hold up to all cells in the worst case.
 *
 * DRY-RUN on [[2,1,1],[1,1,0],[0,1,1]]:
 *   minute 0: queue = [(0,0)]  (the one rotten cell), fresh = 6
 *   minute 1: (0,0) rots (0,1) and (1,0) → fresh = 4, queue = [(0,1),(1,0)]
 *   minute 2: (0,1) rots (1,1); (1,0) rots nothing new → fresh = 3
 *   minute 3: (1,1) rots (2,1) → fresh = 2
 *   minute 4: (2,1) rots (2,2) → fresh = 0 → done, return minutes = 4
 *
 * VISUAL TRACE (2 = rotten, 1 = fresh, 0 = empty; each grid = state AFTER
 * that minute's rot has been applied):
 *
 *   minute 0 (start)      minute 1              minute 2
 *   2 1 1                 2 2 1                 2 2 2
 *   1 1 0                 2 1 0                 2 2 0
 *   0 1 1                 0 1 1                 0 2 1
 *   fresh = 6             fresh = 4             fresh = 2
 *
 *   minute 3              minute 4 (done)
 *   2 2 2                 2 2 2
 *   2 2 0                 2 2 0
 *   0 2 1                 0 2 2
 *   fresh = 1             fresh = 0  →  return minutes = 4
 *
 * How to read each step: every '2' from the PREVIOUS grid looks at its 4
 * neighbors in THIS grid; any '1' it touches flips to '2'. All of this
 * happens "simultaneously" within one minute — that's why the BFS processes
 * one full queue-layer (frontier) per minute instead of one cell at a time.
 * ============================================================================
 */
class RottingOranges {
    public int orangesRotting(int[][] grid) {
        int rows = grid.length, cols = grid[0].length;
        Queue<int[]> queue = new ArrayDeque<>(); // holds coordinates of currently-rotten cells (this minute's "frontier")
        int fresh = 0; // count of cells still '1' — lets us tell success (0) from stuck (>0) at the end

        // Seed BFS with ALL rotten oranges at once — this is what makes it "multi-source".
        for (int r = 0; r < rows; r++) {
            for (int c = 0; c < cols; c++) {
                if (grid[r][c] == 2) {
                    queue.offer(new int[]{r, c});
                } else if (grid[r][c] == 1) {
                    fresh++;
                }
            }
        }

        if (fresh == 0) return 0; // nothing to rot — already done
        
        // (down, up, right, left)
        int[][] dirs = {{1,0},{-1,0},{0,1},{0,-1}}; // 4-directional neighbors: down, up, right, left

        int minutes = 0;

        // Standard level-order BFS: process the queue one full "layer" at a time.
        // Each layer = every orange that was rotten at the START of this minute
        // spreading to its fresh neighbors. That's why minutes++ happens once per
        // layer, not once per cell.
        while (!queue.isEmpty() && fresh > 0) {
            int size = queue.size(); // freeze this minute's frontier size before we start adding next minute's cells
            minutes++;
            for (int i = 0; i < size; i++) {
                int[] cell = queue.poll();
                for (int[] d : dirs) {
                    // cell[0]/cell[1] = the CURRENT rotten cell's row/col.
                    // d[0]/d[1] = one direction's offset, e.g. {1,0} = "one row down, same col".
                    // Adding them gives the coordinate of the CANDIDATE neighbor cell —
                    // "new row" / "new col" — which we then validate before touching the grid.
                    int nr = cell[0] + d[0]; // candidate neighbor's row = current row + row-offset
                    int nc = cell[1] + d[1]; // candidate neighbor's col = current col + col-offset
                    if (nr >= 0 && nr < rows && nc >= 0 && nc < cols && grid[nr][nc] == 1) {
                        grid[nr][nc] = 2; // mark rotten in place — doubles as the "visited" marker
                        fresh--;
                        queue.offer(new int[]{nr, nc}); // becomes part of NEXT minute's frontier
                    }
                }
            }
        }

        // If fresh > 0 here, the BFS ran out of reachable cells before rotting
        // everything — some fresh oranges are isolated (unreachable) → -1.
        return fresh == 0 ? minutes : -1;
    }
}
