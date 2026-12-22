package admin

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/hafio/solace-proxy/internal/model"
)

func TestStatusInitialGolden(t *testing.T) {
	r := newRig(t)
	r.status.h.Readiness = model.Readiness{}
	r.snaps.Set(model.NewInitialSnapshot([]model.RouteID{routeID("main", "default")}))
	var l model.ListenerStatus
	l.Name, l.Bind, l.Protocol, l.SourceMode = "main", "127.0.0.1:1", model.ProtocolTCP, model.SourceProxy
	l.Routes = []model.RouteStatus{{ID: routeID("main", "default"), Outcome: model.RefuseOutcome(model.ReasonStarting)}}
	r.ls.ls = []model.ListenerStatus{l}
	w := r.get("/status")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /status = %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	want, err := os.ReadFile("testdata/status_initial.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := w.Body.String(); got != string(want) {
		t.Errorf("/status differs from testdata/status_initial.golden.json\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestStatusEveryFieldOfDesign9(t *testing.T) {
	r := newRig(t)
	now := r.clock.Now()
	tm := func(d time.Duration) string { return fmtTime(now.Add(d)) }
	r.snaps.Set(fullSnapshot(now))
	r.ls.ls = fullListeners(now)
	h := &r.status.h
	h.Build, h.Instance, h.Mode, h.Group = model.BuildInfo{Version: "1.2.3", Commit: "abc1234"}, "host-1", model.ModeDR, "grp"
	h.Readiness, h.ConfigHash = model.Readiness{ListenersBound: true, WarmingUp: true}, "ff00"
	h.Reload = model.ReloadStatus{Result: model.ReloadResultRejected, At: now.Add(-10 * time.Second), ConfigHash: "ee11"}
	w := r.get("/status")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /status = %d", w.Code)
	}
	doc := decode(t, w.Body.String())
	expect(t, doc, [][2]string{
		// header
		{"schema", "1"}, {"version", "1.2.3"}, {"commit", "abc1234"}, {"instance", "host-1"}, {"mode", "dr"}, {"group", "grp"},
		{"ready", "true"}, {"readiness.listeners_bound", "true"}, {"readiness.warming_up", "false"}, {"readiness.draining", "false"},
		{"config_hash", "ff00"}, {"reload.result", "rejected"}, {"reload.at", tm(-10 * time.Second)}, {"reload.config_hash", "ee11"},
		// the last round and the semp-outage flag
		{"round.number", "42"}, {"round.tick", tm(-5 * time.Second)}, {"round.synthetic", "true"},
		{"round.published", tm(-4 * time.Second)}, {"round.valid_until", tm(8 * time.Second)},
		{"semp_outage.in_force", "true"}, {"semp_outage.classes.0.node", "a/n1"}, {"semp_outage.classes.0.class", "timeout"},
		// node a/n1: identity, addresses, role and activities as read, mate, sample, verdict, requests, backoff, readings
		{"nodes.0.site", "a"}, {"nodes.0.name", "n1"}, {"nodes.0.host", "a1.example.net"}, {"nodes.0.probe_host", "a1-mgmt.example.net"},
		{"nodes.0.semp_scheme", "https"}, {"nodes.0.semp_port", "943"},
		{"nodes.0.addresses.host.0", "192.0.2.1"}, {"nodes.0.addresses.probe_host.0", "192.0.2.101"},
		{"nodes.0.addresses.last_good", tm(-30 * time.Second)}, {"nodes.0.addresses.last_error", "lookup failed \"x\"\n</script>"},
		{"nodes.0.role", "Primary"}, {"nodes.0.primary_activity", "Local Active"}, {"nodes.0.backup_activity", "Shutdown"},
		{"nodes.0.mate_active", "true"}, {"nodes.0.mate_router_name", "b-router"},
		{"nodes.0.sample", "U"}, {"nodes.0.sample_detail", "timeout"}, {"nodes.0.verdict", "active"}, {"nodes.0.suspect", "true"},
		{"nodes.0.requests.0.probe", "redundancy"}, {"nodes.0.requests.0.result", "ok"},
		{"nodes.0.requests.0.duration_ms", "120"}, {"nodes.0.requests.0.age_seconds", "4"},
		{"nodes.0.requests.1.probe", "message-vpn"}, {"nodes.0.requests.1.result", "ok"},
		{"nodes.0.requests.1.duration_ms", "1500"}, {"nodes.0.requests.1.age_seconds", "3"},
		{"nodes.0.backoff_until", tm(90 * time.Second)},
		{"nodes.0.readings.0.vpn", "my vpn"}, {"nodes.0.readings.0.kind", "text"}, {"nodes.0.readings.0.local_status", "Up"},
		{"nodes.0.readings.0.enabled", "true"}, {"nodes.0.readings.0.operational", "true"}, {"nodes.0.readings.0.locally_configured", "true"},
		{"nodes.0.readings.0.value", "up"}, {"nodes.0.readings.0.current", "true"}, {"nodes.0.readings.0.age_seconds", "3"},
		{"nodes.0.readings.0.kept_until", tm(40 * time.Second)},
		{"nodes.0.readings.1.vpn", "v2"}, {"nodes.0.readings.1.local_status", "Down"}, {"nodes.0.readings.1.down_reason", "link down"},
		{"nodes.0.readings.1.value", "not-up"}, {"nodes.0.readings.1.current", "false"}, {"nodes.0.readings.1.age_seconds", "70"},
		{"nodes.0.readings.1.kept_until", "<nil>"},
		// node b/n1: no probe host, a mate it cannot read, no P2a, a request that never ended
		{"nodes.1.site", "b"}, {"nodes.1.probe_host", "<nil>"}, {"nodes.1.verdict", "not-active"}, {"nodes.1.suspect", "false"},
		{"nodes.1.sample", "N"}, {"nodes.1.sample_detail", "<nil>"}, {"nodes.1.mate_active", "<nil>"},
		{"nodes.1.requests.0.result", "backoff"}, {"nodes.1.requests.0.age_seconds", "<nil>"}, {"nodes.1.requests.1", "<nil>"},
		{"nodes.1.readings", "[]"}, {"nodes.1.addresses.host", "[]"}, {"nodes.1.backoff_until", "<nil>"},
		// site a: held on signal-lost, with an open conflict episode
		{"sites.0.name", "a"}, {"sites.0.result", "held"}, {"sites.0.state", "held"}, {"sites.0.resolved_node", "n1"}, {"sites.0.standby_node", "n2"},
		{"sites.0.hold.cause", "signal-lost"}, {"sites.0.hold.until", tm(20 * time.Second)}, {"sites.0.hold.seconds_left", "20"},
		{"sites.0.conflict_episode.opened", tm(-100 * time.Second)}, {"sites.0.conflict_episode.deadline", tm(50 * time.Second)},
		{"sites.0.conflict_episode.seconds_left", "50"}, {"sites.0.conflict_episode.held_node", "n1"},
		// site b: unresolved
		{"sites.1.result", "unresolved"}, {"sites.1.state", "none-active"}, {"sites.1.reason", "none-active"},
		{"sites.1.resolved_node", "<nil>"}, {"sites.1.hold", "<nil>"}, {"sites.1.conflict_episode", "<nil>"},
		// site c: held on ha-conflict is the conflict-held state
		{"sites.2.result", "held"}, {"sites.2.state", "conflict-held"}, {"sites.2.hold.cause", "ha-conflict"}, {"sites.2.hold.seconds_left", "10"},
		// VPN "my vpn": values, conflict-held result, episode, four slots
		{"vpns.0.name", "my vpn"}, {"vpns.0.pinned_site", "<nil>"}, {"vpns.0.absent", "true"},
		{"vpns.0.values.0.site", "a"}, {"vpns.0.values.0.value", "up"}, {"vpns.0.values.0.node", "n1"},
		{"vpns.0.values.0.kept", "true"}, {"vpns.0.values.0.kept_until", tm(40 * time.Second)},
		{"vpns.0.values.1.value", "none"}, {"vpns.0.values.1.kept", "false"}, {"vpns.0.values.1.node", "<nil>"},
		{"vpns.0.result.state", "conflict-held"}, {"vpns.0.result.conflict_held", "true"},
		{"vpns.0.result.active_site", "a"}, {"vpns.0.result.standby_site", "b"}, {"vpns.0.result.detail", "held"},
		{"vpns.0.result.deadline", tm(30 * time.Second)}, {"vpns.0.result.seconds_left", "30"},
		{"vpns.0.conflict_episode.opened", tm(-60 * time.Second)}, {"vpns.0.conflict_episode.deadline", tm(30 * time.Second)},
		{"vpns.0.conflict_episode.seconds_left", "30"}, {"vpns.0.conflict_episode.held_active_site", "a"},
		{"vpns.0.conflict_episode.held_standby_site", "b"},
		{"vpns.0.slots.0.slot", "active/active"}, {"vpns.0.slots.0.outcome.state", "held"}, {"vpns.0.slots.0.outcome.kind", "dial"},
		{"vpns.0.slots.0.outcome.node", "a/n1"}, {"vpns.0.slots.0.outcome.deadline", tm(30 * time.Second)},
		{"vpns.0.slots.0.outcome.seconds_left", "30"}, {"vpns.0.slots.0.outcome.cause", "dr-conflict"},
		{"vpns.0.slots.1.slot", "active/standby"}, {"vpns.0.slots.1.outcome.state", "standby-unavailable"},
		{"vpns.0.slots.1.outcome.kind", "refuse"}, {"vpns.0.slots.1.outcome.reason", "standby-unavailable"},
		{"vpns.0.slots.1.outcome.detail", "no standby"},
		{"vpns.0.slots.2.slot", "standby/active"}, {"vpns.0.slots.2.outcome.state", "dial"},
		{"vpns.0.slots.2.outcome.deadline", "<nil>"}, {"vpns.0.slots.2.outcome.cause", "<nil>"},
		{"vpns.0.slots.3.slot", "standby/standby"}, {"vpns.0.slots.3.outcome.state", "none-active"},
		// VPN v2: pinned, refused, no episode
		{"vpns.1.name", "v2"}, {"vpns.1.pinned_site", "a"}, {"vpns.1.absent", "false"}, {"vpns.1.values.0.value", "standby"},
		{"vpns.1.result.state", "vpn-not-up"}, {"vpns.1.result.reason", "vpn-not-up"}, {"vpns.1.result.detail", "x"},
		{"vpns.1.result.conflict_held", "false"}, {"vpns.1.result.seconds_left", "<nil>"}, {"vpns.1.conflict_episode", "<nil>"},
		// listener main (transparent, with the topology): routes with outcome, deadline, cause and counters
		{"listeners.0.name", "main"}, {"listeners.0.bind", "0.0.0.0:55443"}, {"listeners.0.protocol", "tcps"},
		{"listeners.0.source_mode", "client"}, {"listeners.0.topology", "multi-active"}, {"listeners.0.open", "12"},
		{"listeners.0.routes.0.route", "default"}, {"listeners.0.routes.0.outcome.state", "held"},
		{"listeners.0.routes.0.outcome.kind", "dial"}, {"listeners.0.routes.0.outcome.node", "a/n1"},
		{"listeners.0.routes.0.outcome.deadline", tm(20 * time.Second)}, {"listeners.0.routes.0.outcome.seconds_left", "20"},
		{"listeners.0.routes.0.outcome.cause", "ha-conflict"},
		// target_changes comes from the fake listener status here; in production
		// app fills it from the recorder, pinned in internal/integration/smoke_test.go.
		{"listeners.0.routes.0.counters.connections", "5"}, {"listeners.0.routes.0.counters.refused", "2"},
		{"listeners.0.routes.0.counters.target_changes", "1"},
		{"listeners.0.routes.1.route", "sni-x"}, {"listeners.0.routes.1.outcome.state", "vpn-not-up"},
		{"listeners.0.routes.1.outcome.reason", "vpn-not-up"}, {"listeners.0.routes.1.outcome.detail", "d"},
		// listener plain (standard): no topology, a dial without a deadline
		{"listeners.1.name", "plain"}, {"listeners.1.source_mode", "proxy"}, {"listeners.1.topology", "<nil>"},
		{"listeners.1.routes.0.outcome.state", "dial"}, {"listeners.1.routes.0.outcome.deadline", "<nil>"},
	})
}

func TestStatusSecondsLeftFollowTheClock(t *testing.T) {
	r := newRig(t)
	now := r.clock.Now()
	r.snaps.Set(fullSnapshot(now))
	r.clock.Advance(7500 * time.Millisecond)
	doc := decode(t, r.get("/status").Body.String())
	// 20 s hold, 7.5 s later: 12 whole seconds left; ages grow by the same.
	expect(t, doc, [][2]string{{"sites.0.hold.seconds_left", "12"}, {"nodes.0.requests.0.age_seconds", "11"}})
	r.clock.Advance(time.Minute)
	doc = decode(t, r.get("/status").Body.String())
	expect(t, doc, [][2]string{{"sites.0.hold.seconds_left", "0"}, {"sites.0.conflict_episode.seconds_left", "0"}, {"vpns.0.result.seconds_left", "0"}})
}

func TestStatusReadinessComesFromTheSnapshotsWarmUp(t *testing.T) {
	r := newRig(t)
	r.status.h.Readiness = model.Readiness{ListenersBound: true, WarmingUp: true}
	r.snaps.Set(model.NewSnapshot(model.SnapshotData{}))
	expect(t, decode(t, r.get("/status").Body.String()), [][2]string{{"ready", "true"}, {"readiness.warming_up", "false"}})
	r.snaps.Set(model.NewSnapshot(model.SnapshotData{WarmingUp: true}))
	expect(t, decode(t, r.get("/status").Body.String()), [][2]string{{"ready", "false"}, {"readiness.warming_up", "true"}})
}

// A round published while the listener statuses are taken must not leave an
// answer that mixes the old round with listener outcomes of the new one.
func TestStatusReadsAgainWhenTheSnapshotChangedMeanwhile(t *testing.T) {
	r := newRig(t)
	old := model.NewSnapshot(model.SnapshotData{Round: model.Round{Number: 41}})
	next := model.NewSnapshot(model.SnapshotData{Round: model.Round{Number: 42}})
	r.snaps.Set(old)
	r.ls.hook = func(call int) {
		if call == 1 {
			r.snaps.Set(next)
		}
	}
	expect(t, decode(t, r.get("/status").Body.String()), [][2]string{{"round.number", "42"}})
	if r.ls.calls != 2 {
		t.Errorf("listener statuses read %d times, want 2 (once again after the change)", r.ls.calls)
	}
	r.ls.calls = 0
	expect(t, decode(t, r.get("/status").Body.String()), [][2]string{{"round.number", "42"}})
	if r.ls.calls != 1 {
		t.Errorf("listener statuses read %d times with no change, want 1", r.ls.calls)
	}
}

// A reload between the header and the listener statuses must not leave the old
// config_hash above the new listeners.
func TestStatusReadsAgainWhenTheConfigHashChangedMeanwhile(t *testing.T) {
	r := newRig(t)
	r.snaps.Set(model.NewSnapshot(model.SnapshotData{}))
	r.ls.hook = func(call int) {
		if call == 1 {
			r.status.h.ConfigHash = "new-hash"
		}
	}
	expect(t, decode(t, r.get("/status").Body.String()), [][2]string{{"config_hash", "new-hash"}})
	if r.ls.calls != 2 {
		t.Errorf("listener statuses read %d times, want 2 (once again after the change)", r.ls.calls)
	}

	// A hash that never settles: the tries are bounded.
	r.ls.calls = 0
	r.ls.hook = func(call int) { r.status.h.ConfigHash = strings.Repeat("x", call) }
	expect(t, decode(t, r.get("/status").Body.String()), [][2]string{{"config_hash", "xx"}})
	if r.ls.calls != statusTries {
		t.Errorf("listener statuses read %d times, want %d", r.ls.calls, statusTries)
	}
}

func TestStatusHostileBrokerText(t *testing.T) {
	hostile := "Primary\"\n</script><b>\u2028 and \"quoted\" text"
	long := strings.Repeat("y", 300)
	bad := "ok\xff\xfe" + long

	var n model.NodeView
	n.Spec = model.NodeSpec{Site: "a", Name: "n1", Host: "h", SempScheme: model.SchemeHTTPS, SempPort: 1}
	n.P1 = model.P1Outcome{Result: model.ResultOK, Role: hostile, PrimaryActivity: long, BackupActivity: bad}
	n.Mate = model.MateView{Known: true, RouterName: bad}
	n.Addresses.LastError = "x509: certificate is valid for " + long + ", not h"
	n.HasP2a = true
	n.Readings = []model.Reading{
		{VPNEntry: model.VPNEntry{VPN: "my \"vpn\" \\ x", Kind: model.ReadingText, LocalStatus: bad, DownReason: hostile}},
		{VPNEntry: model.VPNEntry{VPN: "v2", Kind: model.ReadingText, DownReason: bad}},
	}
	n2 := n
	n2.Spec.Name = "n2"
	n2.P1.Role = bad
	var v model.VPNView
	v.Name = "my \"vpn\" \\ x"
	v.Result = model.VPNResult{Reason: model.ReasonVPNNotUp, Detail: bad}
	v.Slots[model.SlotActiveActive] = model.RefuseOutcome(model.ReasonVPNNotUp).WithDetail(long)

	r := newRig(t)
	r.snaps.Set(model.NewSnapshot(model.SnapshotData{Nodes: []model.NodeView{n, n2}, VPNs: []model.VPNView{v}}))
	w := r.get("/status")
	body := w.Body.String()
	if strings.Contains(body, "</script>") || strings.Contains(body, "<b>") {
		t.Errorf("an angle bracket of broker text came out raw:\n%s", body)
	}
	if !strings.Contains(body, `\u003c/script\u003e`) {
		t.Errorf("</script> is not escaped as \\u003c/script\\u003e:\n%s", body)
	}
	doc := decode(t, body) // valid JSON: no raw quote or line feed broke the document
	if got := at(doc, "nodes.0.role"); got != hostile {
		t.Errorf("a short hostile role must round-trip through the escaping, got %q", got)
	}
	for _, p := range []string{
		"nodes.0.primary_activity", "nodes.0.backup_activity", "nodes.0.mate_router_name", "nodes.0.addresses.last_error",
		"nodes.0.readings.0.local_status", "nodes.0.readings.0.down_reason", "vpns.0.result.detail", "vpns.0.slots.0.outcome.detail",
		"nodes.1.role", "nodes.0.readings.1.down_reason",
	} {
		s, ok := at(doc, p).(string)
		if !ok || len(s) > model.BrokerTextMax || !utf8.ValidString(s) {
			t.Errorf("%s: %d bytes, valid UTF-8 %v; want a string of at most %d bytes", p, len(s), utf8.ValidString(s), model.BrokerTextMax)
		}
	}
	if got := at(doc, "nodes.0.backup_activity").(string); !strings.HasPrefix(got, "ok\uFFFD") {
		t.Errorf("invalid UTF-8 was not replaced: %q", got)
	}
	if got := at(doc, "vpns.0.name"); got != "my \"vpn\" \\ x" {
		t.Errorf("VPN name did not round-trip: %q", got)
	}
}

func TestStatusHelpers(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := fmtTime(time.Time{}); got != "" {
		t.Errorf("fmtTime(zero) = %q", got)
	}
	if got := fmtTime(now.In(time.FixedZone("x", 7200))); got != "2026-01-01T00:00:00Z" {
		t.Errorf("fmtTime does not give UTC: %q", got)
	}
	if got := secondsLeft(now, now.Add(-time.Second)); got != 0 {
		t.Errorf("secondsLeft past = %d", got)
	}
	if got := secondsLeft(now, now.Add(1999*time.Millisecond)); got != 1 {
		t.Errorf("secondsLeft rounds down: %d", got)
	}
	if got := ageSeconds(now, time.Time{}); got != nil {
		t.Errorf("ageSeconds(zero) = %v", *got)
	}
	if got := ageSeconds(now, now.Add(5*time.Second)); got == nil || *got != 0 {
		t.Errorf("ageSeconds of a future time must be 0, got %v", got)
	}
}
