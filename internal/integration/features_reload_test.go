package integration

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// ftReloadStatus is what /status says about the config and the last reload.
type ftReloadStatus struct {
	ConfigHash string `json:"config_hash"`
	Reload     struct {
		Result     string `json:"result"`
		At         string `json:"at"`
		ConfigHash string `json:"config_hash"`
	} `json:"reload"`
}

func ftReload(h *harness) ftReloadStatus {
	h.t.Helper()
	code, body := h.Get("/status")
	var s ftReloadStatus
	if err := json.Unmarshal([]byte(body), &s); code != 200 || err != nil {
		h.fail("/status = %d, %v", code, err)
	}
	return s
}

// ftOpen is connections_open of a listener and whether the series exists.
func ftOpen(h *harness, listener string) (float64, bool) {
	h.t.Helper()
	v, ok := h.Metrics()[fmt.Sprintf(`solace_proxy_connections_open{listener="%s"}`, listener)]
	return v, ok
}

// ftExpectRefusedDial requires that nothing listens at addr.
func ftExpectRefusedDial(h *harness, addr string) {
	h.t.Helper()
	conn, err := net.DialTimeout("tcp", addr, testkit.Wait)
	if err == nil {
		_ = conn.Close()
		h.fail("t=%v: a connect to the closed listener at %s succeeded", h.T(), addr)
	}
}

// Reload under traffic (design 7): a listener changes its VPN, one listener is
// removed and one added. Open connections go on relaying, new ones follow the
// new config. A rejected config changes nothing and shows in /status and in
// reload_total.
func TestIntegrationReloadUnderTraffic(t *testing.T) {
	nodes := []string{"a1", "b1"}
	vpns := []string{"orders", "payments"}
	first := configYAML(model.ModeDR, nodes, vpns,
		listenerYAML("smf", 0, "orders"), listenerYAML("old", 1, "orders"))
	second := configYAML(model.ModeDR, nodes, vpns,
		listenerYAML("smf", 0, "payments"), listenerYAML("new", 2, "orders"))
	h := startHarness(t, options{
		config: first,
		nodes:  nodes,
		before: func(h *harness) {
			h.VPN("a1", "payments", model.LocalStatusStandby)
			h.VPN("b1", "payments", model.LocalStatusUp)
		},
	})
	h.Step()
	onSMF := h.ExpectNode("smf", "a1")
	onOld := h.ExpectNode("old", "a1")
	oldAddr, smfAddr := h.Addr("old"), h.Addr("smf")
	// A kept bind keeps its socket (design 7).
	sameSocket := func() {
		t.Helper()
		if got := h.Addr("smf"); got != smfAddr {
			t.Errorf("t=%v: smf is at %s, want the same socket at %s", h.T(), got, smfAddr)
		}
	}
	onSMF.ExpectRelays()
	onOld.ExpectRelays()

	if !h.Reload(second) {
		h.fail("the reload was rejected")
	}
	sameSocket()
	onSMF.ExpectRelays()
	onOld.ExpectRelays()
	onPayments := h.ExpectNode("smf", "b1")
	h.ExpectNode("new", "a1").ExpectRelays()
	ftExpectRefusedDial(h, oldAddr)
	if n, ok := ftOpen(h, "old"); !ok || n != 1 {
		t.Errorf("connections_open of the removed listener = %v (present %v), want 1 while its connection is open", n, ok)
	}
	accepted := ftReload(h)
	if accepted.Reload.Result != string(model.ReloadResultOK) || accepted.Reload.At == "" {
		t.Errorf("/status reload = %+v, want ok with a time", accepted.Reload)
	}

	// A change of admin.bind needs a restart, so the whole file is rejected,
	// the change of a VPN in it too.
	bad := strings.Replace(first, `bind: "127.0.0.1:9900"`, `bind: "127.0.0.1:9901"`, 1)
	if h.Reload(bad) {
		h.fail("a reload that changes admin.bind was accepted")
	}
	sameSocket()
	rejected := ftReload(h)
	if rejected.ConfigHash != accepted.ConfigHash {
		t.Errorf("config_hash changed from %s to %s on a rejected reload", accepted.ConfigHash, rejected.ConfigHash)
	}
	if want := config.Hash([]byte(h.configText())); rejected.Reload.Result != string(model.ReloadResultRejected) ||
		rejected.Reload.ConfigHash != want {
		t.Errorf("/status reload = %+v, want rejected with the hash of the rejected file %s", rejected.Reload, want)
	}
	metrics := h.Metrics()
	for result, want := range map[string]float64{"ok": 1, "rejected": 1} {
		series := fmt.Sprintf(`solace_proxy_reload_total{result="%s"}`, result)
		if metrics[series] != want {
			t.Errorf("%s = %v, want %v", series, metrics[series], want)
		}
	}
	if n := len(h.logs.Lines("level=ERROR", `msg="reload rejected`, "admin.bind")); n != 1 {
		t.Errorf("%d ERROR lines that name admin.bind, want 1", n)
	}
	h.ExpectNode("smf", "b1")
	h.ExpectNode("new", "a1")
	ftExpectRefusedDial(h, oldAddr)
	onSMF.ExpectRelays()
	onOld.ExpectRelays()
	onPayments.ExpectRelays()

	// The series of the removed listener goes once its last connection ends.
	onOld.Close()
	h.wait("the connections_open series of the removed listener to go", func() bool {
		_, ok := ftOpen(h, "old")
		return !ok
	})
}

// ftLine makes one connection to addr and returns the node it announces. It
// uses nothing of the harness, so any goroutine may call it.
func ftLine(addr string) (string, error) {
	conn, err := net.DialTimeout("tcp", addr, testkit.Wait)
	if err != nil {
		return "", err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	return strings.TrimSuffix(line, "\n"), err
}

// Traffic through the reload itself (design 7, E52): while smf goes back and
// forth between two configs, an open connection echoes and new ones are made.
// The two differ in the VPN and the backend port of smf, so a connection that
// took the table of one and the snapshot of the other reaches a backend that
// neither names: "mixed" at a1, "b1" at b1.
func TestIntegrationReloadWhileBytesFlow(t *testing.T) {
	const reloads, dialers = 10, 3
	nodes := []string{"a1", "b1"}
	vpns := []string{"orders", "payments"}
	other := groupListeners(t, ipA1, ipB1)
	for i, name := range []string{"mixed", "b1-payments"} {
		backend := fakebroker.NewBackend(fakebroker.BackendEcho, name)
		backend.Start(announcing{Listener: other[i], name: name})
		t.Cleanup(func() { _ = backend.Close() })
	}
	// The cap is far above what the dialers can leave open.
	cfgText := func(listener string) string {
		return strings.Replace(configYAML(model.ModeDR, nodes, vpns, listener),
			"max_connections: 100", "max_connections: 1000", 1)
	}
	first := cfgText(listenerYAML("smf", 0, "orders"))
	second := cfgText(strings.Replace(listenerYAML("smf", 0, "payments"),
		backendPortMark, strconv.Itoa(other[0].Addr().(*net.TCPAddr).Port), 1))
	h := startHarness(t, options{
		config: first,
		nodes:  nodes,
		before: func(h *harness) {
			h.VPN("a1", "payments", model.LocalStatusStandby)
			h.VPN("b1", "payments", model.LocalStatusUp)
		},
	})
	h.Step()
	addr := h.Addr("smf")
	established := h.ExpectNode("smf", "a1")

	// The goroutines report with t.Errorf only and are joined before the
	// harness stops.
	var echoed, dialled atomic.Int64
	var wg sync.WaitGroup
	var once sync.Once
	stop := make(chan struct{})
	halt := func() {
		once.Do(func() { close(stop) })
		wg.Wait()
	}
	t.Cleanup(halt)
	running := func() bool {
		select {
		case <-stop:
			return false
		default:
			return true
		}
	}
	wg.Add(1 + dialers)
	go func() {
		defer wg.Done()
		for i := 1; running(); i++ {
			want := fmt.Sprintf("echo %d\n", i)
			if _, err := io.WriteString(established.conn, want); err != nil {
				t.Errorf("write on the open connection: %v", err)
				return
			}
			if got, err := established.readLine(); err != nil || got != want {
				t.Errorf("the open connection answered %q, %v, want the echo %q", got, err, want)
				return
			}
			echoed.Add(1)
		}
	}()
	for range dialers {
		go func() {
			defer wg.Done()
			for running() {
				line, err := ftLine(addr)
				reached := err == nil && (line == "a1" || line == "b1-payments")
				if !reached && !proxy.IsReset(err) {
					t.Errorf("a new connection read %q, %v; want a1, b1-payments or a reset", line, err)
					return
				}
				dialled.Add(1)
			}
		}()
	}

	// Before each reload, and after the last, both kinds of traffic have gone
	// on since the reload before.
	var lastEchoed, lastDialled int64
	flows := func() {
		t.Helper()
		h.wait("bytes to be echoed and connections to be made", func() bool {
			return echoed.Load() > lastEchoed && dialled.Load() > lastDialled
		})
		lastEchoed, lastDialled = echoed.Load(), dialled.Load()
	}
	for range reloads {
		for _, next := range []struct{ config, node string }{{second, "b1-payments"}, {first, "a1"}} {
			flows()
			if !h.Reload(next.config) {
				h.fail("the reload was rejected")
			}
			if line, err := ftLine(addr); err != nil || line != next.node {
				h.fail("a connection after the reload read %q, %v; want %s", line, err, next.node)
			}
		}
	}
	flows()
	halt()
	for reason, n := range h.Rejects("smf") {
		if reason != model.RejectStarting && n != 0 {
			t.Errorf("%v connections were refused with %s, want none but starting", n, reason)
		}
	}
	established.ExpectRelays()
}

// A reload that lowers probes.interval from 30 s to 3 s, 20 s after a round
// (design 4.2, E38): the watchdog counts from the restart of the ticker, not
// from that round, so it marks nothing; every later round is applied and no
// route refuses because of the reload. The state store is the real one.
func TestIntegrationReloadThatLowersTheIntervalLosesNoRound(t *testing.T) {
	nodes := []string{"a1", "a2"}
	base := configYAML(model.ModeHA, nodes, nil, listenerYAML("smf", 0, ""))
	slow := strings.Replace(base, "probes:\n", "probes:\n  interval: 30s\n", 1)
	fast := strings.Replace(base, "probes:\n", "probes:\n  interval: 3s\n", 1)
	h := startHarness(t, options{config: slow, nodes: nodes})
	h.Step()
	h.Zero()
	h.ExpectSite("site-a", "resolved", "a1", "")
	established := h.ExpectNode("smf", "a1")
	h.At(20 * time.Second)
	last := h.Status().Round.Number

	// Reload returns when the round at the commit is published.
	if !h.Reload(fast) {
		h.fail("the reload was rejected")
	}
	applied := func(want uint64) {
		t.Helper()
		if r := h.Status().Round; r.Number != want || r.Synthetic {
			h.fail("t=%v: the newest round is %d, synthetic %v; want the real round %d", h.T(), r.Number, r.Synthetic, want)
		}
		if marks := ftMarks(h); len(marks) != 0 {
			h.fail("t=%v: the watchdog marked a round after the reload: %q", h.T(), marks)
		}
		h.ExpectSite("site-a", "resolved", "a1", "")
		h.ExpectNode("smf", "a1")
	}
	applied(last + 1)
	for i := uint64(2); i <= 7; i++ {
		h.Step()
		applied(last + i)
	}
	for reason, n := range h.Rejects("smf") {
		if n != 0 {
			t.Errorf("%v connections were refused with %s, want none", n, reason)
		}
	}
	h.wait("/healthz to be 200 at the new interval", func() bool {
		code, _ := h.Get("/healthz")
		return code == 200
	})

	// The rounds are applied, not only counted: a failover is followed.
	h.Failover("a1", "a2")
	h.Step()
	h.Step()
	h.ExpectSite("site-a", "resolved", "a2", "")
	h.ExpectNode("smf", "a2")
	established.ExpectRelays()
}
