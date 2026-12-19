package model

import (
	"net/netip"
	"testing"
	"time"
)

func TestSiteResultConstructors(t *testing.T) {
	until := t0().Add(15 * time.Second)
	tests := []struct {
		name     string
		r        SiteResult
		wantNode NodeName
		wantOK   bool
		wantKind SiteResultKind
		want     SiteState
	}{
		{"resolved", ResolvedResult("a1"), "a1", true, SiteResolved, SiteStateResolved},
		{"held for a silent target", HeldResult("a1", until, ReasonSignalLost), "a1", true, SiteHeld, SiteStateHeld},
		{"held for a conflict", HeldResult("a1", until, ReasonHAConflict), "a1", true, SiteHeld, SiteStateConflictHeld},
		{"unresolved signal-lost", UnresolvedResult(ReasonSignalLost), "", false, SiteUnresolved, SiteStateSignalLost},
		{"unresolved none-active", UnresolvedResult(ReasonNoneActive), "", false, SiteUnresolved, SiteStateNoneActive},
		{"unresolved ha-conflict", UnresolvedResult(ReasonHAConflict), "", false, SiteUnresolved, SiteStateHAConflict},
		// Out-of-list input gives a defined label, never an invalid one.
		{"unresolved with a reason outside the list", UnresolvedResult("made-up"), "", false, SiteUnresolved, SiteStateSignalLost},
		{"unresolved with a route-only reason", UnresolvedResult(ReasonVPNNotUp), "", false, SiteUnresolved, SiteStateSignalLost},
		{"zero result", SiteResult{}, "", false, "", SiteStateSignalLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.r.Kind != tt.wantKind {
				t.Errorf("Kind = %q, want %q", tt.r.Kind, tt.wantKind)
			}
			node, ok := tt.r.ResolvedNode()
			if node != tt.wantNode || ok != tt.wantOK {
				t.Errorf("ResolvedNode() = %q, %v; want %q, %v", node, ok, tt.wantNode, tt.wantOK)
			}
			if got := tt.r.State(); got != tt.want {
				t.Errorf("State() = %q, want %q", got, tt.want)
			}
		})
	}
	h := HeldResult("a1", until, ReasonSignalLost)
	if !h.Until.Equal(until) || h.Cause != ReasonSignalLost {
		t.Errorf("HeldResult = %+v", h)
	}
	u := UnresolvedResult(ReasonNoneActive)
	if u.Reason != ReasonNoneActive {
		t.Errorf("UnresolvedResult = %+v", u)
	}
}

func TestSiteStateLabelsAreInTheFixedList(t *testing.T) {
	// Every state a site result can give is a label of site_ha_state.
	until := t0()
	results := []SiteResult{
		ResolvedResult("n"),
		HeldResult("n", until, ReasonSignalLost),
		HeldResult("n", until, ReasonHAConflict),
		UnresolvedResult(ReasonSignalLost),
		UnresolvedResult(ReasonNoneActive),
		UnresolvedResult(ReasonHAConflict),
	}
	all := AllSiteStates()
	for _, r := range results {
		found := false
		for _, s := range all {
			if s == r.State() {
				found = true
			}
		}
		if !found {
			t.Errorf("state %q of %+v is not in AllSiteStates()", r.State(), r)
		}
	}
}

func TestVPNResultState(t *testing.T) {
	tests := []struct {
		name string
		r    VPNResult
		want VPNState
	}{
		{"active site", VPNResult{ActiveSite: "site-a", StandbySite: "site-b"}, VPNStateResolved},
		{"conflict held", VPNResult{ActiveSite: "site-a", ConflictHeld: true, Deadline: t0()}, VPNStateConflictHeld},
		{"dr-conflict", VPNResult{Reason: ReasonDRConflict}, VPNStateDRConflict},
		{"ha-conflict", VPNResult{Reason: ReasonHAConflict}, VPNStateHAConflict},
		{"signal-lost", VPNResult{Reason: ReasonSignalLost}, VPNStateSignalLost},
		{"none-active", VPNResult{Reason: ReasonNoneActive}, VPNStateNoneActive},
		{"vpn-not-up", VPNResult{Reason: ReasonVPNNotUp}, VPNStateVPNNotUp},
		// Out-of-list input gives a defined label, never an invalid one.
		{"reason outside the list", VPNResult{Reason: "made-up"}, VPNStateSignalLost},
		{"starting is a route reason only", VPNResult{Reason: ReasonStarting}, VPNStateSignalLost},
		{"standby-unavailable is a route reason only", VPNResult{Reason: ReasonStandbyUnavailable}, VPNStateSignalLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.State(); got != tt.want {
				t.Errorf("State() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNodeViewID(t *testing.T) {
	n := NodeView{Spec: NodeSpec{Site: "site-a", Name: "a1"}}
	if got, want := n.ID(), (NodeID{Site: "site-a", Name: "a1"}); got != want {
		t.Errorf("ID() = %v, want %v", got, want)
	}
}

func TestNodeViewCloneIsDeep(t *testing.T) {
	addr := netip.MustParseAddr("192.0.2.10")
	n := NodeView{
		Addresses: Addresses{Host: []netip.Addr{addr}, ProbeHost: []netip.Addr{addr}},
		HasP2a:    true,
		P2a:       P2aOutcome{Entries: []VPNEntry{{VPN: "orders", Kind: ReadingText, LocalStatus: "Up"}}},
		Readings:  []Reading{{Value: ValueUp, Current: true}},
	}
	c := n.clone()
	c.Addresses.Host[0] = netip.MustParseAddr("192.0.2.99")
	c.Addresses.ProbeHost[0] = netip.MustParseAddr("192.0.2.98")
	c.P2a.Entries[0].LocalStatus = "Down"
	c.Readings[0].Value = ValueNotUp
	if n.Addresses.Host[0] != addr || n.Addresses.ProbeHost[0] != addr {
		t.Error("clone shares the address slices with the original")
	}
	if n.P2a.Entries[0].LocalStatus != "Up" {
		t.Error("clone shares the P2a entries with the original")
	}
	if n.Readings[0].Value != ValueUp {
		t.Error("clone shares the readings with the original")
	}
}

func TestSiteAndVPNViewCloneAreDeep(t *testing.T) {
	s := SiteView{InconclusiveNodes: []NodeName{"a1", "a2"}}
	sc := s.clone()
	sc.InconclusiveNodes[0] = "x"
	if s.InconclusiveNodes[0] != "a1" {
		t.Error("SiteView clone shares InconclusiveNodes")
	}
	v := VPNView{Values: []VPNSiteValue{{Site: "site-a", Value: ValueUp}}}
	vc := v.clone()
	vc.Values[0].Value = ValueNone
	if v.Values[0].Value != ValueUp {
		t.Error("VPNView clone shares Values")
	}
}
