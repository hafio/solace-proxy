package probe

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// p1Reply is a normal P1 reply, for the tests that need a server the fake
// broker cannot script.
const p1Reply = `<rpc-reply><rpc><show><redundancy><active-standby-role>Primary</active-standby-role>` +
	`<virtual-routers><primary><status><activity>Local Active</activity></status></primary></virtual-routers>` +
	`</redundancy></show></rpc><execute-result code="ok"/></rpc-reply>`

// mustRun makes one P1 request that has to answer.
func (e *env) mustRun(nc *nodeClient) {
	e.t.Helper()
	if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultOK {
		e.t.Fatalf("result %v: %v", res.result, res.fail)
	}
}

// lastRequest is the latest request a node logged.
func lastRequest(t *testing.T, n *fakebroker.Node) fakebroker.Request {
	t.Helper()
	reqs := n.Requests()
	if len(reqs) == 0 {
		t.Fatal("the node logged no request")
	}
	return reqs[len(reqs)-1]
}

// noWarn fails on any WARN or ERROR line.
func (e *env) noWarn() {
	e.t.Helper()
	if lines := append(e.logs.lines("level=WARN"), e.logs.lines("level=ERROR")...); len(lines) != 0 {
		e.t.Errorf("log lines %q", lines)
	}
}

// okRound advances to the next tick and fails unless every request of the
// round answered.
func (e *env) okRound() {
	e.t.Helper()
	e.settle(3)
	r := e.tickRound(3 * time.Second)
	for _, nr := range r.Nodes {
		if nr.P1.Result != model.ResultOK || (nr.HasP2a && nr.P2a.Result != model.ResultOK) {
			e.t.Fatalf("round %d: %+v", r.Number, nr)
		}
	}
}

// TestE20OneConnectionAndLoginPerKind: many polls use one connection and one
// login per request kind, and a request with the session cookie carries no
// Authorization header.
func TestE20OneConnectionAndLoginPerKind(t *testing.T) {
	for mode, kinds := range map[model.Mode]int{model.ModeHA: 1, model.ModeDR: 2} {
		t.Run(string(mode), func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			// The first answers are held back, so that in dr mode the two
			// kinds are in flight together and each opens its connection.
			node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 500 * time.Millisecond })
			e.start(mode, []string{"v"}, spec)
			// ticker, DNS timer, watchdog, a request timer and an answer delay per kind, round close
			e.settle(4 + 2*kinds)
			e.clock.Advance(500 * time.Millisecond)
			e.sink.next(t)
			node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 0 })
			e.settle(3)
			e.tickRound(2500 * time.Millisecond)
			for i := 0; i < 4; i++ {
				e.okRound()
			}
			c := node.Counts()
			if c.Total != 6*kinds || c.Connections != kinds || c.Logins != kinds || c.Unauthorized != 0 {
				t.Errorf("counts %+v, want %d connections and logins", c, kinds)
			}
			for i, r := range node.Requests() {
				first := i < kinds
				if r.HasAuth != first || r.SessionOK == first {
					t.Errorf("request %d: %+v", i, r)
				}
			}
			e.noWarn()
			e.assertNoSecrets()
		})
	}
}

// TestE20BrokerWithoutCookies: a broker that sets no cookie is asked with
// Basic auth every time, on the kept connection, and that is no error.
func TestE20BrokerWithoutCookies(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Sessions.NoCookie = true })
	nc := e.client(spec)
	for i := 0; i < 3; i++ {
		e.mustRun(nc)
	}
	if c := node.Counts(); c.Connections != 1 || c.Logins != 3 {
		t.Errorf("counts %+v", c)
	}
	if r := lastRequest(t, node); !r.HasAuth || r.HasSession {
		t.Errorf("request %+v", r)
	}
	e.noWarn()
}

// TestE20EndedSessionLogsInAgain: a session the broker has ended costs one
// refused request and one new login inside the same request, whether the
// broker answers 401 or 403, and is no failure.
func TestE20EndedSessionLogsInAgain(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(itoa(status), func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			node.Update(func(s *fakebroker.Script) { s.Sessions.RefusalStatus = status })
			nc := e.client(spec)
			e.mustRun(nc)
			e.mustRun(nc) // proves the cookie
			node.EndSessions()
			e.mustRun(nc)
			e.mustRun(nc)
			if c := node.Counts(); c.Logins != 2 || c.Unauthorized != 1 || c.Total != 5 || c.Connections != 1 {
				t.Errorf("counts %+v", c)
			}
			if r := lastRequest(t, node); !r.SessionOK {
				t.Errorf("request %+v", r)
			}
			e.noWarn()
			e.assertNoSecrets()
		})
	}
}

// TestR6RotatedPasswordWithASession: a password changed on the broker and in
// the files is met as before: the cookie and then the credentials in memory
// are refused, the backoff starts, the files are re-read and the next attempt
// answers.
func TestR6RotatedPasswordWithASession(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	e.start(model.ModeHA, nil, spec)
	e.sink.next(t)
	node.Update(func(s *fakebroker.Script) { s.Auth.Password = "rotated-password" })
	e.writeCreds(fakebroker.DefaultUsername, "rotated-password")
	e.settle(3)
	if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultAuth {
		t.Fatalf("%+v", r.Nodes[0].P1)
	}
	e.okRound()
	if c := node.Counts(); c.Unauthorized != 2 || c.Logins != 2 {
		t.Errorf("counts %+v", c)
	}
	if n := len(e.logs.lines("level=ERROR", "semp credentials rejected")); n != 1 {
		t.Errorf("%d ERROR lines", n)
	}
	e.assertNoSecrets()
}

// TestE20ChangedCredentialsDoNotUseTheOldSession: after the credential files
// were read with another content, the cookie of the old login is not sent,
// though the broker would still take it.
func TestE20ChangedCredentialsDoNotUseTheOldSession(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Auth.Required = false })
	nc := e.client(spec)
	e.mustRun(nc)
	e.mustRun(nc)
	e.writeCreds("another-account", "another-password")
	if _, err := nc.creds.reload(); err != nil {
		t.Fatal(err)
	}
	e.mustRun(nc)
	if r := lastRequest(t, node); !r.HasAuth || r.HasSession {
		t.Errorf("request %+v", r)
	}
	e.mustRun(nc)
	if r := lastRequest(t, node); r.HasAuth || !r.SessionOK {
		t.Errorf("request %+v", r)
	}
	if c := node.Counts(); c.Logins != 2 {
		t.Errorf("counts %+v", c)
	}
}

// TestE20FailureOnASession: a failure that the broker answered to a cookie the
// request's kind had worked with (status, execute-result or a reply that could
// not be used) drops it, so that the next request logs in.
func TestE20FailureOnASession(t *testing.T) {
	cases := map[string]struct {
		failure fakebroker.Failure
		want    model.ProbeResult
		login   bool
	}{
		"execute":   {fakebroker.Failure{ExecuteCode: "fail"}, model.ResultExecute, true},
		"http 500":  {fakebroker.Failure{HTTPStatus: http.StatusInternalServerError}, model.ResultHTTP, true},
		"redirect":  {fakebroker.Failure{Location: "https://elsewhere.example.internal/"}, model.ResultRedirect, true},
		"malformed": {fakebroker.Failure{Malformed: true}, model.ResultParse, true},
		// an ended session may be answered with status 200 and no normal reply
		"no result": {fakebroker.Failure{NoExecuteResult: true}, model.ResultParse, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			nc := e.client(spec)
			e.mustRun(nc)
			e.mustRun(nc)
			node.Update(func(s *fakebroker.Script) { s.Failure = tc.failure })
			res := e.run(nc, model.ProbeRedundancy)
			if res.result != tc.want {
				t.Fatalf("%v %v", res.result, res.fail)
			}
			e.p.logFailure(spec, model.ProbeRedundancy, res.fail, 0)
			node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{} })
			e.mustRun(nc)
			if r := lastRequest(t, node); r.HasAuth != tc.login {
				t.Errorf("request %+v, want a login: %v", r, tc.login)
			}
			e.assertNoSecrets(res, res.fail)
		})
	}
}

// TestE20StandingFailureDoesNotLogInEveryPoll: a cookie that never worked is
// kept through a failure that stays.
func TestE20StandingFailureDoesNotLogInEveryPoll(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.ExecuteCode = "fail" })
	nc := e.client(spec)
	for i := 0; i < 4; i++ {
		if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultExecute {
			t.Fatalf("%v %v", res.result, res.fail)
		}
	}
	if c := node.Counts(); c.Logins != 1 || c.Total != 4 {
		t.Errorf("counts %+v", c)
	}
}

// TestE20RefusedCookiesAreGivenUp: three cookies in a row that are refused
// before they ever worked stop the use of cookies with one WARN; a reload
// tries them again.
func TestE20RefusedCookiesAreGivenUp(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Sessions.Refuse = true })
	e.start(model.ModeHA, nil, spec)
	e.sink.next(t)
	for i := 0; i < 5; i++ {
		e.okRound()
	}
	if c := node.Counts(); c.Unauthorized != 3 || c.Logins != 6 {
		t.Errorf("counts %+v", c)
	}
	if r := lastRequest(t, node); !r.HasAuth || r.HasSession {
		t.Errorf("request %+v", r)
	}
	if lines := e.logs.lines("level=WARN"); len(lines) != 1 || !strings.Contains(lines[0], "semp session cookie refused") ||
		!strings.Contains(lines[0], "node=a1") {
		t.Errorf("WARN lines %q", lines)
	}
	if n := len(e.logs.lines("level=ERROR")); n != 0 {
		t.Errorf("%d ERROR lines", n)
	}
	e.settle(3)
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	e.okRound() // logs in and takes the cookie
	e.okRound() // sends it
	if c := node.Counts(); c.Unauthorized != 4 {
		t.Errorf("after the reload: %+v", c)
	}
	e.assertNoSecrets()
}

// TestR5NoFreeSession: a 529 is class http and says what it means and what to
// do.
func TestR5NoFreeSession(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Sessions.Max = 1 })
	e.mustRun(e.client(spec))
	res := e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultHTTP || res.fail.status != 529 || !strings.Contains(res.fail.msg, "no free SEMP session") {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	e.p.logFailure(spec, model.ProbeRedundancy, res.fail, 0)
	lines := e.failLines("http")
	if len(lines) != 1 || !strings.Contains(lines[0], "status=529") || !strings.Contains(lines[0], "delete unused ones") {
		t.Errorf("log %q", lines)
	}
}

// TestE20IgnoredCookies: an empty or over-long session cookie and any other
// cookie are not sent back; one of exactly 4 KiB is.
func TestE20IgnoredCookies(t *testing.T) {
	cases := map[string]struct {
		set  string // the Set-Cookie header of every reply
		sent bool
	}{
		"empty":    {"Session=; Path=/", false},
		"over":     {"Session=" + strings.Repeat("s", maxSessionBytes+1), false},
		"other":    {"ProxySession=abc; Path=/", false},
		"at limit": {"Session=" + strings.Repeat("s", maxSessionBytes), true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var cookies []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				cookies = append(cookies, r.Header.Get("Cookie"))
				mu.Unlock()
				w.Header().Set("Set-Cookie", tc.set)
				_, _ = w.Write([]byte(p1Reply))
			}))
			defer srv.Close()
			e := newEnv(t)
			nc := e.client(e.specFor("a", "a1", strings.TrimPrefix(srv.URL, "http://"), model.SchemeHTTP))
			e.mustRun(nc)
			e.mustRun(nc)
			mu.Lock()
			defer mu.Unlock()
			if len(cookies) != 2 || cookies[0] != "" || (cookies[1] != "") != tc.sent {
				t.Errorf("cookie headers of length %d and %d", len(cookies[0]), len(cookies[len(cookies)-1]))
			}
		})
	}
}

// TestE20ClosedKeptConnectionIsReplacedWithinTheRequest: a broker that closes
// a kept connection when the next request arrives costs a new connection, not
// a failed poll. No Idempotency-Key header goes out.
func TestE20ClosedKeptConnectionIsReplacedWithinTheRequest(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]bool{}
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		requests++
		if _, sent := r.Header["Idempotency-Key"]; sent {
			t.Error("an Idempotency-Key header was sent")
		}
		if seen[r.RemoteAddr] {
			panic(http.ErrAbortHandler) // closes the connection without a reply
		}
		seen[r.RemoteAddr] = true
		_, _ = w.Write([]byte(p1Reply))
	}))
	defer srv.Close()
	e := newEnv(t)
	nc := e.client(e.specFor("a", "a1", strings.TrimPrefix(srv.URL, "http://"), model.SchemeHTTP))
	for i := 0; i < 3; i++ {
		e.mustRun(nc)
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 5 || len(seen) != 3 {
		t.Errorf("%d requests on %d connections, want 5 on 3", requests, len(seen))
	}
}

// TestE20BrokerClosesTheIdleConnection: a connection the broker closed between
// two polls is replaced, with the session kept and no line logged.
func TestE20BrokerClosesTheIdleConnection(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	e.start(model.ModeHA, nil, spec)
	e.sink.next(t)
	node.DropConnections()
	until(t, "the connections to be gone", func() bool { return node.OpenConnections() == 0 })
	e.okRound()
	if c := node.Counts(); c.Connections != 2 || c.Logins != 1 {
		t.Errorf("counts %+v", c)
	}
	e.noWarn()
}

// TestR3TimeoutStepOnAKeptConnection: a request that hangs on a kept
// connection timed out waiting for the reply.
func TestR3TimeoutStepOnAKeptConnection(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec)
	e.mustRun(nc)
	node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true })
	done := e.goRun(nc)
	until(t, "the second request at the broker", func() bool { return node.Counts().Redundancy == 2 })
	res := e.expire(done)
	if res.result != model.ResultTimeout || !strings.Contains(res.fail.msg, "step reply") {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	if c := node.Counts(); c.Connections != 1 {
		t.Errorf("counts %+v", c)
	}
	until(t, "the half-read connection to be closed", func() bool { return node.OpenConnections() == 0 })
}

// TestDialStepAfterAConnection: a dial that goes on after the request was
// handed a connection does not move its step back.
func TestDialStepAfterAConnection(t *testing.T) {
	st := newReqState(time.Time{})
	st.getting()
	st.dialing("connect")
	if got := st.get(); got != "connect" {
		t.Errorf("step %q", got)
	}
	st.connected()
	st.dialing("tls")
	if got := st.get(); got != "send" {
		t.Errorf("step %q", got)
	}
}

// twoAddresses serves two fake brokers on one port at two loopback addresses,
// and returns them with a node whose host name the test resolves by writing
// the address cache.
func (e *env) twoAddresses() (a, b *fakebroker.Node, spec model.NodeSpec) {
	e.t.Helper()
	a, spec = e.startNode("a", "a1")
	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.2", itoa(spec.SempPort)))
	if err != nil {
		e.t.Fatal(err)
	}
	b = fakebroker.New(e.clock, nil)
	if err := b.Start(l); err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = b.Close() })
	spec.Host = "broker.example.internal"
	return a, b, spec
}

// TestE20AddressChange: a kept connection and its session cookie do not
// outlive the node's address; the order of the addresses does not matter.
func TestE20AddressChange(t *testing.T) {
	e := newEnv(t)
	a, b, spec := e.twoAddresses()
	nc := e.client(spec)
	first, second := netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("127.0.0.2")
	nc.addrs.record(false, []netip.Addr{first}, e.clock.Now())
	e.mustRun(nc)
	e.mustRun(nc)
	nc.addrs.record(false, []netip.Addr{second}, e.clock.Now())
	e.mustRun(nc)
	if r := lastRequest(t, b); !r.HasAuth || r.HasSession {
		t.Errorf("first request at the new address: %+v", r)
	}
	until(t, "the old connection to be closed", func() bool { return a.OpenConnections() == 0 })
	for _, order := range [][]netip.Addr{{second, first}, {netip.MustParseAddr("::ffff:127.0.0.2"), first}} {
		nc.addrs.record(false, order, e.clock.Now())
		e.mustRun(nc)
	}
	if ca, cb := a.Counts(), b.Counts(); ca.Total != 2 || cb.Total != 3 || cb.Connections != 1 || cb.Logins != 1 {
		t.Errorf("counts old %+v new %+v", ca, cb)
	}
}

// TestE20AddressChangeDuringARequest: a request in flight while the address
// changes ends on its old connection, which is then closed; its cookie does
// not reach the new address.
func TestE20AddressChangeDuringARequest(t *testing.T) {
	e := newEnv(t)
	a, b, spec := e.twoAddresses()
	nc := e.client(spec)
	nc.addrs.record(false, []netip.Addr{netip.MustParseAddr("127.0.0.1")}, e.clock.Now())
	a.Update(func(s *fakebroker.Script) { s.Failure.Delay = time.Second })
	done := e.goRun(nc)
	until(t, "the request at the old address", func() bool { return a.Counts().Redundancy == 1 })
	e.settle(2) // the request timer and the answer delay
	nc.addrs.record(false, []netip.Addr{netip.MustParseAddr("127.0.0.2")}, e.clock.Now())
	if res := e.run(nc, model.ProbeMessageVPN); res.result != model.ResultOK {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	e.clock.Advance(time.Second)
	if res := <-done; res.result != model.ResultOK {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	until(t, "the old connection to be closed", func() bool { return a.OpenConnections() == 0 })
	e.mustRun(nc)
	if r := lastRequest(t, b); !r.HasAuth || r.HasSession {
		t.Errorf("request after the change: %+v", r)
	}
	if ca, cb := a.Counts(), b.Counts(); ca.Total != 1 || cb.Total != 2 || cb.Unauthorized != 0 {
		t.Errorf("counts old %+v new %+v", ca, cb)
	}
}

// TestE20ReloadKeepsTheSession: a reload keeps the session of an unchanged
// node and makes a new connection, under the new TLS settings.
func TestE20ReloadKeepsTheSession(t *testing.T) {
	e := newEnv(t)
	cert, pemBytes, err := fakebroker.SelfSignedCert(e.clock, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	node := fakebroker.New(e.clock, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	l := testkit.Listen(t)
	if err := node.Start(l); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = node.Close() })
	spec := e.specFor("a", "a1", l.Addr().String(), model.SchemeHTTPS)
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	pr := e.probes()
	pr.Semp.Scheme, pr.Semp.TLS.CAFile = model.SchemeHTTPS, ca
	settings := Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr}
	if err := e.p.Start(settings); err != nil {
		t.Fatal(err)
	}
	e.sink.next(t)
	e.okRound()
	reload := func(connections int) {
		t.Helper()
		e.settle(3)
		if err := e.p.Reload(settings); err != nil {
			t.Fatal(err)
		}
		until(t, "the old connection to be closed", func() bool { return node.OpenConnections() == 0 })
		e.okRound()
		if c := node.Counts(); c.Connections != connections || c.Logins != 1 {
			t.Errorf("counts %+v, want %d connections and one login", c, connections)
		}
	}
	reload(2)
	settings.Probes.Semp.TLS = model.TLSSpec{InsecureSkipVerify: true}
	reload(3)
	e.noWarn()
}

// TestE20NothingStaysOpen: a dropped node and Close close the kept
// connections.
func TestE20NothingStaysOpen(t *testing.T) {
	e := newEnv(t)
	n1, s1 := e.startNode("a", "a1")
	n2, s2 := e.startNode("a", "a2")
	e.start(model.ModeHA, nil, s1, s2)
	e.sink.next(t)
	if n1.OpenConnections() != 1 || n2.OpenConnections() != 1 {
		t.Fatalf("open %d and %d, want one each", n1.OpenConnections(), n2.OpenConnections())
	}
	e.settle(3)
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{s1}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	until(t, "the dropped node's connection to be closed", func() bool { return n2.OpenConnections() == 0 })
	e.okRound()
	e.p.Close()
	until(t, "the connections to be closed", func() bool { return n1.OpenConnections() == 0 })
}

// TestE20ReplacedClientClosesAfterItsRequest: a request in flight across a
// reload runs on, and its connection is closed when it ends.
func TestE20ReplacedClientClosesAfterItsRequest(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = time.Second })
	e.start(model.ModeHA, nil, spec)
	// ticker, DNS timer, watchdog, request timer, answer delay, round close
	e.settle(6)
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	e.clock.Advance(time.Second)
	if r := e.sink.next(t); r.Nodes[0].P1.Result != model.ResultOK {
		t.Fatalf("%+v", r.Nodes[0].P1)
	}
	until(t, "the connection to be closed", func() bool { return node.OpenConnections() == 0 })
}

// firstRoundHeld starts a dr prober on one node, the answers of both kinds in
// the first round held back, so that both have logged in with Basic auth before
// either reply sets a cookie. From the second round on f is scripted. It takes
// both rounds: all of the first and P1 of the second have to answer. After it
// the node has two logins and one of the two cookies is the stored one.
func (e *env) firstRoundHeld(node *fakebroker.Node, spec model.NodeSpec, f fakebroker.Failure) {
	e.t.Helper()
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{Delay: 500 * time.Millisecond} })
	e.start(model.ModeDR, []string{"v"}, spec)
	// ticker, DNS timer, watchdog, a request timer and an answer delay per kind, round close
	e.settle(8)
	e.clock.Advance(500 * time.Millisecond)
	if r := e.sink.next(e.t); r.Nodes[0].P1.Result != model.ResultOK || r.Nodes[0].P2a.Result != model.ResultOK {
		e.t.Fatalf("round 1: %+v", r.Nodes[0])
	}
	node.Update(func(s *fakebroker.Script) { s.Failure = f })
	e.settle(3)
	if r := e.tickRound(2500 * time.Millisecond); r.Nodes[0].P1.Result != model.ResultOK {
		e.t.Fatalf("round 2: %+v", r.Nodes[0])
	}
}

// TestE20OneKindFailingFromTheStartDoesNotLogIn: P2a never works with the
// cookie while P1 does; the cookie is kept and only the first round logs in.
func TestE20OneKindFailingFromTheStartDoesNotLogIn(t *testing.T) {
	cases := map[string]fakebroker.Failure{
		"execute":   {Kind: model.ProbeMessageVPN, ExecuteCode: "fail"},
		"http 500":  {Kind: model.ProbeMessageVPN, HTTPStatus: http.StatusInternalServerError},
		"malformed": {Kind: model.ProbeMessageVPN, Malformed: true},
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			e.firstRoundHeld(node, spec, f) // rounds 1 and 2
			for i := 0; i < 9; i++ {
				e.settle(3)
				e.tickRound(3 * time.Second)
			}
			// two logins in round 1; every later request carries the cookie
			if c := node.Counts(); c.Logins != 2 || c.Unauthorized != 0 || c.Redundancy != 11 || c.MessageVPN != 11 {
				t.Errorf("counts %+v", c)
			}
			e.assertNoSecrets()
		})
	}
}

// TestE20LaterPageFailingDoesNotLogIn: a first page that answers does not make
// the cookie one that P2a worked with when a later page fails.
func TestE20LaterPageFailingDoesNotLogIn(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v", model.LocalStatusUp), fakebroker.NewVPN("w", model.LocalStatusUp)}
		s.Paging.PageSize = 1
		s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, FromPage: 1, ExecuteCode: "fail"}
	})
	nc := e.client(spec, "v")
	for i := 0; i < 10; i++ {
		if res := e.run(nc, model.ProbeMessageVPN); res.result != model.ResultExecute {
			t.Fatalf("%v %v", res.result, res.fail)
		}
	}
	if c := node.Counts(); c.Logins != 1 || c.Total != 20 {
		t.Errorf("counts %+v", c)
	}
}

// TestE20KindThatStopsWorkingLogsInOnce: a kind that worked with the cookie
// and then fails for good costs one new login, not one every few polls.
func TestE20KindThatStopsWorkingLogsInOnce(t *testing.T) {
	cases := map[string]struct {
		kinds   []model.ProbeKind // of one poll, in order; the last one fails
		failing fakebroker.Failure
	}{
		"dr, P2a": {
			[]model.ProbeKind{model.ProbeRedundancy, model.ProbeMessageVPN},
			fakebroker.Failure{Kind: model.ProbeMessageVPN, ExecuteCode: "fail"},
		},
		"ha, P1": {[]model.ProbeKind{model.ProbeRedundancy}, fakebroker.Failure{ExecuteCode: "fail"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			nc := e.client(spec, "v")
			poll := func() {
				for _, k := range tc.kinds {
					e.run(nc, k)
				}
			}
			poll()
			poll() // the cookie has worked for every kind
			if c := node.Counts(); c.Logins != 1 {
				t.Fatalf("counts %+v", c)
			}
			node.Update(func(s *fakebroker.Script) { s.Failure = tc.failing })
			poll() // drops the cookie
			poll() // logs in
			if c := node.Counts(); c.Logins != 2 {
				t.Fatalf("after the change: %+v", c)
			}
			for i := 0; i < 10; i++ {
				poll()
			}
			if c := node.Counts(); c.Logins != 2 || c.Total != 14*len(tc.kinds) {
				t.Errorf("counts %+v", c)
			}
		})
	}
}

// TestE20FailureDropsAreBounded: a kind that works and fails in turn drops the
// cookie at most three times in 15 minutes; a drop that the bound withholds is
// said once in 15 minutes; a reload starts both anew; the other kind has a
// bound of its own.
func TestE20FailureDropsAreBounded(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec, "v")
	fail := func(kind model.ProbeKind) {
		t.Helper()
		node.Update(func(s *fakebroker.Script) { s.Failure.ExecuteCode = "fail" })
		if res := e.run(nc, kind); res.result != model.ResultExecute {
			t.Fatalf("%v %v", res.result, res.fail)
		}
		node.Update(func(s *fakebroker.Script) { s.Failure.ExecuteCode = "" })
	}
	// turn is one failing P1 request between good ones; the two good ones log
	// in if the cookie was dropped, and prove the cookie.
	turn := func() {
		t.Helper()
		fail(model.ProbeRedundancy)
		e.mustRun(nc)
		e.mustRun(nc)
	}
	check := func(logins, warns int) {
		t.Helper()
		if c := node.Counts(); c.Logins != logins {
			t.Errorf("%d logins, want %d", c.Logins, logins)
		}
		lines := e.logs.lines("level=WARN", "semp session kept although a reply failed", "node=a1", "probe=redundancy")
		if len(lines) != warns {
			t.Errorf("WARN lines %q, want %d", lines, warns)
		}
	}
	e.mustRun(nc)
	e.mustRun(nc)
	for i := 0; i < 5; i++ {
		turn() // at 0, 1, 2, 3 and 4 minutes
		e.clock.Advance(time.Minute)
	}
	check(4, 1)                                   // warned at 3 minutes
	e.clock.Advance(10*time.Minute - time.Second) // a second short of 15 minutes after the first drop
	turn()
	check(4, 1)
	e.clock.Advance(time.Second)
	turn()
	check(5, 1)
	turn() // the second drop is only 14 minutes old
	check(5, 1)
	e.clock.Advance(3 * time.Minute) // at 18 minutes, 15 after the WARN
	turn()
	turn()
	check(7, 1)
	turn()
	check(7, 2)

	nc.session.enable() // as a reload does
	for i := 0; i < 3; i++ {
		turn()
	}
	check(10, 2)
	turn()
	check(10, 3)

	// P1 has used up its drops; P2a has its own
	if res := e.run(nc, model.ProbeMessageVPN); res.result != model.ResultOK {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	fail(model.ProbeMessageVPN)
	e.mustRun(nc)
	check(11, 3)
}

// TestE20EndedSessionWithAnotherStatus: a broker that has ended the session
// and answers its cookie with a status other than 401 or 403 costs one failed
// request and one login.
func TestE20EndedSessionWithAnotherStatus(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Sessions.RefusalStatus = http.StatusInternalServerError })
	nc := e.client(spec)
	e.mustRun(nc)
	e.mustRun(nc)
	node.EndSessions()
	if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultHTTP {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	e.mustRun(nc)
	e.mustRun(nc)
	if c := node.Counts(); c.Logins != 2 || c.Unauthorized != 1 || c.Total != 5 {
		t.Errorf("counts %+v", c)
	}
}

// TestE20OneKindRefusedKeepsTheCookie: a 403 that the Basic login of the same
// request gets too is not about the cookie: P1 goes on with it, and it counts
// towards no refusal.
func TestE20OneKindRefusedKeepsTheCookie(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	e.firstRoundHeld(node, spec, fakebroker.Failure{Kind: model.ProbeMessageVPN, HTTPStatus: http.StatusForbidden})
	for i := 0; i < 9; i++ {
		e.settle(3)
		e.tickRound(3 * time.Second)
	}
	logins, p1 := 0, 0
	var last fakebroker.Request
	for _, r := range node.Requests() {
		if r.Body != bodyRedundancy {
			continue
		}
		p1, last = p1+1, r
		if r.HasAuth {
			logins++
		}
	}
	if p1 < 2 || logins != 1 || !last.SessionOK {
		t.Errorf("%d P1 requests, %d logins, last %+v", p1, logins, last)
	}
	if lines := e.logs.lines("level=WARN", "semp session cookie refused"); len(lines) != 0 {
		t.Errorf("WARN lines %q", lines)
	}
	e.assertNoSecrets()
}

// TestE20ReloadDropsAFailingSession: a reload drops a cookie whose latest
// request failed, so that the next request logs in.
func TestE20ReloadDropsAFailingSession(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.ExecuteCode = "fail" })
	e.start(model.ModeHA, nil, spec)
	e.sink.next(t)
	e.settle(3)
	e.tickRound(3 * time.Second) // carries the cookie, which is kept
	if c := node.Counts(); c.Logins != 1 || c.Total != 2 {
		t.Fatalf("before the reload: %+v", c)
	}
	e.settle(3)
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	node.Update(func(s *fakebroker.Script) { s.Failure.ExecuteCode = "" })
	e.okRound()
	if r := lastRequest(t, node); !r.HasAuth || r.HasSession {
		t.Errorf("request %+v", r)
	}
	if c := node.Counts(); c.Logins != 2 {
		t.Errorf("counts %+v", c)
	}
}

// TestE20NoFreeSessionKeepsTheCookie: when the Basic login that follows a
// refusal is answered 529, nothing is known of the cookie: P1 goes on with it.
func TestE20NoFreeSessionKeepsTheCookie(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Sessions.Max = 3 })
	e.firstRoundHeld(node, spec, fakebroker.Failure{Kind: model.ProbeMessageVPN, HTTPStatus: http.StatusForbidden})
	for i := 0; i < 8; i++ {
		e.settle(3)
		if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultOK {
			t.Fatalf("round %d: %+v", r.Number, r.Nodes[0].P1)
		}
	}
	// two logins in round 1 and one for P2a in round 2; then no slot is free
	if c := node.Counts(); c.Logins != 3 || c.Redundancy != 10 {
		t.Errorf("counts %+v", c)
	}
	first := true
	for i, r := range node.Requests() {
		if r.Body != bodyRedundancy {
			continue
		}
		if r.HasAuth != first || r.SessionOK == first {
			t.Errorf("request %d: %+v", i, r)
		}
		first = false
	}
	if len(e.failLines("http")) == 0 {
		t.Error("no 529 was met")
	}
}

// TestE20ReplyFoundUnusableAfterDecodingKeepsTheCookie: the broker accepted the
// request, so the cookie works, whatever is found in the decoded reply.
func TestE20ReplyFoundUnusableAfterDecodingKeepsTheCookie(t *testing.T) {
	cases := map[string]struct {
		kind   model.ProbeKind
		script func(*fakebroker.Script)
		worked [2]bool
	}{
		"P1":  {model.ProbeRedundancy, func(s *fakebroker.Script) { s.Redundancy.Omit = true }, [2]bool{true, false}},
		"P2a": {model.ProbeMessageVPN, func(s *fakebroker.Script) { s.OmitVPNElement = true }, [2]bool{false, true}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			node.Update(tc.script)
			nc := e.client(spec, "v")
			for i := 0; i < 5; i++ {
				if res := e.run(nc, tc.kind); res.result != model.ResultParse {
					t.Fatalf("%v %v", res.result, res.fail)
				}
			}
			if c := node.Counts(); c.Logins != 1 || c.Total != 5 {
				t.Errorf("counts %+v", c)
			}
			if nc.session.worked != tc.worked {
				t.Errorf("worked %v, want %v", nc.session.worked, tc.worked)
			}
		})
	}
}

// TestE20CutReplyKeepsTheCookie: a reply body that is cut off is class parse,
// but no statement of the broker: a cookie that had worked is kept.
func TestE20CutReplyKeepsTheCookie(t *testing.T) {
	var cut atomic.Bool
	var logins atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, _, basic := r.BasicAuth(); basic {
			logins.Add(1)
		}
		if cut.Load() { // fewer bytes than announced, so the server closes
			w.Header().Set("Content-Length", "1000")
			_, _ = w.Write([]byte("<rpc-reply>"))
			return
		}
		w.Header().Set("Set-Cookie", "Session=abc; Path=/")
		_, _ = w.Write([]byte(p1Reply))
	}))
	defer srv.Close()
	e := newEnv(t)
	nc := e.client(e.specFor("a", "a1", strings.TrimPrefix(srv.URL, "http://"), model.SchemeHTTP))
	e.mustRun(nc)
	e.mustRun(nc)
	cut.Store(true)
	res := e.run(nc, model.ProbeRedundancy)
	if res.result != model.ResultParse || !res.fail.unread {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	cut.Store(false)
	e.mustRun(nc)
	if n := logins.Load(); n != 1 {
		t.Errorf("%d logins, want 1", n)
	}
}

// TestE20CookieReplacedBetweenPagesProvesNothing: the other kind replaces the
// cookie while P2a is between two pages; P2a ends well and has shown of neither
// cookie that it works.
func TestE20CookieReplacedBetweenPagesProvesNothing(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec, "v")
	e.mustRun(nc) // logs in
	node.Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{
			fakebroker.NewVPN("v", model.LocalStatusUp), fakebroker.NewVPN("w", model.LocalStatusUp),
			fakebroker.NewVPN("x", model.LocalStatusUp),
		}
		s.Paging.PageSize = 1
		s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, FromPage: 1, Delay: time.Second}
	})
	done := make(chan requestResult, 1)
	go func() { done <- e.run(nc, model.ProbeMessageVPN) }()
	until(t, "the second page at the broker", func() bool { return node.Counts().Pages == 1 })
	e.settle(2) // the request timer and the answer delay
	// the second page is accepted already; the third is not held back
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{} })
	node.EndSessions()
	e.mustRun(nc) // refused, logs in and stores a new cookie
	e.clock.Advance(time.Second)
	if res := <-done; res.result != model.ResultOK {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	if r := lastRequest(t, node); !r.SessionOK {
		t.Errorf("the third page: %+v", r)
	}
	if nc.session.worked != [2]bool{} {
		t.Errorf("worked %v", nc.session.worked)
	}
	if c := node.Counts(); c.Logins != 2 || c.Pages != 2 {
		t.Errorf("counts %+v", c)
	}
}

// TestE20KindThatStopsWorkingWhileBothRun: as above through the runner, the two
// kinds in flight together: at most one more login round, then none.
func TestE20KindThatStopsWorkingWhileBothRun(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	e.firstRoundHeld(node, spec, fakebroker.Failure{}) // both work with the cookie
	node.Update(func(s *fakebroker.Script) {
		s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, ExecuteCode: "fail"}
	})
	round := func() {
		t.Helper()
		e.settle(3)
		if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultOK {
			t.Fatalf("round %d: %+v", r.Number, r.Nodes[0].P1)
		}
	}
	round() // drops the cookie
	round()
	// One or two logins, as the order of the two kinds has it: P1 logs in
	// already in the round of the drop when it starts after it, and in the
	// next round the second kind may find the cookie of the first.
	after := node.Counts().Logins
	if after < 3 || after > 4 {
		t.Errorf("%d logins after the change, want 3 or 4", after)
	}
	for i := 0; i < 10; i++ {
		round()
	}
	if c := node.Counts(); c.Logins != after {
		t.Errorf("%d logins, want %d", c.Logins, after)
	}
}

// TestE20EndedSessionFoundByBothKinds: both kinds meet the ended session in one
// round and both heal inside it.
func TestE20EndedSessionFoundByBothKinds(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	e.firstRoundHeld(node, spec, fakebroker.Failure{})
	node.EndSessions()
	e.okRound()
	// one or two logins: the second kind may find the cookie of the first
	after := node.Counts().Logins
	if after < 3 || after > 4 {
		t.Errorf("%d logins, want 3 or 4", after)
	}
	e.okRound()
	if c := node.Counts(); c.Logins != after {
		t.Errorf("%d logins, want %d", c.Logins, after)
	}
	e.noWarn()
	e.assertNoSecrets()
}

// TestSessionBookkeeping: what the requests of the two kinds, which run at the
// same time, may report about a cookie in any order.
func TestSessionBookkeeping(t *testing.T) {
	const p1, p2a = model.ProbeRedundancy, model.ProbeMessageVPN
	var s session
	var hash credHash
	peer := netip.MustParseAddr("192.0.2.1")
	at := []netip.Addr{peer}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store := func(value string) uint64 {
		s.store(value, hash, peer)
		return s.use(hash, at).id
	}
	held := func() uint64 { return s.use(hash, at).id }

	one := store("one")
	if again := store("one"); again != one {
		t.Errorf("the same cookie was stored twice: %d then %d", one, again)
	}
	two := store("two")
	// what is said about a replaced cookie changes nothing
	s.proved(one, p1)
	s.failed(one, p1, now)
	r := s.refused(one)
	if r.unworked || s.settle(r, p1, loginAccepted) || s.settle(r, p1, loginRefused) || held() != two || s.refusals != 0 {
		t.Error("a report on a replaced cookie changed the stored one")
	}
	if s.worked != [2]bool{} || s.bad != [2]bool{} {
		t.Errorf("marks %v %v", s.worked, s.bad)
	}

	// the marks are per kind: only a kind that worked drops the cookie
	s.failed(two, p2a, now)
	s.proved(two, p1)
	s.failed(two, p2a, now)
	if held() != two || s.bad != [2]bool{false, true} || s.worked != [2]bool{true, false} {
		t.Errorf("cookie %d, marks %v %v", held(), s.worked, s.bad)
	}
	// a refusal that the Basic login gets too keeps the cookie
	r = s.refused(two)
	if r.unworked || s.settle(r, p1, loginRefused) || held() != two || s.bad != [2]bool{true, true} {
		t.Errorf("cookie %d, marks %v", held(), s.bad)
	}
	s.proved(two, p1)
	if s.bad != [2]bool{false, true} {
		t.Errorf("marks %v", s.bad)
	}
	// else it is dropped, and one that had worked does not count
	if s.settle(s.refused(two), p2a, loginAccepted) || held() != 0 || s.refusals != 0 {
		t.Errorf("cookie %d, refusals %d", held(), s.refusals)
	}
	if s.worked != [2]bool{} || s.bad != [2]bool{} {
		t.Errorf("marks after a drop: %v %v", s.worked, s.bad)
	}

	// the bound on the drops for failing replies, and what a reload clears
	drop := func(value string, when time.Time) bool {
		id := store(value)
		s.proved(id, p2a)
		s.failed(id, p2a, when)
		return held() == 0
	}
	for i, v := range []string{"f1", "f2", "f3"} {
		if !drop(v, now.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("%s kept", v)
		}
	}
	if drop("f4", now.Add(failureDropWindow-time.Nanosecond)) {
		t.Error("a fourth drop inside the window")
	}
	s.enable() // the cookie has a failing request: dropped
	if held() != 0 {
		t.Error("a reload kept a cookie with a failure")
	}
	if !drop("f5", now.Add(time.Minute)) {
		t.Error("a reload did not clear the drop times")
	}
	kept := store("good")
	s.proved(kept, p1)
	s.enable()
	if held() != kept {
		t.Error("a reload dropped a cookie without a failure")
	}
	s.drop()

	// a use that works resets the count; one cookie counts once
	refuse := func(value string) bool { return s.settle(s.refused(store(value)), p1, loginAccepted) }
	refuse("a")
	id := store("b")
	first, second := s.refused(id), s.refused(id) // both kinds got the refusal
	s.settle(first, p1, loginAccepted)
	s.settle(second, p2a, loginAccepted)
	if s.refusals != 2 {
		t.Errorf("refusals %d, want 2", s.refusals)
	}
	s.proved(store("c"), p1)
	if s.refusals != 0 {
		t.Errorf("refusals %d", s.refusals)
	}
	s.drop()
	for _, v := range []string{"d", "e"} {
		if refuse(v) {
			t.Fatalf("given up at %s", v)
		}
	}
	// the third one gives up, and drops what the Basic login set meanwhile
	third := s.refused(store("f"))
	late := s.refused(store("f2a"))
	store("basic")
	if !s.settle(third, p1, loginAccepted) || held() != 0 {
		t.Error("not given up at the third refusal")
	}
	if s.settle(late, p2a, loginAccepted) {
		t.Error("given up twice")
	}
	if store("g") != 0 {
		t.Error("a cookie is used after giving up")
	}
	s.enable()
	if store("h") == 0 {
		t.Error("no cookie after enable")
	}
	// another address, without any connection that would show the change
	if s.use(hash, []netip.Addr{netip.MustParseAddr("192.0.2.2")}).id != 0 || held() != 0 {
		t.Error("the cookie survived an address change")
	}
}

// TestSessionSettle: only an accepted Basic login says that the refused cookie
// was the cause.
func TestSessionSettle(t *testing.T) {
	cases := map[string]struct {
		login    loginOutcome
		worked   bool
		kept     bool
		refusals int
	}{
		"accepted, unworked": {loginAccepted, false, false, 1},
		"accepted, worked":   {loginAccepted, true, false, 0},
		"refused, unworked":  {loginRefused, false, true, 0},
		"refused, worked":    {loginRefused, true, true, 0},
		"unknown, unworked":  {loginUnknown, false, true, 0},
		"unknown, worked":    {loginUnknown, true, true, 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var s session
			var hash credHash
			peer := netip.MustParseAddr("192.0.2.1")
			s.store("one", hash, peer)
			id := s.use(hash, []netip.Addr{peer}).id
			if tc.worked {
				s.proved(id, model.ProbeRedundancy)
			}
			if s.settle(s.refused(id), model.ProbeMessageVPN, tc.login) {
				t.Error("given up at the first refusal")
			}
			kept := s.use(hash, []netip.Addr{peer}).id == id
			if kept != tc.kept || s.refusals != tc.refusals || s.bad[1] != tc.kept {
				t.Errorf("kept %v, refusals %d, bad %v", kept, s.refusals, s.bad)
			}
		})
	}
}

// TestE20ProofOfARequest: a request whose posts carried two different cookies,
// or one of whose fetches failed, shows of no cookie that it works.
func TestE20ProofOfARequest(t *testing.T) {
	st := newReqState(time.Time{})
	if got := st.proof(); got != 0 {
		t.Errorf("no cookie carried: %d", got)
	}
	st.carry(1)
	st.carry(1)
	if got := st.proof(); got != 1 {
		t.Errorf("one cookie carried: %d", got)
	}
	st.carry(2)
	st.carry(2)
	if got := st.proof(); got != 0 {
		t.Errorf("two cookies carried: %d", got)
	}
	st = newReqState(time.Time{})
	st.carry(1)
	st.spoil()
	if got := st.proof(); got != 0 {
		t.Errorf("a failed fetch: %d", got)
	}
}
