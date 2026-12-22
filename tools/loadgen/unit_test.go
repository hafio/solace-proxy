package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestEveryConnectErrorKind(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want errKind
	}{
		{os.NewSyscallError("connect", errnoPortExhausted), errPortExhausted},
		{os.NewSyscallError("connect", errnoRefused), errRefused},
		{os.NewSyscallError("connect", errnoReset), errProxyRefused},
		{os.NewSyscallError("socket", syscall.EMFILE), errFDLimit},
		{os.NewSyscallError("socket", syscall.ENFILE), errFDLimit},
		{&net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host"}}, errResolve},
		{os.NewSyscallError("connect", syscall.ENETUNREACH), errUnreachable},
		{os.NewSyscallError("connect", syscall.EHOSTUNREACH), errUnreachable},
		{fmt.Errorf("dial: %w", context.DeadlineExceeded), errConnectTimeout},
		{&net.OpError{Op: "dial", Err: os.ErrDeadlineExceeded}, errConnectTimeout},
		{errors.New("other"), errConnect},
	} {
		if got := classifyConnect(tc.err); got != tc.want {
			t.Errorf("%v: %s, want %s", tc.err, errNames()[got], errNames()[tc.want])
		}
	}
}

func TestEveryEarlyAndLostKind(t *testing.T) {
	read := func(e error) error { return &net.OpError{Op: "read", Err: os.NewSyscallError("read", e)} }
	for _, tc := range []struct {
		err   error
		early errKind
		lost  errKind
	}{
		{read(errnoReset), errProxyRefused, errLostReset},
		{io.EOF, errEarlyClose, errLostEOF},
		{io.ErrUnexpectedEOF, errEarlyClose, errLostEOF},
		{os.ErrDeadlineExceeded, errConfirmTimeout, errLostTimeout},
		{read(syscall.ETIMEDOUT), errConfirmTimeout, errLostTimeout},
		{errors.New("other"), errEarly, errLost},
	} {
		if got := classifyEarly(tc.err); got != tc.early {
			t.Errorf("early %v: %s", tc.err, errNames()[got])
		}
		if got := classifyLost(tc.err); got != tc.lost {
			t.Errorf("lost %v: %s", tc.err, errNames()[got])
		}
	}
	cert := &tls.CertificateVerificationError{Err: errors.New("unknown authority")}
	if got := classifyEarly(cert); got != errTLSCert {
		t.Errorf("certificate: %s", errNames()[got])
	}
	for k, name := range errNames() {
		if name == "" {
			t.Errorf("kind %d has no name", k)
		}
	}
}

func TestEndingPrefersAResetOfTheWriter(t *testing.T) {
	other := errors.New("other")
	for _, tc := range []struct{ read, write, want error }{
		{io.EOF, nil, io.EOF},
		{io.EOF, errnoReset, errnoReset},
		{io.EOF, other, io.EOF},
		{nil, other, other},
	} {
		if got := ending(tc.read, tc.write); got != tc.want {
			t.Errorf("ending(%v, %v) = %v", tc.read, tc.write, got)
		}
	}
}

func TestHistogramBuckets(t *testing.T) {
	for _, us := range []uint64{0, 1, 15, 16, 17, 31, 32, 33, 1000, 123456, 1 << 35} {
		i := bucketOf(us)
		upper := upperOf(i)
		if upper < us || upper > us+us/16 {
			t.Errorf("%d us: bucket %d ends at %d", us, i, upper)
		}
		if i > 0 && upperOf(i-1) >= us {
			t.Errorf("%d us belongs below bucket %d", us, i)
		}
	}
	if bucketOf(1<<36) != nBuckets-1 || bucketOf(1<<62) != nBuckets-1 {
		t.Error("large values do not share the last bucket")
	}
}

func TestHistogramSummary(t *testing.T) {
	var h histogram
	if h.summary() != (latency{}) {
		t.Fatalf("empty: %+v", h.summary())
	}
	for i := 1; i <= 10; i++ {
		h.observe(time.Duration(i) * time.Microsecond)
	}
	got := h.summary()
	want := latency{Count: 10, Min: 0.001, Mean: 0.0055, P50: 0.005, P90: 0.009, P99: 0.01, P999: 0.01, Max: 0.01}
	if got != want {
		t.Fatalf("got %+v", got)
	}
	h.observe(-time.Second) // counted as zero
	h.observe(1000 * time.Hour)
	got = h.summary()
	if got.Min != 0 || got.Max < got.P999 || got.P999 != ms(float64(upperOf(nBuckets-1))) {
		t.Fatalf("got %+v", got)
	}
}

func TestStatsKeepABoundedNodeList(t *testing.T) {
	s := newStats(func(string, int64) {})
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range maxNodes + 3 {
		s.node(fmt.Sprintf("n%d", i), at)
	}
	s.node("n0", at.Add(time.Second))
	if len(s.nodes) != maxNodes || s.otherNodes != 3 || s.nodes["n0"].Connections != 2 ||
		!s.nodes["n0"].Last.After(s.nodes["n0"].First) {
		t.Fatalf("%d nodes, %d others, %+v", len(s.nodes), s.otherNodes, s.nodes["n0"])
	}
	s.connected(time.Millisecond)
	s.connected(time.Millisecond)
	s.open.Add(-2)
	s.connected(time.Millisecond)
	if s.peak.Load() != 2 || s.established.Load() != 3 {
		t.Fatalf("peak %d, established %d", s.peak.Load(), s.established.Load())
	}
}

func TestSlotStop(t *testing.T) {
	s := &slot{}
	if s.stop(stopRequest{}, false) {
		t.Fatal("a slot with no connection was stopped")
	}
	sess := &session{stopC: make(chan stopRequest, 1)}
	s.cur = sess
	sess.stalled.Store(true)
	if s.stop(stopRequest{}, true) {
		t.Fatal("a stalled connection was stopped though skipped")
	}
	if !s.stop(stopRequest{}, false) {
		t.Fatal("not stopped")
	}
	<-sess.stopC // taken, and the connection still closing
	if s.stop(stopRequest{}, false) {
		t.Fatal("a closing connection was stopped a second time")
	}
}

func TestChurnSharesAndPassesOver(t *testing.T) {
	st := newStats(func(string, int64) {})
	o := options{connections: 3, churn: 10000, churnClose: closeReset}
	e := newEngine(o, testkit.NewFakeClock(time.Time{}), nil, nil, st, time.Second)
	// Only the last slot is established: 30000/60000 per tick, so one every
	// second tick, and a tick's share that finds nobody is dropped.
	sess := &session{stopC: make(chan stopRequest, 1)}
	e.slots[2].cur = sess
	owed, cursor := e.churn(0, 0)
	if owed != 30000 || cursor != 0 || st.churned.Load() != 0 {
		t.Fatalf("owed %d, cursor %d, churned %d", owed, cursor, st.churned.Load())
	}
	owed, cursor = e.churn(owed, cursor)
	if owed != 0 || cursor != 0 || st.churned.Load() != 1 {
		t.Fatalf("owed %d, cursor %d, churned %d", owed, cursor, st.churned.Load())
	}
	if req := <-sess.stopC; req.why != endChurn || !req.reset {
		t.Fatalf("request %+v", req)
	}
	if owed, _ = e.churn(30000, cursor); owed != 0 || st.churned.Load() != 1 {
		t.Fatalf("owed %d, churned %d", owed, st.churned.Load())
	}
}

func TestSleepAndGaveUpAtTheEndOfARun(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	st := newStats(func(string, int64) {})
	e := newEngine(options{connections: 1}, clock, nil, nil, st, time.Second)
	done, cancel := context.WithCancel(context.Background())
	if !e.sleep(done, 0) {
		t.Fatal("no pause on a live run")
	}
	cancel()
	if e.sleep(done, 0) || e.sleep(done, time.Hour) {
		t.Fatal("sleep on an ended run")
	}
	if e.gaveUp(done, errRefused, io.EOF) != endRun || st.failed.Load() != 0 {
		t.Fatal("a dial cut by the end of the run was counted")
	}
	if e.gaveUp(context.Background(), errRefused, io.EOF) != endFailed || st.errs[errRefused].Load() != 1 {
		t.Fatal("a failed dial was not counted")
	}
}
