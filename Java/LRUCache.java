import java.util.*;

/**
 * ============================================================================
 * LRU CACHE (LeetCode 146)
 * ============================================================================
 *
 * PROBLEM STATEMENT:
 * Design a cache with fixed `capacity` supporting get(key) and put(key,
 * value) in O(1) each. When the cache is full, evict the Least Recently
 * Used entry before inserting a new one. Accessing a key via get OR put
 * counts as "using" it (moves it to most-recently-used).
 *
 * PATTERN:
 * - **HashMap + Doubly Linked List**: the HashMap gives O(1) lookup of a
 *   key's node; the doubly linked list gives O(1) reordering (move-to-front)
 *   and O(1) eviction (remove-from-back) — an array or singly linked list
 *   can't do both of those in O(1). Two dummy sentinel nodes (head/tail)
 *   eliminate null-checks when inserting/removing at the boundaries.
 *
 * WHEN TO USE:
 * - Any "O(1) get + O(1) insert/update + O(1) evict-the-oldest/least-used"
 *   requirement → HashMap-of-pointers + intrusive doubly linked list. The
 *   general recipe: HashMap gives you WHERE something is; the linked list
 *   gives you ORDER and lets you move/remove without shifting anything.
 *
 * REAL-WORLD ANALOGIES:
 * - Browser tab / OS page cache eviction policy.
 * - CPU cache lines, database buffer pool eviction (e.g. Postgres shared_buffers).
 * - "Recently used files" list in an editor — most-recent stays at the top,
 *   old entries fall off the end.
 *
 * COMPLEXITY:
 *   Time:  O(1) for both get() and put() — map lookup + fixed pointer rewiring.
 *   Space: O(capacity) — one HashMap entry + one Node per cached key.
 *
 * DRY-RUN on capacity=2:
 *   put(1,1): list = [1] (MRU..LRU), map={1}
 *   put(2,2): list = [2,1], map={1,2}
 *   get(1)->1: move 1 to front → list = [1,2]
 *   put(3,3): cache full (size==2) → evict tail.prev (=2) → list = [3,1], map={1,3}
 *   get(2)->-1: 2 was evicted, not in map
 * ============================================================================
 */
class LRUCache {
    // Intrusive node: lives directly in the doubly linked list AND is the
    // value stored in the HashMap, so map.get(key) hands us a splice-ready node.
    private class Node {
        int key, value;
        Node prev, next;
        Node(int key, int value) {
            this.key = key;
            this.value = value;
        }
    }

    private final int capacity;
    private final Map<Integer, Node> map; // key -> Node, for O(1) lookup
    private final Node head; // dummy sentinel; head.next = most recently used real node
    private final Node tail; // dummy sentinel; tail.prev = least recently used real node

    public LRUCache(int capacity) {
        this.capacity = capacity;
        this.map = new HashMap<>();
        head = new Node(0, 0);
        tail = new Node(0, 0);
        head.next = tail; // wire sentinels to each other so the list is never truly "empty"
        tail.prev = head; // (no null-checks needed at either end)
    }

    public int get(int key) {
        if (!map.containsKey(key)) return -1;
        Node node = map.get(key);
        // Reading counts as "use" — promote this node to most-recently-used.
        remove(node);
        insertAtFront(node);
        return node.value;
    }

    public void put(int key, int value) {
        if (map.containsKey(key)) {
            // Key exists: update value and promote it, same as a "use".
            Node existing = map.get(key);
            existing.value = value;
            remove(existing);
            insertAtFront(existing);
            return;
        }

        if (map.size() == capacity) {
            // Cache full: evict the LRU node, which by invariant sits right
            // before the tail sentinel.
            Node lru = tail.prev;
            remove(lru);
            map.remove(lru.key);
        }

        Node node = new Node(key, value);
        map.put(key, node);
        insertAtFront(node); // brand new entry is, by definition, the most recently used
    }

    // Splice a node out of the list. Safe on ANY node (including one
    // adjacent to a sentinel) because sentinels are always present.
    private void remove(Node node) {
        node.prev.next = node.next;
        node.next.prev = node.prev;
    }

    // Insert a (detached) node immediately after head — the MRU slot.
    //
    // ── VISUALIZATION ───────────────────────────────────────────────────────
    //
    // PRECONDITION: `node` is detached — either brand new, or just handed to
    // remove(). Nothing in the list points at it yet.
    //
    // BEFORE   (A = current MRU, B = next, tail.prev = LRU)
    //
    //               next         next         next
    //        head ────────► A ────────► B ────────► tail
    //        head ◄──────── A ◄──────── B ◄──────── tail
    //               prev         prev         prev
    //
    //               X          ← floating; prev/next are stale, nobody links it
    //
    // THE FOUR POINTER WRITES
    //
    //   (1) node.next = head.next;   X.next ──► A        X learns its successor
    //   (2) node.prev = head;        X.prev ──► head     X learns its predecessor
    //   (3) head.next.prev = node;   A.prev ──► X        old MRU looks back at X
    //   (4) head.next = node;        head.next ──► X     head looks forward at X
    //
    // AFTER
    //
    //               next         next         next         next
    //        head ────────► X ────────► A ────────► B ────────► tail
    //        head ◄──────── X ◄──────── A ◄──────── B ◄──────── tail
    //               prev         prev         prev         prev
    //             ▲ MRU end                            LRU end ▲
    //             (get/put promote here)          (put evicts from here)
    //
    // ORDERING TRAP:
    //   Step (3) dereferences `head.next`, which must STILL be A. Run (4)
    //   first and `head.next` is already X, so (3) collapses into X.prev = X
    //   while A.prev keeps pointing at head. The forward chain still reads
    //   head → X → A and looks healthy, but the backward chain skips X — and
    //   because remove() splices via node.prev/node.next, a later remove(X)
    //   would no-op and leave X wedged in the list forever.
    //   Rule of thumb: write the NEW node's pointers first, then re-aim the
    //   OLD neighbours, and touch the pointer you are READING FROM last.
    //
    // WHY SENTINELS MAKE THIS BRANCHLESS:
    //   `head` always exists, so step (3) never null-checks. On an empty
    //   cache head.next == tail, and the same four lines yield
    //   head ⇄ X ⇄ tail. No special case for "first insert".
    //
    // COST: 4 writes, no traversal, no shifting → O(1).
    // ────────────────────────────────────────────────────────────────────────
    private void insertAtFront(Node node) {
        node.next = head.next;
        node.prev = head;
        head.next.prev = node;
        head.next = node;
    }
}
