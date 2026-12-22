package proxy

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestListenerStatusesReportALiveListener(t *testing.T) {
	g := newPathRig(t, nil)
	_, _ = g.established()
	got := g.h.ListenerStatuses()
	if len(got) != 2 {
		t.Fatalf("%d listener statuses, want 2", len(got))
	}
	smf, tls := got[0], got[1]
	if smf.Name != "smf" || smf.Bind != bindPlain || smf.Protocol != model.ProtocolTCP ||
		smf.SourceMode != model.SourceProxy || smf.Topology != model.TopologyActivePassive {
		t.Fatalf("status of smf = %+v", smf)
	}
	if smf.Open != 1 || tls.Open != 0 {
		t.Fatalf("open = %d and %d, want 1 on smf and 0 on tls", smf.Open, tls.Open)
	}
	if len(smf.Routes) != 1 || smf.Routes[0].ID != (model.RouteID{Listener: "smf", Route: "main"}) {
		t.Fatalf("routes of smf = %+v", smf.Routes)
	}
	r := smf.Routes[0]
	if !r.Outcome.IsDial() || r.Outcome.Node != node("a") {
		t.Fatalf("outcome of smf/main = %+v, want Dial(dc1/a)", r.Outcome)
	}
	if r.Counters != (model.RouteCounters{Connections: 1}) {
		t.Fatalf("counters of smf/main = %+v, want one connection", r.Counters)
	}
	if tls.Name != "tls" || tls.Protocol != model.ProtocolTCPS || len(tls.Routes) != 1 ||
		tls.Routes[0].ID != (model.RouteID{Listener: "tls", Route: "orders"}) {
		t.Fatalf("status of tls = %+v", tls)
	}
}

func TestListenerStatusesShowTheOutcomeInForceNow(t *testing.T) {
	g := newPathRig(t, nil)
	until := g.clock.Now().Add(3 * time.Second)
	g.publish(time.Time{}, model.DialOutcome(node("a"), until, model.ReasonHAConflict).WithHold())
	r := g.h.ListenerStatuses()[0].Routes[0]
	if !r.Outcome.IsDial() || !r.Outcome.OnHold || !r.Outcome.Deadline.Equal(until) ||
		r.Outcome.DeadlineCause() != model.ReasonHAConflict {
		t.Fatalf("outcome inside the hold = %+v, want the held Dial with its deadline and cause", r.Outcome)
	}
	// Past the deadline the status shows what a new connection gets.
	g.clock.Advance(3 * time.Second)
	g.reset(g.connect(bindPlain))
	r = g.h.ListenerStatuses()[0].Routes[0]
	if r.Outcome.IsDial() || r.Outcome.Reason != model.ReasonHAConflict {
		t.Fatalf("outcome past the hold = %+v, want Refuse(ha-conflict)", r.Outcome)
	}
	if r.Counters != (model.RouteCounters{Refused: 1}) {
		t.Fatalf("counters = %+v, want one refused connection", r.Counters)
	}
}

func TestListenerStatusesFollowAReload(t *testing.T) {
	g := newPathRig(t, nil)
	next, err := NewRouteTables([]model.ListenerSpec{plainListener("web", bindOther, 55555)}, g.nodeSpecs())
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	set := defaultSettings()
	set.Topology = model.TopologyMultiActive
	g.store.Swap(next.WithSettings(set))
	got := g.h.ListenerStatuses()
	if len(got) != 1 || got[0].Name != "web" || got[0].Bind != bindOther || got[0].Topology != model.TopologyMultiActive {
		t.Fatalf("statuses after the swap = %+v, want the one new listener", got)
	}
	// The snapshot does not know the new route yet: it is starting (E52).
	if o := got[0].Routes[0].Outcome; o.IsDial() || o.Reason != model.ReasonStarting {
		t.Fatalf("outcome of a route the snapshot does not know = %+v, want Refuse(starting)", o)
	}
}

func TestListenerRunsTheConnectionPathAndShowsInTheStatus(t *testing.T) {
	leg := defaultSettings().Keepalive.Client
	sock, err := Listen(context.Background(), "127.0.0.1:0", leg)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	bind := sock.Addr().String()
	g := newPathRig(t, func(c *pathConfig, port int) {
		c.listeners = []model.ListenerSpec{plainListener("smf", bind, port)}
	})
	log, _ := newTestLog(slog.LevelDebug)
	o := listenerOptions(sock, g.clock, log, g.h.Handle)
	o.Bind = bind
	// The fake clock does not move, so the listener deadline stays ahead.
	o.Interval = time.Hour
	l := startTestListener(t, o)

	client := tcp(t, testkit.Dial(t, bind, testkit.Wait))
	up := g.upstream()
	g.relays(client, up)
	st := g.h.ListenerStatuses()
	if len(st) != 1 || st[0].Bind != bind || st[0].Open != 1 || st[0].Routes[0].Counters.Connections != 1 {
		t.Fatalf("status of the live listener = %+v, want one open connection on %s", st, bind)
	}

	// A closed listening socket leaves the established connection alone
	// (design 7: bind address removed; 8 step 3).
	if err := closeWithin(t, l); err != nil {
		t.Fatalf("Close: %v", err)
	}
	g.relays(client, up)
	closeWrite(t, client)
	g.finClosed(up)
	_ = up.Close()
	// Wait joins the connection the loop started.
	joined := make(chan struct{})
	go func() {
		l.Wait()
		close(joined)
	}()
	select {
	case <-joined:
	case <-time.After(testkit.Wait):
		t.Fatalf("the connection of the listener did not end within %v", testkit.Wait)
	}
	if got := g.h.ListenerStatuses()[0].Open; got != 0 {
		t.Fatalf("%d connections open after the close, want 0", got)
	}
}

func TestDecisionClockJudgesTheOutcomeApartFromTheSocketClock(t *testing.T) {
	g := newPathRig(t, nil)
	log, _ := newTestLog(slog.LevelDebug)
	decisions := testkit.NewFakeClock(g.clock.Now())
	h, err := NewHandler(HandlerOptions{
		Clock: g.clock, DecisionClock: decisions, Recorder: g.rec, Logger: log,
		Limiter: model.NewLogLimiter(g.clock, time.Minute), Snapshots: g.snaps, Tables: g.store,
		Registry: g.reg, Relayer: newTestRelayer(t, g.clock, nil), Dialer: g.dialer,
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	g.h = h
	until := decisions.Now().Add(3 * time.Second)
	g.publish(time.Time{}, model.DialOutcome(node("a"), until, model.ReasonHAConflict).WithHold())
	// The socket clock is far past the deadline; the decision clock is not.
	g.clock.Advance(time.Minute)
	if r := h.ListenerStatuses()[0].Routes[0]; !r.Outcome.IsDial() {
		t.Fatalf("outcome with the decision clock before the deadline = %+v, want the Dial", r.Outcome)
	}
	decisions.Advance(3 * time.Second)
	if r := h.ListenerStatuses()[0].Routes[0]; r.Outcome.IsDial() || r.Outcome.Reason != model.ReasonHAConflict {
		t.Fatalf("outcome at the deadline of the decision clock = %+v, want Refuse(ha-conflict)", r.Outcome)
	}
	// A new connection is decided on the same clock.
	g.reset(g.connect(bindPlain))
	if r := h.ListenerStatuses()[0].Routes[0]; r.Counters.Refused != 1 {
		t.Fatalf("counters = %+v, want the connection refused", r.Counters)
	}
}
