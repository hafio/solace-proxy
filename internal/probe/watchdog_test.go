package probe

import (
	"os"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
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
	e.settle(3)
	e.clock.Advance(time.Second) // 9 s since the last publication
	s1 := e.sink.nextSynthetic(t)
	if s1.Number != 5 || !s1.Tick.Equal(t0.Add(3*time.Second)) || len(s1.Nodes) != 0 {
		t.Fatalf("first mark %+v", s1)
	}
	e.settle(3) // ticker, DNS timer, and the watchdog timer for its repeat
	e.clock.Advance(3 * time.Second)
	s2 := e.sink.nextSynthetic(t)
	if s2.Number != 6 || !s2.Tick.Equal(t0.Add(6*time.Second)) {
		t.Fatalf("repeat %+v", s2)
	}
	// real rounds resume: a publication now ends the marks
	e.snaps.setRound(model.Round{Number: 30, Tick: e.clock.Now(), Published: e.clock.Now()})
	e.settle(3) // the watchdog has looked again and armed its timer
	e.clock.Advance(3 * time.Second)
	e.sink.noSynthetic(t)
	if e.dog.count() == 0 || e.runner.count() == 0 {
		t.Errorf("heartbeats: watchdog %d, runner %d", e.dog.count(), e.runner.count())
	}
	if n := len(e.logs.lines("level=WARN", "marking the overdue round")); n != 2 {
		t.Errorf("%d WARN lines, want 2", n)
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
