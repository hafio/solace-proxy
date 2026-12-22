package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// ownSeries is what a fresh proxy holds of the series the tool asks for: no
// connection yet, so no connections_open and no counter by reason.
const ownSeries = `go_goroutines 10
process_open_fds 100
process_resident_memory_bytes 1000000
solace_proxy_semp_outage 0
`

// scripted is an admin endpoint that answers /metrics with body(n) for the
// n-th scrape, counted from 1, and has no /status.
func scripted(t *testing.T, body func(n int64, w http.ResponseWriter, r *http.Request)) (endpoint, *atomic.Int64) {
	t.Helper()
	var scrapes, statuses atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/status" {
			statuses.Add(1)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body(scrapes.Add(1), w, r)
	}))
	t.Cleanup(s.Close)
	return hostPort(t, strings.TrimPrefix(s.URL, "http://")), &statuses
}

func testSampler(csv, errw io.Writer, timeout time.Duration, at ...endpoint) *sampler {
	e := defaultEnv(io.Discard, io.Discard)
	return newSampler(e.clock, e.client, timeout, csv, errw, at, newStats(func(string, int64) {}))
}

func sampleTimes(t *testing.T, s *sampler, n int) {
	t.Helper()
	for range n {
		if err := s.sample(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSamplerPeakOfFallingFigures(t *testing.T) {
	at, statuses := scripted(t, func(n int64, w http.ResponseWriter, _ *http.Request) {
		i := min(n, 3) - 1
		_, _ = fmt.Fprintf(w, `go_goroutines %d
process_open_fds %d
process_resident_memory_bytes %d
solace_proxy_connections_open{listener="smf"} %d
`, []int{10, 40, 20}[i], []int{100, 600, 50}[i], []int{1000000, 9000000, 2000000}[i], []int{0, 100, 5}[i])
	})
	s := testSampler(io.Discard, io.Discard, time.Minute, at)
	sampleTimes(t, s, 3)
	p := s.proxies[0]
	if p.FDs != (gauge{100, 600, 50}) || p.Goroutines != (gauge{10, 40, 20}) ||
		p.Memory != (gauge{1e6, 9e6, 2e6}) || p.Open != (gauge{0, 100, 5}) {
		t.Fatalf("%+v", p)
	}
	// The hash is asked for a limited number of times.
	sampleTimes(t, s, 3)
	if statuses.Load() != maxHashAsks {
		t.Fatalf("/status asked %d times", statuses.Load())
	}
}

func TestSamplerAddsCountersAcrossARestart(t *testing.T) {
	at, _ := scripted(t, func(n int64, w http.ResponseWriter, _ *http.Request) {
		i := min(n, 4) - 1
		// The second start time differs by what the boot time may move.
		_, _ = fmt.Fprintf(w, "%sprocess_start_time_seconds %d\n", ownSeries, []int{100, 101, 200, 200}[i])
		if v := []string{"0", "5000", "", "20"}[i]; v != "" {
			_, _ = fmt.Fprintf(w, "solace_proxy_dial_errors_total{listener=\"smf\",reason=\"port-exhausted\"} %s\n", v)
		}
	})
	s := testSampler(io.Discard, io.Discard, time.Minute, at)
	sampleTimes(t, s, 4)
	p := s.proxies[0]
	if p.DialErrors["port-exhausted"] != 5020 || p.Restarts != 1 {
		t.Fatalf("dial errors %v, restarts %d", p.DialErrors, p.Restarts)
	}
}

func TestGrowTakesALowerCounterAsStartedAgain(t *testing.T) {
	total := map[string]float64{}
	grow(total, map[string]float64{"a": 10, "b": 1}, map[string]float64{"a": 4, "b": 3})
	if total["a"] != 4 || total["b"] != 2 {
		t.Fatalf("%v", total)
	}
}

func TestReadingLeavesOutWhatIsNotFinite(t *testing.T) {
	r := reading{dialErrors: map[string]float64{}, rejects: map[string]float64{}}
	r.add("process_open_fds NaN")
	r.add("process_open_fds +Inf")
	if r.fds != 0 || r.hasFDs {
		t.Fatalf("%+v", r)
	}
}

func TestSamplerCutsALongError(t *testing.T) {
	addr := serve(t, func(c *net.TCPConn) {
		buf := make([]byte, 4096)
		_, _ = c.Read(buf)
		_, _ = io.WriteString(c, strings.Repeat("<b>", 34000)+"\r\n\r\n")
		_ = c.Close()
	})
	s := testSampler(io.Discard, io.Discard, time.Minute, hostPort(t, addr))
	if err := s.sample(context.Background()); err == nil {
		t.Fatal("no error")
	}
	if got := s.proxies[0].LastError; got == "" || len(got) > model.BrokerTextMax {
		t.Fatalf("%d bytes", len(got))
	}
}

func TestSamplerTakesOnlyAShortHexHash(t *testing.T) {
	for _, tc := range []struct{ sent, want string }{
		{strings.Repeat("0aF9", 16), strings.Repeat("0aF9", 16)},
		{"<b>", ""},
		{strings.Repeat("a", maxHashLen+1), ""},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"config_hash":%q}`, tc.sent)
		}))
		smp := testSampler(io.Discard, io.Discard, time.Minute)
		got := smp.configHash(context.Background(), strings.TrimPrefix(s.URL, "http://"))
		s.Close()
		if got != tc.want {
			t.Errorf("%q: %q", tc.sent, got)
		}
	}
}

// The first endpoint answers only once the second was asked, which a round
// that asks one after the other never gets to.
func TestSamplerAsksAllEndpointsAtOnce(t *testing.T) {
	asked := make(chan struct{})
	release := sync.OnceFunc(func() { close(asked) })
	one, _ := scripted(t, func(_ int64, w http.ResponseWriter, r *http.Request) {
		select {
		case <-asked:
			_, _ = io.WriteString(w, ownSeries)
		case <-r.Context().Done():
		}
	})
	two, _ := scripted(t, func(_ int64, w http.ResponseWriter, _ *http.Request) {
		release()
		_, _ = io.WriteString(w, ownSeries)
	})
	sampleTimes(t, testSampler(io.Discard, io.Discard, stateWait, one, two), 1)
}

// A line carries the time and tool_open of its own scrape. The first endpoint
// answers only after the second was read, which its request of /status shows.
func TestSamplerStampsEachLineWithItsOwnScrape(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	start := clock.Now()
	st := newStats(func(string, int64) {})
	read := make(chan struct{})
	release := sync.OnceFunc(func() { close(read) })
	slow, _ := scripted(t, func(_ int64, w http.ResponseWriter, r *http.Request) {
		select {
		case <-read:
			clock.Advance(3 * time.Second)
			st.open.Store(7)
			_, _ = io.WriteString(w, ownSeries)
		case <-r.Context().Done():
		}
	})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/status" {
			release()
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, ownSeries)
	}))
	t.Cleanup(s.Close)
	fast := hostPort(t, strings.TrimPrefix(s.URL, "http://"))
	var csv bytes.Buffer
	e := defaultEnv(io.Discard, io.Discard)
	sampleTimes(t, newSampler(clock, e.client, stateWait, &csv, io.Discard, []endpoint{slow, fast}, st), 1)
	lines := strings.Split(strings.TrimSpace(csv.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("CSV %q", csv.String())
	}
	for i, want := range []struct {
		at   time.Time
		open string
	}{{start.Add(3 * time.Second), ",7"}, {start, ",0"}} {
		line := lines[i+1]
		if !strings.HasPrefix(line, want.at.UTC().Format(time.RFC3339Nano)+",") || !strings.HasSuffix(line, want.open) {
			t.Errorf("line %q, want time %v and tool_open %s", line, want.at, want.open)
		}
	}
}

func TestRunInterruptedDuringTheBaseline(t *testing.T) {
	arrived := make(chan struct{}, 1)
	silent, _ := scripted(t, func(_ int64, _ http.ResponseWriter, r *http.Request) {
		arrived <- struct{}{}
		<-r.Context().Done()
	})
	r := startRun(t, func(e *env) { e.scrapeTimeout = 2 * stateWait },
		"-target", "192.0.2.10:55555", "-metrics", silent.String(), "-metrics", admin(t, http.StatusOK).String())
	<-arrived
	r.cancel()
	r.exit(t, exitFailed)
	if !strings.Contains(r.stderr.String(), "interrupted before the run started") {
		t.Fatalf("stderr %q", r.stderr)
	}
}

// A run does not start without a good first sample of every endpoint.
func TestRunNeedsAGoodBaseline(t *testing.T) {
	answer := func(body func(n int64, w http.ResponseWriter)) endpoint {
		at, _ := scripted(t, func(n int64, w http.ResponseWriter, _ *http.Request) { body(n, w) })
		return at
	}
	for name, tc := range map[string]struct {
		at   endpoint
		want string
	}{
		"not an admin endpoint": {answer(func(_ int64, w http.ResponseWriter) {
			_, _ = io.WriteString(w, "<html>")
		}), "holds no process_open_fds"},
		"no series of the proxy": {answer(func(_ int64, w http.ResponseWriter) {
			_, _ = io.WriteString(w, "go_goroutines 1\nprocess_open_fds 1\nprocess_resident_memory_bytes 1\n")
		}), "holds no solace_proxy_ series"},
		"redirect": {answer(func(_ int64, w http.ResponseWriter) {
			w.Header().Set("Location", "/elsewhere")
			w.WriteHeader(http.StatusFound)
		}), "status 302"},
		"works from the second time on": {answer(func(n int64, w http.ResponseWriter) {
			if n == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = io.WriteString(w, ownSeries)
		}), "status 503"},
	} {
		r := startRun(t, func(e *env) {
			e.dial = func(context.Context, netip.Addr, string) (tcpConn, error) {
				t.Error("dialled without a baseline")
				return nil, errors.New("not to be called")
			}
		}, "-target", "192.0.2.10:55555", "-metrics", tc.at.String())
		r.exit(t, exitFailed)
		for _, want := range []string{tc.want, tc.at.String()} {
			if !strings.Contains(r.stderr.String(), want) {
				t.Errorf("%s: stderr %q lacks %q", name, r.stderr, want)
			}
		}
	}
}

func TestRunAcceptsAFreshProxy(t *testing.T) {
	at, _ := scripted(t, func(_ int64, w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, ownSeries) })
	r := startRun(t, nil, "-target", backend(t, fakebroker.BackendEcho, "a1"), "-connections", "1",
		"-metrics", at.String())
	r.ev.wait(t, eventEstablished, 1)
	rep := r.stop(t, exitOK)
	if rep.Proxies[0].Failed != 0 || !strings.Contains(r.stdout.String(), "failed samples 0") {
		t.Fatalf("%+v, %q", rep.Proxies[0], r.stdout)
	}
}

func TestRunWritesEachSampleAsItIsTaken(t *testing.T) {
	r := startRun(t, nil, "-target", backend(t, fakebroker.BackendEcho, "a1"), "-connections", "1",
		"-metrics", admin(t, http.StatusOK).String(), "-sample-interval", "20ms")
	r.ev.wait(t, eventSample, 2)
	csv, err := os.ReadFile(r.out + ".csv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(string(csv), "\n")
	if len(lines) < 4 || lines[0] != csvHeader || strings.Count(lines[1], ",") != 8 || strings.Count(lines[2], ",") != 8 {
		t.Fatalf("during the run: %q", csv)
	}
	r.stop(t, exitOK)
}

// brokenFile takes nothing.
type brokenFile struct{}

func (brokenFile) Write([]byte) (int, error) { return 0, errors.New("disk full") }
func (brokenFile) Close() error              { return nil }

func TestRunSaysOnceThatTheSampleFileFails(t *testing.T) {
	r := startRun(t, func(e *env) {
		e.create = func(string) (io.WriteCloser, error) { return brokenFile{}, nil }
	}, "-target", backend(t, fakebroker.BackendEcho, "a1"), "-connections", "1",
		"-metrics", admin(t, http.StatusOK).String(), "-sample-interval", "20ms")
	r.ev.wait(t, eventSample, 3)
	r.cancel()
	r.exit(t, exitFailed)
	if got := strings.Count(r.stderr.String(), "write the sample file"); got != 1 {
		t.Fatalf("said %d times: %q", got, r.stderr)
	}
}

// Two series that add up to infinity cannot be rendered.
func TestRunLeavesNoEmptyJSON(t *testing.T) {
	huge := fmt.Sprintf("%ssolace_proxy_connections_open{listener=\"a\"} %g\n"+
		"solace_proxy_connections_open{listener=\"b\"} %g\n", ownSeries, math.MaxFloat64, math.MaxFloat64)
	at, _ := scripted(t, func(_ int64, w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, huge) })
	r := startRun(t, nil, "-target", backend(t, fakebroker.BackendEcho, "a1"), "-connections", "1",
		"-metrics", at.String())
	r.ev.wait(t, eventEstablished, 1)
	r.cancel()
	r.exit(t, exitFailed)
	if _, err := os.Stat(r.out + ".json"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a JSON file: %v", err)
	}
	if !strings.Contains(r.stderr.String(), "render the JSON report") || strings.Contains(r.stdout.String(), `"attempts"`) {
		t.Fatalf("stderr %q, stdout %q", r.stderr, r.stdout)
	}
}
