package testkit

import (
	"sync"
	"testing"
	"time"
)

func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: want a panic", name)
		}
	}()
	f()
}

// fired reports whether a value is waiting on ch, and takes it.
func fired(ch <-chan time.Time) (time.Time, bool) {
	select {
	case v := <-ch:
		return v, true
	default:
		return time.Time{}, false
	}
}

func TestFakeClockStartAndAdvance(t *testing.T) {
	c := NewFakeClock(time.Time{})
	if got := c.Now(); !got.Equal(DefaultStart()) {
		t.Fatalf("Now() = %v, want the default start %v", got, DefaultStart())
	}
	c.Advance(90 * time.Minute)
	if got, want := c.Now(), DefaultStart().Add(90*time.Minute); !got.Equal(want) {
		t.Errorf("Now() after Advance = %v, want %v", got, want)
	}
	start := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	if got := NewFakeClock(start).Now(); !got.Equal(start) {
		t.Errorf("Now() = %v, want the given start %v", got, start)
	}
	mustPanic(t, "negative advance", func() { c.Advance(-time.Second) })
}

func TestFakeClockTimer(t *testing.T) {
	c := NewFakeClock(time.Time{})
	start := c.Now()
	tm := c.NewTimer(10 * time.Second)
	if c.Pending() != 1 {
		t.Fatalf("Pending() = %d, want 1", c.Pending())
	}

	c.Advance(9 * time.Second)
	if _, ok := fired(tm.C()); ok {
		t.Fatal("the timer fired a second early")
	}
	c.Advance(time.Second)
	got, ok := fired(tm.C())
	if !ok {
		t.Fatal("the timer did not fire at its deadline")
	}
	if want := start.Add(10 * time.Second); !got.Equal(want) {
		t.Errorf("the timer delivered %v, want its due time %v", got, want)
	}
	if c.Pending() != 0 {
		t.Errorf("Pending() = %d after the timer fired, want 0", c.Pending())
	}
	if tm.Stop() {
		t.Error("Stop() on a fired timer must report false")
	}

	// Reset re-arms a fired timer; it reports that it was not active.
	if tm.Reset(5 * time.Second) {
		t.Error("Reset() on a fired timer must report false")
	}
	c.Advance(4 * time.Second)
	if _, ok := fired(tm.C()); ok {
		t.Fatal("the reset timer fired early")
	}
	if !tm.Reset(2 * time.Second) {
		t.Error("Reset() on an active timer must report true")
	}
	c.Advance(2 * time.Second)
	if _, ok := fired(tm.C()); !ok {
		t.Fatal("the timer did not fire after the second Reset")
	}
}

func TestFakeClockTimerStop(t *testing.T) {
	c := NewFakeClock(time.Time{})
	tm := c.NewTimer(time.Second)
	if !tm.Stop() {
		t.Error("Stop() on an active timer must report true")
	}
	if c.Pending() != 0 {
		t.Errorf("Pending() = %d after Stop, want 0", c.Pending())
	}
	c.Advance(time.Minute)
	if _, ok := fired(tm.C()); ok {
		t.Error("a stopped timer fired")
	}
}

func TestFakeClockStopDiscardsAWaitingValue(t *testing.T) {
	c := NewFakeClock(time.Time{})
	tm := c.NewTimer(time.Second)
	c.Advance(time.Second) // fired, value not read
	tm.Stop()
	if _, ok := fired(tm.C()); ok {
		t.Error("Stop() must leave no stale value in the channel")
	}
}

func TestFakeClockTimerWithNoDelayFiresAtOnce(t *testing.T) {
	c := NewFakeClock(time.Time{})
	for _, d := range []time.Duration{0, -time.Second} {
		tm := c.NewTimer(d)
		if _, ok := fired(tm.C()); !ok {
			t.Errorf("NewTimer(%v) did not fire at once", d)
		}
		if c.Pending() != 0 {
			t.Errorf("Pending() = %d after NewTimer(%v), want 0", c.Pending(), d)
		}
	}
}

func TestFakeClockFiresInDeadlineOrder(t *testing.T) {
	c := NewFakeClock(time.Time{})
	start := c.Now()
	three := c.NewTimer(3 * time.Second)
	one := c.NewTimer(time.Second)
	two := c.NewTimer(2 * time.Second)
	c.Advance(5 * time.Second)
	for _, tt := range []struct {
		name string
		ch   <-chan time.Time
		at   time.Duration
	}{
		{"one", one.C(), time.Second},
		{"two", two.C(), 2 * time.Second},
		{"three", three.C(), 3 * time.Second},
	} {
		got, ok := fired(tt.ch)
		if !ok || !got.Equal(start.Add(tt.at)) {
			t.Errorf("timer %s delivered %v, %v; want its own due time %v", tt.name, got, ok, start.Add(tt.at))
		}
	}
	if got, want := c.Now(), start.Add(5*time.Second); !got.Equal(want) {
		t.Errorf("Now() = %v, want %v", got, want)
	}
}

func TestFakeClockTicker(t *testing.T) {
	c := NewFakeClock(time.Time{})
	start := c.Now()
	tk := c.NewTicker(2 * time.Second)

	c.Advance(time.Second)
	if _, ok := fired(tk.C()); ok {
		t.Fatal("the ticker ticked early")
	}
	c.Advance(time.Second)
	if got, ok := fired(tk.C()); !ok || !got.Equal(start.Add(2*time.Second)) {
		t.Fatalf("first tick = %v, %v; want %v", got, ok, start.Add(2*time.Second))
	}
	c.Advance(2 * time.Second)
	if got, ok := fired(tk.C()); !ok || !got.Equal(start.Add(4*time.Second)) {
		t.Fatalf("second tick = %v, %v; want %v", got, ok, start.Add(4*time.Second))
	}

	// Over several periods an unread ticker keeps one tick, the first due.
	c.Advance(10 * time.Second)
	if got, ok := fired(tk.C()); !ok || !got.Equal(start.Add(6*time.Second)) {
		t.Fatalf("tick after a long advance = %v, %v; want %v", got, ok, start.Add(6*time.Second))
	}
	if _, ok := fired(tk.C()); ok {
		t.Error("an unread ticker must not queue more than one tick")
	}

	tk.Stop()
	if c.Pending() != 0 {
		t.Errorf("Pending() = %d after Stop, want 0", c.Pending())
	}
	c.Advance(time.Minute)
	if _, ok := fired(tk.C()); ok {
		t.Error("a stopped ticker ticked")
	}
}

func TestFakeClockTickerReset(t *testing.T) {
	c := NewFakeClock(time.Time{})
	tk := c.NewTicker(10 * time.Second)
	c.Advance(4 * time.Second)
	tk.Reset(3 * time.Second)
	c.Advance(2 * time.Second)
	if _, ok := fired(tk.C()); ok {
		t.Fatal("the reset ticker ticked before its new interval")
	}
	c.Advance(time.Second)
	if _, ok := fired(tk.C()); !ok {
		t.Fatal("the reset ticker did not tick after its new interval")
	}
	mustPanic(t, "ticker Reset(0)", func() { tk.Reset(0) })
	mustPanic(t, "NewTicker(0)", func() { c.NewTicker(0) })
	tk.Stop()
}

func TestFakeClockWakesAGoroutine(t *testing.T) {
	c := NewFakeClock(time.Time{})
	tm := c.NewTimer(time.Second)
	done := make(chan time.Time, 1)
	go func() { done <- <-tm.C() }()
	c.Advance(time.Second)
	select {
	case got := <-done:
		if want := DefaultStart().Add(time.Second); !got.Equal(want) {
			t.Errorf("the waiter saw %v, want %v", got, want)
		}
	case <-time.After(Wait):
		t.Fatal("the goroutine waiting on the timer was not woken")
	}
}

func TestFakeClockConcurrentUse(t *testing.T) {
	c := NewFakeClock(time.Time{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				tm := c.NewTimer(time.Duration(j+1) * time.Millisecond)
				_ = c.Now()
				_ = c.Pending()
				c.Advance(time.Millisecond)
				tm.Stop()
			}
		}()
	}
	wg.Wait()
}
