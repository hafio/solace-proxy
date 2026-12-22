package config

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

// Limits of the file (design 3): they bound the metric label sets.
const (
	maxListeners = 64
	maxVPNs      = 64
)

// loader turns the raw file into a Config. Every problem is recorded and the
// load goes on, so one run reports them all.
type loader struct {
	reg  *validate.Registry
	g    gates
	errs []error
	// badSources holds the indexes of the listeners whose allow_sources was
	// written but refused, so that the multi-active rule does not add a
	// false "empty list" to the real error.
	badSources map[int]bool
}

func (l *loader) fail(err error) { l.errs = append(l.errs, err) }

// structErr is an error about a block or a count, which has no value of its
// own: shown is what the file holds, in words. The path must be built from
// indexes and fixed names only.
func structErr(path, shown, rule, hint string) *validate.Error {
	return &validate.Error{Path: path, Value: strconv.Quote(shown), Rule: rule, Hint: hint}
}

// withheld is validate.NewError for a problem that has no single value to
// echo (the whole file, a block where one value is expected): the value
// slot prints as not shown instead of as an empty string.
func withheld(path, rule, hint string) *validate.Error {
	e := validate.NewError(path, "", rule, hint)
	e.Value = ""
	return e
}

// vpnErr is an error about a VPN name. A VPN name may hold a space, which
// validate.NewError would withhold, so the name is echoed quoted to ASCII
// (it is at most 32 bytes: it passed the VPN grammar).
func vpnErr(path, name, rule, hint string) *validate.Error {
	return &validate.Error{Path: path, Value: strconv.QuoteToASCII(name), Rule: rule, Hint: hint}
}

// scalar returns the text of t, or def when the key is absent. ok is false,
// with the problem recorded, when the value is not a single value.
func (l *loader) scalar(path string, t text, def string) (string, bool) {
	if !t.Set {
		return def, true
	}
	if t.Kind != yaml.ScalarNode {
		l.fail(withheld(path, "not a single value (a list or a block was written)",
			"write one value after the key"))
		return "", false
	}
	return t.Value, true
}

// value is scalar plus the rule registered for the path. A default is judged
// by the same rule, so a wrong default is caught by the first test.
func (l *loader) value(path string, t text, def string) (string, bool) {
	v, ok := l.scalar(path, t, def)
	if !ok {
		return "", false
	}
	if err := l.reg.Check(path, v); err != nil {
		l.fail(err)
		return "", false
	}
	return v, true
}

// opt is value for a key that is not set unless written (no default, no
// rule applied to the absent key).
func (l *loader) opt(path string, t text) (string, bool) {
	if !t.Set {
		return "", true
	}
	return l.value(path, t, "")
}

// dur, count and flag convert a value that its rule has accepted; the
// conversion cannot fail.
func (l *loader) dur(path string, t text, def string) (time.Duration, bool) {
	v, ok := l.value(path, t, def)
	d, _ := time.ParseDuration(v)
	return d, ok
}

func (l *loader) count(path string, t text, def string) (int, bool) {
	v, ok := l.value(path, t, def)
	n, _ := strconv.Atoi(v)
	return n, ok
}

func (l *loader) flag(path string, t text, def string) (bool, bool) {
	v, ok := l.value(path, t, def)
	return v == "true", ok
}

// named is a name with the path it was read at, for the uniqueness rule.
type named struct{ path, name string }

func (l *loader) unique(items []named) {
	first := make(map[string]string, len(items))
	for _, it := range items {
		if other, dup := first[it.name]; dup {
			l.fail(validate.NewError(it.path, it.name, "repeats "+other+", names must be unique in their scope",
				"rename or remove one of the two"))
			continue
		}
		first[it.name] = it.path
	}
}

// refs carries what the references of a later block need.
type refs struct {
	mode  model.Mode
	sites map[model.SiteName]int // declared sites and their node counts
	// oneNodeEach is true when every site has one node, so that no site can
	// ever have a standby node.
	oneNodeEach bool
	// siteList is the declared site names for hints.
	siteList string
	nodes    map[string]model.NodeID
	vpns     map[model.VPNName]model.VPNSpec
}

func (l *loader) load(raw *rawConfig) *Config {
	c := &Config{}
	_, _ = l.value("version", raw.Version, "")
	mode, _ := l.value("mode", raw.Mode, "")
	c.Mode = model.Mode(mode)
	group, groupOK := l.value("group", raw.Group, "")
	c.Group = group

	c.Probes = l.probes(raw.Probes)
	hold, _ := l.dur("resolution.hold", raw.Resolution.Hold, "15s")
	c.Resolution = model.ResolutionSpec{Hold: hold}
	topology, _ := l.value("transparent.topology", raw.Transparent.Topology, "active-passive")
	c.Topology = model.Topology(topology)

	c.Sites = l.sites(raw.Sites, c.Mode, group, groupOK, c.Probes.Semp)
	cx := &refs{
		mode:  c.Mode,
		sites: make(map[model.SiteName]int),
		nodes: make(map[string]model.NodeID),
		vpns:  make(map[model.VPNName]model.VPNSpec),
	}
	cx.oneNodeEach = len(c.Sites) > 0
	var siteNames []string
	for _, s := range c.Sites {
		cx.oneNodeEach = cx.oneNodeEach && len(s.Nodes) == 1
		if s.Name != "" {
			cx.sites[s.Name] = len(s.Nodes)
			siteNames = append(siteNames, string(s.Name))
		}
		for _, n := range s.Nodes {
			cx.nodes[string(n.Name)] = n.ID()
		}
	}
	cx.siteList = strings.Join(siteNames, ", ")
	c.VPNs = l.vpns(raw.VPNs, cx)
	for _, v := range c.VPNs {
		cx.vpns[v.Name] = v
	}

	admin, adminAddr, adminOK := l.admin(raw.Admin)
	c.Admin = admin
	c.Listeners = l.listeners(raw.Listeners, cx, admin.Bind)
	l.transparent(c, adminAddr, adminOK)

	c.Limits = l.limits(raw.Limits)
	c.Keepalive = l.keepalive(raw.Keepalive)
	level, _ := l.value("log.level", raw.Log.Level, "info")
	conns, _ := l.value("log.connections", raw.Log.Connections, "errors")
	c.Log = LogSpec{Level: level, Connections: model.LogConnections(conns)}
	watch, _ := l.dur("reload.watch_interval", raw.Reload.WatchInterval, "0s")
	c.Reload = ReloadSpec{WatchInterval: watch}
	c.Shutdown = l.shutdown(raw.Shutdown)
	return c
}

func (l *loader) probes(r rawProbes) model.ProbeSpec {
	var p model.ProbeSpec
	interval, okI := l.dur("probes.interval", r.Interval, "3s")
	p.Interval = interval
	p.Rise, _ = l.count("probes.rise", r.Rise, "2")
	p.Fall, _ = l.count("probes.fall", r.Fall, "2")
	p.DNSRefresh, _ = l.dur("probes.dns_refresh", r.DNSRefresh, "30s")

	scheme, okS := l.value("probes.semp.scheme", r.Semp.Scheme, "https")
	defPort := "1943"
	if scheme == "http" {
		defPort = "8080"
	}
	p.Semp.Scheme = model.SempScheme(scheme)
	p.Semp.Port, _ = l.count("probes.semp.port", r.Semp.Port, defPort)
	p.Semp.AllowPlaintext, _ = l.flag("probes.semp.allow_plaintext", r.Semp.AllowPlaintext, "false")
	timeout, okT := l.dur("probes.semp.timeout", r.Semp.Timeout, "3s")
	p.Semp.Timeout = timeout
	p.Semp.UsernameFile, _ = l.value("probes.semp.username_file", r.Semp.UsernameFile, "")
	p.Semp.PasswordFile, _ = l.value("probes.semp.password_file", r.Semp.PasswordFile, "")
	p.Semp.TLS.CAFile, _ = l.value("probes.tls.ca_file", r.TLS.CAFile, "")
	p.Semp.TLS.ServerName, _ = l.value("probes.tls.server_name", r.TLS.ServerName, "")
	p.Semp.TLS.InsecureSkipVerify, _ = l.flag("probes.tls.insecure_skip_verify", r.TLS.InsecureSkipVerify, "false")

	if okS && scheme == "http" && !p.Semp.AllowPlaintext {
		l.fail(validate.NewError("probes.semp.scheme", scheme, "plain http sends the SEMP credentials unencrypted",
			"use https, or set probes.semp.allow_plaintext to true to accept that"))
	}
	if limit := 2*interval - time.Second; okI && okT && timeout > limit {
		minInterval := (timeout + time.Second + 1) / 2
		l.fail(validate.NewError("probes.semp.timeout", timeout.String(),
			"above 2 x probes.interval - 1s = "+limit.String()+" (probes.interval "+strconv.Quote(interval.String())+")",
			"set probes.semp.timeout to "+limit.String()+" or less, or probes.interval to "+minInterval.String()+" or more"))
	}
	return p
}

func (l *loader) sites(rs []rawSite, mode model.Mode, group string, groupOK bool, semp model.SempSpec) []Site {
	want, rule, hint := 0, "", ""
	lo, hi := 1, 2
	switch mode {
	case model.ModeHA:
		want, rule, hint = 1, "mode ha needs exactly 1 site", "write one site with its two nodes, or use mode dr for two sites"
		lo = 2
	case model.ModeDR:
		want, rule, hint = 2, "mode dr needs exactly 2 sites", "write the two sites of the group, or use mode ha for one site"
	}
	if want != 0 && len(rs) != want {
		l.fail(structErr("sites", count(len(rs), "site"), rule, hint))
	}
	total := 0
	for _, s := range rs {
		total += len(s.Nodes)
	}
	oneBroker := mode == model.ModeHA && total == 1
	if oneBroker {
		shown := "(value not shown)"
		if groupOK {
			shown = strconv.Quote(group)
		}
		l.fail(errors.New("config: group " + shown + " in mode ha names one broker; the proxy needs at least two brokers to choose between; " +
			"add the second node of the HA pair, or use mode dr with two sites"))
	}

	var out []Site
	var siteNames, nodeNames []named
	for i, rsite := range rs {
		sp := fmt.Sprintf("sites[%d]", i)
		name, ok := l.value(sp+".name", rsite.Name, "")
		site := Site{Name: model.SiteName(name)}
		if ok {
			siteNames = append(siteNames, named{sp + ".name", name})
		}
		if n := len(rsite.Nodes); !oneBroker && (n < lo || n > hi) {
			l.fail(structErr(sp+".nodes", count(n, "node"), "a site has 1 or 2 nodes, and exactly 2 in mode ha",
				"write 2 nodes under the site in mode ha, 1 or 2 in mode dr"))
		}
		for j, rn := range rsite.Nodes {
			np := fmt.Sprintf("%s.nodes[%d]", sp, j)
			nname, nok := l.value(np+".name", rn.Name, "")
			host, _ := l.value(np+".host", rn.Host, "")
			probeHost, _ := l.value(np+".probe_host", rn.ProbeHost, "")
			if nok {
				nodeNames = append(nodeNames, named{np + ".name", nname})
			}
			site.Nodes = append(site.Nodes, model.NodeSpec{
				Site:       site.Name,
				Name:       model.NodeName(nname),
				Host:       host,
				ProbeHost:  probeHost,
				SempScheme: semp.Scheme,
				SempPort:   semp.Port,
			})
		}
		out = append(out, site)
	}
	l.unique(siteNames)
	// A node name is unique in the whole group, across both sites, as a
	// Solace router name is (H42).
	l.unique(nodeNames)
	return out
}

func (l *loader) vpns(rs []rawVPN, cx *refs) []model.VPNSpec {
	switch {
	case cx.mode == model.ModeHA && len(rs) > 0:
		l.fail(structErr("vpns", count(len(rs), "VPN"), "mode ha has no VPNs (no VPN is involved)",
			"remove the vpns block, or use mode dr"))
	case cx.mode == model.ModeDR && len(rs) == 0:
		l.fail(structErr("vpns", count(0, "VPN"), "mode dr needs at least one VPN",
			"declare each VPN the listeners and routes use under vpns"))
	case len(rs) > maxVPNs:
		l.fail(structErr("vpns", count(len(rs), "VPN"), "more than 64 VPNs", "list at most 64"))
	}
	var out []model.VPNSpec
	var names []named
	for i, r := range rs {
		p := fmt.Sprintf("vpns[%d]", i)
		name, ok := l.value(p+".name", r.Name, "")
		pinned, pok := l.opt(p+".pinned_site", r.PinnedSite)
		if ok {
			names = append(names, named{p + ".name", name})
		}
		if _, declared := cx.sites[model.SiteName(pinned)]; pok && pinned != "" && !declared {
			l.fail(validate.NewError(p+".pinned_site", pinned, "names no declared site", "use one of: "+cx.siteList))
		}
		out = append(out, model.VPNSpec{Name: model.VPNName(name), PinnedSite: model.SiteName(pinned)})
	}
	l.uniqueVPN(names)
	return out
}

// uniqueVPN is unique for VPN names, which are echoed quoted to ASCII.
func (l *loader) uniqueVPN(items []named) {
	first := make(map[string]string, len(items))
	for _, it := range items {
		if other, dup := first[it.name]; dup {
			l.fail(vpnErr(it.path, it.name, "repeats "+other+", VPN names must be unique", "rename or remove one of the two"))
			continue
		}
		first[it.name] = it.path
	}
}

func (l *loader) admin(r rawAdmin) (AdminSpec, netip.AddrPort, bool) {
	var a AdminSpec
	var addr netip.AddrPort
	bindText, ok := l.scalar("admin.bind", r.Bind, "0.0.0.0:9900")
	if ok {
		var err error
		if addr, err = validate.BindAddr("admin.bind", bindText); err != nil {
			l.fail(err)
			ok = false
		} else {
			a.Bind = addr.String()
		}
	}
	a.Pprof, _ = l.flag("admin.pprof", r.Pprof, "false")
	if a.Pprof && ok && !addr.Addr().IsLoopback() {
		l.fail(validate.NewError("admin.pprof", "true", "needs a loopback admin.bind (it is "+strconv.Quote(a.Bind)+")",
			"set admin.bind to 127.0.0.1:9900 or [::1]:9900, or set pprof to false"))
	}
	return a, addr, ok
}

func (l *loader) limits(r rawLimits) model.LimitsSpec {
	var s model.LimitsSpec
	s.MaxConnections, _ = l.count("limits.max_connections", r.MaxConnections, "20000")
	s.MaxPeeks, _ = l.count("limits.max_peeks", r.MaxPeeks, "1024")
	s.MaxDialsPerNode, _ = l.count("limits.max_dials_per_node", r.MaxDialsPerNode, "512")
	s.MaxPerSource, _ = l.count("limits.max_per_source", r.MaxPerSource, "0")
	handshake, okH := l.dur("limits.handshake_timeout", r.HandshakeTimeout, "10s")
	dial, okD := l.dur("limits.dial_timeout", r.DialTimeout, "5s")
	s.HandshakeTimeout, s.DialTimeout = handshake, dial
	s.HalfCloseTimeout, _ = l.dur("limits.half_close_timeout", r.HalfCloseTimeout, "60s")
	fd, _ := l.value("limits.fd_check", r.FdCheck, "enforce")
	s.FdCheck = model.FdCheck(fd)
	if okH && okD && dial > handshake {
		l.fail(validate.NewError("limits.dial_timeout", dial.String(),
			"above limits.handshake_timeout "+strconv.Quote(handshake.String())+" (the dial runs inside the handshake)",
			"set limits.dial_timeout to "+handshake.String()+" or less, or limits.handshake_timeout to "+dial.String()+" or more"))
	}
	return s
}

func (l *loader) keepalive(r rawKeepalive) model.KeepaliveSpec {
	var k model.KeepaliveSpec
	k.Client = l.leg("keepalive.client", r.Client)
	k.Upstream = l.leg("keepalive.upstream", r.Upstream)
	utText, ok := l.scalar("keepalive.user_timeout", r.UserTimeout, "10s")
	if ok {
		var err error
		if k.UserTimeout, k.UserTimeoutAuto, err = validate.UserTimeout("keepalive.user_timeout", utText); err != nil {
			l.fail(err)
		}
	}
	return k
}

func (l *loader) leg(p string, r rawLeg) model.KeepaliveLeg {
	var k model.KeepaliveLeg
	k.Idle, _ = l.dur(p+".idle", r.Idle, "15s")
	k.Interval, _ = l.dur(p+".interval", r.Interval, "5s")
	k.Count, _ = l.count(p+".count", r.Count, "3")
	return k
}

func (l *loader) shutdown(r rawShutdown) ShutdownSpec {
	var s ShutdownSpec
	s.PreStopDelay, _ = l.dur("shutdown.pre_stop_delay", r.PreStopDelay, "0s")
	s.DrainTimeout, _ = l.dur("shutdown.drain_timeout", r.DrainTimeout, "20s")
	s.CloseSpread, _ = l.dur("shutdown.close_spread", r.CloseSpread, "5s")
	return s
}
