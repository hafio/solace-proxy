package app

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math"
	"math/big"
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

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/secret"
	"github.com/hafio/solace-proxy/internal/sysinfo"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// baseConfig is a valid ha config with two listeners. The markers are
// replaced by the tests that need another value or another block.
const baseConfig = `version: 1
mode: ha
group: test-group
sites:
  - name: site-a
    nodes:
      - { name: a1, host: a1.example.test }
      - { name: a2, host: a2.example.test }
probes:
  semp:
    username_file: /run/secrets/semp-username
    password_file: /run/secrets/semp-password
#semp
#probes
listeners:
  - { name: smf, bind: "127.0.0.1:55555", protocol: tcp, backend_port: 55555 }
  - { name: smf2, bind: "127.0.0.1:55556", protocol: tcp, backend_port: 55555 }
admin:
  bind: "127.0.0.1:9900"
#top
`

// withConfig returns baseConfig with the markers replaced: semp is added to
// the probes.semp block (lines indented 4), probes to the probes block (lines
// indented 2) and top at the end of the file.
func withConfig(semp, probes, top string) string {
	return strings.NewReplacer("#semp\n", semp, "#probes\n", probes, "#top\n", top).Replace(baseConfig)
}

// syncBuffer is a log writer that tests read while goroutines write to it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// lines returns the log lines that contain every given part.
func (b *syncBuffer) lines(parts ...string) []string {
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

// notifyClock is the fake clock that reports every timer a goroutine creates,
// so a test knows that a bound is armed before it advances the clock.
type notifyClock struct {
	*testkit.FakeClock
	timers chan time.Duration
}

func newNotifyClock() *notifyClock {
	return &notifyClock{FakeClock: testkit.NewFakeClock(time.Time{}), timers: make(chan time.Duration, 256)}
}

func (c *notifyClock) NewTimer(d time.Duration) model.Timer {
	t := c.FakeClock.NewTimer(d)
	select {
	case c.timers <- d:
	default:
	}
	return t
}

// awaitTimer waits until a timer of exactly d has been created.
func (c *notifyClock) awaitTimer(t *testing.T, d time.Duration) {
	t.Helper()
	deadline := time.After(testkit.Wait)
	for {
		select {
		case got := <-c.timers:
			if got == d {
				return
			}
		case <-deadline:
			t.Fatalf("no timer of %v was created within %v", d, testkit.Wait)
		}
	}
}

// fakeResolver never answers: a lookup ends only when its context does (the
// request's limit on the fake clock, or the prober's Close). So the real
// prober of an instance opens no socket and, while the fake clock stands
// still, publishes no round: the rounds a test feeds with round() are the
// only ones, whatever the scheduler does.
type fakeResolver struct{}

func (fakeResolver) LookupNetIP(ctx context.Context, _, _ string) ([]netip.Addr, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// testCAPEM is a self-signed CA certificate in PEM, for a config that names a
// CA file.
func testCAPEM(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test CA"},
		NotBefore:             testkit.DefaultStart(),
		NotAfter:              testkit.DefaultStart().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

// recDialer records every dial and never connects: the dial fails, so the
// client is reset, and the test reads what was asked.
type recDialer struct {
	mu    sync.Mutex
	specs []model.DialSpec
}

func (d *recDialer) DialContext(_ context.Context, spec model.DialSpec) (net.Conn, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.specs = append(d.specs, spec)
	return nil, errors.New("recorded, not dialled")
}

func (d *recDialer) dials() []model.DialSpec {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]model.DialSpec(nil), d.specs...)
}

// noDial is a dialer that never connects.
type noDial struct{}

func (noDial) DialContext(context.Context, model.DialSpec) (net.Conn, error) {
	return nil, errors.New("no dial in this test")
}

// rig builds a Process out of fakes and keeps what the tests look at.
type rig struct {
	t     *testing.T
	proc  Process
	clock *notifyClock
	log   *syncBuffer
	// config is what ReadFile returns; setConfig changes it while the
	// instance runs. files holds the content of the credential and CA files
	// (putFile); a file that is not in it reads as the default of the rig.
	// cfgMu guards both.
	config string
	cfgMu  sync.Mutex
	files  map[string][]byte
	// onRead, when set, runs before every read of the config file: a test
	// holds a reload at its first read with it.
	onRead func()
	// stopFails is set by a test whose stop is meant to return an error.
	stopFails bool
	// hup is Process.Reload: a test sends the SIGHUP.
	hup chan os.Signal

	mu      sync.Mutex
	socks   map[string]*net.TCPListener
	binds   []string
	legs    map[string]model.KeepaliveLeg
	listen  func(bind string) (proxy.Socket, error)
	secrets atomic.Int64
	// secretFail, when it returns an error for a call number, fails that read.
	secretFail func(n int64) error
}

// goodSys is a Sys whose every read is healthy.
func goodSys() sysinfo.Reader {
	return sysinfo.Reader{
		FdLimit:   func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{Soft: 1 << 20, Hard: 1 << 20}, nil },
		PortRange: func() (sysinfo.PortRange, error) { return sysinfo.PortRange{Low: 32768, High: 60999}, nil },
		Pipe:      func() (sysinfo.Pipe, error) { return sysinfo.Pipe{SoftPages: 16384}, nil },
		Somaxconn: func() (int, error) { return 4096, nil },
		Runtime:   func() sysinfo.Runtime { return sysinfo.Runtime{MemLimit: math.MaxInt64, MaxProcs: 4} },
	}
}

func newRig(t *testing.T, cfg string) *rig {
	t.Helper()
	r := &rig{t: t, clock: newNotifyClock(), log: &syncBuffer{}, config: cfg, socks: map[string]*net.TCPListener{}, legs: map[string]model.KeepaliveLeg{},
		files: map[string][]byte{}, hup: make(chan os.Signal, 16)}
	p := &r.proc
	p.Build = model.BuildInfo{Version: "v1.2.3", Commit: "abc1234"}
	p.ConfigPath = "/etc/solace-proxy/config.yaml"
	p.ReadFile = func(string) ([]byte, error) {
		r.cfgMu.Lock()
		hook := r.onRead
		r.cfgMu.Unlock()
		if hook != nil {
			hook()
		}
		r.cfgMu.Lock()
		defer r.cfgMu.Unlock()
		return []byte(r.config), nil
	}
	p.Files.Secret = func(path string) (secret.Secret, error) {
		if r.secretFail != nil {
			if err := r.secretFail(r.secrets.Add(1)); err != nil {
				return secret.Secret{}, err
			}
		}
		if b, ok := r.file(path); ok {
			return secret.New(string(b)), nil
		}
		return secret.New("file-content-of-" + path), nil
	}
	p.Files.File = func(path string) ([]byte, error) {
		if b, ok := r.file(path); ok {
			return b, nil
		}
		return nil, errors.New("no CA file in this test")
	}
	p.Reload = r.hup
	p.Hostname = func() (string, error) { return "host-1", nil }
	p.Listen = r.listenFunc
	p.Clock = r.clock
	p.WallClock = model.NewSystemClock()
	p.LogWriter = r.log
	p.Dialer = noDial{}
	p.Resolver = fakeResolver{}
	p.Sys = goodSys()
	return r
}

// setConfig changes the config file that the next read sees.
func (r *rig) setConfig(cfg string) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	r.config = cfg
}

func (r *rig) setReadHook(f func()) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	r.onRead = f
}

// putFile sets the content of a credential or CA file; removeFile makes it
// unreadable again.
func (r *rig) putFile(path, content string) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	r.files[path] = []byte(content)
}

func (r *rig) removeFile(path string) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	delete(r.files, path)
}

func (r *rig) file(path string) ([]byte, bool) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	b, ok := r.files[path]
	return b, ok
}

// listenFunc is Process.Listen: a loopback socket on a free port for every
// bind, recorded under the bind the config named.
func (r *rig) listenFunc(_ context.Context, bind string, leg model.KeepaliveLeg) (proxy.Socket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.binds = append(r.binds, bind)
	r.legs[bind] = leg
	if r.listen != nil {
		return r.listen(bind)
	}
	l := testkit.Listen(r.t)
	r.socks[bind] = l
	return l, nil
}

// sock returns the socket bound for a bind.
func (r *rig) sock(bind string) *net.TCPListener {
	r.t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	l, ok := r.socks[bind]
	if !ok {
		r.t.Fatalf("no socket was bound for %q; bound: %v", bind, r.binds)
	}
	return l
}

// up starts an instance and takes it down when the test ends.
func (r *rig) up() *instance {
	r.t.Helper()
	a, err := start(context.Background(), r.proc)
	if err != nil {
		r.t.Fatalf("start: %v\nlog:\n%s", err, r.log.String())
	}
	r.t.Cleanup(func() {
		// A test that leaves a connection open must not wait out the
		// shutdown settings on a clock that stands still. A stop that has
		// begun has read them already.
		if a.step.Load() == nil {
			a.conf().Shutdown = config.ShutdownSpec{}
		}
		done := make(chan error, 1)
		go func() { done <- a.stop() }()
		select {
		case err := <-done:
			if err != nil && !r.stopFails {
				r.t.Errorf("stop at the end of the test: %v", err)
			}
		case <-time.After(testkit.Wait):
			r.t.Errorf("the stop at the end of the test did not return within %v", testkit.Wait)
		}
	})
	return a
}

// get asks the admin handler of a for a path and returns the status and body.
func get(t *testing.T, a *instance, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	a.admin.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	body, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return rec.Code, string(body)
}

// round feeds one round result into the instance as the prober would: the
// state of each node is A (active), N (not active) or U (the request failed).
func round(a *instance, n uint64, a1, a2 string) {
	cfg := a.conf()
	tick := testkit.DefaultStart().Add(time.Duration(n) * cfg.Probes.Interval)
	nodes := []model.NodeResult{nodeResult("a1", a1, tick), nodeResult("a2", a2, tick)}
	for i := range nodes {
		// The store takes an answer only of the node as it is configured.
		for _, spec := range cfg.Nodes() {
			if spec.ID() == nodes[i].Node {
				nodes[i].Spec = spec
			}
		}
	}
	a.sink(model.RoundResult{Number: n, Tick: tick, Nodes: nodes})
}

// nodeAddr is the address that round() reports for a node: 192.0.2.1 for a1
// and 192.0.2.2 for a2.
func nodeAddr(name string) netip.Addr {
	if name == "a1" {
		return netip.MustParseAddr("192.0.2.1")
	}
	return netip.MustParseAddr("192.0.2.2")
}

func nodeResult(name, state string, end time.Time) model.NodeResult {
	nr := model.NodeResult{
		Node:      model.NodeID{Site: "site-a", Name: model.NodeName(name)},
		Addresses: model.Addresses{Host: []netip.Addr{nodeAddr(name)}, LastGood: end},
	}
	switch state {
	case "A":
		nr.P1 = model.P1Outcome{Result: model.ResultOK, End: end, Role: "Primary",
			PrimaryActivity: string(model.ActivityLocalActive), BackupActivity: string(model.ActivityShutdown)}
	case "N":
		nr.P1 = model.P1Outcome{Result: model.ResultOK, End: end, Role: "Backup",
			PrimaryActivity: string(model.ActivityShutdown), BackupActivity: string(model.ActivityLocalInactive)}
	default:
		nr.P1 = model.P1Outcome{Result: model.ResultConnect, End: end}
	}
	return nr
}
