package model

import (
	"slices"
	"testing"
	"time"
)

func TestSettingsEnumTexts(t *testing.T) {
	t.Run("semp scheme", func(t *testing.T) {
		checkEnum(t, AllSempSchemes(), []string{"https", "http"})
	})
	t.Run("protocol", func(t *testing.T) {
		checkEnum(t, AllProtocols(), []string{"tcp", "tcps", "ws", "wss", "http", "https"})
	})
	t.Run("sni action", func(t *testing.T) {
		checkEnum(t, AllSNIActions(), []string{"reject", "default"})
	})
	t.Run("fd check", func(t *testing.T) {
		checkEnum(t, AllFdChecks(), []string{"enforce", "warn"})
	})
	t.Run("log connections", func(t *testing.T) {
		checkEnum(t, AllLogConnections(), []string{"off", "errors", "all"})
	})
}

func TestNodeSpec(t *testing.T) {
	tests := []struct {
		name      string
		spec      NodeSpec
		wantProbe string
	}{
		{"probe host unset", NodeSpec{Site: "site-a", Name: "a1", Host: "broker-a1.example.internal"}, "broker-a1.example.internal"},
		{"probe host set", NodeSpec{Site: "site-a", Name: "a1", Host: "broker-a1.example.internal", ProbeHost: "mgmt-a1.example.internal"}, "mgmt-a1.example.internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.spec.ProbeAddress(); got != tt.wantProbe {
				t.Errorf("ProbeAddress() = %q, want %q", got, tt.wantProbe)
			}
			if got, want := tt.spec.ID(), (NodeID{Site: "site-a", Name: "a1"}); got != want {
				t.Errorf("ID() = %v, want %v", got, want)
			}
		})
	}
}

// Design 6.4: user_timeout auto is idle + interval * count of that leg (30 s
// at the defaults 15 s / 5 s / 3); 0 sets none; a duration is used as is.
func TestKeepaliveUserTimeout(t *testing.T) {
	def := KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}
	other := KeepaliveLeg{Idle: 60 * time.Second, Interval: 10 * time.Second, Count: 2}
	if got, want := def.AutoUserTimeout(), 30*time.Second; got != want {
		t.Errorf("AutoUserTimeout() = %v, want %v", got, want)
	}
	tests := []struct {
		name string
		spec KeepaliveSpec
		leg  KeepaliveLeg
		want time.Duration
	}{
		{"auto, default leg", KeepaliveSpec{UserTimeoutAuto: true}, def, 30 * time.Second},
		{"auto, own leg", KeepaliveSpec{UserTimeoutAuto: true, UserTimeout: time.Second}, other, 80 * time.Second},
		{"fixed", KeepaliveSpec{UserTimeout: 10 * time.Second}, def, 10 * time.Second},
		{"off", KeepaliveSpec{}, def, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.spec.UserTimeoutFor(tt.leg); got != tt.want {
				t.Errorf("UserTimeoutFor() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Node names are unique per site only, so the override is keyed by node id.
func TestListenerSpecPortFor(t *testing.T) {
	a1 := NodeID{Site: "site-a", Name: "n1"}
	b1 := NodeID{Site: "site-b", Name: "n1"}
	l := ListenerSpec{
		Name:         "orders-smf",
		BackendPort:  55555,
		PortOverride: map[NodeID]int{b1: 55556},
	}
	if got := l.PortFor(a1); got != 55555 {
		t.Errorf("PortFor(%v) = %d, want 55555", a1, got)
	}
	if got := l.PortFor(b1); got != 55556 {
		t.Errorf("PortFor(%v) = %d, want 55556", b1, got)
	}
	if got := (ListenerSpec{BackendPort: 1}).PortFor(a1); got != 1 {
		t.Errorf("PortFor with a nil override map = %d, want 1", got)
	}
}

// RouteIDs fixes the route-table order: listeners in config order, each
// listener's routes in order, then its SNI default.
func TestRouteIDs(t *testing.T) {
	def := &RouteSpec{Name: "sni-default"}
	listeners := []ListenerSpec{
		{Name: "orders-smf", Routes: []RouteSpec{{Name: "main"}}},
		{
			Name:   "tls-shared",
			SNI:    &SNIPolicy{Default: def},
			Routes: []RouteSpec{{Name: "orders"}, {Name: "pay"}},
		},
		{Name: "tls-nodefault", SNI: &SNIPolicy{}, Routes: []RouteSpec{{Name: "x"}}},
		{Name: "no-routes"},
	}
	want := []RouteID{
		{Listener: "orders-smf", Route: "main"},
		{Listener: "tls-shared", Route: "orders"},
		{Listener: "tls-shared", Route: "pay"},
		{Listener: "tls-shared", Route: "sni-default"},
		{Listener: "tls-nodefault", Route: "x"},
	}
	got := RouteIDs(listeners)
	if !slices.Equal(got, want) {
		t.Errorf("RouteIDs() = %v, want %v", got, want)
	}
	if got := RouteIDs(nil); len(got) != 0 {
		t.Errorf("RouteIDs(nil) = %v, want none", got)
	}
	// RouteSpecs gives the routes themselves, in the same order.
	specs := RouteSpecs(listeners)
	if len(specs) != len(want) {
		t.Fatalf("RouteSpecs() has %d routes, RouteIDs %d", len(specs), len(want))
	}
	for i, r := range specs {
		if r.Name != want[i].Route {
			t.Errorf("RouteSpecs()[%d] is %q, RouteIDs says %v", i, r.Name, want[i])
		}
	}
}

// E52: two routes select the same exactly when their selections are equal;
// the zero target is the default target written out.
func TestRouteSpecSelection(t *testing.T) {
	standby := Target{Site: "active", Node: SelectorStandby}
	for _, tt := range []struct {
		name string
		spec RouteSpec
		want RouteSelection
	}{
		{"zero target", RouteSpec{Name: "sni-0", Host: "a.example", VPN: "orders"}, RouteSelection{VPN: "orders", Target: DefaultTarget()}},
		{"default target", RouteSpec{Name: "sni-1", VPN: "orders", Target: DefaultTarget()}, RouteSelection{VPN: "orders", Target: DefaultTarget()}},
		{"another target, ha mode", RouteSpec{Name: "main", Target: standby}, RouteSelection{Target: standby}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.spec.Selection(); got != tt.want {
				t.Errorf("Selection() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
