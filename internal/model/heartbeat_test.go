package model

import (
	"sync"
	"testing"
	"time"
)

// stepClock is a minimal Clock for tests of this package, which cannot import
// internal/testkit (testkit imports model). The test moves it by hand and
// never while other goroutines read it.
type stepClock struct{ now time.Time }

func (c *stepClock) Now() time.Time                 { return c.now }
func (c *stepClock) NewTimer(time.Duration) Timer   { panic("stepClock: timers are not used") }
func (c *stepClock) NewTicker(time.Duration) Ticker { panic("stepClock: tickers are not used") }
func (c *stepClock) advance(d time.Duration)        { c.now = c.now.Add(d) }

func TestHeartbeat(t *testing.T) {
	clk := &stepClock{now: t0()}
	hb := NewHeartbeat("accept-orders-smf", clk)
	if got := hb.Name(); got != "accept-orders-smf" {
		t.Errorf("Name() = %q, want accept-orders-smf", got)
	}
	if got := hb.Last(); !got.Equal(t0()) {
		t.Errorf("Last() before the first beat = %v, want the creation time %v", got, t0())
	}
	clk.advance(7 * time.Second)
	if got := hb.Last(); !got.Equal(t0()) {
		t.Errorf("Last() without a beat = %v, want it unchanged at %v", got, t0())
	}
	hb.Beat()
	if got, want := hb.Last(), t0().Add(7*time.Second); !got.Equal(want) {
		t.Errorf("Last() after a beat = %v, want %v", got, want)
	}
}

// Last must keep the monotonic reading of the clock: a value rebuilt from wall
// time (time.Unix) would not be equal to the one the clock gave.
func TestHeartbeatKeepsTheMonotonicReading(t *testing.T) {
	clk := &stepClock{now: time.Now()}
	hb := NewHeartbeat("runner", clk)
	if got := hb.Last(); got != clk.now {
		t.Errorf("Last() = %v, want exactly the clock's reading %v (monotonic included)", got, clk.now)
	}
	clk.advance(3 * time.Second)
	hb.Beat()
	if got := clk.Now().Sub(hb.Last()); got != 0 {
		t.Errorf("clock.Now().Sub(Last()) = %v after a beat, want 0", got)
	}
	clk.advance(2 * time.Second)
	if got := clk.Now().Sub(hb.Last()); got != 2*time.Second {
		t.Errorf("clock.Now().Sub(Last()) = %v, want 2s", got)
	}
}

func TestHeartbeatConcurrentUse(t *testing.T) {
	hb := NewHeartbeat("runner", &stepClock{now: t0()})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				hb.Beat()
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = hb.Last()
			}
		}()
	}
	wg.Wait()
	if got := hb.Last(); !got.Equal(t0()) {
		t.Errorf("Last() = %v, want %v", got, t0())
	}
}
