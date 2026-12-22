package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

// serveConns accepts on l and calls onConn for each connection; the
// connections are closed when the test ends.
func serveConns(t *testing.T, l *net.TCPListener, onConn func(net.Conn)) {
	t.Helper()
	var mu sync.Mutex
	var held []net.Conn
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		for _, c := range held {
			_ = c.Close()
		}
	})
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			held = append(held, c)
			mu.Unlock()
			onConn(c)
		}
	}()
}

func tcpRecords(t *testing.T, dir, node string) []tcpRecord {
	t.Helper()
	m := files(t, dir, "*_"+node+"_tcp.json")
	if len(m) == 0 {
		t.Fatalf("no tcp file for %s in %s", node, dir)
	}
	var recs []tcpRecord
	readJSON(t, m[0], &recs)
	return recs
}

func TestTCPProbeOutcomes(t *testing.T) {
	h := newHarness(t, 1)
	// The banner and the close must arrive inside this wait; 100 ms is too
	// short for a loaded runner under the race detector.
	h.env.firstByteWait = 2 * time.Second
	silent, banner, closer := testkit.Listen(t), testkit.Listen(t), testkit.Listen(t)
	serveConns(t, silent, func(net.Conn) {})
	serveConns(t, banner, func(c net.Conn) { _, _ = io.WriteString(c, "hello") })
	serveConns(t, closer, func(c net.Conn) { _ = c.Close() })
	gone := testkit.Listen(t)
	goneAddr := gone.Addr().String()
	_ = gone.Close()
	port := func(l interface{ Addr() net.Addr }) int {
		_, p := splitAddr(t, l.Addr().String())
		return p
	}
	_, gonePort := splitAddr(t, goneAddr)
	h.cfg.VPNs = []vpnConf{{Name: "default", Ports: []portConf{
		{Service: "smf", Port: port(silent)},
		{Service: "smf-tls", Port: port(banner)},
		{Service: "web", Port: port(closer)},
		{Service: "mqtt", Port: gonePort},
	}}}
	h.writeConfig()
	if code := h.run("tcp-probe", "-config", h.cfgPath, "-label", "ports", "-out", h.out); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	recs := tcpRecords(t, h.labDir("ports"), "a1")
	want := []struct {
		service, outcome string
		first            bool
	}{{"smf", outcomeAccepted, false}, {"smf-tls", outcomeAccepted, true}, {"web", outcomeClosed, false}, {"mqtt", outcomeRefused, false}}
	if len(recs) != len(want) {
		t.Fatalf("%d records: %+v", len(recs), recs)
	}
	for i, w := range want {
		r := recs[i]
		if r.Service != w.service || r.Outcome != w.outcome || r.PeerSendsFirst != w.first || r.VPN != "default" || r.Node != "a1" || r.Run != 1 {
			t.Errorf("record %d = %+v, want %+v", i, r, w)
		}
	}
	if recs[1].FirstBytes != 5 {
		t.Errorf("first bytes = %d, want 5", recs[1].FirstBytes)
	}
	m := readManifest(t, h.labDir("ports"))
	if m.Mode != "tcp-probe" || len(m.Files) != 1 || m.Files[0].Kind != "tcp" {
		t.Errorf("manifest = %+v", m)
	}
}

type timeoutErr struct{}

func (timeoutErr) Error() string { return "i/o timeout" }

func (timeoutErr) Timeout() bool { return true }

func (timeoutErr) Temporary() bool { return false }

// scriptedConn is a connection whose first read the test scripts.
type scriptedConn struct {
	net.Conn
	read func([]byte) (int, error)
}

func (c scriptedConn) Read(p []byte) (int, error) { return c.read(p) }

func (scriptedConn) SetReadDeadline(time.Time) error { return nil }

func (scriptedConn) Close() error { return nil }

func TestTCPProbeDialAndReadErrors(t *testing.T) {
	tests := []struct {
		name    string
		dial    func(context.Context, string) (net.Conn, error)
		outcome string
		errText string
	}{
		{"timeout", func(context.Context, string) (net.Conn, error) {
			return nil, &net.OpError{Op: "dial", Net: "tcp", Err: timeoutErr{}}
		}, outcomeTimeout, ""},
		{"other dial error", func(context.Context, string) (net.Conn, error) {
			return nil, errors.New("network unreachable for the test")
		}, outcomeError, "network unreachable"},
		{"read error", func(context.Context, string) (net.Conn, error) {
			return scriptedConn{read: func([]byte) (int, error) { return 0, errors.New("read broke for the test") }}, nil
		}, outcomeClosed, "read broke"},
		{"read timeout", func(context.Context, string) (net.Conn, error) {
			return scriptedConn{read: func([]byte) (int, error) { return 0, &net.OpError{Op: "read", Err: timeoutErr{}} }}, nil
		}, outcomeAccepted, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, 1)
			h.cfg.VPNs = []vpnConf{{Name: "default", Ports: []portConf{{Service: "smf", Port: 55555}}}}
			h.writeConfig()
			h.env.dialTCP = tc.dial
			if code := h.run("tcp-probe", "-config", h.cfgPath, "-label", "errs", "-out", h.out); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
			}
			recs := tcpRecords(t, h.labDir("errs"), "a1")
			if len(recs) != 1 || recs[0].Outcome != tc.outcome || !strings.Contains(recs[0].Error, tc.errText) || recs[0].PeerSendsFirst {
				t.Errorf("records = %+v, want outcome %s with %q", recs, tc.outcome, tc.errText)
			}
		})
	}
}

func TestTCPProbeRepeatsAndNeedsPorts(t *testing.T) {
	h := newHarness(t, 2)
	if code := h.run("tcp-probe", "-config", h.cfgPath, "-label", "none", "-out", h.out); code != 1 || !strings.Contains(h.stderr.String(), "no client port is listed") {
		t.Errorf("exit %d, stderr %q", code, h.stderr.String())
	}
	l := testkit.Listen(t)
	serveConns(t, l, func(net.Conn) {})
	_, p := splitAddr(t, l.Addr().String())
	h.cfg.VPNs = []vpnConf{{Name: "default", Ports: []portConf{{Service: "smf", Port: p}}}}
	h.writeConfig()
	h.env.firstByteWait = 2 * time.Millisecond // a run must fit in the 50 ms between ticks
	if code := h.run("tcp-probe", "-config", h.cfgPath, "-label", "again", "-out", h.out, "-every", "50ms", "-for", "500ms"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	// Runs 1 to 11 on each of 2 nodes; a loaded runner may drop runs.
	if got := len(files(t, h.labDir("again"), "*_tcp.json")); got < 4 || got > 22 {
		t.Errorf("%d tcp files, want 2 to 11 runs of 2 nodes", got)
	}
}

func TestTCPProbeSlowNodeDelaysOnlyItself(t *testing.T) {
	h := newHarness(t, 2)
	h.cfg.Nodes[1].Host = "192.0.2.2" // the injected dialer holds the dials to this node
	h.cfg.VPNs = []vpnConf{{Name: "default", Ports: []portConf{{Service: "smf", Port: 55555}}}}
	h.writeConfig()
	h.env.dialTCP = func(ctx context.Context, address string) (net.Conn, error) {
		if strings.HasPrefix(address, "192.0.2.2:") {
			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
			}
			return nil, errors.New("held for the test")
		}
		return nil, errors.New("down for the test")
	}
	start := time.Now()
	if code := h.run("tcp-probe", "-config", h.cfgPath, "-label", "slow", "-out", h.out, "-every", "50ms", "-for", "500ms"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the probe took %v, want about -for plus one dial", took)
	}
	dir := h.labDir("slow")
	if got := len(files(t, dir, "*_a1_tcp.json")); got < 8 {
		t.Errorf("a1 made %d runs, want at least 8 of 11", got)
	}
	if got := len(files(t, dir, "*_a2_tcp.json")); got != 1 {
		t.Errorf("a2 made %d runs, want the one that was held", got)
	}
	m := readManifest(t, dir)
	if got := m.NodeRuns["a2"]; len(got) != 1 || got[0] != 1 {
		t.Errorf("node_runs of a2 = %v, want [1]", got)
	}
	if fast := m.NodeRuns["a1"]; len(fast) < 8 || m.Runs != fast[len(fast)-1] {
		t.Errorf("node_runs of a1 = %v, runs = %d", fast, m.Runs)
	}
}

func restHarness(t *testing.T, plain, secure *httptest.Server) *harness {
	t.Helper()
	h := newHarness(t, 1)
	h.write("rest-user", "client-user-example")
	h.write("rest-pass", "client-secret-example")
	_, pp := splitAddr(t, strings.TrimPrefix(plain.URL, "http://"))
	_, sp := splitAddr(t, strings.TrimPrefix(secure.URL, "https://"))
	h.cfg.Semp.CAFile = h.write("ca.pem", string(pemOf(secure)))
	h.cfg.VPNs = []vpnConf{
		{Name: "default", RestUserFile: filepath.Join(h.dir, "rest-user"), RestPasswordFile: filepath.Join(h.dir, "rest-pass"),
			Ports: []portConf{{Service: "rest", Port: pp}, {Service: "rest-tls", Port: sp}, {Service: "smf", Port: 1}}},
		{Name: "#config-sync", RestUserFile: filepath.Join(h.dir, "rest-user"), RestPasswordFile: filepath.Join(h.dir, "rest-pass"),
			Ports: []portConf{{Service: "rest", Port: pp}}},
	}
	h.writeConfig()
	return h
}

func TestRESTProbe(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	handler := func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.RequestURI()+" "+string(body))
		mu.Unlock()
		if !ok || user != "client-user-example" || pass != "client-secret-example" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		// A broker or proxy echoing the credential back must not reach a file.
		_, _ = io.WriteString(w, "accepted "+pass)
	}
	plain := httptest.NewServer(http.HandlerFunc(handler))
	secure := httptest.NewTLSServer(http.HandlerFunc(handler))
	t.Cleanup(plain.Close)
	t.Cleanup(secure.Close)
	h := restHarness(t, plain, secure)
	if code := h.run("rest-probe", "-config", h.cfgPath, "-label", "login", "-out", h.out); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	var recs []restRecord
	m := files(t, h.labDir("login"), "*_a1_rest.json")
	if len(m) != 1 {
		t.Fatalf("rest files: %v", m)
	}
	readJSON(t, m[0], &recs)
	if len(recs) != 3 {
		t.Fatalf("%d records, want the 3 REST ports of the lab (the SMF port is not probed): %+v", len(recs), recs)
	}
	for _, r := range recs {
		if r.Status != 200 || r.Error != "" || r.RequestLine != "POST /labcapture/probe HTTP/1.1" || !strings.HasPrefix(r.Body, "accepted ") {
			t.Errorf("record = %+v", r)
		}
		if strings.Contains(r.Body, "client-secret-example") {
			t.Errorf("the credential is in the stored body: %+v", r)
		}
	}
	for _, s := range seen {
		if s != "POST /labcapture/probe labcapture probe" {
			t.Errorf("request = %q", s)
		}
	}
	if all := allOutput(t, h.labDir("login")) + h.stdout.String(); strings.Contains(all, "client-secret-example") {
		t.Error("the credential is in the output")
	}
}

func TestRESTProbeRefusedAndUnreachable(t *testing.T) {
	deny := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	t.Cleanup(deny.Close)
	t.Cleanup(secure.Close)
	h := restHarness(t, deny, secure)
	secure.Close() // the TLS port refuses the connection
	if code := h.run("rest-probe", "-config", h.cfgPath, "-label", "down", "-out", h.out, "-every", "50ms", "-for", "500ms"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	runFiles := files(t, h.labDir("down"), "*_a1_rest.json")
	// A loaded runner may drop runs, as a tick that comes late is skipped.
	if len(runFiles) < 2 {
		t.Fatalf("%d files, want the runs to repeat", len(runFiles))
	}
	var recs []restRecord
	readJSON(t, runFiles[0], &recs)
	if recs[0].Status != 401 || recs[0].Error != "" {
		t.Errorf("denied = %+v", recs[0])
	}
	if recs[1].Status != 0 || !strings.Contains(recs[1].Error, "REST publish failed") {
		t.Errorf("unreachable = %+v", recs[1])
	}
}

func TestRESTProbeTruncatedReply(t *testing.T) {
	cut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = io.WriteString(w, "short")
	}))
	secure := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(cut.Close)
	t.Cleanup(secure.Close)
	h := restHarness(t, cut, secure)
	if code := h.run("rest-probe", "-config", h.cfgPath, "-label", "cut", "-out", h.out); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	var recs []restRecord
	readJSON(t, files(t, h.labDir("cut"), "*_a1_rest.json")[0], &recs)
	if !strings.Contains(recs[0].Error, "reading the REST reply failed") {
		t.Errorf("record = %+v", recs[0])
	}
}

func TestRESTProbeStartupFailures(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	secure := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(plain.Close)
	t.Cleanup(secure.Close)
	t.Run("no rest port", func(t *testing.T) {
		h := newHarness(t, 1)
		h.cfg.VPNs = []vpnConf{{Name: "default", Ports: []portConf{{Service: "smf", Port: 55555}}}}
		h.writeConfig()
		if code := h.run("rest-probe", "-config", h.cfgPath, "-label", "x", "-out", h.out); code != 1 || !strings.Contains(h.stderr.String(), "no REST client port") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
	t.Run("missing credential file", func(t *testing.T) {
		h := restHarness(t, plain, secure)
		h.cfg.VPNs[1].RestPasswordFile = filepath.Join(h.dir, "no-such-file")
		h.writeConfig()
		if code := h.run("rest-probe", "-config", h.cfgPath, "-label", "x", "-out", h.out); code != 1 || !strings.Contains(h.stderr.String(), "REST client credentials of VPN \"#config-sync\"") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
	t.Run("bad CA file", func(t *testing.T) {
		h := restHarness(t, plain, secure)
		h.cfg.Semp.CAFile = h.write("junk.pem", "not pem")
		h.writeConfig()
		if code := h.run("rest-probe", "-config", h.cfgPath, "-label", "x", "-out", h.out); code != 1 || !strings.Contains(h.stderr.String(), "no PEM certificate") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
	t.Run("output directory", func(t *testing.T) {
		h := restHarness(t, plain, secure)
		h.out = h.write("a-file", "x")
		if code := h.run("rest-probe", "-config", h.cfgPath, "-label", "x", "-out", h.out); code != 1 {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
	t.Run("tcp output directory", func(t *testing.T) {
		h := newHarness(t, 1)
		h.cfg.VPNs = []vpnConf{{Name: "default", Ports: []portConf{{Service: "smf", Port: 55555}}}}
		h.writeConfig()
		h.out = h.write("a-file", "x")
		if code := h.run("tcp-probe", "-config", h.cfgPath, "-label", "x", "-out", h.out); code != 1 {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
}
