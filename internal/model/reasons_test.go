package model

import (
	"slices"
	"testing"
)

func TestReasonTexts(t *testing.T) {
	t.Run("refusal", func(t *testing.T) {
		checkEnum(t, AllRefusalReasons(), []string{
			"starting", "signal-lost", "none-active", "ha-conflict",
			"dr-conflict", "vpn-not-up", "standby-unavailable",
		})
	})
	t.Run("reject", func(t *testing.T) {
		checkEnum(t, AllRejectReasons(), []string{
			"starting", "signal-lost", "none-active", "ha-conflict",
			"dr-conflict", "vpn-not-up", "standby-unavailable",
			"source-denied", "source-not-routable",
			"cap-global", "cap-listener", "cap-source",
			"peek-slots", "dial-slots", "peek-timeout",
			"not-tls", "no-sni", "unknown-sni",
			"handshake-timeout", "dial-failed",
		})
	})
	t.Run("dial error", func(t *testing.T) {
		checkEnum(t, AllDialErrorReasons(), []string{
			"refused", "timeout", "port-exhausted", "other",
			"transparent-denied", "no-address-family",
		})
	})
}

func TestEveryRefusalIsARejectReason(t *testing.T) {
	rejects := AllRejectReasons()
	for _, r := range AllRefusalReasons() {
		if !slices.Contains(rejects, r.Reject()) {
			t.Errorf("refusal %q is not among the reject reasons", r)
		}
		if got := r.Reject().String(); got != r.String() {
			t.Errorf("Reject() text = %q, want %q", got, r)
		}
	}
}

func TestStateTexts(t *testing.T) {
	t.Run("site", func(t *testing.T) {
		checkEnum(t, AllSiteStates(), []string{
			"resolved", "held", "conflict-held", "ha-conflict", "signal-lost", "none-active",
		})
	})
	t.Run("vpn", func(t *testing.T) {
		checkEnum(t, AllVPNStates(), []string{
			"resolved", "conflict-held", "ha-conflict", "dr-conflict",
			"signal-lost", "none-active", "vpn-not-up",
		})
	})
	t.Run("route", func(t *testing.T) {
		checkEnum(t, AllRouteStates(), []string{
			"dial", "held",
			"starting", "signal-lost", "none-active", "ha-conflict",
			"dr-conflict", "vpn-not-up", "standby-unavailable",
		})
	})
}

// The VPN result of R21 never carries starting or standby-unavailable
// (design 9): those belong to routes and slots.
func TestVPNStatesExcludeRouteOnlyReasons(t *testing.T) {
	for _, s := range AllVPNStates() {
		if s == VPNState(ReasonStarting) || s == VPNState(ReasonStandbyUnavailable) {
			t.Errorf("VPN state %q belongs to routes only", s)
		}
	}
}

func TestRefusalReasonValid(t *testing.T) {
	for _, r := range AllRefusalReasons() {
		if !r.Valid() {
			t.Errorf("%q must be valid", r)
		}
	}
	for _, r := range []RefusalReason{"", "source-denied", "Starting", "made-up"} {
		if r.Valid() {
			t.Errorf("%q must not be valid", r)
		}
	}
}
