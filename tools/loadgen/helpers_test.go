package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/proxy"
)

// stateWait is how long a test waits for a state before it gives up. It is
// generous on purpose: no test asserts that something was fast.
const stateWait = 2 * time.Minute

// events records the notify hook and lets a test wait for a total.
type events struct {
	mu      sync.Mutex
	seen    map[string]int64 // the highest number heard per event
	changed chan struct{}
}

func newEvents() *events { return &events{seen: map[string]int64{}, changed: make(chan struct{})} }

func (ev *events) note(name string, n int64) {
	ev.mu.Lock()
	defer ev.mu.Unlock()
	if n > ev.seen[name] {
		ev.seen[name] = n
		close(ev.changed)
		ev.changed = make(chan struct{})
	}
}

// reached reports whether the event got to n, and a channel that closes at
// the next change.
func (ev *events) reached(name string, n int64) (bool, <-chan struct{}) {
	ev.mu.Lock()
	defer ev.mu.Unlock()
	return ev.seen[name] >= n, ev.changed
}

func (ev *events) wait(t *testing.T, name string, n int64) {
	t.Helper()
	ev.drive(t, name, n, func() {})
}

// drive waits like wait and calls step again and again meanwhile, for a test
// that moves a fake clock until the state is there.
func (ev *events) drive(t *testing.T, name string, n int64, step func()) {
	t.Helper()
	deadline := time.After(stateWait)
	for {
		ok, changed := ev.reached(name, n)
		if ok {
			return
		}
		step()
		select {
		case <-changed:
		case <-time.After(10 * time.Millisecond):
		case <-deadline:
			t.Fatalf("event %q did not reach %d", name, n)
		}
	}
}

// serve listens on a loopback port and gives every connection to handle,
// which owns it. Everything is closed when the test ends.
func serve(t *testing.T, handle func(c *net.TCPConn)) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var (
		mu    sync.Mutex
		conns []net.Conn
		wg    sync.WaitGroup
		done  bool
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			if done {
				mu.Unlock()
				_ = c.Close()
				return
			}
			conns = append(conns, c)
			wg.Add(1)
			mu.Unlock()
			go func() {
				defer wg.Done()
				handle(c.(*net.TCPConn))
			}()
		}
	}()
	t.Cleanup(func() {
		_ = l.Close()
		mu.Lock()
		done = true
		for _, c := range conns {
			_ = c.Close()
		}
		mu.Unlock()
		wg.Wait()
	})
	return l.Addr().String()
}

// waitFor polls until cond holds; for a state that no event reports.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.After(stateWait)
	for !cond() {
		select {
		case <-time.After(time.Millisecond):
		case <-deadline:
			t.Fatalf("%s: not reached", what)
		}
	}
}

// endings echoes and reports, per connection, how the client ended it:
// "reset", "eof" or "other".
func endings(t *testing.T) (string, <-chan string) {
	t.Helper()
	ended := make(chan string, 1000)
	addr := serve(t, func(c *net.TCPConn) {
		buf := make([]byte, 4096)
		for {
			n, err := c.Read(buf)
			if n > 0 {
				// A reset that the write meets is gone for the next read.
				if _, werr := c.Write(buf[:n]); err == nil {
					err = werr
				}
			}
			if err == nil {
				continue
			}
			how := "other"
			switch {
			case proxy.IsReset(err):
				how = "reset"
			case errors.Is(err, io.EOF):
				how = "eof"
			}
			ended <- how
			_ = c.Close()
			return
		}
	})
	return addr, ended
}

// wantEndings takes n endings and checks that each matches the close mode.
func wantEndings(t *testing.T, ended <-chan string, n int, mode string) {
	t.Helper()
	want := "eof"
	if mode == closeReset {
		want = "reset"
	}
	got := map[string]int{}
	for range n {
		select {
		case how := <-ended:
			got[how]++
		case <-time.After(stateWait):
			t.Fatalf("endings %v, want %d", got, n)
		}
	}
	if got[want] != n {
		t.Fatalf("endings %v, want %d times %s", got, n, want)
	}
}

// readCalls reports every call of Read, so that a test knows that the reader
// is waiting for data.
type readCalls struct {
	tcpConn
	calls chan struct{}
}

func (r *readCalls) Read(b []byte) (int, error) {
	select {
	case r.calls <- struct{}{}:
	default:
	}
	return r.tcpConn.Read(b)
}

// echoAll writes back what it reads until the far side ends.
func echoAll(c *net.TCPConn) {
	_, _ = io.Copy(c, c)
	_ = c.Close()
}

// reset drops a connection abortively, as the proxy refuses (H23).
func reset(c *net.TCPConn) {
	_ = c.SetLinger(0)
	_ = c.Close()
}

// backend starts a fake broker backend and returns its address.
func backend(t *testing.T, mode fakebroker.BackendMode, name string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	b := fakebroker.NewBackend(mode, name)
	b.Start(l)
	t.Cleanup(func() { _ = b.Close() })
	return l.Addr().String()
}

// running is a run in the background.
type running struct {
	out            string
	ev             *events
	cancel         context.CancelFunc
	stdout, stderr *bytes.Buffer
	code           chan int
}

// outDir is a temporary directory whose name passes the path rule of -out;
// t.TempDir puts the subtest name, "#01" included, into the path.
func outDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "loadgen")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	// The temp directory of a Windows runner is a short name (RUNNER~1), which
	// the path rule refuses: the long name of the same directory is used.
	long, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return long
}

// wrapDial changes every connection that dial opens.
func wrapDial(dial dialFunc, wrap func(tcpConn) tcpConn) dialFunc {
	return func(ctx context.Context, source netip.Addr, address string) (tcpConn, error) {
		c, err := dial(ctx, source, address)
		if err != nil {
			return nil, err
		}
		return wrap(c), nil
	}
}

// startRun starts run with -out in a temporary directory added to args.
// change may alter the env first.
func startRun(t *testing.T, change func(*env), args ...string) *running {
	t.Helper()
	r := &running{
		out: filepath.Join(outDir(t), "r"), ev: newEvents(),
		stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}, code: make(chan int, 1),
	}
	e := defaultEnv(r.stdout, r.stderr)
	e.notify = r.ev.note
	if change != nil {
		change(&e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	t.Cleanup(cancel)
	// A duration that no test reaches by itself; a later flag overrides it.
	all := append([]string{"-out", r.out, "-duration", "1h"}, args...)
	go func() { r.code <- run(ctx, all, e) }()
	return r
}

// exit waits for the run to return and checks its exit code.
func (r *running) exit(t *testing.T, want int) {
	t.Helper()
	select {
	case got := <-r.code:
		if got != want {
			t.Fatalf("exit code %d, want %d; stderr: %s", got, want, r.stderr)
		}
	case <-time.After(stateWait):
		t.Fatal("the run did not return")
	}
}

// stop ends the run as SIGINT does and returns its report.
func (r *running) stop(t *testing.T, want int) report {
	t.Helper()
	r.cancel()
	r.exit(t, want)
	return r.report(t)
}

func (r *running) report(t *testing.T) report {
	t.Helper()
	b, err := os.ReadFile(r.out + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var rep report
	if err := json.Unmarshal(b, &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}

// wantCounts checks that exactly the given kinds were counted.
func wantCounts(t *testing.T, got, want map[string]int64) {
	t.Helper()
	for k, n := range got {
		if n != want[k] {
			t.Errorf("%s: counted %d, want %d (all: %v)", k, n, want[k], got)
		}
	}
}
