package model

import (
	"net"
	"net/netip"
	"testing"
)

// addrConn is a net.Conn that only knows its remote address.
type addrConn struct {
	net.Conn
	remote net.Addr
}

func (c addrConn) RemoteAddr() net.Addr { return c.remote }

func TestDefaultPeerAddr(t *testing.T) {
	tests := []struct {
		name   string
		remote net.Addr
		want   netip.Addr
	}{
		{"ipv4", &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 40000}, netip.MustParseAddr("192.0.2.10")},
		{"ipv6", &net.TCPAddr{IP: net.ParseIP("2001:db8::10"), Port: 40000}, netip.MustParseAddr("2001:db8::10")},
		{"ipv6 with a zone", &net.TCPAddr{IP: net.ParseIP("fe80::1"), Port: 1, Zone: "eth0"}, netip.MustParseAddr("fe80::1%eth0")},
		{"no remote address", nil, netip.Addr{}},
		{"not an ip address", &net.UnixAddr{Name: "/run/x.sock", Net: "unix"}, netip.Addr{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var peer PeerAddr = DefaultPeerAddr
			got := peer(addrConn{remote: tt.remote})
			if got != tt.want {
				t.Errorf("DefaultPeerAddr() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultPeerAddrNilConn(t *testing.T) {
	if got := DefaultPeerAddr(nil); got.IsValid() {
		t.Errorf("DefaultPeerAddr(nil) = %v, want the zero address", got)
	}
}
