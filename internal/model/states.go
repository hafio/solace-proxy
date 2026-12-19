package model

// The state words of design 9. They are the state names of scenarios.md 3.1
// in lower case with hyphens. They are metric label values only; the
// records use SiteResult, VPNResult and RouteOutcome.

// SiteState is the `state` label of site_ha_state.
type SiteState string

const (
	SiteStateResolved     SiteState = "resolved"
	SiteStateHeld         SiteState = "held"
	SiteStateConflictHeld SiteState = "conflict-held"
	SiteStateHAConflict   SiteState = "ha-conflict"
	SiteStateSignalLost   SiteState = "signal-lost"
	SiteStateNoneActive   SiteState = "none-active"
)

func (s SiteState) String() string { return string(s) }

// AllSiteStates lists the site states.
func AllSiteStates() []SiteState {
	return []SiteState{
		SiteStateResolved, SiteStateHeld, SiteStateConflictHeld,
		SiteStateHAConflict, SiteStateSignalLost, SiteStateNoneActive,
	}
}

// VPNState is the `state` label of vpn_state: the VPN result of R21.
// starting and standby-unavailable belong to routes and slots, not here.
type VPNState string

const (
	VPNStateResolved     VPNState = "resolved"
	VPNStateConflictHeld VPNState = "conflict-held"
	VPNStateHAConflict   VPNState = "ha-conflict"
	VPNStateDRConflict   VPNState = "dr-conflict"
	VPNStateSignalLost   VPNState = "signal-lost"
	VPNStateNoneActive   VPNState = "none-active"
	VPNStateVPNNotUp     VPNState = "vpn-not-up"
)

func (s VPNState) String() string { return string(s) }

// AllVPNStates lists the VPN states.
func AllVPNStates() []VPNState {
	return []VPNState{
		VPNStateResolved, VPNStateConflictHeld, VPNStateHAConflict,
		VPNStateDRConflict, VPNStateSignalLost, VPNStateNoneActive,
		VPNStateVPNNotUp,
	}
}

// RouteState is the `state` label of route_state: dial, held (a dial that
// rests on a hold of either kind) or a refusal reason.
type RouteState string

const (
	RouteStateDial RouteState = "dial"
	RouteStateHeld RouteState = "held"
)

func (s RouteState) String() string { return string(s) }

// AllRouteStates lists dial, held and then the seven refusal reasons.
func AllRouteStates() []RouteState {
	out := []RouteState{RouteStateDial, RouteStateHeld}
	for _, r := range AllRefusalReasons() {
		out = append(out, RouteState(r))
	}
	return out
}
