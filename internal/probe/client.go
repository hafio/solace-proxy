package probe

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// reqState tracks the step and the page a request has reached, for the
// `timeout` log line (design 4.1: resolve, connect, TLS, send, reply). It is
// shared between the request goroutine, the dial functions, the trace hooks
// and the runner, which reads it when it ends the request at its limit
// (runner.expire).
type reqState struct {
	mu   sync.Mutex
	step string
	page int // the page being fetched: 1 for P1 and for the first page of P2a
	// got says that the attempt in progress has its connection. A dial that
	// net/http goes on with although the request was handed a kept connection
	// does not move the step back.
	got bool
	// cookie is the id of the session cookie the request's posts carried and
	// were not refused with, 0 for none; mixed says that they carried two.
	cookie uint64
	mixed  bool
	// spoiled says that a fetch of the request failed.
	spoiled bool

	// kind is the kind of the request; like req it is set before the request
	// is made and never changes.
	kind model.ProbeKind
	// req is the request's own context and deadline its end on the injected
	// clock. net/http hands the dial functions a context that keeps only the
	// values of the request context, so these travel in the state; both are
	// set before the request is made and never change. Only the request's
	// side reads them.
	req      context.Context
	deadline time.Time
}

// newReqState returns the state of a request whose time limit is limit and
// that has reached nothing yet: it resolves first.
func newReqState(limit time.Time) *reqState {
	return &reqState{step: "resolve", page: 1, deadline: limit}
}

// join returns a context that ends when ctx ends or when the request's own
// context ends for any reason (deadline, shutdown, cancel), so a dial, a
// handshake or a lookup never outlives its request and its socket is closed.
// The returned function releases the watcher; call it when the dial is done.
func (s *reqState) join(ctx context.Context) (context.Context, func()) {
	if s.req == nil { // a dial made outside a request, as the tests do
		return ctx, func() {}
	}
	c, cancel := context.WithCancelCause(ctx)
	stop := context.AfterFunc(s.req, func() { cancel(context.Cause(s.req)) })
	return c, func() {
		stop()
		cancel(context.Canceled)
	}
}

func (s *reqState) set(step string) {
	s.mu.Lock()
	s.step = step
	s.mu.Unlock()
}

func (s *reqState) get() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.step
}

// getting notes that net/http looks for a connection: at the start of a
// request and again when it replaces a kept connection that had been closed.
func (s *reqState) getting() {
	s.mu.Lock()
	s.got = false
	s.mu.Unlock()
}

// connected notes that the request has its connection, new or kept.
func (s *reqState) connected() {
	s.mu.Lock()
	s.got, s.step = true, "send"
	s.mu.Unlock()
}

// dialing records a step of a dial, unless the request has a connection.
func (s *reqState) dialing(step string) {
	s.mu.Lock()
	if !s.got {
		s.step = step
	}
	s.mu.Unlock()
}

// carry notes that a post of the request carried the session cookie of id and
// the broker did not refuse it.
func (s *reqState) carry(id uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cookie != 0 && s.cookie != id {
		s.mixed = true
	}
	s.cookie = id
}

// spoil notes that a fetch of the request failed.
func (s *reqState) spoil() {
	s.mu.Lock()
	s.spoiled = true
	s.mu.Unlock()
}

// proof returns the id of the session cookie the request shows to work: the one
// its posts carried, when the broker accepted every post of the request. It is
// 0 when the request carried none or two different ones, or a fetch failed.
func (s *reqState) proof() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mixed || s.spoiled {
		return 0
	}
	return s.cookie
}

// at records the page the request is fetching.
func (s *reqState) at(page int) {
	s.mu.Lock()
	s.page = page
	s.mu.Unlock()
}

// reached returns the step and the page the request has come to.
func (s *reqState) reached() (string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.step, s.page
}

type stateKey struct{}

func stateOf(ctx context.Context) *reqState {
	if st, ok := ctx.Value(stateKey{}).(*reqState); ok {
		return st
	}
	// uncovered: every dial in this package is made inside a request, so the context always carries a state
	return &reqState{} // a dial outside a request: nothing to report to
}

// Typed errors of the dial functions, so that a failure is classed by type
// and not by text.
type resolveError struct{ err error }

func (e *resolveError) Error() string { return "no address for the probe host: " + e.err.Error() }
func (e *resolveError) Unwrap() error { return e.err }

type connectError struct {
	addr string
	err  error
}

func (e *connectError) Error() string { return "cannot connect to " + e.addr + ": " + e.err.Error() }
func (e *connectError) Unwrap() error { return e.err }

type tlsError struct{ err error }

func (e *tlsError) Error() string { return e.err.Error() }
func (e *tlsError) Unwrap() error { return e.err }

// nodeClient is the HTTP client of one node: one transport per node (link),
// with no environment proxy, no cookie jar, TLS 1.2 or later, HTTP/1.1,
// keep-alive on with one idle connection per request kind (E20), compression
// off, the response header bounded (E40) and redirects refused (design 4.1).
// The session cookie is not the client's: it is in session, which outlives
// the client.
type nodeClient struct {
	p          *Prober
	spec       model.NodeSpec
	url        string
	tlsConfig  *tls.Config // nil for plain HTTP
	serverName string      // the verified name
	caFile     string
	addrs      *addrCache
	creds      *credStore
	vpns       *vpnSet
	session    *session
	dialer     net.Dialer

	mu      sync.Mutex
	link    *link // the transport in use
	retired bool  // the client is no longer used for new rounds
}

// newTLSConfig builds the verification settings for one node: verification
// on unless the node's settings say insecure_skip_verify, TLS 1.2 or later,
// the verified name `server_name` or else the probe host. pool is the CA
// pool read at load (nil: the system roots).
func newTLSConfig(clock model.Clock, spec model.TLSSpec, probeHost string, pool *x509.CertPool) (*tls.Config, string) {
	name := spec.ServerName
	if name == "" {
		name = probeHost
	}
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"http/1.1"},
		ServerName: name,
		RootCAs:    pool,
		// The injected clock also drives certificate validity, so the
		// tests do not depend on the date they run on.
		Time:               clock.Now,
		InsecureSkipVerify: spec.InsecureSkipVerify, // #nosec G402 -- the named opt-in insecure_skip_verify
	}, name
}

// loadCAPool reads a PEM CA file of at most 1 MiB.
func loadCAPool(path string) (*x509.CertPool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("probe: open probes.tls.ca_file %q: %w; check the path and that the proxy user can read it", path, err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxCAFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("probe: read probes.tls.ca_file %q: %w", path, err)
	}
	return parseCAPool(path, data)
}

// parseCAPool builds the pool from the bytes of the CA file at path.
func parseCAPool(path string, data []byte) (*x509.CertPool, error) {
	if len(data) > maxCAFileBytes {
		return nil, fmt.Errorf("probe: probes.tls.ca_file %q is larger than 1 MiB; name a PEM file of CA certificates", path)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(data) {
		return nil, fmt.Errorf("probe: probes.tls.ca_file %q holds no PEM certificate; name a PEM file of CA certificates", path)
	}
	return pool, nil
}

// loadCA loads the CA file at path: through Deps.LoadCA when the owner gave
// one, else from the file system.
func (p *Prober) loadCA(path string) (*x509.CertPool, error) {
	if p.d.LoadCA == nil {
		return loadCAPool(path)
	}
	data, err := p.d.LoadCA(path)
	if err != nil {
		return nil, fmt.Errorf("probe: read probes.tls.ca_file %q: %w; check the path and that the proxy user can read it", path, err)
	}
	return parseCAPool(path, data)
}

// newNodeClient builds the client of one node.
func (p *Prober) newNodeClient(spec model.NodeSpec, probes model.ProbeSpec, tlsCfg *tls.Config, serverName string,
	addrs *addrCache, creds *credStore, vpns *vpnSet, sess *session) *nodeClient {
	scheme := string(spec.SempScheme)
	nc := &nodeClient{
		p: p, spec: spec, tlsConfig: tlsCfg, serverName: serverName, caFile: probes.Semp.TLS.CAFile,
		addrs: addrs, creds: creds, vpns: vpns, session: sess,
	}
	hostPort := net.JoinHostPort(spec.ProbeAddress(), strconv.Itoa(spec.SempPort))
	u := url.URL{Scheme: scheme, Host: hostPort, Path: semPath}
	nc.url = u.String()
	nc.link = nc.newLink()
	return nc
}

// newLink makes a transport of the client, with no connection yet.
func (nc *nodeClient) newLink() *link {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	tr := &http.Transport{
		Proxy:                  nil, // never the environment's proxy
		DialContext:            nc.dial,
		DialTLSContext:         nc.dialTLS,
		MaxIdleConns:           maxIdleConns,
		MaxIdleConnsPerHost:    maxIdleConns,
		IdleConnTimeout:        idleConnTimeout,
		DisableCompression:     true,
		MaxResponseHeaderBytes: maxHeaderBytes,
		Protocols:              protocols,
	}
	return &link{transport: tr, client: &http.Client{
		Transport: tr,
		// Redirects are refused, so credentials never follow one; the 3xx is
		// the class `redirect` (design 4.1).
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// dial connects to the node's cached addresses in order, within the request
// deadline. A node whose name never resolved resolves it here, inside the
// request's own deadline (design 4.1 DNS). The dial ends when its request
// ends (see reqState.join), so no socket or goroutine outlives a request.
func (nc *nodeClient) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	st := stateOf(ctx)
	c, done := st.join(ctx)
	defer done()
	return nc.dialJoined(c, st)
}

// dialJoined is dial under a context that the request already ends.
func (nc *nodeClient) dialJoined(ctx context.Context, st *reqState) (net.Conn, error) {
	addrs := nc.addrs.forProbe(nc.spec.ProbeHost != "")
	if len(addrs) == 0 {
		st.dialing("resolve")
		var err error
		addrs, err = lookup(ctx, nc.p.d.Resolver, nc.spec.ProbeAddress())
		if err != nil {
			return nil, &resolveError{err: err}
		}
	}
	st.dialing("connect")
	port := strconv.Itoa(nc.spec.SempPort)
	var last error
	var tried string
	for i, a := range addrs {
		tried = net.JoinHostPort(a.String(), port)
		// The addresses are tried in order within the one deadline (design
		// 4.1): each attempt but the last gets the time left divided by the
		// addresses left, so a dead first address cannot use the whole
		// deadline and the healthy second one is still tried.
		actx, stopAttempt := ctx, func() {}
		if left := len(addrs) - i; left > 1 && !st.deadline.IsZero() {
			if share := st.deadline.Sub(nc.p.d.Clock.Now()) / time.Duration(left); share > 0 {
				actx, stopAttempt = withDeadline(ctx, nc.p.d.Clock, share)
			}
		}
		conn, err := nc.dialer.DialContext(actx, "tcp", tried)
		stopAttempt()
		if err == nil {
			return conn, nil
		}
		last = err
		if ctx.Err() != nil { // the request is over: no further address
			break
		}
	}
	return nil, &connectError{addr: tried, err: last}
}

// dialTLS dials and runs the handshake itself, so that a verification
// failure is a typed error (class `tls`) and the step is known. The
// handshake ends, and its connection closes, when the request ends.
func (nc *nodeClient) dialTLS(ctx context.Context, _, _ string) (net.Conn, error) {
	st := stateOf(ctx)
	c, done := st.join(ctx)
	defer done()
	conn, err := nc.dialJoined(c, st)
	if err != nil {
		return nil, err
	}
	st.dialing("tls")
	tc := tls.Client(conn, nc.tlsConfig.Clone())
	if err := tc.HandshakeContext(c); err != nil {
		_ = conn.Close()
		return nil, &tlsError{err: err}
	}
	return tc, nil
}

// lookup resolves host to addresses; an IP literal needs no lookup. An empty
// answer is an error.
func lookup(ctx context.Context, r model.Resolver, host string) ([]netip.Addr, error) {
	if a, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{a}, nil
	}
	// The resolver runs in its own goroutine so that a resolver that ignores
	// ctx cannot hold its caller: the caller returns when ctx ends and the
	// late answer is dropped. The goroutine of such a lookup ends only when
	// the resolver returns; the channel is buffered so that it can.
	type answer struct {
		addrs []netip.Addr
		err   error
	}
	ch := make(chan answer, 1)
	go func() {
		a, err := r.LookupNetIP(ctx, "ip", host)
		ch <- answer{a, err}
	}()
	var ans answer
	select {
	case ans = <-ch:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if ans.err != nil {
		return nil, ans.err
	}
	if len(ans.addrs) == 0 {
		return nil, errors.New("the lookup returned no address")
	}
	return ans.addrs, nil
}

// classify turns an error of client.Do or of reading the reply into a
// failure of R5.
func (nc *nodeClient) classify(ctx context.Context, st *reqState, err error) *failure {
	if timedOut(ctx) {
		return timeoutFailure(st)
	}
	var te *tlsError
	var re *resolveError
	var ce *connectError
	switch {
	case errors.As(err, &te):
		attrs := []slog.Attr{
			slog.String("server_name", model.BrokerText(nc.serverName)),
			slog.String("error", model.BrokerText(te.Error())),
		}
		if nc.caFile != "" {
			attrs = append(attrs, slog.String("ca_file", nc.caFile))
		}
		return newFailure(model.ResultTLS, "TLS handshake or verification failed: "+te.Error(), attrs...)
	case errors.As(err, &re):
		return newFailure(model.ResultConnect, re.Error(), slog.String("error", model.BrokerText(re.Error())))
	case errors.As(err, &ce):
		return newFailure(model.ResultConnect, ce.Error(),
			slog.String("address", ce.addr), slog.String("error", model.BrokerText(ce.err.Error())))
	case strings.Contains(err.Error(), "server response headers exceeded"):
		return parseFailure("the response header is over 64 KiB")
	}
	// The connection broke, or closed before a reply: a connection-level
	// failure, read as `connect` (taken literally from the table of 4.1,
	// which has no class for a connection that dies mid-request).
	return newFailure(model.ResultConnect,
		"the connection failed at step "+st.get()+": "+err.Error(),
		slog.String("step", st.get()), slog.String("error", model.BrokerText(err.Error())))
}

// xmlWhere describes where the decoder gave up, from its own position only:
// the decoder's text can quote names from the reply and is never used. The
// one fixed text it knows is the invalid UTF-8 refusal.
func xmlWhere(err error) string {
	var se *xml.SyntaxError
	if !errors.As(err, &se) {
		return ""
	}
	if se.Msg == "invalid UTF-8" {
		return " (invalid UTF-8) at line " + itoa(se.Line)
	}
	return " at line " + itoa(se.Line)
}

// fetch posts one body and decodes the reply into doc, after the checks of
// design 4.1 steps 1 and 2 (status, execute-result). The request carries the
// node's session cookie when there is one; a broker that refuses the cookie
// gets the same body once more with Basic auth, under the same deadline, and
// that reply is the one that is judged. It also says what the refusal was
// about: the cookie only when the Basic login is accepted (session.settle). A
// fetch that fails spoils the request's proof that its cookie works.
func (nc *nodeClient) fetch(ctx context.Context, st *reqState, body string, page int, doc replyDoc) (f *failure) {
	st.at(page)
	defer func() {
		if f != nil {
			st.spoil()
		}
	}()
	f, refused, _ := nc.post(ctx, st, body, doc, true)
	if refused.id == 0 {
		return f
	}
	f, _, login := nc.post(ctx, st, body, doc, false)
	if nc.session.settle(refused, st.kind, login) {
		nc.p.warnNoSessions(nc.spec)
	}
	return f
}

// post makes one HTTP request: with the session cookie when withSession asks
// for it and one fits, else with Basic auth. refused reports a 401 or 403 to
// a cookie, which is no failure of its own and changes nothing yet; login is
// what the reply says about the login. Any other failure that the broker's
// reply to a cookie amounts to (`http`, `redirect`, `execute`, `parse`) is told
// to the session; that a cookie worked is told only when the whole request is
// over (run). A reply whose header or body could not be read says nothing about
// the cookie: an over-size header ends at classify, a body that was cut is
// marked unread.
func (nc *nodeClient) post(ctx context.Context, st *reqState, body string, doc replyDoc, withSession bool) (f *failure, refused refusal, login loginOutcome) {
	addrs := nc.addrs.forProbe(nc.spec.ProbeHost != "")
	l := nc.current(addrs)
	defer nc.release(l) // deferred first, so it runs after the body is closed
	user, pass, hash := nc.creds.get()
	var carried sessionRef
	if withSession {
		carried = nc.session.use(hash, addrs)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, nc.url, strings.NewReader(body))
	if err != nil {
		// uncovered: the URL is built from validated parts, so it always parses
		return newFailure(model.ResultConnect, "cannot build the request: "+err.Error()), refusal{}, loginUnknown
	}
	if carried.id != 0 {
		req.Header.Set("Cookie", sessionCookie+"="+carried.value.Reveal())
	} else {
		req.SetBasicAuth(user.Reveal(), pass.Reveal())
	}
	req.Header.Set("Content-Type", "application/xml")
	// Both bodies are read-only `show` commands. A key that is present and
	// empty makes net/http send the request again on a new connection when
	// the broker has closed the kept one; no header is sent for it.
	req.Header["Idempotency-Key"] = []string{}
	var peer netip.Addr
	trace := &httptrace.ClientTrace{
		GetConn: func(string) { st.getting() },
		GotConn: func(info httptrace.GotConnInfo) {
			st.connected()
			ap, _ := netip.ParseAddrPort(info.Conn.RemoteAddr().String()) // a TCP address always parses
			peer = ap.Addr().Unmap()
			nc.saw(l, peer)
		},
		WroteRequest: func(httptrace.WroteRequestInfo) { st.set("reply") },
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	resp, err := l.client.Do(req)
	if err != nil {
		return nc.classify(ctx, st, err), refusal{}, loginUnknown
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusOK {
		for _, c := range resp.Cookies() {
			if c.Name == sessionCookie && c.Value != "" {
				nc.session.store(c.Value, hash, peer)
				break
			}
		}
	}
	switch resp.StatusCode {
	case http.StatusOK:
		login = loginAccepted
	case http.StatusUnauthorized, http.StatusForbidden:
		login = loginRefused
	}
	f = nc.judge(ctx, st, resp, doc)
	if carried.id == 0 {
		return f, refusal{}, login
	}
	if login == loginRefused {
		return f, nc.session.refused(carried.id), login
	}
	st.carry(carried.id)
	if f != nil && !f.unread && (f.class == model.ResultHTTP || f.class == model.ResultRedirect ||
		f.class == model.ResultExecute || f.class == model.ResultParse) {
		if nc.session.failed(carried.id, st.kind, nc.p.d.Clock.Now()) {
			nc.p.warnDropWithheld(nc.spec, st.kind)
		}
	}
	return f, refusal{}, login
}

// judge checks one reply and decodes it into doc. It reads every reply to its
// end, within the limit, so that the connection is kept for the next request.
func (nc *nodeClient) judge(ctx context.Context, st *reqState, resp *http.Response, doc replyDoc) *failure {
	if code := resp.StatusCode; code != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBodyBytes)) // the body of a refusal is not used
		switch {
		case code == http.StatusUnauthorized || code == http.StatusForbidden:
			return statusFailure(model.ResultAuth, code, "HTTP status "+itoa(code))
		case code >= 300 && code <= 399:
			loc := model.BrokerText(resp.Header.Get("Location"))
			return statusFailure(model.ResultRedirect, code, "HTTP status "+itoa(code)+" refused, not followed",
				slog.String("location", loc))
		case code == statusNoSession:
			const what = "HTTP status 529: the broker has no free SEMP session; " +
				"wait for idle sessions to end, or delete unused ones on the broker"
			return statusFailure(model.ResultHTTP, code, what, slog.String("error", what))
		}
		return statusFailure(model.ResultHTTP, code, "HTTP status "+itoa(code))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		if timedOut(ctx) {
			// uncovered: the deadline would have to pass inside a reply body, which the fake broker cannot script
			return nc.classify(ctx, st, err)
		}
		f := parseFailure("the reply could not be read: " + err.Error())
		f.unread = true
		return f
	}
	if len(data) > maxBodyBytes {
		return parseFailure("the reply is over 4 MiB")
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	if err := dec.Decode(doc); err != nil {
		// A fixed text: the decoder's own text can quote element or entity
		// names from the reply, and the body is never logged (design 4.1).
		return parseFailure("the reply is not well-formed XML" + xmlWhere(err))
	}
	er := doc.execResult()
	if er == nil {
		return parseFailure("rpc-reply/execute-result is missing")
	}
	if trimXML(er.Code) != "ok" {
		attrs := []slog.Attr{slog.String("code", model.BrokerText(er.Code))}
		if er.Reason != nil {
			attrs = append(attrs, slog.String("reason", model.BrokerText(*er.Reason)))
		}
		return newFailure(model.ResultExecute, "execute-result code "+er.Code, attrs...)
	}
	return nil
}

// warnNoSessions says, once per node until the next reload, that the node's
// session cookies are not used any more.
func (p *Prober) warnNoSessions(spec model.NodeSpec) {
	p.log.LogAttrs(context.Background(), slog.LevelWarn,
		"semp session cookie refused, not used again until a reload: every poll now opens a session on the broker, whose session slots are limited",
		slog.String("site", string(spec.Site)),
		slog.String("node", string(spec.Name)))
}

// warnDropWithheld says that the node keeps its session cookie although a
// reply to it failed, because of the bound on the drops (session.failed).
func (p *Prober) warnDropWithheld(spec model.NodeSpec, kind model.ProbeKind) {
	p.log.LogAttrs(context.Background(), slog.LevelWarn,
		"semp session kept although a reply failed: the node has logged in again three times in 15 minutes for this request kind; a reload logs in again",
		slog.String("site", string(spec.Site)),
		slog.String("node", string(spec.Name)),
		slog.String("probe", kind.String()))
}
