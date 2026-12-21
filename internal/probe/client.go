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

// nodeClient is the HTTP client of one node: one transport per node, with no
// environment proxy, no cookie jar, TLS 1.2 or later, HTTP/1.1, keep-alive
// off (so every request opens a fresh connection, E20), compression off, the
// response header bounded (E40) and redirects refused (design 4.1).
type nodeClient struct {
	p          *Prober
	spec       model.NodeSpec
	url        string
	client     *http.Client
	tlsConfig  *tls.Config // nil for plain HTTP
	serverName string      // the verified name
	caFile     string
	addrs      *addrCache
	creds      *credStore
	vpns       *vpnSet
	dialer     net.Dialer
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
	addrs *addrCache, creds *credStore, vpns *vpnSet) *nodeClient {
	scheme := string(spec.SempScheme)
	nc := &nodeClient{
		p: p, spec: spec, tlsConfig: tlsCfg, serverName: serverName, caFile: probes.Semp.TLS.CAFile,
		addrs: addrs, creds: creds, vpns: vpns,
	}
	hostPort := net.JoinHostPort(spec.ProbeAddress(), strconv.Itoa(spec.SempPort))
	u := url.URL{Scheme: scheme, Host: hostPort, Path: semPath}
	nc.url = u.String()
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	tr := &http.Transport{
		Proxy:                  nil, // never the environment's proxy
		DialContext:            nc.dial,
		DialTLSContext:         nc.dialTLS,
		DisableKeepAlives:      true,
		DisableCompression:     true,
		MaxResponseHeaderBytes: maxHeaderBytes,
		Protocols:              protocols,
	}
	nc.client = &http.Client{
		Transport: tr,
		// Redirects are refused, so credentials never follow one; the 3xx is
		// the class `redirect` (design 4.1).
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return nc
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
		st.set("resolve")
		var err error
		addrs, err = lookup(ctx, nc.p.d.Resolver, nc.spec.ProbeAddress())
		if err != nil {
			return nil, &resolveError{err: err}
		}
	}
	st.set("connect")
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
	st.set("tls")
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
// design 4.1 steps 1 and 2 (status, execute-result).
func (nc *nodeClient) fetch(ctx context.Context, st *reqState, body string, page int, doc replyDoc) *failure {
	st.at(page)
	user, pass := nc.creds.get()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, nc.url, strings.NewReader(body))
	if err != nil { // the URL is built from validated parts: not reachable
		return newFailure(model.ResultConnect, "cannot build the request: "+err.Error())
	}
	req.SetBasicAuth(user.Reveal(), pass.Reveal())
	req.Header.Set("Content-Type", "application/xml")
	trace := &httptrace.ClientTrace{
		GotConn:      func(httptrace.GotConnInfo) { st.set("send") },
		WroteRequest: func(httptrace.WroteRequestInfo) { st.set("reply") },
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	resp, err := nc.client.Do(req)
	if err != nil {
		return nc.classify(ctx, st, err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch code := resp.StatusCode; {
	case code == http.StatusOK:
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return statusFailure(model.ResultAuth, code, "HTTP status "+itoa(code))
	case code >= 300 && code <= 399:
		loc := model.BrokerText(resp.Header.Get("Location"))
		return statusFailure(model.ResultRedirect, code, "HTTP status "+itoa(code)+" refused, not followed",
			slog.String("location", loc))
	default:
		return statusFailure(model.ResultHTTP, code, "HTTP status "+itoa(code))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		// uncovered: a body read error needs a connection cut inside a reply body, which the fake broker cannot script
		if timedOut(ctx) {
			return nc.classify(ctx, st, err)
		}
		return parseFailure("the reply could not be read: " + err.Error())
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
