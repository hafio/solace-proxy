package proxy

import (
	"bytes"
	"errors"
	"log/slog"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// logBuffer is the buffer behind the slog handler of a test; the accept path
// logs from several goroutines.
type logBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// lines returns the log lines written so far.
func (l *logBuffer) lines() []string {
	s := strings.TrimRight(l.String(), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// newTestLog returns a text logger at level over a buffer.
func newTestLog(level slog.Level) (*slog.Logger, *logBuffer) {
	buf := &logBuffer{}
	return slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: level})), buf
}

// newTestRejecter returns a rejecter on a recording recorder, a logger at
// level and a limiter that allows one line per key and minute of the clock.
func newTestRejecter(level slog.Level, clock model.Clock) (*rejecter, *testkit.Recorder, *logBuffer) {
	rec := testkit.NewRecorder()
	log, buf := newTestLog(level)
	return &rejecter{rec: rec, log: log, limiter: model.NewLogLimiter(clock, time.Minute)}, rec, buf
}

func TestRejectResetsCountsAndLogs(t *testing.T) {
	r, rec, buf := newTestRejecter(slog.LevelDebug, testkit.NewFakeClock(time.Time{}))
	c, pc := testkit.Pair(t)
	r.reject(tcp(t, pc), rejection{
		listener: "smf",
		reason:   model.RejectCapGlobal,
		client:   netip.MustParseAddrPort("192.0.2.10:5000"),
	})
	if err := testkit.ExpectClosed(t, c, testkit.Wait); !IsReset(err) {
		t.Fatalf("client saw %v, want a reset", err)
	}
	if got := rec.Counter(model.CounterConnectionRejects, "smf", "cap-global"); got != 1 {
		t.Fatalf("connection_rejects_total{cap-global} = %v, want 1", got)
	}
	if got := rec.Counter(model.CounterConnections, "smf", "rejected"); got != 1 {
		t.Fatalf("connections_total{rejected} = %v, want 1", got)
	}
	noViolations(t, rec)
	lines := buf.lines()
	if len(lines) != 1 {
		t.Fatalf("log lines = %q, want one", lines)
	}
	for _, want := range []string{"level=WARN", `msg="connection rejected"`, "listener=smf",
		"reason=cap-global", "client=192.0.2.10:5000"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("log line %q lacks %q", lines[0], want)
		}
	}
}

func TestRejectSourceCheckCountsOnlyRejects(t *testing.T) {
	r, rec, _ := newTestRejecter(slog.LevelDebug, testkit.NewFakeClock(time.Time{}))
	r.account(rejection{listener: "smf", reason: model.RejectSourceDenied, sourceCheck: true})
	if got := rec.Counter(model.CounterConnectionRejects, "smf", "source-denied"); got != 1 {
		t.Fatalf("connection_rejects_total{source-denied} = %v, want 1", got)
	}
	for _, result := range model.AllConnectionResults() {
		if got := rec.Counter(model.CounterConnections, "smf", result.String()); got != 0 {
			t.Fatalf("connections_total{%s} = %v, want 0", result, got)
		}
	}
	noViolations(t, rec)
}

func TestRejectLogIsRateLimitedPerListenerAndReason(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	r, rec, buf := newTestRejecter(slog.LevelDebug, clock)
	x := rejection{listener: "smf", reason: model.RejectNotTLS}
	r.account(x)
	r.account(x)
	r.account(x)
	if got := len(buf.lines()); got != 1 {
		t.Fatalf("%d lines for three rejects of one reason, want 1", got)
	}
	if got := rec.Counter(model.CounterConnectionRejects, "smf", "not-tls"); got != 3 {
		t.Fatalf("connection_rejects_total{not-tls} = %v, want 3: the counter carries the total", got)
	}
	r.account(rejection{listener: "smf", reason: model.RejectNoSNI})
	r.account(rejection{listener: "web", reason: model.RejectNotTLS})
	if got := len(buf.lines()); got != 3 {
		t.Fatalf("%d lines, want 3: another reason and another listener have their own key", got)
	}
	clock.Advance(time.Minute)
	r.account(x)
	if got := len(buf.lines()); got != 4 {
		t.Fatalf("%d lines, want 4: the key is allowed again after the interval", got)
	}
}

func TestRejectLevel(t *testing.T) {
	caps := map[model.RejectReason]bool{
		model.RejectCapGlobal: true, model.RejectCapListener: true, model.RejectCapSource: true,
		model.RejectPeekSlots: true, model.RejectDialSlots: true,
	}
	for _, reason := range model.AllRejectReasons() {
		for _, policy := range model.AllLogConnections() {
			want := slog.LevelDebug
			switch {
			case caps[reason]:
				want = slog.LevelWarn
			case policy != model.LogConnectionsOff:
				want = slog.LevelInfo
			}
			if got := rejectLevel(reason, policy); got != want {
				t.Errorf("rejectLevel(%s, %s) = %v, want %v", reason, policy, got, want)
			}
		}
	}
}

func TestRejectBelowTheLogLevelKeepsTheLimiter(t *testing.T) {
	r, _, buf := newTestRejecter(slog.LevelInfo, testkit.NewFakeClock(time.Time{}))
	x := rejection{listener: "smf", reason: model.RejectNotTLS, policy: model.LogConnectionsOff}
	r.account(x)
	if got := buf.lines(); len(got) != 0 {
		t.Fatalf("a DEBUG line was written at level INFO: %q", got)
	}
	// The line that was not written did not use up the key.
	x.policy = model.LogConnectionsErrors
	r.account(x)
	lines := buf.lines()
	if len(lines) != 1 || !strings.Contains(lines[0], "level=INFO") {
		t.Fatalf("log lines = %q, want one INFO line", lines)
	}
}

func TestRejectLogAttributes(t *testing.T) {
	r, rec, buf := newTestRejecter(slog.LevelDebug, testkit.NewFakeClock(time.Time{}))
	evil := "evil\nlevel=ERROR msg=\"forged\" " + strings.Repeat("x", 400)
	r.account(rejection{
		listener: "smf",
		reason:   model.RejectDialFailed,
		client:   netip.MustParseAddrPort("[2001:db8::10]:5000"),
		route:    model.RouteID{Listener: "smf", Route: "orders"},
		hasRoute: true,
		sni:      evil,
		hasSNI:   true,
		node:     model.NodeID{Site: "dc1", Name: "primary"},
		hasNode:  true,
		cause:    errors.New("dial 192.0.2.1:55555: connection refused"),
		policy:   model.LogConnectionsAll,
	})
	lines := buf.lines()
	if len(lines) != 1 {
		t.Fatalf("log lines = %q, want exactly one: the server name must not break the line", lines)
	}
	for _, want := range []string{"level=INFO", "route=orders", "node=dc1/primary", "sni=",
		"client=[2001:db8::10]:5000", "connection refused"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("log line %q lacks %q", lines[0], want)
		}
	}
	if strings.Contains(lines[0], strings.Repeat("x", 300)) {
		t.Errorf("the server name was not cut to %d bytes: %q", model.SNITextMax, lines[0])
	}
	// The server name is client input: it never reaches a metric label.
	for _, call := range rec.Calls() {
		for _, l := range call.Labels {
			if strings.Contains(l, "evil") {
				t.Fatalf("the server name reached a metric label: %+v", call)
			}
		}
	}
	noViolations(t, rec)
}

func TestSNIAttr(t *testing.T) {
	if got := sniAttr("a.example.com"); got != `"a.example.com"` {
		t.Fatalf("sniAttr = %s, want the quoted name", got)
	}
	if got := sniAttr("a\x00b\"c"); got != `"a\x00b\"c"` {
		t.Fatalf("sniAttr = %s, want the control byte and the quote escaped", got)
	}
}
