/**
 * ============================================================================
 * NUMBER OF ISLANDS (LeetCode 200)
 * ============================================================================
 *
 * PROBLEM STATEMENT:
 * Given a 2D grid of '1' (land) and '0' (water), return the number of
 * islands, where an island is formed by connecting adjacent lands
 * horizontally or vertically.
 *
 *   Input:  [["1","1","0"],["1","0","0"],["0","0","1"]]
 *   Output: 2
 *
 * PATTERN:
 * - **Grid DFS/BFS flood-fill**: scan every cell; whenever you find unvisited
 *   land, that's a NEW island — flood-fill (DFS here) outward from it,
 *   marking every connected land cell as visited so it's never counted again.
 *   Counting islands = counting how many times the outer scan triggers a
 *   fresh flood-fill.
 *
 * WHEN TO USE:
 * - "Count connected components in a grid" → flood-fill pattern. Works with
 *   DFS (recursion/stack) or BFS (queue) interchangeably — DFS is usually
 *   less code, BFS avoids stack-overflow risk on huge grids.
 *
 * REAL-WORLD ANALOGIES:
 * - Image processing: counting distinct blobs/regions in a binary image
 *   (connected-component labeling).
 * - Geography: counting landmasses from a satellite land/water bitmap.
 *
 * COMPLEXITY:
 *   Time:  O(rows * cols) — every cell visited at most once across all DFS calls.
 *   Space: O(rows * cols) — worst-case recursion depth if the whole grid is one island.
 *
 * DRY-RUN on [["1","1","0"],["1","0","0"],["0","0","1"]]:
 *   (0,0)='1' unvisited → count=1, dfs floods (0,0)->(0,1)->(1,0), all turned '0'
 *   (0,1) already '0' now → skip
 *   (2,2)='1' unvisited → count=2, dfs floods just (2,2) (isolated)
 *   → result = 2
 * ============================================================================
 */
class NumberOfIslands {
    public int numIslands(char[][] grid) {
        int rows = grid.length, cols = grid[0].length;
        int count = 0;

        // Outer scan: every time we land on an unvisited '1', it must be the
        // "first cell seen" of a brand-new island — nothing before it could
        // have already claimed it (flood-fill would've turned it to '0').
        for (int r = 0; r < rows; r++) {
            for (int c = 0; c < cols; c++) {
                if (grid[r][c] == '1') {
                    count++;
                    dfs(grid, r, c); // sink the entire island so it's never recounted
                }
            }
        }
        return count;
    }

    // Flood-fill: mark this cell visited, then recurse into all 4 neighbors.
    // Mutating the grid ('1' -> '0') doubles as the visited-set — avoids a
    // separate boolean[][] at the cost of destroying the input.
    private void dfs(char[][] grid, int r, int c) {
        int rows = grid.length, cols = grid[0].length;
        if (r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != '1') {
            return; // out of bounds OR water OR already-visited land → stop this branch
        }
        grid[r][c] = '0'; // sink this cell before recursing, so we don't revisit it
        dfs(grid, r + 1, c); // down
        dfs(grid, r - 1, c); // up
        dfs(grid, r, c + 1); // right
        dfs(grid, r, c - 1); // left
    }
}
