package model

import (
	"net/netip"
	"time"
)

// Settings are plain structs: app maps the validated config to them and each
// package takes the ones it needs (design 11). They carry no secret: the
// SEMP credentials are file paths, read through internal/secret by the
// package that needs them.

// SempScheme is `probes.semp.scheme`.
type SempScheme string

const (
	SchemeHTTPS SempScheme = "https"
	SchemeHTTP  SempScheme = "http" // needs allow_plaintext
)

func (s SempScheme) String() string { return string(s) }

// AllSempSchemes lists the schemes.
func AllSempSchemes() []SempScheme { return []SempScheme{SchemeHTTPS, SchemeHTTP} }

// NodeSpec is a configured node with its SEMP endpoint, as /status shows its
// identity (design 9): site, name, host, probe host, SEMP scheme and port.
type NodeSpec struct {
	Site SiteName
	Name NodeName
	// Host is the data-plane address.
	Host string
	// ProbeHost is the address for probes; empty means Host.
	ProbeHost  string
	SempScheme SempScheme
	SempPort   int
}

// ID returns the node's id.
func (n NodeSpec) ID() NodeID { return NodeID{Site: n.Site, Name: n.Name} }

// ProbeAddress returns the host that probes use: ProbeHost, or Host when
// ProbeHost is empty.
func (n NodeSpec) ProbeAddress() string {
	if n.ProbeHost != "" {
		return n.ProbeHost
	}
	return n.Host
}

// VPNSpec is a configured VPN (dr mode). PinnedSite is empty for a
// replicated VPN (R22).
type VPNSpec struct {
	Name       VPNName
	PinnedSite SiteName
}

// TLSSpec is `probes.tls`.
type TLSSpec struct {
	CAFile             string // empty: system roots
	ServerName         string // empty: the probe host is the verified name
	InsecureSkipVerify bool
}

// SempSpec is `probes.semp`.
type SempSpec struct {
	Scheme         SempScheme
	Port           int
	AllowPlaintext bool
	Timeout        time.Duration
	UsernameFile   string
	PasswordFile   string
	TLS            TLSSpec
}

// ProbeSpec is the `probes` block (design 3, scenarios.md 3.9).
type ProbeSpec struct {
	Interval   time.Duration
	Rise       int
	Fall       int
	DNSRefresh time.Duration
	Semp       SempSpec
}

// ResolutionSpec is the `resolution` block: one key, the hold (R14, R30).
type ResolutionSpec struct {
	Hold time.Duration
}

// Protocol is a listener's `protocol`.
type Protocol string

const (
	ProtocolTCP   Protocol = "tcp"
	ProtocolTCPS  Protocol = "tcps"
	ProtocolWS    Protocol = "ws"
	ProtocolWSS   Protocol = "wss"
	ProtocolHTTP  Protocol = "http"
	ProtocolHTTPS Protocol = "https"
)

func (p Protocol) String() string { return string(p) }

// AllProtocols lists the protocols.
func AllProtocols() []Protocol {
	return []Protocol{
		ProtocolTCP, ProtocolTCPS, ProtocolWS, ProtocolWSS, ProtocolHTTP, ProtocolHTTPS,
	}
}

// SNIAction is the `no_sni` or `unknown_sni` policy (design 3, 6.3).
type SNIAction string

const (
	SNIReject  SNIAction = "reject"
	SNIDefault SNIAction = "default"
)

func (a SNIAction) String() string { return string(a) }

// AllSNIActions lists the policies.
func AllSNIActions() []SNIAction { return []SNIAction{SNIReject, SNIDefault} }

// RouteSpec is one route of a listener: the listener itself, one SNI route,
// or the SNI default (design 3, 5). VPN is empty in ha mode and for a route
// that names a site (the selector then carries no VPN, design 3).
type RouteSpec struct {
	Name RouteName
	// Host is the SNI host (lower case, optional leading "*."); empty for a
	// route that is not selected by SNI.
	Host   string
	VPN    VPNName
	Target Target
}

// RouteSelection is what a route selects: its VPN and its target. Build it
// with RouteSpec.Selection, which writes the zero target as the default one,
// so that two selections are equal exactly when the routes select the same.
// The route tables and the snapshot both carry it (E52): a route id alone
// does not say what the route means, since SNI routes are named by position.
type RouteSelection struct {
	VPN    VPNName
	Target Target
}

// Selection returns what the route selects; the zero target is the default,
// {active, active} (design 5).
func (r RouteSpec) Selection() RouteSelection {
	t := r.Target
	if t == (Target{}) {
		t = DefaultTarget()
	}
	return RouteSelection{VPN: r.VPN, Target: t}
}

// SNIPolicy is a listener's `sni` block.
type SNIPolicy struct {
	PeekTimeout time.Duration
	NoSNI       SNIAction
	UnknownSNI  SNIAction
	// Default is the route used by a `default` policy; nil when none is set.
	Default *RouteSpec
}

// KeepaliveLeg is the keepalive of one leg of a connection.
type KeepaliveLeg struct {
	Idle     time.Duration
	Interval time.Duration
	Count    int
}

// AutoUserTimeout returns idle + interval * count of the leg, which is what
// `user_timeout: auto` means (design 6.4).
func (k KeepaliveLeg) AutoUserTimeout() time.Duration {
	return k.Idle + k.Interval*time.Duration(k.Count)
}

// KeepaliveSpec is the `keepalive` block. UserTimeout is the fixed value of
// `user_timeout` (0 sets none) and is ignored while UserTimeoutAuto is true.
type KeepaliveSpec struct {
	Client          KeepaliveLeg
	Upstream        KeepaliveLeg
	UserTimeout     time.Duration
	UserTimeoutAuto bool
}

// UserTimeoutFor returns the TCP_USER_TIMEOUT to set on a leg with the given
// keepalive: the leg's own idle + interval * count when the setting is auto,
// else the fixed value; 0 means none (design 6.4).
func (k KeepaliveSpec) UserTimeoutFor(leg KeepaliveLeg) time.Duration {
	if k.UserTimeoutAuto {
		return leg.AutoUserTimeout()
	}
	return k.UserTimeout
}

// FdCheck is the `limits.fd_check` policy (design 8).
type FdCheck string

const (
	FdCheckEnforce FdCheck = "enforce"
	FdCheckWarn    FdCheck = "warn"
)

func (c FdCheck) String() string { return string(c) }

// AllFdChecks lists the policies.
func AllFdChecks() []FdCheck { return []FdCheck{FdCheckEnforce, FdCheckWarn} }

// LimitsSpec is the `limits` block.
type LimitsSpec struct {
	MaxConnections   int
	MaxPeeks         int
	MaxDialsPerNode  int
	MaxPerSource     int // 0 disables
	HandshakeTimeout time.Duration
	DialTimeout      time.Duration
	HalfCloseTimeout time.Duration
	FdCheck          FdCheck
}

// ListenerSpec is one listener (design 3, 6.2, 6.7). It carries the
// allow-list prefixes and the source mode, so the transparent work needs no
// new seam (design 11).
type ListenerSpec struct {
	Name        ListenerName
	Bind        string
	Protocol    Protocol
	BackendPort int
	// PortOverride is backend_port_overrides. Node names are unique per site
	// only, so the keys are node ids; config maps its names to them.
	PortOverride map[NodeID]int
	// MaxConnections is the listener cap; 0 means no cap.
	MaxConnections int
	// AllowSources are canonical prefixes; empty allows every source (6.2).
	AllowSources []netip.Prefix
	SourceMode   SourceMode
	// SNI is nil on a listener without an `sni` block.
	SNI *SNIPolicy
	// Routes lists the routes of the listener in route-table order: the
	// listener's own single route, or its SNI routes. The SNI default route is
	// not in Routes: it is only SNI.Default (see RouteIDs).
	Routes []RouteSpec
}

// PortFor returns the backend port for a node: the node's entry in
// backend_port_overrides, else backend_port (design 6.4).
func (l ListenerSpec) PortFor(node NodeID) int {
	if p, ok := l.PortOverride[node]; ok {
		return p
	}
	return l.BackendPort
}

// RouteIDs defines the route table: the order of its entries and the id of
// each. Listeners come in config order. Within a listener the routes of
// ListenerSpec.Routes come in their order, then the SNI default route when
// SNI.Default is set. The default route is never in Routes; its id is formed
// like any other, from the listener name and the Name of the RouteSpec in
// SNI.Default, so app gives it a name of its own. Route names are unique
// within a listener (config validates that). app passes this one result to
// state and proxy, so both index the same table (design 4.9, 7).
func RouteIDs(listeners []ListenerSpec) []RouteID {
	var out []RouteID
	for _, l := range listeners {
		for _, r := range l.Routes {
			out = append(out, RouteID{Listener: l.Name, Route: r.Name})
		}
		if l.SNI != nil && l.SNI.Default != nil {
			out = append(out, RouteID{Listener: l.Name, Route: l.SNI.Default.Name})
		}
	}
	return out
}

// RouteSpecs lists the routes of the listeners in route-table order: entry i
// is the route that RouteIDs names at i.
func RouteSpecs(listeners []ListenerSpec) []RouteSpec {
	var out []RouteSpec
	for _, l := range listeners {
		out = append(out, l.Routes...)
		if l.SNI != nil && l.SNI.Default != nil {
			out = append(out, *l.SNI.Default)
		}
	}
	return out
}

// LogConnections is the `log.connections` policy (design 9).
type LogConnections string

const (
	LogConnectionsOff    LogConnections = "off"
	LogConnectionsErrors LogConnections = "errors"
	LogConnectionsAll    LogConnections = "all"
)

func (c LogConnections) String() string { return string(c) }

// AllLogConnections lists the policies.
func AllLogConnections() []LogConnections {
	return []LogConnections{LogConnectionsOff, LogConnectionsErrors, LogConnectionsAll}
}
