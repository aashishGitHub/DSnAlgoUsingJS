package islandsmatrix

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

// byteGrid builds a [][]byte from row strings — terser than nested literals.
func byteGrid(rows ...string) [][]byte {
	out := make([][]byte, len(rows))
	for i, r := range rows {
		out[i] = []byte(r)
	}
	return out
}

func TestNumIslands(t *testing.T) {
	cases := []struct {
		grid []string
		want int
	}{
		{[]string{"11110", "11010", "11000", "00000"}, 1},
		{[]string{"11000", "11000", "00100", "00011"}, 3},
		{[]string{"000", "000"}, 0},
		{[]string{"1"}, 1},
		// Diagonal touching does NOT connect — only 4-directional adjacency does.
		{[]string{"10", "01"}, 2},
	}
	for _, c := range cases {
		if got := NumIslands(byteGrid(c.grid...)); got != c.want {
			t.Errorf("NumIslands(%v) = %d, want %d", c.grid, got, c.want)
		}
	}
	if got := NumIslands(nil); got != 0 {
		t.Errorf("NumIslands(nil) = %d", got)
	}
}

func TestMaxAreaOfIsland(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{1, 1, 0}, {1, 0, 0}, {0, 0, 1}}, 3},
		{[][]int{{0, 0}, {0, 0}}, 0},
		{[][]int{{1, 1}, {1, 1}}, 4},
		// Every 1 here is one component: the right block joins the left column
		// along row 0 and row 2. Worth tracing by hand — it looks like 3 islands.
		{[][]int{{1, 0, 1, 1, 1}, {1, 0, 1, 0, 1}, {1, 1, 1, 0, 1}}, 11},
		// Genuinely separate blobs of 4 and 2.
		{[][]int{{1, 1, 0, 0}, {1, 1, 0, 0}, {0, 0, 1, 1}}, 4},
	}
	for _, c := range cases {
		if got := MaxAreaOfIsland(c.grid); got != c.want {
			t.Errorf("MaxAreaOfIsland = %d, want %d", got, c.want)
		}
	}
}

func TestPacificAtlantic(t *testing.T) {
	heights := [][]int{
		{1, 2, 2, 3, 5},
		{3, 2, 3, 4, 4},
		{2, 4, 5, 3, 1},
		{6, 7, 1, 4, 5},
		{5, 1, 1, 2, 4},
	}
	want := [][]int{{0, 4}, {1, 3}, {1, 4}, {2, 2}, {3, 0}, {3, 1}, {4, 0}}
	if got := PacificAtlantic(heights); !reflect.DeepEqual(got, want) {
		t.Errorf("PacificAtlantic = %v, want %v", got, want)
	}
	// A single cell touches both oceans by definition.
	if got := PacificAtlantic([][]int{{1}}); !reflect.DeepEqual(got, [][]int{{0, 0}}) {
		t.Errorf("PacificAtlantic single = %v", got)
	}
	if got := PacificAtlantic(nil); got != nil {
		t.Errorf("PacificAtlantic(nil) = %v", got)
	}
}

func TestSolveSurroundedRegions(t *testing.T) {
	board := byteGrid("XXXX", "XOOX", "XXOX", "XOXX")
	SolveSurroundedRegions(board)
	want := byteGrid("XXXX", "XXXX", "XXXX", "XOXX")
	for i := range board {
		if !slices.Equal(board[i], want[i]) {
			t.Errorf("row %d = %q, want %q", i, board[i], want[i])
		}
	}
	// Every 'O' touches the border here, so nothing may be flipped.
	open := byteGrid("OO", "OO")
	SolveSurroundedRegions(open)
	for i := range open {
		if !slices.Equal(open[i], []byte("OO")) {
			t.Errorf("border-connected region was wrongly flipped: %q", open[i])
		}
	}
}

func TestOrangesRotting(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}, 4},
		{[][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}, -1}, // walled-off orange
		{[][]int{{0, 2}}, 0},                           // nothing fresh: 0, not -1
		{[][]int{{1}}, -1},                             // fresh but no source
		{[][]int{{2}}, 0},
	}
	for _, c := range cases {
		if got := OrangesRotting(c.grid); got != c.want {
			t.Errorf("OrangesRotting = %d, want %d", got, c.want)
		}
	}
}

func TestWallsAndGates(t *testing.T) {
	rooms := [][]int{
		{Inf, -1, 0, Inf},
		{Inf, Inf, Inf, -1},
		{Inf, -1, Inf, -1},
		{0, -1, Inf, Inf},
	}
	WallsAndGates(rooms)
	want := [][]int{
		{3, -1, 0, 1},
		{2, 2, 1, -1},
		{1, -1, 2, -1},
		{0, -1, 3, 4},
	}
	if !reflect.DeepEqual(rooms, want) {
		t.Errorf("WallsAndGates = %v, want %v", rooms, want)
	}
	// A room with no reachable gate must stay Inf.
	isolated := [][]int{{Inf, -1}, {-1, 0}}
	WallsAndGates(isolated)
	if isolated[0][0] != Inf {
		t.Errorf("unreachable room = %d, want Inf", isolated[0][0])
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK tests — mirrored from the JavaScript side.
// ---------------------------------------------------------------------------

func TestIsValidPosition(t *testing.T) {
	cases := []struct {
		r, c, rows, cols int
		want             bool
	}{
		{0, 0, 3, 3, true}, {2, 2, 3, 3, true},
		{-1, 0, 3, 3, false}, {0, -1, 3, 3, false},
		{3, 0, 3, 3, false}, {0, 3, 3, 3, false},
	}
	for _, c := range cases {
		if got := IsValidPosition(c.r, c.c, c.rows, c.cols); got != c.want {
			t.Errorf("IsValidPosition(%d,%d,%d,%d) = %v, want %v",
				c.r, c.c, c.rows, c.cols, got, c.want)
		}
	}
}

// A deep copy must survive mutation of the original — this is the shallow-copy
// trap the doc comment describes.
func TestCopyMatrixIsDeep(t *testing.T) {
	original := [][]int{{1, 2}, {3, 4}}
	copied := CopyMatrix(original)

	original[0][0] = 99
	if copied[0][0] != 1 {
		t.Errorf("copy saw the mutation: got %d, want 1 — rows are shared", copied[0][0])
	}

	copied[1][1] = -7
	if original[1][1] != 4 {
		t.Errorf("original saw the copy's mutation: got %d, want 4", original[1][1])
	}

	if !reflect.DeepEqual(CopyMatrix(nil), [][]int{}) {
		t.Error("CopyMatrix(nil) should be an empty matrix")
	}
}

func TestNumIslandsBFS(t *testing.T) {
	cases := []struct {
		grid []string
		want int
	}{
		{[]string{"11110", "11010", "11000", "00000"}, 1},
		{[]string{"11000", "11000", "00100", "00011"}, 3},
		{[]string{"000", "000"}, 0},
		{[]string{"1"}, 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := NumIslandsBFS(byteGrid(c.grid...)); got != c.want {
			t.Errorf("NumIslandsBFS(%v) = %d, want %d", c.grid, got, c.want)
		}
	}
}

// The DFS and BFS versions must never disagree.
func TestNumIslandsBFSAgreesWithDFS(t *testing.T) {
	grids := [][]string{
		{"11110", "11010", "11000", "00000"},
		{"11000", "11000", "00100", "00011"},
		{"101", "010", "101"},
		{"1111", "1111"},
		{"0000"},
	}
	for _, rows := range grids {
		dfs := NumIslands(byteGrid(rows...))
		bfs := NumIslandsBFS(byteGrid(rows...))
		if dfs != bfs {
			t.Errorf("grid %v: DFS says %d, BFS says %d", rows, dfs, bfs)
		}
	}
}

func TestIslandSizes(t *testing.T) {
	got := IslandSizes(byteGrid("11000", "11000", "00100", "00011"))
	if want := []int{4, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("IslandSizes = %v, want %v", got, want)
	}

	if got := IslandSizes(byteGrid("000")); len(got) != 0 {
		t.Errorf("no islands = %v, want empty", got)
	}
	if got := IslandSizes(nil); len(got) != 0 {
		t.Errorf("nil grid = %v, want empty", got)
	}
}

// The sizes must sum to the number of land cells, and the count of sizes must
// equal the island count.
func TestIslandSizesConsistentWithNumIslands(t *testing.T) {
	rows := []string{"11010", "11000", "00100", "00011"}

	landCells := 0
	for _, r := range rows {
		for _, ch := range r {
			if ch == '1' {
				landCells++
			}
		}
	}

	sizes := IslandSizes(byteGrid(rows...))
	total := 0
	for _, s := range sizes {
		total += s
	}
	if total != landCells {
		t.Errorf("sizes sum to %d, want %d land cells", total, landCells)
	}
	if want := NumIslands(byteGrid(rows...)); len(sizes) != want {
		t.Errorf("got %d sizes, want %d islands", len(sizes), want)
	}
}

func TestFloodFill(t *testing.T) {
	image := [][]int{{1, 1, 1}, {1, 1, 0}, {1, 0, 1}}
	got := FloodFill(image, 1, 1, 2)
	want := [][]int{{2, 2, 2}, {2, 2, 0}, {2, 0, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FloodFill = %v, want %v", got, want)
	}
}

// Repainting with the SAME colour must return immediately rather than
// recursing forever.
func TestFloodFillSameColourTerminates(t *testing.T) {
	done := make(chan [][]int, 1)
	go func() {
		done <- FloodFill([][]int{{0, 0, 0}, {0, 0, 0}}, 0, 0, 0)
	}()

	select {
	case got := <-done:
		want := [][]int{{0, 0, 0}, {0, 0, 0}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("FloodFill same-colour = %v, want %v", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("FloodFill did not terminate when newColor == originalColor")
	}
}

func TestFloodFillEdgeCases(t *testing.T) {
	if got := FloodFill(nil, 0, 0, 1); got != nil {
		t.Errorf("nil image = %v, want nil", got)
	}
	// Out-of-range start must not panic.
	image := [][]int{{1}}
	if got := FloodFill(image, 5, 5, 2); !reflect.DeepEqual(got, [][]int{{1}}) {
		t.Errorf("out-of-range start changed the image: %v", got)
	}
}

func TestHasCycleInMatrix(t *testing.T) {
	cases := []struct {
		matrix [][]int
		want   bool
	}{
		{ // a 2x2 block of the same value is a 4-cycle
			[][]int{{1, 1}, {1, 1}}, true,
		},
		{ // no repeated-value loop
			[][]int{{1, 2}, {3, 4}}, false,
		},
		{ // a straight line of equal values is not a cycle
			[][]int{{1, 1, 1}}, false,
		},
		{
			[][]int{{1, 1, 1, 1}, {1, 2, 2, 1}, {1, 1, 1, 1}}, true,
		},
		{nil, false},
	}
	for _, c := range cases {
		if got := HasCycleInMatrix(c.matrix); got != c.want {
			t.Errorf("HasCycleInMatrix(%v) = %v, want %v", c.matrix, got, c.want)
		}
	}
}

// Without the parent check, stepping back to the previous cell would look like
// a cycle — so two adjacent equal cells must NOT report one.
func TestHasCycleInMatrixParentCheck(t *testing.T) {
	if HasCycleInMatrix([][]int{{7, 7}}) {
		t.Error("two adjacent equal cells are not a cycle — parent check missing")
	}
	if HasCycleInMatrix([][]int{{7}, {7}}) {
		t.Error("two vertically adjacent equal cells are not a cycle")
	}
}

// HasCycleInMatrix must not disturb the caller's grid.
func TestHasCycleInMatrixDoesNotMutate(t *testing.T) {
	matrix := [][]int{{1, 1}, {1, 1}}
	HasCycleInMatrix(matrix)
	if want := [][]int{{1, 1}, {1, 1}}; !reflect.DeepEqual(matrix, want) {
		t.Errorf("grid was modified: %v, want %v", matrix, want)
	}
}
