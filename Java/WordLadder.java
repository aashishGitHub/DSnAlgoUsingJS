import java.util.*;

/**
 * ============================================================================
 * WORD LADDER (LeetCode 127)
 * ============================================================================
 *
 * PROBLEM STATEMENT:
 * Given `beginWord`, `endWord`, and a `wordList`, return the length of the
 * shortest transformation sequence from beginWord to endWord, changing one
 * letter at a time, where every intermediate word must exist in wordList.
 * Return 0 if no such sequence exists.
 *
 *   Input:  beginWord="hit", endWord="cog", wordList=["hot","dot","dog","lot","log","cog"]
 *   Output: 5   (hit -> hot -> dot -> dog -> cog)
 *
 * PATTERN:
 * - **BFS on an implicit graph**: each word is a node; an edge connects two
 *   words that differ by exactly one letter. BFS naturally finds the
 *   SHORTEST path in an unweighted graph (level-by-level = one transformation
 *   per level). The graph is never built explicitly — neighbors are
 *   generated on the fly by trying every letter at every position.
 *
 * WHEN TO USE:
 * - "Shortest transformation/number of steps between two states" in an
 *   unweighted state space → BFS, where "neighbors" = all states reachable
 *   in one valid move. Recognizing the implicit graph (state = word here) is
 *   the key insight interviewers are testing.
 *
 * REAL-WORLD ANALOGIES:
 * - DNA mutation distance: shortest number of single-base mutations to turn
 *   one gene sequence into another, constrained to sequences that actually occur.
 * - Puzzle solvers (Rubik's cube state graph, sliding puzzle): shortest move
 *   count between two configurations.
 *
 * COMPLEXITY (L = word length, N = wordList size):
 *   Time:  O(N * L * 26) — per word popped, try changing each of L positions
 *          to 26 letters, each candidate is an O(L) string build + O(1) set lookup.
 *   Space: O(N * L) — wordSet + queue.
 *
 * DRY-RUN (shortened) on hit -> cog via [hot,dot,dog,lot,log,cog]:
 *   steps=1: queue=[hit]
 *   pop "hit" -> mutate each letter -> "hot" is in set -> queue=[hot], remove from set
 *   steps=2: pop "hot" -> "dot","lot" in set -> queue=[dot,lot]
 *   steps=3: pop "dot" -> "dog" in set -> queue=[dog]; pop "lot" -> "log" in set -> queue=[dog,log]
 *   steps=4: pop "dog" -> "cog" in set -> queue=[cog,...]
 *   steps=5: pop "cog" -> equals endWord -> return steps=5
 * ============================================================================
 */
class WordLadder {
    public int ladderLength(String beginWord, String endWord, List<String> wordList) {
        Set<String> wordSet = new HashSet<>(wordList); // O(1) membership check; also doubles as "unvisited" set
        if (!wordSet.contains(endWord)) return 0; // endWord unreachable if it's not even a valid word

        Queue<String> queue = new ArrayDeque<>();
        queue.offer(beginWord);
        wordSet.remove(beginWord); // mark visited by removing — prevents beginWord being re-enqueued as a "neighbor"

        int steps = 1; // beginWord itself counts as the first word in the sequence

        // Level-order BFS: each full pass of the queue = one letter-change step
        // away from beginWord. First time we pop endWord, `steps` is the answer
        // because BFS guarantees shortest path is found first.
        while (!queue.isEmpty()) {
            int size = queue.size();
            for (int i = 0; i < size; i++) {
                String word = queue.poll();
                if (word.equals(endWord)) {
                    return steps;
                }

                // Generate every neighbor: for each position, try all 26 letters
                // other than the original, and check if the result is a valid
                // word still in the set. This IS the implicit graph's adjacency.
                char[] chars = word.toCharArray();
                for (int pos = 0; pos < chars.length; pos++) {
                    char original = chars[pos];
                    for (char c = 'a'; c <= 'z'; c++) {
                        if (c == original) continue;
                        chars[pos] = c;
                        String candidate = new String(chars);
                        if (wordSet.contains(candidate)) {
                            wordSet.remove(candidate); // visit once — never regenerate this word as a neighbor again
                            queue.offer(candidate);
                        }
                    }
                    chars[pos] = original; // restore before trying the next position
                }
            }
            steps++; // finished this whole BFS layer — one more transformation deep
        }

        return 0; // queue exhausted without reaching endWord — no valid sequence
    }
}
