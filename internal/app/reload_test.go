package app

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/probe"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/testkit"
)

const (
	userFile = "/run/secrets/semp-username"
	passFile = "/run/secrets/semp-password"
	smfLine  = `  - { name: smf, bind: "127.0.0.1:55555", protocol: tcp, backend_port: 55555 }` + "\n"
	smf2Line = `  - { name: smf2, bind: "127.0.0.1:55556", protocol: tcp, backend_port: 55555 }` + "\n"
)

// listenersCfg is cfg with the two listeners of baseConfig replaced by lines.
func listenersCfg(cfg string, lines ...string) string {
	return strings.Replace(cfg, smfLine+smf2Line, strings.Join(lines, ""), 1)
}

// recRedirect records every dial and connects to one fixed local address.
type recRedirect struct {
	addr  string
	mu    sync.Mutex
	specs []model.DialSpec
}

func (d *recRedirect) DialContext(ctx context.Context, spec model.DialSpec) (net.Conn, error) {
	d.mu.Lock()
	d.specs = append(d.specs, spec)
	d.mu.Unlock()
	var nd net.Dialer
	return nd.DialContext(ctx, "tcp", d.addr)
}

func (d *recRedirect) dials() []model.DialSpec {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]model.DialSpec(nil), d.specs...)
}

// reloadLive is a live instance whose reloads the test drives with SIGHUP.
type reloadLive struct {
	*live
	dial *recRedirect
}

func startReload(t *testing.T, cfg string) *reloadLive { return startReloadWith(t, cfg, nil) }

// startReloadWith lets a test change the rig before the instance starts. The
// credential files have content, so that the watcher can read them.
func startReloadWith(t *testing.T, cfg string, prep func(*rig)) *reloadLive {
	t.Helper()
	r := newRig(t, cfg)
	up := testkit.Listen(t)
	d := &recRedirect{addr: testkit.Addr(up)}
	r.proc.Dialer = d
	r.putFile(userFile, "user-1")
	r.putFile(passFile, "pass-1")
	if prep != nil {
		prep(r)
	}
	a := r.up()
	round(a, 1, "A", "N")
	round(a, 2, "A", "N")
	return &reloadLive{live: &live{t: t, r: r, a: a, up: up}, dial: d}
}

// openAt connects a client to the listener on bind and returns both ends of
// the relayed connection.
func (l *reloadLive) openAt(bind string) (client, upstream net.Conn) {
	l.t.Helper()
	client = testkit.Dial(l.t, testkit.Addr(l.r.sock(bind)), testkit.Wait)
	upstream = testkit.Accept(l.t, l.up, testkit.Wait)
	relays(l.t, client, upstream)
	return client, upstream
}

// outcomes counts the reloads that ended, accepted or rejected.
func (l *reloadLive) outcomes() int {
	return len(l.r.log.lines("component=app", `msg="reload accepted"`)) + len(l.r.log.lines("component=app", `msg="reload rejected`))
}

func (l *reloadLive) hup() { l.r.hup <- syscall.SIGHUP }

// hupWait sends a SIGHUP and waits for the outcome of one more reload.
func (l *reloadLive) hupWait() {
	l.t.Helper()
	n := l.outcomes()
	l.hup()
	eventually(l.t, "the reload outcome", func() bool { return l.outcomes() > n })
}

// reload puts cfg in the config file and reloads by SIGHUP.
func (l *reloadLive) reload(cfg string) {
	l.t.Helper()
	l.r.setConfig(cfg)
	l.hupWait()
}

// advance moves the control clock by d, as the watcher's ticker sees it.
func (l *reloadLive) advance(d time.Duration) { l.r.clock.Advance(d) }

func (l *reloadLive) debugLines() int {
	return len(l.r.log.lines("level=DEBUG", "reload watcher: the files changed"))
}

type statusReload struct {
	ConfigHash string `json:"config_hash"`
	Reload     struct {
		Result     string `json:"result"`
		At         string `json:"at"`
		ConfigHash string `json:"config_hash"`
	} `json:"reload"`
}

func (l *reloadLive) status() statusReload {
	l.t.Helper()
	_, body := get(l.t, l.a, "/status")
	var s statusReload
	if err := json.Unmarshal([]byte(body), &s); err != nil {
		l.t.Fatalf("/status is not JSON: %v\n%s", err, body)
	}
	return s
}

// scrape returns the value of the /metrics line that starts with series.
func scrape(t *testing.T, a *instance, series string) (float64, bool) {
	t.Helper()
	_, body := get(t, a, "/metrics")
	for _, line := range strings.Split(body, "\n") {
		if rest, ok := strings.CutPrefix(line, series+" "); ok {
			v, err := strconv.ParseFloat(rest, 64)
			if err != nil {
				t.Fatalf("metric %s has value %q", series, rest)
			}
			return v, true
		}
	}
	return 0, false
}

func reloadCount(t *testing.T, a *instance, result string) float64 {
	t.Helper()
	v, ok := scrape(t, a, `solace_proxy_reload_total{result="`+result+`"}`)
	if !ok {
		t.Fatalf("reload_total{result=%q} is not exported", result)
	}
	return v
}

// Design 7, the first row of the table: a listener that keeps its bind has its
// route table swapped, and the connections that are open stay. The INFO
// summary says what changed and the two hashes; /status and the counter show
// the result.
func TestReloadSwapsTheRouteTableAndKeepsAnEstablishedConnection(t *testing.T) {
	l := startReload(t, baseConfig)
	client, upstream := l.open()
	oldHash := l.a.confHash()
	next := listenersCfg(baseConfig, strings.Replace(smfLine, "backend_port: 55555", "backend_port: 55600", 1), smf2Line)
	l.reload(next)

	relays(t, client, upstream) // established: untouched
	_ = testkit.Dial(t, testkit.Addr(l.r.sock("127.0.0.1:55555")), testkit.Wait)
	testkit.Accept(t, l.up, testkit.Wait)
	if d := l.dial.dials(); len(d) != 2 || d[1].Addr.String() != "192.0.2.1:55600" {
		t.Fatalf("dials = %+v, want the second one to the new backend port 55600", d)
	}
	newHash := config.Hash([]byte(next))
	if got := l.r.log.lines("level=INFO", `msg="reload accepted"`, "trigger=sighup", "listeners_changed=127.0.0.1:55555",
		"old_hash="+oldHash, "new_hash="+newHash); len(got) != 1 {
		t.Fatalf("the reload summary line is missing or doubled:\n%s", l.r.log.String())
	}
	if got := l.r.log.lines("level=INFO", `msg="reload accepted"`, `listeners_added=""`, `listeners_removed=""`); len(got) != 1 {
		t.Errorf("the summary lacks the empty added and removed fields:\n%s", l.r.log.String())
	}
	if s := l.status(); s.ConfigHash != newHash || s.Reload.Result != "ok" || s.Reload.ConfigHash != newHash || s.Reload.At == "" {
		t.Errorf("/status after the reload = %+v, want result ok and the hash of the new file %s", s, newHash)
	}
	if ok, rej := reloadCount(t, l.a, "ok"), reloadCount(t, l.a, "rejected"); ok != 1 || rej != 0 {
		t.Errorf("reload_total ok %v rejected %v, want 1 and 0", ok, rej)
	}
}

// Design 7 table rows 2 and 3: an added bind is a new socket, a removed bind
// closes its socket and its connections go on until they end. The heartbeats
// follow the loops, and connections_open of the removed listener is forgotten
// when its last connection ends.
func TestReloadAddsAndRemovesListenersAndForgetsTheGaugeOfAClosedOne(t *testing.T) {
	l := startReload(t, baseConfig)
	client, upstream := l.openAt("127.0.0.1:55556")
	extra := `  - { name: extra, bind: "127.0.0.1:55557", protocol: tcp, backend_port: 55555 }` + "\n"
	l.reload(listenersCfg(baseConfig, smfLine, extra))

	socketClosed(t, l.r.sock("127.0.0.1:55556"))
	relays(t, client, upstream)
	if v, ok := scrape(t, l.a, `solace_proxy_connections_open{listener="smf2"}`); !ok || v != 1 {
		t.Fatalf("connections_open of the removed listener with one connection = %v, %v, want 1", v, ok)
	}
	c3, u3 := l.openAt("127.0.0.1:55557") // the new socket serves at once, with no round in between
	_, _ = c3, u3
	var names []string
	for _, h := range l.a.beats.Heartbeats() {
		names = append(names, h.Name())
	}
	if want := "rounds,watchdog,accept-127.0.0.1:55555,accept-127.0.0.1:55557"; strings.Join(names, ",") != want {
		t.Errorf("heartbeats = %v, want %s", names, want)
	}
	if got := l.r.log.lines(`msg="reload accepted"`, "listeners_added=127.0.0.1:55557", "listeners_removed=127.0.0.1:55556"); len(got) != 1 {
		t.Errorf("summary:\n%s", l.r.log.String())
	}
	_ = client.Close()
	_ = upstream.Close()
	eventually(t, "the series of the closed listener to go", func() bool {
		_, ok := scrape(t, l.a, `solace_proxy_connections_open{listener="smf2"}`)
		return !ok
	})
}

// Design 7, the rejection: the running config, tables and counters stay, the
// error list is logged once, the counter and /status say rejected, and the
// hash shown is the one of the rejected file.
func TestReloadRejectedChangesNothingAndSaysSo(t *testing.T) {
	l := startReload(t, baseConfig)
	client, upstream := l.open()
	before, oldHash := l.a.conf(), l.a.confHash()
	bad := strings.Replace(baseConfig, "group: test-group", "group: other-group", 1)
	l.reload(bad)

	if got := l.r.log.lines("level=ERROR", `msg="reload rejected`, "group changed", "config_hash="+config.Hash([]byte(bad))); len(got) != 1 {
		t.Fatalf("want one ERROR line with the error and the hash:\n%s", l.r.log.String())
	}
	if l.a.conf() != before || l.a.confHash() != oldHash {
		t.Error("a rejected reload changed the config in force")
	}
	s := l.status()
	if s.ConfigHash != oldHash || s.Reload.Result != "rejected" || s.Reload.ConfigHash != config.Hash([]byte(bad)) {
		t.Errorf("/status = %+v, want the old hash on top and the rejected file's hash in reload", s)
	}
	if ok, rej := reloadCount(t, l.a, "ok"), reloadCount(t, l.a, "rejected"); ok != 0 || rej != 1 {
		t.Errorf("reload_total ok %v rejected %v, want 0 and 1", ok, rej)
	}
	relays(t, client, upstream)
	_ = testkit.Dial(t, testkit.Addr(l.r.sock("127.0.0.1:55555")), testkit.Wait)
	testkit.Accept(t, l.up, testkit.Wait)
	if d := l.dial.dials(); len(d) != 2 || d[1].Addr.String() != "192.0.2.1:55555" {
		t.Errorf("dials = %+v, want the tables as before", d)
	}
	// A config file that cannot be read is a rejection too, with no hash.
	l.a.p.ReadFile = func(string) ([]byte, error) { return nil, errors.New("gone") }
	l.hupWait()
	if got := l.r.log.lines(`msg="reload rejected`, "cannot read the config file", "gone"); len(got) != 1 {
		t.Errorf("unreadable config file:\n%s", l.r.log.String())
	}
	if s := l.status(); s.Reload.Result != "rejected" || s.Reload.ConfigHash != "" {
		t.Errorf("/status = %+v, want rejected with no hash", s)
	}
}

// A file that does not parse may hold a pasted secret, so no hash of it is
// shown or logged: a hash over otherwise known bytes can be guessed offline
// (E67).
func TestReloadOfAFileThatDoesNotParsePublishesNoHash(t *testing.T) {
	l := startReload(t, baseConfig)
	for i, bad := range []string{
		strings.Replace(baseConfig, "password_file: "+passFile, "password_file: hunter2", 1),
		withConfig("    password: hunter2\n", "", ""),
	} {
		l.reload(bad)
		got := l.r.log.lines("level=ERROR", `msg="reload rejected`)
		if len(got) != i+1 || strings.Contains(got[i], "config_hash") {
			t.Fatalf("want one ERROR line without a hash for each file:\n%s", l.r.log.String())
		}
		s := l.status()
		if s.Reload.Result != "rejected" || s.Reload.ConfigHash != "" {
			t.Errorf("/status = %+v, want rejected with no hash", s)
		}
		_, body := get(t, l.a, "/status")
		for _, needle := range []string{"hunter2", config.Hash([]byte(bad))} {
			if strings.Contains(l.r.log.String()+body, needle) {
				t.Errorf("%q appears in the log or in /status", needle)
			}
		}
	}
}

// Design 7 table, last row: mode, group, admin.bind and admin.pprof are
// restart changes.
func TestReloadRejectsAChangeThatNeedsARestart(t *testing.T) {
	l := startReload(t, baseConfig)
	before := l.a.conf()
	for _, c := range []struct{ key, cfg string }{
		{"group", strings.Replace(baseConfig, "group: test-group", "group: other-group", 1)},
		{"admin.bind", strings.Replace(baseConfig, `bind: "127.0.0.1:9900"`, `bind: "127.0.0.1:9901"`, 1)},
		{"admin.pprof", strings.Replace(baseConfig, `bind: "127.0.0.1:9900"`, "bind: \"127.0.0.1:9900\"\n  pprof: true", 1)},
		{"mode", drSNIConfig},
	} {
		l.reload(c.cfg)
		want := c.key + " changed, and a reload cannot apply it; restart the process"
		if !strings.Contains(strings.Join(l.r.log.lines(`msg="reload rejected`), "\n"), want) {
			t.Errorf("%s: no rejection says %q:\n%s", c.key, want, l.r.log.String())
		}
		if l.a.conf() != before {
			t.Errorf("%s: the config in force changed", c.key)
		}
	}
	if len(l.r.binds) != 3 {
		t.Errorf("sockets bound = %v, want the start's three only", l.r.binds)
	}
}

// A respelled wildcard bind (0.0.0.0 and [::] open one dual-stack socket) is
// an added and a removed bind that need the same socket: the new one cannot be
// bound while the old is open. The reload is rejected with a message that says
// what changed and that a restart applies it, not with "address in use".
func TestReloadRejectsARespelledWildcardBindWithTheRestartMessage(t *testing.T) {
	start := listenersCfg(baseConfig, `  - { name: smf, bind: "0.0.0.0:55600", protocol: tcp, backend_port: 55555 }`+"\n", smf2Line)
	l := startReload(t, start)
	l.reload(strings.Replace(start, `"0.0.0.0:55600"`, `"[::]:55600"`, 1))
	got := l.r.log.lines(`msg="reload rejected`, `[::]:55600`, `0.0.0.0:55600`, "restart the process to apply it")
	if len(got) != 1 {
		t.Fatalf("want one rejection that names both spellings and the restart:\n%s", l.r.log.String())
	}
	if strings.Contains(got[0], "in use") {
		t.Errorf("the rejection is the bare OS error: %s", got[0])
	}
	if len(l.r.binds) != 3 {
		t.Errorf("binds = %v: the reload must not try to bind", l.r.binds)
	}
}

// Prepare: a bind that fails closes what was bound before it and rejects the
// reload; everything runs as before.
func TestReloadFailedBindClosesWhatWasBoundAndChangesNothing(t *testing.T) {
	l := startReload(t, baseConfig)
	before, tables := l.a.conf(), l.a.tableStore.Load()
	var applied atomic.Int64
	apply := l.a.applyProbes
	l.a.applyProbes = func(p *probe.Prepared) error {
		applied.Add(1)
		return apply(p)
	}
	l.r.listen = func(bind string) (proxy.Socket, error) {
		if bind == "127.0.0.1:55558" {
			return nil, errors.New("address already in use")
		}
		s := testkit.Listen(l.t)
		l.r.socks[bind] = s
		return s, nil
	}
	a1 := `  - { name: a1x, bind: "127.0.0.1:55557", protocol: tcp, backend_port: 55555 }` + "\n"
	a2 := `  - { name: a2x, bind: "127.0.0.1:55558", protocol: tcp, backend_port: 55555 }` + "\n"
	// The routes and the probe set of the candidate differ too, so that a
	// swap before the binds would be seen.
	moved := strings.Replace(smfLine, "backend_port: 55555", "backend_port: 55600", 1)
	next := strings.Replace(baseConfig, "a1.example.test", "a1-moved.example.test", 1)
	l.reload(listenersCfg(next, moved, smf2Line, a1, a2))

	if got := l.r.log.lines(`msg="reload rejected`, "127.0.0.1:55558", "address already in use", "the running sockets stay"); len(got) != 1 {
		t.Fatalf("rejection:\n%s", l.r.log.String())
	}
	socketClosed(t, l.r.sock("127.0.0.1:55557")) // bound first, closed again
	if l.a.conf() != before || len(l.a.activeLoops()) != 2 {
		t.Error("a rejected prepare changed the running state")
	}
	if l.a.tableStore.Load() != tables || applied.Load() != 0 {
		t.Errorf("a rejected prepare swapped the route tables or handed %d probe sets over", applied.Load())
	}
	l.openAt("127.0.0.1:55555")
	l.openAt("127.0.0.1:55556")
	if d := l.dial.dials(); len(d) != 2 || d[0].Addr.String() != "192.0.2.1:55555" {
		t.Errorf("dials = %+v, want the first to the backend port and the node as before", d)
	}
	if got := l.r.log.lines(`msg="reload accepted"`); len(got) != 0 {
		t.Errorf("accepted:\n%s", l.r.log.String())
	}
}

// The commit cannot fail because prepare checks what the commit calls. Each
// refusal here is one the validation of the file does not reach, so the test
// calls prepare on a candidate that it builds.
func TestPrepareRefusesWhatTheCommitCouldNotApply(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	old := a.cur.Load()
	for _, c := range []struct {
		name   string
		mutate func(*config.Config)
		want   string
	}{
		{"duplicate bind", func(c *config.Config) {
			c.Listeners = append([]model.ListenerSpec(nil), c.Listeners...)
			c.Listeners[1].Bind = c.Listeners[0].Bind
		}, "route tables"},
		{"mode", func(c *config.Config) { c.Mode = model.ModeDR }, "mode changed"},
		{"state settings", func(c *config.Config) { c.Probes.Interval = 0 }, "state settings"},
		{"log.connections", func(c *config.Config) { c.Log.Connections = "sometimes" }, "log.connections"},
	} {
		cp := *old.cfg
		c.mutate(&cp)
		p, err := a.prepareReload(old, &candidate{cfg: &cp, queued: &queue{}})
		if err == nil || p != nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: prepare = %v, %v, want an error with %q", c.name, p, err, c.want)
		}
	}

	// The probe set: a credential file that cannot be read now.
	r.secretFail = func(int64) error { return errors.New("denied") }
	if _, err := a.prepareReload(old, &candidate{cfg: old.cfg, queued: &queue{}}); err == nil ||
		!strings.Contains(err.Error(), "denied") || !strings.Contains(err.Error(), "the running probe set stays") {
		t.Errorf("prepare with an unreadable credential = %v, want the prober's refusal", err)
	}
	r.secretFail = nil

	// A new bind that the host refuses, and one whose accept loop cannot be
	// built; each closes the socket that was bound.
	added := *old.cfg
	extra := added.Listeners[0]
	extra.Name, extra.Bind = "x", "127.0.0.1:55600"
	added.Listeners = append(append([]model.ListenerSpec(nil), added.Listeners...), extra)
	cand := &candidate{cfg: &added, delta: config.Delta{Added: []string{extra.Bind}}, queued: &queue{}}
	r.listen = func(string) (proxy.Socket, error) { return nil, errors.New("no such address") }
	if _, err := a.prepareReload(old, cand); err == nil || !strings.Contains(err.Error(), "no such address") {
		t.Errorf("prepare with a bind that fails = %v", err)
	}
	r.listen = nil
	wall := a.p.WallClock
	a.p.WallClock = nil
	_, err := a.prepareReload(old, cand)
	a.p.WallClock = wall
	if err == nil || !strings.Contains(err.Error(), "no clock given") {
		t.Errorf("prepare with an accept loop that cannot be built = %v", err)
	}
	socketClosed(t, r.sock(extra.Bind))
}

// Design 7 step 1: the self-checks run against the new limits, and
// limits.fd_check enforce rejects; warn goes on with the WARN line.
func TestReloadFdLimitUnderEnforceRejectsAndWarnAccepts(t *testing.T) {
	l := startReload(t, baseConfig)
	huge := withConfig("", "", "limits:\n  max_connections: 400000\n")
	l.reload(huge)
	if got := l.r.log.lines(`msg="reload rejected`, "limits.fd_check is enforce"); len(got) != 1 {
		t.Fatalf("rejection:\n%s", l.r.log.String())
	}
	if l.a.conf().Limits.MaxConnections == 400000 {
		t.Fatal("the rejected limit is in force")
	}
	l.reload(withConfig("", "", "limits:\n  max_connections: 400000\n  fd_check: warn\n"))
	if got := l.r.log.lines("level=WARN", "component=selfcheck", "the hard file descriptor limit"); len(got) != 1 {
		t.Errorf("want the WARN of the fd check after the accepted reload:\n%s", l.r.log.String())
	}
	if got := l.a.tableStore.Load().Settings().Limits.MaxConnections; got != 400000 {
		t.Errorf("the route tables carry max_connections %d, want 400000", got)
	}
}

// New limits, log level and log.connections apply, the opt-ins are warned at
// every load, and the last-load gauge moves to the time of the reload.
func TestReloadAppliesLimitsLogSettingsAndOptInsAndMovesTheLoadGauge(t *testing.T) {
	l := startReload(t, baseConfig)
	l.advance(100 * time.Second)
	next := withConfig("", "  tls:\n    insecure_skip_verify: true\n", "log:\n  level: debug\n  connections: all\nlimits:\n  max_connections: 777\n")
	l.reload(next)

	if got := l.a.tableStore.Load().Settings(); got.Limits.MaxConnections != 777 || got.LogConnections != model.LogConnectionsAll {
		t.Errorf("route table settings = %+v", got)
	}
	if l.a.logging.Connections() != model.LogConnectionsAll || !l.a.logging.Logger("x").Enabled(context.Background(), slog.LevelDebug) {
		t.Error("log.connections or log.level did not apply")
	}
	if got := l.r.log.lines("level=WARN", "named opt-in in use", "opt_in=probes.tls.insecure_skip_verify"); len(got) != 1 {
		t.Errorf("opt-in warning at the reload:\n%s", l.r.log.String())
	}
	if v, ok := scrape(t, l.a, "solace_proxy_tls_verify_disabled"); !ok || v != 1 {
		t.Errorf("tls_verify_disabled = %v, %v, want 1", v, ok)
	}
	want := float64(l.r.clock.Now().Unix())
	if v, ok := scrape(t, l.a, "solace_proxy_config_last_reload_success_timestamp_seconds"); !ok || v != want {
		t.Errorf("last reload success = %v, %v, want %v", v, ok, want)
	}
	if l.a.probeInterval() != 3*time.Second {
		t.Errorf("probeInterval = %v", l.a.probeInterval())
	}
}

// A reorder of the listeners is an empty Delta (identity is the bind), yet the
// route tables are rebuilt whole: the route indexes follow the new order and
// the state store re-evaluates against them, so both listeners still route.
func TestReloadOfReorderedListenersRebuildsTheTablesWhole(t *testing.T) {
	l := startReload(t, baseConfig)
	l.reload(listenersCfg(baseConfig, smf2Line, smfLine))
	if got := l.r.log.lines(`msg="reload accepted"`, `listeners_added=""`, `listeners_removed=""`, `listeners_changed=""`); len(got) != 1 {
		t.Fatalf("an empty delta is expected:\n%s", l.r.log.String())
	}
	tables := l.a.tableStore.Load().Tables()
	if len(tables) != 2 || tables[0].Listener() != "smf2" || tables[1].Listener() != "smf" ||
		tables[0].Routes()[0].Index != 0 || tables[1].Routes()[0].Index != 1 {
		t.Fatalf("tables are not in the new config order with their indexes: %+v", tables)
	}
	l.openAt("127.0.0.1:55555")
	l.openAt("127.0.0.1:55556")
}

// The route tables carry the configured nodes of the config in force, so a
// connection is dialled after the start, and after a reload that changes a
// node's identity once the node has answered again. Tables with other nodes
// than the state store's would refuse it with `starting` (E52).
func TestRouteTablesCarryTheNodesOfTheConfigInForce(t *testing.T) {
	l := startReload(t, baseConfig)
	l.openAt("127.0.0.1:55555")
	l.reload(strings.Replace(baseConfig, "host: a1.example.test }", "host: a1.example.test, probe_host: probe.example.test }", 1))
	if got := l.r.log.lines(`msg="reload accepted"`, "nodes_identity_changed=site-a/a1"); len(got) != 1 {
		t.Fatalf("summary:\n%s", l.r.log.String())
	}
	round(l.a, 3, "A", "N")
	round(l.a, 4, "A", "N")
	l.openAt("127.0.0.1:55555")
}

// allow_sources applies to new connections only (design 7 table, row 1).
func TestReloadAllowSourcesDeniesNewConnectionsAndKeepsOpenOnes(t *testing.T) {
	l := startReload(t, baseConfig)
	client, upstream := l.open()
	denied := strings.Replace(smfLine, "backend_port: 55555", `backend_port: 55555, allow_sources: ["10.0.0.0/8"]`, 1)
	l.reload(listenersCfg(baseConfig, denied, smf2Line))
	relays(t, client, upstream)
	expectReset(t, testkit.Addr(l.r.sock("127.0.0.1:55555")))
	if n := len(l.dial.dials()); n != 1 {
		t.Errorf("%d dials, want only the one of the connection before the reload", n)
	}
}

// drRound feeds one dr round as the prober would: a1 and b1 are HA-active,
// and every configured VPN is up at site-a, except billing, which is up at
// site-b. Its addresses are 192.0.2.1 (a1), .2 (a2), .11 (b1) and .12 (b2).
func drRound(a *instance, n uint64) {
	cfg := a.conf()
	tick := testkit.DefaultStart().Add(time.Duration(n) * cfg.Probes.Interval)
	res := model.RoundResult{Number: n, Tick: tick}
	for _, spec := range cfg.Nodes() {
		host := map[model.NodeName]string{"a1": "192.0.2.1", "a2": "192.0.2.2", "b1": "192.0.2.11", "b2": "192.0.2.12"}[spec.Name]
		p1 := model.P1Outcome{Result: model.ResultOK, End: tick, Role: "Primary",
			PrimaryActivity: string(model.ActivityLocalActive), BackupActivity: string(model.ActivityShutdown)}
		if spec.Name == "a2" || spec.Name == "b2" {
			p1.Role, p1.PrimaryActivity, p1.BackupActivity = "Backup", string(model.ActivityShutdown), string(model.ActivityLocalInactive)
		}
		p2a := model.P2aOutcome{Result: model.ResultOK, End: tick}
		for _, v := range cfg.VPNs {
			status := "Down"
			switch {
			case spec.Name == "a2" || spec.Name == "b2":
			case (v.Name == "billing") == (spec.Site == "site-b"):
				status = "Up"
			default:
				status = "Standby"
			}
			p2a.Entries = append(p2a.Entries, model.VPNEntry{VPN: v.Name, Kind: model.ReadingText, LocalStatus: status})
		}
		res.Nodes = append(res.Nodes, model.NodeResult{
			Node:      spec.ID(),
			Spec:      spec,
			Addresses: model.Addresses{Host: []netip.Addr{netip.MustParseAddr(host)}, LastGood: tick},
			P1:        p1,
			HasP2a:    true,
			P2a:       p2a,
		})
	}
	a.sink(res)
}

// sniHello sends a ClientHello for name; the proxy ends the connection.
func sniHello(t *testing.T, addr, name string) {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, testkit.Wait)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(testkit.Wait))
	hello := tls.Client(c, &tls.Config{ServerName: name, MinVersion: tls.VersionTLS12, InsecureSkipVerify: true}) // #nosec G402
	_ = hello.Handshake()
}

// A new VPN's route is in the swapped tables and starts with `starting` until
// the first round after the reload, while the other routes keep dialling
// (design 7; the rule itself is pinned in internal/state).
func TestReloadAddedVPNRouteStartsWithStarting(t *testing.T) {
	r := newRig(t, drSNIConfig)
	d := &recDialer{}
	r.proc.Dialer = d
	r.putFile(userFile, "u")
	r.putFile(passFile, "p")
	a := r.up()
	drRound(a, 1)
	drRound(a, 2)
	if code, body := get(t, a, "/readyz"); code != 200 {
		t.Fatalf("before the reload /readyz = %d %s", code, body)
	}
	l := &reloadLive{live: &live{t: t, r: r, a: a}}
	dials := func(want int, addr string) {
		t.Helper()
		eventually(t, "the dial", func() bool { return len(d.dials()) == want })
		if got := d.dials()[want-1].Addr.String(); got != addr {
			t.Errorf("dial %d went to %s, want %s", want, got, addr)
		}
	}
	tlsAddr := testkit.Addr(r.sock("127.0.0.1:55557"))
	sniHello(t, tlsAddr, "orders.example.test")
	dials(1, "192.0.2.1:55443")

	next := strings.Replace(drSNIConfig, "  - name: orders\n", "  - name: orders\n  - name: billing\n", 1)
	next = strings.Replace(next, "        - { host: orders.example.test, vpn: orders }\n",
		"        - { host: orders.example.test, vpn: orders }\n        - { host: billing.example.test, vpn: billing }\n", 1)
	l.reload(next)
	sniHello(t, tlsAddr, "billing.example.test")
	eventually(t, "the reject", func() bool {
		v, ok := scrape(t, a, `solace_proxy_connection_rejects_total{listener="tls",reason="starting"}`)
		return ok && v == 1
	})
	sniHello(t, tlsAddr, "orders.example.test")
	dials(2, "192.0.2.1:55443")

	drRound(a, 3)
	sniHello(t, tlsAddr, "billing.example.test")
	dials(3, "192.0.2.11:55443")
}

// drTwoVPNs is a dr config whose one listener routes to the VPN orders, which
// is active at site-a; drTwoVPNsSwitched routes it to billing, active at
// site-b, on another backend port.
const drTwoVPNs = `version: 1
mode: dr
group: test-group
sites:
  - name: site-a
    nodes:
      - { name: a1, host: a1.example.test }
      - { name: a2, host: a2.example.test }
  - name: site-b
    nodes:
      - { name: b1, host: b1.example.test }
      - { name: b2, host: b2.example.test }
probes:
  semp:
    username_file: /run/secrets/semp-username
    password_file: /run/secrets/semp-password
vpns:
  - name: orders
  - name: billing
listeners:
  - { name: smf, bind: "127.0.0.1:55555", protocol: tcp, backend_port: 55001, vpn: orders }
admin:
  bind: "127.0.0.1:9900"
`

// design 7 step 3: no connection mixes two configurations. Clients connect
// while reloads switch the VPN of the listener back and forth; every dial is
// the backend port of one config with the node of that same config, and every
// other connection is reset with `starting`.
func TestConnectionsNeverMixTwoConfigurationsUnderRace(t *testing.T) {
	switched := strings.Replace(drTwoVPNs, "backend_port: 55001, vpn: orders", "backend_port: 55002, vpn: billing", 1)
	r := newRig(t, drTwoVPNs)
	d := &recDialer{}
	r.proc.Dialer = d
	r.putFile(userFile, "u")
	r.putFile(passFile, "p")
	a := r.up()
	drRound(a, 1)
	drRound(a, 2)
	l := &reloadLive{live: &live{t: t, r: r, a: a}}
	addr := testkit.Addr(r.sock("127.0.0.1:55555"))

	var made atomic.Int64
	connect := func() {
		c, err := net.DialTimeout("tcp", addr, testkit.Wait)
		if err != nil {
			if !proxy.IsReset(err) {
				t.Errorf("dial %s: %v", addr, err)
				return
			}
			made.Add(1) // accepted and reset before the dial returned
			return
		}
		made.Add(1)
		_ = c.SetDeadline(time.Now().Add(testkit.Wait))
		_, _ = io.Copy(io.Discard, c) // until the proxy resets it
		_ = c.Close()
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				connect()
			}
		}()
	}
	for i := range 20 {
		if i%2 == 0 {
			l.reload(switched)
		} else {
			l.reload(drTwoVPNs)
		}
		connect() // after the commit: each config is dialled at least once
	}
	close(stop)
	wg.Wait()

	rejects := func(reason string) float64 {
		v, _ := scrape(t, a, `solace_proxy_connection_rejects_total{listener="smf",reason="`+reason+`"}`)
		return v
	}
	// A failed dial (the recording dialer never connects) is dial-failed.
	eventually(t, "a reason for every connection", func() bool {
		return int64(rejects("dial-failed")+rejects("starting")) == made.Load()
	})
	seen := map[string]int{}
	for _, spec := range d.dials() {
		seen[spec.Addr.String()]++
	}
	if len(seen) != 2 || seen["192.0.2.1:55001"] == 0 || seen["192.0.2.11:55002"] == 0 {
		t.Errorf("dials by address = %v, want only (orders, a1) and (billing, b1), each at least once", seen)
	}
	if got := int(rejects("dial-failed")); got != len(d.dials()) {
		t.Errorf("%d dial-failed rejects for %d dials", got, len(d.dials()))
	}
}

// Design 7 table: two listeners that swap binds are table changes on the two
// sockets that exist. The heartbeats are named by the bind, so they stay.
func TestReloadSwappedBindsKeepSocketsAndConnections(t *testing.T) {
	other := strings.Replace(smf2Line, "backend_port: 55555", "backend_port: 55600", 1)
	l := startReload(t, listenersCfg(baseConfig, smfLine, other))
	c1, u1 := l.openAt("127.0.0.1:55555")
	c2, u2 := l.openAt("127.0.0.1:55556")
	names := func() string {
		var out []string
		for _, h := range l.a.beats.Heartbeats() {
			out = append(out, h.Name())
		}
		return strings.Join(out, ",")
	}
	const want = "rounds,watchdog,accept-127.0.0.1:55555,accept-127.0.0.1:55556"
	if got := names(); got != want {
		t.Fatalf("heartbeats = %s, want %s", got, want)
	}
	smfMoved := strings.Replace(smfLine, "127.0.0.1:55555", "127.0.0.1:55556", 1)
	otherMoved := strings.Replace(other, "127.0.0.1:55556", "127.0.0.1:55555", 1)
	l.reload(listenersCfg(baseConfig, smfMoved, otherMoved))

	relays(t, c1, u1)
	relays(t, c2, u2)
	if len(l.r.binds) != 3 {
		t.Errorf("sockets bound = %v, want the start's three only", l.r.binds)
	}
	l.openAt("127.0.0.1:55555")
	l.openAt("127.0.0.1:55556")
	if d := l.dial.dials(); len(d) != 4 || d[2].Addr.String() != "192.0.2.1:55600" || d[3].Addr.String() != "192.0.2.1:55555" {
		t.Errorf("dials = %+v, want the backend ports swapped", d)
	}
	if got := l.r.log.lines(`msg="reload accepted"`, "listeners_changed=127.0.0.1:55555,127.0.0.1:55556"); len(got) != 1 {
		t.Errorf("summary:\n%s", l.r.log.String())
	}
	if got := names(); got != want {
		t.Errorf("heartbeats after the swap = %s, want %s", got, want)
	}
}

// Design 7 table: a rename on the same bind keeps the socket and its
// connections; the series of the old name goes when its last one ends.
func TestReloadRenameOnTheSameBindKeepsTheSocket(t *testing.T) {
	l := startReload(t, baseConfig)
	client, upstream := l.open()
	l.reload(listenersCfg(baseConfig, strings.Replace(smfLine, "name: smf,", "name: orders,", 1), smf2Line))

	relays(t, client, upstream)
	if len(l.r.binds) != 3 {
		t.Errorf("sockets bound = %v, want the start's three only", l.r.binds)
	}
	if got := l.r.log.lines(`msg="reload accepted"`, "listeners_changed=127.0.0.1:55555", `listeners_added=""`); len(got) != 1 {
		t.Errorf("summary:\n%s", l.r.log.String())
	}
	l.open()
	for _, name := range []string{"smf", "orders"} {
		if v, ok := scrape(t, l.a, `solace_proxy_connections_open{listener="`+name+`"}`); !ok || v != 1 {
			t.Errorf("connections_open of %s = %v, %v, want 1", name, v, ok)
		}
	}
	_ = client.Close()
	_ = upstream.Close()
	eventually(t, "the series of the old name to go", func() bool {
		_, ok := scrape(t, l.a, `solace_proxy_connections_open{listener="smf"}`)
		return !ok
	})
}

// Design 7 table: a changed transparent.topology is validation only; /status
// and the INFO line follow, and no socket or connection changes.
func TestReloadTopologyIsValidationOnly(t *testing.T) {
	l := startReload(t, baseConfig)
	client, upstream := l.open()
	l.reload(withConfig("", "", "transparent:\n  topology: multi-active\n"))

	relays(t, client, upstream)
	if len(l.r.binds) != 3 {
		t.Errorf("sockets bound = %v, want the start's three only", l.r.binds)
	}
	if got := l.r.log.lines(`msg="reload accepted"`, "topology_changed=true", `listeners_changed=""`); len(got) != 1 {
		t.Errorf("summary:\n%s", l.r.log.String())
	}
	if got := l.r.log.lines("level=WARN", "config warning", "multi-active"); len(got) != 1 {
		t.Errorf("WARN:\n%s", l.r.log.String())
	}
	if _, body := get(t, l.a, "/status"); !strings.Contains(body, `"topology": "multi-active"`) {
		t.Errorf("/status does not show the topology:\n%s", body)
	}
}

// recResolver records the hosts that the prober looks up and never answers.
type recResolver struct {
	mu    sync.Mutex
	hosts []string
}

func (r *recResolver) LookupNetIP(ctx context.Context, _, host string) ([]netip.Addr, error) {
	r.mu.Lock()
	r.hosts = append(r.hosts, host)
	r.mu.Unlock()
	<-ctx.Done()
	return nil, ctx.Err()
}

func (r *recResolver) saw(host string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, h := range r.hosts {
		if h == host {
			return true
		}
	}
	return false
}

// The probe set goes to the prober: a node with a new host is looked up (the
// DNS task is kicked), the summary names the node whose identity changed, and
// the credential files are read again, by the validation and by the prober.
func TestReloadHandsTheProbeSetToTheProberAndReadsTheCredentialsAgain(t *testing.T) {
	res := &recResolver{}
	var reads atomic.Int64
	l := startReloadWith(t, baseConfig, func(r *rig) {
		r.proc.Resolver = res
		r.secretFail = func(n int64) error { reads.Store(n); return nil }
	})
	before := reads.Load()
	l.r.putFile(passFile, "pass-2")
	l.reload(strings.Replace(baseConfig, "a2.example.test", "a2-moved.example.test", 1))
	// The next round asks the new set; its requests resolve the new host. (The
	// DNS task is still in the lookups of the start, which end only when the
	// control clock moves.)
	l.advance(3 * time.Second)
	eventually(t, "the lookup of the new host", func() bool { return res.saw("a2-moved.example.test") })
	if got := l.r.log.lines(`msg="reload accepted"`, "nodes_identity_changed=site-a/a2"); len(got) != 1 {
		t.Errorf("summary:\n%s", l.r.log.String())
	}
	if n := reads.Load() - before; n < 4 {
		t.Errorf("%d credential reads for the reload, want the validation's two and the prober's two", n)
	}
}

// A lowered probes.interval keeps /healthz fresh: the accept loops read the
// interval in force and are woken, and so is the watchdog (design 8).
// The interval of the start is long enough that a loop which nobody woke, or
// which keeps the old interval, does not beat again within the test.
func TestReloadLoweredIntervalWakesTheLoopsAndKeepsHealthzFresh(t *testing.T) {
	l := startReload(t, withConfig("", "  interval: 60s\n", ""))
	l.advance(25 * time.Second)
	if code, body := get(t, l.a, "/healthz"); code != 200 {
		t.Fatalf("before the reload /healthz = %d %s", code, body)
	}
	fresh := func() bool {
		code, _ := get(t, l.a, "/healthz")
		return code == 200
	}
	l.reload(withConfig("", "  interval: 2s\n", ""))
	eventually(t, "a fresh /healthz under 10 * 2s", fresh)
	l.advance(25 * time.Second) // stale until every loop beats again
	eventually(t, "the loops beating at the new interval", fresh)
}

// The state store is not rebuilt: a node whose identity changed starts UNKNOWN
// and the route that pointed at it resets with signal-lost at once, with no
// round in between; warm-up is not entered again (the rules are pinned in
// internal/state, this is the wiring of the commit).
func TestReloadOfAChangedNodeResetsItsRouteAtOnceAndKeepsTheProxyReady(t *testing.T) {
	l := startReload(t, baseConfig)
	if code, body := get(t, l.a, "/readyz"); code != 200 {
		t.Fatalf("before the reload /readyz = %d %s", code, body)
	}
	client, upstream := l.open()
	l.reload(strings.Replace(baseConfig, "a1.example.test", "a1-moved.example.test", 1))
	relays(t, client, upstream) // established: a changed node cuts nothing
	expectReset(t, testkit.Addr(l.r.sock("127.0.0.1:55555")))
	if v, ok := scrape(t, l.a, `solace_proxy_connection_rejects_total{listener="smf",reason="signal-lost"}`); !ok || v != 1 {
		t.Errorf("signal-lost rejects = %v, %v, want 1", v, ok)
	}
	if n := len(l.dial.dials()); n != 1 {
		t.Errorf("%d dials, want only the one before the reload: the route reset at the commit", n)
	}
	if code, body := get(t, l.a, "/readyz"); code != 200 {
		t.Errorf("after the reload /readyz = %d %s, want 200: warm-up is not entered again", code, body)
	}
}

// A credential file that cannot be read at the reload rejects it, naming the
// file (never its content), and the running set stays.
func TestReloadRejectsAnUnreadableCredentialFile(t *testing.T) {
	l := startReload(t, baseConfig)
	l.r.secretFail = func(int64) error { return errors.New("permission denied") }
	l.hupWait()
	if got := l.r.log.lines(`msg="reload rejected`, "probes.semp.username_file", "permission denied", "names cannot be read"); len(got) != 1 {
		t.Errorf("rejection:\n%s", l.r.log.String())
	}
	if l.status().Reload.Result != "rejected" {
		t.Error("/status does not show the rejection")
	}
}

// closeFails is a socket whose Close reports an error after it has closed.
type closeFails struct{ *net.TCPListener }

func (c closeFails) Close() error {
	_ = c.TCPListener.Close()
	return errors.New("close failed")
}

// The commit cannot fail: a removed socket that does not close cleanly is one
// WARN, and the reload is accepted.
func TestReloadWarnsWhenARemovedSocketDoesNotCloseCleanly(t *testing.T) {
	l := startReloadWith(t, baseConfig, func(r *rig) {
		r.listen = func(bind string) (proxy.Socket, error) {
			s := testkit.Listen(r.t)
			r.socks[bind] = s
			if bind == "127.0.0.1:55556" {
				return closeFails{s}, nil
			}
			return s, nil
		}
	})
	l.r.stopFails = true // the stop closes the removed socket again and reports it
	l.reload(listenersCfg(baseConfig, smfLine))
	if got := l.r.log.lines("level=WARN", "did not close cleanly", "bind=127.0.0.1:55556", "close failed"); len(got) != 1 {
		t.Errorf("WARN:\n%s", l.r.log.String())
	}
	if got := l.r.log.lines(`msg="reload accepted"`, "listeners_removed=127.0.0.1:55556"); len(got) != 1 {
		t.Errorf("the reload was not accepted:\n%s", l.r.log.String())
	}
}
