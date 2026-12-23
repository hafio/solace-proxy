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

// TestE20FailureOnASession: a status or execute-result failure that the broker
// answered to a proven cookie drops it, so that the next request logs in; a
// reply that could not be read keeps it.
func TestE20FailureOnASession(t *testing.T) {
	cases := map[string]struct {
		failure fakebroker.Failure
		want    model.ProbeResult
		login   bool
	}{
		"execute":   {fakebroker.Failure{ExecuteCode: "fail"}, model.ResultExecute, true},
		"http 500":  {fakebroker.Failure{HTTPStatus: http.StatusInternalServerError}, model.ResultHTTP, true},
		"redirect":  {fakebroker.Failure{Location: "https://elsewhere.example.internal/"}, model.ResultRedirect, true},
		"malformed": {fakebroker.Failure{Malformed: true}, model.ResultParse, false},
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

// TestSessionBookkeeping: what the requests of the two kinds, which run at the
// same time, may report about a cookie in any order.
func TestSessionBookkeeping(t *testing.T) {
	var s session
	var hash credHash
	peer := netip.MustParseAddr("192.0.2.1")
	at := []netip.Addr{peer}
	store := func(value string) sessionRef {
		s.store(value, hash, peer)
		return s.use(hash, at)
	}
	one := store("one")
	if again := store("one"); again.id != one.id {
		t.Errorf("the same cookie was stored twice: %d then %d", one.id, again.id)
	}
	two := store("two")
	// what is said about a replaced cookie changes nothing
	s.proved(one.id)
	s.failed(one.id)
	if s.refused(one.id) || s.use(hash, at).id != two.id {
		t.Error("a report on a replaced cookie changed the stored one")
	}
	s.failed(two.id) // unproven: kept
	s.proved(two.id)
	if s.refused(two.id) || s.refusals != 0 {
		t.Error("a proven cookie that is refused counts")
	}
	if s.use(hash, at).id != 0 || s.refused(two.id) {
		t.Error("a dropped cookie is still there")
	}
	// a use that works resets the count
	s.refused(store("a").id)
	s.refused(store("b").id)
	s.proved(store("c").id)
	if s.refusals != 0 {
		t.Errorf("refusals %d", s.refusals)
	}
	s.drop()
	for _, v := range []string{"d", "e"} {
		if s.refused(store(v).id) {
			t.Fatalf("given up at %s", v)
		}
	}
	if !s.refused(store("f").id) {
		t.Error("not given up at the third refusal")
	}
	if store("g").id != 0 {
		t.Error("a cookie is used after giving up")
	}
	s.enable()
	if store("h").id == 0 {
		t.Error("no cookie after enable")
	}
	// another address, without any connection that would show the change
	if s.use(hash, []netip.Addr{netip.MustParseAddr("192.0.2.2")}).id != 0 || s.use(hash, at).id != 0 {
		t.Error("the cookie survived an address change")
	}
}
