/**
 * BACKTRACKING PATTERNS
 *
 * WHEN TO USE
 * Look for "return all ways to pick, order, split or place things".
 * Also consider it for "does ANY path work?" when one bad turn can
 * lead to a dead end and you need to try a different turn.
 *
 * HOW TO BUILD THE PATTERN
 * Suppose nums = [1, 2, 3]. How would you list all pairs?
 *   for (let i = 0; i < nums.length; i++)
 *     for (let j = i + 1; j < nums.length; j++)
 *       // save [nums[i], nums[j]]
 *
 * For triples, add a loop starting at j + 1. What if the question asks
 * for EVERY size, from zero to nums.length? Each extra loop does the
 * same job: choose the next item. Put that loop in a function and let
 * it call itself once per pick. This is recursion.
 *
 * WHAT ONE CALL DOES
 *   path   = choices made so far, shared by the calls
 *   result = answers we saved
 *   start  = first index this call may try
 *   i      = index this call is trying right now
 *
 *   path.push(nums[i])   CHOOSE     Add the current number.
 *   backtrack(i + 1)     EXPLORE    Pause this loop. Try later numbers.
 *   path.pop()           UNDO       Resume here. Remove our number.
 *                                   The loop then advances i.
 *
 * Each call has its own start and i. All calls see the same path.
 * Undoing a choice before trying another is what makes this backtracking.
 *
 * WHEN DO WE STOP?
 * A base case tells a call when it's done. For permutations, save and
 * return once everyone is in line. For subsets, save at every call,
 * even if the loop is empty. An empty loop ends that call naturally.
 *
 * WHEN CAN WE SKIP WORK?
 * Pruning means skipping choices we know cannot work. If we still
 * owe 1 and the cheapest coin costs 2, trying more coins can't help.
 * We still have to produce every answer the question asks for.
 *
 * Space estimates below exclude the returned answers.
 */

/**
 * 1. Subsets (LeetCode 78)
 *
 * PROBLEM STATEMENT
 * Given distinct numbers, return every possible group (subset).
 * Include the empty group. The order inside a group doesn't matter.
 *
 * WHEN TO USE
 * Use this when any number of items can be chosen once each.
 *
 * APPROACH 1 - BRUTE FORCE
 * Try every order of every group, then remove repeats.
 *
 * Why it's slow
 * [1, 2] and [2, 1] describe the same group.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * Only move forward. Each group has exactly one order by input index.
 *
 * DRY RUN
 * Imagine choosing pizza toppings. You can take none, some, or all.
 * Each number stands for a different topping. Every choice counts.
 *
 *     []             save the empty choice first
 *     |-- [1]        take 1
 *     |   +-- [1, 2] add 2, then undo both picks one at a time
 *     +-- [2]        take just 2
 *
 * After picking 2, we only look to its right. Going back for 1 would
 * give [2, 1], the same toppings as [1, 2].
 *
 * backtrack(0) saves [].
 *   i=0: push 1, call backtrack(1). Save [1].
 *     i=1: push 2, call backtrack(2). Save [1, 2].
 *          start=2 equals the length. No loop runs. Return.
 *     Pop 2. Now path=[1]. The loop ends. Return.
 *   Pop 1. Now path=[]. The original loop advances to i=1.
 *   i=1: push 2, call backtrack(2). Save [2]. Return and pop 2.
 *
 * COMPLEXITY
 * O(n * 2^n) time for n items, each either in or out. O(n) space.
 *
 * @example
 * subsets([1, 2]); // [[], [1], [1, 2], [2]]
 * subsets([]);     // [[]] (one way to choose nothing)
 */
export function subsets(nums: number[]): number[][] {
  const result: number[][] = [];
  const path: number[] = [];

  function backtrack(start: number): void {
    result.push([...path]); // Save a copy.

    for (let i = start; i < nums.length; i++) {
      path.push(nums[i]); // Try this number.
      backtrack(i + 1); // Only look to its right.
      path.pop(); // Remove it before the next try.
    }
  }

  backtrack(0);
  return result;
}

/**
 * 2. Permutations (LeetCode 46)
 *
 * PROBLEM STATEMENT
 * Given distinct numbers, return every ordering (permutation) using
 * each number exactly once.
 *
 * WHEN TO USE
 * Use this when changing the order changes the answer.
 *
 * APPROACH 1 - BRUTE FORCE
 * Fill each position with any number, then reject repeated picks.
 *
 * Why it's slow
 * After picking 1, every line starting with [1, 1] is invalid.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * Loop from 0 each time so earlier numbers can come later. Skip i
 * if used[i] is true. Save only when path.length equals nums.length.
 *
 * DRY RUN
 * Line up everyone for a photo. Each person has a different number.
 * Everyone must be in the line, and swapping places changes the photo.
 *
 *     [] -> [1] -> [1, 2]  save
 *        -> [2] -> [2, 1]  save
 *
 * WHY A used CHECK HERE BUT NOT IN SUBSETS?
 * Subsets loops from start and recurses with i + 1, so it only moves
 * forward and can never pick an item twice. Here [1, 2] and [2, 1] are
 * different answers, so the loop restarts at 0 and may look back.
 * That also means it could pick the same item again. used[i] blocks it.
 *
 * Trace for [1, 2] (every loop starts at i=0). The return only ends
 * the current call. Control goes back to the line after backtrack()
 * in the caller, and that line is path.pop(). A call also ends when
 * its for loop finishes, with the same effect.
 *
 *   A backtrack()  path=[]
 *     i=0: push 1 -> [1]
 *     B backtrack()  path=[1]
 *       i=0: used, skip
 *       i=1: push 2 -> [1, 2]
 *       C backtrack()  length is 2
 *         save [1, 2]                  (12)
 *         return                       (C ends)
 *       <- back in B: pop 2 -> [1], used[1]=false
 *       loop ends                      (B ends)
 *     <- back in A: pop 1 -> [], used[0]=false
 *     i=1: push 2 -> [2]
 *     D backtrack()  path=[2]
 *       i=0: push 1 -> [2, 1]
 *       E backtrack()  length is 2
 *         save [2, 1]                  (21)
 *         return                       (E ends)
 *       <- back in D: pop 1 -> [2], used[0]=false
 *       i=1: used, skip. Loop ends     (D ends)
 *     <- back in A: pop 2 -> [], used[1]=false
 *     loop ends                        (A ends)
 *
 * Looking back at 0 is what finds [2, 1]. A subsets-style start index
 * would have skipped it. Without used, path=[1] at i=0 would pick 1
 * again: [1, 1, 1, ...] and never stop.
 *
 * Each pop undoes the push made just before that call.
 *
 * COMPLEXITY
 * O(n * n!) time for n items. There are n! orders (3! = 6).
 * O(n) space for path, used and the calls.
 *
 * @example
 * permute([1, 2]); // [[1, 2], [2, 1]]
 */
export function permute(nums: number[]): number[][] {
  const result: number[][] = [];
  const path: number[] = [];
  const used = new Array<boolean>(nums.length).fill(false);

  function backtrack(): void {
    if (path.length === nums.length) {
      result.push([...path]); // Everyone is in line.
      return;
    }

    for (let i = 0; i < nums.length; i++) {
      if (used[i]) continue; // Already in line.

      used[i] = true; // Mark this person as taken.
      path.push(nums[i]);
      backtrack(); // Fill the next position.
      path.pop(); // Remove the last person.
      used[i] = false;
    }
  }

  backtrack();
  return result;
}

/**
 * 3. Combination Sum (LeetCode 39)
 *
 * PROBLEM STATEMENT
 * Given distinct positive numbers and a target, return all unique
 * groups that sum to the target. Each number can be used repeatedly.
 *
 * WHEN TO USE
 * Use this when the same choice can help again and order doesn't matter.
 *
 * APPROACH 1 - BRUTE FORCE
 * Try every coin at every step until the sum reaches or exceeds the bill.
 *
 * Why it's slow
 * We try the same coins in different orders and go over budget.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * remaining is the amount still owed. Pass i to allow another copy.
 * Sort first. If a coin is too large, every later coin is too large
 * too, so break. Save only when remaining reaches zero.
 *
 * DRY RUN
 * Which coins can pay the exact bill? Each coin value is a distinct
 * positive number. You have unlimited coins of each value.
 *
 *     Bill of 5       Amount left
 *     take 2          3
 *       take 2        1  too small for any coin, so undo the last 2
 *       take 3        0  save [2, 3]
 *     start with 3    2  only 3 or larger allowed, so stop
 *
 * We keep coin values in increasing or equal order to avoid saving
 * [3, 2] after we already saved [2, 3].
 *
 * With [2, 3] and target 5, the calls start at (start, remaining)
 * = (0, 5) -> (0, 3) -> (0, 1). Return to (0, 3), then try (1, 0).
 *
 * Trace for [2, 3], target 5. A call ends on return, on break, or when
 * its loop finishes. The caller then resumes at path.pop().
 *
 *   A backtrack(0, 5)  path=[]
 *     i=0: coin 2 fits. push 2 -> [2]
 *     B backtrack(0, 3)  path=[2]
 *       i=0: coin 2 fits. push 2 -> [2, 2]
 *       C backtrack(0, 1)
 *         i=0: 2 > 1, break          (C ends)
 *       <- back in B: pop 2 -> [2]
 *       i=1: coin 3 fits. push 3 -> [2, 3]
 *       D backtrack(1, 0)  remaining is 0
 *         save [2, 3]
 *         return                     (D ends)
 *       <- back in B: pop 3 -> [2]. Loop ends (B ends)
 *     <- back in A: pop 2 -> []
 *     i=1: coin 3 fits. push 3 -> [3]
 *     E backtrack(1, 2)
 *       i=1: 3 > 2, break            (E ends)
 *     <- back in A: pop 3 -> []. Loop ends (A ends)
 *
 *
 * COMPLEXITY
 * For n coins and depth d = floor(target / smallest coin), sorting
 * takes O(n log n). Search can grow exponentially. A loose upper bound
 * is O((n + d) * (n + 1)^d). Space is O(n + d).
 *
 * @example
 * combinationSum([2, 3], 5); // [[2, 3]]
 * combinationSum([2, 3], 6); // [[2, 2, 2], [3, 3]]
 * combinationSum([2], 3);    // []
 */
export function combinationSum(candidates: number[], target: number): number[][] {
  const result: number[][] = [];
  const path: number[] = [];
  const sorted = [...candidates].sort((a, b) => a - b);

  function backtrack(start: number, remaining: number): void {
    if (remaining === 0) {
      result.push([...path]); // Nothing left to pay.
      return;
    }

    for (let i = start; i < sorted.length; i++) {
      if (sorted[i] > remaining) break; // Later coins are too large too.
      // break and not return 

      path.push(sorted[i]); // Take one coin.
      backtrack(i, remaining - sorted[i]); // Start at i to allow reuse.
      path.pop(); // Put the coin back.
    }
  }

  backtrack(0, target);
  return result;
}

/**
 * 4. Letter Combinations of a Phone Number (LeetCode 17)
 *
 * PROBLEM STATEMENT
 * Given a string of digits from 2 to 9, return all strings formed
 * by picking one keypad letter per digit. Empty input returns [].
 *
 * WHEN TO USE
 * Use this when each position has its own list of allowed choices.
 *
 * APPROACH 1 - BRUTE FORCE
 * Generate all lowercase strings of the required length, then check them.
 *
 * Why it's slow
 * For "23", every string starting with "z" is already impossible.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * index tells us which digit to read. Loop over its letters only.
 * Save when index reaches the number of digits.
 *
 * DRY RUN
 * On a phone keypad, 2 has abc and 3 has def. Pick one letter per
 * digit, in order. The result doesn't have to be a real word.
 *
 *     2       3
 *     a  ->   ad, ae, af
 *     b  ->   bd, be, bf
 *     c  ->   cd, ce, cf
 *
 * Why no pop()? Adding "d" to "a" creates a new string "ad".
 * The caller still has "a" ready to try "e".
 *
 * Trace for "23". There is no pop, because path + letter builds a
 * new string and the caller's path is never changed.
 *
 *   A backtrack(0, "")
 *     letter a:
 *     B backtrack(1, "a")
 *       letter d:
 *       C backtrack(2, "ad")  index equals length
 *         save "ad"
 *         return                 (C ends)
 *       <- back in B: path is still "a". Next letter e -> "ae" saved
 *       letter f -> "af" saved. Loop ends (B ends)
 *     <- back in A: path is still "". Next letter b ...
 *     (same steps give bd, be, bf, then cd, ce, cf)
 *
 * COMPLEXITY
 * For n digits, at most 4 choices per digit give O(n * 4^n) time
 * and O(n) nested calls.
 *
 * @example
 * letterCombinations("23"); // ["ad","ae","af","bd","be","bf","cd","ce","cf"]
 * letterCombinations("");   // []
 */
export function letterCombinations(digits: string): string[] {
  if (digits.length === 0) return [];

  const keypad: Record<string, string> = {
    "2": "abc", "3": "def", "4": "ghi", "5": "jkl",
    "6": "mno", "7": "pqrs", "8": "tuv", "9": "wxyz",
  };

  const result: string[] = [];

  function backtrack(index: number, path: string): void {
    if (index === digits.length) {
      result.push(path); // One letter per digit.
      return;
    }
    for (const letter of keypad[digits[index]]) {
      backtrack(index + 1, path + letter); // Move to the next digit.
    }
  }

  backtrack(0, "");
  return result;
}

/**
 * 5. Subsets II (LeetCode 90)
 *
 * PROBLEM STATEMENT
 * Given numbers that may repeat, return each distinct subset once.
 * You can use a value as many times as it occurs in the input.
 *
 * WHEN TO USE
 * Use this when identical input items can lead to duplicate answers.
 *
 * APPROACH 1 - BRUTE FORCE
 * Run ordinary subsets and remove duplicate groups at the end.
 *
 * Why it's slow
 * Picking either 2 first generates [2] twice.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * Sort and skip equal alternatives in the same loop. Move to i + 1
 * after each pick so each physical coin is used at most once.
 *
 * DRY RUN
 * Suppose you have two identical coins worth 2 each. You can take
 * both, but taking either one alone gives the same answer.
 *
 *     [] -> first 2  -> [2] -> second 2 -> [2, 2]  keep both
 *        -> second 2 -> [2]                       already saved
 *
 * Sorting puts equal values together. In each loop, try the first
 * available 2 and skip any more 2s. In the next call, the second 2
 * can be the first available one. That's why we check i > start.
 *
 * For [2,2], start=0 and i=1 means skip the second 2.
 * Inside [2], start=1 and i=1 means take it. This gives [2,2].
 *
 * Trace for [2, 2] (already sorted):
 *
 *   A backtrack(0)  path=[]
 *     save []
 *     i=0: push 2 -> [2]
 *     B backtrack(1)  path=[2]
 *       save [2]
 *       i=1: i > start is false, so take it. push 2 -> [2, 2]
 *       C backtrack(2)
 *         save [2, 2]
 *         loop does not run          (C ends)
 *       <- back in B: pop 2 -> [2]. Loop ends (B ends)
 *     <- back in A: pop 2 -> []
 *     i=1: i > start and equals the previous 2, so skip
 *     Loop ends                      (A ends)
 *
 * COMPLEXITY
 * For n items, O(n * 2^n) worst-case time when all differ.
 * O(n) space for the sorted copy, path and calls.
 *
 * @example
 * subsetsWithDup([2, 2]);    // [[], [2], [2, 2]]
 * subsetsWithDup([2, 1, 2]); // [[], [1], [1,2], [1,2,2], [2], [2,2]]
 */
export function subsetsWithDup(nums: number[]): number[][] {
  const result: number[][] = [];
  const path: number[] = [];
  const sorted = [...nums].sort((a, b) => a - b);

  function backtrack(start: number): void {
    result.push([...path]);

    for (let i = start; i < sorted.length; i++) {
      if (i > start && sorted[i] === sorted[i - 1]) continue; // Already tried this value here.

      path.push(sorted[i]);
      backtrack(i + 1);
      path.pop();
    }
  }

  backtrack(0);
  return result;
}

/**
 * 6. Word Search (LeetCode 79)
 *
 * PROBLEM STATEMENT
 * Given a grid of letters and a word, return true if a walk spells
 * the word. Each step must reach a neighboring cell without reuse.
 *
 * WHEN TO USE
 * Use this when the next move depends on which squares you already used.
 *
 * APPROACH 1 - BRUTE FORCE
 * Try all walks of the word's length and compare the letters at the end.
 *
 * Why it's slow
 * A wrong second letter makes every longer walk along that route useless.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * index is the next letter required. Reject a mismatch immediately.
 * Once index reaches word.length, return true. The
 *
 * DRY RUN
 * Can you spell the word by moving up, down, left or right?
 * Start anywhere. Each square can be used once per attempt.
 *
 *     A -- B -- C    For "ABC", try going down from A first.
 *     |              That B has no C next to it. Go back to A.
 *     B    X    X    Now go right twice to spell ABC.
 *
 * We temporarily replace a letter with "#" so we can't step on it
 * again. Restore it before returning, even when we found the word.
 *
 * Trace for "ABC" on [["A","B","C"],["B","X","X"]]. Directions are
 * tried in the order down, up, right, left. Restoring the letter is
 * the "pop" here and runs after all four directions are tried.
 *
 *   search(0,0, 0)  "A" matches. Mark it "#"
 *     down: search(1,0, 1)  "B" matches. Mark it "#"
 *       down (2,0) out of the grid. up (0,0) is "#", not "C"
 *       right (1,1) is "X". left (1,-1) out of the grid
 *       all false. Restore "B", return false
 *     <- back at A: down failed, try up (-1,0) out of the grid
 *     right: search(0,1, 1)  "B" matches. Mark it "#"
 *       down: (1,1) is "X", false
 *       up: (-1,1) is out of the grid, false
 *       right: search(0,2, 2)  "C" matches. Mark it "#"
 *         down: search(1,2, 3)  index equals length, return true
 *         (|| stops here, so up, right and left are never tried)
 *         Restore "C", return true
 *       Restore "B", return true
 *     Restore "A", return true
 *   exist returns true
 *
 * COMPLEXITY
 * checks then
 * stop trying directions because one successful walk is enough.
 *
 * @example
 * const board = [["A","B","C"], ["B","X","X"]];
 * exist(board, "ABC"); // true
 * exist(board, "ABA"); // false (we'd need to revisit the only A)
 */
export function exist(board: string[][], word: string): boolean {
  if (board.length === 0 || board[0].length === 0 || word.length === 0) {
    return false;
  }

  const rows = board.length;
  const cols = board[0].length;

  function search(row: number, col: number, index: number): boolean {
    // All letters matched.
    if (index === word.length) return true;
    if (row < 0 || row >= rows || col < 0 || col >= cols) return false;
    if (board[row][col] !== word[index]) return false; // Wrong letter or already used.

    // Block this square for now.
    const original = board[row][col];
    board[row][col] = "#";

    const found =
      search(row + 1, col, index + 1) ||
      search(row - 1, col, index + 1) ||
      search(row, col + 1, index + 1) ||
      search(row, col - 1, index + 1);

    // Restore it for other attempts.
    board[row][col] = original;

    return found;
  }

  for (let row = 0; row < rows; row++) {
    for (let col = 0; col < cols; col++) {
      if (search(row, col, 0)) return true;
    }
  }

  return false;
}

/**
 * 7. Palindrome Partitioning (LeetCode 131)
 *
 * PROBLEM STATEMENT
 * Given a string, return every way to split it into consecutive
 * pieces that each read the same forwards and backwards (palindromes).
 *
 * WHEN TO USE
 * Use this when you must choose where to cut and each piece has a rule.
 *
 * APPROACH 1 - BRUTE FORCE
 * Try every set of cuts, then check all the pieces.
 *
 * Why it's slow
 * Once we commit to an invalid piece, later cuts cannot repair it.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * start is the first unused character. Try each end, checking from
 * both ends inward. For a valid piece continue at end + 1. Save when
 * start reaches s.length.
 *
 * DRY RUN
 * Where can you cut a string so each piece reads the same forwards
 * and backwards? Keep the letters in order and use every letter.
 *
 *     a | a | b    yes, single letters always work
 *     a | ab       no, "ab" backwards is "ba"
 *     aa | b       yes, "aa" reads the same both ways
 *     aab          no, the first and last letters differ
 *
 * Try a longer piece even if a shorter one fails. For example,
 * "ab" fails, but extending it to "aba" works.
 *
 * For "aab", choosing "a" moves start to 1. Try "a" then "b".
 * Back at 1, skip "ab". Back at 0, try "aa" then "b".
 *
 * Trace for "aab":
 *
 *   A backtrack(0)  path=[]
 *     end=0: "a" is a palindrome. push -> ["a"]
 *     B backtrack(1)
 *       end=1: "a" ok. push -> ["a","a"]
 *       C backtrack(2)
 *         end=2: "b" ok. push -> ["a","a","b"]
 *         D backtrack(3)  start equals length
 *           save ["a","a","b"]
 *           return                   (D ends)
 *         <- back in C: pop "b". Loop ends (C ends)
 *       <- back in B: pop "a" -> ["a"]
 *       end=2: "ab" is not a palindrome, continue. Loop ends (B ends)
 *     <- back in A: pop "a" -> []
 *     end=1: "aa" ok. push -> ["aa"]
 *     E backtrack(2)
 *       end=2: "b" ok. push -> ["aa","b"]
 *       F backtrack(3)
 *         save ["aa","b"]
 *         return                     (F ends)
 *       <- back in E: pop "b". Loop ends (E ends)
 *     <- back in A: pop "aa" -> []
 *     end=2: "aab" is not a palindrome, continue. Loop ends (A ends)
 *
 * COMPLEXITY
 * For n letters, O(n * 2^n) worst-case time when every cut works.
 * O(n) space for the current pieces and calls.
 *
 * @example
 * palindromePartition("aab"); // [["a","a","b"], ["aa","b"]]
 * palindromePartition("");    // [[]] (one split with no pieces)
 */
export function palindromePartition(s: string): string[][] {
    const result: string[][] = [];
    const path: string[] = [];

    // Compare the ends and move inward.
    function isPalindrome(left: number, right: number): boolean {
        while (left < right) {
            if (s[left] !== s[right]) return false;
            left++;
            right--;
        }
        return true;
    }

    function backtrack(start: number): void {
        // Every letter belongs to a valid piece.
        if (start === s.length) {
            result.push([...path]); // Save a copy.
            return;
        }

        for (let end = start; end < s.length; end++) {
            // Try a longer piece if this one fails.
            if (!isPalindrome(start, end)) continue;

            path.push(s.slice(start, end + 1)); // Include the letter at end.
            backtrack(end + 1); // Start after this piece.
            path.pop(); // Remove the last piece.
        }
    }

    backtrack(0);
    return result;
}

/**
 * 8. N-Queens (LeetCode 51)
 *
 * PROBLEM STATEMENT
 * Given n, return all ways to place n queens on an n by n board
 * so no two share a row, column or diagonal.
 *
 * WHEN TO USE
 * Use this when each placement rules out future positions.
 *
 * APPROACH 1 - BRUTE FORCE
 * Try every column in each row and check the finished board.
 *
 * Why it's slow
 * Two queens attacking each other already make the whole board invalid.
 *
 * APPROACH 2 - BACKTRACKING (implemented below)
 * Place one queen per row. Check three sets before placing it.
 * If row equals n, all queens are safe. Save a copy of the board.
 *
 * DRY RUN
 * Place one queen (Q) in each row. Two queens attack each other if
 * they share a column or diagonal. A dot means an empty square.
 *
 *     .Q..    Put the first queen in column 1 (counting from 0).
 *     xxx.    In the next row, x marks the squares she attacks.
 *             Only column 3 is safe. Try it and move to the next row.
 *
 * How do we spot a diagonal? Start at (row 0, column 1).
 *     Down-right to (1, 2) changes both numbers by 1.
 *     Their difference stays the same: 0 - 1 = 1 - 2 = -1.
 *     Down-left to (1, 0) increases the row and decreases the column.
 *     Their sum stays the same: 0 + 1 = 1 + 0 = 1.
 *
 * We store these differences, sums and columns in sets. If a row has
 * no safe square, go back and move the previous queen.
 *
 * For n=4, try columns 0 then 2 in the first two rows. Row 2
 * has no safe column. Remove the queen in row 1 and try column 3.
 *
 * Trace for n=4 (row, col). Removing a queen frees its col and both
 * diagonals, and that happens right after backtrack() returns.
 *
 *   backtrack(0)
 *     col 0: place (0,0)
 *     backtrack(1)
 *       col 0: same column, skip. col 1: diagonal, skip
 *       col 2: place (1,2)
 *       backtrack(2)
 *         cols 0, 1, 2, 3 are all attacked. Loop ends, return
 *       <- back in row 1: remove (1,2)
 *       col 3: place (1,3)
 *       backtrack(2)
 *         col 0: same column. col 1: safe, place (2,1)
 *         backtrack(3)
 *           every column is attacked. Loop ends, return
 *         <- back in row 2: remove (2,1)
 *         cols 2 and 3 are attacked. Loop ends, return
 *       <- back in row 1: remove (1,3). Loop ends, return
 *     <- back in row 0: remove (0,0)
 *     col 1: place (0,1) ... this branch reaches row 4 and saves
 *     ".Q.." "...Q" "Q..." "..Q."
 *
 * COMPLEXITY
 * At most n! full column orders for n queens. Checking n columns
 * per partial board gives an O(n * n!) search bound, plus O(n^2)
 * per saved board. The working board takes O(n^2) space.
 *
 * @example
 * solveNQueens(4);
 * // [[".Q..", "...Q", "Q...", "..Q."],
 * //  ["..Q.", "Q...", "...Q", ".Q.."]]
 * solveNQueens(1); // [["Q"]]
 * solveNQueens(2); // []
 * solveNQueens(3); // []
 */
export function solveNQueens(n: number): string[][] {
    const result: string[][] = [];

    // Remember which lines are under attack.
    const cols = new Set<number>();
    const diagonal = new Set<number>(); // Down-right
    const antiDiagonal = new Set<number>(); // Down-left

    // Start with an empty board.
    const board: string[][] = Array.from({ length: n }, () =>
        new Array<string>(n).fill('.')
    );

    function backtrack(row: number): void {
        if (row === n) {
            // Save each row as a string before moving any queens.
            result.push(board.map((r) => r.join('')));
            return;
        }

        for (let col = 0; col < n; col++) {
            if (cols.has(col) || diagonal.has(row - col) || antiDiagonal.has(row + col)) {
                continue; // A queen attacks this square.
            }

            // Place a queen and mark the lines she attacks.
            cols.add(col);
            diagonal.add(row - col);
            antiDiagonal.add(row + col);
            board[row][col] = 'Q';

            backtrack(row + 1); // Fill the next row.

            // Remove the queen and free all three lines.
            board[row][col] = '.';
            cols.delete(col);
            diagonal.delete(row - col);
            antiDiagonal.delete(row + col);
        }
    }

    backtrack(0);
    return result;
}

/**
 * INTERVIEW NOTES - QUICK REVISION
 *
 * 1. What can I pick next?
 *    Use i + 1 to move past a pick, i to reuse it, or used[] to
 *    allow any order while keeping each item in the answer just once.
 * 2. When do I save?
 *    Subsets: every call. Permutations: all positions filled.
 *    Combination Sum: remaining is zero. Word Search: return true
 *    on the first complete match.
 * 3. What can I skip?
 *    Use continue for one bad choice. Use break only when every
 *    remaining choice also fails, as with sorted positive coins.
 * 4. What must I undo?
 *    Restore everything changed for this attempt, including used[i],
 *    grid letters or queen positions. Save [...path] before undoing.
 *    Saving path itself would make all answers share one changing array.
 */
