package probe

import (
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// nextSynthetic returns the next synthetic round result, skipping the real
// ones the runner produces meanwhile.
func (s *sinkBuf) nextSynthetic(t *testing.T) model.RoundResult {
	t.Helper()
	for {
		if r := s.next(t); r.Synthetic {
			return r
		}
	}
}

// noSynthetic fails when a synthetic result arrives within a short real-time
// window (the absence of an event cannot be waited for on the fake clock).
func (s *sinkBuf) noSynthetic(t *testing.T) {
	t.Helper()
	deadline := time.After(100 * time.Millisecond)
	for {
		select {
		case r := <-s.ch:
			if r.Synthetic {
				t.Fatalf("unexpected synthetic result %+v", r)
			}
		case <-deadline:
			return
		}
	}
}

// TestR28Watchdog: when no round result was published within (fall + 1) *
// interval (9 s), counted from the last publication, the watchdog emits a
// synthetic result carrying the number and tick of the overdue round, repeats
// it every interval, and stops when real rounds resume.
func TestR28Watchdog(t *testing.T) {
	e := newEnv(t)
	e.manual.Store(true) // the test plays the state store
	_, spec := e.startNode("a", "a1")
	t0 := e.clock.Now()
	e.snaps.setRound(model.Round{Number: 4, Tick: t0, Published: t0})
	e.start(model.ModeHA, nil, spec)
	e.sink.next(t) // the runner's own first round
	e.settle(3)    // ticker, DNS timer, watchdog timer
	e.clock.Advance(8 * time.Second)
	e.sink.noSynthetic(t)
	// The request of the tick at 8 s has ended: its timer cannot stand in for
	// the watchdog's in the count of ticker, DNS timer and watchdog timer.
	ended := func(n int) {
		t.Helper()
		until(t, "the request of the last tick to end", func() bool { return len(e.durations("a1", model.ProbeRedundancy)) == n })
	}
	ended(2)
	e.settle(3)
	e.clock.Advance(time.Second) // 9 s since the last publication
	s1 := e.sink.nextSynthetic(t)
	if s1.Number != 5 || !s1.Tick.Equal(t0.Add(3*time.Second)) || len(s1.Nodes) != 0 {
		t.Fatalf("first mark %+v", s1)
	}
	ended(3)    // the request of the tick at 9 s
	e.settle(3) // ticker, DNS timer, and the watchdog timer for its repeat
	e.clock.Advance(3 * time.Second)
	s2 := e.sink.nextSynthetic(t)
	if s2.Number != 6 || !s2.Tick.Equal(t0.Add(6*time.Second)) {
		t.Fatalf("repeat %+v", s2)
	}
	// real rounds resume: a publication now ends the marks
	e.snaps.setRound(model.Round{Number: 30, Tick: e.clock.Now(), Published: e.clock.Now()})
	ended(4)    // the request of the tick at 12 s
	e.settle(3) // ticker, DNS timer, watchdog timer: it has armed its timer
	e.clock.Advance(3 * time.Second)
	e.sink.noSynthetic(t)
	if e.dog.count() == 0 || e.runner.count() == 0 {
		t.Errorf("heartbeats: watchdog %d, runner %d", e.dog.count(), e.runner.count())
	}
	if n := len(e.logs.lines("level=WARN", "marking the overdue round")); n != 2 {
		t.Errorf("%d WARN lines, want 2", n)
	}
}

// asStore puts the state store's rule for round numbers before the env's
// sink: a result whose number is not above the last one applied is dropped
// (R28). Call it before the prober is started; it returns a function that
// lists the numbers dropped so far.
func (e *env) asStore() func() []uint64 {
	var mu sync.Mutex
	var last uint64
	var dropped []uint64
	e.p.d.Sink = func(r model.RoundResult) {
		mu.Lock()
		defer mu.Unlock()
		if r.Number <= last {
			dropped = append(dropped, r.Number)
			return
		}
		last = r.Number
		e.publish(r)
	}
	return func() []uint64 {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(dropped)
	}
}

// watched returns a runner that the test drives by hand, on the defaults as
// mutate changed them, with the watchdog running beside it as Start runs it.
// There is no DNS task, so the clock holds the ticker, the watchdog's timer
// and, while a round is open, the round's close timer: once they are all
// there the watchdog has looked and sleeps, and a mark it made is in the
// sink.
func (e *env) watched(mutate func(*model.ProbeSpec), spec model.NodeSpec) *runner {
	e.t.Helper()
	r, _ := e.handRunnerWith(mutate, spec)
	p := e.p
	p.mu.Lock()
	p.cfg, p.nodes, p.sched = r.cfg, r.order, r.sched
	p.mu.Unlock()
	p.wg.Add(1)
	go func() { defer p.wg.Done(); p.watchdogLoop(p.root) }()
	return r
}

// firstRound runs round 1 of a runner of watched to its publication.
func (e *env) firstRound(r *runner) {
	e.t.Helper()
	r.tick()
	r.endOne(e.t)
	if r1 := e.sink.next(e.t); r1.Number != 1 || r1.Synthetic {
		e.t.Fatalf("round 1: %+v", r1)
	}
	e.settle(2) // ticker, watchdog
}

// restart applies a reload to a runner of watched, the defaults as mutate
// changed them, which must differ from the settings in force so that the
// ticker restarts. The request of the first tick has ended and its report is
// returned: the round stays open until the test hands it to the runner.
func (e *env) restart(r *runner, mutate func(*model.ProbeSpec), spec model.NodeSpec) endEvent {
	e.t.Helper()
	pr := e.probes()
	mutate(&pr)
	cfg, err := e.p.buildConfig(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr})
	if err != nil {
		e.t.Fatal(err)
	}
	r.reload(reloadReq{cfg: cfg, done: make(chan struct{})})
	return e.takeReport()
}

// watch moves the clock by d, to or past the watchdog's timer, and waits
// until the watchdog has looked and sleeps again, with n entries on the clock.
func (e *env) watch(d time.Duration, n int) {
	e.t.Helper()
	beats := e.dog.count()
	e.clock.Advance(d)
	until(e.t, "the watchdog to look", func() bool { return e.dog.count() > beats })
	e.settle(n)
}

// wantRound takes the next result off the sink and checks what it is.
func (e *env) wantRound(what string, number uint64, tick time.Time, synthetic bool) {
	e.t.Helper()
	if r := e.sink.next(e.t); r.Number != number || !r.Tick.Equal(tick) || r.Synthetic != synthetic {
		e.t.Fatalf("%s: number %d tick %v synthetic %v, want number %d tick %v synthetic %v",
			what, r.Number, r.Tick, r.Synthetic, number, tick, synthetic)
	}
}

// wantNothing fails when a result is in the sink. The caller has waited for
// the watchdog to sleep, so a mark that it made would be there.
func (e *env) wantNothing(what string) {
	e.t.Helper()
	if n := len(e.sink.ch); n != 0 {
		e.t.Fatalf("%s: %d results, the first %+v; want none", what, n, <-e.sink.ch)
	}
}

func slowInterval(p *model.ProbeSpec)   { p.Interval = 30 * time.Second }
func defaultProbes(*model.ProbeSpec)    {}
func shorterTimeout(p *model.ProbeSpec) { p.Semp.Timeout = 2 * time.Second }

// TestE38ReloadThatLowersTheIntervalMarksNothing: a reload lowers the
// interval from 30 s to 3 s, 20 s after a publication. By the new interval
// (fall + 1) * interval has passed, but no round of the restarted schedule is
// overdue: the watchdog marks none, and the first round is applied. When the
// runner then falls silent the first mark comes after the full 9 s, with the
// number and the tick that the restarted schedule gives the overdue round
// (R28, E38, E46).
func TestE38ReloadThatLowersTheIntervalMarksNothing(t *testing.T) {
	e := newEnv(t)
	dropped := e.asStore()
	_, spec := e.startNode("a", "a1")
	r := e.watched(slowInterval, spec)
	e.firstRound(r)
	e.clock.Advance(20 * time.Second)
	commit := e.clock.Now()
	beats := e.dog.count()
	ev := e.restart(r, defaultProbes, spec)
	until(t, "the watchdog to wake", func() bool { return e.dog.count() > beats })
	e.settle(3) // ticker, watchdog, round close
	e.wantNothing("at the commit")
	e.clock.Advance(500 * time.Millisecond)
	r.ended(ev)
	e.wantRound("the first round after the reload", 2, commit, false)

	// Silence from here: the last publication is later than the commit.
	e.watch(9*time.Second-time.Nanosecond, 2)
	e.wantNothing("just before (fall + 1) * interval after the publication")
	e.watch(time.Nanosecond, 2)
	e.wantRound("the first mark", 3, commit.Add(3*time.Second), true)
	if n := len(e.logs.lines("level=WARN", "marking the overdue round", "round=3", "silent_for=9s")); n != 1 {
		t.Errorf("%d WARN lines for the mark of round 3 after 9 s, want 1", n)
	}
	e.watch(3*time.Second, 2)
	e.wantRound("the repeat", 4, commit.Add(6*time.Second), true)

	// The runner is back, 12.5 s after the commit: its number is that of its
	// tick and above the marks.
	r.tick()
	r.endOne(t)
	e.wantRound("the round after the silence", 6, commit.Add(12*time.Second), false)
	if got := dropped(); len(got) != 0 {
		t.Errorf("results %v were dropped, want none", got)
	}
}

// TestE38SilenceFromTheRestartIsMarked: a runner that publishes nothing after
// it restarted its ticker is marked (fall + 1) * interval after the commit,
// with the number and the tick of the first round of the restarted schedule,
// and then every interval (R28).
func TestE38SilenceFromTheRestartIsMarked(t *testing.T) {
	e := newEnv(t)
	e.asStore()
	_, spec := e.startNode("a", "a1")
	r := e.watched(slowInterval, spec)
	e.firstRound(r)
	e.clock.Advance(20 * time.Second)
	commit := e.clock.Now()
	beats := e.dog.count()
	e.restart(r, defaultProbes, spec) // round 2 is open and stays so
	until(t, "the watchdog to wake", func() bool { return e.dog.count() > beats })
	e.settle(3)
	e.watch(9*time.Second-time.Nanosecond, 2)
	e.wantNothing("just before (fall + 1) * interval after the commit")
	e.watch(time.Nanosecond, 2)
	e.wantRound("the first mark", 2, commit, true)
	e.watch(3*time.Second, 2)
	e.wantRound("the repeat", 3, commit.Add(3*time.Second), true)
}

// TestE38ReloadNumbersItsRoundsAboveTheMarks: the watchdog has marked rounds
// that the runner never ran when a reload restarts the ticker. The new rounds
// are numbered above every mark, so that the store applies them, and the
// watchdog counts from the restart with the full wait, not with the step of
// its repeats, although the last round it sees is a synthetic one.
func TestE38ReloadNumbersItsRoundsAboveTheMarks(t *testing.T) {
	t.Run("marks that the store applied", func(t *testing.T) {
		e := newEnv(t)
		dropped := e.asStore()
		_, spec := e.startNode("a", "a1")
		t0 := e.clock.Now()
		r := e.watched(defaultProbes, spec)
		e.firstRound(r)
		// The runner is stuck: marks at 9, 12 and 15 s.
		for i, d := range []time.Duration{9 * time.Second, 3 * time.Second, 3 * time.Second} {
			e.watch(d, 2)
			e.wantRound("a mark", uint64(2+i), t0.Add(time.Duration(1+i)*3*time.Second), true)
		}
		commit := e.clock.Now()
		beats := e.dog.count()
		ev := e.restart(r, shorterTimeout, spec)
		until(t, "the watchdog to wake", func() bool { return e.dog.count() > beats })
		e.settle(3)
		e.watch(9*time.Second-time.Nanosecond, 2)
		e.wantNothing("just before (fall + 1) * interval after the commit")
		r.ended(ev)
		e.wantRound("the first round after the reload", 5, commit, false)
		if got := dropped(); len(got) != 0 {
			t.Errorf("results %v were dropped, want none", got)
		}
	})
	t.Run("marks that the store has not shown", func(t *testing.T) {
		e := newEnv(t)
		e.manual.Store(true) // the snapshot stays the initial one
		_, spec := e.startNode("a", "a1")
		t0 := e.clock.Now()
		r := e.watched(defaultProbes, spec)
		e.firstRound(r)
		for i, d := range []time.Duration{9 * time.Second, 3 * time.Second, 3 * time.Second} {
			e.watch(d, 2)
			e.wantRound("a mark", uint64(1+i), t0.Add(time.Duration(i)*3*time.Second), true)
		}
		commit := e.clock.Now()
		r.ended(e.restart(r, shorterTimeout, spec))
		e.wantRound("the first round after the reload", 4, commit, false)
	})
	t.Run("a store that is ahead", func(t *testing.T) {
		e := newEnv(t)
		e.manual.Store(true)
		_, spec := e.startNode("a", "a1")
		r := e.watched(defaultProbes, spec)
		e.firstRound(r)
		now := e.clock.Now()
		e.snaps.setRound(model.Round{Number: 10, Tick: now, Synthetic: true, Published: now})
		r.ended(e.restart(r, shorterTimeout, spec))
		e.wantRound("the first round after the reload", 11, now, false)
	})
}

// gatedSnaps is a snapshot source that holds up one read, the next one after
// armed is set, until release is closed.
type gatedSnaps struct {
	model.SnapshotSource
	armed   atomic.Bool
	entered chan struct{}
	release chan struct{}
}

func (g *gatedSnaps) Snapshot() *model.Snapshot {
	if g.armed.CompareAndSwap(true, false) {
		g.entered <- struct{}{}
		<-g.release
	}
	return g.SnapshotSource.Snapshot()
}

// waitFor takes one value off ch, with a deadline.
func waitFor(t *testing.T, what string, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(testkit.Wait):
		t.Fatalf("timed out waiting for %s", what)
	}
}

// TestE38RestartWhileTheWatchdogDecides: the watchdog has read the schedule,
// finds round 2 overdue, and the ticker restarts before it marks it. The
// restarted schedule gives its first round that number, so the watchdog gives
// the mark up and looks again.
func TestE38RestartWhileTheWatchdogDecides(t *testing.T) {
	e := newEnv(t)
	dropped := e.asStore()
	g := &gatedSnaps{SnapshotSource: e.snaps, entered: make(chan struct{}, 1), release: make(chan struct{})}
	release := sync.OnceFunc(func() { close(g.release) })
	t.Cleanup(release)
	e.p.d.Snapshots = g
	_, spec := e.startNode("a", "a1")
	r := e.watched(defaultProbes, spec)
	e.firstRound(r)
	g.armed.Store(true)
	e.clock.Advance(9 * time.Second) // round 2 is overdue
	waitFor(t, "the watchdog to read the snapshot", g.entered)
	commit := e.clock.Now()
	ev := e.restart(r, shorterTimeout, spec)
	beats := e.dog.count()
	release()
	// it looks again at once, and once more for the wake of the reload
	until(t, "the watchdog to look again", func() bool { return e.dog.count() >= beats+2 })
	e.settle(3) // ticker, watchdog, round close
	e.wantNothing("after the restart")
	r.ended(ev)
	e.wantRound("the first round after the reload", 2, commit, false)
	if got := dropped(); len(got) != 0 {
		t.Errorf("results %v were dropped, want none", got)
	}
	if lines := e.logs.lines("marking the overdue round"); len(lines) != 0 {
		t.Errorf("WARN lines for a mark that was given up: %q", lines)
	}
}

// TestE38RestartWhileAMarkIsOnItsWay: the ticker restarts after the watchdog
// has booked the mark of round 2 and before the store gets it. The first
// round of the restarted schedule is round 3, whichever of the two the store
// gets first, and the late mark does not put the watchdog into the step of
// its repeats.
func TestE38RestartWhileAMarkIsOnItsWay(t *testing.T) {
	for _, tc := range []struct {
		name      string
		markFirst bool
	}{
		{"the store gets the mark first", true},
		{"the store gets the round first", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			dropped := e.asStore()
			store := e.p.d.Sink
			var once atomic.Bool
			entered, gate := make(chan struct{}, 1), make(chan struct{})
			release := sync.OnceFunc(func() { close(gate) })
			t.Cleanup(release)
			e.p.d.Sink = func(rr model.RoundResult) {
				if rr.Synthetic && once.CompareAndSwap(false, true) {
					entered <- struct{}{}
					<-gate
				}
				store(rr)
			}
			_, spec := e.startNode("a", "a1")
			t0 := e.clock.Now()
			r := e.watched(defaultProbes, spec)
			e.firstRound(r)
			e.clock.Advance(9 * time.Second)
			waitFor(t, "the mark", entered)
			commit := e.clock.Now()
			ev := e.restart(r, shorterTimeout, spec)
			beats := e.dog.count()
			// after the mark the watchdog looks again, and once more for the
			// wake of the reload
			again := func() bool { return e.dog.count() >= beats+2 }
			if tc.markFirst {
				release()
				e.wantRound("the mark", 2, t0.Add(3*time.Second), true)
				until(t, "the watchdog to look again", again)
				e.settle(3)
				e.watch(4*time.Second, 2) // past a repeat step; the round is still open
				e.wantNothing("one repeat step after the late mark")
				r.ended(ev)
				e.wantRound("the first round after the reload", 3, commit, false)
				if got := dropped(); len(got) != 0 {
					t.Errorf("results %v were dropped, want none", got)
				}
				return
			}
			r.ended(ev)
			e.wantRound("the first round after the reload", 3, commit, false)
			release()
			until(t, "the watchdog to look again", again)
			e.settle(2)
			if got := dropped(); !slices.Equal(got, []uint64{2}) {
				t.Errorf("results %v were dropped, want the late mark of round 2", got)
			}
			e.watch(4*time.Second, 2)
			e.wantNothing("one repeat step after the late mark")
		})
	}
}

// TestE38ReloadThatLowersTheIntervalLosesNoRound is the whole prober under a
// store: 20 s into an interval of 30 s a reload sets 3 s, with a broker that
// takes half a second to answer. Every round after the reload is a real one,
// numbered on from the last, and the store drops none.
func TestE38ReloadThatLowersTheIntervalLosesNoRound(t *testing.T) {
	e := newEnv(t)
	dropped := e.asStore()
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 500 * time.Millisecond })
	t0 := e.clock.Now()
	e.startWith(slowInterval, spec)
	// ticker, DNS timer, watchdog timer, request deadline, answer delay, round close
	e.settle(6)
	e.clock.Advance(500 * time.Millisecond)
	e.wantRound("round 1", 1, t0, false)
	e.settle(3)
	e.clock.Advance(20 * time.Second)
	commit := e.clock.Now()
	beats := e.dog.count()
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	until(t, "the watchdog to wake", func() bool { return e.dog.count() > beats })
	for i := 0; i < 4; i++ {
		e.settle(6)
		e.clock.Advance(500 * time.Millisecond)
		e.wantRound("a round after the reload", uint64(2+i), commit.Add(time.Duration(i)*3*time.Second), false)
		e.settle(3)
		e.clock.Advance(2500 * time.Millisecond)
	}
	if got := dropped(); len(got) != 0 {
		t.Errorf("results %v were dropped, want none", got)
	}
}

// TestWatchdogHeartbeatBeatsEveryIntervalWhateverFall: with probes.fall 10 and
// healthy rounds the watchdog's natural wait is (fall + 1) * interval, yet its
// heartbeat is never older than the 10 * interval that /healthz allows
// (design 8): it wakes at least once per interval.
func TestWatchdogHeartbeatBeatsEveryIntervalWhateverFall(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	e.startWith(func(p *model.ProbeSpec) { p.Fall = 10 }, spec)
	e.settle(3) // ticker, DNS timer, watchdog timer
	limit := 10 * e.probes().Interval
	for i := 0; i < 36; i++ { // 36 s: past (fall + 1) * interval = 33 s
		e.clock.Advance(time.Second)
		e.settle(3)
		if age := e.dog.age(); age > limit {
			t.Fatalf("after %d s the watchdog heartbeat is %v old, want at most %v", i+1, age, limit)
		}
	}
}

// TestDepsAndLifecycle: a missing dependency is named, Start twice and Reload
// before Start are refused, Close is idempotent, and bad settings fail loudly.
func TestDepsAndLifecycle(t *testing.T) {
	if _, err := New(Deps{}); err == nil || !contains(err.Error(), "Clock") {
		t.Errorf("error %v", err)
	}
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	if err := e.p.Reload(Settings{}); err == nil {
		t.Error("Reload before Start was accepted")
	}
	bad := []Settings{
		{Mode: "x", Nodes: []model.NodeSpec{spec}, Probes: e.probes()},
		{Mode: model.ModeHA, Probes: e.probes()},
		{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}},
	}
	for i, s := range bad {
		if err := e.p.Start(s); err == nil {
			t.Errorf("settings %d were accepted", i)
		}
	}
	plain := e.probes()
	plain.Semp.AllowPlaintext = false
	if err := e.p.Start(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: plain}); err == nil ||
		!contains(err.Error(), "allow_plaintext") {
		t.Errorf("plain HTTP without the opt-in: %v", err)
	}
	odd := spec
	odd.SempScheme = "ftp"
	if err := e.p.Start(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{odd}, Probes: e.probes()}); err == nil {
		t.Error("an unknown scheme was accepted")
	}
	e.start(model.ModeHA, nil, spec)
	if err := e.p.Start(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err == nil {
		t.Error("a second Start was accepted")
	}
	e.p.Close()
	e.p.Close()
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err == nil {
		t.Error("Reload after Close was accepted")
	}
}

// TestLabFixtures: the lab replies parse into the same outcomes as the fake
// broker's. It skips while testdata/lab holds no fixture (H33).
func TestLabFixtures(t *testing.T) {
	entries, err := os.ReadDir("testdata/lab")
	if err != nil || len(entries) == 0 {
		t.Skip("no lab fixture in internal/probe/testdata/lab yet (WO-05 part B)")
	}
	t.Skip("lab fixtures are present but their expected outcomes are not defined yet; add them with the fixtures")
}
