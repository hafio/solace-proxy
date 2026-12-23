package probe

import (
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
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
//
// What a cookie has done is kept per request kind, and that it worked is told
// per whole request (every page of P2a), so that a kind that fails on its own
// does not give up the cookie the other kind works with, and a later page does
// not undo the first.
type session struct {
	mu sync.Mutex
	// value is the `Session` cookie; the zero Secret when there is none.
	value secret.Secret
	hash  credHash   // of the credentials that opened the session
	peer  netip.Addr // the address the session was opened at
	id    uint64     // counts the stored cookies; 0 means none was ever stored
	// worked and bad are marks of the stored cookie, by kindIndex. worked: the
	// broker accepted every post of a request of the kind, at least one of
	// which carried it and none another cookie. bad: the latest request of the
	// kind that carried it got a failing reply, or was refused and the Basic
	// login that followed was not accepted.
	worked, bad [2]bool
	// drops are, by kindIndex, the times of the latest drops for a failing
	// reply, the oldest first; the zero time means none.
	drops [2][maxFailureDrops]time.Time
	// warned is when a drop was last reported as withheld by that bound.
	warned   time.Time
	refusals int    // cookies in a row that were refused before they worked
	counted  uint64 // the latest cookie counted in refusals, so that each counts once
	off      bool   // cookies are not used: the broker does not take them
}

// sessionRef is the cookie one request carries; id 0 means none, and the
// request then logs in with Basic auth.
type sessionRef struct {
	id    uint64
	value secret.Secret
}

// loginOutcome is what the reply to a post says about the login it made. It
// decides what the refusal of a cookie meant, once the same body was sent with
// Basic auth.
type loginOutcome int

const (
	// loginUnknown: no reply, or a status that neither accepts nor refuses.
	loginUnknown  loginOutcome = iota
	loginAccepted              // status 200, whatever the body says
	loginRefused               // status 401 or 403
)

// refusal is a 401 or 403 that a cookie got. It is settled after the Basic
// login of the same body (settle). The zero value means that there was none.
type refusal struct {
	id uint64
	// unworked: the cookie was the stored one and no kind had worked with it.
	unworked bool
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
	s.worked, s.bad = [2]bool{}, [2]bool{}
}

// stored says that the cookie of id is the one that is kept now.
func (s *session) stored(id uint64) bool { return s.id == id && !s.value.IsZero() }

// proved records that the broker accepted every post of a request of kind,
// which carried the cookie of id and no other.
func (s *session) proved(id uint64, kind model.ProbeKind) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals = 0
	if s.stored(id) {
		k := kindIndex(kind)
		s.worked[k], s.bad[k] = true, false
	}
}

// failed records a failure of kind that came from the broker's reply to the
// cookie of id, and drops the cookie when this kind itself has worked with it:
// what a broker answers for an expired session is not documented (a lab broker
// answers 401, which fetch handles). A kind that has not worked with the
// cookie is taken to have a standing failure of its own, which a login does not
// help, so the cookie is kept; an ended session that is answered with another
// status than 401 or 403 is therefore not healed by such a kind, only by a
// reload, a changed address or changed credentials.
//
// At most maxFailureDrops such drops are made for a kind in any
// failureDropWindow, so that a kind that works and fails in turn does not log
// in every few polls. withheld reports that this bound kept the cookie; it does
// so at most once in a failureDropWindow, for the caller to say it.
func (s *session) failed(id uint64, kind model.ProbeKind, now time.Time) (withheld bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stored(id) {
		return false
	}
	k := kindIndex(kind)
	s.bad[k] = true
	if !s.worked[k] {
		return false
	}
	drops := &s.drops[k]
	if oldest := drops[0]; !oldest.IsZero() && now.Sub(oldest) < failureDropWindow {
		if !s.warned.IsZero() && now.Sub(s.warned) < failureDropWindow {
			return false
		}
		s.warned = now
		return true
	}
	copy(drops[:], drops[1:])
	drops[len(drops)-1] = now
	s.dropLocked()
	return false
}

// refused describes a 401 or 403 to the cookie of id. It changes nothing: the
// Basic login of the same body decides what the refusal says (settle).
func (s *session) refused(id uint64) refusal {
	s.mu.Lock()
	defer s.mu.Unlock()
	return refusal{id: id, unworked: s.stored(id) && s.worked == [2]bool{}}
}

// settle judges the refusal r of a request of kind, after the same body was
// sent with Basic auth, by what that login got. Only an accepted one shows that
// the cookie was the cause: it is then dropped, unless another one has replaced
// it already. When the login was refused too, the account, or its right to the
// command, is refused; when it got neither answer (another status, such as 529,
// or no reply) nothing is known of the cookie. In both cases it is kept, and a
// dead session is met again by the next request. It reports true once: when
// this is the maxRefusals-th cookie in a row that was refused before it ever
// worked, and cookies are therefore no longer used for the node.
func (s *session) settle(r refusal, kind model.ProbeKind, login loginOutcome) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if login != loginAccepted {
		if s.stored(r.id) {
			s.bad[kindIndex(kind)] = true
		}
		return false
	}
	if s.stored(r.id) {
		s.dropLocked()
	}
	if s.off || !r.unworked || r.id <= s.counted {
		return false
	}
	s.counted = r.id
	s.refusals++
	if s.refusals < maxRefusals {
		return false
	}
	s.off = true
	s.dropLocked() // the Basic login may just have set a new one
	return true
}

// drop forgets the cookie, so that the next request logs in.
func (s *session) drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dropLocked()
}

func (s *session) dropLocked() {
	s.value, s.worked, s.bad = secret.Secret{}, [2]bool{}, [2]bool{}
}

// enable tries cookies again: a reload has committed. The bound on the drops
// for failing replies starts anew, and a cookie that is marked bad for a kind
// is dropped, so that the next request logs in. A cookie whose posts only ran
// into `timeout`, `connect` or `tls` is not marked and is kept.
func (s *session) enable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals, s.off = 0, false
	s.drops, s.warned = [2][maxFailureDrops]time.Time{}, time.Time{}
	if s.bad != [2]bool{} {
		s.dropLocked()
	}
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
