package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// fakeDialer records the specs it is given and returns a scripted result.
type fakeDialer struct {
	mu    sync.Mutex
	specs []model.DialSpec
	conn  func(model.DialSpec) (net.Conn, error)
}

func (d *fakeDialer) DialContext(_ context.Context, spec model.DialSpec) (net.Conn, error) {
	d.mu.Lock()
	d.specs = append(d.specs, spec)
	d.mu.Unlock()
	return d.conn(spec)
}

func (d *fakeDialer) dials() []model.DialSpec {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]model.DialSpec(nil), d.specs...)
}

type fakeResolver struct {
	addrs []netip.Addr
	err   error
}

func (r fakeResolver) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return r.addrs, r.err
}

// addrConn is a connection that reports a made-up peer address.
type addrConn struct {
	net.Conn
	remote net.Addr
}

func (a addrConn) RemoteAddr() net.Addr { return a.remote }

func tcpAddr(s string) net.Addr {
	ap := netip.MustParseAddrPort(s)
	return &net.TCPAddr{IP: ap.Addr().AsSlice(), Port: int(ap.Port()), Zone: ap.Addr().Zone()}
}

// newForwarder returns a forwarder on a fake env whose dialer hands out one
// end of a pipe (the other end is returned).
func newForwarder(t *testing.T, transparent bool, addrs ...string) (*forwarder, *fakeDialer, *syncBuf, chan net.Conn) {
	t.Helper()
	e, _, _ := newTestEnv()
	out := &syncBuf{}
	e.out = &output{w: out}
	ends := make(chan net.Conn, 4)
	d := &fakeDialer{conn: func(model.DialSpec) (net.Conn, error) {
		near, far := net.Pipe()
		ends <- far
		return near, nil
	}}
	e.dialer = d
	var list []netip.Addr
	for _, a := range addrs {
		list = append(list, netip.MustParseAddr(a))
	}
	e.resolver = fakeResolver{addrs: list}
	f := &forwarder{e: e, host: "broker.lab.test", port: 55443, transparent: transparent}
	if transparent {
		f.control = newTransparentControl(testOpts, (&recordSetter{}).set, false)
	}
	return f, d, out, ends
}

func TestForwardEndToEnd(t *testing.T) {
	backend := testkit.Listen(t)
	serveConns(t, backend, func(c net.Conn) { _, _ = io.Copy(c, c) })
	h := newHarness(t, 1)
	front := testkit.Listen(t)
	h.env.listen = listenerFor(front)
	h.env.resolver = fakeResolver{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}
	h.env.dialer = &fakeDialer{conn: func(model.DialSpec) (net.Conn, error) { return net.Dial("tcp", backend.Addr().String()) }}
	stop := goRun(h, "forward", "-bind", "127.0.0.1:55443", "-to", "broker.lab.test:55443")
	waitFor(t, h.stdout, "listening on")
	c := testkit.Dial(t, testkit.Addr(front), testkit.Wait)
	_, _ = io.WriteString(c, "ping")
	if got := testkit.ReadFull(t, c, 4, testkit.Wait); string(got) != "ping" {
		t.Errorf("echo = %q", got)
	}
	waitFor(t, h.stdout, "upstream-local=")
	_ = c.Close()
	if code := stop(); code != 0 {
		t.Errorf("exit %d, stderr %q", code, h.stderr.String())
	}
}

func TestForwardPlainDialsWithoutSourceOrHook(t *testing.T) {
	f, d, out, ends := newForwarder(t, false, "192.0.2.50")
	client, near := net.Pipe()
	done := make(chan struct{})
	go func() { f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr("192.0.2.7:40000")}); close(done) }()
	far := <-ends
	_ = far.Close()
	_ = client.Close()
	<-done
	specs := d.dials()
	if len(specs) != 1 || specs[0].LocalIP.IsValid() || specs[0].Control != nil || specs[0].Addr.String() != "192.0.2.50:55443" {
		t.Errorf("specs = %+v", specs)
	}
	if !strings.Contains(out.String(), "client=192.0.2.7:40000 upstream-local=") {
		t.Errorf("output = %q", out.String())
	}
}

func TestForwardTransparentSourceAndFamilyFilter(t *testing.T) {
	tests := []struct {
		name   string
		client string
		addrs  []string
		local  string
		upstr  string
	}{
		{"ipv4 client", "192.0.2.7:40000", []string{"2001:db8::9", "192.0.2.50"}, "192.0.2.7", "192.0.2.50:55443"},
		{"ipv6 client", "[2001:db8::7]:40000", []string{"192.0.2.50", "2001:db8::9"}, "2001:db8::7", "[2001:db8::9]:55443"},
		{"mapped client is unmapped", "[::ffff:192.0.2.7]:40000", []string{"2001:db8::9", "192.0.2.50"}, "192.0.2.7", "192.0.2.50:55443"},
		{"zone dropped", "[2001:db8::7%eth0]:40000", []string{"2001:db8::9"}, "2001:db8::7", "[2001:db8::9]:55443"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, d, out, ends := newForwarder(t, true, tc.addrs...)
			client, near := net.Pipe()
			done := make(chan struct{})
			go func() { f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr(tc.client)}); close(done) }()
			far := <-ends
			_ = far.Close()
			_ = client.Close()
			<-done
			specs := d.dials()
			if len(specs) != 1 || specs[0].LocalIP.String() != tc.local || specs[0].Addr.String() != tc.upstr || specs[0].Control == nil {
				t.Errorf("specs = %+v, want local %s upstream %s", specs, tc.local, tc.upstr)
			}
			if specs[0].LocalIP.Zone() != "" {
				t.Errorf("the zone was kept: %v", specs[0].LocalIP)
			}
			if !strings.Contains(out.String(), "upstream-local=") {
				t.Errorf("output = %q", out.String())
			}
		})
	}
}

func TestForwardTransparentRefusesBeforeAnyDial(t *testing.T) {
	tests := []struct {
		name   string
		client string
		addrs  []string
		want   string
	}{
		{"ipv4 loopback", "127.0.0.1:40000", []string{"192.0.2.50"}, "source-not-routable"},
		{"ipv6 loopback", "[::1]:40000", []string{"2001:db8::9"}, "source-not-routable"},
		{"mapped loopback", "[::ffff:127.0.0.1]:40000", []string{"192.0.2.50"}, "source-not-routable"},
		{"ipv4 link-local", "169.254.1.1:40000", []string{"192.0.2.50"}, "source-not-routable"},
		{"ipv6 link-local with zone", "[fe80::1%eth0]:40000", []string{"2001:db8::9"}, "source-not-routable"},
		{"ipv6 client, ipv4 broker", "[2001:db8::7]:40000", []string{"192.0.2.50"}, "no-address-family"},
		{"ipv4 client, ipv6 broker", "192.0.2.7:40000", []string{"2001:db8::9"}, "no-address-family"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, d, out, _ := newForwarder(t, true, tc.addrs...)
			client, near := net.Pipe()
			f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr(tc.client)})
			if got := d.dials(); len(got) != 0 {
				t.Errorf("a dial was made: %+v", got)
			}
			if !strings.Contains(out.String(), tc.want) {
				t.Errorf("output = %q, want %q", out.String(), tc.want)
			}
			expectPipeClosed(t, client) // the client connection was closed
		})
	}
}

func TestForwardDialFailureShowsErrno(t *testing.T) {
	f, d, out, _ := newForwarder(t, true, "192.0.2.50")
	d.conn = func(model.DialSpec) (net.Conn, error) {
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("setsockopt", syscall.EPERM)}
	}
	client, near := net.Pipe()
	f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr("192.0.2.7:40000")})
	want := "errno=" + strconv.Itoa(int(syscall.EPERM))
	if !strings.Contains(out.String(), "dial failed") || !strings.Contains(out.String(), want) {
		t.Errorf("output = %q, want the errno %s", out.String(), want)
	}
	expectPipeClosed(t, client)
	if len(d.dials()) != 1 {
		t.Errorf("dials = %d: no fallback is allowed", len(d.dials()))
	}
}

func TestForwardTriesNextAddress(t *testing.T) {
	f, d, out, ends := newForwarder(t, false, "192.0.2.50", "192.0.2.51")
	calls := 0
	d.conn = func(model.DialSpec) (net.Conn, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("first address down for the test")
		}
		near, far := net.Pipe()
		ends <- far
		return near, nil
	}
	client, near := net.Pipe()
	done := make(chan struct{})
	go func() { f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr("192.0.2.7:40000")}); close(done) }()
	far := <-ends
	_ = far.Close()
	_ = client.Close()
	<-done
	if specs := d.dials(); calls != 2 || len(specs) != 2 || specs[1].Addr.String() != "192.0.2.51:55443" {
		t.Errorf("calls %d, specs %+v, output %q", calls, specs, out.String())
	}
	if got := errnoText(errors.New("plain")); got != "errno=none" {
		t.Errorf("errnoText = %q", got)
	}
}

func TestForwardUpstreamLookup(t *testing.T) {
	f, _, out, _ := newForwarder(t, false)
	f.e.resolver = fakeResolver{err: errors.New("no such host for the test")}
	client, near := net.Pipe()
	f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr("192.0.2.7:40000")})
	if !strings.Contains(out.String(), "no upstream address") || !strings.Contains(out.String(), "look up broker.lab.test") {
		t.Errorf("output = %q", out.String())
	}
	expectPipeClosed(t, client)
	f.e.resolver = fakeResolver{}
	client, near = net.Pipe()
	f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr("192.0.2.7:40000")})
	if !strings.Contains(out.String(), "no address") {
		t.Errorf("output = %q", out.String())
	}
	expectPipeClosed(t, client)
	// An IP literal needs no lookup.
	f.host = "192.0.2.77"
	got, err := f.upstream(t.Context())
	if err != nil || len(got) != 1 || got[0].String() != "192.0.2.77" {
		t.Errorf("upstream = %v, %v", got, err)
	}
}

func TestForwardFlagErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"nothing", nil, 2, "-bind and -to are required"},
		{"no to", []string{"-bind", "127.0.0.1:55443"}, 2, "-bind and -to are required"},
		{"low bind port", []string{"-bind", "127.0.0.1:80", "-to", "a.lab.test:1"}, 2, "1024"},
		{"to without port", []string{"-bind", "127.0.0.1:55443", "-to", "a.lab.test"}, 2, "is not HOST:PORT"},
		{"to with bad host", []string{"-bind", "127.0.0.1:55443", "-to", "a;b:55443"}, 2, "-to.host"},
		{"to with port zero", []string{"-bind", "127.0.0.1:55443", "-to", "a.lab.test:0"}, 2, "-to.port"},
		{"to with port too high", []string{"-bind", "127.0.0.1:55443", "-to", "a.lab.test:70000"}, 2, "-to.port"},
		{"skip without transparent", []string{"-bind", "127.0.0.1:55443", "-to", "a.lab.test:1", "-skip-option"}, 2, "needs -transparent"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, _, stderr := newTestEnv()
			if code := run(t.Context(), append([]string{"forward"}, tc.args...), e); code != tc.code || !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("exit %d, stderr %q; want exit %d with %q", code, stderr.String(), tc.code, tc.want)
			}
		})
	}
}

func TestForwardTransparentSetupAndListenErrors(t *testing.T) {
	base := []string{"forward", "-bind", "127.0.0.1:55443", "-to", "[2001:db8::9]:55443", "-transparent"}
	e, _, stderr := newTestEnv()
	e.transparent = func() (transparentOptions, optionSetter, error) {
		return transparentOptions{}, nil, errors.New("-transparent is not supported here for the test")
	}
	if code := run(t.Context(), base, e); code != 2 || !strings.Contains(stderr.String(), "not supported here") {
		t.Errorf("unsupported: exit %d, stderr %q", code, stderr.String())
	}
	e, _, stderr = newTestEnv()
	e.transparent = func() (transparentOptions, optionSetter, error) {
		return testOpts, (&recordSetter{}).set, nil
	}
	e.listen = func(string, string) (net.Listener, error) { return nil, io.ErrClosedPipe }
	if code := run(t.Context(), append(base, "-skip-option"), e); code != 1 || !strings.Contains(stderr.String(), "listen on 127.0.0.1:55443") {
		t.Errorf("listen error: exit %d, stderr %q", code, stderr.String())
	}
}

func TestForwardTransparentPeerNotIPAndPort(t *testing.T) {
	f, d, out, _ := newForwarder(t, true, "192.0.2.50")
	client, near := net.Pipe()
	f.handle(t.Context(), addrConn{Conn: near, remote: &net.UnixAddr{Name: "not-an-ip", Net: "unix"}})
	if got := d.dials(); len(got) != 0 {
		t.Errorf("a dial was made: %+v", got)
	}
	if !strings.Contains(out.String(), "source-not-routable") || !strings.Contains(out.String(), "is not an IP address and port") {
		t.Errorf("output = %q", out.String())
	}
	expectPipeClosed(t, client)
}

// oneConnListener hands out one connection and then blocks until it is
// closed.
type oneConnListener struct {
	conns  chan net.Conn
	closed chan struct{}
	once   sync.Once
}

func newOneConnListener(c net.Conn) *oneConnListener {
	l := &oneConnListener{conns: make(chan net.Conn, 1), closed: make(chan struct{})}
	l.conns <- c
	return l
}

func (l *oneConnListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *oneConnListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (*oneConnListener) Addr() net.Addr { return tcpAddr("127.0.0.1:55443") }

func TestForwardFlagsReachTheHook(t *testing.T) {
	for _, skip := range []bool{false, true} {
		name := "transparent"
		if skip {
			name = "skip-option"
		}
		t.Run(name, func(t *testing.T) {
			rec := &recordSetter{}
			stdout := &syncBuf{}
			e := defaultEnv(stdout, io.Discard)
			e.transparent = func() (transparentOptions, optionSetter, error) { return testOpts, rec.set, nil }
			clientEnd, near := net.Pipe()
			defer func() { _ = clientEnd.Close() }()
			e.listen = listenerFor(newOneConnListener(addrConn{Conn: near, remote: tcpAddr("192.0.2.7:40000")}))
			ends := make(chan net.Conn, 1)
			d := &fakeDialer{conn: func(spec model.DialSpec) (net.Conn, error) {
				// What the real dialer does: run the hook on the socket before the connect.
				if err := spec.Control("tcp4", spec.Addr.String(), fakeRaw{fd: 7}); err != nil {
					return nil, err
				}
				up, far := net.Pipe()
				ends <- far
				return up, nil
			}}
			e.dialer = d
			args := []string{"forward", "-bind", "127.0.0.1:55443", "-to", "192.0.2.50:55443", "-transparent"}
			if skip {
				args = append(args, "-skip-option")
			}
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan int, 1)
			go func() { done <- run(ctx, args, e) }()
			waitFor(t, stdout, "upstream-local=")
			cancel()
			select {
			case code := <-done:
				if code != 0 {
					t.Errorf("exit %d", code)
				}
			case <-time.After(testkit.Wait):
				t.Fatal("forward did not stop")
			}
			if specs := d.dials(); len(specs) != 1 || specs[0].LocalIP.String() != "192.0.2.7" {
				t.Errorf("specs = %+v, want one dial from 192.0.2.7", specs)
			}
			wantCalls := []optCall{{7, 100, 102, 1}, {7, 100, 104, 1}}
			if skip {
				wantCalls = nil
			}
			if !reflect.DeepEqual(rec.calls, wantCalls) {
				t.Errorf("options set = %+v, want %+v", rec.calls, wantCalls)
			}
		})
	}
}

// countingResolver counts the lookups it is asked for and fails them.
type countingResolver struct{ calls int }

func (r *countingResolver) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	r.calls++
	return nil, errors.New("lookup fails for the test")
}

func TestForwardTransparentChecksTheClientBeforeLookingUp(t *testing.T) {
	f, d, out, _ := newForwarder(t, true)
	res := &countingResolver{}
	f.e.resolver = res
	client, near := net.Pipe()
	f.handle(t.Context(), addrConn{Conn: near, remote: tcpAddr("127.0.0.1:40000")})
	if res.calls != 0 || len(d.dials()) != 0 {
		t.Errorf("lookups %d, dials %d: a loopback client must be closed before either", res.calls, len(d.dials()))
	}
	if !strings.Contains(out.String(), "source-not-routable") || strings.Contains(out.String(), "no upstream address") {
		t.Errorf("output = %q", out.String())
	}
	expectPipeClosed(t, client)
}
