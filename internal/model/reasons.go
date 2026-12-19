package model

// RefusalReason is why a route refuses a new connection (scenarios.md 3.1,
// design 4.6). Removed 2026-12-17: vpn-absent and vpn-not-replicated. A failed
// dial is dial-failed, which is a reject reason, not a refusal.
type RefusalReason string

const (
	ReasonStarting           RefusalReason = "starting"
	ReasonSignalLost         RefusalReason = "signal-lost"
	ReasonNoneActive         RefusalReason = "none-active"
	ReasonHAConflict         RefusalReason = "ha-conflict"
	ReasonDRConflict         RefusalReason = "dr-conflict"
	ReasonVPNNotUp           RefusalReason = "vpn-not-up"
	ReasonStandbyUnavailable RefusalReason = "standby-unavailable"
)

func (r RefusalReason) String() string { return string(r) }

// AllRefusalReasons lists the seven refusal reasons.
func AllRefusalReasons() []RefusalReason {
	return []RefusalReason{
		ReasonStarting, ReasonSignalLost, ReasonNoneActive, ReasonHAConflict,
		ReasonDRConflict, ReasonVPNNotUp, ReasonStandbyUnavailable,
	}
}

// Valid reports whether r is one of the seven refusal reasons.
func (r RefusalReason) Valid() bool {
	for _, v := range AllRefusalReasons() {
		if r == v {
			return true
		}
	}
	return false
}

// Reject returns the reject reason a refusal is counted under: the refusal
// reasons are reject reasons too (design 9).
func (r RefusalReason) Reject() RejectReason { return RejectReason(r) }

// RejectReason is the `reason` label of connection_rejects_total (design 9):
// the refusal reasons, plus the reasons of the accept path (6.1, 6.2, 6.3,
// 6.5, 6.7). source-denied and source-not-routable increment only this
// counter, never connections_total (6.2).
type RejectReason string

const (
	RejectStarting           RejectReason = "starting"
	RejectSignalLost         RejectReason = "signal-lost"
	RejectNoneActive         RejectReason = "none-active"
	RejectHAConflict         RejectReason = "ha-conflict"
	RejectDRConflict         RejectReason = "dr-conflict"
	RejectVPNNotUp           RejectReason = "vpn-not-up"
	RejectStandbyUnavailable RejectReason = "standby-unavailable"
	RejectSourceDenied       RejectReason = "source-denied"
	RejectSourceNotRoutable  RejectReason = "source-not-routable"
	RejectCapGlobal          RejectReason = "cap-global"
	RejectCapListener        RejectReason = "cap-listener"
	RejectCapSource          RejectReason = "cap-source"
	RejectPeekSlots          RejectReason = "peek-slots"
	RejectDialSlots          RejectReason = "dial-slots"
	RejectPeekTimeout        RejectReason = "peek-timeout"
	RejectNotTLS             RejectReason = "not-tls"
	RejectNoSNI              RejectReason = "no-sni"
	RejectUnknownSNI         RejectReason = "unknown-sni"
	RejectHandshakeTimeout   RejectReason = "handshake-timeout"
	RejectDialFailed         RejectReason = "dial-failed"
)

func (r RejectReason) String() string { return string(r) }

// AllRejectReasons lists every reject reason of design 9: the seven refusal
// reasons first, then the others in the order of the design.
func AllRejectReasons() []RejectReason {
	return []RejectReason{
		RejectStarting, RejectSignalLost, RejectNoneActive, RejectHAConflict,
		RejectDRConflict, RejectVPNNotUp, RejectStandbyUnavailable,
		RejectSourceDenied, RejectSourceNotRoutable,
		RejectCapGlobal, RejectCapListener, RejectCapSource,
		RejectPeekSlots, RejectDialSlots, RejectPeekTimeout,
		RejectNotTLS, RejectNoSNI, RejectUnknownSNI,
		RejectHandshakeTimeout, RejectDialFailed,
	}
}

// DialErrorReason is the `reason` label of dial_errors_total (design 6.4,
// 6.7). The last two occur only on a transparent listener.
type DialErrorReason string

const (
	DialRefused           DialErrorReason = "refused"
	DialTimeout           DialErrorReason = "timeout"
	DialPortExhausted     DialErrorReason = "port-exhausted"
	DialOther             DialErrorReason = "other"
	DialTransparentDenied DialErrorReason = "transparent-denied"
	DialNoAddressFamily   DialErrorReason = "no-address-family"
)

func (r DialErrorReason) String() string { return string(r) }

// AllDialErrorReasons lists the dial error reasons.
func AllDialErrorReasons() []DialErrorReason {
	return []DialErrorReason{
		DialRefused, DialTimeout, DialPortExhausted, DialOther,
		DialTransparentDenied, DialNoAddressFamily,
	}
}
