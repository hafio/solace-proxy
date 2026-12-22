package config

import (
	"net/netip"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

func TestParseDefaultsOfTheDRBase(t *testing.T) {
	cfg := mustParse(t, baseDR)
	if cfg.Mode != model.ModeDR || cfg.Group != "emea-prod" {
		t.Fatalf("mode %q, group %q", cfg.Mode, cfg.Group)
	}
	if len(cfg.Sites) != 2 || len(cfg.Nodes()) != 4 {
		t.Fatalf("sites %d, nodes %d", len(cfg.Sites), len(cfg.Nodes()))
	}
	a1 := cfg.Sites[0].Nodes[0]
	wantA1 := model.NodeSpec{Site: "site-a", Name: "a1", Host: "broker-a1.dc1.example.internal",
		SempScheme: model.SchemeHTTPS, SempPort: 1943}
	if a1 != wantA1 {
		t.Fatalf("a1 = %+v, want %+v", a1, wantA1)
	}
	wantSemp := model.SempSpec{Scheme: model.SchemeHTTPS, Port: 1943, Timeout: 3 * time.Second, UsernameFile: "/run/secrets/semp-username", PasswordFile: "/run/secrets/semp-password"}
	wantProbes := model.ProbeSpec{Interval: 3 * time.Second, Rise: 2, Fall: 2, DNSRefresh: 30 * time.Second, Semp: wantSemp}
	if cfg.Probes != wantProbes {
		t.Fatalf("probes = %+v, want %+v", cfg.Probes, wantProbes)
	}
	if cfg.Resolution.Hold != 15*time.Second || cfg.Topology != model.TopologyActivePassive {
		t.Fatalf("hold %v, topology %q", cfg.Resolution.Hold, cfg.Topology)
	}
	wantVPNs := []model.VPNSpec{{Name: "orders"}, {Name: "payments"}, {Name: "audit", PinnedSite: "site-a"}}
	if !reflect.DeepEqual(cfg.VPNs, wantVPNs) {
		t.Fatalf("vpns = %+v", cfg.VPNs)
	}
	wantLimits := model.LimitsSpec{MaxConnections: 20000, MaxPeeks: 1024, MaxDialsPerNode: 512, MaxPerSource: 0, HandshakeTimeout: 10 * time.Second, DialTimeout: 5 * time.Second, HalfCloseTimeout: time.Minute, FdCheck: model.FdCheckEnforce}
	if cfg.Limits != wantLimits {
		t.Fatalf("limits = %+v, want %+v", cfg.Limits, wantLimits)
	}
	leg := model.KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}
	wantKA := model.KeepaliveSpec{Client: leg, Upstream: leg, UserTimeout: 10 * time.Second}
	if cfg.Keepalive != wantKA {
		t.Fatalf("keepalive = %+v, want %+v", cfg.Keepalive, wantKA)
	}
	if cfg.Admin != (AdminSpec{Bind: "0.0.0.0:9900"}) || cfg.Log != (LogSpec{Level: "info", Connections: model.LogConnectionsErrors}) {
		t.Fatalf("admin %+v, log %+v", cfg.Admin, cfg.Log)
	}
	if cfg.Reload.WatchInterval != 0 || cfg.Shutdown != (ShutdownSpec{DrainTimeout: 20 * time.Second, CloseSpread: 5 * time.Second}) {
		t.Fatalf("reload %+v, shutdown %+v", cfg.Reload, cfg.Shutdown)
	}
	if len(cfg.OptIns) != 0 || len(cfg.Warnings) != 0 || len(cfg.Notices) != 0 {
		t.Fatalf("opt-ins %v, warnings %v, notices %v, want none at defaults", cfg.OptIns, cfg.Warnings, cfg.Notices)
	}

	orders := cfg.Listeners[0]
	wantOrders := model.ListenerSpec{Name: "orders-smf", Bind: "0.0.0.0:55555", Protocol: model.ProtocolTCP, BackendPort: 55555, SourceMode: model.SourceProxy, Routes: []model.RouteSpec{{Name: "main", VPN: "orders", Target: model.DefaultTarget()}}}
	if !reflect.DeepEqual(orders, wantOrders) {
		t.Fatalf("orders = %+v, want %+v", orders, wantOrders)
	}
	tls := cfg.Listeners[1]
	wantSNI := &model.SNIPolicy{PeekTimeout: 5 * time.Second, NoSNI: model.SNIReject, UnknownSNI: model.SNIReject}
	if !reflect.DeepEqual(tls.SNI, wantSNI) {
		t.Fatalf("sni = %+v, want %+v", tls.SNI, wantSNI)
	}
	wantRoutes := []model.RouteSpec{
		{Name: "sni-0", Host: "orders.msg.example.com", VPN: "orders", Target: model.DefaultTarget()},
		{Name: "sni-1", Host: "*.pay.example.com", VPN: "payments", Target: model.DefaultTarget()},
	}
	if !reflect.DeepEqual(tls.Routes, wantRoutes) {
		t.Fatalf("routes = %+v, want %+v", tls.Routes, wantRoutes)
	}
	ids := model.RouteIDs(cfg.Listeners)
	if len(ids) != 3 {
		t.Fatalf("route ids = %v, want 3", ids)
	}
}

func TestParseHABase(t *testing.T) {
	cfg := mustParse(t, baseHA)
	if cfg.Mode != model.ModeHA || len(cfg.VPNs) != 0 || len(cfg.Nodes()) != 2 {
		t.Fatalf("mode %q, vpns %v, nodes %d", cfg.Mode, cfg.VPNs, len(cfg.Nodes()))
	}
	want := []model.RouteSpec{{Name: "main", Target: model.DefaultTarget()}}
	if !reflect.DeepEqual(cfg.Listeners[0].Routes, want) {
		t.Fatalf("routes = %+v, want %+v", cfg.Listeners[0].Routes, want)
	}
}

const fullDR = `version: 1
mode: dr
group: g1
sites:
  - name: site-a
    nodes:
      - name: a1
        host: 192.0.2.1
        probe_host: probe-a1.example.internal
      - { name: a2, host: broker-a2.example.internal }
  - name: site-b
    nodes:
      - { name: b1, host: broker-b1.example.internal, probe_host: "" }
probes:
  interval: 10s
  rise: 3
  fall: 4
  dns_refresh: 1m
  semp:
    scheme: https
    port: 1944
    allow_plaintext: false
    timeout: 5s
    username_file: /run/secrets/semp-username
    password_file: /run/secrets/semp-password
  tls:
    ca_file: /etc/ssl/semp-ca.pem
    server_name: semp.example.internal
    insecure_skip_verify: true
resolution:
  hold: 30s
transparent:
  topology: active-passive
vpns:
  - name: orders
  - name: audit log
    pinned_site: site-b
listeners:
  - name: orders-smf
    bind: "127.0.0.1:55555"
    protocol: tcp
    backend_port: 55555
    backend_port_overrides: { a1: 55556 }
    vpn: orders
    target: { site: active, node: active }
    max_connections: 100
    allow_sources: [10.20.0.0/16, 192.0.2.7]
    upstream_source: proxy
  - name: tls-shared
    bind: "[::1]:55443"
    protocol: tcps
    backend_port: 55443
    sni:
      peek_timeout: 7s
      no_sni: default
      unknown_sni: reject
      default: { vpn: orders }
      routes:
        - host: Orders.Msg.Example.com
          vpn: audit log
limits:
  max_connections: 100
  max_peeks: 10
  max_dials_per_node: 20
  max_per_source: 5
  handshake_timeout: 20s
  dial_timeout: 8s
  half_close_timeout: 2m
  fd_check: warn
keepalive:
  client: { idle: 20s, interval: 6s, count: 4 }
  upstream: { idle: 30s, interval: 7s, count: 5 }
  user_timeout: auto
admin:
  bind: "127.0.0.1:9901"
  pprof: true
log:
  level: debug
  connections: all
reload:
  watch_interval: 10s
shutdown:
  pre_stop_delay: 1s
  drain_timeout: 30s
  close_spread: 2s
`

func TestParseEveryKeyExplicit(t *testing.T) {
	cfg := mustParse(t, fullDR)
	a1 := cfg.Sites[0].Nodes[0]
	if a1.Host != "192.0.2.1" || a1.ProbeHost != "probe-a1.example.internal" || a1.ProbeAddress() != "probe-a1.example.internal" || a1.SempPort != 1944 {
		t.Fatalf("a1 = %+v", a1)
	}
	if cfg.Sites[1].Nodes[0].ProbeHost != "" || len(cfg.Sites[1].Nodes) != 1 {
		t.Fatalf("b1 = %+v", cfg.Sites[1].Nodes)
	}
	wantTLS := model.TLSSpec{CAFile: "/etc/ssl/semp-ca.pem", ServerName: "semp.example.internal", InsecureSkipVerify: true}
	wantSemp := model.SempSpec{Scheme: model.SchemeHTTPS, Port: 1944, Timeout: 5 * time.Second, UsernameFile: "/run/secrets/semp-username", PasswordFile: "/run/secrets/semp-password", TLS: wantTLS}
	want := model.ProbeSpec{Interval: 10 * time.Second, Rise: 3, Fall: 4, DNSRefresh: time.Minute, Semp: wantSemp}
	if cfg.Probes != want {
		t.Fatalf("probes = %+v, want %+v", cfg.Probes, want)
	}
	if !reflect.DeepEqual(cfg.OptIns, []string{"probes.tls.insecure_skip_verify"}) {
		t.Fatalf("opt-ins = %v", cfg.OptIns)
	}
	if cfg.Resolution.Hold != 30*time.Second || cfg.VPNs[1].Name != "audit log" || cfg.VPNs[1].PinnedSite != "site-b" {
		t.Fatalf("hold %v, vpns %+v", cfg.Resolution.Hold, cfg.VPNs)
	}
	o := cfg.Listeners[0]
	wantOverride := map[model.NodeID]int{{Site: "site-a", Name: "a1"}: 55556}
	if !reflect.DeepEqual(o.PortOverride, wantOverride) || o.PortFor(model.NodeID{Site: "site-a", Name: "a1"}) != 55556 ||
		o.PortFor(model.NodeID{Site: "site-a", Name: "a2"}) != 55555 || o.MaxConnections != 100 {
		t.Fatalf("orders = %+v", o)
	}
	wantSrc := []netip.Prefix{netip.MustParsePrefix("10.20.0.0/16"), netip.MustParsePrefix("192.0.2.7/32")}
	if !reflect.DeepEqual(o.AllowSources, wantSrc) {
		t.Fatalf("allow_sources = %v", o.AllowSources)
	}
	tls := cfg.Listeners[1]
	if tls.Bind != "[::1]:55443" || tls.SNI.PeekTimeout != 7*time.Second || tls.SNI.NoSNI != model.SNIDefault ||
		tls.SNI.UnknownSNI != model.SNIReject {
		t.Fatalf("tls = %+v, sni %+v", tls, tls.SNI)
	}
	wantDefault := &model.RouteSpec{Name: "sni-default", VPN: "orders", Target: model.DefaultTarget()}
	if !reflect.DeepEqual(tls.SNI.Default, wantDefault) {
		t.Fatalf("default = %+v", tls.SNI.Default)
	}
	if got := tls.Routes[0]; got.Host != "orders.msg.example.com" || got.VPN != "audit log" {
		t.Fatalf("route = %+v (the host is lower-cased at load)", got)
	}
	if ids := model.RouteIDs(cfg.Listeners); len(ids) != 3 || ids[2].Route != "sni-default" {
		t.Fatalf("route ids = %v", ids)
	}
	wantLimits := model.LimitsSpec{MaxConnections: 100, MaxPeeks: 10, MaxDialsPerNode: 20, MaxPerSource: 5, HandshakeTimeout: 20 * time.Second, DialTimeout: 8 * time.Second, HalfCloseTimeout: 2 * time.Minute, FdCheck: model.FdCheckWarn}
	if cfg.Limits != wantLimits {
		t.Fatalf("limits = %+v", cfg.Limits)
	}
	wantKA := model.KeepaliveSpec{
		Client:          model.KeepaliveLeg{Idle: 20 * time.Second, Interval: 6 * time.Second, Count: 4},
		Upstream:        model.KeepaliveLeg{Idle: 30 * time.Second, Interval: 7 * time.Second, Count: 5},
		UserTimeoutAuto: true,
	}
	if cfg.Keepalive != wantKA {
		t.Fatalf("keepalive = %+v", cfg.Keepalive)
	}
	if got := cfg.Keepalive.UserTimeoutFor(cfg.Keepalive.Client); got != 44*time.Second {
		t.Fatalf("auto user timeout = %v, want 20s + 6s x 4", got)
	}
	if cfg.Admin != (AdminSpec{Bind: "127.0.0.1:9901", Pprof: true}) ||
		cfg.Log != (LogSpec{Level: "debug", Connections: model.LogConnectionsAll}) ||
		cfg.Reload.WatchInterval != 10*time.Second ||
		cfg.Shutdown != (ShutdownSpec{PreStopDelay: time.Second, DrainTimeout: 30 * time.Second, CloseSpread: 2 * time.Second}) {
		t.Fatalf("admin %+v log %+v reload %+v shutdown %+v", cfg.Admin, cfg.Log, cfg.Reload, cfg.Shutdown)
	}
}

func TestSempPortAndSchemeDefaults(t *testing.T) {
	if got := mustParse(t, baseHA).Probes.Semp.Port; got != 1943 {
		t.Fatalf("https port = %d, want 1943", got)
	}
	plain := withSemp(t, baseHA, "scheme: http", "allow_plaintext: true")
	cfg := mustParse(t, plain)
	if cfg.Probes.Semp.Port != 8080 || cfg.Probes.Semp.Scheme != model.SchemeHTTP || cfg.Sites[0].Nodes[0].SempPort != 8080 {
		t.Fatalf("http probes = %+v", cfg.Probes.Semp)
	}
	if !reflect.DeepEqual(cfg.OptIns, []string{"probes.semp.allow_plaintext"}) {
		t.Fatalf("opt-ins = %v", cfg.OptIns)
	}
	if got := mustParse(t, withSemp(t, plain, "port: 9000")).Probes.Semp.Port; got != 9000 {
		t.Fatalf("explicit port = %d", got)
	}
	refuse(t, withSemp(t, baseHA, "scheme: http"),
		`probes.semp.scheme "http"`, "unencrypted", "allow_plaintext")
	refuse(t, withSemp(t, baseHA, "scheme: ftp"), `probes.semp.scheme "ftp"`, "not one of: https, http")
}

func TestEmptyStringMeansNotSet(t *testing.T) {
	doc := withProbes(t, baseHA, "tls:", "  ca_file: \"\"", "  server_name: \"\"")
	doc = mut(t, doc, "        host: broker-a1.dc1.example.internal\n",
		"        host: broker-a1.dc1.example.internal\n        probe_host: \"\"\n")
	cfg := mustParse(t, doc)
	tls := cfg.Probes.Semp.TLS
	if tls.CAFile != "" || tls.ServerName != "" || cfg.Sites[0].Nodes[0].ProbeHost != "" {
		t.Fatalf("empty strings were not read as not set: %+v", tls)
	}
	if cfg.Sites[0].Nodes[0].ProbeAddress() != "broker-a1.dc1.example.internal" {
		t.Fatal("an empty probe_host must fall back to the host")
	}
}

func TestSempBlockRequiredInEveryMode(t *testing.T) {
	noBlock := func(doc string) string { return mut(t, doc, sempBlock, "") }
	noUser := func(doc string) string { return mut(t, doc, "    username_file: /run/secrets/semp-username\n", "") }
	noPass := func(doc string) string { return mut(t, doc, "    password_file: /run/secrets/semp-password\n", "") }
	for mode, base := range map[string]string{"ha": baseHA, "dr": baseDR} {
		t.Run(mode, func(t *testing.T) {
			got := refuse(t, noBlock(base),
				"probes.semp.username_file (value not shown)", "probes.semp.password_file (value not shown)",
				"required in every mode, SEMP v1 is the only signal", "mount the password of the read-only SEMP user as a file")
			if strings.Contains(got, "/run/secrets") {
				t.Fatalf("error echoes a credential path: %s", got)
			}
			// A value pasted where a path goes is refused and never echoed.
			for key, pasted := range map[string]string{
				"password_file": "hunter2-pasted",
				"username_file": "relative/user",
			} {
				good := "    " + key + ": /run/secrets/semp-" + strings.TrimSuffix(key, "_file") + "\n"
				got := refuse(t, mut(t, base, good, "    "+key+": "+pasted+"\n"), "probes.semp."+key+" (value not shown)")
				if strings.Contains(got, pasted) {
					t.Fatalf("error echoes the pasted %s: %s", key, got)
				}
			}
			refuse(t, noUser(base), "probes.semp.username_file (value not shown)", "SEMP v1 is the only signal")
			refuse(t, noPass(base), "probes.semp.password_file (value not shown)", "SEMP v1 is the only signal")
		})
	}
}

func TestProbeRanges(t *testing.T) {
	// Accepted: the edges.
	for _, lines := range [][]string{
		{"interval: 2s"}, {"interval: 60s"}, {"rise: 2"}, {"rise: 10"}, {"fall: 1"}, {"fall: 10"},
		{"dns_refresh: 5s"}, {"dns_refresh: 1h"},
	} {
		mustParse(t, withProbes(t, baseHA, lines...))
	}
	cases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{"interval 1s", []string{"interval: 1s"},
			[]string{`config: probes.interval "1s": below 2s (a round closes at its tick + interval - 1s); set 2s or more`}},
		{"interval 61s", []string{"interval: 61s"}, []string{`probes.interval "61s": above 1m`}},
		{"rise 1", []string{"rise: 1"},
			[]string{`config: probes.rise "1": below 2 (a node must be confirmed in a round after its first active answer, scenarios.md 3.9); set 2 or more`}},
		{"rise 11", []string{"rise: 11"}, []string{`probes.rise "11": above 10`}},
		{"fall 0", []string{"fall: 0"}, []string{`probes.fall "0": below 1`}},
		{"fall 11", []string{"fall: 11"}, []string{`probes.fall "11": above 10`}},
		{"dns_refresh 4s", []string{"dns_refresh: 4s"}, []string{`probes.dns_refresh "4s": below 5s`}},
		{"interval not a duration", []string{"interval: 3"}, []string{`probes.interval "3": not a duration`}},
		{"rise leading zero", []string{"rise: 02"}, []string{"canonical form"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { refuse(t, withProbes(t, baseHA, c.lines...), c.want...) })
	}
}

func TestSempTimeoutBound(t *testing.T) {
	accept := func(interval, timeout string) {
		t.Helper()
		mustParse(t, withSemp(t, withProbes(t, baseHA, "interval: "+interval), "timeout: "+timeout))
	}
	accept("2s", "3s")
	accept("2s", "1s")
	accept("16s", "30s") // 2 x 16s - 1s = 31s
	accept("3s", "5s")   // 2 x 3s - 1s = 5s, the bound itself
	got := refuse(t, withSemp(t, withProbes(t, baseHA, "interval: 2s"), "timeout: 5s"),
		`config: probes.semp.timeout "5s": above 2 x probes.interval - 1s = 3s (probes.interval "2s"); `+
			`set probes.semp.timeout to 3s or less, or probes.interval to 3s or more`)
	if strings.Count(got, "\n") != 0 {
		t.Fatalf("one problem, want one line: %q", got)
	}
	refuse(t, withSemp(t, withProbes(t, baseHA, "interval: 15s"), "timeout: 30s"),
		`probes.semp.timeout "30s": above 2 x probes.interval - 1s = 29s`, `probes.interval "15s"`, "or probes.interval to 15.5s or more")
	refuse(t, withSemp(t, baseHA, "timeout: 0s"), `probes.semp.timeout "0s": below 1s`)
	refuse(t, withSemp(t, withProbes(t, baseHA, "interval: 60s"), "timeout: 31s"), `probes.semp.timeout "31s": above 30s`)
	// An interval that fails its own range adds no timeout error.
	got = refuse(t, withProbes(t, baseHA, "interval: 1s"), "probes.interval")
	if strings.Contains(got, "probes.semp.timeout") {
		t.Fatalf("the interval range error must not add a timeout error: %s", got)
	}
}

func TestHoldRange(t *testing.T) {
	hold := func(v string) string {
		return mut(t, baseHA, "listeners:\n", "resolution:\n  hold: "+v+"\nlisteners:\n")
	}
	for _, h := range []string{"0s", "15s", "10m"} {
		mustParse(t, hold(h))
	}
	refuse(t, hold("11m"), `resolution.hold "11m": above 10m`)
	refuse(t, hold("-1s"), `resolution.hold "-1s": below 0s`)
}

func TestVPNNameGrammar(t *testing.T) {
	// The second VPN takes the name under test; its SNI route moves to orders.
	withName := func(yamlName string) string {
		doc := mut(t, baseDR, "  - name: payments\n", "  - name: "+yamlName+"\n")
		return mut(t, doc, "          vpn: payments\n", "          vpn: orders\n")
	}
	mustParse(t, withName(`"my vpn"`))
	mustParse(t, withName(`"`+strings.Repeat("v", 32)+`"`))
	cases := []struct{ name, yamlName, quoted string }{
		{"33 characters", `"` + strings.Repeat("v", 33) + `"`, `"` + strings.Repeat("v", 33) + `"`},
		{"star", `"a*b"`, `"a*b"`},
		{"question mark", `"a?b"`, `"a?b"`},
		{"control character", `"a\x01b"`, `"a\x01b"`},
		{"non-ASCII letter", `"caf\u00e9"`, `"caf\u00e9"`},
		{"zero-width character", `"a\u200bb"`, `"a\u200bb"`},
		{"leading space", `" a"`, `" a"`},
		{"trailing space", `"a "`, `"a "`},
		{"empty", `""`, `""`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			refuse(t, withName(c.yamlName), "config: vpns[1].name "+c.quoted+":")
		})
	}
	refuse(t, withName("orders"), `vpns[1].name "orders": repeats vpns[0].name`)
}

func TestPinnedSiteMustBeDeclared(t *testing.T) {
	refuse(t, mut(t, baseDR, "pinned_site: site-a", "pinned_site: site-z"),
		`vpns[2].pinned_site "site-z": names no declared site`, "use one of: site-a, site-b")
	refuse(t, mut(t, baseDR, "pinned_site: site-a", "pinned_site: Site-A"), `vpns[2].pinned_site "Site-A"`)
}

func TestTopologyRules(t *testing.T) {
	const a2 = "      - name: a2\n        host: broker-a2.dc1.example.internal\n"
	const b2 = "      - name: b2\n        host: broker-b2.dc2.example.internal\n"
	// The four named shapes load.
	mustParse(t, baseHA)
	mustParse(t, mut(t, mut(t, baseDR, a2, ""), b2, "")) // DR only
	mustParse(t, baseDR)                                 // HA with DR
	mustParse(t, mut(t, baseDR, b2, ""))                 // HA with DR on one site only

	oneNodeHA := mut(t, baseHA, a2, "")
	got := refuse(t, oneNodeHA,
		`config: group "emea-prod" in mode ha names one broker; the proxy needs at least two brokers to choose between; `+
			`add the second node of the HA pair, or use mode dr with two sites`)
	if strings.Count(got, "\n") != 0 {
		t.Fatalf("a one-node ha group is one problem: %q", got)
	}
	refuse(t, mut(t, oneNodeHA, "group: emea-prod", "group: Emea"), "group (value not shown) in mode ha names one broker")

	refuse(t, mut(t, baseHA, sempBlock, siteB+sempBlock), `sites "2 sites": mode ha needs exactly 1 site`)
	threeNodes := mut(t, baseHA, a2, a2+"      - name: a3\n        host: broker-a3.dc1.example.internal\n")
	refuse(t, threeNodes, `sites[0].nodes "3 nodes": a site has 1 or 2 nodes, and exactly 2 in mode ha`)
	refuse(t, mut(t, baseDR, siteB, ""), `sites "1 site": mode dr needs exactly 2 sites`)
	refuse(t, mut(t, baseDR, sempBlock, siteC()+sempBlock), `sites "3 sites": mode dr needs exactly 2 sites`)
	refuse(t, mut(t, baseDR, b2, b2+"      - name: b3\n        host: broker-b3.dc2.example.internal\n"),
		`sites[1].nodes "3 nodes"`)
	refuse(t, mut(t, baseHA, "listeners:\n", "vpns:\n  - name: orders\nlisteners:\n"), `vpns "1 VPN": mode ha has no VPNs`)
	vpnBlock := "vpns:\n  - name: orders\n  - name: payments\n  - name: audit\n    pinned_site: site-a\n"
	refuse(t, mut(t, baseDR, vpnBlock, "vpns: []\n"), `vpns "0 VPNs": mode dr needs at least one VPN`)
	refuse(t, mut(t, baseDR, "mode: dr", "mode: xx"), `mode "xx": not one of: ha, dr`)
	refuse(t, mut(t, baseDR, "version: 1", "version: 2"), `version "2": unsupported config version; set version to 1`)
}

func siteC() string {
	return "  - name: site-c\n    nodes:\n      - name: c1\n        host: broker-c1.dc3.example.internal\n"
}

func TestVPNCountCap(t *testing.T) {
	var b strings.Builder
	b.WriteString("vpns:\n")
	for i := 0; i < 65; i++ {
		b.WriteString("  - name: v" + strconv.Itoa(i) + "\n")
	}
	vpnBlock := "vpns:\n  - name: orders\n  - name: payments\n  - name: audit\n    pinned_site: site-a\n"
	refuse(t, mut(t, baseDR, vpnBlock, b.String()), `vpns "65 VPNs": more than 64 VPNs`)
}

func TestNodeNameIsUniqueInTheWholeGroup(t *testing.T) {
	// H42: a node name is unique across both sites.
	got := refuse(t, mut(t, baseDR, "      - name: b1\n", "      - name: a1\n"),
		`sites[1].nodes[0].name "a1": repeats sites[0].nodes[0].name`, "must be unique")
	if strings.Count(got, "\n") != 0 {
		t.Fatalf("want one problem, got %q", got)
	}
	// And inside one site.
	refuse(t, mut(t, baseHA, "      - name: a2\n", "      - name: a1\n"), `sites[0].nodes[1].name "a1": repeats sites[0].nodes[0].name`)
	// The same site name twice, and a role word as a site name.
	refuse(t, mut(t, baseDR, "  - name: site-b\n", "  - name: site-a\n"), `sites[1].name "site-a": repeats sites[0].name`)
	refuse(t, mut(t, baseDR, "  - name: site-b\n", "  - name: active\n"), `sites[1].name "active"`, "reserved word")
}

func TestARepeatNamesTheEntryOfTheFileAndEveryRepeatIsReported(t *testing.T) {
	// b1 renamed a2 repeats the node at sites[0].nodes[1], not "entry 1".
	refuse(t, mut(t, baseDR, "      - name: b1\n", "      - name: a2\n"),
		`sites[1].nodes[0].name "a2": repeats sites[0].nodes[1].name`)
	// Two repeated pairs are two lines.
	two := mut(t, mut(t, baseDR, "      - name: b1\n", "      - name: a1\n"), "      - name: b2\n", "      - name: a2\n")
	got := refuse(t, two, `sites[1].nodes[0].name "a1": repeats sites[0].nodes[0].name`, `sites[1].nodes[1].name "a2": repeats sites[0].nodes[1].name`)
	if n := strings.Count(got, "\n") + 1; n != 2 {
		t.Fatalf("%d problems, want 2:\n%s", n, got)
	}
	// An invalid entry before a repeated pair does not shift the entry named.
	bad := mut(t, baseDR, "vpns:\n  - name: orders\n", "vpns:\n  - name: \"bad*\"\n  - name: orders\n  - name: orders\n")
	refuse(t, bad, `vpns[0].name "bad*"`, `vpns[2].name "orders": repeats vpns[1].name`)
}

func TestNamesAreValidated(t *testing.T) {
	refuse(t, mut(t, baseHA, "group: emea-prod", "group: Emea_Prod"), `group "Emea_Prod"`)
	refuse(t, mut(t, baseHA, "name: a1", "name: -a1"), `sites[0].nodes[0].name "-a1"`)
	refuse(t, mut(t, baseHA, "broker-a1.dc1.example.internal", "http://broker"), "sites[0].nodes[0].host")
	refuse(t, mut(t, baseHA, "        host: broker-a1.dc1.example.internal\n", "        host: a.b\n        probe_host: \"x y\"\n"),
		"sites[0].nodes[0].probe_host")
	refuse(t, withProbes(t, baseHA, "tls:", "  server_name: \"*.example.com\""), "probes.tls.server_name")
	refuse(t, withProbes(t, baseHA, "tls:", "  ca_file: relative/ca.pem"), `probes.tls.ca_file "relative/ca.pem": not an absolute path`)
}

func TestKeepaliveAndLimits(t *testing.T) {
	for _, v := range []string{"10s", "auto", "0", "1s", "1h"} {
		cfg := mustParse(t, baseHA+"keepalive:\n  user_timeout: "+v+"\n")
		switch v {
		case "auto":
			if !cfg.Keepalive.UserTimeoutAuto {
				t.Fatal("auto not read")
			}
		case "0":
			if cfg.Keepalive.UserTimeout != 0 || cfg.Keepalive.UserTimeoutAuto {
				t.Fatalf("0 = %+v", cfg.Keepalive)
			}
		}
	}
	refuse(t, baseHA+"keepalive:\n  user_timeout: 500ms\n", `keepalive.user_timeout "500ms": below 1s`)
	refuse(t, baseHA+"keepalive:\n  user_timeout: 2h\n", `keepalive.user_timeout "2h": above 1h`)
	refuse(t, baseHA+"keepalive:\n  user_timeout: never\n", `keepalive.user_timeout "never"`)
	refuse(t, baseHA+"keepalive:\n  client:\n    count: 21\n", `keepalive.client.count "21": above 20`)
	refuse(t, baseHA+"keepalive:\n  upstream:\n    idle: 3h\n", `keepalive.upstream.idle "3h": above 2h`)
	refuse(t, baseHA+"limits:\n  max_connections: 0\n", `limits.max_connections "0": below 1`)
	refuse(t, baseHA+"limits:\n  fd_check: maybe\n", `limits.fd_check "maybe"`)
	refuse(t, baseHA+"limits:\n  dial_timeout: 20s\n", `limits.dial_timeout "20s": above limits.handshake_timeout "10s"`,
		"set limits.dial_timeout to 10s or less, or limits.handshake_timeout to 20s or more")
	mustParse(t, baseHA+"limits:\n  dial_timeout: 10s\n")
	refuse(t, baseHA+"log:\n  level: trace\n", `log.level "trace"`)
	refuse(t, baseHA+"reload:\n  watch_interval: 500ms\n", `reload.watch_interval "500ms"`)
	refuse(t, baseHA+"shutdown:\n  drain_timeout: 2h\n", `shutdown.drain_timeout "2h": above 1h`)
}

func TestAdminRules(t *testing.T) {
	mustParse(t, baseHA+"admin:\n  bind: \"127.0.0.1:9900\"\n  pprof: true\n")
	mustParse(t, baseHA+"admin:\n  bind: \"[::1]:9900\"\n  pprof: true\n")
	refuse(t, baseHA+"admin:\n  pprof: true\n", `admin.pprof "true": needs a loopback admin.bind (it is "0.0.0.0:9900")`)
	refuse(t, baseHA+"admin:\n  bind: \"0.0.0.0:80\"\n", "admin.bind", "port is below 1024")
	refuse(t, baseHA+"admin:\n  bind: \"0.0.0.0:55555\"\n", `listeners[0].bind "0.0.0.0:55555": repeats the bind address of admin.bind`)
	refuse(t, baseHA+"admin:\n  pprof: maybe\n", `admin.pprof "maybe"`)
}

func TestWarningsAndOptIns(t *testing.T) {
	// fall x interval + hold: 2 x 3s + 15s = 21s at defaults, no warning.
	if w := mustParse(t, baseHA).Warnings; len(w) != 0 {
		t.Fatalf("warnings at defaults: %v", w)
	}
	long := mustParse(t, mut(t, baseHA, "listeners:\n", "resolution:\n  hold: 10m\nlisteners:\n"))
	if len(long.Warnings) != 1 || !strings.Contains(long.Warnings[0], "10m6s") || !strings.Contains(long.Warnings[0], "above 2m0s") {
		t.Fatalf("warnings = %v, want one for fall x interval + hold = 10m6s", long.Warnings)
	}
	// Exactly 120s does not warn.
	edge := mustParse(t, mut(t, baseHA, "listeners:\n", "resolution:\n  hold: 114s\nlisteners:\n"))
	if len(edge.Warnings) != 0 {
		t.Fatalf("warnings at 120s: %v", edge.Warnings)
	}
	both := mustParse(t, withProbes(t, withSemp(t, baseHA, "scheme: http", "allow_plaintext: true"), "tls:", "  insecure_skip_verify: true"))
	if !reflect.DeepEqual(both.OptIns, []string{"probes.tls.insecure_skip_verify", "probes.semp.allow_plaintext"}) {
		t.Fatalf("opt-ins = %v", both.OptIns)
	}
}
