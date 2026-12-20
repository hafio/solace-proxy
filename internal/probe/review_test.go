package probe

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/secret"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// serverSeesClose fails the test unless the server side of conn is closed by
// the client within the test deadline: it reads until an error, and a read
// timeout means the client kept the connection.
func serverSeesClose(t *testing.T, conn net.Conn) {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	for {
		if _, err := conn.Read(buf); err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				t.Fatal("the client kept the connection open after its request ended")
			}
			return
		}
	}
}

// stalledNode listens, accepts one connection and never answers it. The
// accepted connection arrives on the returned channel.
func stalledNode(t *testing.T) (string, <-chan net.Conn) {
	t.Helper()
	l := testkit.Listen(t)
	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := l.Accept()
		if err == nil {
			accepted <- c
		}
	}()
	return l.Addr().String(), accepted
}

// goRun makes one request in the background.
func (e *env) goRun(nc *nodeClient) <-chan requestResult {
	done := make(chan requestResult, 1)
	go func() { done <- e.run(nc, model.ProbeRedundancy) }()
	return done
}

// expire fires the request deadline (its timer is armed before anything
// else happens in a request) and returns the result.
func (e *env) expire(done <-chan requestResult) requestResult {
	e.t.Helper()
	e.clock.Advance(e.probes().Semp.Timeout)
	select {
	case res := <-done:
		return res
	case <-time.After(testkit.Wait):
		e.t.Fatal("the request did not end at its deadline")
		return requestResult{}
	}
}

// stalledRequest runs one request against a node that accepts and never
// answers, waits until the client has written its first bytes (the
// ClientHello, or the HTTP request), and lets the deadline pass.
func (e *env) stalledRequest(scheme model.SempScheme) (requestResult, net.Conn) {
	e.t.Helper()
	addr, accepted := stalledNode(e.t)
	done := e.goRun(e.client(e.specFor("a", "a1", addr, scheme)))
	var conn net.Conn
	select {
	case conn = <-accepted:
	case <-time.After(testkit.Wait):
		e.t.Fatal("the node saw no connection")
	}
	if err := conn.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		e.t.Fatal(err)
	}
	if _, err := conn.Read(make([]byte, 1)); err != nil {
		e.t.Fatalf("the client wrote nothing: %v", err)
	}
	return e.expire(done), conn
}

// TestHandshakeEndsWithTheRequest: a node that accepts TCP and never answers
// the ClientHello costs the request its timeout and the prober its socket:
// the server side sees the connection closed (design 4.1, one deadline).
func TestHandshakeEndsWithTheRequest(t *testing.T) {
	e := newEnv(t)
	res, conn := e.stalledRequest(model.SchemeHTTPS)
	if res.result != model.ResultTimeout || !strings.Contains(res.fail.msg, "step tls") {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	serverSeesClose(t, conn)
}

// TestUnansweredRequestEndsWithTheRequest: the same for plain HTTP, where
// the request is sent and the reply never comes.
func TestUnansweredRequestEndsWithTheRequest(t *testing.T) {
	e := newEnv(t)
	res, conn := e.stalledRequest(model.SchemeHTTP)
	if res.result != model.ResultTimeout || !strings.Contains(res.fail.msg, "step reply") {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	serverSeesClose(t, conn)
}

// TestDialEndsWithTheRequest: the context the dial runs under ends when the
// request ends (a dial to an address that drops the SYN is not left behind).
func TestDialEndsWithTheRequest(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	nc := e.client(spec)
	entered := make(chan struct{}, 1)
	ended := make(chan error, 1)
	nc.dialer.ControlContext = func(ctx context.Context, _, _ string, _ syscall.RawConn) error {
		entered <- struct{}{}
		select {
		case <-ctx.Done():
			ended <- ctx.Err()
		case <-time.After(testkit.Wait):
			ended <- nil
		}
		return errors.New("the test's dial never completes")
	}
	done := e.goRun(nc)
	select {
	case <-entered:
	case <-time.After(testkit.Wait):
		t.Fatal("the dial never started")
	}
	if res := e.expire(done); res.result != model.ResultTimeout {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	if err := <-ended; err == nil {
		t.Error("the dial was still running after its request ended")
	}
}

// TestAddressesAreTriedWithinTheDeadline: a first address that never
// connects gets only its share of the request deadline, so the healthy
// second address is tried (design 4.1: the addresses are tried in order
// within the one deadline).
func TestAddressesAreTriedWithinTheDeadline(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec)
	dead := netip.MustParseAddr("192.0.2.1")
	nc.addrs.record(false, []netip.Addr{dead, netip.MustParseAddr("127.0.0.1")}, e.clock.Now())
	entered := make(chan struct{}, 1)
	nc.dialer.ControlContext = func(ctx context.Context, _, address string, _ syscall.RawConn) error {
		if !strings.HasPrefix(address, dead.String()+":") {
			return nil
		}
		entered <- struct{}{}
		select {
		case <-ctx.Done():
		case <-time.After(testkit.Wait):
		}
		return ctx.Err()
	}
	done := make(chan requestResult, 1)
	go func() { done <- e.run(nc, model.ProbeRedundancy) }()
	select {
	case <-entered:
	case <-time.After(testkit.Wait):
		t.Fatal("the first address was never tried")
	}
	e.clock.Advance(1500 * time.Millisecond) // the first address's share of the 3 s
	select {
	case res := <-done:
		if res.result != model.ResultOK {
			t.Fatalf("%v %v", res.result, res.fail)
		}
	case <-time.After(testkit.Wait):
		t.Fatal("the second address was not tried")
	}
	if node.Counts().Redundancy != 1 {
		t.Errorf("requests %d", node.Counts().Redundancy)
	}
}

// stuckResolver ignores its context and answers only when released.
type stuckResolver struct {
	started chan struct{}
	release chan struct{}
	calls   atomic.Int32
}

func newStuckResolver() *stuckResolver {
	return &stuckResolver{started: make(chan struct{}, 64), release: make(chan struct{})}
}

func (r *stuckResolver) LookupNetIP(_ context.Context, _, _ string) ([]netip.Addr, error) {
	r.calls.Add(1)
	r.started <- struct{}{}
	<-r.release
	return nil, errors.New("released late")
}

// TestResolverThatIgnoresItsContext: a lookup that ignores ctx costs its
// caller the lookup deadline and no more; the next refresh runs, and Close
// does not wait for the stray lookup (its goroutine ends when the resolver
// returns).
func TestResolverThatIgnoresItsContext(t *testing.T) {
	e := newEnv(t)
	stuck := newStuckResolver()
	e.p.d.Resolver = stuck
	t.Cleanup(func() {
		select {
		case <-stuck.release:
		default:
			close(stuck.release)
		}
	})
	_, spec := e.startNode("a", "a1")
	spec.Host = "stuck.example.internal"
	ns := &nodeState{spec: spec, addrs: &addrCache{}}
	n := dnsName{host: spec.Host}
	for i := 1; i <= 2; i++ {
		done := make(chan struct{})
		go func() {
			e.p.lookupOne(context.Background(), ns, n, e.probes().Semp.Timeout)
			close(done)
		}()
		select {
		case <-stuck.started:
		case <-time.After(testkit.Wait):
			t.Fatalf("refresh %d never reached the resolver", i)
		}
		until(t, "the lookup deadline timer", func() bool { return e.clock.Pending() >= 1 })
		e.clock.Advance(e.probes().Semp.Timeout)
		select {
		case <-done:
		case <-time.After(testkit.Wait):
			t.Fatalf("refresh %d waited for a resolver that ignores its context", i)
		}
		if got := int(stuck.calls.Load()); got != i {
			t.Errorf("after refresh %d the resolver was called %d times", i, got)
		}
	}
	if snap := ns.addrs.snapshot(); !strings.Contains(snap.LastError, "timed out") {
		t.Errorf("last error %q", snap.LastError)
	}
	// Close with a lookup still stuck
	e.startWithRefresh(time.Minute, spec)
	until(t, "a lookup in the stuck resolver", func() bool { return stuck.calls.Load() >= 3 })
	closed := make(chan struct{})
	go func() {
		e.p.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(testkit.Wait):
		t.Fatal("Close waited for a resolver that ignores its context")
	}
}

// orderClock records the order of Now and NewTicker calls and of ticker
// resets, to show that the schedule origin is taken before the ticker exists.
type orderClock struct {
	*testkit.FakeClock
	mu    sync.Mutex
	calls []string
}

func (c *orderClock) add(s string) {
	c.mu.Lock()
	c.calls = append(c.calls, s)
	c.mu.Unlock()
}

func (c *orderClock) take() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := c.calls
	c.calls = nil
	return out
}

func (c *orderClock) Now() time.Time {
	c.add("now")
	return c.FakeClock.Now()
}

func (c *orderClock) NewTicker(d time.Duration) model.Ticker {
	c.add("ticker")
	return &orderTicker{Ticker: c.FakeClock.NewTicker(d), c: c}
}

type orderTicker struct {
	model.Ticker
	c *orderClock
}

func (t *orderTicker) Reset(d time.Duration) {
	t.c.add("reset")
	t.Ticker.Reset(d)
}

// lastBefore returns the call that precedes the first call named name.
func lastBefore(calls []string, name string) string {
	for i, c := range calls {
		if c == name && i > 0 {
			return calls[i-1]
		}
	}
	return ""
}

// TestTickerOriginIsTakenFirst: the origin of the schedule is read before the
// ticker is created or reset, at start and at a reload that restarts it, so
// a real tick can never arrive before origin + n * interval and be taken for
// the previous tick (it would be skipped as already run). A tick at exactly
// origin + interval then is round 2.
func TestTickerOriginIsTakenFirst(t *testing.T) {
	e := newEnv(t)
	oc := &orderClock{FakeClock: e.clock}
	e.p.d.Clock = oc
	_, spec := e.startNode("a", "a1")
	s := Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}
	cfg, err := e.p.buildConfig(s)
	if err != nil {
		t.Fatal(err)
	}
	oc.take()
	r := newRunner(e.p, cfg)
	t.Cleanup(r.ticker.Stop)
	if got := lastBefore(oc.take(), "ticker"); got != "now" {
		t.Errorf("at start the call before NewTicker is %q, want now", got)
	}
	r.tick()
	e.clock.Advance(3 * time.Second) // exactly origin + interval
	r.tick()
	if r.lastNumber != 2 {
		t.Errorf("the tick at origin + interval is round %d, want 2", r.lastNumber)
	}
	s.Probes.Interval = 6 * time.Second
	cfg2, err := e.p.buildConfig(s)
	if err != nil {
		t.Fatal(err)
	}
	oc.take()
	r.reload(reloadReq{cfg: cfg2, done: make(chan struct{})})
	if got := lastBefore(oc.take(), "reset"); got != "now" {
		t.Errorf("at a reload the call before Reset is %q, want now", got)
	}
}

// flakyLoad reads every file except the failAt-th read.
func flakyLoad(failAt int32) func(string) (secret.Secret, error) {
	var calls atomic.Int32
	return func(path string) (secret.Secret, error) {
		if calls.Add(1) == failAt {
			return secret.Secret{}, os.ErrPermission
		}
		return secret.LoadFile(path)
	}
}

// TestBackoffSurvivesAFailedReread: when the re-read at the first rejection
// fails, the hash of the content in use is kept, so the next readable and
// unchanged files do not end the backoff as "a file changed".
func TestBackoffSurvivesAFailedReread(t *testing.T) {
	e := newEnv(t)
	e.p.d.LoadSecret = flakyLoad(3) // reads 1 and 2 load at Start, read 3 is the re-read
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Auth.Password = "the-right-one" })
	e.start(model.ModeHA, nil, spec)
	if r := e.sink.next(t); r.Nodes[0].P1.Result != model.ResultAuth {
		t.Fatalf("%+v", r.Nodes[0].P1)
	}
	if n := len(e.logs.lines("level=WARN", "could not be re-read")); n != 1 {
		t.Fatalf("%d re-read warnings", n)
	}
	e.settle(3)
	if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultAuth { // the attempt at t=3
		t.Fatalf("t=3 %+v", r.Nodes[0].P1)
	}
	e.settle(3)
	if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultBackoff { // t=6: no attempt
		t.Fatalf("t=6 %+v: the backoff ended although no file changed", r.Nodes[0].P1)
	}
	if n := len(e.logs.lines("semp auth backoff ended")); n != 0 {
		t.Errorf("%d backoff-ended lines", n)
	}
}

// TestMalformedXMLTextIsFixed: the log text of a malformed reply or cookie
// holds the line and no name from the reply (design 4.1: the body is never
// logged).
func TestMalformedXMLTextIsFixed(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	raw := `<rpc-reply><leaky-element-name></rpc-reply>`
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{RawBody: []byte(raw)} })
	res := e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultParse || !strings.Contains(res.fail.msg, "line 1") {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	e.p.logFailure(spec, model.ProbeRedundancy, res.fail, 0)
	if out := e.logs.String(); strings.Contains(out, "leaky-element-name") {
		t.Errorf("the log quotes the reply: %s", out)
	}
	_, f := checkCookie(`<rpc><show><message-vpn></leaky-cookie-name></rpc>`)
	if f == nil || strings.Contains(f.msg, "leaky-cookie-name") || strings.Contains(fmt.Sprint(f.attrs), "leaky-cookie-name") {
		t.Errorf("cookie failure %v", f)
	}
}

// TestCookieMoreShapes: CDATA and character references reach the check as
// decoded text and are re-encoded escaped; a processing instruction, a
// directive and a repeated semp-version are refused; a repeated leaf is
// accepted (the 64 KiB cap is there because of it).
func TestCookieMoreShapes(t *testing.T) {
	const head = `<rpc semp-version="x"><show><message-vpn>`
	const tail = `</message-vpn></show></rpc>`
	accepted := map[string]string{
		"cdata in a leaf":     head + `<vpn-name><![CDATA[a<b]]></vpn-name>` + tail,
		"character reference": head + `<vpn-name>&#x41;&#66;</vpn-name>` + tail,
		"repeated leaf":       head + `<vpn-name>a</vpn-name><vpn-name>b</vpn-name>` + tail,
	}
	want := map[string]string{
		"cdata in a leaf":     `<vpn-name>a&lt;b</vpn-name>`,
		"character reference": `<vpn-name>AB</vpn-name>`,
		"repeated leaf":       `<vpn-name>a</vpn-name><vpn-name>b</vpn-name>`,
	}
	for name, raw := range accepted {
		out, f := checkCookie(raw)
		if f != nil || !strings.Contains(out, want[name]) {
			t.Errorf("%s: out %q failure %v", name, out, f)
		}
	}
	refused := map[string]string{
		"processing instruction": `<rpc><?pi data?><show><message-vpn/></show></rpc>`,
		"xml declaration":        `<?xml version="1.0"?><rpc><show><message-vpn/></show></rpc>`,
		"directive":              `<rpc><!DOCTYPE x><show><message-vpn/></show></rpc>`,
		"duplicate attribute":    `<rpc semp-version="a" semp-version="b"><show><message-vpn/></show></rpc>`,
		"cdata outside a leaf":   `<rpc><![CDATA[x]]><show><message-vpn/></show></rpc>`,
	}
	for name, raw := range refused {
		if _, f := checkCookie(raw); f == nil || f.class != model.ResultParse {
			t.Errorf("%s: failure %v", name, f)
		}
	}
}

// replyLen asks the node directly for the length of its normal P1 reply.
func replyLen(t *testing.T, spec model.NodeSpec) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "http://"+net.JoinHostPort(spec.Host, fmt.Sprint(spec.SempPort))+semPath, strings.NewReader(bodyRedundancy))
	if err != nil {
		t.Fatal(err)
	}
	req.SetBasicAuth(fakebroker.DefaultUsername, fakebroker.DefaultPassword)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return len(b)
}

// TestBodyCapAtTheEdge: a reply of exactly 4 MiB is read to the end and
// answers; one byte more is parse.
func TestBodyCapAtTheEdge(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec)
	pad := maxBodyBytes - replyLen(t, spec) - len("<!---->")
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{OversizeBytes: pad} })
	if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultOK {
		t.Errorf("exactly 4 MiB: %v %v", res.result, res.fail)
	}
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{OversizeBytes: pad + 1} })
	if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultParse || !strings.Contains(res.fail.msg, "4 MiB") {
		t.Errorf("4 MiB + 1: %v %v", res.result, res.fail)
	}
}

// TestDialOutsideARequest: a dial that carries no request state still
// connects (the join of the request's context is then a no-op).
func TestDialOutsideARequest(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	conn, err := e.client(spec).dial(context.Background(), "tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
}

// TestXMLWhere: only the position of a syntax error is described, never its
// text; any other error has no position.
func TestXMLWhere(t *testing.T) {
	if got := xmlWhere(io.EOF); got != "" {
		t.Errorf("a plain error: %q", got)
	}
	if got := xmlWhere(&xml.SyntaxError{Msg: "element <secret-name> closed by </x>", Line: 7}); got != " at line 7" {
		t.Errorf("a syntax error: %q", got)
	}
}

// TestRequestEndAfterShutdown: a request that ends when the prober is
// already shut down reports nowhere and returns.
func TestRequestEndAfterShutdown(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	ns := &nodeState{spec: spec, addrs: &addrCache{}}
	for len(e.p.events) < cap(e.p.events) { // no room: only the shutdown can end the send
		e.p.events <- endEvent{}
	}
	e.p.cancel()
	now := e.clock.Now()
	limit := now.Add(e.probes().Semp.Timeout)
	fl := &flight{id: 1, start: now, limit: limit, st: newReqState(limit)}
	e.p.request(context.Background(), ns, e.client(spec), model.ProbeRedundancy, fl)
}
