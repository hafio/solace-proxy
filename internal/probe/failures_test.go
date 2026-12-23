package probe

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// assertNoSecrets fails when a log line holds a credential, a reply body or
// an Authorization header.
// assertNoSecrets scans the log, and every value given (a RoundResult, a
// failure and its error string, ...) with all its string fields, for the
// credentials and for anything that looks like a request or a header.
func (e *env) assertNoSecrets(vals ...any) {
	e.t.Helper()
	out := e.logs.String()
	for _, v := range vals {
		out += "\n" + fmt.Sprintf("%+v", v)
		if err, ok := v.(error); ok {
			out += "\n" + err.Error()
		}
	}
	for _, bad := range []string{fakebroker.DefaultPassword, fakebroker.DefaultUsername, "Authorization", "Basic ", "<rpc", "fbsess", "fbproxy"} {
		if strings.Contains(out, bad) {
			e.t.Errorf("the log holds %q:\n%s", bad, out)
		}
	}
}

func (e *env) failLines(class string) []string {
	return e.logs.lines("level=WARN", `msg="semp probe failed"`, "class="+class)
}

// TestR5Timeout: the deadline is on the injected clock; the line names the
// step reached and the time spent.
func TestR5Timeout(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true })
	nc := e.client(spec)
	done := make(chan requestResult, 1)
	go func() { done <- e.run(nc, model.ProbeRedundancy) }()
	// the request timer and the node's hang timer are armed
	e.settle(2)
	e.clock.Advance(3 * time.Second)
	res := <-done
	if res.result != model.ResultTimeout || res.duration() != 3*time.Second {
		t.Fatalf("%v %v duration %v", res.result, res.fail, res.duration())
	}
	if !strings.Contains(res.fail.msg, "step reply") && !strings.Contains(res.fail.msg, "step send") {
		t.Errorf("failure text %q: want the step reached", res.fail.msg)
	}
}

// TestR5ClassesLogged: each class, what it logs, and no credential or body.
func TestR5ClassesLogged(t *testing.T) {
	cases := []struct {
		name   string
		script func(*fakebroker.Script)
		want   model.ProbeResult
		sub    []string
	}{
		{"auth", func(s *fakebroker.Script) { s.Auth.Password = "something-else" }, model.ResultAuth, nil},
		{"http", func(s *fakebroker.Script) { s.Failure.HTTPStatus = 503 }, model.ResultHTTP, []string{"status=503"}},
		{"execute", func(s *fakebroker.Script) { s.Failure.ExecuteCode = "fail"; s.Failure.Reason = "not allowed" }, model.ResultExecute,
			[]string{"code=fail", `reason="not allowed"`}},
		{"parse malformed", func(s *fakebroker.Script) { s.Failure.Malformed = true }, model.ResultParse, []string{"what="}},
		{"parse missing execute-result", func(s *fakebroker.Script) { s.Failure.NoExecuteResult = true }, model.ResultParse, []string{"execute-result"}},
		{"parse no redundancy", func(s *fakebroker.Script) { s.Redundancy.Omit = true }, model.ResultParse, []string{"redundancy is missing"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			node.Update(tc.script)
			res := e.run(e.client(spec), model.ProbeRedundancy)
			if res.result != tc.want {
				t.Fatalf("%v %v", res.result, res.fail)
			}
			e.p.logFailure(spec, model.ProbeRedundancy, res.fail, res.duration())
			lines := e.failLines(string(tc.want))
			if len(lines) != 1 {
				t.Fatalf("log lines %q", lines)
			}
			for _, s := range tc.sub {
				if !strings.Contains(lines[0], s) {
					t.Errorf("line %q lacks %q", lines[0], s)
				}
			}
			e.assertNoSecrets(res.fail, res)
		})
	}
}

// TestR5Connect: a refused connection, and a node whose name never resolved.
func TestR5Connect(t *testing.T) {
	e := newEnv(t)
	l := testkit.Listen(t)
	addr := l.Addr().String()
	_ = l.Close()
	nc := e.client(e.specFor("a", "a1", addr, model.SchemeHTTP))
	res := e.run(nc, model.ProbeRedundancy)
	if res.result != model.ResultConnect || !strings.Contains(res.fail.msg, addr) {
		t.Errorf("refused: %v %v", res.result, res.fail)
	}
	// a name that never resolved: the request resolves it inside its own
	// deadline and fails with connect
	spec := model.NodeSpec{Site: "a", Name: "a2", Host: "broker.example.internal", SempScheme: model.SchemeHTTP, SempPort: 8080}
	res = e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultConnect || !strings.Contains(res.fail.msg, "no address") {
		t.Errorf("never resolved: %v %v", res.result, res.fail)
	}
}

// TestR5ResolveTimeout: name resolution runs inside the one request deadline;
// a resolver that blocks ends the request with timeout at step resolve.
func TestR5ResolveTimeout(t *testing.T) {
	e := newEnv(t)
	e.res.setBlock("slow.example.internal", true)
	spec := model.NodeSpec{Site: "a", Name: "a1", Host: "slow.example.internal", SempScheme: model.SchemeHTTP, SempPort: 8080}
	nc := e.client(spec)
	done := make(chan requestResult, 1)
	go func() { done <- e.run(nc, model.ProbeRedundancy) }()
	e.settle(1)
	// the resolver is blocked inside LookupNetIP once it has been called
	deadline := time.Now().Add(testkit.Wait)
	for e.res.callCount("slow.example.internal") == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the resolver was never called")
		}
		runtime.Gosched()
	}
	e.clock.Advance(3 * time.Second)
	res := <-done
	if res.result != model.ResultTimeout || !strings.Contains(res.fail.msg, "step resolve") {
		t.Errorf("%v %v", res.result, res.fail)
	}
}

// TestR5Redirect: a 3xx is refused, its target receives no request, and the
// Location value is cut to 256 bytes.
func TestR5Redirect(t *testing.T) {
	e := newEnv(t)
	target, tspec := e.startNode("a", "target")
	node, spec := e.startNode("a", "a1")
	loc := "http://" + net.JoinHostPort(tspec.Host, itoa(tspec.SempPort)) + "/SEMP?" + strings.Repeat("l", 300)
	node.Update(func(s *fakebroker.Script) { s.Failure.Location = loc })
	res := e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultRedirect {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	if target.Counts().Total != 0 {
		t.Errorf("the redirect target received %+v", target.Counts())
	}
	e.p.logFailure(spec, model.ProbeRedundancy, res.fail, 0)
	lines := e.failLines("redirect")
	if len(lines) != 1 || strings.Contains(lines[0], strings.Repeat("l", 280)) || !strings.Contains(lines[0], "status=302") {
		t.Errorf("log %q", lines)
	}
}

// TestHTTPClientBounds: no Accept-Encoding is sent and a compressed reply is
// not decompressed (parse); a decoded body over 4 MiB is parse; an over-size
// header is a failure and its body is never read.
func TestHTTPClientBounds(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec)
	node.Update(func(s *fakebroker.Script) { s.Failure.Gzip = true })
	if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultParse {
		t.Errorf("gzip: %v %v", res.result, res.fail)
	}
	if got := node.Requests()[0].Header.Get("Accept-Encoding"); got != "" {
		t.Errorf("Accept-Encoding %q", got)
	}
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{OversizeBytes: 4 << 20} })
	if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultParse || !strings.Contains(res.fail.msg, "4 MiB") {
		t.Errorf("oversize body: %v %v", res.result, res.fail)
	}
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{HeaderBytes: 70 << 10} })
	res := e.run(nc, model.ProbeRedundancy)
	if !res.result.IsFailure() || !strings.Contains(res.fail.msg, "header") {
		t.Errorf("oversize header: %v %v", res.result, res.fail)
	}
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{HeaderBytes: 32 << 10} })
	if res := e.run(nc, model.ProbeRedundancy); res.result != model.ResultOK {
		t.Errorf("a 32 KiB header is within the bound: %v %v", res.result, res.fail)
	}
}

// TestNoEnvironmentProxy: with HTTPS_PROXY and HTTP_PROXY set, the proxy
// receives nothing.
func TestNoEnvironmentProxy(t *testing.T) {
	hits := make(chan struct{}, 8)
	proxy := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits <- struct{}{} }))
	defer proxy.Close()
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("HTTPS_PROXY", proxy.URL)
	t.Setenv("http_proxy", proxy.URL)
	t.Setenv("https_proxy", proxy.URL)
	t.Setenv("NO_PROXY", "")
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	// Go exempts loopback addresses from the environment proxy, so the node
	// is reached by a name that the address cache maps to loopback.
	spec.Host = "broker.example.internal"
	nc := e.client(spec)
	nc.addrs.record(false, []netip.Addr{netip.MustParseAddr("127.0.0.1")}, e.clock.Now())
	res := e.run(nc, model.ProbeRedundancy)
	if res.result != model.ResultOK || node.Counts().Redundancy != 1 {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	select {
	case <-hits:
		t.Error("the environment proxy received a request")
	default:
	}
}

// TestR5TLS: verification failure names the verified name and the CA file;
// the default does not accept a bad certificate and insecure_skip_verify
// does; a CA file makes it good.
func TestR5TLS(t *testing.T) {
	e := newEnv(t)
	cert, pemBytes, err := fakebroker.SelfSignedCert(e.clock, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	n := fakebroker.New(e.clock, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	l := testkit.Listen(t)
	if err := n.Start(l); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	spec := e.specFor("a", "a1", l.Addr().String(), model.SchemeHTTPS)
	otherCA := filepath.Join(t.TempDir(), "other.pem")
	_, otherPEM, err := fakebroker.SelfSignedCert(e.clock, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(otherCA, otherPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	// default: system roots, the certificate is not trusted
	res := e.run(e.clientWith(spec, nil), model.ProbeRedundancy)
	if res.result != model.ResultTLS {
		t.Fatalf("system roots: %v %v", res.result, res.fail)
	}
	// a CA file that does not hold this certificate: the path is named
	res = e.run(e.clientWith(spec, func(p *model.ProbeSpec) { p.Semp.TLS.CAFile = otherCA }), model.ProbeRedundancy)
	if res.result != model.ResultTLS {
		t.Fatalf("wrong CA: %v %v", res.result, res.fail)
	}
	e.p.logFailure(spec, model.ProbeRedundancy, res.fail, 0)
	lines := e.failLines("tls")
	if len(lines) != 1 || !strings.Contains(lines[0], otherCA) || !strings.Contains(lines[0], "server_name=127.0.0.1") {
		t.Errorf("log %q", lines)
	}
	// the right CA file
	good := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(good, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	res = e.run(e.clientWith(spec, func(p *model.ProbeSpec) { p.Semp.TLS.CAFile = good }), model.ProbeRedundancy)
	if res.result != model.ResultOK {
		t.Fatalf("right CA: %v %v", res.result, res.fail)
	}
	// a wrong server name fails, the opt-in accepts anything
	res = e.run(e.clientWith(spec, func(p *model.ProbeSpec) { p.Semp.TLS.CAFile = good; p.Semp.TLS.ServerName = "other.example.internal" }), model.ProbeRedundancy)
	if res.result != model.ResultTLS {
		t.Fatalf("wrong name: %v %v", res.result, res.fail)
	}
	res = e.run(e.clientWith(spec, func(p *model.ProbeSpec) { p.Semp.TLS.InsecureSkipVerify = true }), model.ProbeRedundancy)
	if res.result != model.ResultOK {
		t.Fatalf("insecure_skip_verify: %v %v", res.result, res.fail)
	}
	e.assertNoSecrets()
}

// TestBrokerTextCertificateName: a certificate name of 300 bytes, and one
// with invalid UTF-8, reach the failure cut to 256 bytes and valid UTF-8.
func TestBrokerTextCertificateName(t *testing.T) {
	e := newEnv(t)
	cert, _, err := fakebroker.SelfSignedCert(e.clock, strings.Repeat("c", 300)+".example.internal")
	if err != nil {
		t.Fatal(err)
	}
	n := fakebroker.New(e.clock, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	l := testkit.Listen(t)
	if err := n.Start(l); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	spec := e.specFor("a", "a1", l.Addr().String(), model.SchemeHTTPS)
	res := e.run(e.clientWith(spec, func(p *model.ProbeSpec) { p.Semp.TLS.InsecureSkipVerify = false }), model.ProbeRedundancy)
	if res.result != model.ResultTLS || len(res.fail.msg) > model.BrokerTextMax || !utf8.ValidString(res.fail.msg) {
		t.Fatalf("%v %d %q", res.result, len(res.fail.msg), res.fail.msg)
	}
	f := newFailure(model.ResultTLS, "x509: certificate is valid for bad\xff"+strings.Repeat("n", 300))
	if len(f.msg) > model.BrokerTextMax || !utf8.ValidString(f.msg) {
		t.Errorf("invalid UTF-8 name: %d %q", len(f.msg), f.msg)
	}
}

func TestCAFileErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := loadCAPool(filepath.Join(dir, "missing.pem")); err == nil {
		t.Error("a missing CA file was accepted")
	}
	empty := filepath.Join(dir, "empty.pem")
	if err := os.WriteFile(empty, []byte("not a certificate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCAPool(empty); err == nil || !strings.Contains(err.Error(), "no PEM certificate") {
		t.Errorf("error %v", err)
	}
	big := filepath.Join(dir, "big.pem")
	if err := os.WriteFile(big, make([]byte, maxCAFileBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCAPool(big); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Errorf("error %v", err)
	}
}
