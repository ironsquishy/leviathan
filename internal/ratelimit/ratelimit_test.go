package ratelimit

import (
	"sync"
	"testing"
	"time"
)

// newTestLimiter returns a 3-per-minute limiter and a function that moves
// its clock forward.
func newTestLimiter() (*Limiter, func(time.Duration)) {
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	l := New(3, time.Minute)
	l.now = func() time.Time { return now }
	return l, func(d time.Duration) { now = now.Add(d) }
}

func TestLimiter(t *testing.T) {
	tests := []struct {
		name      string
		fails     int           // failures recorded for "a"
		advance   time.Duration // clock moves forward after the failures
		reset     bool          // call Reset("a") before checking
		key       string        // key passed to Allow
		wantOK    bool
		wantRetry time.Duration
	}{
		{name: "no failures", key: "a", wantOK: true},
		{name: "under the limit", fails: 2, key: "a", wantOK: true},
		{name: "at the limit", fails: 3, key: "a", wantOK: false, wantRetry: time.Minute},
		{name: "retry time counts down", fails: 3, advance: 20 * time.Second, key: "a", wantOK: false, wantRetry: 40 * time.Second},
		{name: "window ends", fails: 3, advance: time.Minute, key: "a", wantOK: true},
		{name: "reset clears the key", fails: 3, reset: true, key: "a", wantOK: true},
		{name: "keys are separate", fails: 3, key: "b", wantOK: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l, advance := newTestLimiter()
			for range tc.fails {
				l.Fail("a")
			}
			advance(tc.advance)
			if tc.reset {
				l.Reset("a")
			}

			ok, retry := l.Allow(tc.key)

			if ok != tc.wantOK || retry != tc.wantRetry {
				t.Fatalf("Allow = (%v, %v), want (%v, %v)", ok, retry, tc.wantOK, tc.wantRetry)
			}
		})
	}
}

func TestFailStartsNewWindow(t *testing.T) {
	l, advance := newTestLimiter()
	l.Fail("a")
	l.Fail("a")
	advance(time.Minute) // old window over: the next failure starts at 1
	l.Fail("a")

	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("old failures still counted after the window ended")
	}
}

func TestPrune(t *testing.T) {
	l, advance := newTestLimiter()
	l.Fail("old")
	advance(time.Minute)
	l.Fail("new")

	if _, found := l.hits["old"]; found {
		t.Fatal("expired key was not removed")
	}
}

// Run with -race: many goroutines hitting one Limiter must not race.
func TestConcurrentUse(t *testing.T) {
	l := New(1000, time.Minute)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			l.Fail("a")
			l.Allow("a")
		})
	}
	wg.Wait()

	if got := l.hits["a"].count; got != 50 {
		t.Fatalf("count = %d, want 50", got)
	}
}

func TestTake(t *testing.T) {
	now := time.Unix(0, 0)
	l := New(2, time.Minute)
	l.now = func() time.Time { return now }

	// Two tries, then none until the window ends.
	for i, want := range []bool{true, true, false, false} {
		if got := l.Take("a"); got != want {
			t.Fatalf("take %d = %v, want %v", i+1, got, want)
		}
	}
	if !l.Take("b") {
		t.Error("another key was blocked too")
	}

	now = now.Add(time.Minute)
	if !l.Take("a") {
		t.Error("still blocked after the window")
	}

	l.Take("a")
	l.Reset("a")
	if !l.Take("a") {
		t.Error("still blocked after Reset")
	}
}
