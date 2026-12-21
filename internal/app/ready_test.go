package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(t *testing.T) {
	snap := testkit.NewSnapshotHolder(model.NewInitialSnapshot(nil))
	r := &readiness{snaps: snap}
	if got := r.Readiness(); got.Ready() || got.ListenersBound || !got.WarmingUp || got.Draining {
		t.Fatalf("fresh: %+v", got)
	}
	r.bound.Store(true)
	if r.Readiness().Ready() {
		t.Fatalf("ready while warming up")
	}
	snap.Set(model.NewSnapshot(model.SnapshotData{}))
	if !r.Readiness().Ready() {
		t.Fatalf("not ready with the listeners bound and the warm-up over: %+v", r.Readiness())
	}
	r.draining.Store(true)
	if got := r.Readiness(); got.Ready() || !got.Draining {
		t.Fatalf("draining: %+v", got)
	}
}

func TestReadyzFollowsTheWarmUp(t *testing.T) {
	a := newRig(t, baseConfig).up()
	code, body := get(t, a, "/readyz")
	if code != 503 || !strings.Contains(body, "warming-up") || strings.Contains(body, "listeners-not-bound") {
		t.Fatalf("at start: %d %s, want 503 warming-up", code, body)
	}
	round(a, 1, "A", "N")
	if code, body = get(t, a, "/readyz"); code != 503 {
		t.Fatalf("after one round: %d %s, want 503 (warm-up is max(rise, fall) = 2 rounds)", code, body)
	}
	round(a, 2, "A", "N")
	if code, body = get(t, a, "/readyz"); code != 200 || !strings.Contains(body, "ready") {
		t.Fatalf("after two rounds: %d %s, want 200", code, body)
	}
}

func TestReadyStaysTrueWhileEveryRouteRefuses(t *testing.T) {
	a := newRig(t, baseConfig).up()
	round(a, 1, "U", "U")
	round(a, 2, "U", "U")
	round(a, 3, "U", "U")
	if code, body := get(t, a, "/readyz"); code != 200 {
		t.Fatalf("/readyz = %d %s with every node silent, want 200", code, body)
	}
	for _, route := range routeStates(t, a) {
		if route == "dial" {
			t.Fatalf("a route dials although every node is silent: %v", routeStates(t, a))
		}
	}
}

func TestReadinessTurnsToDrainingOnStop(t *testing.T) {
	a := newRig(t, baseConfig).up()
	round(a, 1, "A", "N")
	round(a, 2, "A", "N")
	if !a.ready.Readiness().Ready() {
		t.Fatalf("not ready after the warm-up: %+v", a.ready.Readiness())
	}
	if err := a.stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if got := a.ready.Readiness(); got.Ready() || !got.Draining {
		t.Fatalf("after stop: %+v, want draining and not ready", got)
	}
}

// routeStates returns the state of every route in /status.
func routeStates(t *testing.T, a *instance) []string {
	t.Helper()
	_, body := get(t, a, "/status")
	var doc struct {
		Listeners []struct {
			Routes []struct {
				Outcome struct {
					State string `json:"state"`
				} `json:"outcome"`
				Counters struct {
					TargetChanges uint64 `json:"target_changes"`
				} `json:"counters"`
			} `json:"routes"`
		} `json:"listeners"`
	}
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("/status is not JSON: %v\n%s", err, body)
	}
	var out []string
	for _, l := range doc.Listeners {
		for _, r := range l.Routes {
			out = append(out, r.Outcome.State)
		}
	}
	return out
}

func TestTargetChangeIsLoggedAndCountedOnce(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	round(a, 1, "A", "N")
	round(a, 2, "A", "N")
	// Each of the two listeners has one route; each gets its first target.
	lines := r.log.lines("level=INFO", "component=state", `msg="route target changed"`)
	if len(lines) != 2 {
		t.Fatalf("%d target change lines, want 2 (one per route), none from another component:\n%s", len(lines), r.log.String())
	}
	if got := r.log.lines(`msg="route target changed"`); len(got) != 2 {
		t.Fatalf("%d target change lines in all, want exactly the state store's 2", len(got))
	}
	for _, id := range []model.RouteID{{Listener: "smf", Route: "main"}, {Listener: "smf2", Route: "main"}} {
		if got := a.counts.targetChanges(id); got != 1 {
			t.Errorf("target changes of %s = %d, want 1", id, got)
		}
	}
	_, metrics := get(t, a, "/metrics")
	for _, l := range []string{"smf", "smf2"} {
		want := `solace_proxy_route_target_changes_total{listener="` + l + `",route="main"} 1`
		if !strings.Contains(metrics, want) {
			t.Errorf("/metrics lacks %q", want)
		}
	}
	// /status shows the same count, from the same event.
	_, body := get(t, a, "/status")
	if strings.Count(body, `"target_changes": 1`) != 2 {
		t.Errorf("/status does not show one target change per route:\n%s", grep(body, "target_changes"))
	}
	// A third round that changes nothing logs and counts nothing.
	round(a, 3, "A", "N")
	if got := r.log.lines(`msg="route target changed"`); len(got) != 2 {
		t.Errorf("an unchanged round logged a target change: %d lines", len(got))
	}
}

func TestCountingTalliesOnlyRouteTargetChanges(t *testing.T) {
	rec := testkit.NewRecorder()
	c := newCounting(rec)
	id := model.RouteID{Listener: "smf", Route: "main"}
	c.Inc(model.CounterRouteTargetChanges, "smf", "main")
	c.Add(model.CounterRouteTargetChanges, 2, "smf", "main")
	// Not a whole change, a bad call (one label of two) and another counter.
	c.Add(model.CounterRouteTargetChanges, 0.5, "smf", "main")
	c.Inc(model.CounterRouteTargetChanges, "smf")
	c.Inc(model.CounterReload, "ok")
	if got := c.targetChanges(id); got != 3 {
		t.Errorf("targetChanges = %d, want 3", got)
	}
	if got := c.targetChanges(model.RouteID{Listener: "smf", Route: "other"}); got != 0 {
		t.Errorf("an untouched route has %d changes", got)
	}
	// Every call still reaches the real recorder.
	if got := rec.Counter(model.CounterRouteTargetChanges, "smf", "main"); got != 3.5 {
		t.Errorf("recorder total = %v, want 3.5", got)
	}
	if got := rec.Counter(model.CounterReload, "ok"); got != 1 {
		t.Errorf("recorder reload = %v, want 1", got)
	}
}

func TestBeatsReturnsACopy(t *testing.T) {
	var b beats
	clock := testkit.NewFakeClock(testkit.DefaultStart())
	h := model.NewHeartbeat("x", clock)
	b.set([]model.Heartbeat{h})
	got := b.Heartbeats()
	got[0] = nil
	if again := b.Heartbeats(); len(again) != 1 || again[0] != h {
		t.Fatalf("a caller changed the list: %v", again)
	}
}
