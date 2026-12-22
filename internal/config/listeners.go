package config

import (
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

// Limits of the file (design 3).
const (
	maxSNIRoutes = 256
	// ownRoute names the single route of a listener without an sni block;
	// the SNI routes are sni-0, sni-1, ... and the default route sni-default.
	ownRoute        = "main"
	defaultRouteSNI = "sni-default"
)

func (l *loader) listeners(rs []rawListener, cx *refs, adminBind string) []model.ListenerSpec {
	if len(rs) == 0 {
		l.fail(structErr("listeners", "none", "a proxy with no listener serves nothing",
			"add at least one listener under listeners (see deploy/examples)"))
	}
	if len(rs) > maxListeners {
		l.fail(structErr("listeners", count(len(rs), "listener"), "more than 64 listeners", "list at most 64"))
	}
	// binds holds the socket key of every bind claimed; wild and specific the
	// wildcard and the specific binds per port.
	type claimed struct{ path, bind string }
	binds := map[string]string{}
	wild, specific := map[uint16]claimed{}, map[uint16]claimed{}
	overlap := func(path, bind string, other claimed) {
		l.fail(validate.NewError(path, bind, "overlaps "+other.path+" ("+other.bind+"): a wildcard address and another address on the same port cannot both be bound, the operating system refuses the second",
			"give them different ports, or bind only specific addresses"))
	}
	claim := func(path, bind string) {
		if bind == "" {
			return
		}
		key := socketKey(bind)
		if other, dup := binds[key]; dup {
			l.fail(validate.NewError(path, bind, "repeats the bind address of "+other,
				"give each listener and the admin endpoint its own address and port; 0.0.0.0 and :: open one wildcard socket, and an IPv4-mapped address is its IPv4 address"))
			return
		}
		binds[key] = path
		ap, _ := netip.ParseAddrPort(bind) // bind is the String of a validated AddrPort
		here := claimed{path, bind}
		if ap.Addr().Unmap().IsUnspecified() {
			if other, ok := specific[ap.Port()]; ok {
				overlap(path, bind, other)
			}
			wild[ap.Port()] = here
			return
		}
		if other, ok := wild[ap.Port()]; ok {
			overlap(path, bind, other)
		}
		specific[ap.Port()] = here
	}
	claim("admin.bind", adminBind)
	var out []model.ListenerSpec
	var names []named
	for i, r := range rs {
		ls, nameOK := l.listener(i, r, cx)
		p := fmt.Sprintf("listeners[%d]", i)
		claim(p+".bind", ls.Bind)
		if nameOK {
			names = append(names, named{p + ".name", string(ls.Name)})
		}
		out = append(out, ls)
	}
	l.unique(names)
	return out
}

// socketKey is the form of a canonical bind address in which two addresses
// that open one socket are equal. The sockets are opened on the network "tcp"
// (internal/proxy Listen): there an IPv4-mapped address binds its IPv4
// address, and the unspecified address of either family opens the one
// dual-stack wildcard socket.
func socketKey(bind string) string {
	ap, _ := netip.ParseAddrPort(bind) // bind is the String of a validated AddrPort
	addr := ap.Addr().Unmap()
	if addr.IsUnspecified() {
		addr = netip.IPv6Unspecified()
	}
	return netip.AddrPortFrom(addr, ap.Port()).String()
}

// listener loads one listener. Its Bind is empty when the bind was refused;
// the second result is true when the name passed its rule.
func (l *loader) listener(i int, r rawListener, cx *refs) (model.ListenerSpec, bool) {
	p := fmt.Sprintf("listeners[%d]", i)
	var ls model.ListenerSpec
	name, nameOK := l.value(p+".name", r.Name, "")
	ls.Name = model.ListenerName(name)
	if bindText, ok := l.scalar(p+".bind", r.Bind, ""); ok {
		ap, err := validate.BindAddr(p+".bind", bindText)
		if err != nil {
			l.fail(err)
		} else {
			ls.Bind = ap.String()
		}
	}
	proto, _ := l.value(p+".protocol", r.Protocol, "")
	ls.Protocol = model.Protocol(proto)
	ls.BackendPort, _ = l.count(p+".backend_port", r.BackendPort, "")
	ls.PortOverride = l.overrides(p+".backend_port_overrides", r.BackendPortOverrides, cx)
	ls.MaxConnections, _ = l.count(p+".max_connections", r.MaxConnections, "0")
	var sourcesOK bool
	ls.AllowSources, sourcesOK = l.allowSources(p+".allow_sources", r.AllowSources)
	l.badSources[i] = !sourcesOK
	src, _ := l.value(p+".upstream_source", r.UpstreamSource, "proxy")
	ls.SourceMode = model.SourceMode(src)
	if ls.SourceMode == model.SourceClient && !l.g.transparent {
		l.fail(validate.NewError(p+".upstream_source", src, "is not available in this build",
			"set upstream_source to proxy"))
	}

	hasVPN, hasSNI := r.VPN.Set, r.SNI != nil
	var tgt model.Target
	tgtOK := false
	if cx.mode == model.ModeDR && hasSNI && (r.Target.Site.Set || r.Target.Node.Set) {
		// Refused whatever it says, the default selector too: the routes do
		// not inherit it (E72).
		l.fail(structErr(p+".target", "target", "a listener with an sni block has no target of its own, each of its routes has one",
			"remove it and write target on each route and on sni.default"))
	} else {
		tgt, tgtOK = l.target(p+".target", r.Target, cx)
	}
	vpnText, _ := l.opt(p+".vpn", r.VPN)
	namesSite := tgtOK && tgt.NamesSite()
	switch cx.mode {
	case model.ModeHA:
		if hasVPN {
			l.fail(structErr(p+".vpn", "vpn", "mode ha has no VPN (the question is which node is HA-active)", "remove vpn, or use mode dr"))
		}
		if hasSNI {
			l.fail(structErr(p+".sni", "sni", "mode ha has no sni block (it routes by VPN)", "remove sni, or use mode dr"))
		}
	case model.ModeDR:
		var present []string
		if hasVPN {
			present = append(present, "vpn")
		}
		if hasSNI {
			present = append(present, "sni")
		}
		if namesSite {
			present = append(present, "target.site")
		}
		if len(present) != 1 {
			l.fail(structErr(p, strings.Join(present, " and "), "mode dr needs exactly one of vpn, sni or a target.site that names a site",
				"write one of them; a vpn together with a named site is always an error"))
		}
	}
	if hasVPN {
		l.vpnRef(p+".vpn", vpnText, tgt, tgtOK, cx)
	}
	if hasSNI && proto != "" && !slices.Contains([]string{"tcps", "wss", "https"}, proto) {
		l.fail(structErr(p+".sni", "sni", "sni needs the protocol tcps, wss or https (the peek reads a TLS ClientHello)",
			"remove sni, or set protocol to tcps, wss or https"))
	}

	if hasSNI {
		ls.SNI, ls.Routes = l.sni(p+".sni", r.SNI, cx)
	} else {
		ls.Routes = []model.RouteSpec{{Name: ownRoute, VPN: model.VPNName(vpnText), Target: tgt}}
	}
	return ls, nameOK
}

// target loads a target block. ok is false when a value failed its rule or
// names no declared site. A selector that no broker of the group can ever
// serve is reported and still returned as read, so the rules on it (exactly
// one of vpn, sni or a named site; the pinned VPN) judge what the file says.
func (l *loader) target(p string, r rawTarget, cx *refs) (model.Target, bool) {
	site, okS := l.value(p+".site", r.Site, "active")
	node, okN := l.value(p+".node", r.Node, "active")
	t := model.Target{Site: site, Node: model.Selector(node)}
	if !okS || !okN {
		return t, false
	}
	if _, declared := cx.sites[model.SiteName(site)]; t.NamesSite() && !declared {
		l.fail(validate.NewError(p+".site", site, "names no declared site", "use active, standby or one of: "+cx.siteList))
		return t, false
	}
	l.servable(p, t, cx)
	return t, true
}

// servable refuses a selector that no broker of the group can ever serve
// (design 5): the standby site in mode ha, which has one site, and in mode dr
// a standby node where no site that the selector can pick has a second node.
// With one node at one site only, a role selector is accepted: its outcome
// follows the roles of the two sites (R23 row 6). The rules of a pinned VPN
// are in vpnRef.
func (l *loader) servable(p string, t model.Target, cx *refs) {
	if cx.mode == model.ModeHA && t.Site == string(model.SelectorStandby) {
		l.fail(validate.NewError(p+".site", t.Site, "mode ha has one site, so there is never a standby site",
			"use site: active, or mode dr with two sites"))
	}
	if cx.mode != model.ModeDR || t.Node != model.SelectorStandby {
		return
	}
	switch {
	case t.NamesSite() && cx.sites[model.SiteName(t.Site)] == 1:
		l.fail(validate.NewError(p+".node", string(t.Node), "site "+t.Site+" has one node, so it never has a standby node",
			"use node: active, or add a second node to the site"))
	case !t.NamesSite() && cx.oneNodeEach:
		l.fail(validate.NewError(p+".node", string(t.Node), "every site of the group has one node, so no site ever has a standby node",
			"use node: active, or add a second node to a site"))
	}
}

// vpnRef checks that a route's VPN is declared and that a role-targeted
// standby slot is one the VPN's site can ever provide (E30): a pinned VPN
// has no standby site, and its standby node needs a second node at the
// pinned site (when no site has one, servable has said so).
func (l *loader) vpnRef(p, name string, t model.Target, tOK bool, cx *refs) {
	if cx.mode != model.ModeDR || name == "" {
		return
	}
	v, ok := cx.vpns[model.VPNName(name)]
	if !ok {
		l.fail(vpnErr(p, name, "names no declared VPN", "declare it under vpns"))
		return
	}
	if !tOK || v.PinnedSite == "" || t.NamesSite() {
		return
	}
	switch {
	case t.Site == string(model.SelectorStandby):
		l.fail(vpnErr(p, name, "is pinned to site "+string(v.PinnedSite)+", which has no standby site, so a standby/"+string(t.Node)+" slot can never be served",
			"use site: active, or declare the VPN without pinned_site"))
	case t.Node == model.SelectorStandby && cx.sites[v.PinnedSite] == 1 && !cx.oneNodeEach:
		l.fail(vpnErr(p, name, "is pinned to site "+string(v.PinnedSite)+", which has one node, so an active/standby slot can never be served",
			"use node: active, or add a second node to the site"))
	}
}

func (l *loader) overrides(p string, m map[string]text, cx *refs) map[model.NodeID]int {
	if len(m) == 0 {
		return nil
	}
	out := make(map[model.NodeID]int, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		kp := p + "[" + k + "]"
		id, known := cx.nodes[k]
		if !known {
			l.fail(validate.NewError(kp, k, "names no declared node", "use the name of a node under sites"))
			continue
		}
		if port, ok := l.count(kp, m[k], ""); ok {
			out[id] = port
		}
	}
	return out
}

// allowSources loads an allow_sources list. ok is false when an entry was
// refused: the list was written, so it is not the empty list that allows
// every source.
func (l *loader) allowSources(p string, ts []text) (prefixes []netip.Prefix, ok bool) {
	values := make([]string, 0, len(ts))
	ok = true
	for i, t := range ts {
		v, good := l.scalar(p+"["+strconv.Itoa(i)+"]", t, "")
		if !good {
			ok = false
			continue
		}
		values = append(values, v)
	}
	if !ok {
		return nil, false
	}
	prefixes, err := validate.AllowSources(p, values)
	if err != nil {
		l.fail(err)
		return nil, false
	}
	if len(prefixes) == 0 {
		return nil, true
	}
	return prefixes, true
}

// sni loads an sni block: the policy and its routes, and the default route
// when one is set.
func (l *loader) sni(p string, r *rawSNI, cx *refs) (*model.SNIPolicy, []model.RouteSpec) {
	var s model.SNIPolicy
	s.PeekTimeout, _ = l.dur(p+".peek_timeout", r.PeekTimeout, "5s")
	no, _ := l.value(p+".no_sni", r.NoSNI, "reject")
	unknown, _ := l.value(p+".unknown_sni", r.UnknownSNI, "reject")
	s.NoSNI, s.UnknownSNI = model.SNIAction(no), model.SNIAction(unknown)
	if r.Default.set {
		s.Default = l.snDefault(p+".default", r.Default, cx)
	} else if no == string(model.SNIDefault) || unknown == string(model.SNIDefault) {
		l.fail(structErr(p+".default", "not set", "a no_sni or unknown_sni policy of default needs sni.default",
			"write sni.default, or set both policies to reject"))
	}

	if len(r.Routes) == 0 && !r.Default.set {
		l.fail(structErr(p, "no routes", "an sni block with neither a route nor a default routes nothing",
			"add a route under sni.routes or set sni.default, or remove the sni block"))
	}
	if len(r.Routes) > maxSNIRoutes {
		l.fail(structErr(p+".routes", count(len(r.Routes), "route"), "more than 256 routes", "list at most 256"))
	}
	var routes []model.RouteSpec
	var hosts []named
	for j, rr := range r.Routes {
		rp := fmt.Sprintf("%s.routes[%d]", p, j)
		spec := l.route(rp, rr.VPN, rr.Target, cx)
		spec.Name = model.RouteName("sni-" + strconv.Itoa(j))
		if hostText, ok := l.scalar(rp+".host", rr.Host, ""); ok {
			host, err := validate.SNIHost(rp+".host", hostText)
			if err != nil {
				l.fail(err)
			} else {
				spec.Host = host
				hosts = append(hosts, named{rp + ".host", host})
			}
		}
		routes = append(routes, spec)
	}
	l.unique(hosts)
	return &s, routes
}

// route loads the vpn and target of an SNI route or of the SNI default: it
// has exactly one of a vpn or a target.site that names a site.
func (l *loader) route(p string, vpn text, tgt rawTarget, cx *refs) model.RouteSpec {
	vpnText, _ := l.opt(p+".vpn", vpn)
	t, ok := l.target(p+".target", tgt, cx)
	namesSite := ok && t.NamesSite()
	if vpn.Set == namesSite {
		shown := "neither"
		if namesSite {
			shown = "both"
		}
		l.fail(structErr(p, shown, "needs exactly one of vpn or a target.site that names a site", "write one of them"))
	}
	if vpn.Set {
		l.vpnRef(p+".vpn", vpnText, t, ok, cx)
	}
	return model.RouteSpec{VPN: model.VPNName(vpnText), Target: t}
}

// snDefault loads sni.default: a site name (the scalar form) or a block
// with vpn and target.
func (l *loader) snDefault(p string, d rawDefault, cx *refs) *model.RouteSpec {
	for _, pr := range d.problems {
		var rule string
		switch pr.kind {
		case problemUnknown:
			rule = "unknown key at line " + strconv.Itoa(pr.line) + " (sni.default has vpn and target)"
		case problemRepeat:
			rule = "key written twice (line " + strconv.Itoa(pr.line) + ")"
		default:
			rule = "must be a block with site and node (line " + strconv.Itoa(pr.line) + ")"
		}
		l.fail(validate.NewError(p, pr.key, rule, "see docs/configuration.md"))
	}
	tgt := d.Target
	if d.Site.Set {
		tgt = rawTarget{Site: d.Site}
	}
	spec := l.route(p, d.VPN, tgt, cx)
	spec.Name = defaultRouteSNI
	return &spec
}

// transparent applies the rules that come with upstream_source client. They
// run whatever the stage gate says, so the day the key is accepted they are
// already in force (design 3, H37, E47).
func (l *loader) transparent(c *Config, admin netip.AddrPort, adminOK bool) {
	anyClient := false
	for i, ls := range c.Listeners {
		if ls.SourceMode != model.SourceClient {
			continue
		}
		anyClient = true
		if c.Topology == model.TopologyMultiActive && len(ls.AllowSources) == 0 && !l.badSources[i] {
			l.fail(&validate.Error{
				Path:  fmt.Sprintf("listeners[%d].allow_sources", i),
				Value: "[]",
				Rule:  "required on a transparent listener when transparent.topology is multi-active",
				Hint:  "list the client networks of this instance, or set transparent.topology to active-passive",
			})
		}
	}
	if anyClient && adminOK && admin.Addr().Unmap().IsUnspecified() {
		l.fail(validate.NewError("admin.bind", c.Admin.Bind, "is a wildcard address, and a listener has upstream_source client (the transparent sets run on host networking)",
			"bind admin.bind to a loopback address such as 127.0.0.1:9900, or to one specific address"))
	}
}
