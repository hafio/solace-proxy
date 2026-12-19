package model

// The names below are validated at load by internal/validate (design 3:
// lower-case words, at most 48 characters); model only gives them types so
// that a site name cannot be passed where a node name is wanted.

// SiteName names a site of the group.
type SiteName string

// NodeName names a node inside its site.
type NodeName string

// VPNName names a Message VPN. It is printable ASCII, may hold inner spaces
// and is never sent to a broker (design 3, 4.1).
type VPNName string

// ListenerName names a listener.
type ListenerName string

// RouteName names one route of a listener (the listener itself, or one SNI
// route). The app chooses the names when it builds the route table.
type RouteName string

// NodeID identifies a node across the group. It is comparable, so it can key
// a map.
type NodeID struct {
	Site SiteName
	Name NodeName
}

// String returns "site/node", the form used in logs.
func (n NodeID) String() string {
	return string(n.Site) + "/" + string(n.Name)
}

// IsZero reports whether the id names no node.
func (n NodeID) IsZero() bool {
	return n == NodeID{}
}

// RouteID identifies a route: its listener and its name inside the listener.
type RouteID struct {
	Listener ListenerName
	Route    RouteName
}

// String returns "listener/route", the form used in logs.
func (r RouteID) String() string {
	return string(r.Listener) + "/" + string(r.Route)
}

// RouteIndex is the position of a route in the route table that the app
// builds at load and reload. The connection path looks a route's outcome up
// in the snapshot by this index, without a map access (design 4.9).
type RouteIndex int
