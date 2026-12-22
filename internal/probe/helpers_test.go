package probe

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// lockedBuffer is a log sink that several goroutines write.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// lines returns the log lines that contain every given substring.
func (l *lockedBuffer) lines(subs ...string) []string {
	var out []string
next:
	for _, line := range strings.Split(l.String(), "\n") {
		for _, s := range subs {
			if !strings.Contains(line, s) {
				continue next
			}
		}
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// fakeResolver answers from a map; a host listed in block waits for the
// context to end.
type fakeResolver struct {
	mu    sync.Mutex
	hosts map[string][]netip.Addr
	block map[string]bool
	calls map[string]int
}

func newFakeResolver() *fakeResolver {
	return &fakeResolver{hosts: map[string][]netip.Addr{}, block: map[string]bool{}, calls: map[string]int{}}
}

func (r *fakeResolver) LookupNetIP(ctx context.Context, _, host string) ([]netip.Addr, error) {
	r.mu.Lock()
	r.calls[host]++
	blocked := r.block[host]
	addrs, ok := r.hosts[host]
	r.mu.Unlock()
	if blocked {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if !ok {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	return addrs, nil
}

func (r *fakeResolver) set(host string, addrs ...netip.Addr) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hosts[host] = addrs
	delete(r.block, host)
}

func (r *fakeResolver) setBlock(host string, v bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.block[host] = v
}

func (r *fakeResolver) callCount(host string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls[host]
}

// snapSource is a model.SnapshotSource the test sets.
type snapSource struct {
	mu sync.Mutex
	s  *model.Snapshot
}

func (s *snapSource) Snapshot() *model.Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.s
}

func (s *snapSource) setRound(r model.Round) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.s = model.NewSnapshot(model.SnapshotData{Round: r})
}

// sinkBuf collects round results.
type sinkBuf struct {
	ch chan model.RoundResult
}

func newSinkBuf() *sinkBuf { return &sinkBuf{ch: make(chan model.RoundResult, 64)} }

func (s *sinkBuf) put(r model.RoundResult) { s.ch <- r }

// next waits for one round result, with a deadline so a broken prober fails
// the test instead of hanging.
func (s *sinkBuf) next(t *testing.T) model.RoundResult {
	t.Helper()
	select {
	case r := <-s.ch:
		return r
	case <-time.After(testkit.Wait):
		t.Fatal("no round result within the deadline")
		return model.RoundResult{}
	}
}

// none fails when a round result arrives within a short real-time window; it
// is only used to show that nothing was published (a real-time wait of 100
// ms, as the absence of an event cannot be waited for on the fake clock).
func (s *sinkBuf) none(t *testing.T) {
	t.Helper()
	select {
	case r := <-s.ch:
		t.Fatalf("unexpected round result %+v", r)
	case <-time.After(100 * time.Millisecond):
	}
}

// countBeat is a model.Heartbeat that counts its beats, so a test can wait,
// without sleeping, until the loop has handled an event.
type countBeat struct {
	name  string
	clock model.Clock
	n     atomic.Int64
	last  atomic.Pointer[time.Time]
}

func (c *countBeat) Name() string {
	return c.name
}

func (c *countBeat) Beat() {
	now := c.clock.Now()
	c.last.Store(&now)
	c.n.Add(1)
}

// age is the clock's time since the last beat; zero before the first.
func (c *countBeat) age() time.Duration {
	p := c.last.Load()
	if p == nil {
		return 0
	}
	return c.clock.Now().Sub(*p)
}

func (c *countBeat) Last() time.Time {
	return c.clock.Now()
}

func (c *countBeat) count() int64 {
	return c.n.Load()
}

// env holds everything a probe test needs.
type env struct {
	t      *testing.T
	clock  *testkit.FakeClock
	rec    *testkit.Recorder
	logs   *lockedBuffer
	res    *fakeResolver
	snaps  *snapSource
	sink   *sinkBuf
	userF  string
	passF  string
	p      *Prober
	runner *countBeat
	dog    *countBeat
	arms   armLog
	// manual stops the env from publishing round results into the snapshot
	// source, as the state store does; the watchdog tests set it.
	manual atomic.Bool
}

// newEnv builds a Prober on the fake clock; limiter allows every line.
func newEnv(t *testing.T) *env {
	t.Helper()
	clock := testkit.NewFakeClock(time.Time{})
	dir := t.TempDir()
	e := &env{
		t: t, clock: clock, rec: testkit.NewRecorder(), logs: &lockedBuffer{},
		res: newFakeResolver(), snaps: &snapSource{s: model.NewSnapshot(model.SnapshotData{})},
		sink:  newSinkBuf(),
		userF: filepath.Join(dir, "user"), passF: filepath.Join(dir, "pass"),
	}
	e.writeCreds(fakebroker.DefaultUsername, fakebroker.DefaultPassword)
	e.runner = &countBeat{name: "probe-runner", clock: clock}
	e.dog = &countBeat{name: "probe-watchdog", clock: clock}
	logger := slog.New(slog.NewTextHandler(e.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	p, err := New(Deps{
		Clock: e.noting(clock), Recorder: e.rec, Logger: logger,
		Limiter: model.NewLogLimiter(clock, 0), Resolver: e.res, Snapshots: e.snaps,
		RunnerBeat: e.runner, WatchdogBeat: e.dog, Sink: e.publish,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.p = p
	t.Cleanup(p.Close)
	return e
}

// publish stands in for the state store: it records the result and shows it
// to the watchdog as a published round.
func (e *env) publish(r model.RoundResult) {
	if !e.manual.Load() {
		e.snaps.setRound(model.Round{Number: r.Number, Tick: r.Tick, Synthetic: r.Synthetic, Published: e.clock.Now()})
	}
	e.sink.put(r)
}

func (e *env) writeCreds(user, pass string) {
	e.t.Helper()
	for path, v := range map[string]string{e.userF: user, e.passF: pass} {
		if err := os.WriteFile(path, []byte(v+"\n"), 0o600); err != nil {
			e.t.Fatal(err)
		}
	}
}

// startNode serves a fake broker on loopback, plain HTTP, and returns it with
// its NodeSpec.
func (e *env) startNode(site, name string) (*fakebroker.Node, model.NodeSpec) {
	e.t.Helper()
	n := fakebroker.New(e.clock, nil)
	l := testkit.Listen(e.t)
	if err := n.Start(l); err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = n.Close() })
	return n, e.specFor(site, name, l.Addr().String(), model.SchemeHTTP)
}

func (e *env) specFor(site, name, hostPort string, scheme model.SempScheme) model.NodeSpec {
	host, port, err := net.SplitHostPort(hostPort)
	if err != nil {
		e.t.Fatal(err)
	}
	pn, _ := strconv.Atoi(port)
	return model.NodeSpec{
		Site: model.SiteName(site), Name: model.NodeName(name), Host: host,
		SempScheme: scheme, SempPort: pn,
	}
}

// probes returns the defaults (H39): interval 3 s, timeout 3 s, rise 2,
// fall 2. The timeout equals the interval, so a request's limit is the next
// tick (R3, R10).
func (e *env) probes() model.ProbeSpec {
	return model.ProbeSpec{
		Interval: 3 * time.Second, Rise: 2, Fall: 2, DNSRefresh: time.Minute,
		Semp: model.SempSpec{
			Scheme: model.SchemeHTTP, AllowPlaintext: true, Timeout: 3 * time.Second,
			UsernameFile: e.userF, PasswordFile: e.passF,
		},
	}
}

// client builds a nodeClient for one node by hand, for request level tests.
func (e *env) client(spec model.NodeSpec, vpns ...string) *nodeClient {
	e.t.Helper()
	return e.clientWith(spec, nil, vpns...)
}

// clientWith is client with a change to the probe settings.
func (e *env) clientWith(spec model.NodeSpec, mutate func(*model.ProbeSpec), vpns ...string) *nodeClient {
	e.t.Helper()
	pr := e.probes()
	if mutate != nil {
		mutate(&pr)
	}
	var specs []model.VPNSpec
	for _, v := range vpns {
		specs = append(specs, model.VPNSpec{Name: model.VPNName(v)})
	}
	cfg, err := e.p.buildConfig(Settings{Mode: model.ModeDR, Nodes: []model.NodeSpec{spec}, VPNs: specs, Probes: pr})
	if err != nil {
		e.t.Fatal(err)
	}
	return e.p.buildClient(cfg, &nodeState{spec: spec, addrs: &addrCache{}})
}

// waitBeat spins, without sleeping, until the runner has beaten n times. The
// runner beats before it handles the event, so the beat shows that the event
// was seen, not that it was handled: a test that reads what the handling
// writes (an observation, a WARN, the malformed counter) waits for that with
// until, or for a round that counts the result.
func (e *env) waitBeat(n int64) {
	e.t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for e.runner.count() < n {
		if time.Now().After(deadline) {
			e.t.Fatalf("the runner beat %d times, want %d", e.runner.count(), n)
		}
		runtime.Gosched()
	}
}

// start starts the prober on the settings.
func (e *env) start(mode model.Mode, vpns []string, nodes ...model.NodeSpec) {
	e.t.Helper()
	var specs []model.VPNSpec
	for _, v := range vpns {
		specs = append(specs, model.VPNSpec{Name: model.VPNName(v)})
	}
	if err := e.p.Start(Settings{Mode: mode, Nodes: nodes, VPNs: specs, Probes: e.probes()}); err != nil {
		e.t.Fatal(err)
	}
}

// startWith starts the prober in ha mode on the defaults as mutate changed
// them, for a test whose scenario needs another value than the default.
func (e *env) startWith(mutate func(*model.ProbeSpec), nodes ...model.NodeSpec) {
	e.t.Helper()
	pr := e.probes()
	mutate(&pr)
	if err := e.p.Start(Settings{Mode: model.ModeHA, Nodes: nodes, Probes: pr}); err != nil {
		e.t.Fatal(err)
	}
}

// run makes one request with a real-time guard on the parent context; its
// limit is the default timeout from now, as for a request started at a tick.
func (e *env) run(nc *nodeClient, kind model.ProbeKind) requestResult {
	e.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testkit.Wait)
	defer cancel()
	now := e.clock.Now()
	return nc.run(ctx, kind, newReqState(now.Add(e.probes().Semp.Timeout)), now)
}

// heldTimerClock is the fake clock with every new timer set an hour out,
// whatever was asked for. A request's own timer then never fires, as a timer
// that is delivered late on a loaded machine, so only the runner, or the
// request's own end time, finds the limit: the order of the two on the fake
// clock is otherwise not defined. The runner's close timer is armed by Reset
// and tickers are untouched, so rounds run as ever; the DNS task and the
// watchdog, which wait on new timers, stay silent.
type heldTimerClock struct{ *testkit.FakeClock }

func (c heldTimerClock) NewTimer(time.Duration) model.Timer { return c.FakeClock.NewTimer(time.Hour) }

// holdRequestTimers puts the prober on a heldTimerClock. Call it before the
// prober, or a runner driven by hand, is started.
func (e *env) holdRequestTimers() { e.p.d.Clock = e.noting(heldTimerClock{e.clock}) }

// armLog is what a notingClock has seen armed.
type armLog struct {
	mu      sync.Mutex
	closeAt time.Time             // the time the round close timer was last armed to
	made    map[time.Duration]int // the timers made, by the duration asked for
}

// notingClock notes the timers that are armed, for the states that the count
// of the fake clock cannot tell apart (see settle).
type notingClock struct {
	model.Clock
	log *armLog
}

// noting puts a notingClock on c. It goes outside a heldTimerClock, so that it
// sees the duration that was asked for.
func (e *env) noting(c model.Clock) model.Clock { return notingClock{Clock: c, log: &e.arms} }

func (c notingClock) NewTimer(d time.Duration) model.Timer {
	t := c.Clock.NewTimer(d)
	c.log.mu.Lock()
	defer c.log.mu.Unlock()
	if c.log.made == nil {
		c.log.made = map[time.Duration]int{}
	}
	c.log.made[d]++
	if d == time.Hour { // the runner's close timer, made stopped (newRunner)
		return closeTimer{Timer: t, c: c}
	}
	return t
}

// closeTimer is the runner's close timer on a notingClock.
type closeTimer struct {
	model.Timer
	c notingClock
}

func (t closeTimer) Reset(d time.Duration) bool {
	at := t.c.Now().Add(d)
	was := t.Timer.Reset(d)
	t.c.log.mu.Lock()
	defer t.c.log.mu.Unlock()
	t.c.log.closeAt = at
	return was
}

// closeArmed waits, without sleeping, until the runner has armed its close
// timer to at. The runner reads the clock and arms the timer after everything
// a test can see of the round's start (the beat, the requests, the result of
// the round before), so a test that advanced the clock in between would arm
// it too late by the advance.
func (e *env) closeArmed(at time.Time) {
	e.t.Helper()
	until(e.t, "the close timer armed to "+at.Format("15:04:05.000"), func() bool {
		e.arms.mu.Lock()
		defer e.arms.mu.Unlock()
		return e.arms.closeAt.Equal(at)
	})
}

// timerMade waits, without sleeping, until a timer of d has been armed.
func (e *env) timerMade(d time.Duration) {
	e.t.Helper()
	until(e.t, "a timer of "+d.String(), func() bool {
		e.arms.mu.Lock()
		defer e.arms.mu.Unlock()
		return e.arms.made[d] > 0
	})
}

// takeReport takes the next report of an ended request off the event queue
// and does not hand it to the runner. A test that drives the runner by hand
// holds a report back with it, as when the request's goroutine is descheduled
// between its result and its report.
func (e *env) takeReport() endEvent {
	e.t.Helper()
	select {
	case ev := <-e.p.events:
		return ev
	case <-time.After(testkit.Wait):
		e.t.Fatal("no request reported within the deadline")
		return endEvent{}
	}
}

// quiet waits 100 ms of real time, so that a duplicate log line, observation
// or request from a goroutine that is still on its way has arrived before the
// test reads again (the absence of an event cannot be waited for on the fake
// clock).
func quiet() { time.Sleep(100 * time.Millisecond) }

// durations returns the request durations observed for a node of site a.
func (e *env) durations(node string, kind model.ProbeKind) []float64 {
	return e.rec.Observations(model.HistogramProbeDuration, "a", node, kind.String())
}

// settle waits, without sleeping, until the fake clock holds n timers and
// tickers: the goroutines under test have then armed theirs. It spins with
// Gosched and gives up after the deadline.
func (e *env) settle(n int) {
	e.t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for e.clock.Pending() != n {
		if time.Now().After(deadline) {
			e.t.Fatalf("fake clock holds %d timers, want %d", e.clock.Pending(), n)
		}
		runtime.Gosched()
	}
}

func (e *env) noViolations() {
	e.t.Helper()
	if v := e.rec.Violations(); len(v) != 0 {
		e.t.Errorf("recorder violations: %v", v)
	}
}
