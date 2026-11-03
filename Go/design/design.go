// Package design covers "implement a data structure" interview questions.
//
// PATTERN         Composition — pick two structures whose weaknesses cancel.
// WHEN TO USE     "design an X with O(1) …", LRU/LFU caches, time-keyed stores.
//
// THE RECURRING MOVE: no single structure gives you everything.
//   - a map gives O(1) lookup but no order
//   - a linked list gives O(1) reordering but no lookup
//   - a sorted slice gives O(log n) search but O(n) insertion
//
// Combine them and state which structure supplies which guarantee. That
// sentence is what the question is actually testing.
package design

import "sort"

// ---------------------------------------------------------------------------
// LRU Cache (LC146)
// ---------------------------------------------------------------------------

// lruNode is a doubly linked list node. Doubly linked, not singly, because
// eviction and promotion must UNLINK a node in O(1) — which requires knowing
// its predecessor without walking the list.
type lruNode struct {
	key, val   int
	prev, next *lruNode
}

// LRUCache gives O(1) Get and Put.
//
// THE COMBINATION:
//   - map[int]*lruNode  — find any entry in O(1)
//   - doubly linked list — maintain recency order in O(1)
//
// Order is front = most recently used, back = next to evict. Two sentinel nodes
// (head/tail) mean no branch ever has to ask "am I at the boundary?", which is
// where hand-rolled linked lists usually break.
type LRUCache struct {
	capacity   int
	items      map[int]*lruNode
	head, tail *lruNode // sentinels, never hold real data
}

func NewLRUCache(capacity int) *LRUCache {
	head, tail := &lruNode{}, &lruNode{}
	head.next, tail.prev = tail, head
	return &LRUCache{
		capacity: capacity,
		items:    make(map[int]*lruNode, capacity),
		head:     head,
		tail:     tail,
	}
}

func (c *LRUCache) unlink(n *lruNode) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache) pushFront(n *lruNode) {
	n.next = c.head.next
	n.prev = c.head
	c.head.next.prev = n
	c.head.next = n
}

// Get returns the value and promotes the entry to most-recently-used, or -1.
//
// THE DETAIL PEOPLE MISS: a READ counts as a use. Forgetting to promote here
// makes the cache least-recently-WRITTEN, which is a different policy.
func (c *LRUCache) Get(key int) int {
	n, ok := c.items[key]
	if !ok {
		return -1
	}
	c.unlink(n)
	c.pushFront(n)
	return n.val
}

// Put inserts or updates, evicting the least recently used entry if full.
func (c *LRUCache) Put(key, val int) {
	if c.capacity <= 0 {
		return
	}
	if n, ok := c.items[key]; ok { // update in place, then promote
		n.val = val
		c.unlink(n)
		c.pushFront(n)
		return
	}
	if len(c.items) == c.capacity {
		lru := c.tail.prev // the node just before the tail sentinel
		c.unlink(lru)
		delete(c.items, lru.key) // this is why the node stores its own key
	}
	n := &lruNode{key: key, val: val}
	c.items[key] = n
	c.pushFront(n)
}

// Len reports how many entries are cached — handy for tests.
func (c *LRUCache) Len() int { return len(c.items) }

// ---------------------------------------------------------------------------
// Time Based Key-Value Store (LC981)
// ---------------------------------------------------------------------------

type stamped struct {
	time int
	val  string
}

// TimeMap stores versioned values and retrieves the newest one at or before a
// given timestamp.
//
// THE OBSERVATION THAT PICKS THE STRUCTURE: timestamps arrive in increasing
// order, so each key's slice is ALREADY sorted — no sorting needed, and the
// lookup is a binary search. Set is O(1), Get is O(log n).
//
// This is the Hash Map and Binary Search patterns composed: the map narrows to
// one key's history, the binary search finds the version inside it.
type TimeMap struct {
	store map[string][]stamped
}

func NewTimeMap() *TimeMap {
	return &TimeMap{store: make(map[string][]stamped)}
}

func (m *TimeMap) Set(key, value string, timestamp int) {
	m.store[key] = append(m.store[key], stamped{time: timestamp, val: value})
}

// Get returns the value with the largest time <= timestamp, or "".
//
// sort.Search is Go's built-in binary search: it returns the smallest index
// where the predicate first becomes true. Asking for the first entry STRICTLY
// AFTER timestamp and stepping back one gives the newest valid version.
func (m *TimeMap) Get(key string, timestamp int) string {
	history := m.store[key]
	i := sort.Search(len(history), func(i int) bool {
		return history[i].time > timestamp
	})
	if i == 0 {
		return "" // every version is newer than the query
	}
	return history[i-1].val
}

// ---------------------------------------------------------------------------
// PARITY BLOCK — mirrored from the JavaScript side, where these live in
// HashMap/hashMapPatterns.ts alongside LRUCache.
// ---------------------------------------------------------------------------

// Logger rate-limits identical messages to at most one every 10 time units
// (LC359). O(1) per call. JS: Logger (in the HashMap folder).
//
// THE STATE IS ONE MAP: message -> the timestamp it was last allowed through.
// A message prints when it has never been seen, or when the window has fully
// elapsed. Updating the stamp ONLY on a successful print is what makes the
// window slide from the last PRINT rather than from the last attempt — a
// suppressed message must not extend its own silence.
//
// GO NOTE — the two-value read `last, seen := l.lastPrinted[message]` is
// required, not stylistic. A one-value read of a missing key returns 0, which
// is a legitimate timestamp, so a message first logged at t=0 would be
// indistinguishable from one never logged at all.
type Logger struct {
	lastPrinted map[string]int
}

// NewLogger returns an empty Logger.
func NewLogger() *Logger {
	return &Logger{lastPrinted: map[string]int{}}
}

// ShouldPrintMessage reports whether the message may print now, recording the
// timestamp when it may.
func (l *Logger) ShouldPrintMessage(timestamp int, message string) bool {
	last, seen := l.lastPrinted[message] // ", seen" is mandatory — see GO NOTE

	if !seen || timestamp-last >= 10 {
		l.lastPrinted[message] = timestamp // stamp only on a real print
		return true
	}
	return false
}

// UndergroundSystem tracks average travel times between stations (LC1244).
// O(1) per operation. JS: UndergroundSystem (in the HashMap folder).
//
// ⭐ TWO MAPS WITH DIFFERENT LIFETIMES, which is the design insight:
//
//	checkIns — TRANSIENT: one entry per passenger currently travelling,
//	           deleted on check-out. Bounded by passengers in transit.
//	journeys — CUMULATIVE: one entry per (start, end) route, holding a running
//	           total and a count. Never deleted.
//
// Storing a running total plus a count, rather than every individual duration,
// is what makes GetAverageTime O(1) and O(1)-space per route. Keeping the raw
// times would be O(journeys) space for no benefit — the question only ever
// asks for the mean.
//
// GO NOTE — the route key is a struct, not a formatted string. Go allows any
// COMPARABLE type as a map key, and a struct of two strings is comparable, so
// `map[route]stats` works directly. The JS twin must build a "start-end"
// string because JS object keys are strings — and that has a real bug: a
// station legitimately containing the separator ("King-s Cross") could collide
// with a different pair. The struct key cannot collide, which is a genuine
// advantage rather than just a style difference.
type UndergroundSystem struct {
	checkIns map[int]checkIn // transient: passengers mid-journey
	journeys map[route]stats // cumulative: per-route running totals
}

type checkIn struct {
	station string
	time    int
}

type route struct {
	start, end string // a comparable struct key — see GO NOTE
}

type stats struct {
	totalTime int
	count     int
}

// NewUndergroundSystem returns an empty system.
func NewUndergroundSystem() *UndergroundSystem {
	return &UndergroundSystem{
		checkIns: map[int]checkIn{},
		journeys: map[route]stats{},
	}
}

// CheckIn records that passenger id entered stationName at time t.
func (u *UndergroundSystem) CheckIn(id int, stationName string, t int) {
	u.checkIns[id] = checkIn{station: stationName, time: t}
}

// CheckOut completes passenger id's journey at stationName and time t, folding
// its duration into that route's running total. A check-out with no matching
// check-in is ignored rather than panicking.
func (u *UndergroundSystem) CheckOut(id int, stationName string, t int) {
	entry, ok := u.checkIns[id]
	if !ok {
		return // no matching check-in; nothing to record
	}

	key := route{start: entry.station, end: stationName}
	s := u.journeys[key] // zero value is a valid empty stats
	s.totalTime += t - entry.time
	s.count++
	u.journeys[key] = s

	delete(u.checkIns, id) // the passenger is no longer in transit
}

// GetAverageTime returns the mean travel time for the route, or 0 if no
// journey has completed on it.
func (u *UndergroundSystem) GetAverageTime(startStation, endStation string) float64 {
	s, ok := u.journeys[route{start: startStation, end: endStation}]
	if !ok || s.count == 0 {
		return 0
	}
	// float64 on BOTH operands — integer division would truncate the mean.
	return float64(s.totalTime) / float64(s.count)
}
