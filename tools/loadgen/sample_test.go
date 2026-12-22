package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hafio/solace-proxy/internal/fakebroker"
)

// admin is a fake admin endpoint. Its counters grow by one per scrape.
func admin(t *testing.T, status int) endpoint {
	t.Helper()
	var scrapes atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/status" {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `{"schema":1,"config_hash":"abc123"}`)
			return
		}
		n := scrapes.Add(1)
		_, _ = fmt.Fprintf(w, `# HELP go_goroutines x
go_goroutines %d
process_open_fds 600
process_start_time_seconds 100
solace_proxy_semp_outage 0
process_resident_memory_bytes 1.5e+06
solace_proxy_connections_open{listener="smf"} 40
solace_proxy_connections_open{listener="smf-tls"} 60
solace_proxy_dial_errors_total{listener="smf",reason="port-exhausted"} %d
solace_proxy_connection_rejects_total{listener="smf",reason="dial-failed"} %d
`, 200+n, n, 2*n)
	}))
	t.Cleanup(s.Close)
	return hostPort(t, strings.TrimPrefix(s.URL, "http://"))
}

func hostPort(t *testing.T, addr string) endpoint {
	t.Helper()
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	return endpoint{host, port}
}

func TestSamplerKeepsFirstPeakLastAndCounterGrowth(t *testing.T) {
	var csv bytes.Buffer
	st := newStats(func(string, int64) {})
	e := defaultEnv(io.Discard, io.Discard)
	s := newSampler(e.clock, e.client, e.scrapeTimeout, &csv, io.Discard, []endpoint{admin(t, http.StatusOK)}, st)
	for range 3 {
		if err := s.sample(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	p := s.proxies[0]
	if p.Samples != 3 || p.Failed != 0 || p.ConfigHash != "abc123" {
		t.Fatalf("%+v", p)
	}
	if p.Goroutines != (gauge{201, 203, 203}) || p.FDs != (gauge{600, 600, 600}) ||
		p.Memory.Peak != 1.5e6 || p.Open.Last != 100 {
		t.Fatalf("%+v", p)
	}
	if p.DialErrors["port-exhausted"] != 2 || p.Rejects["dial-failed"] != 4 {
		t.Fatalf("dial errors %v, rejects %v", p.DialErrors, p.Rejects)
	}
	lines := strings.Split(strings.TrimSpace(csv.String()), "\n")
	if len(lines) != 4 || !strings.HasSuffix(lines[3], ",600,203,1500000,100,3,6,0") {
		t.Fatalf("CSV %q", csv.String())
	}
}

func TestSamplerCountsFailedSamples(t *testing.T) {
	serve := func(h http.HandlerFunc) endpoint {
		s := httptest.NewServer(h)
		t.Cleanup(s.Close)
		return hostPort(t, strings.TrimPrefix(s.URL, "http://"))
	}
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gone := hostPort(t, closed.Addr().String())
	_ = closed.Close()
	for _, tc := range []struct {
		want string
		at   endpoint
	}{
		{"get /metrics from", gone},
		{"status 503", serve(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })},
		{"read /metrics of", serve(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, strings.Repeat("x", 1<<17)) // a line no scanner takes
		})},
	} {
		e := defaultEnv(io.Discard, io.Discard)
		s := newSampler(e.clock, e.client, e.scrapeTimeout, io.Discard, io.Discard, []endpoint{tc.at},
			newStats(func(string, int64) {}))
		if err := s.sample(context.Background()); err == nil {
			t.Errorf("no error, want %q", tc.want)
		}
		p := s.proxies[0]
		if p.Failed != 1 || p.Samples != 0 || !strings.Contains(p.LastError, tc.want) {
			t.Errorf("%+v, want %q", p, tc.want)
		}
	}
}

func TestSamplerWithoutAStatusHasNoHash(t *testing.T) {
	e := defaultEnv(io.Discard, io.Discard)
	s := newSampler(e.clock, e.client, e.scrapeTimeout, io.Discard, io.Discard,
		[]endpoint{admin(t, http.StatusNotFound)}, newStats(func(string, int64) {}))
	if err := s.sample(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p := s.proxies[0]; p.ConfigHash != "" || p.Samples != 1 {
		t.Fatalf("%+v", p)
	}
}

func TestReadingSkipsWhatItDoesNotKnow(t *testing.T) {
	r := reading{dialErrors: map[string]float64{}, rejects: map[string]float64{}}
	for _, line := range []string{
		"# a comment with a number 1", "nospace", "go_goroutines many", "other_total 5",
		`solace_proxy_dial_errors_total{listener="smf"} 1`,
		`solace_proxy_dial_errors_total{reason="Not A Word"} 1`,
	} {
		r.add(line)
	}
	if r.goroutines != 0 || len(r.dialErrors) != 0 {
		t.Fatalf("%+v", r)
	}
	for i := range maxReasons + 5 {
		r.add(fmt.Sprintf(`solace_proxy_connection_rejects_total{reason="r%d"} 1`, i))
	}
	r.add(`solace_proxy_connection_rejects_total{reason="r0"} 1`)
	if len(r.rejects) != maxReasons || r.rejects["r0"] != 2 {
		t.Fatalf("%d reasons, r0 = %v", len(r.rejects), r.rejects["r0"])
	}
}

func TestRunSamplesTheProxies(t *testing.T) {
	addr := backend(t, fakebroker.BackendEcho, "a1")
	one, two := admin(t, http.StatusOK), admin(t, http.StatusOK)
	r := startRun(t, nil, "-target", addr, "-connections", "1", "-metrics", one.String(), "-metrics", two.String(),
		"-sample-interval", "20ms")
	r.ev.wait(t, eventEstablished, 1)
	r.ev.wait(t, eventSample, 3)
	rep := r.stop(t, exitOK)
	if len(rep.Proxies) != 2 || rep.Proxies[0].Samples < 3 || rep.Proxies[1].ConfigHash != "abc123" ||
		rep.Proxies[0].FDs.Peak != 600 {
		t.Fatalf("proxies %+v", rep.Proxies)
	}
}
