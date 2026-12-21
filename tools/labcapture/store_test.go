package main

import (
	"slices"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

type repeatStep struct {
	run     int           // the run number expected
	advance time.Duration // the clock moves this far while the run is going
}

// driveRepeat runs repeat on a fake clock: each step waits for the run that
// starts, moves the clock while that run is still going, then lets it end.
// It returns the runs made.
func driveRepeat(t *testing.T, every, forDur time.Duration, steps []repeatStep) []int {
	t.Helper()
	clock := testkit.NewFakeClock(time.Time{})
	started, release, done := make(chan int), make(chan struct{}), make(chan struct{})
	go func() {
		repeat(t.Context(), env{clock: clock}, every, forDur, func(run int) {
			started <- run
			<-release
		})
		close(done)
	}()
	var runs []int
	for _, s := range steps {
		select {
		case got := <-started:
			runs = append(runs, got)
			if got != s.run {
				t.Fatalf("run %d started, want run %d (runs so far %v)", got, s.run, runs)
			}
		case <-time.After(testkit.Wait):
			t.Fatalf("run %d never started (runs so far %v)", s.run, runs)
		}
		clock.Advance(s.advance)
		release <- struct{}{}
	}
	select {
	case <-done:
	case <-time.After(testkit.Wait):
		t.Fatalf("repeat did not end after %v", runs)
	}
	return runs
}

func TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun(t *testing.T) {
	// Run 1 lasts 3.5 s: the ticks at 1 s, 2 s and 3 s are dropped, and the
	// next run is run 4. Run 4 lasts until 5 s, so the next is run 6, which
	// starts at -for itself; run 7 would start after it.
	got := driveRepeat(t, time.Second, 5*time.Second, []repeatStep{
		{run: 1, advance: 3500 * time.Millisecond},
		{run: 4, advance: 1500 * time.Millisecond},
		{run: 6},
	})
	if want := []int{1, 4, 6}; !slices.Equal(got, want) {
		t.Errorf("runs = %v, want %v", got, want)
	}
}

func TestRepeatEndsWhenASlowRunPassesTheEnd(t *testing.T) {
	// Run 1 lasts until 7.5 s, past -for: the waiting tick would be run 8,
	// which is over, so there is no second run.
	got := driveRepeat(t, time.Second, 5*time.Second, []repeatStep{
		{run: 1, advance: 7500 * time.Millisecond},
	})
	if want := []int{1}; !slices.Equal(got, want) {
		t.Errorf("runs = %v, want %v", got, want)
	}
}
