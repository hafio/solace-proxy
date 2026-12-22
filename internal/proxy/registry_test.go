package proxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func newTestRegistry(t *testing.T) (*Registry, *testkit.Recorder, *notifyClock) {
	t.Helper()
	clock, rec := newNotifyClock(), testkit.NewRecorder()
	r, err := NewRegistry(RegistryOptions{Clock: clock, Recorder: rec})
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	return r, rec, clock
}

// ask returns an admission from a client address, with a global cap that is
// out of the way.
func ask(listener, client string) Admission {
	return Admission{
		Listener:       model.ListenerName(listener),
		Client:         netip.MustParseAddrPort(client),
		Close:          func() {},
		MaxConnections: 1000,
	}
}

func admit(t *testing.T, r *Registry, a Admission) *Entry {
	t.Helper()
	e, reason := r.Admit(a)
	if e == nil || reason != "" {
		t.Fatalf("Admit = %v, %q, want an entry", e, reason)
	}
	return e
}

func refused(t *testing.T, r *Registry, a Admission, want model.RejectReason) {
	t.Helper()
	if e, reason := r.Admit(a); e != nil || reason != want {
		t.Fatalf("Admit = %v, %q, want a refusal with %q", e, reason, want)
	}
}

// openGauge reads connections_open of a listener from the recorder.
func openGauge(t *testing.T, rec *testkit.Recorder, listener string) float64 {
	t.Helper()
	v, ok := rec.Gauge(model.GaugeConnectionsOpen, listener)
	if !ok {
		t.Fatalf("connections_open{listener=%q} was never set", listener)
	}
	return v
}

func noViolations(t *testing.T, rec *testkit.Recorder) {
	t.Helper()
	if v := rec.Violations(); len(v) != 0 {
		t.Errorf("recorder violations: %v", v)
	}
}

func TestRegistryGlobalCapRefusesAtTheLimitAndFreesOnClose(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	global := func(listener, client string) Admission {
		a := ask(listener, client)
		a.MaxConnections = 2
		return a
	}
	first := admit(t, r, global("a", "192.0.2.1:1001"))
	admit(t, r, global("b", "192.0.2.2:1002"))
	refused(t, r, global("a", "192.0.2.3:1003"), model.RejectCapGlobal)
	refused(t, r, global("c", "192.0.2.3:1003"), model.RejectCapGlobal)
	if n := r.OpenTotal(); n != 2 {
		t.Errorf("OpenTotal = %d after two refusals, want 2", n)
	}

	first.Release()
	admit(t, r, global("c", "192.0.2.3:1003"))
	if n := r.OpenTotal(); n != 2 {
		t.Errorf("OpenTotal = %d, want 2", n)
	}
	// A cap of 0 admits nothing: the global cap is never off.
	zero := ask("a", "192.0.2.9:1009")
	zero.MaxConnections = 0
	refused(t, r, zero, model.RejectCapGlobal)
	noViolations(t, rec)
}

func TestRegistryListenerCapRefusesAtTheLimitAndFreesOnClose(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	capped := func(listener, client string) Admission {
		a := ask(listener, client)
		a.MaxListener = 2
		return a
	}
	first := admit(t, r, capped("a", "192.0.2.1:1001"))
	admit(t, r, capped("a", "192.0.2.2:1002"))
	refused(t, r, capped("a", "192.0.2.3:1003"), model.RejectCapListener)
	// The refusal took no place: not on the listener, not globally.
	if got, total := r.Open("a"), r.OpenTotal(); got != 2 || total != 2 {
		t.Errorf("Open(a) = %d, OpenTotal = %d after a refusal, want 2 and 2", got, total)
	}
	// Another listener has its own count, and 0 means no listener cap.
	admit(t, r, capped("b", "192.0.2.3:1003"))
	for i := 0; i < 5; i++ {
		admit(t, r, ask("uncapped", fmt.Sprintf("192.0.2.4:%d", 2000+i)))
	}

	first.Release()
	admit(t, r, capped("a", "192.0.2.3:1004"))
	refused(t, r, capped("a", "192.0.2.3:1005"), model.RejectCapListener)
	if got := openGauge(t, rec, "a"); got != 2 {
		t.Errorf("connections_open{a} = %v, want 2", got)
	}
	noViolations(t, rec)
}

func TestRegistrySourceCapRefusesAtTheLimitAndFreesOnClose(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	perSource := func(client string) Admission {
		a := ask("a", client)
		a.MaxPerSource = 2
		return a
	}
	first := admit(t, r, perSource("192.0.2.10:1001"))
	// The same source over IPv4-mapped IPv6 is the same key (design 6.5).
	admit(t, r, perSource("[::ffff:192.0.2.10]:1002"))
	refused(t, r, perSource("192.0.2.10:1003"), model.RejectCapSource)
	refused(t, r, perSource("[::ffff:192.0.2.10]:1004"), model.RejectCapSource)
	// The refusal gave its places back, and the gauge shows it.
	if got, total := r.Open("a"), r.OpenTotal(); got != 2 || total != 2 {
		t.Errorf("Open(a) = %d, OpenTotal = %d after a refusal, want 2 and 2", got, total)
	}
	if got := openGauge(t, rec, "a"); got != 2 {
		t.Errorf("connections_open{a} = %v after a refusal, want 2", got)
	}
	// Another source has its own count; a zone does not make another source.
	admit(t, r, perSource("192.0.2.11:1001"))
	admit(t, r, perSource("[fe80::1%eth0]:1001"))
	admit(t, r, perSource("[fe80::1%eth1]:1002"))
	refused(t, r, perSource("[fe80::1]:1003"), model.RejectCapSource)

	first.Release()
	admit(t, r, perSource("192.0.2.10:1005"))
	refused(t, r, perSource("192.0.2.10:1006"), model.RejectCapSource)
	noViolations(t, rec)
}

func TestRegistrySourceCountIsKeptWhileTheCapIsOff(t *testing.T) {
	r, _, _ := newTestRegistry(t)
	// 0 turns the cap off (design 3) ...
	var open []*Entry
	for i := 0; i < 3; i++ {
		open = append(open, admit(t, r, ask("a", fmt.Sprintf("192.0.2.10:%d", 1000+i))))
	}
	// ... and a reload that turns it on counts the connections that are open.
	on := ask("a", "192.0.2.10:2000")
	on.MaxPerSource = 3
	refused(t, r, on, model.RejectCapSource)
	open[0].Release()
	admit(t, r, on)
}

func TestRegistryChecksTheCapsInTheOrderOfTheConnectionPath(t *testing.T) {
	r, _, _ := newTestRegistry(t)
	a := ask("a", "192.0.2.10:1001")
	a.MaxConnections, a.MaxListener, a.MaxPerSource = 1, 1, 1
	admit(t, r, a)
	// Every cap is at its limit: global is named first, then the listener,
	// then the source (design 6.1).
	refused(t, r, a, model.RejectCapGlobal)
	a.MaxConnections = 2
	refused(t, r, a, model.RejectCapListener)
	a.MaxListener = 2
	refused(t, r, a, model.RejectCapSource)
	a.MaxPerSource = 2
	admit(t, r, a)
}

func TestRegistryOpenGaugeFollowsEachListener(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	a1 := admit(t, r, ask("a", "192.0.2.1:1001"))
	a2 := admit(t, r, ask("a", "192.0.2.2:1002"))
	b1 := admit(t, r, ask("b", "192.0.2.3:1003"))
	if a, b := openGauge(t, rec, "a"), openGauge(t, rec, "b"); a != 2 || b != 1 {
		t.Errorf("connections_open = a %v, b %v, want 2 and 1", a, b)
	}
	a1.Release()
	b1.Release()
	if a, b := openGauge(t, rec, "a"), openGauge(t, rec, "b"); a != 1 || b != 0 {
		t.Errorf("connections_open = a %v, b %v, want 1 and 0", a, b)
	}
	a2.Release()
	// A second release frees nothing more.
	a2.Release()
	if got, total := r.Open("a"), r.OpenTotal(); got != 0 || total != 0 {
		t.Errorf("Open(a) = %d, OpenTotal = %d after every release, want 0 and 0", got, total)
	}
	if got := openGauge(t, rec, "a"); got != 0 {
		t.Errorf("connections_open{a} = %v, want 0", got)
	}
	if got := r.Open("never-seen"); got != 0 {
		t.Errorf("Open of an unknown listener = %d, want 0", got)
	}
	noViolations(t, rec)
}

func TestRegistryTableHoldsTheConnection(t *testing.T) {
	r, _, clock := newTestRegistry(t)
	start := clock.Now()
	first := admit(t, r, ask("a", "192.0.2.10:1001"))
	clock.Advance(3 * time.Second)
	second := admit(t, r, ask("b", "[2001:db8::10]:1002"))

	want := ConnInfo{ID: 1, Listener: "a", Client: netip.MustParseAddrPort("192.0.2.10:1001"), Start: start}
	if got := first.Info(); got != want {
		t.Errorf("Info = %+v, want %+v", got, want)
	}
	if first.ID() != 1 || second.ID() != 2 {
		t.Errorf("ids = %d, %d, want 1 and 2", first.ID(), second.ID())
	}
	// The target is known once the upstream is dialled.
	route := model.RouteID{Listener: "a", Route: "orders"}
	node := model.NodeID{Site: "site-a", Name: "primary"}
	local := netip.MustParseAddrPort("198.51.100.7:40001")
	first.SetTarget(route, node, local)
	want.Route, want.Node, want.UpstreamLocal = route, node, local
	if got := first.Info(); got != want {
		t.Errorf("Info after SetTarget = %+v, want %+v", got, want)
	}

	conns := r.Conns()
	if len(conns) != 2 || conns[0] != want || conns[1].ID != 2 || conns[1].Listener != "b" ||
		!conns[1].Start.Equal(start.Add(3*time.Second)) {
		t.Errorf("Conns = %+v, want the two connections in the order of admission", conns)
	}
	first.Release()
	if conns := r.Conns(); len(conns) != 1 || conns[0].ID != 2 {
		t.Errorf("Conns after a release = %+v, want only connection 2", conns)
	}
}

func TestRegistryListsManyConnectionsInOrder(t *testing.T) {
	r, _, _ := newTestRegistry(t)
	const n = 3*shardCount + 5
	for i := 0; i < n; i++ {
		admit(t, r, ask("a", fmt.Sprintf("192.0.2.%d:%d", i%250+1, 1000+i)))
	}
	conns := r.Conns()
	if len(conns) != n {
		t.Fatalf("Conns lists %d connections, want %d", len(conns), n)
	}
	for i, c := range conns {
		if c.ID != uint64(i+1) {
			t.Fatalf("Conns[%d].ID = %d, want %d", i, c.ID, i+1)
		}
	}
}

func TestRegistryUnderConcurrentUseKeepsTheCapsAndEndsEmpty(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	const workers, rounds, global, listener, perSource = 16, 200, 12, 5, 3
	var wg sync.WaitGroup
	over := make(chan string, workers*rounds)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			a := ask(fmt.Sprintf("l%d", w%3), fmt.Sprintf("192.0.2.%d:%d", w%4+1, 1000+w))
			a.MaxConnections, a.MaxListener, a.MaxPerSource = global, listener, perSource
			for i := 0; i < rounds; i++ {
				e, _ := r.Admit(a)
				if e == nil {
					continue
				}
				if total, open := r.OpenTotal(), r.Open(a.Listener); total > global || open > listener {
					over <- fmt.Sprintf("OpenTotal = %d, Open(%s) = %d", total, a.Listener, open)
				}
				e.SetTarget(model.RouteID{Listener: a.Listener}, model.NodeID{}, a.Client)
				_ = r.Conns()
				e.Release()
			}
		}(w)
	}
	wg.Wait()
	close(over)
	for msg := range over {
		t.Errorf("a cap was passed: %s", msg)
	}
	if total, conns := r.OpenTotal(), r.Conns(); total != 0 || len(conns) != 0 {
		t.Errorf("OpenTotal = %d, %d connections listed, want an empty registry", total, len(conns))
	}
	for _, l := range []string{"l0", "l1", "l2"} {
		if got := openGauge(t, rec, l); got != 0 || r.Open(model.ListenerName(l)) != 0 {
			t.Errorf("connections_open{%s} = %v, Open = %d, want 0", l, got, r.Open(model.ListenerName(l)))
		}
	}
	for i := range r.shards {
		if n := len(r.shards[i].sources); n != 0 {
			t.Errorf("shard %d still counts %d sources, want 0", i, n)
		}
	}
	noViolations(t, rec)
}

func TestSourceKeyUnmapsAndDropsTheZone(t *testing.T) {
	for in, want := range map[string]string{
		"192.0.2.10":         "192.0.2.10",
		"::ffff:192.0.2.10":  "192.0.2.10",
		"2001:db8::10":       "2001:db8::10",
		"fe80::1%eth0":       "fe80::1",
		"::ffff:192.0.2.1%z": "192.0.2.1",
	} {
		if got := SourceKey(netip.MustParseAddr(in)); got != netip.MustParseAddr(want) {
			t.Errorf("SourceKey(%s) = %s, want %s", in, got, want)
		}
	}
	if got := SourceKey(netip.Addr{}); got.IsValid() {
		t.Errorf("SourceKey of the zero address = %s, want the zero address", got)
	}
}

func TestNewRegistryChecksItsOptions(t *testing.T) {
	clock, rec := testkit.NewFakeClock(time.Time{}), testkit.NewRecorder()
	for _, tc := range []struct {
		name string
		opts RegistryOptions
		want string
	}{
		{"no clock", RegistryOptions{Recorder: rec}, "no clock"},
		{"no recorder", RegistryOptions{Clock: clock}, "no recorder"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewRegistry(tc.opts)
			if r != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("NewRegistry = %v, %v, want an error naming %q", r, err, tc.want)
			}
		})
	}
}

func TestRegistryAdmitWithoutACloseFunctionPanics(t *testing.T) {
	r, _, _ := newTestRegistry(t)
	defer func() {
		if recover() == nil {
			t.Errorf("Admit without a close function did not panic")
		}
		if n := r.OpenTotal(); n != 0 {
			t.Errorf("OpenTotal = %d after the panic, want 0", n)
		}
	}()
	a := ask("a", "192.0.2.1:1001")
	a.Close = nil
	r.Admit(a)
}

// signalCtx is a context that reports when its Done channel is asked for.
// Registry.Wait asks for it once it is registered as a waiter, so a test
// knows that the wait has begun without polling.
type signalCtx struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
}

func newSignalCtx(parent context.Context) *signalCtx {
	return &signalCtx{Context: parent, waiting: make(chan struct{})}
}

func (c *signalCtx) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

// startWait runs Wait on a goroutine and returns once it is waiting.
func startWait(t *testing.T, r *Registry, parent context.Context) <-chan error {
	t.Helper()
	ctx := newSignalCtx(parent)
	out := make(chan error, 1)
	go func() { out <- r.Wait(ctx) }()
	select {
	case <-ctx.waiting:
	case err := <-out:
		t.Fatalf("Wait returned %v at once, want it to wait", err)
	case <-time.After(testkit.Wait):
		t.Fatalf("Wait did not start within %v", testkit.Wait)
	}
	return out
}

func waitResult(t *testing.T, ch <-chan error) error {
	t.Helper()
	select {
	case err := <-ch:
		return err
	case <-time.After(testkit.Wait):
		t.Fatalf("Wait did not return within %v", testkit.Wait)
		return nil
	}
}

func TestRegistryWaitReturnsAtOnceWhenNothingIsOpen(t *testing.T) {
	r, _, _ := newTestRegistry(t)
	if err := r.Wait(context.Background()); err != nil {
		t.Errorf("Wait on an empty registry = %v, want nil", err)
	}
	// Also when every connection has ended already, and a refusal left none.
	admit(t, r, ask("a", "192.0.2.1:1001")).Release()
	capped := ask("a", "192.0.2.1:1002")
	capped.MaxConnections = 0
	refused(t, r, capped, model.RejectCapGlobal)
	if err := r.Wait(context.Background()); err != nil {
		t.Errorf("Wait after the last release = %v, want nil", err)
	}
}

func TestRegistryWaitReturnsWhenTheLastConnectionEnds(t *testing.T) {
	r, _, _ := newTestRegistry(t)
	first := admit(t, r, ask("a", "192.0.2.1:1001"))
	second := admit(t, r, ask("b", "192.0.2.2:1002"))
	one, two := startWait(t, r, context.Background()), startWait(t, r, context.Background())

	first.Release()
	select {
	case err := <-one:
		t.Fatalf("Wait returned %v while a connection is open", err)
	default:
	}
	second.Release()
	for i, ch := range []<-chan error{one, two} {
		if err := waitResult(t, ch); err != nil {
			t.Errorf("waiter %d: Wait = %v, want nil", i, err)
		}
	}
}

// The drain of design 8 step 4 on the fake clock: the caller bounds the
// wait with shutdown.drain_timeout.
func TestRegistryDrainOnTheFakeClock(t *testing.T) {
	const drainTimeout = 20 * time.Second
	// drain starts the wait and the timer that ends it.
	drain := func(t *testing.T, r *Registry, clock *notifyClock) <-chan error {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		timer := clock.NewTimer(drainTimeout)
		go func() {
			select {
			case <-timer.C():
				cancel()
			case <-ctx.Done():
			}
		}()
		return startWait(t, r, ctx)
	}

	t.Run("the connections end in time", func(t *testing.T) {
		r, _, clock := newTestRegistry(t)
		first := admit(t, r, ask("a", "192.0.2.1:1001"))
		second := admit(t, r, ask("a", "192.0.2.2:1002"))
		done := drain(t, r, clock)
		clock.Advance(drainTimeout - time.Second)
		first.Release()
		second.Release()
		if err := waitResult(t, done); err != nil {
			t.Errorf("Wait = %v, want nil", err)
		}
	})

	t.Run("the timeout passes first", func(t *testing.T) {
		r, _, clock := newTestRegistry(t)
		left := admit(t, r, ask("a", "192.0.2.1:1001"))
		admit(t, r, ask("a", "192.0.2.2:1002")).Release()
		done := drain(t, r, clock)
		clock.Advance(drainTimeout)
		err := waitResult(t, done)
		if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "1 connections still open") {
			t.Errorf("Wait = %v, want the context's error and the open count", err)
		}
		// The rest is closed by CloseAll; a later wait sees the registry empty.
		if n := r.CloseAll(0); n != 1 {
			t.Errorf("CloseAll closed %d connections, want 1", n)
		}
		left.Release()
		if err := r.Wait(context.Background()); err != nil {
			t.Errorf("Wait after CloseAll = %v, want nil", err)
		}
	})
}

// closeLog records which connection was closed at which fake time.
type closeLog struct {
	clock *notifyClock
	start time.Time
	ch    chan closeEvent
}

type closeEvent struct {
	conn int
	at   time.Duration
}

// fill admits n connections whose close function writes to the log.
func (l *closeLog) fill(t *testing.T, r *Registry, n int) []*Entry {
	t.Helper()
	l.start, l.ch = l.clock.Now(), make(chan closeEvent, n)
	entries := make([]*Entry, n)
	for i := range entries {
		a := ask("a", fmt.Sprintf("192.0.2.10:%d", 1000+i))
		a.MaxConnections = n
		a.Close = func() { l.ch <- closeEvent{conn: i, at: l.clock.Now().Sub(l.start)} }
		entries[i] = admit(t, r, a)
	}
	return entries
}

// next returns the next n close events.
func (l *closeLog) next(t *testing.T, n int) []closeEvent {
	t.Helper()
	out := make([]closeEvent, 0, n)
	for len(out) < n {
		select {
		case e := <-l.ch:
			out = append(out, e)
		case <-time.After(testkit.Wait):
			t.Fatalf("%d of %d closes arrived within %v", len(out), n, testkit.Wait)
		}
	}
	return out
}

// startCloseAll runs CloseAll on a goroutine of its own.
func startCloseAll(r *Registry, spread time.Duration) <-chan int {
	out := make(chan int, 1)
	go func() { out <- r.CloseAll(spread) }()
	return out
}

func closedCount(t *testing.T, ch <-chan int) int {
	t.Helper()
	select {
	case n := <-ch:
		return n
	case <-time.After(testkit.Wait):
		t.Fatalf("CloseAll did not return within %v", testkit.Wait)
		return 0
	}
}

func checkCloses(t *testing.T, got, want []closeEvent) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("closes = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("closes = %+v, want %+v", got, want)
		}
	}
}

func TestRegistryCloseAllSpreadsTheClosesEvenlyOnTheFakeClock(t *testing.T) {
	r, _, clock := newTestRegistry(t)
	log := &closeLog{clock: clock}
	log.fill(t, r, 4)
	done := startCloseAll(r, 4*time.Second)

	// Connection i of 4 closes at i * 4s / 4: the first at once.
	if d := awaitArmed(t, clock); d != time.Second {
		t.Errorf("ticker armed for %v, want 1s", d)
	}
	checkCloses(t, log.next(t, 1), []closeEvent{{0, 0}})
	for i := 1; i < 4; i++ {
		select {
		case n := <-done:
			t.Fatalf("CloseAll returned %d before connection %d was due", n, i)
		default:
		}
		clock.Advance(time.Second)
		checkCloses(t, log.next(t, 1), []closeEvent{{i, time.Duration(i) * time.Second}})
	}
	if n := closedCount(t, done); n != 4 {
		t.Errorf("CloseAll closed %d connections, want 4", n)
	}
	if n := clock.Pending(); n != 0 {
		t.Errorf("%d tickers still armed after CloseAll, want 0", n)
	}
	// The close function runs once; the entries stay until they are released.
	if n, open := r.CloseAll(0), r.OpenTotal(); n != 0 || open != 4 {
		t.Errorf("second CloseAll closed %d, OpenTotal = %d, want 0 and 4", n, open)
	}
}

func TestRegistryCloseAllClosesWhatIsDueAfterALateTick(t *testing.T) {
	r, _, clock := newTestRegistry(t)
	log := &closeLog{clock: clock}
	log.fill(t, r, 5)
	done := startCloseAll(r, 5*time.Second)
	awaitArmed(t, clock)
	checkCloses(t, log.next(t, 1), []closeEvent{{0, 0}})

	// The clock jumps over two due times: both close, nothing closes early.
	clock.Advance(2500 * time.Millisecond)
	checkCloses(t, log.next(t, 2), []closeEvent{{1, 2500 * time.Millisecond}, {2, 2500 * time.Millisecond}})
	clock.Advance(2500 * time.Millisecond)
	checkCloses(t, log.next(t, 2), []closeEvent{{3, 5 * time.Second}, {4, 5 * time.Second}})
	if n := closedCount(t, done); n != 5 {
		t.Errorf("CloseAll closed %d connections, want 5", n)
	}
}

func TestRegistryCloseAllSkipsAConnectionThatEndedBeforeItsTurn(t *testing.T) {
	r, _, clock := newTestRegistry(t)
	log := &closeLog{clock: clock}
	entries := log.fill(t, r, 3)
	done := startCloseAll(r, 3*time.Second)
	awaitArmed(t, clock)
	checkCloses(t, log.next(t, 1), []closeEvent{{0, 0}})

	entries[1].Release()
	clock.Advance(2 * time.Second)
	checkCloses(t, log.next(t, 1), []closeEvent{{2, 2 * time.Second}})
	if n := closedCount(t, done); n != 2 {
		t.Errorf("CloseAll closed %d connections, want 2", n)
	}
}

func TestRegistryCloseAllWithoutASpreadClosesAtOnce(t *testing.T) {
	empty, _, _ := newTestRegistry(t)
	if n := empty.CloseAll(time.Second); n != 0 {
		t.Errorf("CloseAll on an empty registry closed %d, want 0", n)
	}
	r, _, clock := newTestRegistry(t)
	log := &closeLog{clock: clock}
	log.fill(t, r, 3)
	if n := r.CloseAll(0); n != 3 {
		t.Errorf("CloseAll closed %d connections, want 3", n)
	}
	checkCloses(t, log.next(t, 3), []closeEvent{{0, 0}, {1, 0}, {2, 0}})
	select {
	case d := <-clock.armed:
		t.Errorf("CloseAll without a spread armed a ticker for %v", d)
	default:
	}
}

func TestRegistryCloseAllStepHasAFloorAndStaysInsideTheSpread(t *testing.T) {
	t.Run("many connections over a short spread", func(t *testing.T) {
		r, _, clock := newTestRegistry(t)
		log := &closeLog{clock: clock}
		log.fill(t, r, 100)
		done := startCloseAll(r, 10*time.Millisecond)
		// 100 microseconds per connection: the ticker runs at the floor.
		if d := awaitArmed(t, clock); d != closeStepFloor {
			t.Errorf("ticker armed for %v, want %v", d, closeStepFloor)
		}
		log.next(t, 1)
		clock.Advance(10 * time.Millisecond)
		for _, e := range log.next(t, 99) {
			if due := dueAt(10*time.Millisecond, e.conn, 100); e.at < due {
				t.Errorf("connection %d closed at %v, before it was due at %v", e.conn, e.at, due)
			}
		}
		if n := closedCount(t, done); n != 100 {
			t.Errorf("CloseAll closed %d connections, want 100", n)
		}
	})

	t.Run("a spread below the floor", func(t *testing.T) {
		r, _, clock := newTestRegistry(t)
		log := &closeLog{clock: clock}
		log.fill(t, r, 2)
		const spread = 500 * time.Microsecond
		done := startCloseAll(r, spread)
		if d := awaitArmed(t, clock); d != spread {
			t.Errorf("ticker armed for %v, want the spread %v", d, spread)
		}
		log.next(t, 1)
		clock.Advance(spread)
		checkCloses(t, log.next(t, 1), []closeEvent{{1, spread}})
		if n := closedCount(t, done); n != 2 {
			t.Errorf("CloseAll closed %d connections, want 2", n)
		}
	})
}

func TestDueAtIsExactAndDoesNotOverflow(t *testing.T) {
	for _, tc := range []struct {
		spread time.Duration
		i, n   int
		want   time.Duration
	}{
		{4 * time.Second, 0, 4, 0},
		{4 * time.Second, 3, 4, 3 * time.Second},
		{10 * time.Second, 1, 3, 3333333333},
		{10 * time.Second, 2, 3, 6666666666},
		{0, 2, 3, 0},
		{-time.Second, 2, 3, 0},
		// i * spread would overflow int64 here.
		{math.MaxInt64, 999999, 1000000, math.MaxInt64/1000000*999999 + math.MaxInt64%1000000*999999/1000000},
	} {
		if got := dueAt(tc.spread, tc.i, tc.n); got != tc.want {
			t.Errorf("dueAt(%v, %d, %d) = %d, want %d", tc.spread, tc.i, tc.n, got, tc.want)
		}
	}
}

// Shutdown steps 4 and 5 over real sockets: CloseAll ends a relay in flight
// with a FIN on both legs, and the drain then finds the registry empty.
func TestRegistryCloseAllEndsARelayGracefully(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	g := newRig(t)
	stop := attached(g)
	a := ask("a", g.pc.RemoteAddr().String())
	a.Close = stop.Stop
	entry := admit(t, r, a)
	relayer := newTestRelayer(t, newNotifyClock(), nil)
	res := make(chan RelayResult, 1)
	go func() {
		out := relayer.Relay(g.pc, g.pu, nil, time.Time{}, stop)
		entry.Release()
		res <- out
	}()
	write(t, g.client, "a")
	if got := read(t, g.upstream, 1); got != "a" {
		t.Fatalf("upstream read %q, want a", got)
	}

	if n := r.CloseAll(0); n != 1 {
		t.Errorf("CloseAll closed %d connections, want 1", n)
	}
	for name, c := range g.ends() {
		if err := testkit.ExpectClosed(t, c, testkit.Wait); err != io.EOF {
			t.Errorf("%s read ended with %v, want io.EOF", name, err)
		}
	}
	if got := result(t, res); got.Reason != CloseProxy || got.Err != nil {
		t.Errorf("relay result = %+v, want %s", got, CloseProxy)
	}
	ctx, cancel := context.WithTimeout(context.Background(), testkit.Wait)
	defer cancel()
	if err := r.Wait(ctx); err != nil {
		t.Errorf("Wait after CloseAll = %v, want nil", err)
	}
	if got := openGauge(t, rec, "a"); got != 0 {
		t.Errorf("connections_open{a} = %v, want 0", got)
	}
}

func TestRegistryStopsAConnectionAdmittedAfterCloseAllBegan(t *testing.T) {
	r, _, clock := newTestRegistry(t)
	log := &closeLog{clock: clock}
	log.fill(t, r, 1)
	if n := r.CloseAll(0); n != 1 {
		t.Fatalf("CloseAll closed %d connections, want 1", n)
	}
	log.next(t, 1)

	// Shutdown has begun: a connection that still gets in is stopped before
	// Admit returns, and stays listed until it is released.
	stopped := 0
	late := ask("a", "192.0.2.20:2000")
	late.Close = func() { stopped++ }
	e := admit(t, r, late)
	if stopped != 1 {
		t.Errorf("the close function ran %d times before Admit returned, want 1", stopped)
	}
	if n := r.CloseAll(0); n != 0 || stopped != 1 {
		t.Errorf("a second CloseAll closed %d, the close function ran %d times, want 0 and 1", n, stopped)
	}
	e.Release()
}

func TestRegistryRefusalTakesNoPlaceAndSetsNoGauge(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	full := ask("a", "192.0.2.10:1001")
	full.MaxListener, full.MaxPerSource = 1, 1
	admit(t, r, full)
	admit(t, r, ask("b", "192.0.2.11:1001"))
	calls := len(rec.Calls())

	// Listener a is full, and so is the source: neither refusal reserves a
	// global place, changes a count or writes a gauge.
	refused(t, r, full, model.RejectCapListener)
	other := ask("b", "192.0.2.10:1002")
	other.MaxPerSource = 1
	refused(t, r, other, model.RejectCapSource)
	global := ask("c", "192.0.2.12:1001")
	global.MaxConnections = 2
	refused(t, r, global, model.RejectCapGlobal)
	if total, a, b := r.OpenTotal(), r.Open("a"), r.Open("b"); total != 2 || a != 1 || b != 1 {
		t.Errorf("OpenTotal = %d, Open(a) = %d, Open(b) = %d after three refusals, want 2, 1 and 1", total, a, b)
	}
	if n := len(rec.Calls()); n != calls {
		t.Errorf("the refusals made %d recorder calls, want 0", n-calls)
	}
	if got := openGauge(t, rec, "a"); got != 1 {
		t.Errorf("connections_open{a} = %v, want 1", got)
	}
}

// take is the exact guard behind the plain reads of Admit: when another
// admission took the last place in between, it gives back what it reserved.
func TestRegistryTakeGivesBackWhatItReserved(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	held := ask("a", "192.0.2.10:1001")
	admit(t, r, held)
	calls := len(rec.Calls())
	lc, source := r.listener("a"), SourceKey(held.Client.Addr())

	for _, tc := range []struct {
		name                string
		global, lsn, source int
		want                model.RejectReason
	}{
		{"global", 1, 0, 0, model.RejectCapGlobal},
		{"source", 2, 0, 1, model.RejectCapSource},
		{"listener", 2, 1, 2, model.RejectCapListener},
	} {
		a := held
		a.MaxConnections, a.MaxListener, a.MaxPerSource = tc.global, tc.lsn, tc.source
		if got := r.take(a, lc, source); got != tc.want {
			t.Errorf("%s: take = %q, want %q", tc.name, got, tc.want)
		}
		if total, open, n := r.OpenTotal(), r.Open("a"), r.sourceCount(source); total != 1 || open != 1 || n != 1 {
			t.Errorf("%s: OpenTotal = %d, Open(a) = %d, source count = %d after the refusal, want 1 each",
				tc.name, total, open, n)
		}
	}
	if n := len(rec.Calls()); n != calls {
		t.Errorf("the refusals made %d recorder calls, want 0", n-calls)
	}
}

func TestRegistryReleaseRacingCloseAll(t *testing.T) {
	for round := 0; round < 20; round++ {
		r, _, _ := newTestRegistry(t)
		const n = 200
		var stops [n]atomic.Int32
		entries := make([]*Entry, n)
		for i := range entries {
			a := ask("a", fmt.Sprintf("192.0.2.10:%d", 1000+i))
			a.Close = func() { stops[i].Add(1) }
			entries[i] = admit(t, r, a)
		}
		var wg sync.WaitGroup
		closed := make(chan int, 1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			closed <- r.CloseAll(0)
		}()
		for _, e := range entries {
			wg.Add(1)
			go func() {
				defer wg.Done()
				e.Release()
			}()
		}
		wg.Wait()
		total := 0
		for i := range stops {
			c := int(stops[i].Load())
			if c > 1 {
				t.Fatalf("round %d: the close function of connection %d ran %d times", round, i, c)
			}
			total += c
		}
		if got := <-closed; got != total {
			t.Fatalf("round %d: CloseAll reports %d closes, the close functions ran %d times", round, got, total)
		}
		if open, listed := r.OpenTotal(), len(r.Conns()); open != 0 || listed != 0 {
			t.Fatalf("round %d: OpenTotal = %d, %d listed after every release, want 0", round, open, listed)
		}
	}
}

// 20,000 connections over 10 s are 500 microseconds apart, below the 1 ms
// floor of the ticker: the floor must not stretch the spread.
func TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread(t *testing.T) {
	const n, spread = 20000, 10 * time.Second
	r, _, clock := newTestRegistry(t)
	log := &closeLog{clock: clock}
	log.fill(t, r, n)
	done := startCloseAll(r, spread)
	if d := awaitArmed(t, clock); d != closeStepFloor {
		t.Errorf("ticker armed for %v, want %v", d, closeStepFloor)
	}
	log.next(t, 1)

	// Half of the spread: the connections due by then are closed, no more.
	clock.Advance(spread / 2)
	half := log.next(t, n/2)
	clock.Advance(spread / 2)
	rest := log.next(t, n/2-1)
	if got := closedCount(t, done); got != n {
		t.Errorf("CloseAll closed %d connections, want %d", got, n)
	}
	for _, e := range append(half, rest...) {
		due := dueAt(spread, e.conn, n)
		if e.at < due || e.at > spread || (e.conn <= n/2) != (e.at == spread/2) {
			t.Fatalf("connection %d closed at %v, due at %v: want it at the first step at or after its due time", e.conn, e.at, due)
		}
	}
	if now := clock.Now().Sub(log.start); now != spread {
		t.Errorf("CloseAll finished at %v, want %v", now, spread)
	}
}

// A listener that a reload removed keeps its connections_open series until its
// count reaches 0, then the series goes; a name that returns gets it back
// (design 7, WO-14 carried item).
func TestSetListenersForgetsTheGaugeOfARemovedListenerAtZero(t *testing.T) {
	r, rec, _ := newTestRegistry(t)
	e1 := admit(t, r, ask("old", "192.0.2.1:4000"))
	e2 := admit(t, r, ask("old", "192.0.2.2:4000"))
	idle := admit(t, r, ask("idle", "192.0.2.3:4000"))
	idle.Release() // idle is at 0 and stays in the configuration
	r.SetListeners([]model.ListenerName{"idle", "kept"})
	if got := openGauge(t, rec, "old"); got != 2 {
		t.Fatalf("connections_open of a removed listener with 2 open = %v, want 2 until it reaches 0", got)
	}
	e1.Release()
	if got := openGauge(t, rec, "old"); got != 1 {
		t.Fatalf("connections_open after one end = %v, want 1", got)
	}
	e2.Release()
	if _, ok := rec.Gauge(model.GaugeConnectionsOpen, "old"); ok {
		t.Errorf("the series of the removed listener is still there at 0")
	}
	if got := openGauge(t, rec, "idle"); got != 0 {
		t.Errorf("connections_open of a kept listener at 0 = %v, want the series at 0", got)
	}
	// A removed listener that is already at 0 loses its series at the reload.
	gone := admit(t, r, ask("gone", "192.0.2.4:4000"))
	gone.Release()
	r.SetListeners([]model.ListenerName{"idle", "kept"})
	if _, ok := rec.Gauge(model.GaugeConnectionsOpen, "gone"); ok {
		t.Errorf("the series of a removed listener that was at 0 stays")
	}
	// The name returns: it counts and publishes again.
	r.SetListeners([]model.ListenerName{"idle", "old"})
	admit(t, r, ask("old", "192.0.2.5:4000"))
	if got := openGauge(t, rec, "old"); got != 1 {
		t.Errorf("connections_open of a returned listener = %v, want 1", got)
	}
	noViolations(t, rec)
}

// The spread has nothing to wait for once the last connection has ended on its
// own: CloseAll returns with no advance of the clock.
func TestRegistryCloseAllEndsAtOnceWhenNoConnectionIsLeft(t *testing.T) {
	r, _, clock := newTestRegistry(t)
	log := &closeLog{clock: clock}
	entries := log.fill(t, r, 2)
	done := startCloseAll(r, 5*time.Minute)
	awaitArmed(t, clock)
	log.next(t, 1)
	// CloseAll waits: it has asked for the signal that the last release gives.
	waiting := func() bool {
		r.waitMu.Lock()
		defer r.waitMu.Unlock()
		return r.idle != nil
	}
	for end := time.Now().Add(testkit.Wait); !waiting(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("CloseAll did not wait for its connections within %v", testkit.Wait)
		}
	}
	entries[0].Release()
	entries[1].Release() // ends by itself before its turn at 150 s
	if n := closedCount(t, done); n != 1 {
		t.Errorf("CloseAll closed %d connections, want 1", n)
	}
}
