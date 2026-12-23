package probe

import (
	"net/http"
	"net/netip"
	"slices"
	"sync"

	"github.com/hafio/solace-proxy/internal/secret"
)

// This file holds what one node keeps from one poll to the next (design 4.1,
// E20): the SEMP login session, which the broker names in an HTTP cookie, and
// the transport with its kept connections. The paging cookie of P2a, the XML
// more-cookie, is another thing (cookie.go).

// session is the SEMP session of one node, shared by both request kinds. A
// broker opens a new session for every Basic login without a session cookie
// and has a limited number of them (F-T9), so the cookie of one login is sent
// with the later requests. It lives in the nodeState, so a reload keeps it for
// a node whose identity is unchanged.
type session struct {
	mu sync.Mutex
	// value is the `Session` cookie; the zero Secret when there is none.
	value secret.Secret
	hash  credHash   // of the credentials that opened the session
	peer  netip.Addr // the address the session was opened at
	id    uint64     // counts the stored cookies; 0 means none was ever stored
	// proven says that a request that carried the cookie has ended well.
	proven   bool
	refusals int  // cookies in a row that were refused before they were proven
	off      bool // cookies are not used: the broker does not take them
}

// sessionRef is the cookie one request carries; id 0 means none, and the
// request then logs in with Basic auth.
type sessionRef struct {
	id    uint64
	value secret.Secret
}

// use returns the cookie for a request under the credentials of hash. A
// session that was opened at an address that is no longer among addrs, the
// cached addresses of the node, is dropped: its cookie is not sent elsewhere.
func (s *session) use(hash credHash, addrs []netip.Addr) sessionRef {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.value.IsZero() {
		return sessionRef{}
	}
	if len(addrs) > 0 && !listed(addrs, s.peer) {
		s.dropLocked()
		return sessionRef{}
	}
	if s.hash != hash { // other credential files or account: log in with them
		return sessionRef{}
	}
	return sessionRef{id: s.id, value: s.value}
}

// store takes the session cookie of a 200 reply to a request made with the
// credentials of hash on a connection to peer. An empty value, one over
// maxSessionBytes and the one that is stored already are ignored.
func (s *session) store(value string, hash credHash, peer netip.Addr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.off || value == "" || len(value) > maxSessionBytes || (s.hash == hash && s.value.Reveal() == value) {
		return
	}
	s.value, s.hash, s.peer = secret.New(value), hash, peer
	s.id++
	s.proven = false
}

// proved records that a request with the cookie of id has ended well.
func (s *session) proved(id uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals = 0
	if s.id == id {
		s.proven = true
	}
}

// failed drops the cookie of id after a failure that came from the broker's
// reply, when the cookie is proven: what a broker answers for an expired
// session is not documented, and a fresh login heals every form of it. An
// unproven cookie is kept, so that a standing failure does not log in at
// every poll.
func (s *session) failed(id uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.id == id && s.proven {
		s.dropLocked()
	}
}

// refused drops the cookie of id after a 401 or 403, unless another request
// has replaced or dropped it already. It reports true once: when this is the
// maxRefusals-th cookie in a row that was refused before it ever worked, and
// cookies are therefore no longer used for the node.
func (s *session) refused(id uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.id != id || s.value.IsZero() {
		return false
	}
	proven := s.proven
	s.dropLocked()
	if proven {
		return false
	}
	s.refusals++
	if s.refusals < maxRefusals {
		return false
	}
	s.off = true
	return true
}

// drop forgets the cookie, so that the next request logs in.
func (s *session) drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dropLocked()
}

func (s *session) dropLocked() {
	s.value, s.proven = secret.Secret{}, false
}

// enable tries cookies again: a reload has committed.
func (s *session) enable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals, s.off = 0, false
}

// listed reports whether a is among addrs, an IPv4 address and its IPv6-mapped
// form being the same.
func listed(addrs []netip.Addr, a netip.Addr) bool {
	return slices.ContainsFunc(addrs, func(b netip.Addr) bool { return b.Unmap() == a.Unmap() })
}

// link is one transport of a node's client with the addresses its connections
// went to, so that a kept connection never outlives the node's address.
type link struct {
	client    *http.Client
	transport *http.Transport
	peers     []netip.Addr // guarded by nodeClient.mu
}

// current returns the link for the next request. When a connection of the link
// in use goes to an address that is not among addrs, the node's address has
// changed: the link is replaced, its idle connections are closed (and, as it
// takes no further request, those that become idle later) and the session is
// dropped. The order of the addresses does not matter (round-robin DNS).
func (nc *nodeClient) current(addrs []netip.Addr) *link {
	nc.mu.Lock()
	defer nc.mu.Unlock()
	gone := func(a netip.Addr) bool { return !listed(addrs, a) }
	if len(addrs) > 0 && slices.ContainsFunc(nc.link.peers, gone) {
		nc.link.transport.CloseIdleConnections()
		nc.link = nc.newLink()
		nc.session.drop()
	}
	return nc.link
}

// saw records the address of a connection of l.
func (nc *nodeClient) saw(l *link, peer netip.Addr) {
	nc.mu.Lock()
	defer nc.mu.Unlock()
	if !slices.Contains(l.peers, peer) {
		l.peers = append(l.peers, peer)
	}
}

// release ends a request's use of l. A request that ran on a link that was
// retired or replaced meanwhile may have put its connection back, or have
// made net/http keep idle connections again: they are closed here.
func (nc *nodeClient) release(l *link) {
	nc.mu.Lock()
	stale := nc.retired || nc.link != l
	nc.mu.Unlock()
	if stale {
		l.transport.CloseIdleConnections()
	}
}

// retire closes the client's kept connections: a reload has replaced it, its
// node was dropped or the prober closes. A request still in flight runs on
// and closes its connection when it ends (release).
func (nc *nodeClient) retire() {
	nc.mu.Lock()
	defer nc.mu.Unlock()
	nc.retired = true
	nc.link.transport.CloseIdleConnections()
}
