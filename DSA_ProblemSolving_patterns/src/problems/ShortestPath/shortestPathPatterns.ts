import { PriorityQueue } from "../Heap/heapPatterns";

/**
 * ============================================================================
 * SHORTEST PATH ON A WEIGHTED GRAPH
 * ============================================================================
 *
 * PATTERN:
 * - Dijkstra (a priority queue over the frontier) and Bellman-Ford (relax
 *   every edge, repeatedly).
 *
 * ============================================================================
 * ⭐ THE DECISION TABLE — this is the part to remember
 * ============================================================================
 *
 *   unweighted, or all weights equal   → plain BFS.       O(V + E)
 *   weighted, all weights >= 0         → Dijkstra.        O(E log V)
 *   any NEGATIVE weight                → Bellman-Ford.    O(V · E)
 *   "at most k edges" constraint       → Bellman-Ford, k+1 rounds
 *   distances between ALL pairs, small V → Floyd-Warshall. O(V³)
 *   path cost = the WORST single edge  → Dijkstra with max instead of +
 *
 * FUNCTIONS IN THIS FILE (each with a dry run):
 *   networkDelayTime          LC 743   Dijkstra
 *   findCheapestPrice         LC 787   Bellman-Ford with k+1 rounds
 *   shortestPathBinaryMatrix  LC 1091  BFS on a grid (8 directions)
 *   minimumEffortPath         LC 1631  Dijkstra where cost = max edge
 *   findTheCity               LC 1334  Floyd-Warshall (all pairs)
 *
 * The first row matters most in interviews: reaching for Dijkstra on an
 * unweighted graph is over-engineering, because BFS already visits in order of
 * distance and is simpler and faster. Say "the weights are all 1, so BFS is
 * enough" and you have answered a question the interviewer did not have to ask.
 *
 * ============================================================================
 * ⚠️ WHY DIJKSTRA BREAKS ON NEGATIVE EDGES
 * ============================================================================
 * Dijkstra FINALISES a node the moment it pops it, betting that no cheaper
 * route to it can exist — which is sound only because every remaining edge
 * would add a non-negative amount. A negative edge can invalidate that bet
 * after the fact, so a node finalised early may turn out to have a cheaper
 * route later, and Dijkstra never revisits it.
 *
 * Bellman-Ford makes no such bet. It just relaxes every edge over and over, so
 * a late improvement still propagates. That is why it is slower (O(V·E)) and
 * why it is the only correct choice with negative weights.
 *
 * ============================================================================
 * 🔗 RELATED FOLDERS
 * ============================================================================
 *   - unweighted traversal, bipartite, word ladder → `Graph/graphPatterns.ts`
 *   - grid BFS / multi-source spreading            → `IslandsMatrix/`
 *   - dependency ordering                          → `Graph/` (topological sort)
 *   - the priority queue used below                → `Heap/heapPatterns.ts`
 *
 * Go counterpart: the `shortestpath` package.
 * ============================================================================
 */

/**
 * ----------------------------------------------------------------------------
 * NETWORK DELAY TIME (LeetCode 743) — DIJKSTRA
 * ----------------------------------------------------------------------------
 * PROBLEM: `times[i] = [from, to, weight]` describes a DIRECTED weighted
 * graph over nodes 1..n. A signal is sent from node k. Return the time for
 * every node to receive it, or -1 if some node never does.
 *
 * MENTAL MODEL: "when does the LAST node hear the signal" is
 * `max(shortest path from k to every node)`. So this is single-source shortest
 * path, then one maximum — the second step is what makes it look like a
 * different problem than it is.
 *
 * ============================================================================
 * 🔑 THE TWO DETAILS THAT MAKE DIJKSTRA CORRECT
 * ============================================================================
 *
 * 1. ALWAYS EXPAND THE CHEAPEST FRONTIER NODE. That is the priority queue's
 *    only job. Because all weights are non-negative, the cheapest unfinalised
 *    node cannot be improved by any longer route, so popping it FINALISES it.
 *
 * 2. SKIP ALREADY-FINALISED NODES ON POP. A node can be pushed several times,
 *    once per incoming edge, at different costs. The first pop is the cheapest
 *    and therefore the real answer; every later pop of the same node is stale
 *    and must be discarded. This "lazy deletion" is why the code does not
 *    bother updating entries already in the queue — it is simpler than a
 *    decrease-key operation and has the same complexity.
 *
 * ⚠️ WITHOUT THE SKIP the algorithm still terminates but does extra work, and
 * if you also overwrite the recorded distance you will replace a correct
 * shorter path with a longer one. Check "have I finalised this?" on POP, not
 * on push.
 *
 * DRY-RUN times = [[2,1,1],[2,3,1],[3,4,1]], n = 4, k = 2
 *   pop (2, cost 0) → finalise 2. push (1,1), (3,1)
 *   pop (1, cost 1) → finalise 1. no outgoing edges
 *   pop (3, cost 1) → finalise 3. push (4,2)
 *   pop (4, cost 2) → finalise 4
 *   all 4 nodes finalised; the slowest is 2  ✓
 *
 * DRY-RUN WITH A STALE ENTRY times = [[1,2,4],[1,3,1],[3,2,1]], n = 3, k = 1
 *   heap is shown as (cost, node), cheapest first
 *   pop (0, 1) → finalise 1 = 0. push (4, 2), (1, 3)   heap [(1,3),(4,2)]
 *   pop (1, 3) → finalise 3 = 1. push (2, 2)           heap [(2,2),(4,2)]
 *   pop (2, 2) → finalise 2 = 2                        heap [(4,2)]
 *   pop (4, 2) → 2 is already finalised: STALE, skip
 *   finalised {1:0, 3:1, 2:2}, slowest = 2  ✓
 *   Node 2 was pushed twice. The direct 4-cost edge lost to 1→3→2 = 2, and
 *   the skip-on-pop check threw the old entry away.
 *
 * @example
 * networkDelayTime([[2,1,1],[2,3,1],[3,4,1]], 4, 2); //  2
 * networkDelayTime([[1,2,1]], 2, 1);                 //  1
 * networkDelayTime([[1,2,1]], 2, 2);                 // -1 (node 1 unreachable)
 *
 * Time:  O(E log V) — each edge can push once, each pop is O(log V).
 * Space: O(V + E).
 */
export function networkDelayTime(times: number[][], n: number, k: number): number {
    // Adjacency list: from → [[to, weight], ...]
    const adjacency = new Map<number, [number, number][]>();
    for (const [from, to, weight] of times) {
        if (!adjacency.has(from)) adjacency.set(from, []);
        adjacency.get(from)!.push([to, weight]);
    }

    // Min-heap over [cost, node] — always expand the cheapest frontier node.
    const frontier = new PriorityQueue<[number, number]>((a, b) => a[0] - b[0]);
    frontier.push([0, k]);

    const finalised = new Map<number, number>(); // node → its shortest time

    while (!frontier.isEmpty()) {
        const [cost, node] = frontier.pop()!;

        // DETAIL 2: the first pop of a node is its cheapest; later ones are
        // stale duplicates and must be discarded.
        if (finalised.has(node)) continue;
        finalised.set(node, cost);

        for (const [next, weight] of adjacency.get(node) ?? []) {
            if (!finalised.has(next)) {
                frontier.push([cost + weight, next]);
            }
        }
    }

    // Every node must have heard the signal.
    if (finalised.size !== n) return -1;

    let slowest = 0;
    for (const time of finalised.values()) {
        slowest = Math.max(slowest, time);
    }
    return slowest;
}

/**
 * ----------------------------------------------------------------------------
 * CHEAPEST FLIGHTS WITHIN K STOPS (LeetCode 787) — BELLMAN-FORD
 * ----------------------------------------------------------------------------
 * PROBLEM: `flights[i] = [from, to, price]`. Find the cheapest route from src
 * to dst using AT MOST k stops (so at most k + 1 flights), or -1.
 *
 * ============================================================================
 * ⭐ WHY NOT DIJKSTRA? THE CONSTRAINT IS THE REASON
 * ============================================================================
 * All prices are positive, so Dijkstra's correctness bet is fine — but
 * Dijkstra optimises COST ALONE. Here a route can be cheap and use too many
 * hops, or slightly dearer and legal. Dijkstra would finalise a node by its
 * cheapest route and never reconsider it, even though a pricier route with
 * fewer stops is the one that can actually be extended to dst legally.
 *
 * (You CAN make Dijkstra work by putting stops into the state — a visited set
 * keyed by (node, stopsUsed) — and that is a fine answer too. Bellman-Ford is
 * cleaner here because the hop limit maps directly onto its round count.)
 *
 * ⭐ BELLMAN-FORD'S ROUNDS ARE EXACTLY WHAT THE PROBLEM ASKS FOR: after r
 * rounds of relaxing every edge, `dist` holds the cheapest cost reachable
 * using AT MOST r edges. So run k + 1 rounds and read off the answer. The hop
 * limit is not an extra constraint bolted on — it IS the loop bound.
 *
 * ============================================================================
 * ⚠️ THE SNAPSHOT IS MANDATORY — the bug this problem is famous for
 * ============================================================================
 * Each round must read the PREVIOUS round's distances and write into a fresh
 * copy. If you relax in place, a value updated earlier in the same round can
 * be used again later in that round, letting one round travel two or more
 * edges — which silently ignores the stop limit and returns a too-cheap
 * answer. Cloning `dist` per round is what pins each round to exactly one
 * extra edge.
 *
 * (This is the same class of bug as the "snapshot yesterday" rule in the stock
 * state machines — see `maxProfitCooldown` in
 * [`DynamicProgramming/dpPatterns.ts`](../DynamicProgramming/dpPatterns.ts).)
 *
 * DRY-RUN n=4, flights=[[0,1,100],[1,2,100],[2,0,100],[1,3,600],[2,3,200]],
 *         src=0, dst=3, k=1  (so at most 2 flights)
 *   start : [0, ∞, ∞, ∞]
 *   round1: [0, 100, ∞, ∞]              — reachable in 1 flight
 *   round2: [0, 100, 200, 700]          — 0→1→3 costs 700
 *   answer = 700  ✓  (0→1→2→3 is only 400 but needs 3 flights — too many)
 *
 *   Round 2 edge by edge (reads dist = [0,100,∞,∞], writes next):
 *     0→1 100: next[1] = min(100, 0+100)   = 100
 *     1→2 100: next[2] = min(∞, 100+100)   = 200
 *     2→0 100: dist[2] is ∞, skip
 *     1→3 600: next[3] = min(∞, 100+600)   = 700
 *     2→3 200: dist[2] is ∞, skip   ← reads the OLD dist[2], not the new 200
 *   That last line is the snapshot doing its job. In-place, it would read
 *   200 and set dist[3] = 400, a 3-flight route sneaking into round 2.
 *
 * @example
 * findCheapestPrice(4, [[0,1,100],[1,2,100],[2,0,100],[1,3,600],[2,3,200]], 0, 3, 1); // 700
 * findCheapestPrice(3, [[0,1,100],[1,2,100],[0,2,500]], 0, 2, 1); // 200
 * findCheapestPrice(3, [[0,1,100],[1,2,100],[0,2,500]], 0, 2, 0); // 500 (direct only)
 *
 * Time:  O(k · E). Space: O(V).
 */
export function findCheapestPrice(
    n: number,
    flights: number[][],
    src: number,
    dst: number,
    k: number
): number {
    // Infinity is safe here (unlike in Go, where a MaxInt sentinel would
    // overflow when a price is added to it) — Infinity + price is Infinity.
    let dist = new Array<number>(n).fill(Infinity);
    dist[src] = 0;

    // k stops means at most k + 1 flights, so k + 1 rounds.
    for (let round = 0; round < k + 1; round++) {
        // SNAPSHOT: read `dist`, write `next`. See the warning above.
        const next = [...dist];

        for (const [from, to, price] of flights) {
            if (dist[from] === Infinity) continue; // not yet reachable
            next[to] = Math.min(next[to], dist[from] + price);
        }

        dist = next;
    }

    return dist[dst] === Infinity ? -1 : dist[dst];
}

/**
 * ----------------------------------------------------------------------------
 * SHORTEST PATH IN BINARY MATRIX (LeetCode 1091) — BFS
 * ----------------------------------------------------------------------------
 * PROBLEM: n×n grid of 0 (open) and 1 (blocked). Moving in any of the 8
 * directions, return the number of CELLS on the shortest clear path from the
 * top-left to the bottom-right, or -1.
 *
 * WHY BFS, NOT DIJKSTRA: every move costs 1. BFS visits cells in rings of
 * distance 1, 2, 3, ..., so the first time it reaches a cell is already the
 * shortest. That is row one of the decision table.
 *
 * ⚠️ BFS MARKS ON PUSH, DIJKSTRA SKIPS ON POP. In BFS the first time you
 * SEE a cell is its shortest distance, so mark it right away. That stops
 * it being queued twice. Dijkstra can't do this, because a later, cheaper
 * route may still appear.
 *
 * DRY RUN grid = [[0,0,0],
 *                 [1,1,0],
 *                 [1,1,0]]
 *   queue holds (row,col) with distance in cells
 *   pop (0,0) d1 → open neighbours (0,1)           → set d2, push
 *   pop (0,1) d2 → (0,2), (1,2)                    → set d3, push both
 *   pop (0,2) d3 → (1,2) already seen
 *   pop (1,2) d3 → (2,2)                           → set d4, push
 *   pop (2,2) d4 → it's the target, return 4  ✓
 *
 * @example
 * shortestPathBinaryMatrix([[0,1],[1,0]]);                 //  2 (diagonal)
 * shortestPathBinaryMatrix([[0,0,0],[1,1,0],[1,1,0]]);     //  4
 * shortestPathBinaryMatrix([[1,0,0],[1,1,0],[1,1,0]]);     // -1 (start blocked)
 * shortestPathBinaryMatrix([[0]]);                         //  1
 *
 * Time: O(n²) — each cell is queued at most once. Space: O(n²).
 */
export function shortestPathBinaryMatrix(grid: number[][]): number {
    const n = grid.length;
    if (n === 0 || grid[0][0] === 1 || grid[n - 1][n - 1] === 1) return -1;

    // 0 = not seen yet, otherwise the path length in cells.
    const dist = Array.from({ length: n }, () => new Array<number>(n).fill(0));
    dist[0][0] = 1;

    const queue: [number, number][] = [[0, 0]];
    let head = 0; // O(1) dequeue instead of shift()

    while (head < queue.length) {
        const [row, col] = queue[head++];
        if (row === n - 1 && col === n - 1) return dist[row][col];

        for (let dr = -1; dr <= 1; dr++) {
            for (let dc = -1; dc <= 1; dc++) {
                if (dr === 0 && dc === 0) continue;
                const r = row + dr;
                const c = col + dc;
                if (r < 0 || r >= n || c < 0 || c >= n) continue;
                if (grid[r][c] === 1 || dist[r][c] !== 0) continue;

                dist[r][c] = dist[row][col] + 1; // mark on PUSH
                queue.push([r, c]);
            }
        }
    }

    return -1;
}

/**
 * ----------------------------------------------------------------------------
 * PATH WITH MINIMUM EFFORT (LeetCode 1631) — DIJKSTRA WITH MAX
 * ----------------------------------------------------------------------------
 * PROBLEM: walk from the top-left to the bottom-right of a heights grid
 * (4 directions). A route's EFFORT is the largest absolute height difference
 * between two consecutive cells on it. Return the minimum effort.
 *
 * MENTAL MODEL: ordinary Dijkstra with one change. Normal cost of a path
 * is cost + weight. Here it is max(cost, weight). Dijkstra still works
 * because max, like +, never makes a path cheaper as it gets longer, so the
 * cheapest frontier cell can be finalised when popped.
 *
 * Stale entries here are detected with `cost > effort[r][c]` instead of a
 * finalised set. Both are the same lazy-deletion idea.
 *
 * DRY RUN heights = [[1,2,2],
 *                    [3,8,2],
 *                    [5,3,5]]
 *   heap shown as (effort, cell)
 *   pop (0,(0,0)) → (0,1): |2-1|=1 → 1.  (1,0): |3-1|=2 → 2
 *   pop (1,(0,1)) → (1,1): max(1,6)=6.   (0,2): max(1,0)=1
 *   pop (1,(0,2)) → (1,2): max(1,0)=1
 *   pop (1,(1,2)) → (2,2): max(1,3)=3.   (1,1): 6 is not < 6, skip
 *   pop (2,(1,0)) → (2,0): max(2,2)=2.   (1,1): max(2,5)=5 < 6, update
 *   pop (2,(2,0)) → (2,1): max(2,2)=2
 *   pop (2,(2,1)) → (2,2): max(2,2)=2 < 3, update.  (1,1): 5, skip
 *   pop (2,(2,2)) → target reached, return 2  ✓  (route 1→3→5→3→5)
 *
 * @example
 * minimumEffortPath([[1,2,2],[3,8,2],[5,3,5]]); // 2
 * minimumEffortPath([[1,2,3],[3,8,4],[5,3,5]]); // 1
 * minimumEffortPath([[7]]);                     // 0
 *
 * Time: O(R·C · log(R·C)). Space: O(R·C).
 */
export function minimumEffortPath(heights: number[][]): number {
    const rows = heights.length;
    if (rows === 0) return 0;
    const cols = heights[0].length;

    const effort = Array.from({ length: rows }, () =>
        new Array<number>(cols).fill(Infinity)
    );
    effort[0][0] = 0;

    // [effort, row, col], cheapest effort first.
    const frontier = new PriorityQueue<[number, number, number]>((a, b) => a[0] - b[0]);
    frontier.push([0, 0, 0]);

    const directions = [[1, 0], [-1, 0], [0, 1], [0, -1]];

    while (!frontier.isEmpty()) {
        const [cost, row, col] = frontier.pop()!;

        if (cost > effort[row][col]) continue; // stale entry
        if (row === rows - 1 && col === cols - 1) return cost;

        for (const [dr, dc] of directions) {
            const r = row + dr;
            const c = col + dc;
            if (r < 0 || r >= rows || c < 0 || c >= cols) continue;

            // The only change from plain Dijkstra: max instead of +.
            const next = Math.max(cost, Math.abs(heights[r][c] - heights[row][col]));
            if (next < effort[r][c]) {
                effort[r][c] = next;
                frontier.push([next, r, c]);
            }
        }
    }

    return effort[rows - 1][cols - 1];
}

/**
 * ----------------------------------------------------------------------------
 * FIND THE CITY WITH THE SMALLEST NUMBER OF NEIGHBORS AT A THRESHOLD
 * DISTANCE (LeetCode 1334) — FLOYD-WARSHALL
 * ----------------------------------------------------------------------------
 * PROBLEM: n cities, undirected weighted edges. For each city count the
 * other cities reachable with total distance <= distanceThreshold. Return
 * the city with the FEWEST such neighbours. On a tie, return the LARGEST
 * city number.
 *
 * WHY FLOYD-WARSHALL: we need the distance between EVERY pair, and n is
 * small (<= 100). Three nested loops is simpler than running Dijkstra n times.
 *
 * ⭐ THE ONE IDEA: for each city `via`, check whether going i → via → j
 * beats the best i → j found so far. After every city has been tried as
 * `via`, dist[i][j] is the true shortest distance.
 * ⚠️ `via` MUST be the OUTERMOST loop. Each round assumes all paths through
 * earlier `via` cities are already final.
 *
 * DRY RUN n = 4, edges = [[0,1,3],[1,2,1],[1,3,4],[2,3,1]], threshold = 4
 *   start         via 1                  via 2 (final)
 *   0: 0 3 ∞ ∞    0: 0 3 4 7             0: 0 3 4 5
 *   1: 3 0 1 4    1: 3 0 1 4             1: 3 0 1 2
 *   2: ∞ 1 0 1    2: 4 1 0 1             2: 4 1 0 1
 *   3: ∞ 4 1 0    3: 7 4 1 0             3: 5 2 1 0
 *   (via 0 and via 3 change nothing)
 *   via 1: 0→1→2 = 3+1 = 4, 0→1→3 = 3+4 = 7
 *   via 2: 0→2→3 = 4+1 = 5, 1→2→3 = 1+1 = 2 (beats 4)
 *   neighbours within 4:  city 0 → {1,2} = 2   city 1 → 3
 *                         city 2 → 3           city 3 → {1,2} = 2
 *   cities 0 and 3 tie at 2, so return the larger: 3  ✓
 *
 * @example
 * findTheCity(4, [[0,1,3],[1,2,1],[1,3,4],[2,3,1]], 4); // 3
 * findTheCity(5, [[0,1,2],[0,4,8],[1,2,3],[1,4,2],[2,3,1],[3,4,1]], 2); // 0
 *
 * Time: O(n³). Space: O(n²).
 */
export function findTheCity(n: number, edges: number[][], distanceThreshold: number): number {
    const dist = Array.from({ length: n }, (_, i) =>
        Array.from({ length: n }, (_, j) => (i === j ? 0 : Infinity))
    );
    for (const [u, v, w] of edges) {
        dist[u][v] = Math.min(dist[u][v], w);
        dist[v][u] = Math.min(dist[v][u], w);
    }

    for (let via = 0; via < n; via++) {
        for (let i = 0; i < n; i++) {
            for (let j = 0; j < n; j++) {
                if (dist[i][via] + dist[via][j] < dist[i][j]) {
                    dist[i][j] = dist[i][via] + dist[via][j];
                }
            }
        }
    }

    let bestCity = -1;
    let fewest = Infinity;
    for (let city = 0; city < n; city++) {
        let reachable = 0;
        for (let other = 0; other < n; other++) {
            if (other !== city && dist[city][other] <= distanceThreshold) reachable++;
        }
        // <= so that a later (larger) city wins a tie.
        if (reachable <= fewest) {
            fewest = reachable;
            bestCity = city;
        }
    }

    return bestCity;
}
