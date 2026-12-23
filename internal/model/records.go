package model

import (
	"net/netip"
	"slices"
	"time"
)

// The records of design 4.10. They are values: the state store builds new
// ones each round and never changes a published one. Slices inside them are
// copied by Snapshot at its boundary (see snapshot.go).

// Round describes one published round (design 4.2, 4.9).
//
// A reload's re-evaluation is not a round (design 4.2, 7): the snapshot it
// publishes keeps the round number, tick time and publish time of the round it
// rests on, since it carries no new reading (design 4.9). So Published is not
// the commit time of the reload; the watchdog measures from the last round's
// publication and a re-evaluation does not count (design 4.2). ValidUntil is
// kept too, unless the new fall and interval give a later end (E38).
type Round struct {
	Number    uint64    // only grows, across reloads too
	Tick      time.Time // the scheduled tick, on the monotonic clock
	Synthetic bool      // a watchdog round (R28), not a real one
	Published time.Time // publish time of the round
	// ValidUntil is publish time + (fall + 2) * interval (R28), with the
	// larger product when a reload changed the two (E38). The zero time
	// means not set, so not checked: the initial snapshot (design 4.9).
	ValidUntil time.Time
}

// Addresses are the cached addresses of a node (design 4.1, 4.10, E6). The
// data plane dials Host and never resolves on the connection path.
type Addresses struct {
	Host      []netip.Addr
	ProbeHost []netip.Addr // empty when probe_host is not set
	LastGood  time.Time    // time of the last good lookup
	LastError string       // text of the last lookup error, as broker-safe text
}

func (a Addresses) clone() Addresses {
	a.Host = slices.Clone(a.Host)
	a.ProbeHost = slices.Clone(a.ProbeHost)
	return a
}

// P1Outcome is the outcome of the `show redundancy` request (design 4.1,
// 4.10). The strings are as read: broker text, already passed through
// BrokerText by the prober (design 4.1 step 6).
type P1Outcome struct {
	Result          ProbeResult
	Duration        time.Duration
	End             time.Time
	Role            string // active-standby-role; only with ok
	PrimaryActivity string
	BackupActivity  string
	MateRouterName  string
}

// VPNEntry is what a P2a answer says for one configured VPN (design 4.1
// step 4, 4.10).
type VPNEntry struct {
	VPN         VPNName
	Kind        ReadingKind
	LocalStatus string // local-status text; empty unless Kind is ReadingText
	DownReason  string // kept as text for logs and /status, never parsed
	// enabled, operational and locally-configured are kept for /status and
	// never used (R20, F-M8); they are text as read.
	Enabled           string
	Operational       string
	LocallyConfigured string
}

// P2aOutcome is the outcome of the `show message-vpn *` request, whole
// request, pages included (design 4.1, 4.10).
type P2aOutcome struct {
	Result   ProbeResult
	Duration time.Duration
	End      time.Time
	// Entries holds, with ok, one entry per VPN that the request asked about:
	// the VPNs configured when it was started. A VPN that the reply does not
	// list has an entry of Kind ReadingAbsent; a VPN without an entry was not
	// asked about, because a reload added it since (R27).
	Entries   []VPNEntry
	Malformed int // count of malformed items (probe_malformed_items_total)
}

// NodeSample is a node's sample for a round with the detail of a U: the
// failure class, pending or backoff (R8, design 4.3).
type NodeSample struct {
	Sample Sample
	Detail ProbeResult
}

// MateView is what a node's P1 says about its mate (R17, design 4.5). It is
// for display only in v0.1.0.
type MateView struct {
	// Known is false when the own-role virtual router reads neither Local
	// Active nor Mate Active (mate_active is then empty).
	Known bool
	// Active is true when the own-role virtual router reads Mate Active and
	// false when it reads Local Active; meaningful only when Known.
	Active     bool
	RouterName string // mate-router-name as read
}

// Reading is a node's reading of one configured VPN, with its value and its
// currency (R19, R20, R29, design 4.6, 4.10).
type Reading struct {
	VPNEntry
	Value VPNValue
	// Current is true when the node's P2a answered in the round; false means
	// kept (R29).
	Current bool
	// LastCurrent is the tick of the round in which the reading was last
	// current.
	LastCurrent time.Time
	// KeptUntil is the end of a kept reading: set in each current round to its
	// tick + fall * interval + hold, lowered by a reload, never raised (R29);
	// it is set to the tick of the round in which the node stopped being its
	// site's resolved node (R29).
	KeptUntil time.Time
}

// NodeView is the state of one node in a snapshot (design 4.9, 4.10): the
// per-node record of the debounce, the readings and the latest outcomes.
type NodeView struct {
	Spec      NodeSpec
	Addresses Addresses
	Verdict   Verdict
	// Suspect marks ACTIVE without a latest A (ACTIVE*, design 4.4).
	Suspect bool
	// Sample is the node's sample in the latest round.
	Sample NodeSample
	// LatestSettled is the latest sample that is not pending; it decides the
	// "latest A" (scenarios.md 3.1, R13).
	LatestSettled Sample
	RiseCount     int
	FallRun       int
	FallHasN      bool      // the fall run holds an N
	LastA         time.Time // tick of the last A
	// LatestAnswer is the latest answer, A, N or X, and LatestAnswerTick its
	// tick; failures, pending and rounds without an attempt do not change
	// them (claim, R30, E45).
	LatestAnswer     Sample
	LatestAnswerTick time.Time
	// ClaimEnd is set at each A to its tick + fall * interval + hold, lowered
	// by a reload, never raised (R30, E45).
	ClaimEnd time.Time
	// LeftActive is the tick of the round whose verdict left ACTIVE: the hold
	// start (R14).
	LeftActive   time.Time
	BackoffUntil time.Time // auth backoff deadline (R6); zero when none
	Mate         MateView
	P1           P1Outcome
	HasP2a       bool // false in ha mode
	P2a          P2aOutcome
	Readings     []Reading
}

// ID returns the node's id.
func (n NodeView) ID() NodeID { return n.Spec.ID() }

func (n NodeView) clone() NodeView {
	n.Addresses = n.Addresses.clone()
	n.P2a.Entries = slices.Clone(n.P2a.Entries)
	n.Readings = slices.Clone(n.Readings)
	return n
}

// SiteResult is the result of a site for a round (R13, design 4.5):
// Resolved(n), Held(n, until, cause) or Unresolved(reason). Build it with
// ResolvedResult, HeldResult and UnresolvedResult.
type SiteResult struct {
	Kind SiteResultKind
	Node NodeName // Resolved and Held
	// Until is the end of the hold (Held).
	Until time.Time
	// Cause is signal-lost for the hold of R14 and ha-conflict for R30 (Held).
	Cause RefusalReason
	// Reason is the refusal reason (Unresolved).
	Reason RefusalReason
}

// ResolvedResult builds Resolved(node).
func ResolvedResult(node NodeName) SiteResult {
	return SiteResult{Kind: SiteResolved, Node: node}
}

// HeldResult builds Held(node, until, cause).
func HeldResult(node NodeName, until time.Time, cause RefusalReason) SiteResult {
	return SiteResult{Kind: SiteHeld, Node: node, Until: until, Cause: cause}
}

// UnresolvedResult builds Unresolved(reason).
func UnresolvedResult(reason RefusalReason) SiteResult {
	return SiteResult{Kind: SiteUnresolved, Reason: reason}
}

// ResolvedNode returns the site's resolved node: the node of Resolved and of
// Held; ok is false for Unresolved (scenarios.md 3.1).
func (r SiteResult) ResolvedNode() (NodeName, bool) {
	if r.Kind == SiteResolved || r.Kind == SiteHeld {
		return r.Node, true
	}
	return "", false
}

// State returns the site_ha_state label (design 9): Resolved is resolved;
// Held is held with the cause signal-lost and conflict-held with the cause
// ha-conflict; Unresolved(r) is the reason r itself. A reason that is not one
// of signal-lost, none-active and ha-conflict, and a zero result (no kind),
// give signal-lost, so no invalid label value can come out; the valid
// mappings are unchanged.
func (r SiteResult) State() SiteState {
	switch r.Kind {
	case SiteResolved:
		return SiteStateResolved
	case SiteHeld:
		if r.Cause == ReasonHAConflict {
			return SiteStateConflictHeld
		}
		return SiteStateHeld
	case SiteUnresolved:
		switch r.Reason {
		case ReasonSignalLost, ReasonNoneActive, ReasonHAConflict:
			return SiteState(r.Reason)
		}
	}
	return SiteStateSignalLost
}

// Episode is the part of a conflict episode that a site and a VPN share
// (design 4.10, R30, E41): open or not, opening tick, deadline (opening
// tick + hold, shortened by a reload, never lengthened), the tick of the
// last conflict round and the count of rounds since.
type Episode struct {
	Open         bool
	Opened       time.Time
	Deadline     time.Time
	LastConflict time.Time
	RoundsSince  int
}

// SiteEpisode is the conflict episode of a site: the held node or none.
type SiteEpisode struct {
	Episode
	HeldNode NodeName
}

// VPNEpisode is the conflict episode of a VPN: the held picture, the active
// and the standby site of the result published last before the conflict.
type VPNEpisode struct {
	Episode
	HeldActive  SiteName
	HeldStandby SiteName
}

// SiteView is the state of one site in a snapshot (design 4.5, 4.10).
type SiteView struct {
	Name   SiteName
	Result SiteResult
	// Standby is the standby node (R15), empty when none.
	Standby NodeName
	// Previous is the previous target of rules 4 and 5 (E33), empty when none.
	Previous NodeName
	// HoldStart is the tick at which the target's verdict left ACTIVE (R14);
	// zero when no hold started.
	HoldStart time.Time
	// Inconclusive is true when the last published round was inconclusive
	// (R13 rule 1, E48); InconclusiveNodes are the nodes whose answer was then
	// running.
	Inconclusive      bool
	InconclusiveNodes []NodeName
	Episode           SiteEpisode
}

func (s SiteView) clone() SiteView {
	s.InconclusiveNodes = slices.Clone(s.InconclusiveNodes)
	return s
}

// VPNSiteValue is the value of one VPN at one site (design 4.6, 4.10).
type VPNSiteValue struct {
	Site  SiteName
	Value VPNValue
	// Node is the node the value comes from; empty when the value is none.
	Node NodeName
	// Kept is true when the value rests on a kept reading (R29); KeptUntil is
	// then the end of that reading.
	Kept      bool
	KeptUntil time.Time
}

// VPNResult is the result of a VPN over its sites (R21, R22, design 4.6): an
// active site and a standby site, or a refusal reason; while conflict-held
// the held picture with the flag and the deadline (R30).
type VPNResult struct {
	ActiveSite  SiteName // empty when the result is a refusal
	StandbySite SiteName // empty when there is none
	// Reason is the refusal reason; empty when there is an active site.
	Reason RefusalReason
	// ConflictHeld marks the held picture of a DR conflict (R30); Deadline is
	// then the end of the hold.
	ConflictHeld bool
	Deadline     time.Time
	Detail       string // R21, R22
}

// State returns the vpn_state label (design 9): resolved, conflict-held, or
// the reason itself. A reason that is not one of ha-conflict, dr-conflict,
// signal-lost, none-active and vpn-not-up gives signal-lost, so no invalid
// label value can come out; the valid mappings are unchanged.
func (r VPNResult) State() VPNState {
	if r.ConflictHeld {
		return VPNStateConflictHeld
	}
	switch r.Reason {
	case "":
		return VPNStateResolved
	case ReasonHAConflict, ReasonDRConflict, ReasonSignalLost, ReasonNoneActive, ReasonVPNNotUp:
		return VPNState(r.Reason)
	}
	return VPNStateSignalLost
}

// VPNView is the state of one VPN in a snapshot (design 4.6, 4.10).
type VPNView struct {
	Name VPNName
	// PinnedSite is the pinned site (R22); empty for a replicated VPN.
	PinnedSite SiteName
	Values     []VPNSiteValue
	Result     VPNResult
	// Slots holds the outcome of each slot, indexed by Slot (design 4.6).
	Slots   [SlotCount]RouteOutcome
	Episode VPNEpisode
	// Absent is the absent-VPN condition (R4, design 4.11, E23).
	Absent bool
}

func (v VPNView) clone() VPNView {
	v.Values = slices.Clone(v.Values)
	return v
}

// RouteView is the outcome of one route in a snapshot.
type RouteView struct {
	ID RouteID
	// Selects is what the route selected in the settings that Outcome was
	// computed with; Snapshot.Decide compares it with what the caller's route
	// table selects (E52). It is zero in the initial snapshot, where every
	// route refuses.
	Selects RouteSelection
	Outcome RouteOutcome
}

// CheckView is the state of one consistency check (design 4.10, 4.11): per
// site and check, and per VPN for the checks on a VPN (VPN is empty for a
// site check).
type CheckView struct {
	Check       CrossCheck
	Site        SiteName
	VPN         VPNName
	InForce     bool
	Rounds      int  // rounds in a row
	ErrorLogged bool // whether its ERROR was logged
}

// NodeClass is the failure class of one node at the start of a SEMP outage
// (design 4.10, 4.11).
type NodeClass struct {
	Node  NodeID
	Class ProbeResult
}

// SempOutage is the SEMP outage condition (R18, design 4.11): in force or
// not, with the class per node at its start.
type SempOutage struct {
	InForce bool
	Classes []NodeClass
}
