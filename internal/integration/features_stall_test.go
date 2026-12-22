package integration

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

const ftInterval = 3 * time.Second

// ftStallTo advances to scenario time d while the round runner is stuck, one
// timer of the watchdog at a time. During a stall the watchdog is the only one
// that makes timers of one interval, and it waits at most that long (design
// 4.2), so it is parked when its newest one is still ahead. The clock moves
// only then, and the function returns only when the watchdog has parked again,
// so whatever it had to do at d is done. The config must keep the DNS task
// quiet (dns_refresh), whose lookups use a deadline of the same length.
func ftStallTo(h *harness, d time.Duration) {
	h.t.Helper()
	for {
		h.wait("the watchdog to wait for its timer", func() bool {
			return h.clock.armedUntil(ftInterval).After(h.clock.Now())
		})
		if h.T() >= d {
			return
		}
		next := h.clock.armedUntil(ftInterval).Sub(h.zero)
		h.clock.Advance(min(next, d) - h.T())
	}
}

// ftMarks are the WARN lines of the watchdog.
func ftMarks(h *harness) []string {
	return h.logs.Lines("level=WARN", "component=probe", "marking the overdue round")
}

func ftExpectReadyAndHealthy(h *harness) {
	h.t.Helper()
	if code, body := h.Get("/readyz"); code != 200 {
		h.t.Errorf("t=%v: /readyz = %d %s, want 200", h.T(), code, body)
	}
	if code, body := h.Get("/healthz"); code != 200 {
		h.t.Errorf("t=%v: /healthz = %d %s, want 200", h.T(), code, body)
	}
}

// The round runner stalls on a read of a credential file while the process
// lives (design 4.2, the watchdog; 8). a2, the standby, rejects the
// credential, so the runner reads the files at each tick while a2 backs off,
// and one such read does not return. Times are from the start: the last real
// round is at 6 s, the first mark at 6 s + (fall + 1) * interval = 15 s. a1's
// second synthetic U, at the mark of 18 s (the round of tick 12 s), starts the
// hold, which ends at 12 s + 15 s = 27 s with signal-lost.
func TestIntegrationStalledRoundRunnerHoldsThenRefuses(t *testing.T) {
	nodes := []string{"a1", "a2"}
	cfg := configYAML(model.ModeHA, nodes, nil, listenerYAML("smf", 0, ""))
	cfg = strings.Replace(cfg, "probes:\n", "probes:\n  dns_refresh: 1h\n", 1)
	h := startHarness(t, options{config: cfg, nodes: nodes})
	h.Step()
	h.ExpectSite("site-a", "resolved", "a1", "")
	h.Update("a2", func(s *fakebroker.Script) { s.Auth.Password = "not-what-the-proxy-sends" })
	h.Step() // t = 6 s: the 401, the first read at once, the backoff
	if n := len(h.logs.Lines("level=ERROR", `msg="semp credentials rejected"`, "node=a2")); n != 1 {
		h.fail("%d lines for the rejected credential of a2, want 1", n)
	}
	established := h.ExpectNode("smf", "a1")
	// The watchdog must be waiting before the clock moves past a tick.
	ftStallTo(h, h.T())

	held, release := make(chan struct{}), make(chan struct{})
	var first sync.Once
	var freed sync.Once
	free := func() { freed.Do(func() { close(release) }) }
	t.Cleanup(free) // runs before the stop of the harness
	h.mu.Lock()
	h.secretGate = func(string) {
		block := false
		first.Do(func() { block = true })
		if block {
			close(held)
			<-release
		}
	}
	h.mu.Unlock()
	ftStallTo(h, 9*time.Second)
	select {
	case <-held:
	case <-time.After(testkit.Wait):
		h.fail("the round runner did not read the credential files at the tick")
	}
	asked := h.Fake("a1").Counts().Redundancy

	// Nothing is marked before (fall + 1) * interval of silence.
	ftStallTo(h, 14*time.Second)
	if n := len(ftMarks(h)); n != 0 || h.Status().Round.Synthetic {
		h.fail("t=%v: %d watchdog lines, synthetic %v; want none before 15 s", h.T(), n, h.Status().Round.Synthetic)
	}
	ftStallTo(h, 15*time.Second)
	if n := len(ftMarks(h)); n != 1 {
		h.fail("t=%v: %d watchdog WARN lines, want 1", h.T(), n)
	}
	if r := h.Status().Round; !r.Synthetic || r.Number != 4 {
		t.Errorf("t=%v: round %d, synthetic %v; want the synthetic round 4", h.T(), r.Number, r.Synthetic)
	}
	h.ExpectVerdict("a1", "active", true)
	h.ExpectSite("site-a", "resolved", "a1", "")
	h.ExpectNode("smf", "a1")

	ftStallTo(h, 18*time.Second)
	h.ExpectSite("site-a", "held", "a1", "")
	if hold := h.Site("site-a").Hold; hold == nil || hold.Cause != string(model.ReasonSignalLost) {
		t.Errorf("t=%v: hold = %+v, want cause signal-lost", h.T(), hold)
	} else if until, err := time.Parse(time.RFC3339Nano, hold.Until); err != nil || !until.Equal(h.zero.Add(27*time.Second)) {
		t.Errorf("t=%v: the hold ends at %q, want 27 s after the start (%v)", h.T(), hold.Until, err)
	}
	h.ExpectNode("smf", "a1")
	ftExpectReadyAndHealthy(h)

	ftStallTo(h, 26*time.Second)
	h.ExpectNode("smf", "a1")
	established.ExpectRelays()
	ftExpectReadyAndHealthy(h)
	ftStallTo(h, 27*time.Second)
	h.ExpectReset("smf", model.RejectSignalLost)

	ftStallTo(h, 33*time.Second)
	h.ExpectSite("site-a", "unresolved", "", string(model.ReasonSignalLost))
	if r := h.Status().Round; !r.Synthetic || r.Number != 10 {
		t.Errorf("t=%v: round %d, synthetic %v; want the synthetic round 10", h.T(), r.Number, r.Synthetic)
	}
	established.ExpectRelays()

	// Past 10 intervals since the runner's last beat: not live, still ready.
	ftStallTo(h, 42*time.Second)
	h.ExpectReset("smf", model.RejectSignalLost)
	code, body := h.Get("/healthz")
	if code != 503 || !strings.Contains(body, `"rounds"`) || strings.Contains(body, `"watchdog"`) {
		t.Errorf("t=%v: /healthz = %d %s, want 503 with the stale heartbeat rounds and a live watchdog", h.T(), code, body)
	}
	if code, body := h.Get("/readyz"); code != 200 {
		t.Errorf("t=%v: /readyz = %d %s, want 200: it does not depend on a route or on the rounds", h.T(), code, body)
	}
	if got := h.Fake("a1").Counts().Redundancy; got != asked {
		t.Errorf("a1 was asked %d times during the stall, want none", got-asked)
	}

	// The runner comes back. a1 needs rise real answers again.
	h.Update("a2", func(s *fakebroker.Script) { s.Auth.Password = fakebroker.DefaultPassword })
	marks := len(ftMarks(h))
	free()
	h.wait("a real round after the stall", func() bool { return !h.Status().Round.Synthetic })
	// The first real round is the one of the tick at 42 s. The late round 4,
	// which the watchdog had marked, is dropped (E37); a poll sees it only by
	// chance, so store_test.go, TestR28Backstops, "a real result for a round
	// the watchdog marked is dropped, E37", is what pins that.
	if n := h.Status().Round.Number; n != 15 {
		h.fail("t=%v: the first real round after the stall is %d, want 15", h.T(), n)
	}
	// One A of the two: not confirmed, still refused.
	h.ExpectVerdict("a1", "unknown", false)
	h.ExpectSite("site-a", "unresolved", "", string(model.ReasonSignalLost))
	h.ExpectReset("smf", model.RejectSignalLost)
	h.clock.Advance(ftInterval)
	h.wait("the next real round", func() bool { return h.Status().Round.Number > 15 })
	if r := h.Status().Round; r.Number != 16 || r.Synthetic {
		h.fail("t=%v: round %d, synthetic %v; want the real round 16", h.T(), r.Number, r.Synthetic)
	}
	h.ExpectSite("site-a", "resolved", "a1", "")
	h.ExpectNode("smf", "a1").ExpectRelays()
	established.ExpectRelays()
	ftExpectReadyAndHealthy(h)
	if n := len(ftMarks(h)); n != marks {
		t.Errorf("t=%v: the watchdog marked %d more rounds after the runner came back, want none", h.T(), n-marks)
	}
}
