package admin

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

const (
	secretValue = "s3cr3t-PASSWORD-value"
	secretPath  = "/run/secrets/semp_password"
)

func TestNewRejectsMissingDependencies(t *testing.T) {
	good := newRig(t).deps
	if _, err := New(good); err != nil {
		t.Fatalf("a complete Deps was refused: %v", err)
	}
	cases := map[string]func(*Deps){
		"Snapshots":  func(d *Deps) { d.Snapshots = nil },
		"Status":     func(d *Deps) { d.Status = nil },
		"Listeners":  func(d *Deps) { d.Listeners = nil },
		"Heartbeats": func(d *Deps) { d.Heartbeats = nil },
		"Readiness":  func(d *Deps) { d.Readiness = nil },
		"Metrics":    func(d *Deps) { d.Metrics = nil },
		"Clock":      func(d *Deps) { d.Clock = nil },
		"Interval":   func(d *Deps) { d.Interval = nil },
		"Logger":     func(d *Deps) { d.Logger = nil },
	}
	for name, mod := range cases {
		t.Run(name, func(t *testing.T) {
			d := good
			mod(&d)
			if _, err := New(d); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("New without %s = %v, want an error that names it", name, err)
			}
		})
	}
	if _, err := New(Deps{}); err == nil || !strings.Contains(err.Error(), "Snapshots") || !strings.Contains(err.Error(), "Logger") {
		t.Errorf("New with nothing set = %v, want every missing field named", err)
	}
}

func TestServerTimeoutsAndLimitsAreSet(t *testing.T) {
	r := newRig(t)
	s := r.srv.srv
	if s.ReadHeaderTimeout <= 0 || s.ReadTimeout <= 0 || s.WriteTimeout <= 0 || s.IdleTimeout <= 0 || s.MaxHeaderBytes <= 0 {
		t.Errorf("timeouts or header limit unset: %v %v %v %v %d", s.ReadHeaderTimeout, s.ReadTimeout, s.WriteTimeout, s.IdleTimeout, s.MaxHeaderBytes)
	}
	if s.ReadHeaderTimeout > s.ReadTimeout {
		t.Errorf("ReadHeaderTimeout %v is longer than ReadTimeout %v", s.ReadHeaderTimeout, s.ReadTimeout)
	}
	if s.ErrorLog == nil {
		t.Error("the server would write its errors to the default logger")
	}
}

func TestMethodsOtherThanGetAndHeadAreRefused(t *testing.T) {
	r := newRig(t)
	for _, path := range []string{"/healthz", "/readyz", "/status", "/metrics", "/nope", "/debug/pprof/"} {
		for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions} {
			w := r.do(m, path)
			if w.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s = %d, want 405", m, path, w.Code)
			}
			if got := w.Header().Get("Allow"); got != "GET, HEAD" {
				t.Errorf("%s %s Allow = %q, want \"GET, HEAD\"", m, path, got)
			}
		}
	}
	w := r.do(http.MethodPost, "/status")
	expect(t, decode(t, w.Body.String()), [][2]string{{"error", "method-not-allowed"}, {"allowed", "GET, HEAD"}})
}

func TestHeadAnswersLikeGetWithoutBody(t *testing.T) {
	r := newRig(t)
	for _, path := range []string{"/healthz", "/readyz", "/status", "/metrics"} {
		g, h := r.get(path), r.do(http.MethodHead, path)
		if h.Code != g.Code {
			t.Errorf("HEAD %s = %d, GET = %d", path, h.Code, g.Code)
		}
		if h.Header().Get("Content-Type") != g.Header().Get("Content-Type") {
			t.Errorf("HEAD %s content type differs from GET", path)
		}
	}
}

// httptest.ResponseRecorder keeps the body of a HEAD answer; only the real
// server drops it, so this goes through a listener.
func TestHeadOverTheWireHasNoBody(t *testing.T) {
	r := newRig(t)
	addr, _, _ := startServing(t, r)
	client := &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{}}
	defer client.CloseIdleConnections()
	for _, p := range []string{"/status", "/healthz", "/metrics"} {
		get, err := client.Get("http://" + addr + p)
		if err != nil {
			t.Fatal(err)
		}
		gb, _ := io.ReadAll(get.Body)
		_ = get.Body.Close()
		head, err := client.Head("http://" + addr + p)
		if err != nil {
			t.Fatal(err)
		}
		hb, _ := io.ReadAll(head.Body)
		_ = head.Body.Close()
		if len(gb) == 0 || len(hb) != 0 || head.StatusCode != get.StatusCode {
			t.Errorf("%s: GET gave %d bytes (%d), HEAD gave %d bytes (%d)", p, len(gb), get.StatusCode, len(hb), head.StatusCode)
		}
	}
}

// net/http answers "OPTIONS *" itself unless told not to; the endpoint must
// answer it 405 like every other method.
func TestOptionsStarIsRefused(t *testing.T) {
	r := newRig(t)
	addr, _, _ := startServing(t, r)
	c := testkit.Dial(t, addr, testkit.Wait)
	if err := c.SetDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte("OPTIONS * HTTP/1.1\r\nHost: x\r\nConnection: close\r\n\r\n")); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "GET, HEAD" {
		t.Errorf("OPTIONS * = %d, Allow %q; want 405 with Allow: GET, HEAD", resp.StatusCode, resp.Header.Get("Allow"))
	}
}

func TestSecurityHeadersAndFixedErrors(t *testing.T) {
	r := newRig(t)
	w := r.get("/nope?token=" + secretValue)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unknown path = %d, want 404", w.Code)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	expect(t, decode(t, w.Body.String()), [][2]string{{"error", "not-found"}})
	// Near misses are 404 too, never a redirect that could echo the path.
	for _, p := range []string{"/status/", "//status", "/Status", "/healthz/", "/debug/pprof", "/debug/pprof/"} {
		if w := r.get(p); w.Code != http.StatusNotFound || w.Header().Get("Location") != "" {
			t.Errorf("GET %s = %d with Location %q, want a plain 404", p, w.Code, w.Header().Get("Location"))
		}
	}
}

func TestMetricsIsMounted(t *testing.T) {
	r := newRig(t)
	w := r.get("/metrics")
	if w.Code != http.StatusOK || w.Body.String() != fakeMetricsBody {
		t.Errorf("GET /metrics = %d %q", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("the guard headers are missing on /metrics")
	}
}

func TestPprofOnlyWhenEnabled(t *testing.T) {
	off := newRig(t)
	for _, p := range []string{"/debug/pprof/", "/debug/pprof/cmdline", "/debug/pprof/heap", "/debug/pprof/profile"} {
		if w := off.get(p); w.Code != http.StatusNotFound {
			t.Errorf("pprof disabled: GET %s = %d, want 404", p, w.Code)
		}
	}
	on := newRig(t, func(d *Deps) { d.Pprof = true })
	if w := on.get("/debug/pprof/"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "goroutine") {
		t.Errorf("pprof enabled: index = %d", w.Code)
	}
	if w := on.get("/debug/pprof/cmdline"); w.Code != http.StatusOK {
		t.Errorf("pprof enabled: cmdline = %d", w.Code)
	}
	if w := on.get("/debug/pprof/heap?debug=1"); w.Code != http.StatusOK {
		t.Errorf("pprof enabled: heap = %d", w.Code)
	}
	if w := on.do(http.MethodPost, "/debug/pprof/"); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("pprof enabled: POST = %d, want 405", w.Code)
	}
	// Only a clean path reaches the pprof ServeMux, which would redirect any
	// other and repeat the path and the query in Location.
	for _, p := range []string{"/debug/pprof//cmdline?x=1", "/debug/pprof/x/../heap", "/debug/pprof/./heap"} {
		if w := on.get(p); w.Code != http.StatusNotFound || w.Header().Get("Location") != "" {
			t.Errorf("pprof enabled: GET %s = %d with Location %q, want a plain 404", p, w.Code, w.Header().Get("Location"))
		}
	}
	if w := on.get("/debug/pprof"); w.Code != http.StatusNotFound {
		t.Errorf("pprof enabled: /debug/pprof without a slash = %d, want 404", w.Code)
	}
}

func TestHealthzFromHeartbeats(t *testing.T) {
	r := newRig(t)
	// No heartbeat to watch: nothing is stale.
	if w := r.get("/healthz"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("no heartbeats: %d %s", w.Code, w.Body.String())
	}
	rounds := model.NewHeartbeat("rounds", r.clock)
	listener := model.NewHeartbeat("listener-main", r.clock)
	r.hbs.hbs = []model.Heartbeat{rounds, listener}
	limit := 10 * r.interval

	r.clock.Advance(limit) // exactly 10 * interval: still fresh
	if w := r.get("/healthz"); w.Code != http.StatusOK {
		t.Errorf("at exactly 10 * interval = %d, want 200", w.Code)
	}
	rounds.Beat()
	r.clock.Advance(time.Nanosecond) // the listener is now stale beyond the limit
	w := r.get("/healthz")
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("stale listener beat = %d, want 503", w.Code)
	}
	expect(t, decode(t, w.Body.String()), [][2]string{{"status", "stale"}, {"stale.0", "listener-main"}, {"stale.1", "<nil>"}})
	if strings.Count(w.Body.String(), "\n") != 1 {
		t.Errorf("body is not one line: %q", w.Body.String())
	}
	listener.Beat()
	if w := r.get("/healthz"); w.Code != http.StatusOK {
		t.Errorf("after the beat = %d, want 200", w.Code)
	}
	// The interval is read at each request: a reload that raises it saves a
	// heartbeat that would be stale under the old one.
	r.clock.Advance(limit)
	r.clock.Advance(time.Second)
	if w := r.get("/healthz"); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("both stale = %d, want 503", w.Code)
	}
	expect(t, decode(t, r.get("/healthz").Body.String()), [][2]string{{"stale.0", "rounds"}, {"stale.1", "listener-main"}})
	r.interval = 3 * time.Second
	if w := r.get("/healthz"); w.Code != http.StatusOK {
		t.Errorf("after the interval was raised = %d, want 200", w.Code)
	}
}

func TestHealthzDoesNotDependOnBrokers(t *testing.T) {
	r := newRig(t)
	r.snaps.Set(model.NewSnapshot(model.SnapshotData{SempOutage: model.SempOutage{InForce: true}}))
	if w := r.get("/healthz"); w.Code != http.StatusOK {
		t.Errorf("/healthz during a SEMP outage = %d, want 200", w.Code)
	}
}

func TestReadyz(t *testing.T) {
	cases := []struct {
		name    string
		ready   model.Readiness
		warming bool
		code    int
		reasons []string
	}{
		{"ready", model.Readiness{ListenersBound: true}, false, 200, nil},
		{"not bound", model.Readiness{}, false, 503, []string{"listeners-not-bound"}},
		{"warming up (from the snapshot)", model.Readiness{ListenersBound: true}, true, 503, []string{"warming-up"}},
		{"warming flag of app is overridden", model.Readiness{ListenersBound: true, WarmingUp: true}, false, 200, nil},
		{"draining", model.Readiness{ListenersBound: true, Draining: true}, false, 503, []string{"draining"}},
		{"everything", model.Readiness{Draining: true}, true, 503, []string{"listeners-not-bound", "warming-up", "draining"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t)
			r.ready.r = c.ready
			r.snaps.Set(model.NewSnapshot(model.SnapshotData{WarmingUp: c.warming}))
			w := r.get("/readyz")
			if w.Code != c.code {
				t.Fatalf("code = %d, want %d: %s", w.Code, c.code, w.Body.String())
			}
			doc := decode(t, w.Body.String())
			if c.code == 200 {
				expect(t, doc, [][2]string{{"status", "ready"}, {"reasons", "<nil>"}})
				return
			}
			expect(t, doc, [][2]string{{"status", "not-ready"}})
			for i, want := range c.reasons {
				expect(t, doc, [][2]string{{"reasons." + string(rune('0'+i)), want}})
			}
			if got := at(doc, "reasons.3"); got != nil {
				t.Errorf("more reasons than expected: %v", got)
			}
		})
	}
}

func TestReadyzIgnoresRoutes(t *testing.T) {
	r := newRig(t)
	r.snaps.Set(model.NewSnapshot(model.SnapshotData{Routes: []model.RouteView{{ID: routeID("main", "default"), Outcome: model.RefuseOutcome(model.ReasonNoneActive)}}}))
	if w := r.get("/readyz"); w.Code != http.StatusOK {
		t.Errorf("/readyz with every route refused = %d, want 200 (design 8)", w.Code)
	}
}

// TestNoSecretIsEchoed catches one thing only: an endpoint that echoes the
// request (path, query, headers) into a body, a header or a log line. It
// cannot catch a secret that arrives from data: no fake here holds one, and no
// model type behind /status has a field for one. The end-to-end property (a
// real config with credential files, run through app, whose responses and log
// lines hold neither the value nor, outside the ERROR lines design 9 names, the
// path) belongs to an integration test over internal/app (WO-15).
func TestNoSecretIsEchoed(t *testing.T) {
	r := newRig(t, func(d *Deps) { d.Pprof = true })
	r.snaps.Set(fullSnapshot(r.clock.Now()))
	r.ls.ls = fullListeners(r.clock.Now())
	r.hbs.hbs = []model.Heartbeat{model.NewHeartbeat("rounds", r.clock)}
	paths := []string{"/healthz", "/readyz", "/status", "/metrics", "/nope", "/debug/pprof/cmdline", "/debug/pprof//cmdline"}
	for _, p := range paths {
		for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodPost} {
			req := p + "?password=" + secretValue + "&file=" + secretPath
			w := r.do(m, req)
			whole := w.Body.String()
			for k, v := range w.Header() {
				whole += k + ": " + strings.Join(v, ",") + "\n"
			}
			if strings.Contains(whole, secretValue) || strings.Contains(whole, secretPath) {
				t.Errorf("%s %s echoed the request: %s", m, p, whole)
			}
		}
	}
	if logs := r.logs.String(); strings.Contains(logs, secretValue) || strings.Contains(logs, secretPath) {
		t.Errorf("a log line echoed the request: %s", logs)
	}
}

// listenerThatFails fails the first Accept with a plain error, which
// http.Server.Serve does not retry.
type listenerThatFails struct{}

func (listenerThatFails) Accept() (net.Conn, error) {
	return nil, errors.New("boom")
}

func (listenerThatFails) Close() error {
	return nil
}

func (listenerThatFails) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1}
}

func TestServeReturnsAListenerFailure(t *testing.T) {
	r := newRig(t)
	err := r.srv.Serve(context.Background(), listenerThatFails{})
	if err == nil || !strings.Contains(err.Error(), "boom") || !strings.Contains(err.Error(), "admin:") {
		t.Errorf("Serve = %v, want an admin error that wraps the cause", err)
	}
}

func startServing(t *testing.T, r *rig) (addr string, cancel context.CancelFunc, done <-chan error) {
	t.Helper()
	ln := testkit.Listen(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	errc := make(chan error, 1)
	go func() { errc <- r.srv.Serve(ctx, ln) }()
	return testkit.Addr(ln), cancel, errc
}

func TestServeAnswersAndStopsWhenTheContextEnds(t *testing.T) {
	r := newRig(t)
	addr, cancel, done := startServing(t, r)
	client := &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{}}
	// /healthz, because a fresh rig is still warming up and /readyz says 503.
	resp, err := client.Get("http://" + addr + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /healthz = %d", resp.StatusCode)
	}
	// The connection stays open (keep-alive); cancelling must still end Serve.
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve after cancel = %v, want nil", err)
		}
	case <-time.After(testkit.Wait):
		t.Fatal("Serve did not return after the context was cancelled")
	}
	client.CloseIdleConnections()
	if c, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
		_ = c.Close()
		t.Error("the listener still accepts after Serve returned")
	}
	logs := r.logs.String()
	if !strings.Contains(logs, "admin endpoint serving") || !strings.Contains(logs, "admin endpoint stopped") || !strings.Contains(logs, "component=admin") {
		t.Errorf("lifecycle lines missing:\n%s", logs)
	}
}

func TestServeWithACancelledContextReturnsAtOnce(t *testing.T) {
	r := newRig(t)
	ln := testkit.Listen(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	errc := make(chan error, 1)
	go func() { errc <- r.srv.Serve(ctx, ln) }()
	select {
	case err := <-errc:
		if err != nil {
			t.Errorf("Serve = %v, want nil", err)
		}
	case <-time.After(testkit.Wait):
		t.Fatal("Serve did not return")
	}
}

func TestSlowHeaderClientIsCut(t *testing.T) {
	r := newRig(t)
	r.srv.srv.ReadHeaderTimeout = 100 * time.Millisecond
	addr, _, _ := startServing(t, r)
	c := testkit.Dial(t, addr, testkit.Wait)
	if _, err := c.Write([]byte("GET /status HTTP/1.1\r\nHost: x\r\n")); err != nil { // no blank line
		t.Fatal(err)
	}
	start := time.Now()
	_ = testkit.ExpectClosed(t, c, testkit.Wait)
	if time.Since(start) > 3*time.Second {
		t.Errorf("the slow client was cut after %v, want about the header timeout", time.Since(start))
	}
}
