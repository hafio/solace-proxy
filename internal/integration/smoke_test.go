// Package integration holds the tests that run the whole proxy in process
// against the fake brokers (design 15). It has test files only, and nothing
// imports it.
package integration

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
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

// The two fake brokers answer on the same ports at two loopback addresses,
// because the config has one SEMP port and one backend port for the group.
const (
	hostA1 = "a1.example.test"
	hostA2 = "a2.example.test"
	ipA1   = "127.0.0.1"
	ipA2   = "127.0.0.2"
)

const configText = `version: 1
mode: ha
group: smoke
sites:
  - name: site-a
    nodes:
      - { name: a1, host: a1.example.test }
      - { name: a2, host: a2.example.test }
probes:
  interval: 2s
  semp:
    scheme: http
    allow_plaintext: true
    port: %d
    username_file: /run/secrets/semp-username
    password_file: /run/secrets/semp-password
listeners:
  - { name: smf, bind: "127.0.0.1:55555", protocol: tcp, backend_port: %d }
limits:
  max_connections: 100
  fd_check: warn
admin:
  bind: "127.0.0.1:9900"
shutdown:
  pre_stop_delay: 0s
  drain_timeout: 0s
  close_spread: 0s
`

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

// resolver maps the two node names to their loopback addresses.
type resolver struct{}

func (resolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	switch host {
	case hostA1:
		return []netip.Addr{netip.MustParseAddr(ipA1)}, nil
	case hostA2:
		return []netip.Addr{netip.MustParseAddr(ipA2)}, nil
	}
	return nil, fmt.Errorf("no such host %q in this test", host)
}

// pairedPortTries is how often pairedPort looks for a port that is free on
// both loopback addresses.
const pairedPortTries = 10

// pairedPort finds a port that is free on both loopback addresses and returns
// the two listeners. It skips the test only when the host has no second
// loopback address (EADDRNOTAVAIL); a port that is taken on the second address
// is tried again with a fresh one, and the test fails when none is found.
func pairedPort(t *testing.T) (*net.TCPListener, *net.TCPListener) {
	t.Helper()
	var last error
	for i := 0; i < pairedPortTries; i++ {
		first := testkit.Listen(t)
		port := first.Addr().(*net.TCPAddr).Port
		l, err := net.Listen("tcp", net.JoinHostPort(ipA2, strconv.Itoa(port)))
		if err == nil {
			t.Cleanup(func() { _ = l.Close() })
			return first, l.(*net.TCPListener)
		}
		_ = first.Close()
		if errors.Is(err, syscall.EADDRNOTAVAIL) {
			t.Skipf("this host cannot bind %s (%v); the smoke test needs two loopback addresses", ipA2, err)
		}
		last = err
	}
	t.Fatalf("no port free on 127.0.0.1 and %s after %d tries: %v", ipA2, pairedPortTries, last)
	return nil, nil
}

// status is the part of /status that the smoke test reads.
type status struct {
	Ready     bool `json:"ready"`
	Listeners []struct {
		Name     string `json:"name"`
		Bind     string `json:"bind"`
		Protocol string `json:"protocol"`
		Open     int64  `json:"open"`
		Routes   []struct {
			Outcome struct {
				State string `json:"state"`
				Node  string `json:"node"`
			} `json:"outcome"`
			Counters struct {
				Connections   uint64 `json:"connections"`
				TargetChanges uint64 `json:"target_changes"`
			} `json:"counters"`
		} `json:"routes"`
	} `json:"listeners"`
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

func TestSmokeStatusShowsARealListenerThatRelaysToTheActiveNode(t *testing.T) {
	// Two fake brokers: a1 answers as the active node, a2 as the standby.
	semp1, semp2 := pairedPort(t)
	back1, back2 := pairedPort(t)
	clock := model.NewSystemClock()
	n1, n2 := fakebroker.New(clock, nil), fakebroker.New(clock, nil)
	n2.Update(func(s *fakebroker.Script) {
		s.Redundancy = fakebroker.NewRedundancy("Backup")
		s.Redundancy.SetActivities(string(model.ActivityLocalInactive), string(model.ActivityShutdown))
	})
	for _, n := range []struct {
		node *fakebroker.Node
		l    *net.TCPListener
	}{{n1, semp1}, {n2, semp2}} {
		if err := n.node.Start(n.l); err != nil {
			t.Fatalf("start fake broker: %v", err)
		}
		t.Cleanup(func() { _ = n.node.Close() })
	}
	b1, b2 := fakebroker.NewBackend(fakebroker.BackendAnnounce, "a1"), fakebroker.NewBackend(fakebroker.BackendAnnounce, "a2")
	b1.Start(back1)
	b2.Start(back2)
	t.Cleanup(func() { _ = b1.Close(); _ = b2.Close() })

	sempPort := semp1.Addr().(*net.TCPAddr).Port
	backPort := back1.Addr().(*net.TCPAddr).Port
	logs := &logBuffer{}
	var mu sync.Mutex
	socks := map[string]*net.TCPListener{}

	var p app.Process
	p.Build = model.BuildInfo{Version: "smoke", Commit: "test"}
	p.ConfigPath = "/etc/solace-proxy/config.yaml"
	p.ReadFile = func(string) ([]byte, error) { return []byte(fmt.Sprintf(configText, sempPort, backPort)), nil }
	p.Files = config.Reader{
		Secret: func(path string) (secret.Secret, error) {
			if strings.HasSuffix(path, "username") {
				return secret.New(fakebroker.DefaultUsername), nil
			}
			return secret.New(fakebroker.DefaultPassword), nil
		},
		File: func(string) ([]byte, error) { return nil, errors.New("no CA file in this test") },
	}
	p.Hostname = func() (string, error) { return "smoke-host", nil }
	p.Listen = func(_ context.Context, bind string, _ model.KeepaliveLeg) (proxy.Socket, error) {
		l := testkit.Listen(t)
		mu.Lock()
		socks[bind] = l
		mu.Unlock()
		return l, nil
	}
	p.Clock = clock
	p.WallClock = clock
	p.LogWriter = logs
	p.Dialer = proxy.NewDialer()
	p.Resolver = resolver{}
	p.Sys = sysinfo.OS()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, p) }()

	bound := func(bind string) *net.TCPListener {
		deadline := time.Now().Add(testkit.Wait)
		for {
			mu.Lock()
			l := socks[bind]
			mu.Unlock()
			if l != nil {
				return l
			}
			select {
			case err := <-done:
				t.Fatalf("Run ended before binding %s: %v\nlog:\n%s", bind, err, logs.String())
			case <-time.After(time.Millisecond):
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s was not bound within %v\nlog:\n%s", bind, testkit.Wait, logs.String())
			}
		}
	}
	adminURL := "http://" + testkit.Addr(bound("127.0.0.1:9900"))
	proxyAddr := testkit.Addr(bound("127.0.0.1:55555"))
	client := &http.Client{Timeout: 5 * time.Second}

	// Ready after the warm-up: two rounds, about three seconds.
	deadline := time.Now().Add(30 * time.Second)
	for {
		code, _, err := fetch(client, adminURL+"/readyz")
		if err == nil && code == http.StatusOK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("/readyz was not 200 within 30s (last: %d, %v)\nlog:\n%s", code, err, logs.String())
		}
		time.Sleep(100 * time.Millisecond)
	}

	readStatus := func() status {
		t.Helper()
		code, body, err := fetch(client, adminURL+"/status")
		if err != nil || code != http.StatusOK {
			t.Fatalf("/status = %d, %v", code, err)
		}
		var s status
		if err := json.Unmarshal(body, &s); err != nil {
			t.Fatalf("/status is not JSON: %v\n%s", err, body)
		}
		return s
	}
	s := readStatus()
	if len(s.Listeners) != 1 || s.Listeners[0].Name != "smf" || s.Listeners[0].Bind != "127.0.0.1:55555" ||
		s.Listeners[0].Protocol != "tcp" || len(s.Listeners[0].Routes) != 1 {
		t.Fatalf("/status listeners = %+v, want the one configured listener", s.Listeners)
	}
	route := s.Listeners[0].Routes[0]
	if !s.Ready || route.Outcome.State != "dial" || route.Outcome.Node != "site-a/a1" {
		t.Fatalf("ready %v, route %+v, want a dial of site-a/a1", s.Ready, route.Outcome)
	}
	if route.Counters.TargetChanges != 1 {
		t.Errorf("target changes = %d, want 1 (the first dial)", route.Counters.TargetChanges)
	}

	// A client through the real listener reaches the active node's backend.
	c := testkit.Dial(t, proxyAddr, testkit.Wait)
	if err := c.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || line != "a1\n" {
		t.Fatalf("the backend announced %q, %v, want a1", line, err)
	}
	if s = readStatus(); s.Listeners[0].Open != 1 || s.Listeners[0].Routes[0].Counters.Connections != 1 {
		t.Fatalf("/status open %d, connections %d, want 1 and 1", s.Listeners[0].Open, s.Listeners[0].Routes[0].Counters.Connections)
	}
	if b2.Accepted() != 0 {
		t.Errorf("the standby backend accepted %d connections, want 0", b2.Accepted())
	}

	// A stop ends the open connection, every listener and the run itself.
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run = %v, want nil after the stop\nlog:\n%s", err, logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("Run did not return within 30s of the stop\nlog:\n%s", logs.String())
	}
	// The stop is graceful: the client sees a FIN, not a reset or a timeout.
	if err := c.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatal(err)
	}
	if _, err = bufio.NewReader(c).ReadString('\n'); err != io.EOF {
		t.Errorf("the client connection saw %v after the stop, want a clean close (io.EOF)", err)
	}
	if _, err := net.DialTimeout("tcp", proxyAddr, time.Second); err == nil {
		t.Errorf("the listener still accepts after the stop")
	}
}
