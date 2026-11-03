package design

import "testing"

func TestLRUCacheEviction(t *testing.T) {
	c := NewLRUCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	if got := c.Get(1); got != 1 { // this READ promotes key 1
		t.Errorf("Get(1) = %d, want 1", got)
	}
	c.Put(3, 3) // capacity reached: key 2 is now least recently used
	if got := c.Get(2); got != -1 {
		t.Errorf("Get(2) = %d, want -1 (evicted)", got)
	}
	c.Put(4, 4) // evicts key 1
	if got := c.Get(1); got != -1 {
		t.Errorf("Get(1) = %d, want -1 (evicted)", got)
	}
	if got := c.Get(3); got != 3 {
		t.Errorf("Get(3) = %d, want 3", got)
	}
	if got := c.Get(4); got != 4 {
		t.Errorf("Get(4) = %d, want 4", got)
	}
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
}

func TestLRUCacheGetCountsAsUse(t *testing.T) {
	// Without promotion on read, key 1 would be evicted here instead of key 2.
	c := NewLRUCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Get(1)
	c.Put(3, 3)
	if got := c.Get(1); got != 1 {
		t.Errorf("Get(1) = %d — a read must count as a use", got)
	}
}

func TestLRUCacheUpdateExisting(t *testing.T) {
	c := NewLRUCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(1, 10) // update must not grow the cache or evict anything
	if got := c.Get(1); got != 10 {
		t.Errorf("Get(1) = %d, want 10", got)
	}
	if got := c.Get(2); got != 2 {
		t.Errorf("Get(2) = %d, want 2 — update should not have evicted it", got)
	}
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
}

func TestLRUCacheCapacityOne(t *testing.T) {
	c := NewLRUCache(1)
	c.Put(1, 1)
	c.Put(2, 2)
	if got := c.Get(1); got != -1 {
		t.Errorf("Get(1) = %d, want -1", got)
	}
	if got := c.Get(2); got != 2 {
		t.Errorf("Get(2) = %d, want 2", got)
	}
}

func TestLRUCacheZeroCapacity(t *testing.T) {
	// Must not panic by unlinking a sentinel.
	c := NewLRUCache(0)
	c.Put(1, 1)
	if got := c.Get(1); got != -1 {
		t.Errorf("Get(1) = %d, want -1", got)
	}
}

func TestTimeMap(t *testing.T) {
	m := NewTimeMap()
	m.Set("foo", "bar", 1)

	if got := m.Get("foo", 1); got != "bar" {
		t.Errorf("Get(foo,1) = %q, want bar", got)
	}
	if got := m.Get("foo", 3); got != "bar" { // newest version at or before 3
		t.Errorf("Get(foo,3) = %q, want bar", got)
	}
	m.Set("foo", "bar2", 4)
	if got := m.Get("foo", 4); got != "bar2" {
		t.Errorf("Get(foo,4) = %q, want bar2", got)
	}
	if got := m.Get("foo", 5); got != "bar2" {
		t.Errorf("Get(foo,5) = %q, want bar2", got)
	}
	if got := m.Get("foo", 3); got != "bar" { // an older query still sees the old value
		t.Errorf("Get(foo,3) = %q, want bar", got)
	}
	if got := m.Get("foo", 0); got != "" { // before every version
		t.Errorf("Get(foo,0) = %q, want empty", got)
	}
	if got := m.Get("missing", 1); got != "" {
		t.Errorf("Get(missing,1) = %q, want empty", got)
	}
}

// ---------------------------------------------------------------------------
// PARITY BLOCK tests — mirrored from the JavaScript side.
// ---------------------------------------------------------------------------

func TestLogger(t *testing.T) {
	l := NewLogger()

	if !l.ShouldPrintMessage(1, "foo") {
		t.Error("first sighting of a message must print")
	}
	if !l.ShouldPrintMessage(2, "bar") {
		t.Error("a different message must print")
	}
	if l.ShouldPrintMessage(3, "foo") {
		t.Error("foo again at t=3 is inside the 10-unit window")
	}
	if l.ShouldPrintMessage(8, "bar") {
		t.Error("bar again at t=8 is inside the window")
	}
	if l.ShouldPrintMessage(10, "foo") {
		t.Error("t=10 is only 9 units after t=1 — still suppressed")
	}
	if !l.ShouldPrintMessage(11, "foo") {
		t.Error("t=11 is exactly 10 units after t=1 — must print")
	}
}

// A suppressed message must not push its own window forward, or a message
// logged every 9 units would be silenced forever.
func TestLoggerSuppressedMessageDoesNotExtendWindow(t *testing.T) {
	l := NewLogger()

	if !l.ShouldPrintMessage(0, "x") {
		t.Fatal("first print failed")
	}
	// Suppressed attempts at 5 and 9 must not move the stamp off 0.
	l.ShouldPrintMessage(5, "x")
	l.ShouldPrintMessage(9, "x")

	if !l.ShouldPrintMessage(10, "x") {
		t.Error("t=10 is 10 units after the last PRINT (t=0) — must print")
	}
}

// Timestamp 0 is a real timestamp, not "never seen".
func TestLoggerHandlesTimestampZero(t *testing.T) {
	l := NewLogger()
	if !l.ShouldPrintMessage(0, "zero") {
		t.Error("a message first logged at t=0 must print")
	}
	if l.ShouldPrintMessage(1, "zero") {
		t.Error("t=1 is inside the window from t=0 — a one-value map read " +
			"would wrongly treat t=0 as 'never seen'")
	}
}

func TestUndergroundSystem(t *testing.T) {
	u := NewUndergroundSystem()

	u.CheckIn(45, "Leyton", 3)
	u.CheckIn(32, "Paradise", 8)
	u.CheckOut(45, "Waterloo", 15)  // Leyton -> Waterloo, 12
	u.CheckOut(32, "Cambridge", 22) // Paradise -> Cambridge, 14

	if got := u.GetAverageTime("Leyton", "Waterloo"); got != 12 {
		t.Errorf("Leyton->Waterloo = %v, want 12", got)
	}
	if got := u.GetAverageTime("Paradise", "Cambridge"); got != 14 {
		t.Errorf("Paradise->Cambridge = %v, want 14", got)
	}

	// A second journey on the same route averages with the first.
	u.CheckIn(10, "Leyton", 24)
	u.CheckOut(10, "Waterloo", 38) // 14, so the mean of {12, 14} is 13
	if got := u.GetAverageTime("Leyton", "Waterloo"); got != 13 {
		t.Errorf("Leyton->Waterloo after two journeys = %v, want 13", got)
	}
}

// The average must be fractional where the durations do not divide evenly —
// integer division would truncate 12.5 to 12.
func TestUndergroundSystemAverageIsNotTruncated(t *testing.T) {
	u := NewUndergroundSystem()

	u.CheckIn(1, "A", 0)
	u.CheckOut(1, "B", 12)
	u.CheckIn(2, "A", 0)
	u.CheckOut(2, "B", 13)

	if got := u.GetAverageTime("A", "B"); got != 12.5 {
		t.Errorf("average = %v, want 12.5", got)
	}
}

func TestUndergroundSystemUnknownRouteAndCheckout(t *testing.T) {
	u := NewUndergroundSystem()

	if got := u.GetAverageTime("Nowhere", "Elsewhere"); got != 0 {
		t.Errorf("unknown route = %v, want 0", got)
	}

	// A check-out with no check-in must be ignored, not panic.
	u.CheckOut(99, "Ghost", 5)
	if got := u.GetAverageTime("", "Ghost"); got != 0 {
		t.Errorf("orphan check-out recorded a journey: %v", got)
	}
}

// Station names containing the separator a string key would use must not
// collide — the struct key makes this impossible.
func TestUndergroundSystemStationNamesCannotCollide(t *testing.T) {
	u := NewUndergroundSystem()

	u.CheckIn(1, "A-B", 0)
	u.CheckOut(1, "C", 10) // route ("A-B", "C")
	u.CheckIn(2, "A", 0)
	u.CheckOut(2, "B-C", 20) // route ("A", "B-C") — same "A-B-C" as a string

	if got := u.GetAverageTime("A-B", "C"); got != 10 {
		t.Errorf("(A-B -> C) = %v, want 10", got)
	}
	if got := u.GetAverageTime("A", "B-C"); got != 20 {
		t.Errorf("(A -> B-C) = %v, want 20 — the two routes must stay distinct", got)
	}
}
