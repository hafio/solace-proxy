package model

import "time"

// RouteOutcome is what the state store publishes for one route (R23, design
// 4.6, 4.10): Dial(node, deadline, cause) or Refuse(reason), with a detail.
// It is a value; build it with DialOutcome and RefuseOutcome.
type RouteOutcome struct {
	Kind OutcomeKind
	// Dial: the node to dial.
	Node NodeID
	// Dial: the earliest of the deadlines the outcome rests on (the end of a
	// hold, the deadline of a conflict-held VPN result, the end of a kept
	// reading; R23). The zero time means none.
	Deadline time.Time
	// Dial: the reason a connection past Deadline gets (R24, E42): signal-lost,
	// ha-conflict or dr-conflict. Empty means signal-lost.
	Cause RefusalReason
	// Dial: true while the outcome rests on a hold of either kind; the route
	// state is then held (design 9).
	OnHold bool
	// Refuse: the reason.
	Reason RefusalReason
	// Detail is free text for /status and logs (R23, R24, E42).
	Detail string
}

// DialOutcome builds a Dial outcome. A zero deadline means none.
func DialOutcome(node NodeID, deadline time.Time, cause RefusalReason) RouteOutcome {
	return RouteOutcome{Kind: OutcomeDial, Node: node, Deadline: deadline, Cause: cause}
}

// RefuseOutcome builds a Refuse outcome.
func RefuseOutcome(reason RefusalReason) RouteOutcome {
	return RouteOutcome{Kind: OutcomeRefuse, Reason: reason}
}

// WithDetail returns a copy that carries the detail text.
func (o RouteOutcome) WithDetail(detail string) RouteOutcome {
	o.Detail = detail
	return o
}

// WithHold returns a copy marked as resting on a hold (route state held).
func (o RouteOutcome) WithHold() RouteOutcome {
	o.OnHold = true
	return o
}

// IsDial reports whether the outcome accepts the connection and dials.
func (o RouteOutcome) IsDial() bool { return o.Kind == OutcomeDial }

// DeadlineCause returns the reason a connection past the deadline gets;
// signal-lost when the outcome names none (R14, R29).
func (o RouteOutcome) DeadlineCause() RefusalReason {
	if o.Cause == "" {
		return ReasonSignalLost
	}
	return o.Cause
}

// At returns the outcome in force for a connection decided at now: a Dial
// whose deadline has been reached becomes a Refuse with the deadline's cause
// (R24, E42), also between rounds. The deadline applies from the deadline
// itself (R14: "in force for new connections from the deadline itself"). Any
// other outcome is returned unchanged.
//
// Boundary rules, side by side: a Dial is refused from its deadline itself
// (R14, R30 point 3: now at or after the deadline); Snapshot.Decide treats a
// snapshot as past valid_until only strictly after it (R28).
func (o RouteOutcome) At(now time.Time) RouteOutcome {
	if o.Kind != OutcomeDial || o.Deadline.IsZero() || now.Before(o.Deadline) {
		return o
	}
	return RefuseOutcome(o.DeadlineCause()).WithDetail(o.Detail)
}

// State returns the route_state label of the outcome: dial, held, or the
// refusal reason (design 9). A Refuse whose reason is not a refusal reason,
// and a zero outcome (no kind), give signal-lost, so no invalid label value
// can come out; the valid mappings are unchanged.
func (o RouteOutcome) State() RouteState {
	switch o.Kind {
	case OutcomeDial:
		if o.OnHold {
			return RouteStateHeld
		}
		return RouteStateDial
	case OutcomeRefuse:
		if o.Reason.Valid() {
			return RouteState(o.Reason)
		}
	}
	return RouteState(ReasonSignalLost)
}
