package config

import (
	"fmt"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func TestListenerRules(t *testing.T) {
	refuse(t, mut(t, baseHA, "bind: \"0.0.0.0:55555\"", "bind: \"0.0.0.0:443\""),
		`config: listeners[0].bind "0.0.0.0:443": port is below 1024; bind 1024 or higher and publish 443 from the container runtime`)
	refuse(t, mut(t, baseHA, "bind: \"0.0.0.0:55555\"", "bind: \"0.0.0.0:9900\""),
		`listeners[0].bind "0.0.0.0:9900": repeats the bind address of admin.bind`)
	refuse(t, baseHA+listenerHA,
		`listeners[1].name "smf": repeats listeners[0].name`,
		`listeners[1].bind "0.0.0.0:55555": repeats the bind address of listeners[0].bind`)
	refuse(t, mut(t, baseHA, "protocol: tcp", "protocol: udp"), `listeners[0].protocol "udp"`)
	refuse(t, mut(t, baseHA, "    backend_port: 55555\n", ""), "listeners[0].backend_port", "empty")
	refuse(t, mut(t, baseHA, "backend_port: 55555", "backend_port: 70000"), `listeners[0].backend_port "70000"`)
	refuse(t, mut(t, baseHA, "backend_port: 55555", "backend_port: 55555\n    max_connections: -1"), "listeners[0].max_connections")
	refuse(t, mut(t, baseHA, "    bind: \"0.0.0.0:55555\"\n", ""), "listeners[0].bind", "empty")
	refuse(t, mut(t, baseHA, "bind: \"0.0.0.0:55555\"", "bind: \"0.0.0.0\""), "listeners[0].bind")
	refuse(t, mut(t, baseHA, "bind: \"0.0.0.0:55555\"", "bind: [1]"), "listeners[0].bind", "not a single value")
	// A listener that is refused keeps its place, so a later error names the
	// right index.
	refuse(t, baseHA+strings.Replace(strings.Replace(listenerHA, "smf", "smf2", 1), "55555", "55556", 1)+
		"  - name: smf3\n    bind: \"0.0.0.0:55557\"\n    protocol: nope\n    backend_port: 1\n",
		"listeners[2].protocol")
	cfg := mustParse(t, mut(t, baseHA, "backend_port: 55555", "backend_port: 55555\n    max_connections: 0"))
	if cfg.Listeners[0].MaxConnections != 0 {
		t.Fatal("max_connections 0 means no cap")
	}
}

func TestAConfigNeedsAListenerAndAnSNIBlockARoute(t *testing.T) {
	// Agent defaults, open to the human: an empty proxy and an empty sni block
	// are refused at load.
	refuse(t, mut(t, baseHA, "listeners:\n"+listenerHA, ""),
		`config: listeners "none": a proxy with no listener serves nothing; add at least one listener under listeners`)
	refuse(t, mut(t, baseHA, "listeners:\n"+listenerHA, "listeners: []\n"), "serves nothing")
	refuse(t, mut(t, baseHA, "listeners:\n"+listenerHA, "listeners: ~\n"), "serves nothing")

	noRoutes := func(sni string) string {
		return mut(t, baseDR, "    sni:\n      routes:\n        - host: orders.msg.example.com\n          vpn: orders\n        - host: \"*.pay.example.com\"\n          vpn: payments\n", sni)
	}
	refuse(t, noRoutes("    sni:\n      peek_timeout: 5s\n"),
		`listeners[1].sni "no routes": an sni block with neither a route nor a default routes nothing`, "or remove the sni block")
	refuse(t, noRoutes("    sni: {}\n"), "routes nothing")
	// The smallest accepted forms: one route, or a default alone.
	mustParse(t, noRoutes("    sni:\n      routes:\n        - host: orders.msg.example.com\n          vpn: orders\n"))
	mustParse(t, noRoutes("    sni:\n      default: { vpn: orders }\n"))
	// The smallest accepted proxy: one listener (baseHA).
	if got := len(mustParse(t, baseHA).Listeners); got != 1 {
		t.Fatalf("listeners = %d", got)
	}
}

func TestVPNRefEdgeCases(t *testing.T) {
	// An empty vpn fails its own rule and is not also reported as undeclared.
	got := refuse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: \"\"\n"), "listeners[0].vpn", "empty")
	if strings.Contains(got, "names no declared VPN") {
		t.Fatalf("an empty vpn is also reported as undeclared: %s", got)
	}
	// A pinned VPN whose target is refused reports the target alone.
	got = refuse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: audit\n    target: { site: site-z }\n"),
		`listeners[0].target.site "site-z": names no declared site`)
	if strings.Contains(got, "pinned") {
		t.Fatalf("a refused target is also judged against the pin: %s", got)
	}
	// A pinned VPN with a named site is the exactly-one rule's business.
	refuse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: audit\n    target: { site: site-b }\n"), `"vpn and target.site"`)
}

func TestListenerCountCap(t *testing.T) {
	var b strings.Builder
	b.WriteString(baseHA)
	for i := 1; i <= 64; i++ {
		fmt.Fprintf(&b, "  - name: l-%02d\n    bind: \"0.0.0.0:%d\"\n    protocol: tcp\n    backend_port: 1000\n", i, 20000+i)
	}
	refuse(t, b.String(), `listeners "65 listeners": more than 64 listeners`)
}

func TestHAHasNoVPNAndNoSNI(t *testing.T) {
	refuse(t, mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    vpn: orders\n"),
		`listeners[0].vpn "vpn": mode ha has no VPN`)
	sni := mut(t, mut(t, baseHA, "protocol: tcp", "protocol: tcps"), "    backend_port: 55555\n",
		"    backend_port: 55555\n    sni:\n      routes:\n        - host: x.example.com\n          vpn: orders\n")
	refuse(t, sni, `listeners[0].sni "sni": mode ha has no sni block`)
}

func TestDRNeedsExactlyOneRoutingChoice(t *testing.T) {
	refuse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n"),
		`listeners[0] "": mode dr needs exactly one of vpn, sni or a target.site that names a site`)
	both := mut(t, baseDR, ordersVPN, ordersVPN+"    sni:\n      routes:\n        - host: x.example.com\n          vpn: orders\n")
	refuse(t, both, "listeners[0]", `"vpn and sni"`)
	refuse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: nope\n"),
		`listeners[0].vpn "nope": names no declared VPN`, "declare it under vpns")
	refuse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: \"no such\"\n"),
		`listeners[0].vpn "no such": names no declared VPN`)
	refuse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: [a]\n"), "listeners[0].vpn", "not a single value")
}

func TestSNIRules(t *testing.T) {
	refuse(t, mut(t, baseDR, "protocol: tcps", "protocol: tcp"), "listeners[1].sni", "needs the protocol tcps, wss or https")
	for _, p := range []string{"wss", "https"} {
		mustParse(t, mut(t, baseDR, "protocol: tcps", "protocol: "+p))
	}
	refuse(t, mut(t, baseDR, `host: "*.pay.example.com"`, "host: ORDERS.msg.example.com"),
		`listeners[1].sni.routes[1].host "orders.msg.example.com": repeats listeners[1].sni.routes[0].host`)
	refuse(t, mut(t, baseDR, "          vpn: payments\n", ""),
		`listeners[1].sni.routes[1] "neither": needs exactly one of vpn or a target.site that names a site`)
	refuse(t, mut(t, baseDR, "host: orders.msg.example.com", "host: \"a b\""), "listeners[1].sni.routes[0].host")
	refuse(t, mut(t, baseDR, "host: orders.msg.example.com", "host: [a]"), "listeners[1].sni.routes[0].host", "not a single value")
	refuse(t, mut(t, baseDR, "          vpn: payments\n", "          vpn: nope\n"), `listeners[1].sni.routes[1].vpn "nope": names no declared VPN`)
	refuse(t, mut(t, baseDR, "    sni:\n", "    sni:\n      peek_timeout: 31s\n"), `listeners[1].sni.peek_timeout "31s": above 30s`)
	refuse(t, mut(t, baseDR, "    sni:\n", "    sni:\n      no_sni: allow\n"), `listeners[1].sni.no_sni "allow"`)

	var b strings.Builder
	for i := 0; i < 257; i++ {
		fmt.Fprintf(&b, "        - host: h%d.example.com\n          vpn: orders\n", i)
	}
	routes := mut(t, baseDR, "        - host: orders.msg.example.com\n          vpn: orders\n        - host: \"*.pay.example.com\"\n          vpn: payments\n", b.String())
	refuse(t, routes, `listeners[1].sni.routes "257 routes": more than 256 routes`)
}

func TestSNIDefault(t *testing.T) {
	withDefault := func(def string) string {
		return mut(t, baseDR, "    sni:\n      routes:\n", "    sni:\n      "+def+"\n      routes:\n")
	}
	// A policy of default needs sni.default.
	refuse(t, mut(t, baseDR, "    sni:\n", "    sni:\n      no_sni: default\n"),
		`listeners[1].sni.default "not set": a no_sni or unknown_sni policy of default needs sni.default`)
	refuse(t, mut(t, baseDR, "    sni:\n", "    sni:\n      unknown_sni: default\n"), "needs sni.default")
	mustParse(t, mut(t, baseDR, "    sni:\n", "    sni:\n      unknown_sni: default\n      default: { vpn: orders }\n"))

	// The block form with a vpn; null values read as not set.
	cfg := mustParse(t, withDefault("default: { vpn: orders, target: ~ }"))
	if d := cfg.Listeners[1].SNI.Default; d == nil || d.VPN != "orders" || d.Name != "sni-default" || d.Target != model.DefaultTarget() {
		t.Fatalf("default = %+v", d)
	}
	// A null default is no default.
	if d := mustParse(t, withDefault("default: ~")).Listeners[1].SNI.Default; d != nil {
		t.Fatalf("default = %+v, want none", d)
	}

	// The scalar form names a site.
	cfg = mustParse(t, withDefault("default: site-a"))
	want := &model.RouteSpec{Name: "sni-default", Target: model.Target{Site: "site-a", Node: model.SelectorActive}}
	if !reflect.DeepEqual(cfg.Listeners[1].SNI.Default, want) {
		t.Fatalf("default = %+v, want %+v", cfg.Listeners[1].SNI.Default, want)
	}
	cfg = mustParse(t, withDefault("default: { vpn: ~, target: { site: site-a, node: standby } }"))
	if d := cfg.Listeners[1].SNI.Default; d.Target.Site != "site-a" || d.Target.Node != model.SelectorStandby || d.VPN != "" {
		t.Fatalf("default = %+v", d)
	}
	refuse(t, withDefault("default: site-z"), `listeners[1].sni.default.target.site "site-z": names no declared site`)
	refuse(t, withDefault("default: [a]"), "listeners[1].sni.default.target.site", "not a single value")

	// The block form's own rules.
	refuse(t, withDefault("default: {}"), `listeners[1].sni.default "neither": needs exactly one of vpn or a target.site that names a site`)
	refuse(t, withDefault("default: { vpn: orders, target: { site: site-a } }"),
		`listeners[1].sni.default "both": needs exactly one of vpn or a target.site that names a site`)
	refuse(t, withDefault("default: { vpn: nope }"), `listeners[1].sni.default.vpn "nope": names no declared VPN`)
	got := refuse(t, withDefault("default: { vpn: orders, color: red }"), `listeners[1].sni.default "color": unknown key at line `)
	if !strings.Contains(got, "sni.default has vpn and target") {
		t.Fatalf("hint missing: %s", got)
	}
	refuse(t, withDefault("default: { target: { site: site-a, color: red } }"), `listeners[1].sni.default "color": unknown key`)
	refuse(t, mut(t, baseDR, "    sni:\n      routes:\n", "    sni:\n      default:\n        vpn: orders\n        vpn: payments\n      routes:\n"),
		`listeners[1].sni.default "vpn": key written twice (line `)
	refuse(t, withDefault("default: { vpn: orders, target: 5 }"), `listeners[1].sni.default "target": must be a block with site and node (line `)
	refuse(t, withDefault("default: { vpn: [a] }"), "listeners[1].sni.default.vpn", "not a single value")
}

func TestAllowSources(t *testing.T) {
	with := func(entries string) string {
		return mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    allow_sources: "+entries+"\n")
	}
	if got := mustParse(t, with("[]")).Listeners[0].AllowSources; got != nil {
		t.Fatalf("an empty list = %v, want none (all sources)", got)
	}
	cfg := mustParse(t, with(`[10.20.0.0/16, "2001:db8::/32", 192.0.2.7]`))
	want := []netip.Prefix{netip.MustParsePrefix("10.20.0.0/16"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("192.0.2.7/32")}
	if !reflect.DeepEqual(cfg.Listeners[0].AllowSources, want) {
		t.Fatalf("allow_sources = %v", cfg.Listeners[0].AllowSources)
	}
	refuse(t, with("[10.20.1.0/16]"), `config: listeners[0].allow_sources[0] "10.20.1.0/16": host bits set; write 10.20.0.0/16`)
	refuse(t, with("[10.0.0.0/8, 10.0.0.0/8]"), `listeners[0].allow_sources[1] "10.0.0.0/8": duplicate of entry 0`)
	refuse(t, with("[192.0.2.7, 192.0.2.7/32]"), `listeners[0].allow_sources[1] "192.0.2.7/32": duplicate of entry 0`)
	refuse(t, with(`["::ffff:10.0.0.1"]`), "is an IPv4-mapped IPv6 entry", "write the IPv4 form 10.0.0.1")
	refuse(t, with("[[1]]"), "listeners[0].allow_sources[0]", "not a single value")
	refuse(t, with("10.0.0.0/8"), "wrong shape of value")

	entries := func(n int) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprintf("10.%d.%d.%d", i/65536, i/256%256, i%256)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	mustParse(t, with(entries(256)))
	refuse(t, with(entries(257)), `listeners[0].allow_sources [257 entries]: more than 256 entries`)
}

func TestBackendPortOverrides(t *testing.T) {
	with := func(m string) string {
		return mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    backend_port_overrides: "+m+"\n")
	}
	mustParse(t, with("{ a1: 55556, a2: 55557 }"))
	refuse(t, with("{ zz: 55556 }"), `listeners[0].backend_port_overrides[zz] "zz": names no declared node`)
	refuse(t, with("{ a1: 70000 }"), `listeners[0].backend_port_overrides[a1] "70000"`)
	refuse(t, with("{ a1: ~ }"), "listeners[0].backend_port_overrides[a1]", "empty")
	// A key with a bracket is an undeclared node, not a missing rule.
	got := refuse(t, with(`{ "a]b": 1 }`), "names no declared node")
	if strings.Contains(got, "no validation rule") {
		t.Fatalf("an unregistered path leaks into the message: %s", got)
	}
	// A hostile key is neither echoed nor allowed into the path.
	got = refuse(t, with(`{ "a;b": 1 }`), "listeners[0].backend_port_overrides[a?b]", "(value not shown)")
	if strings.Contains(got, "a;b") {
		t.Fatalf("the key is echoed: %s", got)
	}
	// Node names are unique in the group, so a key picks one node: in dr mode
	// an override names a node of either site.
	cfg := mustParse(t, mut(t, baseDR, ordersVPN, ordersVPN+"    backend_port_overrides: { b1: 55556 }\n"))
	if got := cfg.Listeners[0].PortFor(model.NodeID{Site: "site-b", Name: "b1"}); got != 55556 {
		t.Fatalf("port for b1 = %d", got)
	}
}

// clientHA is a ha config with a plain listener and a listener that asks for
// the client address upstream.
func clientHA(t *testing.T, extra string) string {
	t.Helper()
	doc := baseHA + "  - name: tproxy\n    bind: \"0.0.0.0:55556\"\n    protocol: tcp\n    backend_port: 55555\n" +
		"    upstream_source: client\n" + extra
	return doc
}

func TestUpstreamSourceIsProxyOnlyUntilTransparentLands(t *testing.T) {
	got := refuse(t, mut(t, baseHA, "backend_port: 55555", "backend_port: 55555\n    upstream_source: client")+"admin:\n  bind: \"127.0.0.1:9900\"\n",
		`listeners[0].upstream_source "client": is not available in this build`, "set upstream_source to proxy")
	if strings.Contains(got, "wildcard") {
		t.Fatalf("a loopback admin bind reports only the refusal: %s", got)
	}
	refuse(t, mut(t, baseHA, "backend_port: 55555", "backend_port: 55555\n    upstream_source: other"), `listeners[0].upstream_source "other"`)
	cfg := mustParseGates(t, mut(t, baseHA, "backend_port: 55555", "backend_port: 55555\n    upstream_source: client")+"admin:\n  bind: \"127.0.0.1:9900\"\n", gates{transparent: true})
	if cfg.Listeners[0].SourceMode != model.SourceClient {
		t.Fatalf("source mode = %q", cfg.Listeners[0].SourceMode)
	}
}

func TestClientListenerRefusesAWildcardAdminBind(t *testing.T) {
	for _, bind := range []string{"0.0.0.0:9900", "[::]:9900", "[::ffff:0.0.0.0]:9900"} {
		t.Run(bind, func(t *testing.T) {
			doc := baseHA + "admin:\n  bind: \"" + bind + "\"\n"
			doc = mut(t, doc, "backend_port: 55555", "backend_port: 55555\n    upstream_source: client")
			// Gate closed: the wildcard error stands next to the refusal of client.
			refuse(t, doc,
				`listeners[0].upstream_source "client": is not available in this build`,
				`admin.bind "`+bind+`": is a wildcard address, and a listener has upstream_source client`,
				"bind admin.bind to a loopback address such as 127.0.0.1:9900, or to one specific address")
			// The rule runs whatever the gate says.
			refuseGates(t, doc, gates{transparent: true}, "is a wildcard address")
		})
	}
	// A specific address and a loopback address pass; so does a wildcard with
	// no client listener.
	mustParseGates(t, clientHA(t, "admin:\n  bind: \"192.0.2.10:9900\"\n"), gates{transparent: true})
	mustParse(t, baseHA)
}

func TestTransparentTopology(t *testing.T) {
	open := gates{transparent: true}
	admin := "admin:\n  bind: \"127.0.0.1:9900\"\n"
	multi := "transparent:\n  topology: multi-active\n"
	if got := mustParse(t, baseHA).Topology; got != model.TopologyActivePassive {
		t.Fatalf("default topology = %q", got)
	}
	refuse(t, baseHA+"transparent:\n  topology: primary\n", `transparent.topology "primary": not one of: active-passive, multi-active`)

	// multi-active: a transparent listener needs allow_sources, and the error
	// names the listener.
	got := refuseGates(t, clientHA(t, admin+multi), open,
		`config: listeners[1].allow_sources []: required on a transparent listener when transparent.topology is multi-active; `+
			`list the client networks of this instance, or set transparent.topology to active-passive`)
	if strings.Contains(got, "listeners[0]") {
		t.Fatalf("the plain listener is named: %s", got)
	}
	withSources := mut(t, clientHA(t, admin+multi), "    upstream_source: client\n", "    upstream_source: client\n    allow_sources: [192.0.2.7]\n")
	cfg := mustParseGates(t, withSources, open)
	if cfg.Topology != model.TopologyMultiActive || len(cfg.Warnings) != 0 {
		t.Fatalf("topology %q, warnings %v", cfg.Topology, cfg.Warnings)
	}
	// active-passive with the same listener passes, explicit or default.
	mustParseGates(t, clientHA(t, admin+"transparent:\n  topology: active-passive\n"), open)
	mustParseGates(t, clientHA(t, admin), open)
	// Until client is accepted, the topology error stands next to the refusal.
	refuse(t, clientHA(t, admin+multi), `listeners[1].upstream_source "client": is not available in this build`, "listeners[1].allow_sources []")
}

func TestMultiActiveWithoutTransparentListenerWarnsOnce(t *testing.T) {
	cfg := mustParse(t, baseHA+"transparent:\n  topology: multi-active\n")
	if len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0], "multi-active") || !strings.Contains(cfg.Warnings[0], "no listener has upstream_source client") {
		t.Fatalf("warnings = %v, want one", cfg.Warnings)
	}
	for name, doc := range map[string]string{
		"explicit active-passive": baseHA + "transparent:\n  topology: active-passive\n",
		"key absent":              baseHA,
	} {
		if w := mustParse(t, doc).Warnings; len(w) != 0 {
			t.Fatalf("%s: warnings = %v, want none", name, w)
		}
	}
}

// Design 5: every selector that a broker of the group can serve is accepted,
// on a listener, on an SNI route and on the SNI default, and is kept as
// written.
func TestDesign5EverySelectorIsAccepted(t *testing.T) {
	for _, tgt := range []model.Target{
		{Site: "active", Node: model.SelectorActive},
		{Site: "active", Node: model.SelectorStandby},
		{Site: "standby", Node: model.SelectorActive},
		{Site: "standby", Node: model.SelectorStandby},
		{Site: "site-a", Node: model.SelectorActive},
		{Site: "site-b", Node: model.SelectorStandby},
	} {
		t.Run(tgt.Site+"/"+string(tgt.Node), func(t *testing.T) {
			written := "{ site: " + tgt.Site + ", node: " + string(tgt.Node) + " }"
			// A selector that names a site carries no vpn.
			vpn, vpnLine, vpnKey := model.VPNName("orders"), "    vpn: orders\n", "vpn: orders, "
			if tgt.NamesSite() {
				vpn, vpnLine, vpnKey = "", "", ""
			}
			cfg := mustParse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n"+vpnLine+"    target: "+written+"\n"))
			if got, want := cfg.Listeners[0].Routes[0], (model.RouteSpec{Name: "main", VPN: vpn, Target: tgt}); got != want {
				t.Errorf("listener: route %+v, want %+v", got, want)
			}
			sni := mut(t, baseDR, "    sni:\n      routes:\n", "    sni:\n      default: { "+vpnKey+"target: "+written+" }\n"+
				"      routes:\n        - { host: role.msg.example.com, "+vpnKey+"target: "+written+" }\n")
			ls := mustParse(t, sni).Listeners[1]
			if got, want := ls.Routes[0], (model.RouteSpec{Name: "sni-0", Host: "role.msg.example.com", VPN: vpn, Target: tgt}); got != want {
				t.Errorf("SNI route: %+v, want %+v", got, want)
			}
			if got, want := *ls.SNI.Default, (model.RouteSpec{Name: "sni-default", VPN: vpn, Target: tgt}); got != want {
				t.Errorf("SNI default: %+v, want %+v", got, want)
			}
		})
	}
}

// Design 5 in mode ha: one site, so either node of it by role or by the name
// of the site, and never a standby site.
func TestDesign5SelectorsInModeHA(t *testing.T) {
	target := func(s string) string {
		return mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    target: "+s+"\n")
	}
	mustParse(t, target("{ site: active, node: active }"))
	cfg := mustParse(t, target("{ node: standby }"))
	if slot, ok := cfg.Listeners[0].Routes[0].Target.Slot(); !ok || slot != model.SlotActiveStandby {
		t.Fatalf("slot = %v %v", slot, ok)
	}
	mustParse(t, target("{ site: site-a, node: active }"))
	mustParse(t, target("{ site: site-a, node: standby }"))
	for _, node := range []string{"active", "standby"} {
		got := refuse(t, target("{ site: standby, node: "+node+" }"),
			`listeners[0].target.site "standby": mode ha has one site, so there is never a standby site; use site: active, or mode dr with two sites`)
		if strings.Contains(got, "\n") {
			t.Errorf("standby/%s: want one line, got:\n%s", node, got)
		}
	}
	refuse(t, target("{ site: site-z }"), `listeners[0].target.site "site-z": names no declared site`, "use active, standby or one of: site-a")
	refuse(t, target("{ node: primary }"), `listeners[0].target.node "primary"`)
	// An ha group of one node has its own error, and the selector adds none.
	got := refuse(t, mut(t, target("{ node: standby }"), "      - name: a2\n        host: broker-a2.dc1.example.internal\n", ""), "names one broker")
	if strings.Contains(got, "listeners[0]") {
		t.Errorf("the selector is reported as well:\n%s", got)
	}
}

func TestNamedSiteTargetInDR(t *testing.T) {
	cfg := mustParse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    target: { site: site-a, node: active }\n"))
	r := cfg.Listeners[0].Routes[0]
	if r.VPN != "" || !r.Target.NamesSite() {
		t.Fatalf("route = %+v", r)
	}
	// A vpn together with a named site is always an error: on a listener, on
	// an SNI route and on the SNI default (TestSNIDefault).
	both := mut(t, baseDR, ordersVPN, ordersVPN+"    target: { site: site-a, node: active }\n")
	refuse(t, both, `listeners[0] "vpn and target.site": mode dr needs exactly one of`)
	refuse(t, mut(t, baseDR, "          vpn: payments\n", "          vpn: payments\n          target: { site: site-a, node: active }\n"),
		`listeners[1].sni.routes[1] "both": needs exactly one of vpn or a target.site that names a site`)
}

// Design 5: a standby node selector is refused where it can never find a
// second node. One mistake is one line.
func TestDesign5StandbyNodeWhereNoSecondNodeExists(t *testing.T) {
	const a2, b2 = "      - name: a2\n        host: broker-a2.dc1.example.internal\n", "      - name: b2\n        host: broker-b2.dc2.example.internal\n"
	oneLine := func(t *testing.T, doc, want string) {
		t.Helper()
		if got := refuse(t, doc, want); strings.Contains(got, "\n") {
			t.Errorf("want one line, got:\n%s", got)
		}
	}
	// place puts a route with the target on a listener, on an SNI route and on
	// the SNI default; vpn is the key of a role selector and is empty for a
	// selector that names a site.
	place := map[string]func(t *testing.T, doc, vpn, target string) string{
		"listeners[0].target": func(t *testing.T, doc, vpn, target string) string {
			return mut(t, doc, ordersVPN, "    backend_port: 55555\n"+indent("    ", nonEmpty(vpn, "target: "+target)))
		},
		"listeners[1].sni.routes[0].target": func(t *testing.T, doc, vpn, target string) string {
			return mut(t, doc, "          vpn: orders\n", indent("          ", nonEmpty(vpn, "target: "+target)))
		},
		"listeners[1].sni.default.target": func(t *testing.T, doc, vpn, target string) string {
			return mut(t, doc, "    sni:\n", "    sni:\n      default:\n"+indent("        ", nonEmpty(vpn, "target: "+target)))
		},
	}
	for path, put := range place {
		t.Run(path, func(t *testing.T) {
			asymmetric := mut(t, baseDR, b2, "")
			t.Run("a named site of one node", func(t *testing.T) {
				oneLine(t, put(t, asymmetric, "", "{ site: site-b, node: standby }"),
					path+`.node "standby": site site-b has one node, so it never has a standby node; use node: active, or add a second node to the site`)
				mustParse(t, put(t, asymmetric, "", "{ site: site-a, node: standby }"))
				mustParse(t, put(t, asymmetric, "", "{ site: site-b, node: active }"))
			})
			t.Run("a role selector in a group with one node at each site", func(t *testing.T) {
				single := mut(t, asymmetric, a2, "")
				for _, site := range []string{"active", "standby"} {
					oneLine(t, put(t, single, "vpn: orders", "{ site: "+site+", node: standby }"),
						path+`.node "standby": every site of the group has one node, so no site ever has a standby node; use node: active, or add a second node to a site`)
				}
				mustParse(t, put(t, single, "vpn: orders", "{ site: standby, node: active }"))
			})
			t.Run("a role selector in an asymmetric group loads", func(t *testing.T) {
				for _, site := range []string{"active", "standby"} {
					mustParse(t, put(t, asymmetric, "vpn: orders", "{ site: "+site+", node: standby }"))
				}
			})
		})
	}
	// A site without a node has its own error; the selector adds none.
	none := mut(t, mut(t, baseDR, "      - name: b1\n        host: broker-b1.dc2.example.internal\n"+b2, ""), "  - name: site-b\n    nodes:\n", "  - name: site-b\n    nodes: []\n")
	oneLine(t, place["listeners[0].target"](t, none, "", "{ site: site-b, node: standby }"), `sites[1].nodes "0 nodes"`)
}

func nonEmpty(lines ...string) []string {
	return slices.DeleteFunc(lines, func(l string) bool { return l == "" })
}

// Design 3: a listener with an sni block has no target of its own, whatever
// the target says; its routes do not inherit one (E72).
func TestTargetBesideSNIIsRefused(t *testing.T) {
	const want = `listeners[1].target "target": a listener with an sni block has no target of its own, each of its routes has one; ` +
		`remove it and write target on each route and on sni.default`
	for _, target := range []string{
		"{ site: active, node: active }", "{ node: active }", "{ site: standby }",
		// Named sites, a value no selector has: the one line says what to do.
		"{ site: site-a }", "{ site: site-z }", "{ node: primary }",
	} {
		if got := refuse(t, mut(t, baseDR, "    sni:\n", "    target: "+target+"\n    sni:\n"), want); strings.Contains(got, "\n") {
			t.Errorf("target %s: want one line, got:\n%s", target, got)
		}
	}
	// Nothing written is no target.
	for _, target := range []string{"~", "{}", "{ site: ~, node: ~ }"} {
		cfg := mustParse(t, mut(t, baseDR, "    sni:\n", "    target: "+target+"\n    sni:\n"))
		for _, r := range cfg.Listeners[1].Routes {
			if r.Target != model.DefaultTarget() {
				t.Errorf("target %s: route %+v, want the default selector", target, r)
			}
		}
	}
	// In mode ha the sni block itself is the mistake.
	ha := mut(t, mut(t, baseHA, "protocol: tcp", "protocol: tcps"), "    backend_port: 55555\n",
		"    backend_port: 55555\n    target: { node: standby }\n    sni:\n      routes:\n        - host: x.example.com\n          vpn: orders\n")
	if got := refuse(t, ha, `listeners[0].sni "sni": mode ha has no sni block`); strings.Contains(got, "listeners[0].target") {
		t.Errorf("the target is reported as well:\n%s", got)
	}
}

func TestStandbySlotOfAPinnedVPNIsALoadError(t *testing.T) {
	audit := func(doc, target string) string {
		return mut(t, doc, ordersVPN, "    backend_port: 55555\n    vpn: audit\n    target: "+target+"\n")
	}
	// audit is pinned to site-a, which has two nodes in baseDR.
	mustParse(t, audit(baseDR, "{ site: active, node: standby }"))
	mustParse(t, audit(baseDR, "{ site: active, node: active }"))
	got := refuse(t, audit(baseDR, "{ site: standby, node: active }"),
		`listeners[0].vpn "audit": is pinned to site site-a, which has no standby site, so a standby/active slot can never be served`)
	if !strings.Contains(got, "declare the VPN without pinned_site") {
		t.Fatalf("hint missing: %s", got)
	}
	refuse(t, audit(baseDR, "{ site: standby, node: standby }"), "a standby/standby slot can never be served")
	// A replicated VPN has a standby site.
	mustParse(t, mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: orders\n    target: { site: standby, node: standby }\n"))
	// A pinned site of one node never has an active/standby slot.
	oneNode := mut(t, baseDR, "      - name: a2\n        host: broker-a2.dc1.example.internal\n", "")
	refuse(t, audit(oneNode, "{ site: active, node: standby }"),
		`listeners[0].vpn "audit": is pinned to site site-a, which has one node, so an active/standby slot can never be served`)
	mustParse(t, audit(oneNode, "{ site: active, node: active }"))
	// A pin that names no declared site, or a site without a node, has its
	// own error; the selector adds none.
	undeclared := audit(mut(t, baseDR, "pinned_site: site-a", "pinned_site: site-z"), "{ site: active, node: standby }")
	noNode := audit(mut(t, baseDR, siteA, "  - name: site-a\n    nodes: []\n"), "{ site: active, node: standby }")
	for want, doc := range map[string]string{
		`vpns[2].pinned_site "site-z": names no declared site`: undeclared,
		`sites[0].nodes "0 nodes"`:                             noNode,
	} {
		if got := refuse(t, doc, want); strings.Contains(got, "\n") || strings.Contains(got, "which has one node") {
			t.Errorf("want the one line %q, got:\n%s", want, got)
		}
	}
	// With one node at each site the rule of the group says it, once.
	single := mut(t, oneNode, "      - name: b2\n        host: broker-b2.dc2.example.internal\n", "")
	if got := refuse(t, audit(single, "{ site: active, node: standby }"), "every site of the group has one node"); strings.Contains(got, "\n") {
		t.Fatalf("want one line, got:\n%s", got)
	}
	// The same rule on an SNI route.
	route := mut(t, baseDR, "          vpn: payments\n", "          vpn: audit\n          target: { site: standby, node: active }\n")
	refuse(t, route, `listeners[1].sni.routes[1].vpn "audit": is pinned to site site-a`)
}

func TestARefusedAllowSourcesIsNotTheEmptyList(t *testing.T) {
	open := gates{transparent: true}
	admin := "admin:\n  bind: \"127.0.0.1:9900\"\n"
	multi := "transparent:\n  topology: multi-active\n"
	with := func(entries string) string {
		return mut(t, clientHA(t, admin+multi), "    upstream_source: client\n", "    upstream_source: client\n    allow_sources: "+entries+"\n")
	}
	got := refuseGates(t, with("[10.20.1.0/16]"), open, "host bits set; write 10.20.0.0/16")
	if strings.Contains(got, "allow_sources []") {
		t.Fatalf("a written list is reported as empty: %s", got)
	}
	// Every entry that is not a single value is reported, not only the first.
	got = refuseGates(t, with("[[1], [2]]"), open, "listeners[1].allow_sources[0]", "listeners[1].allow_sources[1]")
	if strings.Contains(got, "allow_sources []") {
		t.Fatalf("a written list is reported as empty: %s", got)
	}
}

func TestBindsThatOpenOneSocketAreRefused(t *testing.T) {
	second := func(bind string) string {
		return "  - name: second\n    bind: \"" + bind + "\"\n    protocol: tcp\n    backend_port: 55555\n"
	}
	// 0.0.0.0 and :: are one dual-stack wildcard socket; an IPv4-mapped
	// address is its IPv4 address.
	for _, bind := range []string{"[::]:55555", "[::ffff:0.0.0.0]:55555"} {
		refuse(t, baseHA+second(bind), "listeners[1].bind", "repeats the bind address of listeners[0].bind", "0.0.0.0 and :: open one wildcard socket")
	}
	loopback := mut(t, baseHA, `bind: "0.0.0.0:55555"`, `bind: "127.0.0.1:55555"`)
	refuse(t, loopback+second("[::ffff:127.0.0.1]:55555"), "repeats the bind address of listeners[0].bind")
	// The admin endpoint is one of the sockets: [::] next to the default
	// admin.bind (0.0.0.0:9900) is one socket.
	refuse(t, mut(t, baseHA, `bind: "0.0.0.0:55555"`, `bind: "[::]:9900"`), "listeners[0].bind", "repeats the bind address of admin.bind")
	// Two specific addresses of one port are two sockets.
	mustParse(t, loopback+second("[::1]:55555"))
	mustParse(t, loopback+second("10.0.0.5:55555"))
}

func TestAWildcardAndAnotherAddressOnOnePortAreRefused(t *testing.T) {
	// On the network "tcp" a wildcard bind (0.0.0.0 or ::) is the dual-stack
	// socket of both families, so the second socket of that port fails at
	// Listen whatever its address, in whichever order they are written.
	pair := func(first, second string) string {
		one := func(name, bind string) string {
			return "  - name: " + name + "\n    bind: \"" + bind + "\"\n    protocol: tcp\n    backend_port: 55555\n"
		}
		return mut(t, baseHA, "listeners:\n"+listenerHA, "listeners:\n"+one("first", first)+one("second", second))
	}
	const hint = "give them different ports, or bind only specific addresses"
	for _, c := range [][2]string{
		{"0.0.0.0:55555", "127.0.0.1:55555"},
		{"127.0.0.1:55555", "0.0.0.0:55555"},
		{"[::]:55555", "127.0.0.1:55555"},
		{"127.0.0.1:55555", "[::]:55555"},
		{"[::]:55555", "[::1]:55555"},
		{"[::1]:55555", "[::]:55555"},
		{"0.0.0.0:55555", "[::1]:55555"},
		{"[::ffff:0.0.0.0]:55555", "10.0.0.5:55555"},
	} {
		t.Run(c[0]+" "+c[1], func(t *testing.T) {
			got := refuse(t, pair(c[0], c[1]), "listeners[1].bind", "overlaps listeners[0].bind ("+c[0]+")", hint)
			if strings.Contains(got, "\n") {
				t.Fatalf("want one problem, got:\n%s", got)
			}
		})
	}
	// The admin endpoint is one of the sockets.
	got := refuse(t, mut(t, baseHA, `bind: "0.0.0.0:55555"`, `bind: "127.0.0.1:9900"`), "listeners[0].bind", "overlaps admin.bind (0.0.0.0:9900)")
	if strings.Contains(got, "\n") {
		t.Fatalf("want one problem, got:\n%s", got)
	}
	refuse(t, mut(t, baseHA, `bind: "0.0.0.0:55555"`, `bind: "0.0.0.0:9901"`)+"admin:\n  bind: \"127.0.0.1:9901\"\n", "listeners[0].bind", "overlaps admin.bind (127.0.0.1:9901)")
	// Other ports, and specific addresses only, stay accepted.
	mustParse(t, pair("0.0.0.0:55555", "127.0.0.1:55556"))
	mustParse(t, pair("127.0.0.1:55555", "10.0.0.5:55555"))
	mustParse(t, mut(t, baseHA, `bind: "0.0.0.0:55555"`, `bind: "127.0.0.1:55555"`)+"admin:\n  bind: \"127.0.0.1:9900\"\n")
}
