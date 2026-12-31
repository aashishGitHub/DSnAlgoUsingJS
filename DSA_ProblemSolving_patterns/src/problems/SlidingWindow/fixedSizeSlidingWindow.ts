/**
 * ============================================================================
 * FIXED-SIZE SLIDING WINDOW
 * ============================================================================
 *
 * PATTERN:
 * - A window of a FIXED width `k` slides across the array/string one step at a
 *   time. The key move: instead of recomputing the whole window at each step,
 *   UPDATE it incrementally — subtract the element leaving on the left, add the
 *   element entering on the right. That single trick turns an O(n·k) rescan
 *   into an O(n) sweep.
 *
 * THE BRUTE-FORCE → OPTIMIZED STORY (this is the whole point of the pattern):
 * - Brute force: for each of the ~n starting positions, recompute the window's
 *   aggregate from scratch by looping over all k elements → O(n·k).
 * - Sliding window: compute the FIRST window once (O(k)), then each slide is
 *   O(1) (one subtract + one add) → O(n) total. `maxSumSubarrayOfSizeKBruteForce`
 *   vs `maxSumSubarrayOfSizeK` below is the canonical side-by-side of this.
 *
 * WHEN TO USE:
 * - "Every contiguous subarray/substring of size EXACTLY k" + an aggregate you
 *   can update incrementally (sum, average, char-frequency, min/max via deque).
 *
 * REAL-WORLD ANALOGIES:
 * - Moving averages: rolling 7-day average of a metric.
 * - Monitoring: peak load in any fixed 5-minute window of samples.
 * - Streaming text: scanning for anagram/keyword matches of a fixed length.
 *
 * FUNCTIONS IN THIS FILE (all O(n) time after the brute-force baseline):
 *   maxSumSubarrayOfSizeK      max window sum          O(n)  / O(1)
 *   firstNegativeInWindow      first negative per win  O(n)  / O(k)
 *   countAnagrams              count pattern anagrams  O(n)  / O(alphabet)
 *   maxOfAllSubarrays          window maxima (deque)   O(n)  / O(k)
 *   averageOfAllSubarrays      window averages         O(n)  / O(1)
 *   findAnagrams               anagram start indices   O(n)  / O(alphabet)
 *   checkInclusion             permutation in string   O(n)  / O(1)
 *   maxVowels                  most vowels in k chars  O(n)  / O(1)
 *   containsNearbyDuplicate    duplicate within k      O(n)  / O(k)
 *
 * THE FIXED-WINDOW TEMPLATE (every function below is a version of this):
 *   for (end = 0; end < n; end++) {
 *       add arr[end] to the window state
 *       if (end - start + 1 === k) {     // window is exactly k wide
 *           record the answer for this window
 *           remove arr[start] from the window state
 *           start++
 *       }
 *   }
 * ============================================================================
 */

/**
 * ----------------------------------------------------------------------------
 * 1. Maximum Sum of Subarray of Size K
 * ----------------------------------------------------------------------------
 * Given an array of integers and a number k, find the maximum sum of any
 * contiguous subarray of size k.
 */

/**
 * BRUTE FORCE baseline: recompute each window's sum from scratch.
 *
 * Why it's slow: adjacent windows share k-1 elements, but this re-adds all k
 * of them every time instead of reusing the previous sum. That redundant
 * re-summing is exactly what the sliding-window version below removes.
 *
 * @example
 * maxSumSubarrayOfSizeKBruteForce([2,6,9,2,1,8,5,6,3], 3); // 19 (window [8,5,6])
 *
 * Time: O(n·k) — n window positions × k elements summed each. Space: O(1).
 */
export function maxSumSubarrayOfSizeKBruteForce(arr: number[], k: number): number {
    if (arr.length < k) return -1;

    let max = -Infinity;
    for (let i = 0; i <= arr.length - k; i++) {
        let windowSum = 0;
        for (let j = 0; j < k; j++) {
            windowSum += arr[i + j];
        }
        max = Math.max(max, windowSum);
    }
    return max;
}

/**
 * SLIDING WINDOW ★ optimal: compute the first window once, then each slide is
 * one subtract (element leaving) + one add (element entering).
 *
 * DRY RUN arr = [2,6,9,2,1,8,5,6,3], k = 3
 *   first window [2,6,9]            sum = 17           max = 17
 *   i=3: -2 (leaves) +2 (enters)    [6,9,2] = 17       max = 17
 *   i=4: -6 +1                      [9,2,1] = 12
 *   i=5: -9 +8                      [2,1,8] = 11
 *   i=6: -2 +5                      [1,8,5] = 14
 *   i=7: -1 +6                      [8,5,6] = 19       max = 19
 *   i=8: -8 +3                      [5,6,3] = 14
 *   answer 19. Each slide is 2 operations, never a re-sum of k items.
 *
 * @example
 * maxSumSubarrayOfSizeK([2,6,9,2,1,8,5,6,3], 3); // 19  (window [8,5,6] = 19)
 *
 * Time: O(n) — first window O(k), then O(1) per slide. Space: O(1).
 */
export function maxSumSubarrayOfSizeK(arr: number[], k: number): number {
    if (arr.length < k) return -1;

    let windowSum = 0;
    let maxSum = 0;

    // Calculate sum of first window
    for (let i = 0; i < k; i++) {
        windowSum += arr[i];
    }
    maxSum = windowSum;

    // Slide the window
    for (let i = k; i < arr.length; i++) {
        windowSum = windowSum - arr[i - k] + arr[i];
        maxSum = Math.max(maxSum, windowSum);
    }

    return maxSum;
}

/**
 * 2. First Negative Number in Every Window of Size K
 * For every window of size k, find the first negative number in that window.
 * Use 0 when a window has no negative number.
 *
 * IDEA: keep a queue of the INDICES of negatives seen so far. The front of
 * the queue is the earliest negative. Before reading it, drop any index that
 * has slid out on the left (index < windowStart).
 *
 * The queue uses a `head` pointer instead of Array.shift(). shift() copies
 * the whole array, which would quietly make this O(n·k) instead of O(n).
 *
 * DRY RUN arr = [12,-1,-7,8,-15,30,16,28], k = 3
 *   end  value  queue (indices)  window   front  output
 *   0    12     []               -        -      -
 *   1    -1     [1]              -        -      -
 *   2    -7     [1,2]            0..2     1      -1
 *   3     8     [1,2]            1..3     1      -1
 *   4   -15     [1,2,4]          2..4     drop 1 -> 2  -7
 *   5    30     [2,4]            3..5     drop 2 -> 4  -15
 *   6    16     [4]              4..6     4      -15
 *   7    28     [4]              5..7     drop 4 -> none  0
 *   answer [-1,-1,-7,-15,-15,0]
 *
 * @example
 * firstNegativeInWindow([12,-1,-7,8,-15,30,16,28], 3); // [-1,-1,-7,-15,-15,0]
 * firstNegativeInWindow([1,2,3], 2);                   // [0,0]
 *
 * Time: O(n) — each index enters and leaves the queue once. Space: O(k).
 */
export function firstNegativeInWindow(arr: number[], k: number): number[] {
    const result: number[] = [];
    const negativeIndices: number[] = [];
    let head = 0; // front of the queue

    let windowStart = 0;

    for (let windowEnd = 0; windowEnd < arr.length; windowEnd++) {
        if (arr[windowEnd] < 0) {
            negativeIndices.push(windowEnd);
        }

        if (windowEnd - windowStart + 1 === k) {
            // Drop negatives that are no longer inside the window.
            while (head < negativeIndices.length && negativeIndices[head] < windowStart) {
                head++;
            }

            result.push(head < negativeIndices.length ? arr[negativeIndices[head]] : 0);
            windowStart++;
        }
    }

    return result;
}

/**
 * 3. Count Anagrams of a Pattern in a String
 * Given a string and a pattern, find the count of anagrams of the pattern in the string.
 *
 * IDEA: an anagram has the same letter counts, so the window is fixed at
 * pattern.length. Keep a count map for the window and compare it with the
 * pattern's map. Delete a key when its count hits 0, otherwise map.size lies.
 *
 * DRY RUN text = "forxxorfxdofr", pattern = "for"  (pattern counts f1 o1 r1)
 *   window  start  counts            match?
 *   "for"   0      f1 o1 r1          yes  count=1
 *   "orx"   1      o1 r1 x1          no
 *   "rxx"   2      r1 x2             no
 *   "xxo"   3      x2 o1             no
 *   "xor"   4      x1 o1 r1          no
 *   "orf"   5      o1 r1 f1          yes  count=2
 *   "rfx" "fxd" "xdo" "dof"          no
 *   "ofr"   10     o1 f1 r1          yes  count=3
 *   answer 3
 *
 * @example
 * countAnagrams("forxxorfxdofr", "for"); // 3
 * countAnagrams("aabaabaa", "aaba");     // 4
 * countAnagrams("ab", "abc");            // 0 (pattern longer than text)
 *
 * Time: O(n · alphabet) — one map compare per window. Space: O(alphabet).
 */
export function countAnagrams(text: string, pattern: string): number {
    const patternLength = pattern.length;
    const textLength = text.length;
    
    if (patternLength > textLength) return 0;
    
    const patternCount = new Map<string, number>();
    const windowCount = new Map<string, number>();
    
    // Count characters in pattern
    for (let i = 0; i < patternLength; i++) {
        const char = pattern[i];
        patternCount.set(char, (patternCount.get(char) || 0) + 1);
    }
    
    let count = 0;
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < textLength; windowEnd++) {
        const rightChar = text[windowEnd];
        windowCount.set(rightChar, (windowCount.get(rightChar) || 0) + 1);
        
        // If window size equals pattern length
        if (windowEnd - windowStart + 1 === patternLength) {
            // Check if current window is an anagram
            if (isAnagram(patternCount, windowCount)) {
                count++;
            }
            
            // Remove leftmost character from window
            const leftChar = text[windowStart];
            windowCount.set(leftChar, windowCount.get(leftChar)! - 1);
            if (windowCount.get(leftChar) === 0) {
                windowCount.delete(leftChar);
            }
            windowStart++;
        }
    }
    
    return count;
}

function isAnagram(map1: Map<string, number>, map2: Map<string, number>): boolean {
    if (map1.size !== map2.size) return false;
    
    for (const [key, value] of map1) {
        if (map2.get(key) !== value) return false;
    }
    
    return true;
}

/**
 * 4. Maximum of All Subarrays of Size K (Sliding Window Maximum, LeetCode 239)
 * Given an array and an integer k, find the maximum for each and every contiguous subarray of size k.
 *
 * WHY A SUM-STYLE WINDOW FAILS: when the max leaves the window, you can't
 * "subtract" it — you would need the next biggest, and rescanning costs O(k).
 *
 * IDEA — MONOTONIC DEQUE of indices, values DECREASING from front to back:
 *   1. Front index slid out of the window? Remove it from the front.
 *   2. New value >= the back value? The back can never be a max again
 *      (it's smaller AND leaves sooner), so pop it. Repeat.
 *   3. Push the new index. The front is now the window's max.
 *
 * DRY RUN arr = [1,3,-1,-3,5,3,6,7], k = 3   (deque shows index(value))
 *   i  val  step                              deque              output
 *   0   1   push                              [0(1)]             -
 *   1   3   1 <= 3, pop 0. push               [1(3)]             -
 *   2  -1   push                              [1(3),2(-1)]       3
 *   3  -3   push                              [1(3),2(-1),3(-3)] 3
 *   4   5   front 1 is out. pop 3, pop 2      [4(5)]             5
 *   5   3   push                              [4(5),5(3)]        5
 *   6   6   pop 5, pop 4                      [6(6)]             6
 *   7   7   pop 6                             [7(7)]             7
 *   answer [3,3,5,5,6,7]
 *
 * The deque uses a `head` pointer, so removing from the front is O(1).
 *
 * @example
 * maxOfAllSubarrays([1,3,-1,-3,5,3,6,7], 3); // [3,3,5,5,6,7]
 * maxOfAllSubarrays([9,8,7,6], 2);           // [9,8,7]
 *
 * Time: O(n) — each index is pushed once and removed once. Space: O(k).
 */
export function maxOfAllSubarrays(arr: number[], k: number): number[] {
    const result: number[] = [];
    const deque: number[] = []; // indices; values decrease from head to end
    let head = 0;

    for (let i = 0; i < arr.length; i++) {
        // Remove the front index if it has slid out of the window.
        if (head < deque.length && deque[head] <= i - k) {
            head++;
        }

        // Smaller values at the back can never be a window max again.
        while (deque.length > head && arr[deque[deque.length - 1]] <= arr[i]) {
            deque.pop();
        }

        deque.push(i);

        if (i >= k - 1) {
            result.push(arr[deque[head]]);
        }
    }

    return result;
}

/**
 * 5. Average of All Subarrays of Size K
 * Given an array and a number k, find the average of all contiguous subarrays of size k.
 * (LeetCode 643 "Maximum Average Subarray I" is this plus one Math.max.)
 *
 * DRY RUN arr = [1,3,2,6,-1,4,1,8,2], k = 5
 *   end=4: sum of [1,3,2,6,-1]   = 11   avg 2.2   then remove 1
 *   end=5: 10 + 4  [3,2,6,-1,4]  = 14   avg 2.8   then remove 3
 *   end=6: 11 + 1  [2,6,-1,4,1]  = 12   avg 2.4   then remove 2
 *   end=7: 10 + 8  [6,-1,4,1,8]  = 18   avg 3.6   then remove 6
 *   end=8: 12 + 2  [-1,4,1,8,2]  = 14   avg 2.8
 *   answer [2.2,2.8,2.4,3.6,2.8]
 *
 * @example
 * averageOfAllSubarrays([1,3,2,6,-1,4,1,8,2], 5); // [2.2,2.8,2.4,3.6,2.8]
 *
 * Time: O(n). Space: O(1) besides the output.
 */
export function averageOfAllSubarrays(arr: number[], k: number): number[] {
    const result: number[] = [];
    let windowSum = 0;
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < arr.length; windowEnd++) {
        windowSum += arr[windowEnd];
        
        if (windowEnd - windowStart + 1 === k) {
            result.push(windowSum / k);
            windowSum -= arr[windowStart];
            windowStart++;
        }
    }
    
    return result;
}

/**
 * 6. Find All Anagrams in a String (LeetCode 438)
 * Given a string s and a non-empty string p, find all the start indices of p's anagrams in s.
 *
 * Same scan as countAnagrams, but record windowStart instead of counting.
 *
 * DRY RUN s = "cbaebabacd", p = "abc"
 *   start  window  anagram?
 *   0      "cba"   yes  -> record 0
 *   1      "bae"   no
 *   2      "aeb"   no
 *   3      "eba"   no
 *   4      "bab"   no  (b2 a1)
 *   5      "aba"   no  (a2 b1)
 *   6      "bac"   yes -> record 6
 *   7      "acd"   no
 *   answer [0, 6]
 *
 * @example
 * findAnagrams("cbaebabacd", "abc"); // [0, 6]
 * findAnagrams("abab", "ab");        // [0, 1, 2]
 *
 * Time: O(n · alphabet). Space: O(alphabet).
 */
export function findAnagrams(s: string, p: string): number[] {
    const result: number[] = [];
    const pLength = p.length;
    const sLength = s.length;
    
    if (pLength > sLength) return result;
    
    const pCount = new Map<string, number>();
    const windowCount = new Map<string, number>();
    
    // Count characters in pattern
    for (let i = 0; i < pLength; i++) {
        const char = p[i];
        pCount.set(char, (pCount.get(char) || 0) + 1);
    }
    
    let windowStart = 0;
    
    for (let windowEnd = 0; windowEnd < sLength; windowEnd++) {
        const rightChar = s[windowEnd];
        windowCount.set(rightChar, (windowCount.get(rightChar) || 0) + 1);
        
        if (windowEnd - windowStart + 1 === pLength) {
            if (isAnagram(pCount, windowCount)) {
                result.push(windowStart);
            }
            
            const leftChar = s[windowStart];
            windowCount.set(leftChar, windowCount.get(leftChar)! - 1);
            if (windowCount.get(leftChar) === 0) {
                windowCount.delete(leftChar);
            }
            windowStart++;
        }
    }
    
    return result;
}

/**
 * ----------------------------------------------------------------------------
 * PERMUTATION IN STRING (LeetCode 567)
 * ----------------------------------------------------------------------------
 * PROBLEM: does `s2` contain any permutation of `s1` as a CONTIGUOUS substring?
 *
 * MENTAL MODEL: "contains a permutation of s1" means "contains a window of
 * length s1.length whose letter tally equals s1's tally". A permutation cares
 * about WHICH letters and HOW MANY, never their order — so a frequency tally
 * is a complete description of the thing you are looking for, and the window
 * size is fixed at s1.length.
 *
 * 🔗 THIS IS `findAnagrams` (LC438) ASKING A YES/NO QUESTION. LC438 collects
 * every start index; this one only needs to know whether at least one exists,
 * so it can return early. Recognising that two problems are the same scan with
 * a different return type is worth more than learning both — and it is exactly
 * the observation that lets you say "I have already solved this".
 *
 * ============================================================================
 * WHY A 26-SLOT ARRAY BEATS A MAP HERE
 * ============================================================================
 * The alphabet is bounded, so the tally is O(1) space either way — but a
 * fixed-length array can be compared slot-by-slot in a constant 26 steps with
 * no allocation, and it never needs the "delete the key when the count hits
 * zero" bookkeeping that a Map does. That deletion step is a classic bug
 * source: a Map entry holding 0 still counts toward `map.size`, so forgetting
 * to delete it silently breaks any check that reads the size.
 *
 * ⭐ THE MATCH-COUNT REFINEMENT (used below): rather than re-comparing all 26
 * slots per window, keep a running count of how many letters currently have
 * the right frequency. Each slide changes at most two letters, so the update
 * is O(1) and a window matches exactly when `matches === 26`. This turns
 * O(26n) into O(n) — the same constant-factor idea as Brian Kernighan's bit
 * trick: stop redoing work the previous step already established.
 *
 * DRY-RUN s1 = "ab", s2 = "eidbaooo":
 *   window "ei" → tallies differ
 *   window "id" → differ
 *   window "db" → differ ('d' is not in s1)
 *   window "ba" → tally {a:1, b:1} === s1's tally  → TRUE ✓
 *
 * Same run, tracking `matches` (starts at 24: every letter except a and b
 * already agrees at 0 vs 0):
 *   end  enters  leaves  effect                              matches
 *   0    e       -       e: 0→1, was right, now over          23
 *   1    i       -       i: 0→1, over                         22
 *   2    d       e       d over (21), e back to 0 (22)         22
 *   3    b       i       b: 0→1 now right (23), i fixed (24)   24
 *   4    a       d       a now right (25), d fixed (26)        26 → true
 *
 * Assumes lowercase a–z only.
 *
 * @example
 * checkInclusion("ab", "eidbaooo");  // true  ("ba" is a permutation of "ab")
 * checkInclusion("ab", "eidboaoo");  // false
 * checkInclusion("adc", "dcda");     // true  ("dca")
 * checkInclusion("abc", "ab");       // false — s1 cannot fit in s2
 *
 * Time:  O(n) where n = s2.length — each character enters and leaves once.
 * Space: O(1) — two fixed 26-slot tallies, regardless of input size.
 */
export function checkInclusion(s1: string, s2: string): boolean {
    if (s1.length > s2.length) return false;
    if (s1.length === 0) return true; // an empty string is trivially contained

    const A = 'a'.charCodeAt(0);
    const target = new Array<number>(26).fill(0);
    const window = new Array<number>(26).fill(0);

    for (const char of s1) {
        target[char.charCodeAt(0) - A]++;
    }

    // matches = how many of the 26 letters currently have exactly the right
    // count. Start by counting the letters that agree at zero-vs-zero.
    let matches = 0;
    for (let letter = 0; letter < 26; letter++) {
        if (window[letter] === target[letter]) matches++;
    }

    for (let end = 0; end < s2.length; end++) {
        // --- the character ENTERING the window ---
        const entering = s2.charCodeAt(end) - A;
        window[entering]++;
        if (window[entering] === target[entering]) {
            matches++;                                  // just became correct
        } else if (window[entering] === target[entering] + 1) {
            matches--;                                  // just overshot
        }

        // --- the character LEAVING, once the window is over-length ---
        if (end >= s1.length) {
            const leaving = s2.charCodeAt(end - s1.length) - A;
            window[leaving]--;
            if (window[leaving] === target[leaving]) {
                matches++;                              // just became correct
            } else if (window[leaving] === target[leaving] - 1) {
                matches--;                              // just fell short
            }
        }

        // All 26 letters agree → this window IS a permutation of s1.
        if (matches === 26) return true;
    }

    return false;
}

/**
 * ----------------------------------------------------------------------------
 * MAXIMUM NUMBER OF VOWELS IN A SUBSTRING OF GIVEN LENGTH (LeetCode 1456)
 * ----------------------------------------------------------------------------
 * PROBLEM: return the largest number of vowels (a, e, i, o, u) in any
 * substring of s with length exactly k.
 *
 * IDEA: same as max-sum-of-size-k, where each letter is worth 1 if it is a
 * vowel and 0 otherwise. Add the entering letter, subtract the leaving one.
 *
 * DRY RUN s = "abciiidef", k = 3
 *   first window "abc"                    vowels = 1    best = 1
 *   i=3: +i  -a   "bci"                   1
 *   i=4: +i  -b   "cii"                   2             best = 2
 *   i=5: +i  -c   "iii"                   3             best = 3
 *   i=6: +d  -i   "iid"                   2
 *   i=7: +e  -i   "ide"                   2
 *   i=8: +f  -i   "def"                   1
 *   answer 3
 *
 * @example
 * maxVowels("abciiidef", 3); // 3
 * maxVowels("leetcode", 3);  // 2 ("lee", "eet", "ode")
 * maxVowels("rhythms", 4);   // 0
 *
 * Time: O(n). Space: O(1).
 */
export function maxVowels(s: string, k: number): number {
    const isVowel = (char: string): boolean => 'aeiou'.includes(char);

    let count = 0;
    for (let i = 0; i < k && i < s.length; i++) {
        if (isVowel(s[i])) count++;
    }

    let best = count;
    for (let i = k; i < s.length; i++) {
        if (isVowel(s[i])) count++;      // entering
        if (isVowel(s[i - k])) count--;  // leaving
        best = Math.max(best, count);
    }

    return best;
}

/**
 * ----------------------------------------------------------------------------
 * CONTAINS DUPLICATE II (LeetCode 219)
 * ----------------------------------------------------------------------------
 * PROBLEM: return true if two DIFFERENT indices i and j have
 * nums[i] === nums[j] and |i - j| <= k.
 *
 * IDEA: "within k of each other" = "inside a window of the last k items".
 * Keep those k items in a Set. Before adding nums[i], check the Set.
 * After adding, if the Set holds more than k items, remove nums[i - k].
 *
 * Removing by VALUE is safe: we return as soon as a duplicate appears, so
 * every value in the Set is unique and stands for exactly one index.
 *
 * DRY RUN nums = [1,2,3,1,2,3], k = 2
 *   i  value  in set?  set after add   too big? remove   set
 *   0  1      no       {1}             no                {1}
 *   1  2      no       {1,2}           no                {1,2}
 *   2  3      no       {1,2,3}         yes, nums[0]=1    {2,3}
 *   3  1      no       {2,3,1}         yes, nums[1]=2    {3,1}
 *   4  2      no       {3,1,2}         yes, nums[2]=3    {1,2}
 *   5  3      no       {1,2,3}         yes, nums[3]=1    {2,3}
 *   answer false. Each pair of equal values is 3 apart, and 3 > k.
 *
 *   With nums = [1,2,3,1], k = 3: at i=3 the set is {1,2,3}, so 1 is
 *   found → true.
 *
 * @example
 * containsNearbyDuplicate([1,2,3,1], 3);     // true
 * containsNearbyDuplicate([1,0,1,1], 1);     // true  (indices 2 and 3)
 * containsNearbyDuplicate([1,2,3,1,2,3], 2); // false
 *
 * Time: O(n). Space: O(min(n, k)).
 */
export function containsNearbyDuplicate(nums: number[], k: number): boolean {
    const window = new Set<number>();

    for (let i = 0; i < nums.length; i++) {
        if (window.has(nums[i])) return true;

        window.add(nums[i]);
        if (window.size > k) {
            window.delete(nums[i - k]); // too far back to count
        }
    }

    return false;
}
