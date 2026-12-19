package proxy

import (
	"net"
	"net/netip"

	"github.com/hafio/solace-proxy/internal/model"
)

// sourceAllowed is the source allow-list of design 6.2, the first step after
// accept (E19). peer is the address the PeerAddr hook returned; it is matched
// as its SourceKey, so unmapped (an IPv4-mapped IPv6 address becomes IPv4)
// and without an IPv6 zone, against the listener's prefixes. An absent or
// empty list allows every source. With a list, a peer whose address could
// not be read (the zero address) is denied: the list names who may connect,
// and an unknown source is not on it.
//
// The list is per listener, not per SNI route (OPT-7), and there is no deny
// list (OPT-8).
func sourceAllowed(allow []netip.Prefix, peer netip.Addr) bool {
	if len(allow) == 0 {
		return true
	}
	key := SourceKey(peer)
	for _, p := range allow {
		if p.Contains(key) {
			return true
		}
	}
	return false
}

// allowSource is the allow-list step of the connection path (design 6.1,
// 6.2). It reports whether the connection goes on. A denied source is reset
// at once with `source-denied`, before the caps and before the SNI peek, so
// it takes no cap, peek or dial slot and nothing is dialled; it increments
// only connection_rejects_total, not connections_total, and its log line
// goes through the rate limiter. Behind a NAT or a load balancer the list
// sees the forwarder's address.
func (h *Handler) allowSource(client *net.TCPConn, allow []netip.Prefix, peer netip.Addr, x rejection) bool {
	if sourceAllowed(allow, peer) {
		return true
	}
	x.reason, x.sourceCheck = model.RejectSourceDenied, true
	h.rejects.reject(client, x)
	return false
}
