package integration

// The harness of the integration suite (WO-15, design 15): up to four fake
// brokers on loopback addresses and the real app.Run with real sockets, the
// real prober and the real dialer. The control plane (Process.Clock) and the
// fake brokers run on one testkit.FakeClock, the data plane (WallClock) on the
// system clock, so a scenario runs in exact scripted time.
//
// A test starts the harness, brings it from one round tick to the next with
// Step or At, changes the fake brokers in between and connects clients. Every
// helper fails the test itself, with the log and the last /status. Nothing
// here is safe for two goroutines of one test at a time, and the tests of
// this package do not call t.Parallel: SEMPUp and BackendUp bind a port again
// that was free for a moment. `go test ./...` runs other packages at the same
// time, and those bind port 0 on 127.0.0.1: the fake brokers and the app's own
// sockets are kept on loopback addresses of their own.

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/app"
	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/secret"
	"github.com/hafio/solace-proxy/internal/sysinfo"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// The fake brokers answer on the same ports at different loopback addresses,
// because the config has one SEMP port and one backend port for the group.
// None of them is 127.0.0.1: a port that Down or SEMPDown frees must not be
// taken before Up binds it again. ipApp is where the listeners and the admin
// endpoint of the app under test are bound, so that nothing else takes a port
// that must refuse after a listener has closed. A client that dials it has
// another source address than ipA2.
const (
	hostA1 = "a1.example.test"
	hostA2 = "a2.example.test"
	hostB1 = "b1.example.test"
	hostB2 = "b2.example.test"
	ipA1   = "127.0.0.11"
	ipA2   = "127.0.0.12"
	ipB1   = "127.0.0.13"
	ipB2   = "127.0.0.14"
	ipApp  = "127.0.0.15"
)

// nodeIPs is the loopback address of each node name a harness knows.
var nodeIPs = map[string]string{"a1": ipA1, "a2": ipA2, "b1": ipB1, "b2": ipB2}

// The credential file paths that configYAML names.
const (
	usernameFile = "/run/secrets/semp-username"
	passwordFile = "/run/secrets/semp-password"
)

// The placeholders of a config text that the harness fills in: the SEMP port
// and the backend port that all fake brokers share.
const (
	sempPortMark    = "{semp_port}"
	backendPortMark = "{backend_port}"
)

// logBuffer is a log writer that the test reads while the proxy writes.
type logBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// Lines returns the log lines that contain every given part.
func (b *logBuffer) Lines(parts ...string) []string {
	var out []string
	for _, l := range strings.Split(b.String(), "\n") {
		ok := l != ""
		for _, p := range parts {
			ok = ok && strings.Contains(l, p)
		}
		if ok {
			out = append(out, l)
		}
	}
	return out
}

// resolver maps the four node names to their loopback addresses.
type resolver struct{}

func (resolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	switch host {
	case hostA1:
		return []netip.Addr{netip.MustParseAddr(ipA1)}, nil
	case hostA2:
		return []netip.Addr{netip.MustParseAddr(ipA2)}, nil
	case hostB1:
		return []netip.Addr{netip.MustParseAddr(ipB1)}, nil
	case hostB2:
		return []netip.Addr{netip.MustParseAddr(ipB2)}, nil
	}
	return nil, fmt.Errorf("no such host %q in this test", host)
}

// pairedPortTries is how often groupListeners looks for a port that is free on
// every loopback address it needs.
const pairedPortTries = 10

// groupListeners finds a port that is free on every one of the loopback
// addresses and returns one listener per address, in their order. It skips the
// test only when the host does not have one of the addresses (EADDRNOTAVAIL,
// WSAEADDRNOTAVAIL on Windows: proxy.IsPortExhausted matches both);
// a port that is taken on a later address is tried again with a fresh one, and
// the test fails when none is found.
func groupListeners(t *testing.T, ips ...string) []*net.TCPListener {
	t.Helper()
	var last error
	for i := 0; i < pairedPortTries; i++ {
		var got []*net.TCPListener
		port := 0
		var err error
		var ip string
		for _, ip = range ips {
			var l net.Listener
			if l, err = net.Listen("tcp", net.JoinHostPort(ip, strconv.Itoa(port))); err != nil {
				break
			}
			got = append(got, l.(*net.TCPListener))
			port = l.Addr().(*net.TCPAddr).Port
		}
		if err == nil {
			for _, l := range got {
				t.Cleanup(func() { _ = l.Close() })
			}
			return got
		}
		for _, l := range got {
			_ = l.Close()
		}
		if proxy.IsPortExhausted(err) {
			t.Skipf("this host cannot bind %s (%v); the test needs several loopback addresses", ip, err)
		}
		last = err
	}
	t.Fatalf("no port free on all of %v after %d tries: %v", ips, pairedPortTries, last)
	return nil
}

// pairedPort finds a port that is free on the first two loopback addresses and
// returns the two listeners (groupListeners).
func pairedPort(t *testing.T) (*net.TCPListener, *net.TCPListener) {
	t.Helper()
	l := groupListeners(t, ipA1, ipA2)
	return l[0], l[1]
}

// status is the part of /status that the tests read.
type status struct {
	Ready bool `json:"ready"`
	Round struct {
		Number    uint64 `json:"number"`
		Synthetic bool   `json:"synthetic"`
	} `json:"round"`
	Nodes []struct {
		Site         string `json:"site"`
		Name         string `json:"name"`
		Sample       string `json:"sample"`
		Verdict      string `json:"verdict"`
		Suspect      bool   `json:"suspect"`
		BackoffUntil string `json:"backoff_until"`
	} `json:"nodes"`
	Sites []siteStatus `json:"sites"`
	VPNs  []vpnStatus  `json:"vpns"`

	Listeners []struct {
		Name     string `json:"name"`
		Bind     string `json:"bind"`
		Protocol string `json:"protocol"`
		Open     int64  `json:"open"`
		Routes   []struct {
			Route   string `json:"route"`
			Outcome struct {
				State  string `json:"state"`
				Node   string `json:"node"`
				Reason string `json:"reason"`
			} `json:"outcome"`
			Counters struct {
				Connections   uint64 `json:"connections"`
				Refused       uint64 `json:"refused"`
				TargetChanges uint64 `json:"target_changes"`
			} `json:"counters"`
		} `json:"routes"`
	} `json:"listeners"`
}

// siteStatus is one entry of /status sites. Result is resolved, held or
// unresolved.
type siteStatus struct {
	Name         string `json:"name"`
	Result       string `json:"result"`
	State        string `json:"state"`
	Reason       string `json:"reason"`
	ResolvedNode string `json:"resolved_node"`
	StandbyNode  string `json:"standby_node"`
	Hold         *struct {
		Cause string `json:"cause"`
		Until string `json:"until"`
	} `json:"hold"`
	Episode *struct {
		Deadline string `json:"deadline"`
		HeldNode string `json:"held_node"`
	} `json:"conflict_episode"`
}

// vpnStatus is one entry of /status vpns.
type vpnStatus struct {
	Name   string `json:"name"`
	Values []struct {
		Site  string `json:"site"`
		Value string `json:"value"`
		Node  string `json:"node"`
		Kept  bool   `json:"kept"`
	} `json:"values"`
	Result struct {
		State        string `json:"state"`
		ActiveSite   string `json:"active_site"`
		StandbySite  string `json:"standby_site"`
		Reason       string `json:"reason"`
		ConflictHeld bool   `json:"conflict_held"`
		Deadline     string `json:"deadline"`
	} `json:"result"`
}

func fetch(client *http.Client, url string) (int, []byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}

// listenerYAML is one tcp listener line for configYAML. vpn is empty in ha
// mode. index gives each listener a bind of its own.
func listenerYAML(name string, index int, vpn string) string {
	line := fmt.Sprintf(`  - { name: %s, bind: "127.0.0.1:%d", protocol: tcp, backend_port: %s`, name, 55555+index, backendPortMark)
	if vpn != "" {
		line += ", vpn: " + vpn
	}
	return line + " }\n"
}

// configYAML builds a config text with the product's default timing (interval
// 3s, timeout 3s, rise 2, fall 2, hold 15s): the nodes go into site-a or
// site-b by the first letter of their name, vpns is empty in ha mode, and
// listeners are lines as listenerYAML makes them. A test that wants another
// key edits the text (strings.Replace) before it gives it to the harness.
func configYAML(mode model.Mode, nodes, vpns []string, listeners ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "version: 1\nmode: %s\ngroup: integration\nsites:\n", mode)
	for _, site := range []string{"a", "b"} {
		header := false
		for _, n := range nodes {
			if !strings.HasPrefix(n, site) {
				continue
			}
			if !header {
				fmt.Fprintf(&b, "  - name: site-%s\n    nodes:\n", site)
				header = true
			}
			fmt.Fprintf(&b, "      - { name: %s, host: %s.example.test }\n", n, n)
		}
	}
	fmt.Fprintf(&b, "probes:\n  semp:\n    scheme: http\n    allow_plaintext: true\n    port: %s\n", sempPortMark)
	fmt.Fprintf(&b, "    username_file: %s\n    password_file: %s\n", usernameFile, passwordFile)
	if len(vpns) > 0 {
		b.WriteString("vpns:\n")
		for _, v := range vpns {
			fmt.Fprintf(&b, "  - name: %s\n", v)
		}
	}
	b.WriteString("listeners:\n" + strings.Join(listeners, ""))
	b.WriteString("limits:\n  max_connections: 100\n  fd_check: warn\n")
	b.WriteString("admin:\n  bind: \"127.0.0.1:9900\"\n")
	b.WriteString("shutdown:\n  pre_stop_delay: 0s\n  drain_timeout: 0s\n  close_spread: 0s\n")
	return b.String()
}

// stepClock is the fake clock that counts the Reset calls on its timers. On
// the control clock only the round runner resets a timer: it arms the close of
// a round that waits for a request, as the last thing of its tick. So a higher
// count says that the runner has started every request of the tick and that
// the close will fire at the time it computed from the clock as it stood.
type stepClock struct {
	*testkit.FakeClock
	arms atomic.Int64
	// due holds, per duration, when the timer that NewTimer made last with
	// that duration fires (armedUntil).
	dueMu sync.Mutex
	due   map[time.Duration]time.Time
}

func (c *stepClock) NewTimer(d time.Duration) model.Timer {
	t := armedTimer{Timer: c.FakeClock.NewTimer(d), arms: &c.arms}
	c.dueMu.Lock()
	defer c.dueMu.Unlock()
	if c.due == nil {
		c.due = map[time.Duration]time.Time{}
	}
	c.due[d] = c.Now().Add(d)
	return t
}

// armedUntil is when the newest timer of duration d fires; the zero time when
// none was made. A time after Now says that its owner waits for it.
func (c *stepClock) armedUntil(d time.Duration) time.Time {
	c.dueMu.Lock()
	defer c.dueMu.Unlock()
	return c.due[d]
}

type armedTimer struct {
	model.Timer
	arms *atomic.Int64
}

func (t armedTimer) Reset(d time.Duration) bool {
	was := t.Timer.Reset(d)
	t.arms.Add(1)
	return was
}

// announcing is a backend listener whose connections send the node name and a
// newline before anything else, so that with the backend in echo mode a client
// learns which node it reached and can then see that the connection relays.
type announcing struct {
	net.Listener
	name string
}

func (l announcing) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &announcingConn{Conn: c, line: fakebroker.Announcement(l.name)}, nil
}

// announcingConn writes its line at the first Read, on the goroutine that
// serves it, so that a TLS handshake never holds the accept loop.
type announcingConn struct {
	net.Conn
	line string
	once sync.Once
	err  error
}

func (c *announcingConn) Read(p []byte) (int, error) {
	c.once.Do(func() { _, c.err = io.WriteString(c.Conn, c.line) })
	if c.err != nil {
		return 0, c.err
	}
	return c.Conn.Read(p)
}

// fakeNode is one fake broker: its SEMP endpoint and its backend.
type fakeNode struct {
	name, ip string
	// SEMP keeps its script while it is down; SEMPUp copies it into a new one.
	semp        *fakebroker.Node
	sempDown    bool
	backend     *fakebroker.Backend
	backendDown bool
	backendTLS  *tls.Config
	// sempTLS is the TLS of the SEMP endpoint, kept for SEMPUp.
	sempTLS *tls.Config
	// accepted counts the connections of the backends this node had before.
	accepted int
	// backendRaw is the socket of the backend, without TLS or announcement:
	// closing it refuses new dials and keeps the open connections.
	backendRaw net.Listener
	hang       map[model.ProbeKind]bool
}

// options is what startHarness takes.
type options struct {
	// config is the YAML text, with {semp_port} and {backend_port}.
	config string
	// nodes are the fake brokers to run: any of a1, a2, b1, b2.
	nodes []string
	// sempTLS and backendTLS put TLS on a node's SEMP endpoint or backend.
	// A SEMP certificate is judged on the fake clock (testkit.DefaultStart),
	// one of a backend by the client of the test.
	sempTLS, backendTLS map[string]*tls.Config
	// files adds files to read, a CA file for example, by path.
	files map[string]string
	// username and password replace the fake broker's defaults, in the
	// credential files and at every node.
	username, password string
	// before runs after the fake brokers have their steady state and before
	// the app starts: what it changes is what the first round sees.
	before func(*harness)
}

// reqKey is one node and request kind.
type reqKey struct {
	node string
	kind model.ProbeKind
}

// harness is a running proxy with its fake brokers.
type harness struct {
	t     *testing.T
	clock *stepClock
	logs  *logBuffer
	http  *http.Client
	nodes map[string]*fakeNode

	sempPort, backendPort int

	// mu guards what the app reads and writes on its goroutines.
	mu    sync.Mutex
	text  string
	files map[string]string
	socks map[string]*net.TCPListener
	// secretGate, when set, runs before every read of a credential file, on
	// the goroutine of the reader and without mu: a test makes a read block.
	secretGate func(path string)

	hup    chan os.Signal
	cancel context.CancelFunc
	done   chan struct{} // closed when Run has returned
	runErr error         // set before done is closed

	// cfg is the config in force, as the harness parses it itself.
	cfg *config.Config
	// lastTick is the tick of the newest round, round its number, zero the
	// time that At and T count from.
	lastTick, zero time.Time
	round          uint64
	// inflight holds the time limit of every request that hangs, fixed at its
	// start (E38), ended the number of requests per node and kind that must
	// have ended by now.
	inflight map[reqKey]time.Time
	ended    map[reqKey]float64
	// ignoreBackoff is set when every node is asked at the next tick whatever
	// /status says: at the start, after a reload, after a changed file.
	ignoreBackoff bool
}

// startHarness starts the fake brokers in their steady state -- a1 and b1
// active, a2 and b2 standby; in dr mode every VPN Up at a1, Standby at b1 and
// Down at a2 and b2 -- then the app, and returns when the first round (tick 0)
// is published. The app is stopped and everything joined when the test ends.
func startHarness(t *testing.T, o options) *harness {
	t.Helper()
	if o.username == "" {
		o.username = fakebroker.DefaultUsername
	}
	if o.password == "" {
		o.password = fakebroker.DefaultPassword
	}
	h := &harness{
		t:     t,
		clock: &stepClock{FakeClock: testkit.NewFakeClock(time.Time{})},
		logs:  &logBuffer{},
		// The admin connection is kept: a round is polled every millisecond.
		http:  &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{}},
		nodes: map[string]*fakeNode{},
		text:  o.config,
		files: map[string]string{usernameFile: o.username, passwordFile: o.password},
		socks: map[string]*net.TCPListener{},
		hup:   make(chan os.Signal, 16),
		done:  make(chan struct{}),

		inflight:      map[reqKey]time.Time{},
		ended:         map[reqKey]float64{},
		ignoreBackoff: true,
	}
	for path, content := range o.files {
		h.files[path] = content
	}
	t.Cleanup(h.http.CloseIdleConnections)
	// Skips on a host without the app's loopback address, as for the nodes'.
	groupListeners(t, ipApp)

	var ips []string
	for _, name := range o.nodes {
		ip, ok := nodeIPs[name]
		if !ok {
			t.Fatalf("no loopback address for node %q: use a1, a2, b1 or b2", name)
		}
		ips = append(ips, ip)
	}
	semps := groupListeners(t, ips...)
	backends := groupListeners(t, ips...)
	h.sempPort = semps[0].Addr().(*net.TCPAddr).Port
	h.backendPort = backends[0].Addr().(*net.TCPAddr).Port
	cfg, err := config.Parse([]byte(h.configText()))
	if err != nil {
		t.Fatalf("the config of the test does not parse: %v\n%s", err, h.configText())
	}
	h.cfg = cfg

	for i, name := range o.nodes {
		n := &fakeNode{name: name, ip: ips[i], sempTLS: o.sempTLS[name], backendTLS: o.backendTLS[name], hang: map[model.ProbeKind]bool{}}
		h.nodes[name] = n
		n.semp = fakebroker.New(h.clock, n.sempTLS)
		n.semp.Update(func(s *fakebroker.Script) {
			s.Auth.Username, s.Auth.Password = o.username, o.password
			standby := strings.HasSuffix(name, "2")
			if standby {
				s.Redundancy = fakebroker.NewRedundancy("Backup")
				s.Redundancy.SetActivities(string(model.ActivityLocalInactive), string(model.ActivityShutdown))
			}
			for _, v := range cfg.VPNs {
				value := model.LocalStatusUp
				switch {
				case standby:
					value = model.LocalStatusDown
				case strings.HasPrefix(name, "b"):
					value = model.LocalStatusStandby
				}
				s.VPNs = append(s.VPNs, fakebroker.NewVPN(string(v.Name), value))
			}
		})
		t.Cleanup(func() {
			_ = n.semp.Close()
			if n.backend != nil {
				_ = n.backend.Close()
			}
		})
		if err := n.semp.Start(semps[i]); err != nil {
			t.Fatalf("start fake broker %s: %v", name, err)
		}
		h.startBackend(n, backends[i])
	}
	if o.before != nil {
		o.before(h)
	}

	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	// Registered after the fake brokers, so it runs before they close.
	t.Cleanup(h.cleanup)
	before := h.beforeTick(h.clock.Now())
	p := h.process()
	go func() {
		defer close(h.done)
		h.runErr = app.Run(ctx, p)
	}()

	h.wait("the admin endpoint and the listeners to be bound", func() bool {
		if h.sock(h.cfg.Admin.Bind) == nil {
			return false
		}
		code, body := h.Get("/readyz")
		return code != 0 && !strings.Contains(body, "listeners-not-bound")
	})
	h.lastTick, h.zero = h.clock.Now(), h.clock.Now()
	h.awaitRound(h.lastTick, before)
	return h
}

// appListen opens one socket of the app under test.
func appListen() (net.Listener, error) { return net.Listen("tcp", net.JoinHostPort(ipApp, "0")) }

// process is the app.Process of the harness.
func (h *harness) process() app.Process {
	var p app.Process
	p.Build = model.BuildInfo{Version: "integration", Commit: "test"}
	p.ConfigPath = "/etc/solace-proxy/config.yaml"
	p.ReadFile = func(string) ([]byte, error) { return []byte(h.configText()), nil }
	p.Files = config.Reader{
		Secret: func(path string) (secret.Secret, error) {
			h.mu.Lock()
			gate := h.secretGate
			h.mu.Unlock()
			if gate != nil {
				gate(path)
			}
			content, err := h.file(path)
			if err != nil {
				return secret.Secret{}, err
			}
			return secret.New(content), nil
		},
		File: func(path string) ([]byte, error) {
			content, err := h.file(path)
			return []byte(content), err
		},
	}
	p.Hostname = func() (string, error) { return "integration-host", nil }
	p.Listen = func(_ context.Context, bind string, _ model.KeepaliveLeg) (proxy.Socket, error) {
		h.mu.Lock()
		defer h.mu.Unlock()
		// As the kernel would: a bind whose socket is still open cannot be
		// bound again (design 7, a kept bind keeps its socket). Control
		// fails on a closed listener.
		if prev := h.socks[bind]; prev != nil {
			if rc, err := prev.SyscallConn(); err == nil && rc.Control(func(uintptr) {}) == nil {
				return nil, fmt.Errorf("listen %s: %w", bind, syscall.EADDRINUSE)
			}
		}
		l, err := appListen()
		if err != nil {
			return nil, err
		}
		h.socks[bind] = l.(*net.TCPListener)
		return l.(*net.TCPListener), nil
	}
	p.Reload = h.hup
	p.Clock = h.clock
	p.WallClock = model.NewSystemClock()
	p.LogWriter = h.logs
	p.Dialer = proxy.NewDialer()
	p.Resolver = resolver{}
	p.Sys = sysinfo.OS()
	return p
}

func (h *harness) cleanup() {
	h.cancel()
	deadline := time.After(testkit.Wait)
	for {
		select {
		case <-h.done:
			if h.runErr != nil {
				h.t.Errorf("Run = %v, want nil after the stop\nlog:\n%s", h.runErr, h.logs.String())
			}
			return
		case <-time.After(20 * time.Millisecond):
			// A stop that waits on a setting or a bound of the control clock.
			h.clock.Advance(time.Second)
		case <-deadline:
			h.t.Errorf("Run did not return within %v of the stop\nlog:\n%s", testkit.Wait, h.logs.String())
			return
		}
	}
}

// Cancel asks the app to stop and does not wait. A test of the shutdown calls
// it, advances h.clock and then calls Wait.
func (h *harness) Cancel() { h.cancel() }

// Wait waits for app.Run to return and gives its result.
func (h *harness) Wait() error {
	h.t.Helper()
	select {
	case <-h.done:
		return h.runErr
	case <-time.After(testkit.Wait):
		h.fail("Run did not return within %v", testkit.Wait)
		return nil
	}
}

// Stop cancels the app and returns the result of Run.
func (h *harness) Stop() error {
	h.t.Helper()
	h.Cancel()
	return h.Wait()
}

// fail ends the test with the log and the last /status.
func (h *harness) fail(format string, args ...any) {
	h.t.Helper()
	body := "(the admin endpoint was not reached)"
	if code, b := h.Get("/status"); code != 0 {
		body = b
	}
	h.t.Fatalf("%s\nlog:\n%s\nlast /status:\n%s", fmt.Sprintf(format, args...), h.logs.String(), body)
}

// wait polls cond until it holds, at most testkit.Wait.
func (h *harness) wait(what string, cond func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for !cond() {
		select {
		case <-h.done:
			h.fail("Run ended (%v) while the test waited for %s", h.runErr, what)
		case <-time.After(time.Millisecond):
		}
		if time.Now().After(deadline) {
			h.fail("waited %v for %s (t=%v)", testkit.Wait, what, h.T())
		}
	}
}

func (h *harness) configText() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return strings.NewReplacer(sempPortMark, strconv.Itoa(h.sempPort), backendPortMark, strconv.Itoa(h.backendPort)).Replace(h.text)
}

func (h *harness) file(path string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	content, ok := h.files[path]
	if !ok {
		return "", fmt.Errorf("no file %q in this test", path)
	}
	return content, nil
}

// SetFile changes the content of a credential or CA file. A node that backs
// off after a rejection is asked again at the next tick (E22).
func (h *harness) SetFile(path, content string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.files[path] = content
	h.ignoreBackoff = true
}

func (h *harness) sock(bind string) *net.TCPListener {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.socks[bind]
}

// ---- time ----

// T is the time of the clock in scenario time: since the last Zero.
func (h *harness) T() time.Duration { return h.clock.Now().Sub(h.zero) }

// Zero makes the tick of the newest round the scenario's t = 0 ("t = 0 is the
// event, taken just after a round", scenarios.md 3.7).
func (h *harness) Zero() { h.zero = h.lastTick }

// At brings the app to scenario time d: every round whose tick is at or before
// d is run (Step), then the clock is advanced to d. When the newest round had
// a node that hangs, the clock already stands at tick + interval - 1s, where
// that round closed (TM8), and At of that tick leaves it there.
func (h *harness) At(d time.Duration) {
	h.t.Helper()
	target := h.zero.Add(d)
	if target.Before(h.lastTick) {
		h.fail("At(%v) is before the newest round", d)
	}
	for !h.lastTick.Add(h.cfg.Probes.Interval).After(target) {
		h.Step()
	}
	if now := h.clock.Now(); target.After(now) {
		h.clock.Advance(target.Sub(now))
	}
}

// Step advances to the next tick and returns when that round is published.
//
// It cannot race, because it advances past a tick only after it has seen the
// effect of the one before, the round's number in /status. A round whose
// requests all end (answers and failures) is closed by the runner at once and
// Step only waits. A round that waits for a node that hangs is closed by the
// runner's close timer at tick + interval - 1s; Step advances there only when
// the runner has armed that timer, has booked every request that ends (seen in
// the probe duration count of /metrics, so nothing of this round can still
// turn into `pending`) and every new hanging request has reached its node (so
// a later change of the script cannot answer it).
//
// With semp.timeout = interval (the defaults) the limit of a hanging request
// is the next tick itself. Its round closes at tick + 2s with the node
// `pending`. At the next tick the runner first ends it as a `timeout`
// (runner.expire) and only then starts a new request, so the next round counts
// that timeout, unless the new request is answered before the close. The
// harness keeps the same account (inflight, ended): the timeout is one ended
// request at that tick, and the answer of the new request a second one, both
// waited for. A longer timeout leaves the request in flight over ticks, with
// no new one started; the account covers that too.
func (h *harness) Step() {
	h.t.Helper()
	tick := h.lastTick.Add(h.cfg.Probes.Interval)
	now := h.clock.Now()
	if now.After(tick) {
		h.fail("the clock is past the next tick: advance it with At or Step only")
	}
	before := h.beforeTick(tick)
	h.clock.Advance(tick.Sub(now))
	h.lastTick = tick
	h.awaitRound(tick, before)
}

// tickBefore is what is read before a tick can happen.
type tickBefore struct {
	arms      int64
	arrived   map[string]fakebroker.Counts
	backedOff map[string]bool // the node is not asked at this tick (R6)
}

func (h *harness) beforeTick(tick time.Time) tickBefore {
	h.t.Helper()
	b := tickBefore{arms: h.clock.arms.Load(), arrived: map[string]fakebroker.Counts{}, backedOff: map[string]bool{}}
	for name, n := range h.nodes {
		b.arrived[name] = n.semp.Counts()
	}
	if !h.ignoreBackoff {
		for _, n := range h.Status().Nodes {
			if until, err := time.Parse(time.RFC3339Nano, n.BackoffUntil); err == nil && until.After(tick) {
				b.backedOff[n.Name] = true
			}
		}
	}
	return b
}

func (h *harness) kinds() []model.ProbeKind {
	if h.cfg.Mode == model.ModeDR {
		return []model.ProbeKind{model.ProbeRedundancy, model.ProbeMessageVPN}
	}
	return []model.ProbeKind{model.ProbeRedundancy}
}

// booked is the number of requests of a node and kind that the runner has
// booked.
func booked(metrics map[string]float64, spec model.NodeSpec, kind model.ProbeKind) float64 {
	return metrics[fmt.Sprintf(`solace_proxy_probe_duration_seconds_count{node="%s",probe="%s",site="%s"}`,
		spec.Name, kind, spec.Site)]
}

// expire accounts for the hanging requests whose limit has come.
func (h *harness) expire(at time.Time) {
	for key, limit := range h.inflight {
		if !limit.After(at) {
			delete(h.inflight, key)
			h.ended[key]++
		}
	}
}

// awaitRound waits for the round of the tick, which has just happened.
func (h *harness) awaitRound(tick time.Time, before tickBefore) {
	h.t.Helper()
	h.round++
	h.expire(tick)
	var hung []reqKey // the requests started now that will not be answered
	for _, spec := range h.cfg.Nodes() {
		n := h.nodes[string(spec.Name)]
		if n == nil {
			h.fail("the config names node %s, which the harness does not run", spec.Name)
		}
		for _, kind := range h.kinds() {
			key := reqKey{node: n.name, kind: kind}
			if _, running := h.inflight[key]; running || before.backedOff[n.name] {
				continue
			}
			if n.hang[kind] && !n.sempDown {
				h.inflight[key] = tick.Add(h.cfg.Probes.Semp.Timeout)
				hung = append(hung, key)
				continue
			}
			h.ended[key]++
		}
	}
	h.ignoreBackoff = false
	closeAt := tick.Add(h.cfg.Probes.Interval - time.Second)
	closed := false
	h.wait(fmt.Sprintf("round %d", h.round), func() bool {
		if h.Status().Round.Number >= h.round {
			return true
		}
		// Only a round with a hanging request is closed by the clock.
		if closed || len(h.inflight) == 0 || h.clock.arms.Load() <= before.arms {
			return false
		}
		for _, key := range hung {
			c, was := h.nodes[key.node].semp.Counts(), before.arrived[key.node]
			if key.kind == model.ProbeRedundancy && c.Redundancy <= was.Redundancy ||
				key.kind == model.ProbeMessageVPN && c.MessageVPN <= was.MessageVPN {
				return false
			}
		}
		metrics := h.Metrics()
		for _, spec := range h.cfg.Nodes() {
			for _, kind := range h.kinds() {
				if booked(metrics, spec, kind) < h.ended[reqKey{node: string(spec.Name), kind: kind}] {
					return false
				}
			}
		}
		if now := h.clock.Now(); closeAt.After(now) {
			h.clock.Advance(closeAt.Sub(now))
		}
		closed = true
		return false
	})
	h.expire(h.clock.Now())
	// The account is only waited on while a request hangs; Hang brings it up
	// to date, so a round without one needs no /metrics.
	if len(h.inflight) > 0 || slices.ContainsFunc(h.cfg.Nodes(), func(n model.NodeSpec) bool {
		return len(h.nodes[string(n.Name)].hang) > 0
	}) {
		h.resync()
	}
}

// resync takes the number of ended requests from /metrics, for every node and
// kind without a hanging one. Call it between rounds only.
func (h *harness) resync() {
	h.t.Helper()
	metrics := h.Metrics()
	for _, spec := range h.cfg.Nodes() {
		for _, kind := range h.kinds() {
			key := reqKey{node: string(spec.Name), kind: kind}
			if _, running := h.inflight[key]; !running {
				h.ended[key] = booked(metrics, spec, kind)
			}
		}
	}
}

// Reload puts text (with the placeholders) in the config file, sends SIGHUP
// and waits for the outcome, which it returns: true when the reload was
// accepted. A reload that changes interval, rise, fall or semp.timeout
// restarts the ticker (E38): its round at the commit is awaited, and the ticks
// count from there.
func (h *harness) Reload(text string) bool {
	h.t.Helper()
	outcomes := func() (int, int) {
		return len(h.logs.Lines("component=app", `msg="reload accepted"`)),
			len(h.logs.Lines("component=app", `msg="reload rejected`))
	}
	ok0, rejected0 := outcomes()
	now := h.clock.Now()
	before := h.beforeTick(now)
	before.backedOff = map[string]bool{} // any reload ends every backoff (R6)
	h.mu.Lock()
	h.text = text
	h.mu.Unlock()
	h.hup <- syscall.SIGHUP
	accepted := false
	h.wait("the outcome of the reload", func() bool {
		ok, rejected := outcomes()
		accepted = ok > ok0
		return accepted || rejected > rejected0
	})
	if !accepted {
		return false
	}
	cfg, err := config.Parse([]byte(h.configText()))
	if err != nil {
		h.fail("the app accepted a config that does not parse: %v", err)
	}
	old := h.cfg
	h.cfg = cfg
	h.ignoreBackoff = true
	// A removed or changed node's requests are cancelled (R27).
	for key := range h.inflight {
		same := slices.ContainsFunc(cfg.Nodes(), func(n model.NodeSpec) bool {
			return string(n.Name) == key.node && slices.Contains(old.Nodes(), n)
		})
		if !same {
			delete(h.inflight, key)
		}
	}
	op, np := old.Probes, cfg.Probes
	if op.Interval != np.Interval || op.Rise != np.Rise || op.Fall != np.Fall || op.Semp.Timeout != np.Semp.Timeout {
		h.lastTick = now
		h.awaitRound(now, before)
	}
	return true
}

// ---- the fake brokers ----

func (h *harness) node(name string) *fakeNode {
	h.t.Helper()
	n := h.nodes[name]
	if n == nil {
		h.t.Fatalf("the harness runs no node %q", name)
	}
	return n
}

// Update changes the script of a node, for what no helper below says. A hang
// is set with Hang only, so that Step knows of it.
func (h *harness) Update(name string, f func(*fakebroker.Script)) {
	h.t.Helper()
	h.node(name).semp.Update(f)
}

// Fake is the node's current SEMP endpoint, for its counts and request log.
// SEMPUp replaces it.
func (h *harness) Fake(name string) *fakebroker.Node {
	h.t.Helper()
	return h.node(name).semp
}

// Accepted is the number of connections the node's backend has accepted.
func (h *harness) Accepted(name string) int {
	h.t.Helper()
	n := h.node(name)
	total := n.accepted
	if !n.backendDown {
		total += n.backend.Accepted()
	}
	return total
}

func (h *harness) setActivity(name string, own model.Activity) {
	h.t.Helper()
	h.Update(name, func(s *fakebroker.Script) {
		s.Redundancy.SetActivities(string(own), string(model.ActivityShutdown))
	})
}

// Active makes the node's own virtual router Local Active. VPNs are not
// touched.
func (h *harness) Active(name string) {
	h.t.Helper()
	h.setActivity(name, model.ActivityLocalActive)
}

// Standby makes the node's own virtual router Local Inactive: a standby, or a
// node that has released activity. VPNs are not touched.
func (h *harness) Standby(name string) {
	h.t.Helper()
	h.setActivity(name, model.ActivityLocalInactive)
}

// VPN sets what the node's VPN list says for one VPN.
func (h *harness) VPN(name, vpn string, value model.LocalStatus) {
	h.t.Helper()
	h.Update(name, func(s *fakebroker.Script) {
		for i := range s.VPNs {
			if s.VPNs[i].Name == vpn {
				s.VPNs[i].LocalStatus = string(value)
				return
			}
		}
		s.VPNs = append(s.VPNs, fakebroker.NewVPN(vpn, value))
	})
}

// Failover moves a pair at once: from releases activity, to takes it over and
// gets from's VPN list, from gets the one to had.
func (h *harness) Failover(from, to string) {
	h.t.Helper()
	a, b := h.node(from).semp.Script().VPNs, h.node(to).semp.Script().VPNs
	h.Standby(from)
	h.Active(to)
	h.Update(from, func(s *fakebroker.Script) { s.VPNs = b })
	h.Update(to, func(s *fakebroker.Script) { s.VPNs = a })
}

// ActiveNode is the node of a site ("site-a", "site-b") that the fakes have as
// HA-active now.
func (h *harness) ActiveNode(site string) string {
	h.t.Helper()
	for _, name := range []string{"a1", "a2", "b1", "b2"} {
		n := h.nodes[name]
		if n == nil || "site-"+name[:1] != site {
			continue
		}
		r := n.semp.Script().Redundancy
		own := r.PrimaryActivity
		if r.Role == "Backup" {
			own = r.BackupActivity
		}
		if own == string(model.ActivityLocalActive) {
			return name
		}
	}
	h.t.Fatalf("no node of %s is active in the fakes", site)
	return ""
}

// Demote sets the VPN to replication standby at a site, on its active node.
func (h *harness) Demote(vpn, site string) {
	h.t.Helper()
	h.VPN(h.ActiveNode(site), vpn, model.LocalStatusStandby)
}

// Promote sets the VPN to replication active at a site, on its active node.
func (h *harness) Promote(vpn, site string) {
	h.t.Helper()
	h.VPN(h.ActiveNode(site), vpn, model.LocalStatusUp)
}

// Switchover is a DR switchover in one step: Demote at from, Promote at to.
func (h *harness) Switchover(vpn, from, to string) {
	h.t.Helper()
	h.Demote(vpn, from)
	h.Promote(vpn, to)
}

// Hang makes the node's SEMP answer nothing, for the given request kinds or
// for all of them: the requests run into their timeout. It applies to requests
// that arrive from now on.
func (h *harness) Hang(name string, kinds ...model.ProbeKind) {
	h.t.Helper()
	n := h.node(name)
	if h.round > 0 {
		h.resync()
	}
	var failure fakebroker.Failure
	switch len(kinds) {
	case 0:
		kinds = model.AllProbeKinds()
		failure = fakebroker.Failure{Hang: true}
	case 1:
		failure = fakebroker.Failure{Hang: true, Kind: kinds[0]}
	default:
		failure = fakebroker.Failure{Hang: true}
	}
	n.hang = map[model.ProbeKind]bool{}
	for _, k := range kinds {
		n.hang[k] = true
	}
	n.semp.Update(func(s *fakebroker.Script) { s.Failure = failure })
}

// Answer ends a Hang: requests that arrive from now on are answered. One that
// hangs already stays unanswered.
func (h *harness) Answer(name string) {
	h.t.Helper()
	n := h.node(name)
	n.hang = map[model.ProbeKind]bool{}
	n.semp.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{} })
}

// SEMPDown closes the node's SEMP endpoint: connections are refused.
func (h *harness) SEMPDown(name string) {
	h.t.Helper()
	n := h.node(name)
	if n.sempDown {
		return
	}
	n.sempDown = true
	_ = n.semp.Close()
	// A request that was hanging ends now, with its connection.
	for _, kind := range model.AllProbeKinds() {
		key := reqKey{node: name, kind: kind}
		if _, running := h.inflight[key]; !running {
			continue
		}
		delete(h.inflight, key)
		h.ended[key]++
		for _, spec := range h.cfg.Nodes() {
			if string(spec.Name) == name {
				h.wait("the hanging request of "+name+" to end", func() bool {
					return booked(h.Metrics(), spec, kind) >= h.ended[key]
				})
			}
		}
	}
}

// wsaeaddrinuse is what Windows gives for a port in use; syscall.EADDRINUSE is
// a number that package syscall invents there.
const wsaeaddrinuse = syscall.Errno(10048)

// listenAgain binds a port of a node that was closed before. A port in use is
// tried again for at most testkit.Wait.
func (h *harness) listenAgain(n *fakeNode, port int) net.Listener {
	h.t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for {
		l, err := net.Listen("tcp", net.JoinHostPort(n.ip, strconv.Itoa(port)))
		if err == nil {
			return l
		}
		var errno syscall.Errno
		inUse := errors.As(err, &errno) && (errno == syscall.EADDRINUSE || errno == wsaeaddrinuse)
		if !inUse || time.Now().After(deadline) {
			h.t.Fatalf("listen again for node %s: %v", n.name, err)
		}
		<-time.After(10 * time.Millisecond)
	}
}

// SEMPUp opens the node's SEMP endpoint again, with the script it had. Its
// counts and request log start empty.
func (h *harness) SEMPUp(name string) {
	h.t.Helper()
	n := h.node(name)
	if !n.sempDown {
		return
	}
	script := n.semp.Script()
	n.semp = fakebroker.New(h.clock, n.sempTLS)
	n.semp.Update(func(s *fakebroker.Script) { *s = script })
	if err := n.semp.Start(h.listenAgain(n, h.sempPort)); err != nil {
		h.t.Fatalf("start fake broker %s again: %v", name, err)
	}
	n.sempDown = false
}

func (h *harness) startBackend(n *fakeNode, l net.Listener) {
	n.backendRaw = l
	if n.backendTLS != nil {
		l = tls.NewListener(l, n.backendTLS)
	}
	n.backend = fakebroker.NewBackend(fakebroker.BackendEcho, n.name)
	n.backend.Start(announcing{Listener: l, name: n.name})
	n.backendDown = false
}

// BackendDown closes the node's backend and every connection to it: a dial is
// refused.
func (h *harness) BackendDown(name string) {
	h.t.Helper()
	n := h.node(name)
	if n.backendDown {
		return
	}
	n.accepted += n.backend.Accepted()
	_ = n.backend.Close()
	n.backendDown = true
}

// BackendUp opens the node's backend again.
func (h *harness) BackendUp(name string) {
	h.t.Helper()
	n := h.node(name)
	if n.backendDown {
		h.startBackend(n, h.listenAgain(n, h.backendPort))
	}
}

// Down is a dead broker process: SEMP and backend refuse connections. For a
// host that gives no answer at all, use Hang and BackendDown.
func (h *harness) Down(name string) {
	h.t.Helper()
	h.SEMPDown(name)
	h.BackendDown(name)
}

// Up undoes Down.
func (h *harness) Up(name string) {
	h.t.Helper()
	h.SEMPUp(name)
	h.BackendUp(name)
}

// ---- the admin endpoint ----

// Get reads a path of the admin endpoint: /status, /readyz, /healthz or
// /metrics. The code is 0 when the endpoint was not reached. The accept loops
// beat in real time and /healthz judges on the fake clock, so after more than
// 10 intervals of fake time /healthz can call them stale.
func (h *harness) Get(path string) (int, string) {
	var l *net.TCPListener
	if h.cfg != nil {
		l = h.sock(h.cfg.Admin.Bind)
	}
	if l == nil {
		return 0, ""
	}
	code, body, err := fetch(h.http, "http://"+testkit.Addr(l)+path)
	if err != nil {
		return 0, ""
	}
	return code, string(body)
}

// Status reads /status.
func (h *harness) Status() status {
	h.t.Helper()
	code, body := h.Get("/status")
	var s status
	if code != http.StatusOK {
		h.t.Fatalf("/status = %d\nlog:\n%s", code, h.logs.String())
	}
	if err := json.Unmarshal([]byte(body), &s); err != nil {
		h.t.Fatalf("/status is not JSON: %v\n%s", err, body)
	}
	return s
}

// Metrics reads /metrics: the value of every series, by the text before it.
func (h *harness) Metrics() map[string]float64 {
	h.t.Helper()
	code, body := h.Get("/metrics")
	if code != http.StatusOK {
		h.t.Fatalf("/metrics = %d\nlog:\n%s", code, h.logs.String())
	}
	out := map[string]float64{}
	for _, line := range strings.Split(body, "\n") {
		if i := strings.LastIndexByte(line, ' '); i > 0 && !strings.HasPrefix(line, "#") {
			if v, err := strconv.ParseFloat(line[i+1:], 64); err == nil {
				out[line[:i]] = v
			}
		}
	}
	return out
}

// Rejects is connection_rejects_total of a listener, by reason.
func (h *harness) Rejects(listener string) map[model.RejectReason]float64 {
	h.t.Helper()
	metrics := h.Metrics()
	out := map[model.RejectReason]float64{}
	for _, r := range model.AllRejectReasons() {
		out[r] = metrics[fmt.Sprintf(`solace_proxy_connection_rejects_total{listener="%s",reason="%s"}`, listener, r)]
	}
	return out
}

// ExpectVerdict checks a node's verdict in /status: "active", "not-active",
// "unknown" or "excluded", and whether it is a suspect (ACTIVE*).
func (h *harness) ExpectVerdict(name, verdict string, suspect bool) {
	h.t.Helper()
	for _, n := range h.Status().Nodes {
		if n.Name == name {
			if n.Verdict != verdict || n.Suspect != suspect {
				h.t.Errorf("t=%v: node %s is %s (suspect %v), want %s (suspect %v)", h.T(), name, n.Verdict, n.Suspect, verdict, suspect)
			}
			return
		}
	}
	h.t.Errorf("t=%v: /status has no node %s", h.T(), name)
}

// Site is one site of /status.
func (h *harness) Site(name string) siteStatus {
	h.t.Helper()
	for _, s := range h.Status().Sites {
		if s.Name == name {
			return s
		}
	}
	h.fail("/status has no site %s", name)
	return siteStatus{}
}

// ExpectSite checks a site's result: "resolved" or "held" with the node, or
// "unresolved" with the reason and no node.
func (h *harness) ExpectSite(name, result, node, reason string) {
	h.t.Helper()
	s := h.Site(name)
	if s.Result != result || s.ResolvedNode != node || (result == "unresolved" && s.Reason != reason) {
		h.t.Errorf("t=%v: %s is %s node %q reason %q, want %s node %q reason %q",
			h.T(), name, s.Result, s.ResolvedNode, s.Reason, result, node, reason)
	}
}

// VPNStatus is one VPN of /status.
func (h *harness) VPNStatus(name string) vpnStatus {
	h.t.Helper()
	for _, v := range h.Status().VPNs {
		if v.Name == name {
			return v
		}
	}
	h.fail("/status has no VPN %s", name)
	return vpnStatus{}
}

// ---- clients ----

// client is one client connection through the proxy: it reached a node, or it
// was reset with a reason.
type client struct {
	h      *harness
	Node   string
	Reason model.RejectReason
	conn   net.Conn
	r      *bufio.Reader
	sent   int
}

// Addr is the loopback address of a listener by its config name, for a test
// that dials itself (TLS).
func (h *harness) Addr(listener string) string {
	h.t.Helper()
	for _, l := range h.cfg.Listeners {
		if string(l.Name) == listener {
			if s := h.sock(l.Bind); s != nil {
				return testkit.Addr(s)
			}
		}
	}
	h.fail("no listener %q is bound", listener)
	return ""
}

// Connect connects through a tcp listener and says where it got to: Node is
// the name the backend announced, or Reason the one reason whose
// connection_rejects_total rose (it is counted before the reset). Connections
// of one test are made one at a time. The connection closes with the test.
func (h *harness) Connect(listener string) *client {
	h.t.Helper()
	addr := h.Addr(listener)
	before := h.Rejects(listener)
	c := &client{h: h}
	conn, err := net.DialTimeout("tcp", addr, testkit.Wait)
	if err == nil {
		h.t.Cleanup(func() { _ = conn.Close() })
		c.conn, c.r = conn, bufio.NewReader(conn)
		var line string
		if line, err = c.readLine(); err == nil {
			c.Node = strings.TrimSuffix(line, "\n")
			return c
		}
	}
	if !proxy.IsReset(err) {
		h.fail("t=%v: connect to %s: %v, want a node name or a reset", h.T(), listener, err)
	}
	for reason, n := range h.Rejects(listener) {
		if n == before[reason] {
			continue
		}
		if c.Reason != "" || n != before[reason]+1 {
			h.fail("t=%v: more than one reject was counted for one connection to %s", h.T(), listener)
		}
		c.Reason = reason
	}
	if c.Reason == "" {
		h.fail("t=%v: the connection to %s was reset and no reject was counted", h.T(), listener)
	}
	return c
}

// ExpectNode connects and requires that the connection reaches node.
func (h *harness) ExpectNode(listener, node string) *client {
	h.t.Helper()
	c := h.Connect(listener)
	if c.Node != node {
		h.fail("t=%v: a new connection on %s: node %q, reset %q, want node %s", h.T(), listener, c.Node, c.Reason, node)
	}
	return c
}

// ExpectReset connects and requires a reset with reason.
func (h *harness) ExpectReset(listener string, reason model.RejectReason) {
	h.t.Helper()
	c := h.Connect(listener)
	if c.Reason != reason {
		h.fail("t=%v: a new connection on %s: node %q, reset %q, want reset %s", h.T(), listener, c.Node, c.Reason, reason)
	}
}

func (c *client) readLine() (string, error) {
	if err := c.conn.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		return "", err
	}
	return c.r.ReadString('\n')
}

// ExpectRelays requires that the open connection still carries bytes both
// ways: the backend echoes a line.
func (c *client) ExpectRelays() {
	c.h.t.Helper()
	c.sent++
	want := fmt.Sprintf("ping %d\n", c.sent)
	if _, err := io.WriteString(c.conn, want); err != nil {
		c.h.fail("t=%v: write on the connection to %s: %v", c.h.T(), c.Node, err)
	}
	if got, err := c.readLine(); err != nil || got != want {
		c.h.fail("t=%v: the connection to %s answered %q, %v, want the echo %q", c.h.T(), c.Node, got, err, want)
	}
}

// ExpectEnded requires that the connection has been closed or reset.
func (c *client) ExpectEnded() {
	c.h.t.Helper()
	line, err := c.readLine()
	var timeout net.Error
	if err == nil || (errors.As(err, &timeout) && timeout.Timeout()) {
		c.h.fail("t=%v: the connection to %s has not ended: read %q, %v", c.h.T(), c.Node, line, err)
	}
}

// Close closes the client's end.
func (c *client) Close() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
}
