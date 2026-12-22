package app

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/sysinfo"
)

const adminBind = "127.0.0.1:9900"

// selfLines returns the self-check lines for want, "LEVEL|start of the
// message".
func selfLines(r *rig, want string) []string {
	level, msg, _ := strings.Cut(want, "|")
	return r.log.lines("level="+level, "component=selfcheck", `msg="`+msg)
}

// socketClosed fails the test unless the listener has been closed.
func socketClosed(t *testing.T, l *net.TCPListener) {
	t.Helper()
	if err := l.SetDeadline(time.Now().Add(50 * time.Millisecond)); err != nil && !errors.Is(err, net.ErrClosed) {
		t.Fatalf("SetDeadline: %v", err)
	}
	if _, err := l.Accept(); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("the socket is still open: Accept returned %v", err)
	}
}

func TestProcessNamesEveryMissingField(t *testing.T) {
	r := newRig(t, baseConfig)
	cases := []struct {
		name  string
		clear func(*Process)
	}{
		{"ConfigPath", func(p *Process) { p.ConfigPath = "" }},
		{"ReadFile", func(p *Process) { p.ReadFile = nil }},
		{"Files.Secret", func(p *Process) { p.Files.Secret = nil }},
		{"Files.File", func(p *Process) { p.Files.File = nil }},
		{"Hostname", func(p *Process) { p.Hostname = nil }},
		{"Listen", func(p *Process) { p.Listen = nil }},
		{"Clock", func(p *Process) { p.Clock = nil }},
		{"WallClock", func(p *Process) { p.WallClock = nil }},
		{"LogWriter", func(p *Process) { p.LogWriter = nil }},
		{"Dialer", func(p *Process) { p.Dialer = nil }},
		{"Resolver", func(p *Process) { p.Resolver = nil }},
		{"Sys.FdLimit", func(p *Process) { p.Sys.FdLimit = nil }},
		{"Sys.PortRange", func(p *Process) { p.Sys.PortRange = nil }},
		{"Sys.Pipe", func(p *Process) { p.Sys.Pipe = nil }},
		{"Sys.Somaxconn", func(p *Process) { p.Sys.Somaxconn = nil }},
		{"Sys.Runtime", func(p *Process) { p.Sys.Runtime = nil }},
	}
	for _, c := range cases {
		p := r.proc
		c.clear(&p)
		_, err := start(context.Background(), p)
		if err == nil || !strings.Contains(err.Error(), "missing "+c.name) {
			t.Errorf("without %s: error = %v, want one that names it", c.name, err)
		}
	}
	// A Process of zero values names them all, and Signals is not among them.
	err := (Process{}).validate()
	for _, c := range cases {
		if err == nil || !strings.Contains(err.Error(), c.name) {
			t.Errorf("zero Process: error %v does not name %s", err, c.name)
		}
	}
	if strings.Contains(err.Error(), "Signals") {
		t.Errorf("zero Process: error %v names Signals, which is optional", err)
	}
	if len(r.binds) != 0 {
		t.Errorf("a refused process bound %v", r.binds)
	}
}

func TestStartFailsBeforeBindingAnything(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*rig)
		want  []string
	}{
		{"config file unreadable", func(r *rig) {
			r.proc.ReadFile = func(string) ([]byte, error) { return nil, errors.New("no such file") }
		}, []string{`cannot read the config file "/etc/solace-proxy/config.yaml"`, "no such file", "--config"}},
		{"config has problems", func(r *rig) {
			r.config = strings.Replace(baseConfig, "mode: ha", "mode: ha\ncolour: red", 1)
		}, []string{`"colour": unknown key`, "has problems", "fix every line above"}},
		// Design 5, R22: a standby slot that the pinned VPN's site can never
		// provide, and a target beside an sni block.
		{"a standby site on a pinned VPN", func(r *rig) {
			r.config = strings.NewReplacer("  - name: billing\n", "  - { name: billing, pinned_site: site-b }\n",
				"vpn: orders }", "vpn: billing, target: { site: standby } }").Replace(drTwoVPNs)
		}, []string{`listeners[0].vpn "billing": is pinned to site site-b, which has no standby site`, "use site: active", "fix every line above"}},
		{"a target beside an sni block", func(r *rig) {
			r.config = strings.Replace(drSNIConfig, "    sni:\n", "    target: { node: standby }\n    sni:\n", 1)
		}, []string{`listeners[0].target "target"`, "write target on each route and on sni.default", "fix every line above"}},
		{"a credential file cannot be read", func(r *rig) {
			r.secretFail = func(int64) error { return errors.New("permission denied") }
		}, []string{"probes.semp.username_file", "permission denied", "cannot be read"}},
		{"fd limit below the budget with enforce", func(r *rig) {
			r.config = withConfig("", "", "limits:\n  max_connections: 1000\n  fd_check: enforce\n")
			r.proc.Sys.FdLimit = func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{Soft: 1024, Hard: 7023}, nil }
		}, []string{"start failed at self-checks", "limits.fd_check is enforce", "is 7023", "= 7024", "max_connections 1000",
			"ulimits", "Ulimit=", "Kubernetes", "set limits.fd_check to warn"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, baseConfig)
			c.setup(r)
			a, err := start(context.Background(), r.proc)
			if err == nil || a != nil {
				t.Fatalf("start = %v, %v, want an error", a, err)
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error lacks %q:\n%v", w, err)
				}
			}
			if strings.Contains(err.Error()+r.log.String(), "file-content-of") {
				t.Errorf("a credential file's content reached the error or the log")
			}
			if len(r.binds) != 0 {
				t.Errorf("a start that failed before the bind opened sockets: %v", r.binds)
			}
		})
	}
}

func TestBindFailuresTakeDownWhatWasBound(t *testing.T) {
	t.Run("admin bind", func(t *testing.T) {
		r := newRig(t, baseConfig)
		r.listen = func(bind string) (proxy.Socket, error) { return nil, errors.New("address already in use") }
		_, err := start(context.Background(), r.proc)
		if err == nil || !strings.Contains(err.Error(), "start failed at admin bind") || !strings.Contains(err.Error(), "admin.bind: address already in use") {
			t.Fatalf("error = %v", err)
		}
		if len(r.binds) != 1 || r.binds[0] != adminBind {
			t.Fatalf("binds = %v, want only the admin bind", r.binds)
		}
	})
	t.Run("second listener", func(t *testing.T) {
		r := newRig(t, baseConfig)
		r.listen = func(bind string) (proxy.Socket, error) {
			if bind == "127.0.0.1:55556" {
				return nil, errors.New("address already in use")
			}
			l, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err == nil {
				r.socks[bind] = l
				t.Cleanup(func() { _ = l.Close() })
			}
			return l, err
		}
		_, err := start(context.Background(), r.proc)
		if err == nil || !strings.Contains(err.Error(), `listener "smf2": address already in use`) {
			t.Fatalf("error = %v", err)
		}
		socketClosed(t, r.socks[adminBind])
		socketClosed(t, r.socks["127.0.0.1:55555"])
	})
	t.Run("an accept loop cannot start", func(t *testing.T) {
		r := newRig(t, baseConfig)
		cfg, err := config.Parse([]byte(baseConfig))
		if err != nil {
			t.Fatal(err)
		}
		cfg.Listeners[0].Bind = "" // Parse never lets this through; the accept loop refuses it
		_, err = up(context.Background(), r.proc, cfg, "hash", seen{})
		if err == nil || !strings.Contains(err.Error(), "start failed at accept loops") || !strings.Contains(err.Error(), `listener "smf"`) {
			t.Fatalf("error = %v", err)
		}
		socketClosed(t, r.sock(adminBind))
		socketClosed(t, r.sock(""))
		socketClosed(t, r.sock("127.0.0.1:55556"))
	})
	t.Run("a later accept loop cannot start after an earlier one has", func(t *testing.T) {
		r := newRig(t, baseConfig)
		cfg, err := config.Parse([]byte(baseConfig))
		if err != nil {
			t.Fatal(err)
		}
		cfg.Listeners[1].Bind = "" // Parse never lets this through; the accept loop refuses it
		_, err = up(context.Background(), r.proc, cfg, "hash", seen{})
		if err == nil || !strings.Contains(err.Error(), "start failed at accept loops") || !strings.Contains(err.Error(), `listener "smf2"`) {
			t.Fatalf("error = %v", err)
		}
		// The first listener's loop was running: the teardown of a failed
		// start closes its socket and waits for the loop to end.
		socketClosed(t, r.sock(adminBind))
		socketClosed(t, r.sock("127.0.0.1:55555"))
		socketClosed(t, r.sock(""))
	})
	t.Run("probe rounds cannot start", func(t *testing.T) {
		r := newRig(t, baseConfig)
		// The config load reads the username and the password; the prober's
		// own read at Start is the third.
		r.secretFail = func(n int64) error {
			if n > 2 {
				return errors.New("permission denied")
			}
			return nil
		}
		_, err := start(context.Background(), r.proc)
		if err == nil || !strings.Contains(err.Error(), "start failed at probe rounds") || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("error = %v", err)
		}
		socketClosed(t, r.sock(adminBind))
		socketClosed(t, r.sock("127.0.0.1:55555"))
		socketClosed(t, r.sock("127.0.0.1:55556"))
	})
}

func TestStagesThatParseNeverFailsStillStopTheStart(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*config.Config)
		stage  string
	}{
		{"duplicate bind", func(c *config.Config) { c.Listeners[1].Bind = c.Listeners[0].Bind }, "route tables"},
		{"no half-close timeout", func(c *config.Config) { c.Limits.HalfCloseTimeout = 0 }, "relayer"},
		{"no probe interval", func(c *config.Config) { c.Probes.Interval = 0 }, "state store"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, baseConfig)
			cfg, err := config.Parse([]byte(baseConfig))
			if err != nil {
				t.Fatal(err)
			}
			c.mutate(cfg)
			a, err := up(context.Background(), r.proc, cfg, "hash", seen{})
			if err == nil || a != nil || !strings.Contains(err.Error(), "start failed at "+c.stage) {
				t.Fatalf("up = %v, %v, want a failure at %s", a, err, c.stage)
			}
			if len(r.binds) != 0 {
				t.Errorf("binds = %v, want none", r.binds)
			}
		})
	}
}

func TestStartupSummaryAndGauges(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	lines := r.log.lines("component=startup", "solace-proxy starting")
	if len(lines) != 1 {
		t.Fatalf("%d startup lines in\n%s", len(lines), r.log.String())
	}
	for _, want := range []string{
		"instance=host-1", "mode=ha", "group=test-group", "version=v1.2.3", "commit=abc1234",
		"config_hash=" + config.Hash([]byte(baseConfig)), "admin_bind=" + adminBind, "listeners=smf,smf2",
	} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("startup line lacks %q:\n%s", want, lines[0])
		}
	}
	_, status := get(t, a, "/status")
	for _, want := range []string{`"instance": "host-1"`, `"config_hash": "` + config.Hash([]byte(baseConfig)) + `"`, `"version": "v1.2.3"`, `"mode": "ha"`, `"group": "test-group"`} {
		if !strings.Contains(status, want) {
			t.Errorf("/status lacks %s", want)
		}
	}
	_, metrics := get(t, a, "/metrics")
	for _, want := range []string{
		`solace_proxy_build_info{commit="abc1234",version="v1.2.3"} 1`,
		"solace_proxy_tls_verify_disabled 0", "solace_proxy_semp_plaintext 0",
		"solace_proxy_config_last_reload_success_timestamp_seconds ",
	} {
		if !strings.Contains(metrics, want) {
			t.Errorf("/metrics lacks %q", want)
		}
	}
	if strings.Contains(metrics, "success_timestamp_seconds 0\n") {
		t.Errorf("the load time was not set")
	}
	if got := append(r.log.lines("named opt-in"), r.log.lines("config warning")...); len(got) != 0 {
		t.Errorf("a default config logged warnings: %v", got)
	}
	// Every line carries one component attribute.
	for _, l := range strings.Split(strings.TrimSpace(r.log.String()), "\n") {
		if strings.Count(l, "component=") != 1 {
			t.Errorf("line has %d component attributes: %s", strings.Count(l, "component="), l)
		}
	}
}

func TestHostnameFailureShowsUnknown(t *testing.T) {
	r := newRig(t, baseConfig)
	r.proc.Hostname = func() (string, error) { return "", errors.New("no host name") }
	a := r.up()
	if got := r.log.lines("level=WARN", "component=startup", "host name cannot be read", "no host name"); len(got) != 1 {
		t.Errorf("host name warning: %v", got)
	}
	if got := r.log.lines("solace-proxy starting", "instance=unknown"); len(got) != 1 {
		t.Errorf("startup line without the instance unknown:\n%s", r.log.String())
	}
	if _, status := get(t, a, "/status"); !strings.Contains(status, `"instance": "unknown"`) {
		t.Errorf("/status lacks the unknown instance")
	}
}

func TestNamedOptInsWarnAndSetTheirGauge(t *testing.T) {
	cases := []struct {
		name      string
		cfg       string
		optIns    []string
		tls, semp string
	}{
		{"none", baseConfig, nil, "0", "0"},
		{"tls verification off", withConfig("", "  tls:\n    insecure_skip_verify: true\n", ""),
			[]string{"probes.tls.insecure_skip_verify"}, "1", "0"},
		{"plain-text semp", withConfig("    scheme: http\n    allow_plaintext: true\n", "", ""),
			[]string{"probes.semp.allow_plaintext"}, "0", "1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, c.cfg)
			a := r.up()
			lines := r.log.lines("level=WARN", "named opt-in in use")
			if len(lines) != len(c.optIns) {
				t.Fatalf("%d opt-in warnings, want %d:\n%s", len(lines), len(c.optIns), r.log.String())
			}
			for i, name := range c.optIns {
				if !strings.Contains(lines[i], "opt_in="+name) {
					t.Errorf("warning %d lacks opt_in=%s: %s", i, name, lines[i])
				}
			}
			_, metrics := get(t, a, "/metrics")
			for _, want := range []string{"solace_proxy_tls_verify_disabled " + c.tls, "solace_proxy_semp_plaintext " + c.semp} {
				if !strings.Contains(metrics, want) {
					t.Errorf("/metrics lacks %q", want)
				}
			}
		})
	}
}

func TestConfigWarningsAreLogged(t *testing.T) {
	// fall * interval + hold = 5 * 30s + 15s: above 120 s (design 3).
	r := newRig(t, withConfig("", "  interval: 30s\n  fall: 5\n", ""))
	r.up()
	lines := r.log.lines("level=WARN", "config warning", "above 2m0s")
	if len(lines) != 1 || !strings.Contains(lines[0], "2m45s") {
		t.Fatalf("hold warning lines: %v\nlog:\n%s", lines, r.log.String())
	}
	quiet := newRig(t, baseConfig)
	quiet.up()
	if got := quiet.log.lines("config warning"); len(got) != 0 {
		t.Errorf("the default config logged a warning: %v", got)
	}
}

// Design 5: a selector other than the default is one INFO line at the start
// and at every accepted reload, never a warning; the default selector writes
// none and a rejected reload writes none.
func TestSelectorNoticesAreLoggedAtEveryLoad(t *testing.T) {
	role := listenersCfg(baseConfig, smfLine, `  - { name: smf2, bind: "127.0.0.1:55556", protocol: tcp, backend_port: 55555, target: { node: standby } }`+"\n")
	const at = "listeners[1].target"
	started := newRig(t, role)
	started.up()
	if got := started.log.lines("level=INFO", "component=startup", `msg="config notice"`, at, "active/standby", "rejects messaging connections"); len(got) != 1 {
		t.Fatalf("notices at the start: %v\nlog:\n%s", got, started.log.String())
	}
	if got := started.log.lines("config warning"); len(got) != 0 {
		t.Errorf("a selector logged a warning: %v", got)
	}

	l := startReload(t, baseConfig)
	notices := func() int { return len(l.r.log.lines("level=INFO", "component=startup", `msg="config notice"`)) }
	if n := notices(); n != 0 {
		t.Fatalf("the default selector logged %d notices:\n%s", n, l.r.log.String())
	}
	l.reload(role)
	if n := notices(); n != 1 {
		t.Fatalf("%d notices after the accepted reload, want 1:\n%s", n, l.r.log.String())
	}
	l.reload(strings.Replace(role, "node: standby", "site: standby", 1))
	if n := notices(); n != 1 || len(l.r.log.lines(`msg="reload rejected`)) != 1 {
		t.Fatalf("%d notices after the rejected reload, want still 1:\n%s", n, l.r.log.String())
	}
}

func TestFdCheckInBothModes(t *testing.T) {
	limits := func(hard uint64) func(*rig) {
		return func(r *rig) {
			r.proc.Sys.FdLimit = func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{Soft: hard, Hard: hard}, nil }
		}
	}
	const top = "limits:\n  max_connections: 1000\n  fd_check: "
	cases := []struct {
		name string
		mode string
		set  func(*rig)
		want string
	}{
		{"enforce, exactly the budget", "enforce", limits(7024), "INFO|file descriptor limit ok"},
		{"warn, below the budget", "warn", limits(100), "WARN|the hard file descriptor limit"},
		{"enforce, limit unreadable", "enforce", func(r *rig) {
			r.proc.Sys.FdLimit = func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{}, errors.New("getrlimit failed") }
		}, "WARN|the file descriptor limit cannot be read"},
		{"warn, limit unreadable", "warn", func(r *rig) {
			r.proc.Sys.FdLimit = func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{}, errors.New("getrlimit failed") }
		}, "WARN|the file descriptor limit cannot be read"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, withConfig("", "", top+c.mode+"\n"))
			c.set(r)
			r.up()
			if got := selfLines(r, c.want); len(got) != 1 {
				t.Fatalf("want one line %q in\n%s", c.want, r.log.String())
			}
		})
	}
}

func TestReachableConnections(t *testing.T) {
	std := func(max int) model.ListenerSpec { return model.ListenerSpec{MaxConnections: max} }
	client := func(max int) model.ListenerSpec {
		return model.ListenerSpec{MaxConnections: max, SourceMode: model.SourceClient}
	}
	limits := model.LimitsSpec{MaxConnections: 1000}
	cases := []struct {
		name      string
		listeners []model.ListenerSpec
		want      int
	}{
		{"only standard listeners: the global cap", []model.ListenerSpec{std(0), std(50)}, 1000},
		{"only transparent listeners: no warning", []model.ListenerSpec{client(0), client(10)}, 0},
		{"mixed, every standard listener capped: their sum", []model.ListenerSpec{std(100), client(0), std(200)}, 300},
		{"mixed, a standard listener without a cap: the global cap", []model.ListenerSpec{std(100), std(0), client(5)}, 1000},
		{"mixed, the sum above the global cap: the global cap", []model.ListenerSpec{std(900), std(900), client(5)}, 1000},
		{"no listeners", nil, 1000},
	}
	for _, c := range cases {
		if got := reachable(limits, c.listeners); got != c.want {
			t.Errorf("%s: reachable = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestPortRangeWarning(t *testing.T) {
	rng := func(lo, hi int, err error) func(*rig) {
		return func(r *rig) {
			r.proc.Sys.PortRange = func() (sysinfo.PortRange, error) { return sysinfo.PortRange{Low: lo, High: hi}, err }
		}
	}
	cases := []struct {
		name string
		max  string
		set  func(*rig)
		want string
	}{
		// 400 ports: 75 percent is 300 connections.
		{"exactly 75 percent", "300", rng(1000, 1399, nil), "INFO|ephemeral port range ok"},
		{"above 75 percent", "301", rng(1000, 1399, nil), "WARN|the connections that can reach standard listeners (301)"},
		{"unreadable", "301", rng(0, 0, errors.New("no /proc")), "WARN|the ephemeral port range cannot be read"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, withConfig("", "", "limits:\n  max_connections: "+c.max+"\n"))
			c.set(r)
			r.up()
			if got := selfLines(r, c.want); len(got) != 1 {
				t.Fatalf("want one line %q in\n%s", c.want, r.log.String())
			}
		})
	}
}

func TestPipeProbeWarnings(t *testing.T) {
	cases := []struct {
		name string
		pipe func() (sysinfo.Pipe, error)
		want string
	}{
		{"failed", func() (sysinfo.Pipe, error) { return sysinfo.Pipe{}, errors.New("EMFILE") },
			"WARN|the pipe probe failed: splice may fall back to buffered copy"},
		{"hard limit set", func() (sysinfo.Pipe, error) { return sysinfo.Pipe{SoftPages: 1, HardPages: 2}, nil },
			"WARN|fs.pipe-user-pages-hard is set: splice may fall back to buffered copy"},
		{"ok", func() (sysinfo.Pipe, error) { return sysinfo.Pipe{SoftPages: 16384}, nil },
			"INFO|pipe probe ok"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, baseConfig)
			r.proc.Sys.Pipe = c.pipe
			r.up()
			lines := selfLines(r, c.want)
			if len(lines) != 1 {
				t.Fatalf("want one line %q in\n%s", c.want, r.log.String())
			}
			if c.name != "ok" && !strings.Contains(lines[0], "MiB more at limits.max_connections") {
				t.Errorf("the warning does not state the memory consequence: %s", lines[0])
			}
		})
	}
}

func TestRuntimeFiguresAreLogged(t *testing.T) {
	r := newRig(t, baseConfig)
	r.proc.Sys.Somaxconn = func() (int, error) { return 0, errors.New("no /proc") }
	r.proc.Sys.Runtime = func() sysinfo.Runtime { return sysinfo.Runtime{MemLimit: 1 << 30, MaxProcs: 2} }
	r.up()
	if got := r.log.lines("level=WARN", "somaxconn cannot be read", "no /proc"); len(got) != 1 {
		t.Errorf("somaxconn warning: %v", got)
	}
	if got := r.log.lines("go runtime", "gomemlimit_bytes=1073741824", "gomaxprocs=2"); len(got) != 1 {
		t.Errorf("runtime line:\n%s", r.log.String())
	}

	ok := newRig(t, baseConfig)
	ok.up()
	if got := ok.log.lines("level=INFO", "msg=somaxconn", "value=4096"); len(got) != 1 {
		t.Errorf("somaxconn line:\n%s", ok.log.String())
	}
	if got := ok.log.lines("go runtime", "gomemlimit_bytes=unset", "gomaxprocs=4"); len(got) != 1 {
		t.Errorf("unset GOMEMLIMIT line:\n%s", ok.log.String())
	}
}

func TestLogLevelMapping(t *testing.T) {
	for word, want := range map[string]string{"debug": "DEBUG", "info": "INFO", "warn": "WARN", "error": "ERROR", "other": "INFO"} {
		if got := logLevel(word).String(); got != want {
			t.Errorf("logLevel(%q) = %s, want %s", word, got, want)
		}
	}
}

func TestTheCAFileIsReadThroughTheFileSeam(t *testing.T) {
	const ca = "/etc/solace-proxy/ca.pem"
	cfg := withConfig("", "  tls:\n    ca_file: "+ca+"\n", "")
	t.Run("the seam serves the config load and the prober", func(t *testing.T) {
		r := newRig(t, cfg)
		pem := testCAPEM(t)
		var reads atomic.Int64
		r.proc.Files.File = func(path string) ([]byte, error) {
			if path == ca {
				reads.Add(1)
				return pem, nil
			}
			return []byte("x"), nil // a credential file, read for the watcher's digest
		}
		r.up()
		if got := reads.Load(); got < 3 {
			t.Errorf("the CA file was read %d times, want at least 3 (the config load, the prober, the watcher's digest)", got)
		}
	})
	t.Run("a failing seam at the prober's read fails the start", func(t *testing.T) {
		r := newRig(t, cfg)
		pem := testCAPEM(t)
		var reads atomic.Int64
		r.proc.Files.File = func(path string) ([]byte, error) {
			// The watcher's digest and the config load read the CA first.
			if path == ca && reads.Add(1) > 2 {
				return nil, errors.New("seam went away")
			}
			return pem, nil
		}
		_, err := start(context.Background(), r.proc)
		if err == nil || !strings.Contains(err.Error(), "start failed at probe rounds") ||
			!strings.Contains(err.Error(), ca) || !strings.Contains(err.Error(), "seam went away") {
			t.Fatalf("start = %v, want a failure at probe rounds that names the CA path and the cause", err)
		}
		socketClosed(t, r.sock(adminBind))
	})
}

// The summary is the first line of the log and every log.level shows what the
// self-checks read and which opt-ins are in use (design 8, 9).
func TestStartupSummaryCarriesTheSelfChecksAndOptInsAtEveryLevel(t *testing.T) {
	r := newRig(t, withConfig("", "  tls:\n    insecure_skip_verify: true\n",
		"limits:\n  max_connections: 1000\n  fd_check: warn\nlog:\n  level: error\n"))
	r.proc.Sys.FdLimit = func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{Soft: 100, Hard: 200}, nil }
	r.proc.Sys.Runtime = func() sysinfo.Runtime { return sysinfo.Runtime{MemLimit: 1 << 30, MaxProcs: 2} }
	r.proc.Sys.Pipe = func() (sysinfo.Pipe, error) { return sysinfo.Pipe{}, errors.New("EMFILE") }
	r.up()
	all := strings.Split(strings.TrimSpace(r.log.String()), "\n")
	if len(all) != 1 {
		t.Fatalf("log.level error left %d lines, want only the summary:\n%s", len(all), r.log.String())
	}
	for _, want := range []string{
		"msg=\"solace-proxy starting\"", "log_level=ERROR", "opt_ins=probes.tls.insecure_skip_verify",
		"fd_hard=200", "fd_need=7024", "port_range=32768-60999", "pipe=probe-failed", "somaxconn=4096",
		"gomemlimit_bytes=1073741824", "gomaxprocs=2",
	} {
		if !strings.Contains(all[0], want) {
			t.Errorf("the summary lacks %q:\n%s", want, all[0])
		}
	}
	if strings.Contains(all[0], "EMFILE") {
		t.Errorf("an error text reached the summary: %s", all[0])
	}
}

func TestSummaryIsTheFirstLineAndTheSelfCheckLinesFollowIt(t *testing.T) {
	r := newRig(t, withConfig("", "", "limits:\n  max_connections: 1000\n  fd_check: warn\n"))
	r.proc.Sys.FdLimit = func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{Soft: 100, Hard: 200}, nil }
	r.up()
	lines := strings.Split(strings.TrimSpace(r.log.String()), "\n")
	if !strings.Contains(lines[0], "solace-proxy starting") {
		t.Fatalf("the first line is not the summary:\n%s", r.log.String())
	}
	warn := r.log.lines("level=WARN", "component=selfcheck", "the hard file descriptor limit")
	if len(warn) != 1 || !strings.Contains(warn[0], "hard=200") {
		t.Errorf("the fd warning stays a separate line: %v", warn)
	}
}

func TestUnreadableChecksShowAsUnreadableInTheSummary(t *testing.T) {
	r := newRig(t, baseConfig)
	r.proc.Sys.FdLimit = func() (sysinfo.FdLimits, error) { return sysinfo.FdLimits{}, errors.New("getrlimit failed") }
	r.proc.Sys.PortRange = func() (sysinfo.PortRange, error) { return sysinfo.PortRange{}, errors.New("no /proc") }
	r.proc.Sys.Somaxconn = func() (int, error) { return 0, errors.New("no /proc") }
	r.proc.Sys.Pipe = func() (sysinfo.Pipe, error) { return sysinfo.Pipe{SoftPages: 1, HardPages: 2}, nil }
	r.up()
	line := r.log.lines("solace-proxy starting")
	if len(line) != 1 {
		t.Fatalf("summary lines: %v", line)
	}
	for _, want := range []string{"fd_hard=unreadable", "port_range=unreadable", "somaxconn=unreadable", "pipe=hard-limit-set", "opt_ins=none", "gomemlimit_bytes=unset"} {
		if !strings.Contains(line[0], want) {
			t.Errorf("the summary lacks %q: %s", want, line[0])
		}
	}
}
