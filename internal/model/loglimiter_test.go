package model

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestLogLimiter(t *testing.T) {
	clk := &stepClock{now: t0()}
	l := NewLogLimiter(clk, 10*time.Second)

	steps := []struct {
		name    string
		advance time.Duration
		key     string
		want    bool
	}{
		{"first line of a key is allowed", 0, "node-a1/redundancy/timeout", true},
		{"the same key right after is not", 0, "node-a1/redundancy/timeout", false},
		{"another key is independent", 0, "node-a1/message-vpn/timeout", true},
		{"still inside the interval", 9 * time.Second, "node-a1/redundancy/timeout", false},
		{"exactly at the interval", time.Second, "node-a1/redundancy/timeout", true},
		{"the interval restarts at the last allowed line", 5 * time.Second, "node-a1/redundancy/timeout", false},
		{"the other key is due by now", 0, "node-a1/message-vpn/timeout", true},
	}
	for _, s := range steps {
		clk.advance(s.advance)
		if got := l.Allow(s.key); got != s.want {
			t.Errorf("%s: Allow(%q) at +%v = %v, want %v", s.name, s.key, clk.now.Sub(t0()), got, s.want)
		}
	}
}

// Keys come from a bounded set, but the map still drops the expired ones
// once it has grown past logLimiterPruneAt.
func TestLogLimiterPrunesExpiredKeys(t *testing.T) {
	clk := &stepClock{now: t0()}
	l := NewLogLimiter(clk, time.Second).(*logLimiter)
	for i := 0; i < logLimiterPruneAt; i++ {
		if !l.Allow(fmt.Sprintf("key-%d", i)) {
			t.Fatalf("first line of key-%d must be allowed", i)
		}
	}
	if got := len(l.last); got != logLimiterPruneAt {
		t.Fatalf("remembered %d keys, want %d", got, logLimiterPruneAt)
	}
	clk.advance(2 * time.Second)
	if !l.Allow("fresh") {
		t.Fatal("a new key must be allowed")
	}
	if got := len(l.last); got != 1 {
		t.Errorf("after the prune the map holds %d keys, want only the fresh one", got)
	}
	// A key that is still inside its interval survives a prune.
	for i := 0; i < logLimiterPruneAt; i++ {
		l.Allow(fmt.Sprintf("bulk-%d", i))
	}
	if l.Allow("fresh") {
		t.Error("fresh is still inside its interval and must stay limited")
	}
}

func TestLogLimiterConcurrentUse(t *testing.T) {
	l := NewLogLimiter(&stepClock{now: t0()}, time.Hour)
	var mu sync.Mutex
	allowed := 0
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Allow("one-key") {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 1 {
		t.Errorf("%d of 16 concurrent callers were allowed, want exactly 1", allowed)
	}
}
