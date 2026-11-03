/**
 * Manual test driver for RottingOranges — no JUnit dependency needed, so it
 * runs immediately in VS Code without any build-tool setup.
 *
 * HOW TO RUN/DEBUG IN VS CODE:
 * 1. Open this file. VS Code's Java extension shows "Run | Debug" CodeLens
 *    links directly above `public static void main`.
 * 2. To debug: set a breakpoint (click left of a line number, e.g. inside
 *    orangesRotting's while-loop in RottingOranges.java) then click "Debug"
 *    above main() here, or press F5.
 * 3. Once stopped at a breakpoint:
 *      F10 = step OVER the current line (don't go into called methods)
 *      F11 = step INTO the current line (dive into a method call)
 *      F5  = continue to the next breakpoint
 *    Hover any variable, or check the "Variables" panel in the Debug
 *    sidebar, to watch nr, nc, fresh, minutes, queue, etc. change live.
 */
public class RottingOrangesTest {
    public static void main(String[] args) {
        RottingOranges solution = new RottingOranges();

        runCase(solution,
            new int[][]{{2,1,1},{1,1,0},{0,1,1}},
            4,
            "example from the file header comment");

        runCase(solution,
            new int[][]{{2,1,1},{0,1,1},{1,0,1}},
            -1,
            "bottom-left orange is unreachable -> should be -1");

        runCase(solution,
            new int[][]{{0,2}},
            0,
            "no fresh oranges at all -> should be 0 immediately");

        runCase(solution,
            new int[][]{{1}},
            -1,
            "single fresh orange, no rotten source -> can never rot");
    }

    private static void runCase(RottingOranges solution, int[][] grid, int expected, String description) {
        // orangesRotting mutates the grid in place, so print BEFORE calling it.
        System.out.println("Case: " + description);
        System.out.println("  input: " + gridToString(grid));

        int actual = solution.orangesRotting(grid);

        String result = (actual == expected) ? "PASS" : "FAIL";
        System.out.println("  expected=" + expected + " actual=" + actual + " -> " + result);
        System.out.println();
    }

    private static String gridToString(int[][] grid) {
        StringBuilder sb = new StringBuilder();
        for (int[] row : grid) {
            sb.append(java.util.Arrays.toString(row));
        }
        return sb.toString();
    }
}
