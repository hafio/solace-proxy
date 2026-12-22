package main

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// startSNI runs sni-listen on a test listener and waits until it listens.
func startSNI(t *testing.T, h *harness, extra ...string) (addr string, stop func() int) {
	t.Helper()
	l := testkit.Listen(t)
	h.env.listen = listenerFor(l)
	stop = goRun(h, append([]string{"sni-listen", "-bind", "127.0.0.1:55443"}, extra...)...)
	waitFor(t, h.stdout, "listening on")
	return testkit.Addr(l), stop
}

// hello sends a TLS ClientHello with the given name and protocols, then
// reads until the listener closes the connection.
func hello(t *testing.T, addr, name string, protos ...string) {
	t.Helper()
	c := testkit.Dial(t, addr, testkit.Wait)
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(testkit.Wait))
	// #nosec G402 -- a test client; the listener has no certificate to check
	conf := &tls.Config{ServerName: name, NextProtos: protos, InsecureSkipVerify: true}
	// The listener ends the handshake after reading the ClientHello.
	_ = tls.Client(c, conf).Handshake()
}

func TestSNIListenPrintsNameAndALPN(t *testing.T) {
	h := newHarness(t, 1)
	addr, stop := startSNI(t, h)
	hello(t, addr, "vpn1.lab.test", "h2", "http/1.1")
	waitFor(t, h.stdout, `sni="vpn1.lab.test" alpn=["h2","http/1.1"]`)
	hello(t, addr, "")
	waitFor(t, h.stdout, "no SNI alpn=[]")
	if code := stop(); code != 0 {
		t.Errorf("exit %d, stderr %q", code, h.stderr.String())
	}
}

func TestSNIListenNotTLSAndNoHello(t *testing.T) {
	h := newHarness(t, 1)
	addr, stop := startSNI(t, h)
	c := testkit.Dial(t, addr, testkit.Wait)
	_, _ = io.WriteString(c, "GET / HTTP/1.1\r\nHost: x.test\r\n\r\n")
	waitFor(t, h.stdout, "not TLS")
	_ = c.Close()
	c2 := testkit.Dial(t, addr, testkit.Wait)
	_ = c2.Close()
	waitFor(t, h.stdout, "no ClientHello")
	if code := stop(); code != 0 {
		t.Errorf("exit %d", code)
	}
}

func TestSNIListenReset(t *testing.T) {
	h := newHarness(t, 1)
	addr, stop := startSNI(t, h, "-reset")
	// On loopback the reset can arrive before the dial has returned.
	c, err := net.DialTimeout("tcp", addr, testkit.Wait)
	if err == nil {
		t.Cleanup(func() { _ = c.Close() })
		err = testkit.ExpectClosed(t, c, testkit.Wait)
	}
	if !proxy.IsReset(err) {
		t.Errorf("the connection ended with %v, want a reset", err)
	}
	waitFor(t, h.stdout, "reset")
	if code := stop(); code != 0 {
		t.Errorf("exit %d", code)
	}
}

func TestSNIListenDump(t *testing.T) {
	h := newHarness(t, 1)
	dump := filepath.Join(h.dir, "fixtures")
	addr, stop := startSNI(t, h, "-dump", dump, "-label", "jcsmp")
	hello(t, addr, "vpn1.lab.test", "h2")
	waitFor(t, h.stdout, "dumped")
	data, err := os.ReadFile(filepath.Join(dump, "jcsmp-1.clienthello"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 5 || data[0] != 0x16 || len(data) != 5+int(data[3])<<8+int(data[4]) {
		t.Errorf("dump is not one TLS record: %d bytes, header % x", len(data), data[:min(5, len(data))])
	}
	if !strings.Contains(string(data), "vpn1.lab.test") {
		t.Error("the dump does not hold the .test name")
	}
	// A real-looking host name is refused and nothing is written.
	hello(t, addr, "broker.example.com", "h2")
	waitFor(t, h.stdout, "dump refused")
	hello(t, addr, "", "h2")
	waitFor(t, h.stdout, "jcsmp-2.clienthello")
	if m := files(t, dump, "*.clienthello"); len(m) != 2 {
		t.Errorf("fixtures = %v, want the .test one and the no-SNI one", m)
	}
	if code := stop(); code != 0 {
		t.Errorf("exit %d", code)
	}
}

func TestSNIListenDumpWriteFailure(t *testing.T) {
	h := newHarness(t, 1)
	dump := filepath.Join(h.dir, "fixtures")
	addr, stop := startSNI(t, h, "-dump", dump, "-label", "jcsmp")
	if err := os.RemoveAll(dump); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dump, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	hello(t, addr, "vpn1.lab.test")
	waitFor(t, h.stdout, "dump failed")
	_ = stop()
}

func TestSNIListenFlagErrors(t *testing.T) {
	file := writeTestFile(t, t.TempDir(), "a-file", "x")
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no bind", nil, 2, "-bind is required"},
		{"low port", []string{"-bind", "0.0.0.0:80"}, 2, "1024"},
		{"host name bind", []string{"-bind", "localhost:55443"}, 2, "-bind"},
		{"dump without label", []string{"-bind", "127.0.0.1:55443", "-dump", "/var/lab/hello"}, 2, "go together"},
		{"label without dump", []string{"-bind", "127.0.0.1:55443", "-label", "jcsmp"}, 2, "go together"},
		{"relative dump", []string{"-bind", "127.0.0.1:55443", "-dump", "hello", "-label", "jcsmp"}, 2, "-dump"},
		{"bad label", []string{"-bind", "127.0.0.1:55443", "-dump", "/var/lab/hello", "-label", "a;b"}, 2, "-label"},
		{"dump directory under a file", []string{"-bind", "127.0.0.1:55443", "-dump", file + "/sub", "-label", "jcsmp"}, 1, "create the dump directory"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, _, stderr := newTestEnv()
			if code := run(t.Context(), append([]string{"sni-listen"}, tc.args...), e); code != tc.code || !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("exit %d, stderr %q; want exit %d with %q", code, stderr.String(), tc.code, tc.want)
			}
		})
	}
}

func TestSNIListenListenAndAcceptErrors(t *testing.T) {
	e, _, stderr := newTestEnv()
	e.listen = func(string, string) (net.Listener, error) { return nil, io.ErrClosedPipe }
	if code := run(t.Context(), []string{"sni-listen", "-bind", "127.0.0.1:55443"}, e); code != 1 || !strings.Contains(stderr.String(), "listen on 127.0.0.1:55443") {
		t.Errorf("listen error: exit %d, stderr %q", code, stderr.String())
	}
	e, _, stderr = newTestEnv()
	e.listen = listenerFor(failingListener{})
	if code := run(t.Context(), []string{"sni-listen", "-bind", "127.0.0.1:55443"}, e); code != 1 || !strings.Contains(stderr.String(), "accept failed") {
		t.Errorf("accept error: exit %d, stderr %q", code, stderr.String())
	}
}

func TestFirstRecord(t *testing.T) {
	rec := []byte{0x16, 3, 1, 0, 2, 'a', 'b', 'x', 'y'}
	if got := firstRecord(rec); len(got) != 7 {
		t.Errorf("record cut to %d bytes, want 7", len(got))
	}
	if got := firstRecord(rec[:6]); len(got) != 6 {
		t.Errorf("a short buffer must come back whole, got %d", len(got))
	}
	if got := firstRecord(rec[:3]); len(got) != 3 {
		t.Errorf("a header-less buffer must come back whole, got %d", len(got))
	}
}

func TestRecConnKeepsAtMostMaxHello(t *testing.T) {
	client, server := testkit.Pair(t)
	rc := &recConn{Conn: server}
	go func() { _, _ = client.Write(make([]byte, maxHello+100)) }()
	got := 0
	buf := make([]byte, 4096)
	for got < maxHello+100 {
		n, err := rc.Read(buf)
		got += n
		if err != nil {
			t.Fatal(err)
		}
	}
	if rc.buf.Len() != maxHello {
		t.Errorf("kept %d bytes, want %d", rc.buf.Len(), maxHello)
	}
}

// lateListener hands out one connection only after it was closed, as a
// connection accepted in the instant of a shutdown would be.
type lateListener struct {
	closed chan struct{}
	once   sync.Once
	conn   net.Conn
	calls  int
}

func (l *lateListener) Accept() (net.Conn, error) {
	l.calls++
	if l.calls == 1 {
		<-l.closed
		return l.conn, nil
	}
	return nil, errors.New("listener closed for the test")
}

func (l *lateListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (*lateListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 55443} }

func TestServeClosesConnectionAcceptedAtShutdown(t *testing.T) {
	client, server := net.Pipe()
	l := &lateListener{closed: make(chan struct{}), conn: server}
	stdout := &syncBuf{}
	e := defaultEnv(stdout, io.Discard)
	e.listen = listenerFor(l)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan int, 1)
	go func() { done <- run(ctx, []string{"sni-listen", "-bind", "127.0.0.1:55443"}, e) }()
	for !strings.Contains(stdout.String(), "listening on") {
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("exit %d", code)
		}
	case <-time.After(testkit.Wait):
		t.Fatal("the mode did not return")
	}
	expectPipeClosed(t, client)
}

func TestSNIListenDumpNeverOverwrites(t *testing.T) {
	h := newHarness(t, 1)
	dump := filepath.Join(h.dir, "fixtures")
	if err := os.MkdirAll(dump, 0o700); err != nil {
		t.Fatal(err)
	}
	planted := filepath.Join(dump, "jcsmp-1.clienthello")
	if err := os.WriteFile(planted, []byte("a fixture of an earlier run"), 0o600); err != nil {
		t.Fatal(err)
	}
	addr, stop := startSNI(t, h, "-dump", dump, "-label", "jcsmp")
	hello(t, addr, "vpn1.lab.test", "h2")
	waitFor(t, h.stdout, "dumped")
	if got, err := os.ReadFile(planted); err != nil || string(got) != "a fixture of an earlier run" {
		t.Errorf("the earlier fixture was changed: %q, %v", got, err)
	}
	data, err := os.ReadFile(filepath.Join(dump, "jcsmp-2.clienthello"))
	if err != nil || len(data) < 5 || data[0] != 0x16 {
		t.Errorf("jcsmp-2.clienthello: %d bytes, %v", len(data), err)
	}
	_ = stop()
}

// secondAcceptFails hands out one connection, then fails its Accept.
type secondAcceptFails struct {
	conn  net.Conn
	calls int
}

func (l *secondAcceptFails) Accept() (net.Conn, error) {
	if l.calls++; l.calls == 1 {
		return l.conn, nil
	}
	return nil, errors.New("too many open files for the test")
}

func (*secondAcceptFails) Close() error { return nil }

func (*secondAcceptFails) Addr() net.Addr { return tcpAddr("127.0.0.1:55443") }

func TestServeFailedAcceptEndsTheHandlers(t *testing.T) {
	client, server := net.Pipe()
	defer func() { _ = client.Close() }()
	done := make(chan error, 1)
	go func() {
		// The handler waits for something that never comes, as a relay waits
		// for a broker that keeps its side open; only its context ends it.
		done <- serve(t.Context(), &secondAcceptFails{conn: server}, func(ctx context.Context, _ net.Conn) { <-ctx.Done() })
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "accept failed") {
			t.Errorf("error = %v, want the accept failure", err)
		}
	case <-time.After(testkit.Wait):
		t.Fatal("serve waited for a handler after a failed Accept")
	}
}
