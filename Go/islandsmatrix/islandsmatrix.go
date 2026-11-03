// Package islandsmatrix covers DFS/BFS over a GRID — islands, regions, flood
// fill and multi-source spreading.
//
// PATTERN         DFS / BFS with a visited marker, on a 2D grid
// WHEN TO USE     islands, regions, flood fill, "can I reach", "how far",
// "how long until everything is infected".
// WASTE IT KILLS  Re-exploring cells already accounted for.
//
// DFS OR BFS? THE ONLY QUESTION THAT MATTERS:
//   - Just need to know WHETHER cells are connected, or to enumerate a region?
//     DFS. It is shorter and recursion carries the state for you.
//   - Need DISTANCE, "fewest steps", or "how many minutes"? BFS. It visits in
//     order of distance, so the first arrival is the shortest — DFS gives no
//     such guarantee on an unweighted grid.
//
// MULTI-SOURCE BFS is the underused one: seed the queue with EVERY starting
// point before the loop, and all sources expand in lockstep. That turns "how
// long until the whole grid is affected" from n separate searches into one.
// OrangesRotting and WallsAndGates below are both this.
//
// THE THREE WAYS TO TRACK "VISITED", worth choosing deliberately:
//  1. Mutate the grid (sink '1' to '0') — O(1) space, destroys the input.
//  2. A separate [][]bool — O(rows·cols) space, input preserved.
//  3. Mutate and restore on the way out — O(1) space, input preserved, but
//     only works when the traversal is a single DFS path.
//
// GO NOTE — recursion depth: a 1000x1000 grid can nest a million frames deep.
// Go's goroutine stacks grow dynamically (up to 1 GB), so this survives where
// a fixed-stack language would overflow. Still prefer BFS for very large grids.
//
// This package mirrors the JavaScript tree's IslandsMatrix/ folder; the
// non-grid graph problems live in the graphs package next door.
package islandsmatrix

// directions is the four-neighbour offset table. Reaching for a table instead
// of four copy-pasted recursive calls is what keeps these functions short —
// and it generalises to 8 directions by adding the diagonals.
var directions = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// ---------------------------------------------------------------------------
// Counting and measuring regions
// ---------------------------------------------------------------------------

// NumIslands counts connected groups of '1' cells (LC200). O(rows·cols).
//
// MUTATES grid: sinking each visited cell to '0' IS the visited set, which
// costs no extra space. If the caller needs the grid intact, say so and use a
// separate visited [][]bool — mention the trade-off rather than silently
// destroying the input.
//
// Every cell is visited at most twice (once by the outer scan, once by a sink),
// so despite the nested loop plus recursion this is linear in the cell count.
func NumIslands(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])

	var sink func(r, c int)
	sink = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != '1' {
			return // off the grid, water, or already sunk
		}
		grid[r][c] = '0' // mark BEFORE recursing, or neighbours bounce back
		for _, d := range directions {
			sink(r+d[0], c+d[1])
		}
	}

	count := 0
	for r := range rows {
		for c := range cols {
			if grid[r][c] == '1' {
				count++ // a cell that survived the scan starts a new island
				sink(r, c)
			}
		}
	}
	return count
}

// MaxAreaOfIsland returns the size of the largest island (LC695).
// Same sweep as NumIslands, but the DFS RETURNS a count instead of nothing.
func MaxAreaOfIsland(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])

	var area func(r, c int) int
	area = func(r, c int) int {
		if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != 1 {
			return 0
		}
		grid[r][c] = 0
		size := 1
		for _, d := range directions {
			size += area(r+d[0], c+d[1])
		}
		return size
	}

	best := 0
	for r := range rows {
		for c := range cols {
			if grid[r][c] == 1 {
				best = max(best, area(r, c))
			}
		}
	}
	return best
}

// ---------------------------------------------------------------------------
// Searching INWARD from the border — the reverse-thinking trick
// ---------------------------------------------------------------------------

// PacificAtlantic returns cells that can drain to BOTH oceans (LC417).
//
// THE REFRAME THAT COLLAPSES THE COST: asking "where can this cell flow?" for
// every cell repeats enormous amounts of work. Instead invert the question and
// climb UPHILL from each ocean's border, marking everything that could have
// drained there. Two sweeps, then intersect. O(rows·cols) instead of O((rc)²).
func PacificAtlantic(heights [][]int) [][]int {
	if len(heights) == 0 || len(heights[0]) == 0 {
		return nil
	}
	rows, cols := len(heights), len(heights[0])
	pacific := make([][]bool, rows)
	atlantic := make([][]bool, rows)
	for i := range rows {
		pacific[i] = make([]bool, cols)
		atlantic[i] = make([]bool, cols)
	}

	// climb walks to neighbours that are >= the current height (uphill), which
	// is exactly the reverse of water flowing downhill.
	var climb func(r, c int, seen [][]bool, prev int)
	climb = func(r, c int, seen [][]bool, prev int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || seen[r][c] || heights[r][c] < prev {
			return
		}
		seen[r][c] = true
		for _, d := range directions {
			climb(r+d[0], c+d[1], seen, heights[r][c])
		}
	}

	for c := range cols {
		climb(0, c, pacific, heights[0][c])            // top edge
		climb(rows-1, c, atlantic, heights[rows-1][c]) // bottom edge
	}
	for r := range rows {
		climb(r, 0, pacific, heights[r][0])            // left edge
		climb(r, cols-1, atlantic, heights[r][cols-1]) // right edge
	}

	out := [][]int{}
	for r := range rows {
		for c := range cols {
			if pacific[r][c] && atlantic[r][c] {
				out = append(out, []int{r, c})
			}
		}
	}
	return out
}

// SolveSurroundedRegions flips every 'O' region NOT touching the border to 'X'
// (LC130). Mutates the board.
//
// SAME INVERSION: identifying surrounded regions directly means proving a
// negative. Instead mark the regions reachable from the border as safe ('T'),
// then everything still 'O' is by definition enclosed. Two passes, no bookkeeping.
func SolveSurroundedRegions(board [][]byte) {
	if len(board) == 0 || len(board[0]) == 0 {
		return
	}
	rows, cols := len(board), len(board[0])

	var markSafe func(r, c int)
	markSafe = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != 'O' {
			return
		}
		board[r][c] = 'T' // temporary "reachable from the border" marker
		for _, d := range directions {
			markSafe(r+d[0], c+d[1])
		}
	}

	for r := range rows {
		markSafe(r, 0)
		markSafe(r, cols-1)
	}
	for c := range cols {
		markSafe(0, c)
		markSafe(rows-1, c)
	}
	for r := range rows {
		for c := range cols {
			switch board[r][c] {
			case 'O':
				board[r][c] = 'X' // never reached => enclosed
			case 'T':
				board[r][c] = 'O' // restore the safe ones
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Multi-source BFS: "how long until everything is covered"
// ---------------------------------------------------------------------------

// OrangesRotting returns the minutes until no fresh orange remains, or -1 if
// some orange can never rot (LC994). O(rows·cols).
//
// WHY MULTI-SOURCE: every already-rotten orange starts spreading at minute 0
// simultaneously. Seeding the queue with all of them makes one BFS compute the
// true parallel spread; looping a separate BFS per source would be both slower
// and wrong about the timing.
//
// The `fresh` counter is what distinguishes "finished" from "unreachable" — a
// walled-off orange leaves the count above zero.
func OrangesRotting(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	queue := [][2]int{}
	fresh := 0
	for r := range rows {
		for c := range cols {
			switch grid[r][c] {
			case 1:
				fresh++
			case 2:
				queue = append(queue, [2]int{r, c}) // every source, up front
			}
		}
	}
	if fresh == 0 {
		return 0 // nothing to rot: not -1
	}

	minutes := 0
	for len(queue) > 0 && fresh > 0 {
		size := len(queue) // freeze this minute's wavefront
		for range size {
			cell := queue[0]
			queue = queue[1:]
			for _, d := range directions {
				r, c := cell[0]+d[0], cell[1]+d[1]
				if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != 1 {
					continue
				}
				grid[r][c] = 2
				fresh--
				queue = append(queue, [2]int{r, c})
			}
		}
		minutes++ // one level of BFS == one minute
	}
	if fresh > 0 {
		return -1 // unreachable oranges remain
	}
	return minutes
}

// WallsAndGates fills each empty room with its distance to the nearest gate
// (LC286 / "Islands and Treasure"). Mutates rooms.
//
// Encoding: -1 is a wall, 0 is a gate, and Inf marks an unreached room.
// Multi-source BFS from every gate at once gives each room its nearest distance
// on first arrival — that is the property that makes BFS correct here.
const Inf = 1 << 30

func WallsAndGates(rooms [][]int) {
	if len(rooms) == 0 || len(rooms[0]) == 0 {
		return
	}
	rows, cols := len(rooms), len(rooms[0])
	queue := [][2]int{}
	for r := range rows {
		for c := range cols {
			if rooms[r][c] == 0 {
				queue = append(queue, [2]int{r, c})
			}
		}
	}
	dist := 0
	for len(queue) > 0 {
		size := len(queue)
		dist++
		for range size {
			cell := queue[0]
			queue = queue[1:]
			for _, d := range directions {
				r, c := cell[0]+d[0], cell[1]+d[1]
				// Only Inf rooms are unvisited; walls and closer rooms are skipped.
				if r < 0 || r >= rows || c < 0 || c >= cols || rooms[r][c] != Inf {
					continue
				}
				rooms[r][c] = dist
				queue = append(queue, [2]int{r, c})
			}
		}
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side
// (DSA_ProblemSolving_patterns/src/problems/IslandsMatrix/islandsMatrixPatterns.ts).
// The narrative lives in the JS file; only "GO NOTE" material is added here.
// ---------------------------------------------------------------------------

// IsValidPosition reports whether (row, col) is inside a rows x cols grid.
// JS: isValidPosition.
//
// Trivial, and worth having a name for: the four-part bounds check is the most
// frequently mistyped line in every grid problem. Writing it once removes an
// entire class of off-by-one from the functions above.
func IsValidPosition(row, col, rows, cols int) bool {
	return row >= 0 && row < rows && col >= 0 && col < cols
}

// CopyMatrix returns a DEEP copy of a grid. JS: copyMatrix.
//
// GO NOTE — ⚠️ THE SHALLOW-COPY TRAP, which is easy to hit and quiet when you
// do. Neither of these copies the data:
//
//	b := a                  // same backing arrays, both levels
//	b := make([][]int, len(a)); copy(b, a)   // copies only the ROW HEADERS
//
// A [][]int is a slice of slices, so duplicating the outer slice duplicates
// pointers, not rows — writing b[0][0] would still be visible through a. Every
// row needs its own allocation, which is what the loop below does. (JS's
// matrix.map(row => [...row]) is the same two-level idea.)
//
// This is exactly why the mutating functions in this package are documented as
// mutating: callers who need their input intact are expected to pass a copy.
func CopyMatrix(matrix [][]int) [][]int {
	out := make([][]int, len(matrix))
	for i, row := range matrix {
		out[i] = make([]int, len(row))
		copy(out[i], row) // per-row copy — see GO NOTE
	}
	return out
}

// NumIslandsBFS counts islands with an explicit queue instead of recursion
// (LC200). O(rows·cols) time, O(min(rows,cols)) queue in the worst case.
// JS: numIslandsBFS.
//
// SAME ANSWER AS NumIslands ABOVE, different traversal — and the reason to
// keep both is the trade-off, which is a fair interview question:
//
//	DFS: shorter, but recursion depth can reach rows·cols on one big island.
//	BFS: a few more lines, but the queue is bounded by the island's FRONTIER,
//	     which is much smaller than its area. For a 10⁶-cell grid that is the
//	     difference between a manageable queue and a million stack frames.
//
// ⭐ MARK ON ENQUEUE, as always: sink each cell to '0' the moment it is pushed,
// never when it is popped. Marking on pop lets a cell reachable from two
// neighbours enter the queue twice, which double-counts nothing here but does
// make the queue grow to O(area) instead of O(frontier).
//
// MUTATES grid, for the same reason NumIslands does.
func NumIslandsBFS(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	islands := 0

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] != '1' {
				continue
			}
			islands++

			queue := [][2]int{{r, c}}
			grid[r][c] = '0' // marked on ENQUEUE

			for len(queue) > 0 {
				cell := queue[0]
				queue = queue[1:]

				for _, d := range directions {
					nr, nc := cell[0]+d[0], cell[1]+d[1]
					if IsValidPosition(nr, nc, rows, cols) && grid[nr][nc] == '1' {
						grid[nr][nc] = '0' // mark as it enters the queue
						queue = append(queue, [2]int{nr, nc})
					}
				}
			}
		}
	}
	return islands
}

// IslandSizes returns the area of every island, in discovery order.
// O(rows·cols). JS: islandSizes.
//
// The same sink-as-you-go DFS as NumIslands, but the recursion RETURNS an area
// instead of nothing: 1 for the current cell plus whatever the four
// neighbours report. Turning a void traversal into one that accumulates a
// value is the difference between "count the islands" and "measure them", and
// it is the same move MaxAreaOfIsland above makes — this one just keeps every
// area rather than the maximum.
//
// MUTATES grid.
func IslandSizes(grid [][]byte) []int {
	sizes := []int{}
	if len(grid) == 0 || len(grid[0]) == 0 {
		return sizes
	}
	rows, cols := len(grid), len(grid[0])

	var area func(r, c int) int
	area = func(r, c int) int {
		if !IsValidPosition(r, c, rows, cols) || grid[r][c] == '0' {
			return 0
		}
		grid[r][c] = '0' // sink: this IS the visited set
		total := 1
		for _, d := range directions {
			total += area(r+d[0], c+d[1])
		}
		return total
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '1' {
				sizes = append(sizes, area(r, c))
			}
		}
	}
	return sizes
}

// FloodFill repaints the connected region containing (sr, sc) (LC733).
// O(rows·cols). JS: floodFill.
//
// The paint-bucket tool, and the most literal statement of this whole pattern:
// spread to neighbours that match the ORIGINAL colour, and stop at anything
// that does not.
//
// ⚠️ THE INFINITE LOOP EVERYONE WRITES ONCE: if newColor equals the original
// colour, then repainting a cell does not change it, so the "already painted"
// test never becomes false and the recursion revisits cells forever. The early
// return below is not an optimisation — it is what makes the function
// terminate. In a grid problem, always ask what makes a cell *stop* matching.
//
// MUTATES image and returns it, matching the JS twin and LeetCode's signature.
func FloodFill(image [][]int, sr, sc int, newColor int) [][]int {
	if len(image) == 0 || len(image[0]) == 0 {
		return image
	}
	if !IsValidPosition(sr, sc, len(image), len(image[0])) {
		return image
	}

	originalColor := image[sr][sc]
	if originalColor == newColor {
		return image // MANDATORY — see the warning above
	}

	rows, cols := len(image), len(image[0])

	var fill func(r, c int)
	fill = func(r, c int) {
		if !IsValidPosition(r, c, rows, cols) || image[r][c] != originalColor {
			return
		}
		image[r][c] = newColor
		for _, d := range directions {
			fill(r+d[0], c+d[1])
		}
	}

	fill(sr, sc)
	return image
}

// HasCycleInMatrix reports whether the grid contains a cycle of length >= 4
// made of one repeated value (LC1559). O(rows·cols).
// JS: hasCycle (in the IslandsMatrix folder).
//
// ⭐ THE PARENT CHECK IS THE ENTIRE PROBLEM. In an UNDIRECTED graph — and a
// grid is undirected — a DFS immediately wants to walk straight back to the
// cell it just came from, which looks like a cycle of length 2. Refusing to
// step back to the parent is what makes "I reached an already-visited cell"
// genuinely mean "I found a cycle".
//
// That is the same reason the linked-list and tree versions of cycle detection
// look different from this: they have a natural direction, so there is no
// parent to exclude.
//
// The traversal only ever steps between cells holding the SAME value, so each
// same-valued region is explored independently, and the outer loop covers
// regions the first DFS could not reach.
//
// Does NOT mutate the grid — it keeps a separate visited table, because the
// values themselves are the thing being compared and sinking them would
// destroy the comparison.
func HasCycleInMatrix(matrix [][]int) bool {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return false
	}
	rows, cols := len(matrix), len(matrix[0])

	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}

	// parentRow/parentCol is the cell we arrived from; -1,-1 means "no parent".
	var dfs func(r, c, parentRow, parentCol int) bool
	dfs = func(r, c, parentRow, parentCol int) bool {
		if visited[r][c] {
			return true // reached a visited cell without backtracking => cycle
		}
		visited[r][c] = true

		for _, d := range directions {
			nr, nc := r+d[0], c+d[1]

			if !IsValidPosition(nr, nc, rows, cols) {
				continue
			}
			if nr == parentRow && nc == parentCol {
				continue // never step straight back — see the note above
			}
			if matrix[nr][nc] != matrix[r][c] {
				continue // cycles must be made of a single repeated value
			}
			if dfs(nr, nc, r, c) {
				return true
			}
		}
		return false
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if !visited[r][c] && dfs(r, c, -1, -1) {
				return true
			}
		}
	}
	return false
}
