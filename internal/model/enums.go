package model

import "strings"

// Every enumeration here is a string-backed type whose value is the exact
// text of the design: the strings become log fields and /status values (the
// scenarios.md terms) and, through Label, metric label values (design 9). A
// zero value is the empty string, which is no member, so an unset field is
// visible. Each type has an All... function that returns a fresh slice (no
// package-level state) so that a table or a test can list the members.

// labelValues turns a list of enumeration members into label value strings.
func labelValues[T ~string](vs []T) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = string(v)
	}
	return out
}

// lowerHyphen maps a scenarios.md term to its metric label form: lower case,
// with hyphens (design 9: NOT_ACTIVE is not-active, Up is up).
func lowerHyphen(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "_", "-")
}

// Mode is the group mode of design 2 and 3.
type Mode string

const (
	ModeHA Mode = "ha"
	ModeDR Mode = "dr"
)

func (m Mode) String() string { return string(m) }

// AllModes lists the modes.
func AllModes() []Mode { return []Mode{ModeHA, ModeDR} }

// Sample is one node's result for one round (R8, design 4.3).
type Sample string

const (
	SampleA Sample = "A" // active: own-role virtual router "Local Active"
	SampleN Sample = "N" // not active: answered, another activity
	SampleU Sample = "U" // no answer; the detail is the failure class, pending or backoff
	SampleX Sample = "X" // not a messaging node: role other than Primary and Backup (R11)
)

func (s Sample) String() string { return string(s) }

// AllSamples lists the samples.
func AllSamples() []Sample { return []Sample{SampleA, SampleN, SampleU, SampleX} }

// Verdict is the debounced state of a node (R10, design 4.4).
type Verdict string

const (
	VerdictUnknown   Verdict = "UNKNOWN"
	VerdictActive    Verdict = "ACTIVE"
	VerdictNotActive Verdict = "NOT_ACTIVE"
	VerdictExcluded  Verdict = "EXCLUDED"
)

func (v Verdict) String() string { return string(v) }

// Label returns the metric label value of design 9 (NOT_ACTIVE is not-active).
func (v Verdict) Label() string { return lowerHyphen(string(v)) }

// AllVerdicts lists the verdicts.
func AllVerdicts() []Verdict {
	return []Verdict{VerdictUnknown, VerdictActive, VerdictNotActive, VerdictExcluded}
}

// ProbeKind is the kind of a SEMP request (design 4.1): the `probe` label.
type ProbeKind string

const (
	ProbeRedundancy ProbeKind = "redundancy"  // P1
	ProbeMessageVPN ProbeKind = "message-vpn" // P2a
)

func (k ProbeKind) String() string { return string(k) }

// AllProbeKinds lists the request kinds.
func AllProbeKinds() []ProbeKind { return []ProbeKind{ProbeRedundancy, ProbeMessageVPN} }

// ProbeResult is the result of one request kind for one node and round: an
// answer, one of the two non-failures (R3, R6) or a failure class of R5
// (design 4.1). It is the `result` label of probe_total.
type ProbeResult string

const (
	ResultOK       ProbeResult = "ok"
	ResultPending  ProbeResult = "pending"
	ResultBackoff  ProbeResult = "backoff"
	ResultTimeout  ProbeResult = "timeout"
	ResultConnect  ProbeResult = "connect"
	ResultTLS      ProbeResult = "tls"
	ResultAuth     ProbeResult = "auth"
	ResultRedirect ProbeResult = "redirect"
	ResultHTTP     ProbeResult = "http"
	ResultExecute  ProbeResult = "execute"
	ResultParse    ProbeResult = "parse"
)

func (r ProbeResult) String() string { return string(r) }

// AllProbeResults lists every result: ok, pending, backoff, then the failure
// classes.
func AllProbeResults() []ProbeResult {
	return append([]ProbeResult{ResultOK, ResultPending, ResultBackoff}, FailureClasses()...)
}

// FailureClasses lists the failure classes of R5. `pending` and `backoff`
// are not failure classes (design 4.1).
func FailureClasses() []ProbeResult {
	return []ProbeResult{
		ResultTimeout, ResultConnect, ResultTLS, ResultAuth,
		ResultRedirect, ResultHTTP, ResultExecute, ResultParse,
	}
}

// IsFailure reports whether the result is a failure class of R5.
func (r ProbeResult) IsFailure() bool {
	for _, c := range FailureClasses() {
		if r == c {
			return true
		}
	}
	return false
}

// NodeRole is the `active-standby-role` of a node (R11, design 4.3): only
// Primary and Backup are messaging nodes.
type NodeRole string

const (
	RolePrimary NodeRole = "Primary"
	RoleBackup  NodeRole = "Backup"
	RoleOther   NodeRole = "other" // any other role string, for example a monitor node
)

func (r NodeRole) String() string { return string(r) }

// AllNodeRoles lists the roles.
func AllNodeRoles() []NodeRole { return []NodeRole{RolePrimary, RoleBackup, RoleOther} }

// RoleFromText classifies a role string as read from a broker. The match is
// exact and case-sensitive (design 4.1 step 5); the caller has trimmed the
// text of XML whitespace already.
func RoleFromText(s string) NodeRole {
	switch s {
	case string(RolePrimary):
		return RolePrimary
	case string(RoleBackup):
		return RoleBackup
	default:
		return RoleOther
	}
}

// Activity is a virtual-router activity text. The five values are those of
// F-H8; text outside them is another activity (design 4.1 step 5), which
// the records keep as read.
type Activity string

const (
	ActivityLocalActive          Activity = "Local Active"
	ActivityMateActive           Activity = "Mate Active"
	ActivityLocalInactive        Activity = "Local Inactive"
	ActivitySubscriptionsPending Activity = "Subscriptions Pending"
	ActivityShutdown             Activity = "Shutdown"
)

func (a Activity) String() string { return string(a) }

// AllActivities lists the five activity texts of F-H8.
func AllActivities() []Activity {
	return []Activity{
		ActivityLocalActive, ActivityMateActive, ActivityLocalInactive,
		ActivitySubscriptionsPending, ActivityShutdown,
	}
}

// Known reports whether the text is one of the five of F-H8.
func (a Activity) Known() bool {
	for _, k := range AllActivities() {
		if a == k {
			return true
		}
	}
	return false
}

// VPNValue is what a site counts for one VPN (R20, design 4.6).
type VPNValue string

const (
	ValueUp      VPNValue = "Up"
	ValueStandby VPNValue = "Standby"
	ValueNotUp   VPNValue = "not-up"
	ValueNone    VPNValue = "none" // no reading; not a status the broker sent
)

func (v VPNValue) String() string { return string(v) }

// Label returns the metric label value of design 9 (Up is up).
func (v VPNValue) Label() string { return lowerHyphen(string(v)) }

// AllVPNValues lists the values.
func AllVPNValues() []VPNValue {
	return []VPNValue{ValueUp, ValueStandby, ValueNotUp, ValueNone}
}

// ReadingKind says what a P2a answer held for one configured VPN (design
// 4.10): the entry with its text, no entry, or an entry that could not be
// read (design 4.1 step 4).
type ReadingKind string

const (
	ReadingText      ReadingKind = "text"
	ReadingAbsent    ReadingKind = "absent"
	ReadingMalformed ReadingKind = "malformed"
)

func (k ReadingKind) String() string { return string(k) }

// AllReadingKinds lists the kinds.
func AllReadingKinds() []ReadingKind {
	return []ReadingKind{ReadingText, ReadingAbsent, ReadingMalformed}
}

// SiteResultKind is the kind of a site result (R13, design 4.5).
type SiteResultKind string

const (
	SiteResolved   SiteResultKind = "Resolved"
	SiteHeld       SiteResultKind = "Held"
	SiteUnresolved SiteResultKind = "Unresolved"
)

func (k SiteResultKind) String() string { return string(k) }

// AllSiteResultKinds lists the kinds.
func AllSiteResultKinds() []SiteResultKind {
	return []SiteResultKind{SiteResolved, SiteHeld, SiteUnresolved}
}

// OutcomeKind is the kind of a route outcome (R23, design 4.6).
type OutcomeKind string

const (
	OutcomeDial   OutcomeKind = "Dial"
	OutcomeRefuse OutcomeKind = "Refuse"
)

func (k OutcomeKind) String() string { return string(k) }

// AllOutcomeKinds lists the kinds.
func AllOutcomeKinds() []OutcomeKind { return []OutcomeKind{OutcomeDial, OutcomeRefuse} }

// CrossCheck is the `check` label of crosscheck_total (design 4.11, 9).
type CrossCheck string

const (
	CheckSameRole       CrossCheck = "same-role"
	CheckActiveVPNNotUp CrossCheck = "active-vpn-not-up" // WARN and INFO only, never ERROR
	CheckInactiveVPNUp  CrossCheck = "inactive-vpn-up"
	CheckSiteTwoNodesUp CrossCheck = "site-two-nodes-up"
)

func (c CrossCheck) String() string { return string(c) }

// AllCrossChecks lists the four checks.
func AllCrossChecks() []CrossCheck {
	return []CrossCheck{CheckSameRole, CheckActiveVPNNotUp, CheckInactiveVPNUp, CheckSiteTwoNodesUp}
}

// Slot is one of the four slots a route can ask of a VPN (design 4.6). The
// zero value is the default slot, active/active. A route that names a site
// is not a slot (see Target).
type Slot int

const (
	SlotActiveActive Slot = iota
	SlotActiveStandby
	SlotStandbyActive
	SlotStandbyStandby
)

// SlotCount is the number of slots; per-VPN slot arrays have this length.
const SlotCount = 4

// String returns the "site role/node role" text of the design, for example
// "active/standby".
func (s Slot) String() string {
	switch s {
	case SlotActiveActive:
		return "active/active"
	case SlotActiveStandby:
		return "active/standby"
	case SlotStandbyActive:
		return "standby/active"
	case SlotStandbyStandby:
		return "standby/standby"
	default:
		return "invalid"
	}
}

// AllSlots lists the four slots in index order.
func AllSlots() []Slot {
	return []Slot{SlotActiveActive, SlotActiveStandby, SlotStandbyActive, SlotStandbyStandby}
}

// Selector is the `active` or `standby` word of a route target (design 5).
type Selector string

const (
	SelectorActive  Selector = "active"
	SelectorStandby Selector = "standby"
)

func (s Selector) String() string { return string(s) }

// Target is a route's selector: `site` is `active`, `standby` or the name of
// a site; `node` is `active` or `standby` (design 5). The default is
// {active, active}.
type Target struct {
	Site string
	Node Selector
}

// DefaultTarget is the default selector, the active/active slot.
func DefaultTarget() Target {
	return Target{Site: string(SelectorActive), Node: SelectorActive}
}

// Slot returns the slot the target selects; ok is false when the target
// names a site, which has no slot.
func (t Target) Slot() (Slot, bool) {
	var site int
	switch t.Site {
	case string(SelectorActive):
		site = 0
	case string(SelectorStandby):
		site = 1
	default:
		return 0, false
	}
	switch t.Node {
	case SelectorActive:
		return Slot(site * 2), true
	case SelectorStandby:
		return Slot(site*2 + 1), true
	default:
		return 0, false
	}
}

// NamesSite reports whether the target names a site instead of a site role.
func (t Target) NamesSite() bool {
	return t.Site != string(SelectorActive) && t.Site != string(SelectorStandby)
}

// SourceMode is the `upstream_source` of a listener (design 6.7, 9).
type SourceMode string

const (
	SourceProxy  SourceMode = "proxy"  // standard: the broker sees the proxy address
	SourceClient SourceMode = "client" // transparent: the broker sees the client address
)

func (m SourceMode) String() string { return string(m) }

// AllSourceModes lists the modes.
func AllSourceModes() []SourceMode { return []SourceMode{SourceProxy, SourceClient} }

// Topology is the instance-wide `transparent.topology` (design 6.7, E47),
// shown next to the source mode in /status.
type Topology string

const (
	TopologyActivePassive Topology = "active-passive"
	TopologyMultiActive   Topology = "multi-active"
)

func (t Topology) String() string { return string(t) }

// AllTopologies lists the topologies.
func AllTopologies() []Topology { return []Topology{TopologyActivePassive, TopologyMultiActive} }

// ConnectionResult is the `result` label of connections_total (design 9).
type ConnectionResult string

const (
	ConnectionRelayed  ConnectionResult = "relayed"
	ConnectionRejected ConnectionResult = "rejected"
)

func (r ConnectionResult) String() string { return string(r) }

// AllConnectionResults lists the results.
func AllConnectionResults() []ConnectionResult {
	return []ConnectionResult{ConnectionRelayed, ConnectionRejected}
}

// SNIPeekResult is the `result` label of sni_peek_total (design 6.3, 9).
type SNIPeekResult string

const (
	PeekMatched    SNIPeekResult = "matched"
	PeekNoSNI      SNIPeekResult = "no-sni"
	PeekUnknownSNI SNIPeekResult = "unknown-sni"
	PeekNotTLS     SNIPeekResult = "not-tls"
	PeekTimeout    SNIPeekResult = "timeout"
)

func (r SNIPeekResult) String() string { return string(r) }

// AllSNIPeekResults lists the results.
func AllSNIPeekResults() []SNIPeekResult {
	return []SNIPeekResult{PeekMatched, PeekNoSNI, PeekUnknownSNI, PeekNotTLS, PeekTimeout}
}

// ByteDirection is the `direction` label of closed_connection_bytes_total.
type ByteDirection string

const (
	DirectionToUpstream ByteDirection = "to-upstream"
	DirectionToClient   ByteDirection = "to-client"
)

func (d ByteDirection) String() string { return string(d) }

// AllByteDirections lists the directions.
func AllByteDirections() []ByteDirection {
	return []ByteDirection{DirectionToUpstream, DirectionToClient}
}

// The reload_total results as plain strings; ReloadRejected is the result of
// a rejected reload (design 7).
const (
	ReloadOK       = "ok"
	ReloadRejected = "rejected"
)

// ReloadResult is the `result` label of reload_total, and the result of the
// last reload that /status shows (design 7, 9).
type ReloadResult string

const (
	ReloadResultOK       ReloadResult = ReloadOK
	ReloadResultRejected ReloadResult = ReloadRejected
)

func (r ReloadResult) String() string { return string(r) }

// AllReloadResults lists the results.
func AllReloadResults() []ReloadResult {
	return []ReloadResult{ReloadResultOK, ReloadResultRejected}
}

// LocalStatus is a `local-status` text of a VPN in a P2a reply, as design 4.6
// and R20 name them: Up and Standby give the values of the same name; Down,
// Disabled, Unconfigured and any other text give not-up. They are shared by
// state and the fake broker. A reply may carry other text, which stays text.
type LocalStatus string

const (
	LocalStatusUp           LocalStatus = "Up"
	LocalStatusStandby      LocalStatus = "Standby"
	LocalStatusDown         LocalStatus = "Down"
	LocalStatusDisabled     LocalStatus = "Disabled"
	LocalStatusUnconfigured LocalStatus = "Unconfigured"
)

func (s LocalStatus) String() string { return string(s) }

// AllLocalStatuses lists the five texts.
func AllLocalStatuses() []LocalStatus {
	return []LocalStatus{
		LocalStatusUp, LocalStatusStandby, LocalStatusDown,
		LocalStatusDisabled, LocalStatusUnconfigured,
	}
}
