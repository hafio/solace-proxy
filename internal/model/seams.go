package model

import (
	"context"
	"net"
	"net/netip"
	"syscall"
	"time"
)

// Resolver is the DNS seam (design 4.1, 11). *net.Resolver satisfies it, so
// production code passes net.DefaultResolver and tests inject a fake.
type Resolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// DialControl is a hook that runs before connect, with the signature of
// net.Dialer.Control. The transparent dial sets its socket options in one
// (design 6.7); tests inject a recording hook.
type DialControl func(network, address string, c syscall.RawConn) error

// DialSpec describes one dial (design 11): the address, the timeout, the
// keepalive and, on a transparent listener, the local IP and a control hook.
type DialSpec struct {
	// Addr is the node address and port to dial.
	Addr netip.AddrPort
	// Timeout bounds the dial of this address.
	Timeout time.Duration
	// Keepalive is the keepalive of the upstream leg.
	Keepalive KeepaliveLeg
	// LocalIP is the source address; the zero value lets the kernel choose. The
	// port is always 0, so the kernel picks it at connect time (design 6.7).
	LocalIP netip.Addr
	// Control, when not nil, runs before connect.
	Control DialControl
}

// Dialer opens the upstream connection (design 11). The proxy package
// implements it on net.Dialer; tests inject a fake that records the spec.
type Dialer interface {
	DialContext(ctx context.Context, spec DialSpec) (net.Conn, error)
}

// PeerAddr is the peer-address hook on the connection handler options
// (design 11, WO-08b): it returns the address the allow-list and the
// per-source cap see for a connection. The default is DefaultPeerAddr.
// In-process tests, whose clients all connect from loopback, present
// documentation-range and IPv4-mapped peers through it. The result may still
// be IPv4-mapped or carry a zone; the caller unmaps it and drops the zone.
type PeerAddr func(c net.Conn) netip.Addr

// DefaultPeerAddr returns the connection's remote address, or the zero
// address when there is none or it cannot be read as an IP address (a nil
// connection, a nil address, a Unix socket address).
func DefaultPeerAddr(c net.Conn) netip.Addr {
	if c == nil {
		return netip.Addr{}
	}
	ra := c.RemoteAddr()
	if ra == nil {
		return netip.Addr{}
	}
	ap, err := netip.ParseAddrPort(ra.String())
	if err != nil {
		return netip.Addr{}
	}
	return ap.Addr()
}
