package fakebroker

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

const (
	semPath    = "/SEMP"
	maxBody    = 1 << 20 // a request body larger than this is refused
	maxLogged  = 4096    // request records kept; the oldest are dropped
	maxLogBody = 4096    // bytes of a request body kept in its record
	headerWait = 5 * time.Second
	readWait   = 10 * time.Second
	writeWait  = 2 * time.Minute // above MaxWait, so a scripted hang is not cut short
	idleWait   = 10 * time.Second

	sessionCookie = "Session"
	proxyCookie   = "ProxySession"
	// statusNoSession is what a broker with no free SEMP session answers.
	statusNoSession = 529
)

// Counts are the request counters of one node.
type Counts struct {
	Total        int // every request that reached the node
	Redundancy   int // P1
	MessageVPN   int // P2a, first page
	Pages        int // P2a, later pages (a cookie sent back)
	Other        int // a body matching neither constant body nor an issued cookie, or a method other than POST
	NotFound     int // any path other than /SEMP, /health-check/... and /SEMP/v2/... included
	Unauthorized int // refused (401, or Sessions.RefusalStatus); counted under its kind as well
	Logins       int // SEMP sessions opened by a Basic login
	// Connections is the number of TCP connections accepted by the listener
	// Start serves, so the reuse of connections is checkable.
	Connections int
}

// Request is one logged request. No credential is kept: the Authorization and
// Cookie headers are removed from Header, and HasAuth, HasSession, SessionOK
// and AuthOK say what they were.
type Request struct {
	Method string
	Path   string
	Proto  string      // for example HTTP/1.1
	Host   string      // the Host header value
	Header http.Header // a copy, without Authorization and Cookie
	// HasAuth reports an Authorization header; AuthOK that the node accepted
	// it (true too when the script requires no authentication).
	HasAuth bool
	AuthOK  bool
	// HasSession reports a Session cookie; SessionOK that the request was
	// accepted by it, having no Authorization header.
	HasSession bool
	SessionOK  bool
	// Body is at most the first 4096 bytes of the request body; BodyLen is
	// its full length.
	Body    string
	BodyLen int
	// Kind is the probe kind the body matched; empty when it matched
	// neither constant body nor an issued cookie, or the path was not /SEMP.
	Kind model.ProbeKind
	Page int // for P2a, the page requested (0 for the first)
}

// Node is one fake broker: the SEMP v1 endpoint. It is an http.Handler, and
// Start serves it on a listener, TLS when the node was made with a config.
type Node struct {
	clock       model.Clock
	tls         *tls.Config
	done        chan struct{}
	token       string        // this node's part of every cookie it issues
	readTimeout time.Duration // the server's ReadTimeout

	mu     sync.Mutex
	script Script
	counts Counts
	log    []Request
	issued map[string]int // canonical cookie -> the page it asks for
	// sessions holds the ids of the open SEMP sessions, and opened counts
	// every one ever opened, so that no id is used twice.
	sessions map[string]bool
	opened   int
	conns    map[net.Conn]bool // the connections that are open
	srv      *http.Server
	closed   bool
}

// New returns a node on DefaultScript (Basic auth required). tlsConfig nil
// serves plain HTTP. The node draws a random token for its cookies from
// crypto/rand, so no two nodes accept each other's cookies and no counter
// is shared.
func New(clock model.Clock, tlsConfig *tls.Config) *Node {
	return &Node{
		clock:       clock,
		tls:         tlsConfig,
		done:        make(chan struct{}),
		token:       strings.ToLower(rand.Text()[:12]),
		readTimeout: readWait,
		script:      DefaultScript(),
		issued:      map[string]int{},
		sessions:    map[string]bool{},
		conns:       map[net.Conn]bool{},
	}
}

// Update changes the script under the node's lock; f gets the live script.
// f runs with the lock held, so it must not call a method of the node
// (Script, Counts, Requests, Reset, Update). A script change keeps the
// cookies issued so far, so a test can change the script between two pages;
// Reset forgets them. A change of the credentials ends every SEMP session.
func (n *Node) Update(f func(*Script)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	auth := n.script.Auth
	f(&n.script)
	if n.script.Auth != auth {
		clear(n.sessions)
	}
}

// EndSessions ends every SEMP session, as an idle or age limit of a broker
// does. The connections stay open.
func (n *Node) EndSessions() {
	n.mu.Lock()
	defer n.mu.Unlock()
	clear(n.sessions)
}

// OpenConnections is the number of connections that are open now.
func (n *Node) OpenConnections() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.conns)
}

// DropConnections closes every open connection, idle ones included, as a
// broker that ends kept connections does. The sessions stay.
func (n *Node) DropConnections() {
	n.mu.Lock()
	conns := make([]net.Conn, 0, len(n.conns))
	for c := range n.conns {
		conns = append(conns, c)
	}
	n.mu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
}

// track follows the life of every connection (http.Server.ConnState).
func (n *Node) track(c net.Conn, state http.ConnState) {
	n.mu.Lock()
	defer n.mu.Unlock()
	switch state {
	case http.StateNew:
		n.conns[c] = true
	case http.StateClosed, http.StateHijacked:
		delete(n.conns, c)
	}
}

// Script returns a copy of the current script.
func (n *Node) Script() Script {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.script.clone()
}

// Counts returns the request counters.
func (n *Node) Counts() Counts {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.counts
}

// Requests returns a copy of the request log, oldest first.
func (n *Node) Requests() []Request {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]Request(nil), n.log...)
}

// Reset zeroes the counters, clears the request log and forgets the cookies
// issued so far.
func (n *Node) Reset() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.counts = Counts{}
	n.log = nil
	n.issued = map[string]int{}
}

// countListener counts accepted connections.
type countListener struct {
	net.Listener
	n *Node
}

func (c countListener) Accept() (net.Conn, error) {
	conn, err := c.Listener.Accept()
	if err == nil {
		c.n.mu.Lock()
		c.n.counts.Connections++
		c.n.mu.Unlock()
	}
	return conn, err
}

// Start serves the node on l in the background (TLS when the node has a
// config). Close stops it. Start is called once; after Close it closes l,
// serves nothing and returns an error.
func (n *Node) Start(l net.Listener) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		_ = l.Close()
		return errors.New("fakebroker: Start after Close: make a new node, a closed one serves nothing")
	}
	l = countListener{Listener: l, n: n}
	if n.tls != nil {
		l = tls.NewListener(l, n.tls)
	}
	srv := &http.Server{
		Handler:           n,
		ReadHeaderTimeout: headerWait,
		ReadTimeout:       n.readTimeout,
		WriteTimeout:      writeWait,
		IdleTimeout:       idleWait,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
		ConnState:         n.track,
	}
	n.srv = srv
	go func() { _ = srv.Serve(l) }() // Serve ends with an error on Close
	return nil
}

// Close stops the server and wakes every scripted delay and hang. It is
// safe to call twice.
func (n *Node) Close() error {
	n.mu.Lock()
	if n.closed {
		n.mu.Unlock()
		return nil
	}
	n.closed = true
	srv := n.srv
	n.mu.Unlock()
	close(n.done)
	if srv == nil {
		return nil
	}
	return srv.Close()
}

// ServeHTTP answers one request. Only `POST /SEMP` is served; everything
// else is a 404 that is counted, so a prober asking for /health-check/... or
// /SEMP/v2/... fails its test (WO-09).
func (n *Node) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != semPath {
		n.record(newRequest(r, nil), func(c *Counts) { c.NotFound++ })
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		n.record(newRequest(r, nil), func(c *Counts) { c.Other++ })
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		n.record(newRequest(r, nil), func(c *Counts) { c.Other++ })
		http.Error(w, "request body unreadable or too large", http.StatusRequestEntityTooLarge)
		return
	}
	req, s := n.classify(r, body)
	if !req.AuthOK {
		n.mu.Lock()
		n.counts.Unauthorized++
		n.mu.Unlock()
		status := http.StatusUnauthorized
		if req.HasSession && !req.HasAuth && s.Sessions.RefusalStatus != 0 {
			status = s.Sessions.RefusalStatus
		}
		w.Header().Set("WWW-Authenticate", `Basic realm="fakebroker"`)
		http.Error(w, "unauthorized", status)
		return
	}
	if req.HasAuth && !n.login(w, s.Sessions) {
		http.Error(w, "No SEMP Session Available", statusNoSession)
		return
	}
	f := s.Failure
	failing := f.applies(req.Kind, req.Page)
	if failing && f.HeaderBytes > 0 {
		w.Header().Set("X-Fakebroker-Padding", strings.Repeat("x", min(f.HeaderBytes, MaxHeaderPad)))
	}
	if failing && !n.answerFailure(w, r, f) {
		return
	}
	if failing && len(f.RawBody) > 0 {
		respond(w, f.RawBody, f.Gzip)
		return
	}
	var reply string
	switch {
	case req.Kind == model.ProbeRedundancy:
		reply = redundancyReply(s.Redundancy, !(failing && f.NoExecuteResult))
	case req.Kind == model.ProbeMessageVPN:
		reply = vpnReply(s, req.Page, !(failing && f.NoExecuteResult), n.token, n.issue)
	default:
		reply = replyOpen + executeResult("fail", "unsupported request") + replyClose
	}
	if failing && f.OversizeBytes > 0 {
		reply = strings.TrimSuffix(reply, replyClose) +
			"<!--" + strings.Repeat("x", f.OversizeBytes) + "-->" + replyClose
	}
	respond(w, []byte(reply), failing && f.Gzip)
}

// login opens a session for an accepted Basic login and sets its cookies. It
// reports false when the broker has no free session.
func (n *Node) login(w http.ResponseWriter, s Sessions) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if s.Max > 0 && len(n.sessions) >= s.Max {
		return false
	}
	if len(n.sessions) >= maxLogged { // a stack left running stays bounded
		clear(n.sessions)
	}
	n.opened++
	n.counts.Logins++
	id := "fbsess-" + n.token + "-" + strconv.Itoa(n.opened)
	n.sessions[id] = true
	if !s.NoCookie {
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: id, Path: "/", HttpOnly: true}) // #nosec G124 -- a fake broker, also served over plain HTTP
		http.SetCookie(w, &http.Cookie{Name: proxyCookie, Value: "fbproxy-" + n.token, Path: "/"}) // #nosec G124 -- a fake broker, also served over plain HTTP
	}
	return true
}

// newRequest records what a request shows, never its credential.
func newRequest(r *http.Request, body []byte) Request {
	h := r.Header.Clone()
	h.Del("Authorization")
	h.Del("Cookie")
	req := Request{
		Method: r.Method, Path: r.URL.Path, Proto: r.Proto, Host: r.Host, Header: h,
		HasAuth: r.Header.Get("Authorization") != "", BodyLen: len(body),
	}
	req.Body = string(body[:min(len(body), maxLogBody)])
	return req
}

// classify matches the body, byte for byte, against the two constant bodies
// and the cookies issued so far, records the request and returns it with a
// snapshot of the script, taken under the same lock.
func (n *Node) classify(r *http.Request, body []byte) (Request, Script) {
	n.mu.Lock()
	defer n.mu.Unlock()
	req := newRequest(r, body)
	s := n.script.clone()
	if c, err := r.Cookie(sessionCookie); err == nil {
		req.HasSession = true
		req.SessionOK = !req.HasAuth && !s.Sessions.Refuse && n.sessions[c.Value]
	}
	req.AuthOK = !s.Auth.Required || req.SessionOK || credentialOK(r, s.Auth)
	n.counts.Total++
	switch text := string(body); {
	case text == bodyRedundancy:
		req.Kind = model.ProbeRedundancy
		n.counts.Redundancy++
	case text == bodyMessageVPN:
		req.Kind = model.ProbeMessageVPN
		n.counts.MessageVPN++
	default:
		if page, ok := n.issued[canonical(text)]; ok {
			req.Kind, req.Page = model.ProbeMessageVPN, page
			n.counts.Pages++
		} else {
			n.counts.Other++
		}
	}
	n.appendLog(req)
	return req, s
}

// record counts and logs a request that is not a probe.
func (n *Node) record(req Request, count func(*Counts)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.counts.Total++
	count(&n.counts)
	n.appendLog(req)
}

func (n *Node) appendLog(req Request) {
	if len(n.log) >= maxLogged {
		n.log = append(n.log[:0], n.log[1:]...)
	}
	n.log = append(n.log, req)
}

// issue remembers a cookie sent out, so the request that returns it is
// recognised (the prober re-encodes it, hence the canonical form).
func (n *Node) issue(next int, cookie string) {
	if c := canonical(cookie); c != "" {
		n.mu.Lock()
		n.issued[c] = next
		n.mu.Unlock()
	}
}

func credentialOK(r *http.Request, a Auth) bool {
	u, p, ok := r.BasicAuth()
	if !ok {
		return false
	}
	// Both comparisons always run, so the answer does not depend on which
	// part was wrong.
	uOK := subtle.ConstantTimeCompare([]byte(u), []byte(a.Username))
	pOK := subtle.ConstantTimeCompare([]byte(p), []byte(a.Password))
	return uOK&pOK == 1
}

// answerFailure applies a scripted failure. It returns true when the normal
// reply is still to be sent (a delay only, an oversize reply, a missing
// execute-result, a raw body), false when the request is finished.
func (n *Node) answerFailure(w http.ResponseWriter, r *http.Request, f Failure) bool {
	if f.Delay > 0 || f.Hang {
		// The server's ReadTimeout must not cancel the request context
		// while the handler waits on the clock.
		err := http.NewResponseController(w).SetReadDeadline(time.Time{})
		if err != nil && !errors.Is(err, http.ErrNotSupported) {
			return false // the connection is already gone
		}
	}
	if f.Delay > 0 && !n.wait(r, f.Delay) {
		return false
	}
	switch {
	case f.Hang:
		n.wait(r, f.HangFor)
		abort(w)
	case f.Malformed:
		respond(w, []byte(replyOpen+"<rpc><show><redundancy>"), false)
	case f.HTTPStatus != 0 || f.Location != "":
		// A status outside 200..599 is answered 500: WriteHeader panics
		// below 100, and 1xx cannot be a final answer.
		status := f.HTTPStatus
		switch {
		case status == 0:
			status = http.StatusFound
		case status < 200 || status > 599:
			status = http.StatusInternalServerError
		}
		if f.Location != "" {
			w.Header().Set("Location", f.Location)
		}
		w.WriteHeader(status)
	case f.ExecuteCode != "":
		respond(w, []byte(replyOpen+"<rpc/>"+executeResult(f.ExecuteCode, f.Reason)+replyClose), false)
	default:
		return true
	}
	return false
}

// wait blocks for d on the injected clock; d at or below zero, or above
// MaxWait, is MaxWait. It returns false when the client went away or the
// node was closed first.
func (n *Node) wait(r *http.Request, d time.Duration) bool {
	if d <= 0 || d > MaxWait {
		d = MaxWait
	}
	t := n.clock.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C():
		return true
	case <-r.Context().Done():
		return false
	case <-n.done:
		return false
	}
}

// abort drops the connection without an answer.
func abort(w http.ResponseWriter) {
	if c, _, err := http.NewResponseController(w).Hijack(); err == nil {
		_ = c.Close()
	}
}

// respond writes a 200 reply, gzip-compressed when asked.
func respond(w http.ResponseWriter, body []byte, compress bool) {
	if compress {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		_, _ = zw.Write(body) // a bytes.Buffer does not fail
		_ = zw.Close()
		body = buf.Bytes()
		w.Header().Set("Content-Encoding", "gzip")
	}
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
