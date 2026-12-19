package model

// ListenerStatusSource is how the admin endpoint reads the live state of the
// listeners (design 9, 11): internal/proxy implements it, internal/admin
// renders it. The routes' outcomes shown here are the ones the data plane
// applies now, with deadlines and causes.
type ListenerStatusSource interface {
	// ListenerStatuses returns one status per listener, in config order.
	ListenerStatuses() []ListenerStatus
}

// ListenerStatus is the per-listener part of /status (design 9).
type ListenerStatus struct {
	Name     ListenerName
	Bind     string
	Protocol Protocol
	// SourceMode is proxy or client (design 6.7), with the transparent
	// topology next to it (E47).
	SourceMode SourceMode
	Topology   Topology
	// Open is the number of connections open on the listener.
	Open   int64
	Routes []RouteStatus
}

// RouteStatus is one route of a listener in /status: its outcome (target
// node, reason, deadline with its cause) and counters.
type RouteStatus struct {
	ID       RouteID
	Outcome  RouteOutcome
	Counters RouteCounters
}

// RouteCounters are the per-route counters of /status.
type RouteCounters struct {
	// Connections is the number of connections relayed through the route.
	Connections uint64
	// Refused is the number of connections the route reset with a refusal
	// reason.
	Refused uint64
	// TargetChanges is the number of changes of the node the route dials.
	TargetChanges uint64
}
