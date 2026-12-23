package state

import (
	"bytes"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestNewRejectsMissingDependenciesAndBadSettings(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	good := Deps{
		Clock: clock, Recorder: testkit.NewRecorder(), Logger: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
		Limiter: model.NewLogLimiter(clock, time.Minute), Settings: haSettings(),
	}
	if _, err := New(good); err != nil {
		t.Fatalf("New with good dependencies: %v", err)
	}
	for name, strip := range map[string]func(*Deps){
		"clock":    func(d *Deps) { d.Clock = nil },
		"recorder": func(d *Deps) { d.Recorder = nil },
		"logger":   func(d *Deps) { d.Logger = nil },
		"limiter":  func(d *Deps) { d.Limiter = nil },
	} {
		d := good
		strip(&d)
		if s, err := New(d); err == nil || s != nil || !strings.Contains(err.Error(), "pass all four") {
			t.Errorf("without a %s: store %v, error %v", name, s, err)
		}
	}
	d := good
	d.Settings.Probes.Rise = 0
	if s, err := New(d); err == nil || s != nil || !strings.Contains(err.Error(), "rise") {
		t.Errorf("with rise 0: store %v, error %v", s, err)
	}
}

func TestSettingsValidate(t *testing.T) {
	sni := &model.SNIPolicy{Default: &model.RouteSpec{Name: "d", VPN: "nope"}}
	for name, tc := range map[string]struct {
		base   func() Settings
		change func(*Settings)
		want   string
	}{
		"interval":          {haSettings, func(s *Settings) { s.Probes.Interval = 0 }, "interval must be positive"},
		"fall":              {haSettings, func(s *Settings) { s.Probes.Fall = 0 }, "fall at least 1"},
		"negative hold":     {haSettings, func(s *Settings) { s.Resolution.Hold = -sec }, "is negative"},
		"ha with two sites": {haSettings, func(s *Settings) { s.Nodes[1].Site = "b" }, "mode ha needs exactly 1 site"},
		"dr with one site":  {dr11Settings, func(s *Settings) { s.Nodes = s.Nodes[:1] }, "mode dr needs exactly 2 sites"},
		"no mode":           {haSettings, func(s *Settings) { s.Mode = "" }, "is not ha or dr"},
		"empty node name":   {haSettings, func(s *Settings) { s.Nodes[1].Name = "" }, "empty site or name"},
		"a node twice":      {haSettings, func(s *Settings) { s.Nodes[1].Name = "a1" }, "configured twice"},
		"three nodes":       {haSettings, func(s *Settings) { s.Nodes = append(s.Nodes, node("a", "a3")) }, "more than 2 nodes"},
		"a VPN twice":       {dr11Settings, func(s *Settings) { s.VPNs[1].Name = "orders" }, "empty or configured twice"},
		"an empty VPN name": {dr11Settings, func(s *Settings) { s.VPNs[1].Name = "" }, "empty or configured twice"},
		"pinned elsewhere":  {dr11Settings, func(s *Settings) { s.VPNs[0].PinnedSite = "z" }, "pinned_site \"z\" is not a site"},
		"a route twice":     {haSettings, func(s *Settings) { s.Listeners[1].Name = "main" }, "route \"main/r\" is configured twice"},
		"a bad node word":   {haSettings, func(s *Settings) { s.Listeners[0].Routes[0].Target.Node = "primary" }, "is not active or standby"},
		"an unknown site":   {haSettings, func(s *Settings) { s.Listeners[0].Routes[0].Target.Site = "z" }, "target site \"z\""},
		"an unknown VPN":    {dr11Settings, func(s *Settings) { s.Listeners[0].Routes[0].VPN = "billing" }, "VPN \"billing\" is not configured"},
		"a default route":   {dr11Settings, func(s *Settings) { s.Listeners[0].SNI = sni }, "route \"orders/d\""},
		"several at once":   {haSettings, func(s *Settings) { s.Probes.Rise, s.Resolution.Hold = 0, -sec }, "is negative"},
	} {
		t.Run(name, func(t *testing.T) {
			set := tc.base()
			tc.change(&set)
			err := set.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want one that says %q", err, tc.want)
			}
		})
	}
	for name, set := range map[string]Settings{"ha": haSettings(), "dr 1+1": dr11Settings(), "dr 2+2": dr22Settings(), "dr 2+1": dr21Settings()} {
		if err := set.Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestStoreInitialSnapshot(t *testing.T) {
	f := newFixture(t, dr11Settings())
	snap := f.store.Snapshot()
	if snap == nil || !snap.WarmingUp() || !snap.ValidUntil().IsZero() || snap.RouteCount() != 10 {
		t.Fatalf("initial snapshot: warming up %v, valid until %s, %d routes", snap.WarmingUp(), snap.ValidUntil(), snap.RouteCount())
	}
	f.run(step{at: 0, clock: true, decide: "orders=refuse(starting) sitea=refuse(starting)"},
		// Not set: the initial snapshot never turns stale.
		step{at: 600, clock: true, decide: "orders=refuse(starting)"})
	if got := f.logs.String(); got != "" {
		t.Errorf("the store logged before the first round:\n%s", got)
	}
}

func TestStoreDefaultRouteOfListener(t *testing.T) {
	// The SNI default route is an entry of the route table like any other
	// (E52); a route without a target selects active/active.
	set := haSettings()
	set.Listeners[0].SNI = &model.SNIPolicy{Default: &model.RouteSpec{Name: "fallback"}}
	f := newFixture(t, set)
	f.steady("a1=A a2=N")
	snap := f.store.Snapshot()
	ids := model.RouteIDs(set.Listeners)
	if len(ids) != 3 || snap.RouteCount() != 3 {
		t.Fatalf("%d ids, %d routes, want 3", len(ids), snap.RouteCount())
	}
	for i, id := range ids {
		r, _ := snap.Route(model.RouteIndex(i))
		if r.ID != id {
			t.Errorf("route %d is %s, want %s", i, r.ID, id)
		}
	}
	r, _ := snap.Route(1)
	if r.ID.Route != "fallback" || !r.Outcome.IsDial() || r.Outcome.Node.Name != "a1" {
		t.Errorf("the default route: %+v", r)
	}
}

// TestE52SnapshotRoutesCarryWhatTheySelect: every route of a published
// snapshot carries the VPN and target of its settings, the zero target as
// the default one, and a reload that changes them under the same id gives
// the old selection no outcome: a connection that holds the old route table
// is refused and not given the new route's node.
func TestE52SnapshotRoutesCarryWhatTheySelect(t *testing.T) {
	set := dr11Settings()
	set.Listeners[0].Routes[0].Target = model.Target{} // orders: the default target, left out
	f := newFixture(t, set)
	f.steady(steadyDR11)
	decide := func(sel model.RouteSelection) string {
		return f.outcomeText(f.store.Snapshot().Decide(0, model.RouteID{Listener: "orders", Route: "r"}, sel, f.clock.Now()))
	}
	orders := model.RouteSelection{VPN: "orders", Target: model.DefaultTarget()}
	audit := model.RouteSelection{VPN: "audit", Target: model.DefaultTarget()}
	for i, spec := range model.RouteSpecs(set.Listeners) {
		if r, _ := f.store.Snapshot().Route(model.RouteIndex(i)); r.Selects != spec.Selection() {
			t.Errorf("route %s selects %+v, want %+v", r.ID, r.Selects, spec.Selection())
		}
	}
	if got := decide(orders); got != "dial(a1)" {
		t.Errorf("orders before the reload: %s, want dial(a1)", got)
	}
	if got := decide(audit); got != "refuse(starting)" {
		t.Errorf("a table that is ahead of the snapshot: %s, want refuse(starting)", got)
	}
	f.run(step{at: 1, reload: func(s *Settings) {
		s.Listeners = append([]model.ListenerSpec{route("orders", "audit", "active", model.SelectorActive)}, s.Listeners[1:]...)
	}, want: "orders=dial(b1)"})
	if got := decide(audit); got != "dial(b1)" {
		t.Errorf("audit after the reload: %s, want dial(b1)", got)
	}
	if got := decide(orders); got != "refuse(starting)" {
		t.Errorf("a table that is behind the snapshot: %s, want refuse(starting)", got)
	}
}

func TestR26WarmUp(t *testing.T) {
	t.Run("max(rise, fall) rounds", func(t *testing.T) {
		for _, tc := range []struct{ rise, fall, rounds int }{{2, 2, 2}, {2, 3, 3}, {5, 3, 5}, {1, 1, 1}, {2, 4, 4}} {
			set := haSettings()
			set.Probes.Rise, set.Probes.Fall = tc.rise, tc.fall
			f := newFixture(t, set)
			for k := 1; k <= tc.rounds+1; k++ {
				f.run(step{at: float64(3 * k), in: "a1=N a2=N"})
				want := k < tc.rounds
				if got := f.store.Snapshot().WarmingUp(); got != want {
					t.Errorf("rise %d fall %d: after round %d warming up %v, want %v", tc.rise, tc.fall, k, got, want)
				}
				wantRoute := "main=refuse(none-active)"
				if want {
					wantRoute = "main=refuse(starting)"
				}
				f.check(fmt.Sprintf("round %d", k), wantRoute, false)
			}
		}
	})
	t.Run("a route that resolves is served during warm-up", func(t *testing.T) {
		set := haSettings()
		set.Probes.Rise = 1
		f := newFixture(t, set)
		f.run(step{at: 0, in: "a1=A a2=N", want: "warm=true main=dial(a1) mgmt=dial(a2)"})
	})
	t.Run("watchdog rounds count, E32", func(t *testing.T) {
		f := ha(t)
		f.run(step{at: 9, watchdog: true, want: "warm=true main=refuse(starting)"},
			step{at: 18, watchdog: true, want: "warm=false main=refuse(signal-lost)"})
	})
}

// TestR27ResultAskedOfAnotherIdentity: the store takes a reload before the
// prober does (design 7), so a round that is closed in between carries what a
// changed node answered at its old address. The store counts that entry as a
// missing one, a failed U: it is no step of `rise` and no standby seen beside
// the dialled node (R30 point 2, E29, E64).
func TestR27ResultAskedOfAnotherIdentity(t *testing.T) {
	a2 := model.NodeID{Site: "a", Name: "a2"}
	// reloaded is the steady pair after a reload that changed a2's
	// probe_host, and the round of the old probe set at 3 with the answer
	// that a2 gave there.
	reloaded := func(t *testing.T, tokens string) *fixture {
		f := haSteady(t)
		old := f.set.Nodes[1]
		f.run(step{at: 1, reload: func(s *Settings) { s.Nodes[1].ProbeHost = "probe.example" },
			want: "a2=UNKNOWN A=Resolved(a1) A.seen=false"})
		f.moveTo(3)
		r := f.round(3, tokens)
		r.Nodes[1].Spec = old
		if !f.store.Apply(r) {
			t.Fatal("the round of the old probe set was dropped")
		}
		f.check("the round of the old probe set", "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) A.sb=- A.seen=false main=dial(a1)", false)
		n, _ := f.store.Snapshot().Node(a2)
		if n.Sample != FailedSample() || n.RiseCount != 0 || n.P1.Result != "" {
			t.Errorf("a2 took the answer of its old address: %+v", n)
		}
		return f
	}
	t.Run("a stale N does not set the mark", func(t *testing.T) {
		f := reloaded(t, "a1=A a2=N")
		// The new address leads to an active broker: a conflict of a pair
		// that was not seen settled, so nothing is held.
		f.run(
			step{at: 6, in: "a2=A", want: "a2=UNKNOWN A=Resolved(a1) A.seen=false"},
			step{at: 9, want: "a2=ACTIVE A=Unresolved(ha-conflict) A.seen=false main=refuse(ha-conflict)"},
		)
	})
	t.Run("a stale A is no step of rise", func(t *testing.T) {
		f := reloaded(t, "a1=A a2=A")
		f.run(
			step{at: 6, in: "a1=N a2=A", want: "a2=UNKNOWN"},
			step{at: 9, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
}

// TestR27ReloadFallAndIntervalLowerClaimAndKeptEnds: the end of a claim and
// of a kept reading is the last answer's tick + fall * interval + hold. A
// reload that lowers fall or interval lowers both by the new values; one that
// raises them leaves both where they are (R30 point 6, R29, E38, E45).
func TestR27ReloadFallAndIntervalLowerClaimAndKeptEnds(t *testing.T) {
	for _, tc := range []struct {
		name         string
		lower, raise func(*model.ProbeSpec)
	}{
		{"fall", func(p *model.ProbeSpec) { p.Fall = 2 }, func(p *model.ProbeSpec) { p.Fall = 6 }},
		{"interval", func(p *model.ProbeSpec) { p.Interval = 2 * sec }, func(p *model.ProbeSpec) { p.Interval = 10 * sec }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			set := dr11Settings()
			set.Probes.Fall = 3
			f := newFixture(t, set)
			f.steady(steadyDR11)
			ends := func(when string, want float64) {
				t.Helper()
				n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
				rd, ok := FindReading(n.Readings, "orders")
				if !ok || rd.Current || !n.ClaimEnd.Equal(f.at(want)) || !rd.KeptUntil.Equal(f.at(want)) {
					t.Errorf("%s: claim end %s, kept reading %v current %v end %s, want both ends at %v",
						when, f.secs(n.ClaimEnd), ok, rd.Current, f.secs(rd.KeptUntil), want)
				}
			}
			// a1's last answers are of 0: 3 * 3 s + 15 s.
			f.run(step{at: 3, in: "a1=timeout"})
			ends("before the reload", 24)
			// 2 * 3 s + 15 s, or 3 * 2 s + 15 s.
			f.run(step{at: 4, reload: func(s *Settings) { tc.lower(&s.Probes) }})
			ends("lowered", 21)
			f.run(step{at: 5, reload: func(s *Settings) { tc.raise(&s.Probes) }})
			ends("raised", 21)
		})
	}
}

func TestR27Reload(t *testing.T) {
	t.Run("an unchanged node keeps its state", func(t *testing.T) {
		f := dr22(t)
		before, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
		f.run(step{at: 1, reload: func(s *Settings) { s.Nodes[3].Host = "moved.example" },
			want: "a1=ACTIVE a2=NOT_ACTIVE b1=ACTIVE b2=UNKNOWN A=Resolved(a1) A.sb=a2 B=Resolved(b1) B.sb=- @orders=A/B orders=dial(a1) orders.ss=refuse(standby-unavailable)"})
		after, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
		if fmt.Sprintf("%+v", before) != fmt.Sprintf("%+v", after) {
			t.Errorf("a1 changed:\n%+v\n%+v", before, after)
		}
		b2, _ := f.store.Snapshot().Node(model.NodeID{Site: "b", Name: "b2"})
		if b2.Spec.Host != "moved.example" || len(b2.Readings) != 0 || b2.HasP2a || b2.Mate.Known || b2.RiseCount != 0 {
			t.Errorf("the changed node kept state: %+v", b2)
		}
	})
	t.Run("a changed target is signal-lost and never held", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 1, reload: func(s *Settings) { s.Nodes[0].SempPort = 8080 },
			want: "a1=UNKNOWN A=Unresolved(signal-lost) A.prev=- @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost) audit=dial(b1)",
			logs: []string{"INFO " + MsgRouteTarget + "|listener=orders|from=a/a1"}})
		if got := f.rec.Counter(model.CounterRouteTargetChanges, "orders", "r"); got != 2 {
			t.Errorf("route_target_changes_total = %v, want 2 (the first dial and the reload)", got)
		}
	})
	t.Run("a removed node, VPN and route drop their state and their series", func(t *testing.T) {
		f := dr22(t)
		f.run(step{at: 3, in: "a2=N/Up,Down"}) // raises cross-checks of site a
		if _, ok := f.rec.Gauge(model.GaugeNodeHAVerdict, "a", "a2", "not-active"); !ok {
			t.Fatalf("no verdict gauge of a2 before the reload")
		}
		f.run(step{at: 4, reload: func(s *Settings) {
			s.Nodes = []model.NodeSpec{s.Nodes[0], s.Nodes[2], s.Nodes[3]}
			s.VPNs = s.VPNs[:1]
			s.Listeners = vpnRoutes("orders")
		}, want: "A=Resolved(a1) A.sb=- @orders=A/B orders=dial(a1) orders.as=refuse(standby-unavailable) orders.ss=dial(b2)"})
		snap := f.store.Snapshot()
		if len(snap.Nodes()) != 3 || len(snap.VPNs()) != 1 || snap.RouteCount() != 4 {
			t.Errorf("%d nodes, %d VPNs, %d routes", len(snap.Nodes()), len(snap.VPNs()), snap.RouteCount())
		}
		for _, n := range snap.Nodes() {
			if len(n.Readings) != 1 || n.Readings[0].VPN != "orders" {
				t.Errorf("node %s kept readings of a removed VPN: %+v", n.Spec.Name, n.Readings)
			}
		}
		for _, c := range snap.Checks() {
			if c.VPN == "audit" {
				t.Errorf("a check of a removed VPN: %+v", c)
			}
		}
		for name, gone := range map[string]bool{
			"a2 verdict":   has(f.rec.Gauge(model.GaugeNodeHAVerdict, "a", "a2", "not-active")),
			"audit state":  has(f.rec.Gauge(model.GaugeVPNState, "audit", "resolved")),
			"audit value":  has(f.rec.Gauge(model.GaugeVPNSiteValue, "audit", "a", "standby")),
			"audit kept":   has(f.rec.Gauge(model.GaugeVPNSiteValueKept, "audit", "b")),
			"audit hold":   has(f.rec.Gauge(model.GaugeVPNConflictHoldUntil, "audit")),
			"audit absent": has(f.rec.Gauge(model.GaugeVPNAbsent, "audit")),
			"audit route":  has(f.rec.Gauge(model.GaugeRouteState, "audit", "r", "dial")),
			"sitea route":  has(f.rec.Gauge(model.GaugeRouteState, "sitea", "r", "dial")),
		} {
			if gone {
				t.Errorf("the series %s was not forgotten", name)
			}
		}
		if !has(f.rec.Gauge(model.GaugeNodeHAVerdict, "a", "a1", "active")) || !has(f.rec.Gauge(model.GaugeVPNState, "orders", "resolved")) {
			t.Errorf("a series of a kept node or VPN was forgotten")
		}
		f.run(step{at: 6, in: "a1=A/Up b1=A/Standby b2=N/Down", want: "orders=dial(a1) orders.ss=dial(b2)"})
	})
	t.Run("a renamed site", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 1, reload: func(s *Settings) { s.Nodes[1] = node("c", "c1") },
			want: "A=Resolved(a1) C=Unresolved(signal-lost) @orders.val=Up/none @orders=A/- orders=dial(a1) audit=refuse(signal-lost)"})
		if has(f.rec.Gauge(model.GaugeSiteHAState, "b", "resolved")) || has(f.rec.Gauge(model.GaugeSiteHoldUntil, "b")) ||
			has(f.rec.Gauge(model.GaugeVPNSiteValue, "orders", "b", "standby")) {
			t.Errorf("the series of the removed site were not forgotten")
		}
	})
	t.Run("an added node starts UNKNOWN", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 1, reload: func(s *Settings) { s.Nodes = []model.NodeSpec{s.Nodes[0], node("a", "a2"), s.Nodes[1]} },
			want: "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) A.sb=- orders=dial(a1) orders.as=refuse(standby-unavailable)"},
			step{at: 3, in: "a2=N/Down,Down", want: "a2=NOT_ACTIVE A.sb=a2 orders.as=dial(a2)"})
	})
	t.Run("before the first round", func(t *testing.T) {
		f := ha(t)
		f.run(step{at: 0, reload: func(s *Settings) {
			s.Listeners = append(s.Listeners, route("extra", "", "active", model.SelectorActive))
		}, want: "warm=true main=refuse(starting) extra=refuse(starting)"})
		if snap := f.store.Snapshot(); snap.RouteCount() != 3 || !snap.ValidUntil().IsZero() {
			t.Errorf("%d routes, valid until %s", snap.RouteCount(), snap.ValidUntil())
		}
		f.run(step{at: 3, in: "a1=A a2=N"}, step{at: 6, want: "extra=dial(a1)"})
	})
	t.Run("a pinned_site changed before the first round", func(t *testing.T) {
		// Both sites read orders Up, so only the pin tells a pinned VPN (R22)
		// from a DR conflict with nothing held (R21 rule 1). With rise 1 the
		// first round resolves both sites; a route that is not a dial resets
		// with starting until warm-up ends with the round at 6.
		for name, tc := range map[string]struct {
			before, after model.SiteName
			first, later  string
		}{
			"removed": {"a", "", "@orders=refuse(dr-conflict) @orders.ep=0-15:- orders=refuse(starting)", "@orders=refuse(dr-conflict) orders=refuse(dr-conflict)"},
			"added":   {"", "a", "@orders=A/- @orders.open=false orders=dial(a1)", "@orders=A/- orders=dial(a1)"},
			"moved":   {"a", "b", "@orders=B/- @orders.open=false orders=dial(b1)", "@orders=B/- orders=dial(b1)"},
		} {
			t.Run(name, func(t *testing.T) {
				set := dr11Settings()
				set.Probes.Rise = 1
				set.VPNs[0].PinnedSite = tc.before
				f := newFixture(t, set)
				f.run(step{at: -1, reload: func(s *Settings) { s.VPNs[0].PinnedSite = tc.after }, want: "warm=true orders=refuse(starting)"},
					step{at: 0, in: "a1=A/Up,Standby b1=A/Up,Up", want: "A=Resolved(a1) B=Resolved(b1) @orders.val=Up/Up " + tc.first},
					step{at: 3}, step{at: 6, want: "warm=false " + tc.later})
				if v, _ := f.store.Snapshot().VPN("orders"); v.PinnedSite != tc.after {
					t.Errorf("pinned site %q in the snapshot, want %q", v.PinnedSite, tc.after)
				}
			})
		}
	})
	t.Run("a changed hold applies to a hold of R14 that still runs, never to one that has run out", func(t *testing.T) {
		// a1 goes silent: UNKNOWN at 6, held until 21 with hold 15 s.
		silent := func(t *testing.T) *fixture {
			t.Helper()
			f := haSteady(t)
			f.run(step{at: 3, in: "a1=connect"}, step{at: 6, want: "A=Held(a1,21)"},
				step{at: 9}, step{at: 12}, step{at: 15}, step{at: 18, want: "A=Held(a1,21) main=held(a1,21)"})
			return f
		}
		// The site keeps the result of the last round, or it is computed again
		// because its other node changed: the hold is judged alike.
		for name, also := range map[string]func(*Settings){
			"the site is kept": func(*Settings) {},
			"the site changed": func(s *Settings) { s.Nodes[1].Host = "other.example" },
		} {
			hold := func(d time.Duration) func(*Settings) {
				return func(s *Settings) {
					s.Resolution.Hold = d
					also(s)
				}
			}
			t.Run(name, func(t *testing.T) {
				t.Run("run out by the clock, then raised", func(t *testing.T) {
					f := silent(t)
					f.run(
						// The round at 21 is not applied yet; a new connection is
						// refused from the deadline itself (R14, R24).
						step{at: 21.5, clock: true, decide: "main=refuse(signal-lost)"},
						// Judged with the old hold at the commit the hold has
						// ended (E35), and the longer one does not revive it.
						step{at: 21.5, reload: hold(60 * sec), want: "A=Unresolved(signal-lost) A.prev=a1 main=refuse(signal-lost)",
							decide: "main=refuse(signal-lost)"},
						step{at: 21, lag: 1, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
						step{at: 24, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
					)
				})
				t.Run("still running, raised", func(t *testing.T) {
					f := silent(t)
					f.run(
						// Start (6) plus the new value.
						step{at: 20.5, reload: hold(60 * sec), want: "A=Held(a1,66) main=held(a1,66)", decide: "main=held(a1,66)"},
						step{at: 21, want: "A=Held(a1,66) main=held(a1,66)"},
					)
				})
				t.Run("still running, lowered to end before the commit", func(t *testing.T) {
					f := silent(t)
					f.run(
						// Start (6) plus 6 s is 12, before the commit at 19.
						step{at: 19, reload: hold(6 * sec), want: "A=Unresolved(signal-lost) A.prev=a1 main=refuse(signal-lost)"},
						// Raised again, it stays ended.
						step{at: 20, reload: hold(60 * sec), want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
						step{at: 21, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
					)
				})
			})
		}
	})
	t.Run("refused settings leave the running ones in force", func(t *testing.T) {
		f := haSteady(t)
		before := f.store.Snapshot()
		bad := haSettings()
		bad.Probes.Interval = 0
		if err := f.store.Reload(bad); err == nil || !strings.Contains(err.Error(), "reload refused") {
			t.Errorf("Reload with interval 0: %v", err)
		}
		if err := f.store.Reload(dr11Settings()); err == nil || !strings.Contains(err.Error(), "mode changed from \"ha\" to \"dr\"") {
			t.Errorf("Reload with another mode: %v", err)
		}
		if f.store.Snapshot() != before {
			t.Errorf("a refused reload published a snapshot")
		}
		f.run(step{at: 3, want: steadyHA})
	})
	t.Run("changed rise and fall judge the runs against the new values", func(t *testing.T) {
		// The fixture starts with a fall of 3, not the default, so that the
		// reload lowers it while a fall run is counted.
		f := haSteadyFall(t, 3)
		f.run(step{at: 3, in: "a1=timeout", want: "a1=ACTIVE*"},
			// One U in the fall run; with fall 2 the next one ends it.
			step{at: 4, reload: func(s *Settings) { s.Probes.Fall = 2 }, want: "a1=ACTIVE* main=dial(a1)"},
			step{at: 6, want: "a1=UNKNOWN A=Held(a1,21)"},
			// One A counted; with rise 3 two more are needed.
			step{at: 9, in: "a1=A"}, step{at: 10, reload: func(s *Settings) { s.Probes.Rise = 3 }},
			step{at: 12, want: "a1=UNKNOWN"}, step{at: 15, want: "a1=ACTIVE A=Resolved(a1)"})
		// valid_until follows the new fall: (2 + 2) x 3 s.
		if r := f.store.Snapshot().Round(); !r.ValidUntil.Equal(f.at(27)) {
			t.Errorf("valid until %s, want 27", f.secs(r.ValidUntil))
		}
	})
	t.Run("a longer interval extends the validity of the running state, E38", func(t *testing.T) {
		// The state of the round at 0 is valid until 12. The reload at 2 also
		// moves a2 to an address that hangs, so the first round of the new
		// schedule closes at 2 + 29 s only; a1 is dialled until then.
		f := haSteady(t)
		slow := func(s *Settings) {
			s.Nodes[1].Host = "other.example"
			s.Probes.Interval, s.Probes.Semp.Timeout = 30*sec, 30*sec
		}
		f.run(step{at: 2, reload: slow, want: "a1=ACTIVE a2=UNKNOWN main=dial(a1)"},
			step{at: 12.001, clock: true, decide: "main=dial(a1)"},
			step{at: 31, clock: true, decide: "main=dial(a1)"})
		// Counted from the publication at 0, not from the commit: (2 + 2) x 30 s.
		if r := f.store.Snapshot().Round(); !r.ValidUntil.Equal(f.at(120)) || !r.Published.Equal(f.at(0)) {
			t.Errorf("published %s, valid until %s, want 0 and 120", f.secs(r.Published), f.secs(r.ValidUntil))
		}
		f.run(step{at: 120, clock: true, decide: "main=dial(a1)"},
			step{at: 120.001, clock: true, decide: "main=refuse(signal-lost)"})
	})
	t.Run("a shorter interval does not shorten the validity of the running state, E38", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 1, reload: func(s *Settings) { s.Probes.Interval = 2 * sec }},
			step{at: 12, clock: true, decide: "main=dial(a1)"},
			step{at: 12.001, clock: true, decide: "main=refuse(signal-lost)"})
	})
	t.Run("a reload does not revive a state that has run out, E38", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 12.001, reload: func(s *Settings) { s.Probes.Interval = 30 * sec }, decide: "main=refuse(signal-lost)"})
	})
	t.Run("the previous target survives Unresolved results, E33", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 21, want: "A=Unresolved(signal-lost) A.prev=a1"},
			step{at: 24, in: "a1=N", want: "A=Unresolved(none-active) A.prev=a1"},
			// It is cleared when its node changes identity ...
			step{at: 25, reload: func(s *Settings) { s.Nodes[0].Host = "other.example" }, want: "A.prev=-"})
		g := haSteady(t)
		// ... and when its node is removed.
		g.run(step{at: 1, reload: func(s *Settings) { s.Nodes = s.Nodes[1:] }, want: "A=Unresolved(none-active) A.prev=- main=refuse(none-active)"})
	})
}

func has(_ float64, ok bool) bool { return ok }

func TestR28Backstops(t *testing.T) {
	t.Run("a watchdog round gives every node a failed U and keeps the readings", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 9, watchdog: true, want: "a1=ACTIVE* b1=ACTIVE* @orders.val=Up~21/Standby~21 orders=dial(a1,21)"})
		n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
		if n.Sample.Sample != model.SampleU || n.Sample.Detail != "" || n.P1.Result != model.ResultOK || !n.HasP2a ||
			len(n.Readings) != 2 || n.Readings[0].Kind != model.ReadingText || n.Readings[0].Current {
			t.Errorf("node after a watchdog round: %+v", n)
		}
		// The second one in a row is the second miss: the hold of R14 starts,
		// and the kept readings end at 0 + 21.
		f.run(step{at: 18, watchdog: true, want: "a1=UNKNOWN A=Held(a1,33) @orders.val=Up~21/Standby~21 orders=held(a1,21)"},
			step{at: 27, watchdog: true, want: "a1=UNKNOWN A=Held(a1,33) orders=refuse(signal-lost)"})
		// The watchdog says nothing about SEMP itself: no semp-outage.
		if f.store.Snapshot().SempOutage().InForce || f.countLogs("ERROR "+MsgOutage) != 0 {
			t.Errorf("a watchdog round raised semp-outage")
		}
	})
	t.Run("the synthetic U resets a rise run, where pending keeps it", func(t *testing.T) {
		// O5 item 28: a watchdog round is a failed U, not pending.
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=N a2=A", want: "a2=NOT_ACTIVE"}, step{at: 6, watchdog: true, want: "a1=NOT_ACTIVE a2=NOT_ACTIVE"},
			step{at: 9, want: "a1=NOT_ACTIVE a2=NOT_ACTIVE"}, step{at: 12, want: "a2=ACTIVE A=Resolved(a2)"})
		g := haSteady(t)
		g.run(step{at: 3, in: "a1=N a2=A"}, step{at: 6, in: "a2=pending", want: "a2=NOT_ACTIVE"},
			step{at: 9, in: "a2=A", want: "a2=ACTIVE A=Resolved(a2)"})
	})
	t.Run("a real result for a round the watchdog marked is dropped, E37", func(t *testing.T) {
		f := haSteady(t)
		late := f.round(3, "a1=N a2=A") // round 5, still running
		f.moveTo(12)
		if !f.store.Apply(model.RoundResult{Number: 5, Tick: f.at(3), Synthetic: true}) {
			t.Fatalf("the watchdog round was dropped")
		}
		marked := f.store.Snapshot()
		if f.store.Apply(late) {
			t.Errorf("the late result of round 5 was applied")
		}
		if f.store.Apply(model.RoundResult{Number: 4, Tick: f.at(0)}) {
			t.Errorf("a result of an older round was applied")
		}
		if f.store.Snapshot() != marked {
			t.Errorf("a dropped result published a snapshot")
		}
		f.run(step{at: 12, in: "a1=A a2=N", want: "a1=ACTIVE main=dial(a1)"})
		if n := f.store.Snapshot().Round().Number; n != 6 {
			t.Errorf("round number %d, want 6", n)
		}
	})
	t.Run("a round without a result for a node", func(t *testing.T) {
		f := haSteady(t)
		f.moveTo(3)
		r := f.round(3, "")
		r.Nodes = r.Nodes[:1]
		f.store.Apply(r)
		f.check("t=3", "a1=ACTIVE a2=NOT_ACTIVE main=dial(a1)", false)
		n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a2"})
		if n.Sample.Sample != model.SampleU || n.FallRun != 1 {
			t.Errorf("a2 without a result: %+v", n)
		}
	})
}

func TestR30ConflictHold(t *testing.T) {
	t.Run("point1", func(t *testing.T) {
		// Opened at the first conflict round with the deadline tick + hold.
		e, opened := episodeConflict(model.Episode{}, ts(6), 15*sec)
		if !opened || !e.Open || !e.Opened.Equal(ts(6)) || !e.Deadline.Equal(ts(21)) || !e.LastConflict.Equal(ts(6)) {
			t.Errorf("opened episode %+v", e)
		}
		e.RoundsSince = 2
		e, opened = episodeConflict(e, ts(15), 15*sec)
		if opened || !e.Deadline.Equal(ts(21)) || !e.LastConflict.Equal(ts(15)) || e.RoundsSince != 0 {
			t.Errorf("a later conflict round: %+v", e)
		}
		// Closed by the first round at least `hold` after the last conflict
		// round, once `fall` rounds without it were published (E41).
		for _, tc := range []struct {
			at, rounds int
			mayClose   bool
			closed     bool
		}{{27, 2, true, false}, {30, 0, true, false}, {30, 1, true, true}, {30, 1, false, false}, {45, 9, true, true}} {
			q := e
			q.RoundsSince = tc.rounds
			got, closed := episodeQuiet(q, ts(tc.at), 15*sec, 2, tc.mayClose)
			if closed != tc.closed || (closed && got != (model.Episode{})) || (!closed && got.RoundsSince != tc.rounds+1) {
				t.Errorf("quiet round at %d after %d: %+v closed %v, want %v", tc.at, tc.rounds, got, closed, tc.closed)
			}
		}
		if got, closed := episodeQuiet(model.Episode{}, ts(9), 15*sec, 2, true); closed || got != (model.Episode{}) {
			t.Errorf("a quiet round without an episode: %+v %v", got, closed)
		}
		// With a hold shorter than `fall` rounds the rounds decide.
		f := haSteady(t)
		f.run(step{at: 1, reload: func(s *Settings) { s.Resolution.Hold = 3 * sec }}, step{at: 3, in: "a2=A"},
			step{at: 6, want: "A=Held(a1,9,ha-conflict)"}, step{at: 9, in: "a2=N", want: "A=Resolved(a1) A.open=true"},
			step{at: 12, want: "A.open=false"})
	})
	t.Run("point2", func(t *testing.T) {
		// The held target is the dial of the result published last before
		// the run: a Held of R14 counts, a refusal does not (E41). It needs
		// the mark too (H41, E64); the last value says when the mark alone
		// is missing.
		if a, s, missing := heldPicture(VPNInput{Settled: true}); a != "" || s != "" || missing {
			t.Errorf("held picture without a last result: %q %q %v", a, s, missing)
		}
		picture := VPNInput{HasLast: true, Last: model.VPNResult{ActiveSite: "a", StandbySite: "b"}}
		if a, s, missing := heldPicture(picture); a != "" || s != "" || !missing {
			t.Errorf("held picture without the mark: %q %q %v", a, s, missing)
		}
		picture.Settled = true
		if a, s, missing := heldPicture(picture); a != "a" || s != "b" || missing {
			t.Errorf("held picture with the mark: %q %q %v", a, s, missing)
		}
		picture.Last = model.VPNResult{Reason: model.ReasonSignalLost}
		if a, s, missing := heldPicture(picture); a != "" || s != "" || missing {
			t.Errorf("held picture of a refusal: %q %q %v", a, s, missing)
		}
		if n, missing := heldNode(SiteInput{Settled: true}); n != "" || missing {
			t.Errorf("held node without a last result: %q %v", n, missing)
		}
		held := SiteInput{HasLast: true, Last: model.HeldResult("a2", ts(9), model.ReasonSignalLost)}
		if n, missing := heldNode(held); n != "" || !missing {
			t.Errorf("held node of a Held result without the mark: %q %v", n, missing)
		}
		held.Settled = true
		if n, missing := heldNode(held); n != "a2" || missing {
			t.Errorf("held node of a Held result: %q %v", n, missing)
		}
		held.Last = model.UnresolvedResult(model.ReasonNoneActive)
		if n, missing := heldNode(held); n != "" || missing {
			t.Errorf("held node of a refusal: %q %v", n, missing)
		}
	})
	t.Run("point3", func(t *testing.T) {
		// Held until the deadline, refused from it, served at once when the
		// conflict ends on an answer: no hysteresis (O5 item 36).
		f := conflictSC12(t)
		f.run(step{at: 18, want: "A=Held(a1,21,ha-conflict)"}, step{at: 21, want: "A=Unresolved(ha-conflict)"},
			step{at: 24, in: "a1=N", want: "A=Resolved(a2) main=dial(a2)"})
		if got := f.gauge(model.GaugeSiteHAState, "a", "conflict-held"); got != 0 {
			t.Errorf("site_ha_state conflict-held = %v, want 0", got)
		}
	})
	t.Run("point4", func(t *testing.T) {
		// The conflict hold is not bounded by the hold of R14, and a2's
		// being ACTIVE does not end a1's hold during the run (E42: the
		// deadline of a site in a conflict is the deadline of R30).
		f := conflictSC12(t)
		f.run(step{at: 9, in: "a1=timeout"}, step{at: 12, want: "a1=UNKNOWN A=Held(a1,21,ha-conflict)"})
		s, _ := f.store.Snapshot().Site("a")
		if !s.HoldStart.Equal(f.at(12)) {
			t.Errorf("a1's hold start %s, want 12", f.secs(s.HoldStart))
		}
	})
	t.Run("point5", func(t *testing.T) {
		for name, tc := range map[string]struct {
			latest model.Sample
			end    int
			want   bool
		}{
			"A inside the claim end": {model.SampleA, 33, true},
			"A at the claim end":     {model.SampleA, 30, false},
			"N ends the claim":       {model.SampleN, 33, false},
			"X ends the claim":       {model.SampleX, 33, false},
			"no answer yet":          {"", 33, false},
		} {
			if got := Claims(tc.latest, ts(tc.end), ts(30)); got != tc.want {
				t.Errorf("%s: %v, want %v", name, got, tc.want)
			}
		}
		// A node that reads N ends its claim at once, and a later failure
		// does not bring it back (E45).
		f := conflictSC12(t)
		f.run(step{at: 9, in: "a2=N", want: "a2=ACTIVE* A=Resolved(a1)"},
			step{at: 12, in: "a2=timeout", want: "a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 15, want: "a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"})
	})
	t.Run("point6", func(t *testing.T) {
		open := model.Episode{Open: true, Opened: ts(6), Deadline: ts(21)}
		if got := ShortenDeadline(open, 10*sec); !got.Deadline.Equal(ts(16)) {
			t.Errorf("deadline %s, want 16", got.Deadline)
		}
		if got := ShortenDeadline(open, 60*sec); !got.Deadline.Equal(ts(21)) {
			t.Errorf("a deadline was lengthened to %s", got.Deadline)
		}
		if got := ShortenDeadline(model.Episode{}, sec); got != (model.Episode{}) {
			t.Errorf("a closed episode changed: %+v", got)
		}
		// The reload cases of E44; the others are in TestSC70.
		t.Run("a kept VPN hold whose deadline has passed at the commit", func(t *testing.T) {
			f := dr11(t)
			f.run(step{at: 3, in: "b1=A/Up,Up", want: "@orders=held(A/B,18)"}, step{at: 9},
				step{at: 10, reload: func(s *Settings) { s.Resolution.Hold = 5 * sec },
					want: "@orders=refuse(dr-conflict) @orders.ep=3-8:A/B orders=refuse(dr-conflict)", nologs: []string{"WARN"}},
				step{at: 12, want: "@orders=refuse(dr-conflict)", logs: []string{"WARN " + MsgConflictRefuse + "|vpn=orders"}})
		})
		t.Run("the nodes of an HA conflict are inputs of the VPN", func(t *testing.T) {
			f := dr21(t)
			f.run(step{at: 3, in: "a2=A/Up,Standby"}, step{at: 6}, step{at: 12, in: "b1=A/Up,Up"},
				step{at: 21, want: "A=Unresolved(ha-conflict) @orders=held(A/B,27)"},
				// a2 changed: site A is computed again and still conflicts
				// through the kept claims; the VPN is computed again, meets
				// the conflict and keeps no held picture.
				step{at: 22, reload: func(s *Settings) { s.Nodes[1].ProbeHost = "probe.example" },
					want: "a2=UNKNOWN A=Unresolved(ha-conflict) @orders=refuse(dr-conflict) @orders.ep=12-27:- orders=refuse(dr-conflict)"})
		})
		t.Run("a re-evaluation neither opens nor closes an episode", func(t *testing.T) {
			f := conflictSC12(t)
			f.run(step{at: 9, in: "a2=N"}, step{at: 12}, step{at: 15}, step{at: 18},
				// 21 is the round that closes it; a reload at 20 does not.
				step{at: 20, reload: func(s *Settings) { s.Nodes[1].Host = "other.example" }, want: "A.open=true A=Resolved(a1)"},
				step{at: 21, want: "A.open=false"})
		})
	})
	t.Run("point7", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(step{at: 9, want: "A.sb=- mgmt=refuse(standby-unavailable)"})
		f.run(step{at: 21, want: "A.sb=- mgmt=refuse(ha-conflict)"})
	})
	t.Run("point8", func(t *testing.T) {
		// With hold 0 the ERROR of the opening and the WARN fall in the
		// same round (E43).
		set := haSettings()
		set.Resolution.Hold = 0
		f := newFixture(t, set)
		f.steady("a1=A a2=N")
		f.run(step{at: 3, in: "a2=A"},
			step{at: 6, want: "A=Unresolved(ha-conflict) A.ep=6-6:a1",
				logs: []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=a1", "WARN " + MsgConflictRefuse + "|site=a|held=a1"}},
			step{at: 9, nologs: []string{"ERROR", "WARN"}},
			step{at: 12, in: "a2=N", want: "A=Resolved(a1) A.open=true"},
			step{at: 15, want: "A.open=false", logs: []string{"INFO " + MsgEpisodeClosed + "|kind=ha-conflict|site=a"}})
		// The kept claim still lasts `fall * interval` after a node's last
		// A, here 6 + 6 s.
		g := newFixture(t, set)
		g.steady("a1=A a2=N")
		g.run(step{at: 3, in: "a2=A"}, step{at: 6, want: "A=Unresolved(ha-conflict)"},
			step{at: 9, in: "a1=timeout a2=timeout", want: "a1=ACTIVE* a2=ACTIVE* A=Unresolved(ha-conflict)"},
			step{at: 12, want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(signal-lost)"})
	})
	t.Run("point9", func(t *testing.T) {
		// A site in an HA conflict counts Up through a node of its conflict,
		// also on a kept reading, and not once that reading has ended.
		f := dr21(t)
		f.run(step{at: 3, in: "a2=A/Up,Standby"}, step{at: 6}, step{at: 9}, step{at: 12, in: "a1=A/timeout a2=A/timeout b1=A/Up,Up"},
			step{at: 21, want: "A=Unresolved(ha-conflict) @orders.val=none/Up @orders=held(A/B,27)"},
			step{at: 27, want: "@orders=refuse(dr-conflict)"},
			// The kept Up of a1 and a2 ends at 9 + 21.
			step{at: 30, want: "A=Unresolved(ha-conflict) @orders.val=none/Up @orders=B/- orders=dial(b1)"})
	})
}

func TestStoreSnapshotImmutability(t *testing.T) {
	f := dr22(t)
	dump := func(s *model.Snapshot) string {
		return fmt.Sprintf("%+v|%+v|%+v|%+v|%+v|%+v|%+v", s.Round(), s.Nodes(), s.Sites(), s.VPNs(), s.Routes(), s.Checks(), s.SempOutage())
	}
	old := f.store.Snapshot()
	before := dump(old)
	// Readers on other goroutines while the store applies rounds and reloads.
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				s := f.store.Snapshot()
				for i, r := range s.Routes() {
					s.Decide(model.RouteIndex(i), r.ID, r.Selects, s.Round().Tick)
				}
				_ = dump(s)
			}
		}()
	}
	f.run(step{at: 3, in: "a1=timeout b1=A/Up,Up"}, step{at: 6}, step{at: 9, in: "a2=A/Up,Standby"},
		step{at: 10, reload: func(s *Settings) { s.Resolution.Hold = 5 * sec }},
		step{at: 12}, step{at: 15, watchdog: true}, step{at: 18, in: steadyDR22}, step{at: 21})
	close(stop)
	wg.Wait()
	if after := dump(old); after != before {
		t.Errorf("a published snapshot changed:\n%s\n%s", before, after)
	}
	// What a reader gets is its own copy.
	nodes := old.Nodes()
	nodes[0].Verdict = model.VerdictExcluded
	if dump(old) != before {
		t.Errorf("a change to a returned slice reached the snapshot")
	}
}

func TestStoreMetrics(t *testing.T) {
	f := dr22(t)
	oneHot := func(name string, id model.GaugeID, want string, all []string, labels ...string) {
		t.Helper()
		for _, v := range all {
			got := f.gauge(id, append(append([]string{}, labels...), v)...)
			if (v == want) != (got == 1) || (got != 0 && got != 1) {
				t.Errorf("%s{%s} = %v, want %q set", name, v, got, want)
			}
		}
	}
	verdicts := []string{"unknown", "active", "not-active", "excluded"}
	siteStates := []string{"resolved", "held", "conflict-held", "ha-conflict", "signal-lost", "none-active"}
	vpnStates := []string{"resolved", "conflict-held", "ha-conflict", "dr-conflict", "signal-lost", "none-active", "vpn-not-up"}
	values := []string{"up", "standby", "not-up", "none"}
	oneHot("node_ha_verdict a1", model.GaugeNodeHAVerdict, "active", verdicts, "a", "a1")
	oneHot("node_ha_verdict a2", model.GaugeNodeHAVerdict, "not-active", verdicts, "a", "a2")
	oneHot("site_ha_state", model.GaugeSiteHAState, "resolved", siteStates, "a")
	oneHot("vpn_state", model.GaugeVPNState, "resolved", vpnStates, "orders")
	oneHot("vpn_site_value a", model.GaugeVPNSiteValue, "up", values, "orders", "a")
	oneHot("vpn_site_value b", model.GaugeVPNSiteValue, "standby", values, "orders", "b")
	if f.gauge(model.GaugeRouteState, "orders", "r", "dial") != 1 || f.gauge(model.GaugeRouteState, "orders", "r", "held") != 0 ||
		f.gauge(model.GaugeRouteState, "orders.ss", "r", "dial") != 1 {
		t.Errorf("route_state of a dialled route is not dial")
	}
	if f.gauge(model.GaugeSempOutage) != 0 || f.gauge(model.GaugeVPNConflictHoldUntil, "orders") != 0 ||
		f.gauge(model.GaugeVPNAbsent, "orders") != 0 || f.gauge(model.GaugeVPNSiteValueKept, "orders", "a") != 0 {
		t.Errorf("a gauge of a steady state is not 0")
	}
	// The first dial of each route is its one target change so far.
	if got := f.rec.Counter(model.CounterRouteTargetChanges, "orders", "r"); got != 1 {
		t.Errorf("route_target_changes_total = %v, want 1", got)
	}
	f.run(step{at: 3, in: "b1=A/Up,Up", logs: []string{"INFO " + MsgVPNValue + "|vpn=orders|site=b|value=Up", "INFO " + MsgVPNResult + "|vpn=orders|state=conflict-held"}})
	oneHot("vpn_state", model.GaugeVPNState, "conflict-held", vpnStates, "orders")
	if got := f.gauge(model.GaugeVPNConflictHoldUntil, "orders"); got != float64(f.at(18).Unix()) {
		t.Errorf("vpn_conflict_hold_until = %v, want the Unix time of 18", got)
	}
	if f.gauge(model.GaugeRouteState, "orders", "r", "held") != 1 {
		t.Errorf("route_state of a route on a conflict hold is not held")
	}
	f.run(step{at: 6, in: "a2=A/Up,Standby"}, step{at: 9})
	oneHot("site_ha_state", model.GaugeSiteHAState, "conflict-held", siteStates, "a")
	f.run(step{at: 18, want: "orders=refuse(dr-conflict)"})
	oneHot("vpn_state", model.GaugeVPNState, "dr-conflict", vpnStates, "orders")
	if f.gauge(model.GaugeRouteState, "orders", "r", "dr-conflict") != 1 || f.gauge(model.GaugeVPNConflictHoldUntil, "orders") != 0 {
		t.Errorf("gauges of a refused conflict are wrong")
	}
	// The route moved from a1 to nothing: a second change.
	if got := f.rec.Counter(model.CounterRouteTargetChanges, "orders", "r"); got != 2 {
		t.Errorf("route_target_changes_total = %v, want 2", got)
	}
}

func TestStoreReplyShapes(t *testing.T) {
	f := newFixture(t, dr11Settings())
	p1 := func(role, activity string) model.P1Outcome {
		return model.P1Outcome{Result: model.ResultOK, Role: role, PrimaryActivity: activity}
	}
	entry := func(vpn, status string) model.VPNEntry {
		return model.VPNEntry{VPN: model.VPNName(vpn), Kind: model.ReadingText, LocalStatus: status}
	}
	apply := func(n uint64, a, b model.NodeResult) {
		t.Helper()
		f.moveTo(float64(3 * n))
		a.Spec, b.Spec = f.set.Nodes[0], f.set.Nodes[1]
		a.Node, b.Node = a.Spec.ID(), b.Spec.ID()
		a.HasP2a, b.HasP2a = true, true
		if !f.store.Apply(model.RoundResult{Number: n, Tick: f.at(float64(3 * n)), Nodes: []model.NodeResult{a, b}}) {
			t.Fatalf("round %d was dropped", n)
		}
	}
	addrs := model.Addresses{}
	until := f.at(99)
	// Whitespace is trimmed; the comparison is exact and case-sensitive.
	a := model.NodeResult{P1: p1(" Primary\n", "\tLocal Active "), P2a: model.P2aOutcome{Result: model.ResultOK,
		Entries: []model.VPNEntry{entry("orders", " Up "), {VPN: "audit", Kind: model.ReadingMalformed}}}, Addresses: addrs, BackoffUntil: until}
	b := model.NodeResult{P1: p1("Primary", "Local Active"), P2a: model.P2aOutcome{Result: model.ResultOK,
		Entries: []model.VPNEntry{entry("orders", "standby"), entry("audit", "")}}}
	apply(1, a, b)
	apply(2, a, b)
	f.check("round 2", "a1=ACTIVE b1=ACTIVE @orders.val=Up/not-up @audit.val=not-up/not-up @orders=A/- @audit=refuse(vpn-not-up) "+
		"@audit.absent=false orders=dial(a1)", false)
	n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
	if n.Readings[1].Kind != model.ReadingMalformed || n.P1.Role != " Primary\n" || !n.BackoffUntil.Equal(until) || !n.HasP2a ||
		n.P2a.Result != model.ResultOK || n.LatestAnswer != model.SampleA || !n.LatestAnswerTick.Equal(f.at(6)) || !n.ClaimEnd.Equal(f.at(27)) {
		t.Errorf("node view: %+v", n)
	}
	// An empty list is a complete reply in which every VPN is absent (E34):
	// the prober says so with an entry per VPN that it asked about.
	a.P2a, b.P2a = f.p2aOf("empty"), f.p2aOf("empty")
	if len(a.P2a.Entries) != 2 {
		t.Fatalf("an empty list has %d entries, want one per VPN", len(a.P2a.Entries))
	}
	apply(3, a, b)
	f.check("round 3", "@orders.val=not-up/not-up @orders=refuse(vpn-not-up) @orders.absent=true @audit.absent=true", false)
	// A role or activity in another case is not the word.
	a.P1, b.P1 = p1("primary", "Local Active"), p1("Primary", "LOCAL ACTIVE")
	apply(4, a, b)
	f.check("round 4", "a1=EXCLUDED b1=ACTIVE*", false)
}

func TestStoreFixtures(t *testing.T) {
	// The resolver's parsing-to-verdict path over the captured replies of
	// WO-05 part B. It needs the WO-10 parser and the fixtures; until both
	// exist it skips.
	dir := filepath.Join("..", "probe", "testdata", "lab")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		t.Skipf("no lab fixtures under %s yet (WO-05 part B)", dir)
	}
	t.Skipf("%d lab fixtures are present, but internal/state may not import the WO-10 parser (design 11); "+
		"the replay belongs to a package that may import both", len(entries))
}

// TestStoreInvariants is the seeded randomized test of the invariants of
// design 15: random rounds, watchdog rounds and reloads over a 2 + 2 group,
// with the invariants checked on every published snapshot.
func TestStoreInvariants(t *testing.T) {
	for _, seed := range []int64{1, 7, 20261220} {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			rng := rand.New(rand.NewSource(seed))
			f := newFixture(t, dr22Settings())
			pending := map[string]bool{}
			p1s := []string{"A", "A", "A", "N", "N", "pending", "timeout", "connect"}
			vpns := []string{"Up", "Up", "Standby", "Standby", "Down"}
			for k := 0; k < 400; k++ {
				at := float64(3 * k)
				var tokens []string
				for _, name := range []string{"a1", "a2", "b1", "b2"} {
					p1 := p1s[rng.Intn(len(p1s))]
					if name == "b2" && rng.Intn(40) == 0 {
						p1 = "X"
					}
					// No node has two pending rounds in a row (R3).
					if p1 == "pending" && pending[name] {
						p1 = "timeout"
					}
					pending[name] = p1 == "pending"
					tok := name + "=" + p1
					if p1 == "A" || p1 == "N" || p1 == "X" {
						if rng.Intn(8) == 0 {
							tok += "/timeout"
						} else {
							tok += "/" + vpns[rng.Intn(len(vpns))] + "," + vpns[rng.Intn(len(vpns))]
						}
					}
					tokens = append(tokens, tok)
				}
				st := step{at: at, in: strings.Join(tokens, " "), lag: float64(rng.Intn(3))}
				switch rng.Intn(30) {
				case 0:
					st.watchdog = true
				case 1:
					hold := time.Duration(rng.Intn(21)) * sec
					f.run(step{at: at - 1, reload: func(s *Settings) { s.Resolution.Hold = hold }})
					checkInvariants(t, f, fmt.Sprintf("seed %d reload before round %d", seed, k))
				case 2:
					host := fmt.Sprintf("h%d.example", k)
					i := rng.Intn(4)
					f.run(step{at: at - 1, reload: func(s *Settings) { s.Nodes[i].Host = host }})
					checkInvariants(t, f, fmt.Sprintf("seed %d reload before round %d", seed, k))
				}
				// The state of each site before the round, after any reload,
				// and the mark of each VPN (R30 point 2).
				before := map[model.SiteName]siteBefore{}
				for _, site := range f.store.sites {
					before[site.name] = siteBefore{inRun: site.inRun, previous: site.previous, episode: site.episode, settled: site.settled}
				}
				vpnSettled := map[model.VPNName]bool{}
				for _, v := range f.store.vpns {
					vpnSettled[v.spec.Name] = v.settled
				}
				f.run(st)
				label := fmt.Sprintf("seed %d round %d (%s)", seed, k, st.in)
				checkInvariants(t, f, label)
				checkRoundInvariants(t, f, label, before, vpnSettled)
				if t.Failed() {
					return
				}
			}
		})
	}
}

// siteBefore is the state of a site before a round, which the invariants of
// a round are judged against: whether it is in an unbroken run of conflict
// rounds (R30 point 5), its previous target (E33), its episode and whether
// its pair was seen settled (R30 point 2, E64).
type siteBefore struct {
	inRun    bool
	previous model.NodeName
	episode  model.SiteEpisode
	settled  bool
}

func sameSiteEpisode(a, b model.SiteEpisode) bool {
	return a.Open == b.Open && a.Opened.Equal(b.Opened) && a.Deadline.Equal(b.Deadline) &&
		a.LastConflict.Equal(b.LastConflict) && a.RoundsSince == b.RoundsSince && a.HeldNode == b.HeldNode
}

// checkRoundInvariants checks what a round, as distinct from a reload's
// re-evaluation, must leave, given the state of each site and the mark of
// each VPN before it.
func checkRoundInvariants(t *testing.T, f *fixture, label string, before map[model.SiteName]siteBefore, vpnSettled map[model.VPNName]bool) {
	t.Helper()
	snap := f.store.Snapshot()
	tick := snap.Round().Tick
	bad := func(format string, a ...any) {
		t.Helper()
		t.Errorf("%s: %s", label, fmt.Sprintf(format, a...))
	}
	nodes := map[model.SiteName][]model.NodeView{}
	for _, n := range snap.Nodes() {
		nodes[n.Spec.Site] = append(nodes[n.Spec.Site], n)
	}
	// dials lists the routes and the VPN slots that dial a node of the site.
	dials := func(site model.SiteName) []string {
		var out []string
		for _, r := range snap.Routes() {
			if r.Outcome.IsDial() && r.Outcome.Node.Site == site {
				out = append(out, fmt.Sprintf("route %s to %s", r.ID, r.Outcome.Node))
			}
		}
		for _, v := range snap.VPNs() {
			for _, slot := range model.AllSlots() {
				if o := v.Slots[slot]; o.IsDial() && o.Node.Site == site {
					out = append(out, fmt.Sprintf("VPN %s slot %d to %s", v.Name, slot, o.Node))
				}
			}
		}
		return out
	}
	for _, s := range snap.Sites() {
		was, ns := before[s.Name], nodes[s.Name]
		// R13 rule 1, H40: outside a run, an inconclusive round in which one
		// answer is running resolves the other node, which answered A.
		if s.Inconclusive && len(s.InconclusiveNodes) == 1 && !was.inRun &&
			(s.Result.Kind != model.SiteResolved || s.Result.Node == s.InconclusiveNodes[0]) {
			bad("site %s is inconclusive with %s running and its result is %+v, want Resolved of the other node",
				s.Name, s.InconclusiveNodes[0], s.Result)
		}
		// R13 rule 1, R30 point 1: an inconclusive round is not a conflict
		// round. It opens, continues, re-times and closes no episode, and it
		// counts as a round without the conflict.
		if s.Inconclusive {
			want := was.episode
			if want.Open {
				want.RoundsSince++
			}
			if !sameSiteEpisode(s.Episode, want) {
				bad("site %s: an inconclusive round left the episode %+v, want %+v", s.Name, s.Episode, want)
			}
		}
		// R13 rules 3 and 4: a suspect is resolved only as the previous
		// target, the one the site had before the round.
		if s.Result.Kind == model.SiteResolved && s.Result.Node != was.previous {
			for _, n := range ns {
				if n.Spec.Name == s.Result.Node && n.Suspect {
					bad("site %s resolves the suspect %s, which was not the previous target %q", s.Name, n.Spec.Name, was.previous)
				}
			}
		}
		// Design 15, R30 point 2, E64: a conflict round of a site whose pair
		// was not seen settled before it is never a dial. The episode counts
		// the round as a conflict round when its last conflict round is this
		// tick.
		if s.Episode.Open && s.Episode.LastConflict.Equal(tick) && !was.settled {
			if s.Result.Kind != model.SiteUnresolved || s.Result.Reason != model.ReasonHAConflict {
				bad("site %s is in a conflict round, its pair was not seen settled and its result is %+v, want Unresolved(ha-conflict)", s.Name, s.Result)
			}
			if d := dials(s.Name); len(d) != 0 {
				bad("site %s is in a conflict round, its pair was not seen settled and it is dialled: %v", s.Name, d)
			}
		}
		// Design 15, R30 points 3 and 5: while an episode is open and past
		// its deadline, nothing dials a node of the site unless the conflict
		// has ended. It has not ended while the run goes on with both nodes
		// claiming at the tick, nor when both nodes are ACTIVE on A answers of
		// this round. The out-of-step declaration (3.1) is left out, so the
		// check claims less, never more.
		if len(ns) == 2 && s.Episode.Open && !tick.Before(s.Episode.Deadline) {
			claims := was.inRun && Claims(ns[0].LatestAnswer, ns[0].ClaimEnd, tick) && Claims(ns[1].LatestAnswer, ns[1].ClaimEnd, tick)
			fresh := true
			for _, n := range ns {
				fresh = fresh && n.Verdict == model.VerdictActive && n.Sample.Sample == model.SampleA
			}
			if claims || fresh {
				if s.Result.Kind != model.SiteUnresolved || s.Result.Reason != model.ReasonHAConflict {
					bad("site %s is in a conflict past the deadline of its episode and its result is %+v, want Unresolved(ha-conflict)", s.Name, s.Result)
				}
				if d := dials(s.Name); len(d) != 0 {
					bad("site %s is in a conflict past the deadline of its episode and is dialled: %v", s.Name, d)
				}
			}
		}
	}
	// The same for a VPN (design 15, R30 point 3): the conflict has not ended
	// while both sites' values are Up, current or kept.
	for _, v := range snap.VPNs() {
		// Design 15, R30 point 2, E64: a conflict round of a VPN that was
		// not seen settled before it is never a dial.
		if v.Episode.Open && v.Episode.LastConflict.Equal(tick) && !vpnSettled[v.Name] {
			if v.Result.Reason != model.ReasonDRConflict {
				bad("VPN %s is in a conflict round, was not seen settled and its result is %+v, want dr-conflict", v.Name, v.Result)
			}
			for _, slot := range model.AllSlots() {
				if o := v.Slots[slot]; o.IsDial() {
					bad("VPN %s is in a conflict round, was not seen settled and slot %d dials %s", v.Name, slot, o.Node)
				}
			}
		}
		ups := 0
		for _, val := range v.Values {
			if val.Value == model.ValueUp {
				ups++
			}
		}
		if v.PinnedSite != "" || ups != 2 || !v.Episode.Open || tick.Before(v.Episode.Deadline) {
			continue
		}
		if v.Result.Reason != model.ReasonDRConflict {
			bad("VPN %s is Up at both sites past the deadline of its episode and its result is %+v, want dr-conflict", v.Name, v.Result)
		}
		for _, slot := range model.AllSlots() {
			if o := v.Slots[slot]; o.IsDial() {
				bad("VPN %s is Up at both sites past the deadline of its episode and slot %d dials %s", v.Name, slot, o.Node)
			}
		}
	}
}

// checkInvariants checks the invariants of design 15 on the snapshot
// published last.
func checkInvariants(t *testing.T, f *fixture, label string) {
	t.Helper()
	snap := f.store.Snapshot()
	round := snap.Round()
	bad := func(format string, a ...any) {
		t.Helper()
		t.Errorf("%s: %s", label, fmt.Sprintf(format, a...))
	}
	// valid_until on every snapshot.
	if want := round.Published.Add(time.Duration(f.set.Probes.Fall+2) * f.set.Probes.Interval); !round.ValidUntil.Equal(want) {
		bad("valid until %s, want %s", f.secs(round.ValidUntil), f.secs(want))
	}
	verdict := map[model.NodeID]model.Verdict{}
	// confirmed lists the nodes of a site that are ACTIVE with a latest A.
	confirmed := map[model.SiteName][]model.NodeName{}
	for _, n := range snap.Nodes() {
		verdict[n.Spec.ID()] = n.Verdict
		if n.Suspect != (n.Verdict == model.VerdictActive && n.LatestSettled != model.SampleA) {
			bad("suspect flag of %s is wrong: %+v", n.Spec.Name, n)
		}
		if n.Verdict == model.VerdictActive && n.LatestSettled == model.SampleA {
			confirmed[n.Spec.Site] = append(confirmed[n.Spec.Site], n.Spec.Name)
		}
	}
	sites := map[model.SiteName]model.SiteView{}
	for _, s := range snap.Sites() {
		sites[s.Name] = s
		node, resolved := s.Result.ResolvedNode()
		// R14, E33: the node of a Resolved or Held result is the previous
		// target.
		if resolved && s.Previous != node {
			bad("site %s is %+v and its previous target is %q", s.Name, s.Result, s.Previous)
		}
		// R13 rule 2: outside an HA conflict, a node that is ACTIVE with a
		// latest A, the only one of its site, is the resolved node.
		if c := confirmed[s.Name]; len(c) == 1 && !InHAConflict(s.Result) && (s.Result.Kind != model.SiteResolved || s.Result.Node != c[0]) {
			bad("site %s has the one confirmed node %s and its result is %+v, want Resolved of it", s.Name, c[0], s.Result)
		}
		// R13 rule 1, R30 point 1: an inconclusive round is no conflict
		// round: it did not open the episode and is not its last conflict
		// round.
		if s.Inconclusive && s.Episode.Open && (s.Episode.Opened.Equal(round.Tick) || s.Episode.LastConflict.Equal(round.Tick)) {
			bad("site %s is inconclusive in a round its episode counts as a conflict round: %+v", s.Name, s.Episode)
		}
		switch {
		case s.Result.Kind == model.SiteResolved && verdict[model.NodeID{Site: s.Name, Name: node}] != model.VerdictActive:
			bad("site %s is Resolved to %s, which is not ACTIVE", s.Name, node)
		case s.Result.Kind == model.SiteHeld && !s.Result.Until.After(round.Tick):
			bad("site %s is Held with a deadline at or before the tick: %+v", s.Name, s.Result)
		case s.Result.Kind == model.SiteHeld && s.Result.Cause == model.ReasonHAConflict &&
			(!s.Episode.Open || !s.Result.Until.Equal(s.Episode.Deadline) || s.Episode.HeldNode != node):
			bad("site %s is conflict-held outside its episode: %+v %+v", s.Name, s.Result, s.Episode)
		}
		// R30 point 2, E64: a conflict hold is for a pair that was seen
		// settled. The mark is the store's own state, not in the snapshot.
		if s.Result.Kind == model.SiteHeld && s.Result.Cause == model.ReasonHAConflict && !f.store.site(s.Name).settled {
			bad("site %s is conflict-held and its pair was not seen settled: %+v", s.Name, s.Result)
		}
		if s.Standby != "" {
			if !resolved || s.Standby == node || verdict[model.NodeID{Site: s.Name, Name: s.Standby}] != model.VerdictNotActive || InHAConflict(s.Result) {
				bad("site %s has the standby node %s it must not have: %+v", s.Name, s.Standby, s.Result)
			}
		}
	}
	// R14, E62: the hold belongs to the target. The store keeps a hold start
	// on the site's previous target only, while that node is UNKNOWN and its
	// hold runs, and a site held on a silent target is held on that node
	// until the end of that hold.
	for _, site := range f.store.sites {
		for _, n := range site.nodes {
			if !n.holdStart.IsZero() && (n.spec.Name != site.previous || n.deb.Verdict != model.VerdictUnknown ||
				!HoldRuns(n.holdStart, f.store.hold(), round.Tick)) {
				bad("node %s keeps the hold start %s it must not have (previous target %q, verdict %s)",
					n.spec.Name, f.secs(n.holdStart), site.previous, n.deb.Verdict)
			}
		}
		if r := sites[site.name].Result; r.Kind == model.SiteHeld && r.Cause == model.ReasonSignalLost {
			n := f.store.nodes[model.NodeID{Site: site.name, Name: r.Node}]
			if r.Node != site.previous || n.holdStart.IsZero() || !r.Until.Equal(n.holdStart.Add(f.store.hold())) {
				bad("site %s is held on %s outside the hold of its previous target %q: %+v", site.name, r.Node, site.previous, r)
			}
		}
	}
	for i, r := range snap.Routes() {
		o := r.Outcome
		// One target per route: a dial of a configured node, or a refusal
		// with a reason.
		if o.IsDial() {
			v, known := verdict[o.Node]
			if !known || v == model.VerdictExcluded {
				bad("route %s dials %s, verdict %q", r.ID, o.Node, v)
			}
			if !o.Deadline.IsZero() {
				if !o.Deadline.After(round.Tick) {
					bad("route %s dials past its deadline %s", r.ID, f.secs(o.Deadline))
				}
				// Past a deadline the route refuses with its cause; past
				// valid_until, which comes first, with signal-lost (R28).
				cause := o.DeadlineCause()
				if o.Deadline.After(round.ValidUntil) {
					cause = model.ReasonSignalLost
				}
				if at := snap.Decide(model.RouteIndex(i), r.ID, r.Selects, o.Deadline); at.IsDial() || at.Reason != cause {
					bad("route %s at its deadline: %+v, want %s", r.ID, at, cause)
				}
			}
		} else if !o.Reason.Valid() {
			bad("route %s refuses without a valid reason: %+v", r.ID, o)
		}
		// Past valid_until every route refuses.
		if late := snap.Decide(model.RouteIndex(i), r.ID, r.Selects, round.ValidUntil.Add(time.Nanosecond)); late.IsDial() || late.Reason != model.ReasonSignalLost {
			bad("route %s past valid_until: %+v", r.ID, late)
		}
	}
	for _, v := range snap.VPNs() {
		res := v.Result
		if res.ConflictHeld && (!res.Deadline.After(round.Tick) || !v.Episode.Open || res.ActiveSite != v.Episode.HeldActive) {
			bad("VPN %s is conflict-held outside its episode: %+v %+v", v.Name, res, v.Episode)
		}
		// R30 point 2, E64: the same for a VPN.
		if res.ConflictHeld && !f.store.vpn(v.Name).settled {
			bad("VPN %s is conflict-held and was not seen settled: %+v", v.Name, res)
		}
		seen := map[model.NodeID]model.Slot{}
		for _, slot := range model.AllSlots() {
			o := v.Slots[slot]
			if res.Reason == model.ReasonDRConflict && (o.IsDial() || o.Reason != model.ReasonDRConflict) {
				bad("VPN %s refuses with dr-conflict but slot %d is %+v", v.Name, slot, o)
			}
			if !o.IsDial() {
				continue
			}
			// The four slots of one VPN never share a node.
			if other, dup := seen[o.Node]; dup {
				bad("VPN %s: slots %d and %d share %s", v.Name, other, slot, o.Node)
			}
			seen[o.Node] = slot
			standbySite := slot == model.SlotStandbyActive || slot == model.SlotStandbyStandby
			standbyNode := slot == model.SlotActiveStandby || slot == model.SlotStandbyStandby
			wantSite := res.ActiveSite
			if standbySite {
				wantSite = res.StandbySite
			}
			site := sites[o.Node.Site]
			resolved, _ := site.Result.ResolvedNode()
			switch {
			case o.Node.Site != wantSite || wantSite == "":
				bad("VPN %s slot %d dials site %q, want %q", v.Name, slot, o.Node.Site, wantSite)
			case standbyNode && (o.Node.Name != site.Standby || verdict[o.Node] != model.VerdictNotActive):
				bad("VPN %s slot %d dials %s, which is not the standby node of its site", v.Name, slot, o.Node)
			case !standbyNode && o.Node.Name != resolved:
				bad("VPN %s slot %d dials %s, which is not the resolved node of its site (%+v)", v.Name, slot, o.Node, site.Result)
			}
			if slot == model.SlotActiveActive {
				// The default slot dials only a node whose own reading is Up.
				n, _ := snap.Node(o.Node)
				if !ReadsUp(n.Readings, v.Name, round.Tick) {
					bad("VPN %s: the default slot dials %s, whose own reading is not Up: %+v", v.Name, o.Node, n.Readings)
				}
			}
		}
	}
}
