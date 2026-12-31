/**
 * ============================================================================
 * VARIABLE-SIZE SLIDING WINDOW
 * ============================================================================
 *
 * PATTERN:
 * - Two pointers `windowStart` / `windowEnd` bound a window that GROWS by
 *   advancing `windowEnd` and SHRINKS by advancing `windowStart` — driven by a
 *   condition (at most k distinct chars, sum ≤ k, no repeats, ...). Each
 *   pointer only ever moves forward, so the whole scan is O(n) even though the
 *   window resizes constantly.
 *
 * THE BRUTE-FORCE → OPTIMIZED STORY:
 * - Brute force: enumerate all O(n²) substrings/subarrays and test each →
 *   O(n²) or O(n³) with the per-window check.
 * - Sliding window: expand `windowEnd` greedily; the moment the window becomes
 *   invalid, shrink from `windowStart` just enough to restore validity. Every
 *   index is added once and removed at most once → O(n) total. The
 *   amortized-O(n) "each pointer moves forward only" argument is the core
 *   insight interviewers probe.
 *
 * WHEN TO USE:
 * - "Longest/shortest/count of contiguous subarray|substring satisfying a
 *   monotonic-ish condition" (adding elements makes it 'more violated',
 *   removing from the left makes it 'less violated').
 *
 * REAL-WORLD ANALOGIES:
 * - Rate limiting: longest burst of requests staying under a quota.
 * - Text/UX: longest stretch of distinct characters typed (no repeats).
 * - Logistics: fruit-baskets / longest run with ≤ k distinct categories.
 *
 * NOTE ON `longestSubarrayWithSumK`: it uses a PREFIX-SUM + hash map, NOT a
 * sliding window — because with negative numbers the window is no longer
 * monotonic (adding an element can DECREASE the sum), so shrink-from-left
 * logic breaks. It lives here for topical grouping, but recognize it as the
 * prefix-sum pattern (same family as HashMap/subarraySum).
 *
 * THE VARIABLE-WINDOW TEMPLATE:
 *   for (end = 0; end < n; end++) {
 *       add arr[end] to the window state
 *       while (window is invalid) {          // LONGEST: shrink until valid
 *           remove arr[start]; start++
 *       }
 *       best = max(best, end - start + 1)
 *   }
 *   For SHORTEST problems flip it: while (window is VALID) { record, shrink }.
 *
 * COUNTING TRICK: "number of subarrays with EXACTLY k X" is not monotonic,
 * but "AT MOST k X" is. So exactly(k) = atMost(k) - atMost(k - 1).
 * See subarraysWithKDistinct below.
 * ============================================================================
 */

/**
 * 1. Longest Substring Without Repeating Characters (LeetCode 3)
 * Given a string, find the length of the longest substring without repeating characters.
 *
 * IDEA: remember the LAST index of each character. When the entering char
 * was already seen INSIDE the window, jump start to just after that index.
 * The `>= windowStart` check matters: in "abba", at the last "a" the old "a"
 * (index 0) is already outside the window (start = 2), so we must not jump
 * start backwards to 1.
 *
 * DRY RUN s = "abcabcbb"
 *   end  char  last seen  start  window  len  best
 *   0    a     -          0      a       1    1
 *   1    b     -          0      ab      2    2
 *   2    c     -          0      abc     3    3
 *   3    a     0 (>=0)    1      bca     3    3
 *   4    b     1 (>=1)    2      cab     3    3
 *   5    c     2 (>=2)    3      abc     3    3
 *   6    b     4 (>=3)    5      cb      2    3
 *   7    b     6 (>=5)    7      b       1    3
 *   answer 3
 *
 * @example
 * lengthOfLongestSubstring("abcabcbb"); // 3 ("abc")
 * lengthOfLongestSubstring("bbbbb");    // 1
 * lengthOfLongestSubstring("pwwkew");   // 3 ("wke")
 * lengthOfLongestSubstring("abba");     // 2
 * lengthOfLongestSubstring("");         // 0
 *
 * Time: O(n). Space: O(alphabet).
 */
export function lengthOfLongestSubstring(s: string): number {
    const charMap = new Map<string, number>();
    let maxLength = 0;
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < s.length; windowEnd++) {
        const rightChar = s[windowEnd];
        
        // If character is already in window, shrink window
        if (charMap.has(rightChar) && charMap.get(rightChar)! >= windowStart) {
            windowStart = charMap.get(rightChar)! + 1;
        }
        
        charMap.set(rightChar, windowEnd);
        maxLength = Math.max(maxLength, windowEnd - windowStart + 1);
    }
    
    return maxLength;
}

/**
 * 2. Longest Substring with At Most K Distinct Characters (LeetCode 340)
 * Given a string and an integer k, find the length of the longest substring with at most k distinct characters.
 *
 * IDEA: count map for the window. map.size is the number of distinct chars.
 * While size > k, shrink from the left, deleting keys that reach 0.
 *
 * DRY RUN s = "araaci", k = 2
 *   end  char  counts after add   shrink?                         window  len
 *   0    a     a1                 -                               a       1
 *   1    r     a1 r1              -                               ar      2
 *   2    a     a2 r1              -                               ara     3
 *   3    a     a3 r1              -                               araa    4
 *   4    c     a3 r1 c1 (3 kinds) remove a -> a2, remove r -> gone aac     3
 *   5    i     a2 c1 i1 (3 kinds) remove a, remove a -> gone      ci      2
 *   answer 4 ("araa")
 *
 * @example
 * longestSubstringWithKDistinct("araaci", 2); // 4
 * longestSubstringWithKDistinct("araaci", 1); // 2 ("aa")
 * longestSubstringWithKDistinct("cbbebi", 3); // 5 ("cbbeb" or "bbebi")
 *
 * Time: O(n). Space: O(k).
 */
export function longestSubstringWithKDistinct(s: string, k: number): number {
    if (k === 0) return 0;
    
    const charCount = new Map<string, number>();
    let maxLength = 0;
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < s.length; windowEnd++) {
        const rightChar = s[windowEnd];
        charCount.set(rightChar, (charCount.get(rightChar) || 0) + 1);
        
        // Shrink window if more than k distinct characters
        while (charCount.size > k) {
            const leftChar = s[windowStart];
            charCount.set(leftChar, charCount.get(leftChar)! - 1);
            
            if (charCount.get(leftChar) === 0) {
                charCount.delete(leftChar);
            }
            windowStart++;
        }
        
        maxLength = Math.max(maxLength, windowEnd - windowStart + 1);
    }
    
    return maxLength;
}

/**
 * 3. Longest Substring with At Most Two Distinct Characters (LeetCode 159)
 * Given a string, find the length of the longest substring that contains at most two distinct characters.
 *
 * Just longestSubstringWithKDistinct with k = 2.
 * DRY RUN s = "eceba": "e" -> "ec" -> "ece" (len 3) -> "eceb" has 3 kinds,
 * shrink to "eb" -> "eba" has 3 kinds, shrink to "ba". Answer 3.
 *
 * @example
 * longestSubstringWithTwoDistinct("eceba");   // 3 ("ece")
 * longestSubstringWithTwoDistinct("ccaabbb"); // 5 ("aabbb")
 */
export function longestSubstringWithTwoDistinct(s: string): number {
    return longestSubstringWithKDistinct(s, 2);
}

/**
 * 4. Minimum Window Substring (LeetCode 76)
 * Given two strings s and t, return the minimum window substring of s such that every character in t is included in the window.
 *
 * IDEA — a SHORTEST-window problem, so the loop shape flips:
 *   grow `end` until the window is valid, then WHILE it is still valid,
 *   record it and shrink from the left.
 * `required` = number of distinct chars in t.
 * `formed`   = how many of those currently have enough copies in the window.
 * The window is valid exactly when formed === required.
 *
 * DRY RUN s = "ADOBECODEBANC", t = "ABC"   (required = 3)
 *   end=5 "ADOBEC": A, B, C all present → formed = 3
 *     record len 6 "ADOBEC". Remove A → formed 2, start = 1
 *   end=6..9 add O, D, E, B (B now 2). Still formed 2
 *   end=10 add A → formed 3. Window "DOBECODEBA" (len 10)
 *     shrink: drop D, O → "BECODEBA" (8)
 *     drop B (B 2→1, still enough) → "ECODEBA" (7)
 *     drop E → "CODEBA" (6, not < 6)
 *     drop C → formed 2, start = 6
 *   end=11 add N
 *   end=12 add C → formed 3. Window "ODEBANC" (7)
 *     drop O → "DEBANC" (6). drop D → "EBANC" (5, new best)
 *     drop E → "BANC" (4, new best). drop B → formed 2, stop
 *   answer "BANC"
 *
 * @example
 * minWindow("ADOBECODEBANC", "ABC"); // "BANC"
 * minWindow("a", "a");               // "a"
 * minWindow("a", "aa");              // "" (need two a's)
 *
 * Time: O(|s| + |t|). Space: O(alphabet).
 */
export function minWindow(s: string, t: string): string {
    if (s.length < t.length) return "";
    
    const tCount = new Map<string, number>();
    const windowCount = new Map<string, number>();
    
    // Count characters in t
    for (const char of t) {
        tCount.set(char, (tCount.get(char) || 0) + 1);
    }
    
    let required = tCount.size;
    let formed = 0;
    let windowStart = 0;
    let minLength = Infinity;
    let minLeft = 0;
    
    for (let windowEnd = 0; windowEnd < s.length; windowEnd++) {
        const rightChar = s[windowEnd];
        windowCount.set(rightChar, (windowCount.get(rightChar) || 0) + 1);
        
        if (tCount.has(rightChar) && windowCount.get(rightChar) === tCount.get(rightChar)) {
            formed++;
        }
        
        // Try to shrink window
        while (formed === required) {
            if (windowEnd - windowStart + 1 < minLength) {
                minLength = windowEnd - windowStart + 1;
                minLeft = windowStart;
            }
            
            const leftChar = s[windowStart];
            windowCount.set(leftChar, windowCount.get(leftChar)! - 1);
            
            if (tCount.has(leftChar) && windowCount.get(leftChar)! < tCount.get(leftChar)!) {
                formed--;
            }
            
            windowStart++;
        }
    }
    
    return minLength === Infinity ? "" : s.substring(minLeft, minLeft + minLength);
}

/**
 * 5. Longest Subarray with Sum Less Than or Equal to K
 * Given an array of integers and a target sum k, find the length of the longest subarray with sum ≤ k.
 *
 * ⚠️ ONLY FOR NON-NEGATIVE NUMBERS. Shrinking from the left must make the
 * sum smaller, which fails if some values are negative. For negatives,
 * use prefix sums instead (see longestSubarrayWithSumK).
 *
 * `windowStart <= windowEnd` stops the shrink loop on an empty window. Without
 * it, a negative k (sum 0 > k) would walk start past end and read
 * undefined, giving NaN.
 *
 * DRY RUN arr = [3,1,2,7,4,2,1,1,5], k = 8
 *   end  add  sum   shrink                       window       len  best
 *   0    3    3     -                            [3]          1    1
 *   1    1    4     -                            [3,1]        2    2
 *   2    2    6     -                            [3,1,2]      3    3
 *   3    7    13    -3 -1 -2 → 7                 [7]          1    3
 *   4    4    11    -7 → 4                       [4]          1    3
 *   5    2    6     -                            [4,2]        2    3
 *   6    1    7     -                            [4,2,1]      3    3
 *   7    1    8     -  (8 <= 8 is fine)          [4,2,1,1]    4    4
 *   8    5    13    -4 -2 → 7                    [1,1,5]      3    4
 *   answer 4
 *
 * @example
 * longestSubarrayWithSumLessThanK([3,1,2,7,4,2,1,1,5], 8); // 4
 * longestSubarrayWithSumLessThanK([5,6,7], 4);             // 0
 * longestSubarrayWithSumLessThanK([1,2,3], -1);            // 0
 *
 * Time: O(n). Space: O(1).
 */
export function longestSubarrayWithSumLessThanK(arr: number[], k: number): number {
    let maxLength = 0;
    let windowSum = 0;
    let windowStart = 0;

    for (let windowEnd = 0; windowEnd < arr.length; windowEnd++) {
        windowSum += arr[windowEnd];

        // Shrink while the sum is too big. Stop once the window is empty.
        while (windowSum > k && windowStart <= windowEnd) {
            windowSum -= arr[windowStart];
            windowStart++;
        }

        maxLength = Math.max(maxLength, windowEnd - windowStart + 1);
    }

    return maxLength;
}

/**
 * 6. Longest Subarray with Sum Equal to K (prefix sum, works with negatives)
 * Given an array of integers and a target sum k, find the length of the longest subarray with sum = k.
 *
 * IDEA: sum(i+1..j) = prefix[j] - prefix[i]. We want that to equal k, so at
 * index j look up the EARLIEST index where prefix = prefix[j] - k.
 * Store only the FIRST index of each prefix sum, so the subarray is as long
 * as possible.
 *
 * DRY RUN arr = [10,5,2,7,1,9], k = 15
 *   i  value  sum   sum-k  seen at?     len   best   store
 *   0  10     10    -5     -            -     0      10→0
 *   1  5      15    0      sum===k      2     2      15→1
 *   2  2      17    2      -            -     2      17→2
 *   3  7      24    9      -            -     2      24→3
 *   4  1      25    10     index 0      4     4      25→4
 *   5  9      34    19     -            -     4      34→5
 *   answer 4 ([5,2,7,1])
 *
 * @example
 * longestSubarrayWithSumK([10,5,2,7,1,9], 15); // 4
 * longestSubarrayWithSumK([1,-1,5,-2,3], 3);   // 4 ([1,-1,5,-2])
 * longestSubarrayWithSumK([1,2,3], 7);         // 0
 *
 * Time: O(n). Space: O(n).
 */
export function longestSubarrayWithSumK(arr: number[], k: number): number {
    const prefixSum = new Map<number, number>();
    let maxLength = 0;
    let sum = 0;
    
    for (let i = 0; i < arr.length; i++) {
        sum += arr[i];
        
        if (sum === k) {
            maxLength = i + 1;
        }
        
        if (prefixSum.has(sum - k)) {
            maxLength = Math.max(maxLength, i - prefixSum.get(sum - k)!);
        }
        
        if (!prefixSum.has(sum)) {
            prefixSum.set(sum, i);
        }
    }
    
    return maxLength;
}

/**
 * 7. Fruit Into Baskets (LeetCode 904)
 * You have two baskets, and you want to put the maximum number of fruits in them.
 * The only restriction is that each basket can have only one type of fruit.
 *
 * In disguise this is "longest subarray with at most 2 distinct values".
 *
 * DRY RUN fruits = [1,2,3,2,2]
 *   end  fruit  counts          shrink                  window       len
 *   0    1      1:1             -                       [1]          1
 *   1    2      1:1 2:1         -                       [1,2]        2
 *   2    3      1:1 2:1 3:1     remove 1 → gone         [2,3]        2
 *   3    2      2:2 3:1         -                       [2,3,2]      3
 *   4    2      2:3 3:1         -                       [2,3,2,2]    4
 *   answer 4
 *
 * @example
 * totalFruit([1,2,1]);       // 3
 * totalFruit([0,1,2,2]);     // 3
 * totalFruit([1,2,3,2,2]);   // 4
 *
 * Time: O(n). Space: O(1) — at most 3 keys.
 */
export function totalFruit(fruits: number[]): number {
    const fruitCount = new Map<number, number>();
    let maxFruits = 0;
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < fruits.length; windowEnd++) {
        const fruit = fruits[windowEnd];
        fruitCount.set(fruit, (fruitCount.get(fruit) || 0) + 1);
        
        // Shrink window if more than 2 types of fruits
        while (fruitCount.size > 2) {
            const leftFruit = fruits[windowStart];
            fruitCount.set(leftFruit, fruitCount.get(leftFruit)! - 1);
            
            if (fruitCount.get(leftFruit) === 0) {
                fruitCount.delete(leftFruit);
            }
            windowStart++;
        }
        
        maxFruits = Math.max(maxFruits, windowEnd - windowStart + 1);
    }
    
    return maxFruits;
}

/**
 * 8. Longest Repeating Character Replacement (LeetCode 424)
 * Given a string s and an integer k, you can choose any character and change it to any other uppercase English letter.
 * You can perform this operation at most k times. Return the length of the longest substring containing the same letter.
 *
 * IDEA: a window is fixable when (window length - count of its most common
 * letter) <= k. Those are the letters we would have to replace.
 *
 * ⚠️ WHY `if` AND NOT `while`, AND WHY maxCount IS NEVER DECREASED:
 * The answer can only beat its record when maxCount goes UP. So once the
 * window reaches a size, we never need it smaller. When the window is
 * invalid we slide it right by one (add one on the right, drop one on the
 * left), keeping the same size. A stale, too-high maxCount only lets an
 * invalid window keep its size. It can never make the answer too big.
 *
 * DRY RUN s = "AABABBA", k = 1
 *   end  char  counts   maxCount  len  len-max  action                 len
 *   0    A     A1       1         1    0        ok                     1
 *   1    A     A2       2         2    0        ok                     2
 *   2    B     A2 B1    2         3    1        ok                     3
 *   3    A     A3 B1    3         4    1        ok                     4
 *   4    B     A3 B2    3         5    2 > 1    drop s[0]=A, start=1   4
 *   5    B     A2 B3    3         5    2 > 1    drop s[1]=A, start=2   4
 *   6    A     A2 B3    3         5    2 > 1    drop s[2]=B, start=3   4
 *   answer 4 (e.g. "AABA" → replace B → "AAAA")
 *
 * @example
 * characterReplacement("ABAB", 2);    // 4
 * characterReplacement("AABABBA", 1); // 4
 * characterReplacement("AAAA", 0);    // 4
 *
 * Time: O(n). Space: O(26).
 */
export function characterReplacement(s: string, k: number): number {
    const charCount = new Map<string, number>();
    let maxLength = 0;
    let maxCount = 0;
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < s.length; windowEnd++) {
        const rightChar = s[windowEnd];
        charCount.set(rightChar, (charCount.get(rightChar) || 0) + 1);
        maxCount = Math.max(maxCount, charCount.get(rightChar)!);
        
        // If current window is invalid, shrink it
        if (windowEnd - windowStart + 1 - maxCount > k) {
            const leftChar = s[windowStart];
            charCount.set(leftChar, charCount.get(leftChar)! - 1);
            windowStart++;
        }
        
        maxLength = Math.max(maxLength, windowEnd - windowStart + 1);
    }
    
    return maxLength;
}

/**
 * 9. Subarray Product Less Than K (LeetCode 713)
 * Given an array of integers nums and an integer k, return the number of contiguous subarrays where the product of all the elements in the subarray is strictly less than k.
 *
 * ⚠️ Assumes every nums[i] >= 1 (the LeetCode constraint). A 0 would make
 * the product 0, and dividing by it later gives NaN.
 *
 * COUNTING IDEA: once [start..end] is valid, every subarray that ENDS at
 * `end` and starts anywhere from start to end is valid too. That is
 * (end - start + 1) new subarrays, all counted in one step.
 *
 * DRY RUN nums = [10,5,2,6], k = 100
 *   end  value  product  shrink         window      new subarrays            count
 *   0    10     10       -              [10]        [10]                     1
 *   1    5      50       -              [10,5]      [5] [10,5]               3
 *   2    2      100      /10 → 10       [5,2]       [2] [5,2]                5
 *   3    6      60       -              [5,2,6]     [6] [2,6] [5,2,6]        8
 *   answer 8
 *
 * @example
 * numSubarrayProductLessThanK([10,5,2,6], 100); // 8
 * numSubarrayProductLessThanK([1,2,3], 0);      // 0
 *
 * Time: O(n). Space: O(1).
 */
export function numSubarrayProductLessThanK(nums: number[], k: number): number {
    if (k <= 1) return 0;
    
    let count = 0;
    let product = 1;
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < nums.length; windowEnd++) {
        product *= nums[windowEnd];
        
        // Shrink window if product >= k
        while (product >= k) {
            product /= nums[windowStart];
            windowStart++;
        }
        
        // All subarrays ending at windowEnd with start from windowStart to windowEnd are valid
        count += windowEnd - windowStart + 1;
    }
    
    return count;
}

/**
 * 10. Maximum Points You Can Obtain from Cards (LeetCode 1423)
 * There are several cards arranged in a row, and each card has an associated number of points.
 * You can take k cards from the beginning or from the end of the row.
 * Return the maximum score you can obtain.
 *
 * IDEA: any valid pick is "first i cards + last (k - i) cards". Start with
 * all k from the front, then swap one front card for one back card at a time.
 * (Equivalent view: the cards you DON'T take form one middle window of size
 * n - k. Minimise that window's sum.)
 *
 * DRY RUN cardPoints = [1,2,3,4,5,6,1], k = 3
 *   take front 3: 1+2+3                         = 6    best 6
 *   i=0: drop 3, take last 1   → [1,2] + [1]    = 4
 *   i=1: drop 2, take 6        → [1] + [6,1]    = 8    best 8
 *   i=2: drop 1, take 5        → [5,6,1]        = 12   best 12
 *   answer 12
 *
 * @example
 * maxScore([1,2,3,4,5,6,1], 3); // 12
 * maxScore([2,2,2], 2);         // 4
 * maxScore([9,7,7,9,7,7,9], 7); // 55 (take everything)
 *
 * Time: O(k). Space: O(1).
 */
export function maxScore(cardPoints: number[], k: number): number {
    const n = cardPoints.length;
    let totalSum = 0;
    
    // Calculate sum of first k cards
    for (let i = 0; i < k; i++) {
        totalSum += cardPoints[i];
    }
    
    let maxSum = totalSum;
    
    // Try taking cards from the end
    for (let i = 0; i < k; i++) {
        totalSum = totalSum - cardPoints[k - 1 - i] + cardPoints[n - 1 - i];
        maxSum = Math.max(maxSum, totalSum);
    }
    
    return maxSum;
}

/**
 * 11. Minimum Size Subarray Sum (LeetCode 209)
 * Given positive integers nums and a target, return the length of the
 * SHORTEST contiguous subarray whose sum is >= target, or 0 if none exists.
 *
 * IDEA — the SHORTEST-window shape: grow until valid, then WHILE still
 * valid, record the length and shrink from the left. Positive numbers make
 * this safe: shrinking always lowers the sum.
 *
 * DRY RUN nums = [2,3,1,2,4,3], target = 7
 *   end  add  sum   while sum >= 7: record, then drop left      best
 *   0    2    2     -                                           ∞
 *   1    3    5     -                                           ∞
 *   2    1    6     -                                           ∞
 *   3    2    8     [2,3,1,2] len 4. drop 2 → 6                  4
 *   4    4    10    [3,1,2,4] len 4. drop 3 → 7
 *                   [1,2,4]   len 3. drop 1 → 6                  3
 *   5    3    9     [2,4,3]   len 3. drop 2 → 7
 *                   [4,3]     len 2. drop 4 → 3                  2
 *   answer 2
 *
 * @example
 * minSubArrayLen(7, [2,3,1,2,4,3]);       // 2 ([4,3])
 * minSubArrayLen(4, [1,4,4]);             // 1
 * minSubArrayLen(11, [1,1,1,1,1,1,1,1]);  // 0 (total is only 8)
 *
 * Time: O(n). Space: O(1).
 */
export function minSubArrayLen(target: number, nums: number[]): number {
    let best = Infinity;
    let windowSum = 0;
    let windowStart = 0;

    for (let windowEnd = 0; windowEnd < nums.length; windowEnd++) {
        windowSum += nums[windowEnd];

        // Valid: record it, then try a shorter one.
        while (windowSum >= target) {
            best = Math.min(best, windowEnd - windowStart + 1);
            windowSum -= nums[windowStart];
            windowStart++;
        }
    }

    return best === Infinity ? 0 : best;
}

/**
 * 12. Max Consecutive Ones III (LeetCode 1004)
 * Given a binary array nums and an integer k, return the longest run of 1s
 * you can get by flipping at most k zeros.
 *
 * REFRAME: "flip at most k zeros" = "longest window containing at most k
 * zeros". You never decide WHICH zeros to flip — any window with <= k
 * zeros can be made all 1s.
 *
 * DRY RUN nums = [1,1,1,0,0,0,1,1,1,1,0], k = 2
 *   end  value  zeros  shrink                          window   len  best
 *   0-2  1      0      -                               0..2     3    3
 *   3    0      1      -                               0..3     4    4
 *   4    0      2      -                               0..4     5    5
 *   5    0      3      drop 1,1,1, then 0 → zeros 2    4..5     2    5
 *   6-9  1      2      -                               4..9     6    6
 *   10   0      3      drop index 4 (a 0) → zeros 2    5..10    6    6
 *   answer 6
 *
 * Same template as "longest repeating character replacement" where the
 * character to keep is always 1.
 *
 * @example
 * longestOnes([1,1,1,0,0,0,1,1,1,1,0], 2);           // 6
 * longestOnes([0,0,1,1,0,0,1,1,1,0,1,1,0,0,0,1,1,1,1], 3); // 10
 * longestOnes([0,0,0], 0);                           // 0
 *
 * Time: O(n). Space: O(1).
 */
export function longestOnes(nums: number[], k: number): number {
    let best = 0;
    let zeros = 0;
    let windowStart = 0;

    for (let windowEnd = 0; windowEnd < nums.length; windowEnd++) {
        if (nums[windowEnd] === 0) zeros++;

        // Too many zeros to flip: shrink until we are back to k.
        while (zeros > k) {
            if (nums[windowStart] === 0) zeros--;
            windowStart++;
        }

        best = Math.max(best, windowEnd - windowStart + 1);
    }

    return best;
}

/**
 * 13. Subarrays with K Different Integers (LeetCode 992)
 * Return the NUMBER of contiguous subarrays with EXACTLY k distinct values.
 *
 * ⭐ THE "EXACTLY = AT MOST(k) - AT MOST(k-1)" TRICK
 * A plain window can't count "exactly k": a window with k distinct values
 * can still be extended with a repeat, and can also be shrunk, so there is
 * no single moment where we know all its valid subarrays.
 * "At most k" IS monotonic, and counting it is easy: when [start..end]
 * has <= k distinct values, all (end - start + 1) subarrays ending at end
 * do too. Subtract the "at most k - 1" count to leave exactly k.
 * The same trick solves LC 930 (binary subarrays with sum) and LC 1248
 * (count nice subarrays).
 *
 * DRY RUN nums = [1,2,1,2,3], k = 2
 *   atMost(2):
 *     end  value  window after shrink  new subarrays  total
 *     0    1      [1]                  1              1
 *     1    2      [1,2]                2              3
 *     2    1      [1,2,1]              3              6
 *     3    2      [1,2,1,2]            4              10
 *     4    3      3 kinds → [2,3]      2              12
 *   atMost(1):
 *     each new value differs from the one before, so the window is always
 *     a single item: 1 + 1 + 1 + 1 + 1 = 5
 *   exactly(2) = 12 - 5 = 7
 *   ([1,2] [2,1] [1,2] [2,3] [1,2,1] [2,1,2] [1,2,1,2])
 *
 * @example
 * subarraysWithKDistinct([1,2,1,2,3], 2); // 7
 * subarraysWithKDistinct([1,2,1,3,4], 3); // 3
 *
 * Time: O(n) — two linear passes. Space: O(k).
 */
export function subarraysWithKDistinct(nums: number[], k: number): number {
    return countAtMostKDistinct(nums, k) - countAtMostKDistinct(nums, k - 1);
}

function countAtMostKDistinct(nums: number[], k: number): number {
    if (k < 0) return 0;

    const counts = new Map<number, number>();
    let total = 0;
    let windowStart = 0;

    for (let windowEnd = 0; windowEnd < nums.length; windowEnd++) {
        counts.set(nums[windowEnd], (counts.get(nums[windowEnd]) || 0) + 1);

        while (counts.size > k) {
            const leftValue = nums[windowStart];
            counts.set(leftValue, counts.get(leftValue)! - 1);
            if (counts.get(leftValue) === 0) counts.delete(leftValue);
            windowStart++;
        }

        // Every subarray ending here and starting in [windowStart..windowEnd].
        total += windowEnd - windowStart + 1;
    }

    return total;
}
