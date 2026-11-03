# Teaching Islands / Matrix Traversal

Companion to [`islandsMatrixPatterns.ts`](./islandsMatrixPatterns.ts). The source file explains
what each function *does*. This file is for standing in front of someone — a teammate, a
candidate, a study group — and making it *stick*.

Method: show the symptom → name the stakes → what/why/how → draw the boxes one at a time,
need before tool → build the smallest working thing → break it on purpose → recap the data
flow in one sentence.

Run **Part I** once. It earns the whole pattern. Then pick problems from **Part II** — each card
is self-contained and takes about five minutes at a whiteboard.

---

# Part I — The pattern itself

## 1. The symptom

No dashboard here, so we use the misconception rung of the ladder. Ask the room to count the
islands in this grid, out loud, and then ask them to describe *how* they counted.

```
1 1 0 0 1
1 0 0 1 1
0 0 1 1 0
1 0 0 0 0
```

Everyone answers 4, and almost everyone describes the same procedure: "I looked at each blob and
counted it." Now write the naive version of that procedure on the board:

```ts
// Looks fine. Is quietly, catastrophically wrong.
let count = 0;
for (let r = 0; r < rows; r++)
  for (let c = 0; c < cols; c++)
    if (grid[r][c] === '1' && isNewBlob(r, c)) count++;
```

`isNewBlob` is where it dies. Written the obvious way — walk outward from `(r,c)` and see whether
you bump into a cell you already counted — it re-walks the same island once per cell of that
island. A 1000×1000 grid that is one solid island does about 10¹² cell visits. It is not a big
constant factor; it is the wrong complexity class.

The fix is one line, and it is the entire pattern: **when you visit a cell, destroy it.**

```ts
grid[row][col] = '0';   // this line is the algorithm
```

That single assignment is what turns O((m·n)²) into O(m·n). Every function in this file is that
line plus a different question.

## 2. Why you should care, and who owns this

This is the highest-frequency grid pattern in interviews — Number of Islands alone is arguably the
most-asked medium ever written — but that is the smaller reason. The real one: this is *connected
components and shortest path on an implicit graph*, and you meet it whenever the graph is too big
or too boring to materialize. Blast-radius analysis on a service dependency map. Flood fill in any
image editor. Region growing in medical imaging. Infection and rumour spread simulations. Pathing
in a tile-based game. In all of them the person who owns the code is whoever owns the correctness
of "what is reachable from here, and how far."

## 3. What / Why / How

1. **What is this thing?** A grid *is* a graph. Each cell is a node; its 4 (or 8) neighbours are
   its edges. The adjacency list is never built — it is computed on the fly from `(r±1, c)` and
   `(r, c±1)`. Every problem here is DFS or BFS over that implicit graph.
2. **Why does it matter — what breaks without it?** Without an explicit visited-marking step you
   re-explore overlapping paths and blow up to O((m·n)²) or worse. Marking guarantees each cell is
   processed exactly once, which is what buys you O(m·n).
3. **How do I build one?** Four moving parts, every single time. Sections 5 and 7 below.

## 4. Umbrella words, decomposed

Three vague words do a lot of hand-waving in this area. Refuse all three.

**"Traverse the grid."** Traverse meaning what, exactly? Four observables:
(a) the order cells are visited — depth-first down one arm, or breadth-first in rings;
(b) what marks a cell visited — overwriting it in place, or a separate `visited` matrix;
(c) what the base case rejects — out of bounds, wrong value, already seen;
(d) what gets accumulated — a count, an area, a distance, a boolean.
Change any one of those four and you have a different problem in this file. That is literally how
the file is organized.

**"Connected."** Connected under which relation? 4-directional or 8-directional (every function
here uses 4 — the `directions` array is the knob). Same-value adjacency (`numIslands`) or
monotonic-height adjacency (`pacificAtlantic`)? Symmetric, or directional? "Connected" is not a
property of the grid, it is a predicate you chose, and it lives in the `continue`/`return` guard.

**"Shortest path."** In this pattern it always means *unweighted* shortest path — every edge costs
1 — which is exactly the case BFS solves for free. The moment edges have different costs, BFS is
wrong and you need Dijkstra. Say that out loud; it is the boundary of the pattern.

## 5. The boxes — need before tool

Build this incrementally. Do not show the finished four-box picture first.

**Need 1: I have to look at every cell, because an island can start anywhere.**
→ The outer double loop. It is a *scanner*, not the traversal.

```
┌─────────────────────────┐
│ outer scan  for r,for c │   finds NEW components
└─────────────────────────┘
```

**Need 2: when the scanner finds land, I have to consume the *whole* island, not just that cell.**
→ A traversal. DFS (recursion) or BFS (queue).

```
┌─────────────────────────┐
│ outer scan  for r,for c │
└───────────┬─────────────┘
            │ on an unvisited cell
            ▼
┌─────────────────────────┐
│  dfs(r,c) / bfs(r,c)    │   consumes ONE whole component
└─────────────────────────┘
```

**Need 3: the traversal must not walk off the grid, and must not revisit.**
→ The guard, and the mark. These are two separate ideas that live on adjacent lines:

```ts
if (row < 0 || row >= rows || col < 0 || col >= cols || grid[row][col] === '0') return;  // guard
grid[row][col] = '0';                                                                    // mark
```

**Need 4: the traversal has to know where "next door" is.**
→ The direction vector. Note the exact name — `directions` — it is identical in all eleven
functions in the file:

```ts
const directions = [[-1, 0], [1, 0], [0, -1], [0, 1]];  // up, down, left, right
```

Final picture, and the one to leave on the board:

```
┌──────────────────┐    finds a new    ┌──────────────────┐
│   outer scan     │──── component ───►│   dfs / bfs      │
│  for r, for c    │                   │  (consume it)    │
└──────────────────┘                   └────────┬─────────┘
        ▲                                       │ for each of
        │ resumes, skipping                     ▼
        │ everything just                ┌──────────────┐
        └──── consumed ──────────────────│ directions[] │
                                         │ + guard+mark │
                                         └──────────────┘
```

**What is incidental:** TypeScript, `string[][]` vs `number[][]`, recursion vs an explicit stack.
None of that transfers-or-doesn't. **What transfers:** scan / traverse / guard / mark, and the fact
that the grid doubles as the visited set.

## 6. What to ignore — rank the attention

- **Copy it, never think about it.** The `directions` array. The `if (!grid || grid.length === 0)`
  null guard at the top of every function. `printMatrix`, `copyMatrix`, `isValidPosition` — three
  utilities at the bottom of the file that exist so the interesting functions stay readable.
- **Understand once, then trust.** The bounds check `row < 0 || row >= rows || ...`. The outer
  double loop. Write them by hand twice, then stop thinking about them forever.
- **Think hard here.** Exactly three things:
  1. **Where the mark happens** — on push or on pop? (This is the BFS bug in §8.)
  2. **DFS or BFS, and why** — not which is "faster", they are both O(m·n). See below.
  3. **Which direction you traverse in** — from the cells, or from the border? (`solve`,
     `pacificAtlantic`, `wallsAndGates` all win by inverting this.)

**The DFS/BFS rule, in one line each.** DFS when the question is *"consume a whole component"* —
count it, measure it, recolour it; you do not care about order. BFS when the question is
*"distance, time, or spreading in waves"* — the level number **is** the answer.

## 7. The build — smallest working thing

Type this from scratch, in this order, narrating each line. Four minutes.

```ts
function numIslands(grid: string[][]): number {
  const rows = grid.length, cols = grid[0].length;
  const directions = [[-1,0],[1,0],[0,-1],[0,1]];
  let islandCount = 0;

  function dfs(row: number, col: number): void {
    if (row < 0 || row >= rows || col < 0 || col >= cols) return;  // off the grid
    if (grid[row][col] === '0') return;                            // water, or already sunk
    grid[row][col] = '0';                                          // SINK IT
    for (const [dr, dc] of directions) dfs(row + dr, col + dc);
  }

  for (let i = 0; i < rows; i++)
    for (let j = 0; j < cols; j++)
      if (grid[i][j] === '1') { islandCount++; dfs(i, j); }

  return islandCount;
}
```

Note how the two `return` guards are written as separate lines here while the shipped
`numIslands` folds them into one condition. Same thing; split while teaching, because they are
two different ideas — *"is this a cell"* and *"is this cell interesting"*.

Then run it, honestly:

```bash
npx vitest run src/problems/IslandsMatrix
```

Say out loud what is slow and what is messy: a cold `vitest` start is a few seconds; the
recursion in `numIslands` will blow the JS stack somewhere in the low tens of thousands of
frames, so a 200×200 solid-land grid is genuinely at risk in Node — which is the real reason
`numIslandsBFS` exists in the file, not "BFS is faster." It isn't.

## 8. The sabotage — three faults, run all three

**Sabotage A — delete the mark.** Comment out `grid[row][col] = '0';` in your `numIslands` and run
it on a 2×2 all-land grid.

```
1 1
1 1
```

It does not return the wrong answer. It never returns: `(0,0) → (0,1) → (0,0) → ...` until
`RangeError: Maximum call stack size exceeded`. That is the proof that the mark is not an
optimization, it is the termination condition. This is the single most valuable thirty seconds
in the whole session — make them actually run it.

**Sabotage B — mark on pop instead of on push.** In `numIslandsBFS`, move the marking from where
the neighbour is pushed to after it is shifted off the queue:

```ts
// Sabotaged: mark when dequeued instead of when enqueued
const [row, col] = queue.shift()!;
grid[row][col] = '0';                       // ← moved here
for (const [dr, dc] of directions) {
  const nr = row + dr, nc = col + dc;
  if (inBounds(nr, nc) && grid[nr][nc] === '1') queue.push([nr, nc]);  // no mark
}
```

The answer stays correct. Instrument `queue.push` with a counter and run it on a 50×50 solid-land
grid: pushes jump from 2,500 to 4,901 — measured, not estimated — because a cell gets enqueued once per
land neighbour that is dequeued before it is. Correct answer, roughly double the queue traffic.
**Mark on push. Always.** This is the most common real BFS bug and it does not fail loudly.

**Sabotage C — the off-by-one that hides in plain sight.** In `minTimeToInfectAll`, look hard at:

```ts
if (queue.length > 0) {
    minutes++;
}
```

Ask the room *why the guard is there* before telling them. Answer: the final level infects nobody,
so the queue drains and the last round must not be counted. Now delete the guard and run
`[[2,1,1],[1,1,0],[0,1,1]]` — the answer goes from `4` to `5`. Then restore it and try
`[[0,2]]` — no cells need infecting, `nonInfectedCount === 0`, and the early return on line 3 of
the BFS is what saves you. Two different guards, two different off-by-ones, one function. This is
why "just write BFS" is not advice.

## 9. One-sentence recap

**Scan every cell → when you hit an unvisited one, traverse its whole component, marking each cell
the moment you touch it → the scanner then skips everything you just consumed.**

Say it in exactly those words at every transition in Part II. The words not changing is the point.

## 10. What transfers

Incidental: TypeScript, 4-directional vs 8, `string[][]` vs `number[][]`, recursion vs an explicit
stack, whether you mutate the input or carry a `visited` matrix.

Transfers to every problem of this shape, grid or not:

- A graph you never build is still a graph. If you can name the neighbours of a thing, you can
  BFS it — file trees, dependency DAGs, chess boards, state machines, word-ladder strings.
- **Marking is the termination condition**, not an optimization.
- **BFS level number is a distance.** If a question asks "minimum steps / minutes / rounds" on
  unweighted edges, the answer is a level counter and nothing more.
- **Seed the queue with all sources when you want "nearest source" for everybody at once.** One
  traversal, not N.
- **Inverting the direction of the question is a legitimate algorithmic move.** "Which cells can
  escape?" is expensive; "which cells are reachable from outside?" is linear, and they are the
  same question.

---

# Part II — Eleven problems, eleven cards

Each card: the symptom (something that looks fine and isn't), the one idea, what to ignore, the
sabotage, and the same recap sentence.

---

## Card 1 — `numIslands` · LeetCode 200 · DFS

**Symptom.** "Count the blobs" is a procedure a five-year-old can execute and almost no one can
state precisely. The gap between the two is the whole lesson. See Part I §1.

**The one idea.** The outer loop counts *components*; the DFS consumes one. `islandCount++` happens
exactly once per island because by the time the scanner reaches the island's second cell, that
cell is already `'0'`.

**Ignore.** The `directions` array, the bounds check.
**Think hard.** Why `islandCount++` is outside `dfs` and not inside it. If it were inside, you
would be counting cells, not islands — which, incidentally, is Card 2.

**Sabotage.** Sabotage A from Part I §8 — delete the mark, watch it hang. Then a second one: pass
the same grid to `numIslands` twice in a row.

```ts
const g = [['1','1','0'],['0','1','0'],['1','0','1']];
numIslands(g);  // 3
numIslands(g);  // 0  ← the grid is now all water
```

It **mutates its input**. The JSDoc says so; nobody reads JSDoc. The fix is `numIslands(copyMatrix(g))`,
and the habit worth teaching is: any function in this family that does not take a `visited` matrix
is destroying your data. Grep the file — `numIslands`, `islandSizes`, `floodFill`, `maxAreaOfIsland`,
`solve`, `numIslandsBFS`, `minTimeToInfectAll`, `wallsAndGates` all mutate. Only `hasCycle`,
`pacificAtlantic` and `minTimeToInfectAllDetailed` do not.

**Recap.** Scan every cell → traverse the component → mark on touch → the scanner skips what you consumed.

---

## Card 2 — `islandSizes` · DFS returning a value

**Symptom.** Show Card 1's `dfs` — it returns `void`. Ask: "the information about how big the
island was passed through this function and we threw it away. Where did it go?"

**The one idea.** Change the return type from `void` to `number` and the *identical* traversal now
measures instead of counts:

```ts
grid[row][col] = '0';
let area = 1;                                             // this cell
for (const [dr, dc] of directions)
  area += dfsArea(row + dr, col + dc);                    // + everything below it
return area;
```

`1 + sum of children` is the shape of every "aggregate over a component" problem. The base cases
return `0`, which is what makes the arithmetic work without a special case.

**Ignore.** Everything except the three lines above — the scan, guards and marking are byte-identical
to Card 1.
**Think hard.** Why the base case returns `0` and not, say, `-1` or nothing.

**Sabotage.** Move `let area = 1` above the mark, i.e. count the cell *before* sinking it — no
change, it still works. Now instead delete the mark and keep everything else: infinite recursion
again, same as Card 1. The point: the mark is load-bearing for *termination* regardless of what the
function computes.

**Recap.** Same sentence. The traversal did not change; only what it returns did.

---

## Card 3 — `floodFill` · LeetCode 733 · DFS from one seed

**Symptom.** Open any image editor, use the paint-bucket on a region, and then ask what happens if
you bucket-fill a region with the colour it already is. Then show this line:

```ts
if (originalColor === newColor) return image;
```

Ask why it is there. Someone will say "optimization." It isn't. Delete it and the guard
`image[row][col] !== originalColor` can never fire — every cell you paint still matches
`originalColor` — so the recursion never terminates. **The early return is a correctness guard
disguised as a fast path.**

**The one idea.** No outer scan. There is exactly one component of interest and you are handed a
seed `(sr, sc)`. Also: the "visited" marker here is *the answer itself* — writing `newColor` both
records the output and marks the cell — which is the same trick `wallsAndGates` uses in Card 11.

**Ignore.** The bounds check.
**Think hard.** Why the comparison is `!== originalColor` and not `=== someBackgroundValue`. The
predicate is *relative to where you started*, which is what makes this "flood fill" and not
"count islands".

**Sabotage.** Call `floodFill(image, sr, sc, image[sr][sc])` with the early return deleted →
stack overflow. Then restore it and note you have just demonstrated that DFS termination has two
independent requirements: mark on visit, *and* make sure the mark actually changes the predicate.

**Recap.** One seed → traverse the component → the new colour is both the answer and the mark.

---

## Card 4 — `hasCycle` · DFS with a parent, on an undirected graph

**Symptom.** Write the obvious cycle test on the board:

```ts
if (visited[row][col]) return true;   // "I've been here before, so it's a cycle"
```

It is wrong, and it is wrong in a way that feels right. Walk two cells, `A → B`, both the same
value. From `B`, one of the four directions points straight back at `A`, which is visited. The
naive test reports a cycle in a two-cell grid that obviously has none. **Every undirected edge
looks like a cycle of length 2 if you let it.**

**The one idea.** The DFS carries `(parentRow, parentCol)` and refuses to walk back:

```ts
if ((newRow === parentRow && newCol === parentCol) ||
    matrix[newRow]?.[newCol] !== matrix[row][col]) continue;
```

The root is seeded with `dfs(i, j, -1, -1)` — a sentinel parent that can never match a real cell.
Note also `matrix[newRow]?.[newCol]` — the optional chain is doing the bounds check here, since
an out-of-range row yields `undefined` and `undefined !== value` short-circuits the walk.

**Ignore.** The `?.` trick once you have seen it — it is a shortcut, not an idea.
**Think hard.** Why this problem needs a **separate `visited` matrix** while `numIslands` does not.
Because the values must stay readable: the edge predicate is
`matrix[neighbour] === matrix[current]`, so sinking a cell would destroy the very comparison the
algorithm depends on. **Sink in place only when you never need to read the value again.** That is
the rule that decides `visited`-matrix-vs-mutation for every problem in this file.

**Think hard, part two.** This implementation is the classic parent-tracking cycle test, and it is
worth knowing that the strict LeetCode 1559 ("Detect Cycles in 2D Grid") additionally requires the
cycle to have length ≥ 4. This version returns `true` for any revisit that is not the parent. For
same-value 4-connected cells that is in fact equivalent — you cannot form a shorter non-trivial
same-value loop on a 4-connected grid — but I would verify that against the LeetCode test suite
before claiming it, rather than taking my word for it.

**Sabotage.** Delete the parent check, run on `[[1,1]]` → `true`, which is nonsense. Then restore
it and run on the classic 3×3 ring of `1`s with a different centre → `true`, correctly.

**Recap.** Scan → traverse with a parent → mark in a *separate* visited grid, because the values
are still needed.

---

## Card 5 — `maxAreaOfIsland` · LeetCode 695 · DFS aggregating a max

**Symptom.** Nearly nothing new — and say that out loud, because noticing it is the skill. Put
Card 2's `dfsArea` and this card's `dfs` side by side. They are the same function; only the caller
differs: `sizes.push(...)` became `maxArea = Math.max(maxArea, ...)`.

**The one idea.** Component-aggregate problems decompose into *traverse* + *combine*. Swap the
combine step and you have a new LeetCode problem. Count → `+1`. Sizes → `push`. Max → `Math.max`.
Sum → `+=`. That is four "different" problems and one algorithm.

**Ignore.** The whole traversal; you already know it.
**Think hard.** That `number[][]` with `1`/`0` here versus `string[][]` with `'1'`/`'0'` in
`numIslands` is *pure LeetCode accident* — the problems ship with different signatures and this
file faithfully mirrors them. It is not a design decision and it teaches nothing.

**Sabotage.** Initialize `maxArea = -1` instead of `0` and run on an all-water grid: you get `-1`
for a grid with no islands, where `0` is the right answer. A seed value is a silent assumption
about the empty case.

**Recap.** Scan → traverse the component → mark on touch → combine the result differently.

---

## Card 6 — `solve` (Surrounded Regions) · LeetCode 130 · **inversion**

**Symptom.** State the problem as written: "capture every `'O'` region that does not touch the
border." Then state the obvious algorithm: for each region, walk it and check whether any of its
cells is on the border. Ask for its complexity. Someone says O(m·n) — it is, but watch what happens
when you try to write it: you need to finish walking the region before you know whether to flip it,
so you need to remember every cell you walked, then go back and flip them. Two passes, a per-region
buffer, and a fiddly "did I see the border" flag threaded through the recursion.

**The one idea, and it is the best one in this file.** Ask the opposite question. Instead of
*"is this region surrounded?"*, ask *"which regions are reachable from the border?"* — that has a
natural seed set (the border cells), needs no memory, and is one pass:

```ts
// 1. from every border 'O', DFS and paint the reachable region 'T' (temporary = SAFE)
// 2. sweep: every remaining 'O' was unreachable → 'X'.  Every 'T' → back to 'O'.
```

The three-state encoding is what makes the sweep trivial: `'O'` means *not yet proven safe*,
`'T'` means *proven safe*, `'X'` means *wall*. The temporary third state is the trick worth
stealing — it lets one pass record a fact the next pass consumes.

**Ignore.** The DFS. It is Card 1's, with `'O'`→`'T'` instead of `'1'`→`'0'`.
**Think hard.** The border-seeding loop and why the final sweep has to do *both* rewrites in the
same pass. Also: if you sweep `'T'→'O'` first and `'O'→'X'` second, you destroy your own answer.
Order matters and it is not obvious.

**Sabotage.** Swap the two branches in the final sweep — flip `'T'` back to `'O'` first, then flip
`'O'` to `'X'` — and every safe region gets captured too. The board comes back all `'X'`. Cause
and effect are two adjacent lines apart, which is exactly what makes it a good sabotage.

**Recap.** Seed from the border → traverse what is reachable → mark it safe → everything unmarked
was surrounded.

---

## Card 7 — `numIslandsBFS` · the same problem, iteratively

**Symptom.** Take the working `numIslands` from Part I §7, build a 1×200000 grid of land, and run
it:

```ts
const huge = [Array(200000).fill('1')];
numIslands(huge);   // RangeError: Maximum call stack size exceeded
```

It is not a big-O problem — it is still O(m·n). Node's call stack is roughly ten thousand frames
and DFS recursion depth is bounded by island size, not grid dimension. **This is the only honest
reason to reach for BFS on a counting problem.** Not speed. Both are O(m·n) and BFS is usually
slightly slower here because of the queue. It is stack depth, full stop.

**The one idea.** The queue replaces the call stack; the algorithm is otherwise unchanged. And the
one detail that matters:

```ts
grid[startRow][startCol] = '0';   // mark the seed when you enqueue it
...
grid[newRow][newCol] = '0';       // mark each neighbour when you ENQUEUE it
queue.push([newRow, newCol]);
```

**Ignore.** The direction array, the bounds check, the outer scan.
**Think hard.** Mark-on-push vs mark-on-pop, and one performance wart worth naming:
`queue.shift()` is O(n) on a JS array, so this BFS is technically O((m·n)²) in the worst case even
though it is described as O(m·n). For interview grids it never matters; for a real 4000×4000 grid
it does. The fix is a head index (`let head = 0; const [r,c] = queue[head++];`) or a real deque.
Note that `wallsAndGates` in Card 11 sidesteps this entirely by swapping whole level arrays and
never shifting.

**Sabotage.** Sabotage B from Part I §8 — move the mark to the dequeue site, count pushes, watch them
roughly double (2,500 → 4,901 on a 50×50 solid grid) while the answer stays right. Silent bugs are the ones worth rehearsing.

**Recap.** Scan → traverse with a *queue* instead of the stack → mark **on push** → skip what you consumed.

---

## Card 8 — `pacificAtlantic` · LeetCode 417 · **inversion, twice, plus set intersection**

**Symptom.** "Find every cell from which water can reach both oceans." The obvious algorithm — from
each cell, DFS downhill and see which oceans you hit — is O(m·n) per cell, so O((m·n)²) overall,
and on a 200×200 grid that is 1.6 billion visits. It also double-counts effort massively, because
neighbouring cells share almost all of their downhill paths.

**The one idea.** Same inversion as Card 6, run twice. Do not ask "where can this cell drain to?"
Ask "which cells can the ocean reach, walking *uphill* from the shore?" Seed from the Pacific edges
(top row, left column) into a `pacific` boolean matrix, seed from the Atlantic edges (bottom row,
right column) into an `atlantic` one, then intersect:

```ts
if (pacific[i][j] && atlantic[i][j]) result.push([i, j]);
```

Two O(m·n) traversals and an O(m·n) sweep. The uphill inversion shows up in the guard as a
reversed comparison — note the `<`, and note that it is `<` and not `<=`, because water flows over
equal heights in both directions:

```ts
if (... || ocean[row][col] || heights[row][col] < prevHeight) return;
```

**Ignore.** That the DFS takes the `ocean` matrix as a parameter — it is just how one function
serves two traversals. Not an idea, a refactor.
**Think hard.** Two separate `visited` matrices, not one. They *must* be separate: a cell reachable
from the Pacific must still be walkable by the Atlantic traversal. Sharing one `visited` is the
bug this problem exists to teach.

**Think hard, part two.** The seeding calls pass `heights[i][0]` as `prevHeight` — the cell's own
height — so the first comparison is `h < h`, which is false, and the border cell is always
accepted. Seeding with its own height is how you say "no constraint" without a special case.

**Sabotage.** Two, and run both. (1) Replace the two ocean matrices with one shared `visited` →
the result collapses to roughly the cells only the first traversal reached; wrong, and quietly so.
(2) Change `<` to `<=` → equal-height plateaus stop conducting water and the result shrinks. One
character, a different problem.

**Recap.** Seed from each ocean → traverse *uphill* → mark per-ocean → intersect the two marks.

---

## Card 9 — `minTimeToInfectAll` · Rotting Oranges shape · **multi-source BFS**

**Symptom.** Eight infected machines on a 100-node rack map. Ask: "how long until everything is
infected?" Watch someone start writing a loop over the eight sources, BFS-ing from each and taking
a min. It is eight full traversals, and worse, the per-source minimum is *not* the answer — the
answer is the max over cells of the min over sources, and reconstructing that from eight separate
BFS runs is both slow and fiddly.

**The one idea, and the whole card.** **Push every source into the queue before the loop starts.**

```ts
for (let i = 0; i < rows; i++)
  for (let j = 0; j < cols; j++)
    if (grid[i][j] === 2) queue.push([i, j]);     // ALL sources at level 0
```

Now all eight frontiers expand in lockstep, one ring per level. The first frontier to reach a cell
is by definition the nearest source. **The level count is the answer** — you do not compute a
distance, you count rounds.

The level boundary is the other half:

```ts
const currentLevelSize = queue.length;        // snapshot BEFORE the inner loop
for (let i = 0; i < currentLevelSize; i++) { ... }
```

Snapshotting the size is what separates "this minute" from "next minute" in a queue that is being
appended to as you read it. Without it there are no levels, just a flat traversal.

**Ignore.** `minTimeToInfectAllDetailed` on a first pass — it is the same algorithm with a
per-level log bolted on, useful for demos and for the empty-state beat below, but it teaches
nothing new.
**Think hard.** Three guards, three different edge cases, and they are all load-bearing:
`nonInfectedCount === 0 → return 0` (nothing to do), `queue.length === 0 → return -1` (no sources),
and `return nonInfectedCount === 0 ? minutes : -1` (unreachable cells walled off by `0`s).

**Empty state → fill it → break it.** This problem has a real three-beat demo, so run it:
1. **Empty.** `[[0,0],[0,0]]` → `0`. Nothing to infect, no rounds.
2. **Fill.** `[[2,1,1],[1,1,0],[0,1,1]]` → `4`. Use `minTimeToInfectAllDetailed` and print
   `infectedAtEachMinute` — you can watch the wave, one array per minute.
3. **Break.** `[[2,1],[0,1]]`… still fine, `2`. Now wall one off: `[[2,1,0],[0,0,1]]` → `-1`.
   The `1` at `(1,2)` is sealed behind `0`s and `nonInfectedCount` never reaches zero.

**Sabotage.** Sabotage C from Part I §8 — delete `if (queue.length > 0)` around `minutes++` and
watch `4` become `5`. Then a second one: seed only the *first* infected cell instead of all of them
(`if (grid[i][j] === 2 && queue.length === 0)`), and the answer silently inflates on any grid with
two or more sources. That is the entire difference between BFS and multi-source BFS, in one
condition.

**Recap.** Seed **every** source at level 0 → expand in rings, snapshotting the level size → the
round counter is the answer.

---

## Card 10 — `minTimeToInfectAllDetailed` · the same algorithm, observable

**Symptom.** Card 9's function returns `4`. Ask the room to prove it is right. They can't, without
re-running the algorithm in their heads — which is exactly the position you are in at 3am when a
simulation returns a number you don't believe.

**The one idea.** This is not an algorithms card, it is an engineering card, and it is worth the
five minutes. Three deliberate differences from Card 9:

1. `const gridCopy = grid.map(row => [...row]);` — **does not mutate the caller's grid**, so it is
   safe to call twice. Card 9 is not.
2. It accumulates `infectedAtEachMinute: number[][][]` — one entry per minute, listing exactly
   which cells flipped. The wave becomes inspectable instead of inferred.
3. It returns `{ minutes, isPossible, infectedAtEachMinute }` rather than overloading `-1` to mean
   "impossible". A sentinel return value is a tiny lie you tell the caller; a boolean is the truth.

The level-tracking is also cleaner: it counts `newlyInfected.length > 0` rather than
`queue.length > 0`, which says what it means — *"did this round actually infect anyone"* — and is
immune to the off-by-one in Card 9.

**Ignore.** Nothing. It is short.
**Think hard.** The trade-off, honestly stated: this version costs O(m·n) extra memory for the log
and the copy. That is real. The point is not "always do it this way" — it is that "fast" and
"debuggable" are two different functions and shipping both is often correct.

**Sabotage.** Call `minTimeToInfectAll(grid)` twice on the same grid → `4`, then `0`, because the
first call rotted everything. Call `minTimeToInfectAllDetailed(grid)` twice → `4`, then `4`. Same
algorithm; one of them is safe to use in a test and the other is a trap.

**Recap.** Same sentence as Card 9 — the algorithm did not change, only its observability did.

---

## Card 11 — `wallsAndGates` · LeetCode 286 · **multi-source BFS, the cleanest form**

**Symptom.** Grid of rooms; `0` is a gate, `-1` a wall, `Infinity` an empty room. Fill each room
with its distance to the nearest gate. The instinct — BFS outward from each *room* looking for a
gate — is O((rows·cols)²) and, again, is the wrong direction. Ask the room which end to start from
before telling them; by Card 11 someone should get it.

**The one idea.** Seed every **gate** — same move as Card 9, different noun. And then the detail
that makes this the prettiest function in the file:

```ts
if (rooms[nr][nc] !== Infinity) continue;
rooms[nr][nc] = distance;   // records the answer AND marks visited
```

**`Infinity` is the visited set.** One comparison skips walls (`-1`), gates (`0`) and rooms a
nearer gate already claimed. There is no `visited` matrix because there does not need to be — and
crucially, this makes the classic bug *impossible by construction*: with a separate `visited` set
it is easy to overwrite a room a closer gate already took. Testing `!== Infinity` cannot do that.

Second detail: the level loop swaps arrays instead of shifting, so it dodges Card 7's `shift()`
wart entirely.

```ts
let nextLevel: number[][] = [];
// ... fill nextLevel ...
queue = nextLevel;          // O(1), no shift(), levels are implicit in the swap
```

**Ignore.** `isValidPosition` — it is the same bounds check, extracted.
**Think hard.** Why `distance++` sits at the *top* of the while loop here, whereas Card 9 guards
`minutes++` at the bottom. Because the gates are seeded at distance 0 and the first ring written is
distance 1, incrementing first is exactly right — and because the loop writes into `nextLevel` and
swaps, an empty final level ends the loop rather than producing a phantom round. Same algorithm,
two different correct answers to "where does the counter go", and the reason is structural, not
stylistic. This comparison is the single best five minutes in Part II; do not skip it.

**Dry run.** The one in the source comment (`islandsMatrixPatterns.ts`, above `wallsAndGates`) is
worth reproducing on the board — two gates, and the room at `(1,0)` is 2 from the top gate and 3
from the bottom, written once with `2` and never revised. That "never revised" is the invariant.

**Sabotage.** Replace `rooms[nr][nc] !== Infinity` with a separate `visited[nr][nc]` matrix, but
forget to mark on push (mark on pop instead) → rooms get claimed by whichever gate dequeues last,
and distances come out too large in the overlap zones. Correct-looking output, wrong numbers, no
crash. The version in the file cannot express this bug, and that is the argument for it.

**Recap.** Seed **every gate** at distance 0 → expand in rings → `Infinity` is both the unvisited
marker and the guard against overwriting a nearer gate's answer.

---

# Closing — the recall check

Three questions. Ask them out loud. Someone who cannot answer these has not learned it, and it is
kinder to find out here than in a design review.

1. **Describe the data flow in one sentence.**
   *(Scan every cell → traverse the whole component from the first unvisited one, marking each cell
   the moment you touch it → the scanner skips everything consumed.)*

2. **What is each box's job, and what breaks if you delete it?**
   Outer scan → finds new components; delete it and you only find the component containing `(0,0)`.
   Traversal → consumes one whole component; delete it and you count cells, not islands.
   Guard → keeps you on the grid and off finished cells; delete the bounds half and you crash,
   delete the visited half and **you never terminate**.
   Mark → the termination condition; covered above.
   `directions` → defines what "adjacent" means; swap in 8 directions and diagonal blobs merge.

3. **What would you look at first if this got slow or wrong in production?**
   Three things, in order. (a) *Is it stack depth?* — a `RangeError` on a big connected component
   means swap DFS for BFS, not "optimize the algorithm". (b) *Is it `shift()`?* — O(n) dequeue on a
   large grid turns O(m·n) into O((m·n)²); use a head index. (c) *Am I marking on push or on pop?* —
   mark-on-pop gives correct answers with blown memory, so it will look like a memory leak, not a
   bug.

**And the capability, not a summary.** You can now look at any grid problem and, in about thirty
seconds, answer four questions that fully determine the code: *DFS or BFS?* (component vs distance)
· *Mutate or `visited` matrix?* (do I still need to read the values?) · *Single source or multi-source?*
(is there one seed, or do I seed everything at level 0?) · *Forward or inverted?* (is the natural
question expensive, and is its opposite cheap?)

The code lives in [`islandsMatrixPatterns.ts`](./islandsMatrixPatterns.ts); the tests, including
every sabotage's correct answer, in
[`islandsMatrixPatterns.test.ts`](./islandsMatrixPatterns.test.ts). Run them with:

```bash
npx vitest run src/problems/IslandsMatrix
```
