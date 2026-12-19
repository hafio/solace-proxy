// Package testkit holds the test doubles and helpers shared by the tests of
// every package: a fake clock, a recording model.Recorder and loopback socket
// helpers. It is imported by test files only and imports only internal/model
// (design 11).
package testkit

import (
	"sync"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// DefaultStart is the time a FakeClock starts at when NewFakeClock gets the
// zero time. It is a fixed instant so that tests and golden output do not
// depend on the date they run on.
func DefaultStart() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

// FakeClock is a model.Clock that only moves when the test calls Advance.
// Timers and tickers fire during Advance, in the order of their deadlines,
// each seeing the time it was due at. It is safe for concurrent use.
//
// Like the standard library, a timer's channel holds one value: a ticker
// that is not read while the clock advances over several periods keeps one
// tick and drops the others.
type FakeClock struct {
	mu      sync.Mutex
	now     time.Time
	entries []*entry // active timers and tickers, in creation order
}

type entry struct {
	ch     chan time.Time
	when   time.Time
	period time.Duration // zero for a timer
	active bool
}

var _ model.Clock = (*FakeClock)(nil)

// NewFakeClock returns a clock set to start; the zero time means DefaultStart.
func NewFakeClock(start time.Time) *FakeClock {
	if start.IsZero() {
		start = DefaultStart()
	}
	return &FakeClock{now: start}
}

// Now returns the fake time.
func (c *FakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// NewTimer creates a timer that fires when the clock has advanced by d. A
// timer with d <= 0 has fired already.
func (c *FakeClock) NewTimer(d time.Duration) model.Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := &entry{ch: make(chan time.Time, 1)}
	c.arm(e, d, 0)
	return &fakeTimer{c: c, e: e}
}

// NewTicker creates a ticker that fires every d of fake time. It panics for
// d <= 0, as time.NewTicker does.
func (c *FakeClock) NewTicker(d time.Duration) model.Ticker {
	if d <= 0 {
		panic("testkit: non-positive ticker interval")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := &entry{ch: make(chan time.Time, 1)}
	c.arm(e, d, d)
	return &fakeTicker{c: c, e: e}
}

// Advance moves the clock forward by d and fires every timer and ticker that
// falls due on the way, earliest first. It panics for d < 0.
func (c *FakeClock) Advance(d time.Duration) {
	if d < 0 {
		panic("testkit: negative advance")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	target := c.now.Add(d)
	for {
		e := c.nextDue(target)
		if e == nil {
			break
		}
		c.now = e.when
		c.fire(e)
	}
	c.now = target
}

// Pending returns the number of active timers and tickers, so a test can wait
// for a goroutine to have armed its timer before it advances the clock.
func (c *FakeClock) Pending() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// arm schedules e d from now, as a ticker when period > 0. A non-positive d
// fires at once. The caller holds the lock.
func (c *FakeClock) arm(e *entry, d, period time.Duration) {
	e.period = period
	e.when = c.now.Add(d)
	e.active = true
	c.entries = append(c.entries, e)
	if d <= 0 {
		c.fire(e)
	}
}

// disarm removes e from the active entries and reports whether it was
// active. The caller holds the lock.
func (c *FakeClock) disarm(e *entry) bool {
	was := e.active
	e.active = false
	for i, x := range c.entries {
		if x == e {
			c.entries = append(c.entries[:i], c.entries[i+1:]...)
			break
		}
	}
	return was
}

// nextDue returns the active entry with the earliest deadline at or before
// target; the earlier created wins a tie. The caller holds the lock.
func (c *FakeClock) nextDue(target time.Time) *entry {
	var best *entry
	for _, e := range c.entries {
		if e.when.After(target) {
			continue
		}
		if best == nil || e.when.Before(best.when) {
			best = e
		}
	}
	return best
}

// fire delivers the current time to e, without blocking, and re-arms a
// ticker or retires a timer. The caller holds the lock.
func (c *FakeClock) fire(e *entry) {
	select {
	case e.ch <- c.now:
	default:
	}
	if e.period > 0 {
		e.when = e.when.Add(e.period)
		return
	}
	c.disarm(e)
}

// drain discards a value waiting in the channel, so that Stop and Reset leave
// no stale tick behind (the semantics of timers since Go 1.23).
func drain(ch chan time.Time) {
	select {
	case <-ch:
	default:
	}
}

type fakeTimer struct {
	c *FakeClock
	e *entry
}

func (t *fakeTimer) C() <-chan time.Time { return t.e.ch }

func (t *fakeTimer) Stop() bool {
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	was := t.c.disarm(t.e)
	drain(t.e.ch)
	return was
}

func (t *fakeTimer) Reset(d time.Duration) bool {
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	was := t.c.disarm(t.e)
	drain(t.e.ch)
	t.c.arm(t.e, d, 0)
	return was
}

type fakeTicker struct {
	c *FakeClock
	e *entry
}

func (t *fakeTicker) C() <-chan time.Time { return t.e.ch }

func (t *fakeTicker) Stop() {
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	t.c.disarm(t.e)
	drain(t.e.ch)
}

// Reset changes the interval; the next tick is d from now. It panics for
// d <= 0, as time.Ticker.Reset does.
func (t *fakeTicker) Reset(d time.Duration) {
	if d <= 0 {
		panic("testkit: non-positive ticker interval")
	}
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	t.c.disarm(t.e)
	drain(t.e.ch)
	t.c.arm(t.e, d, d)
}
