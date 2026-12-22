package config

import (
	"slices"
	"strings"
	"testing"
)

const (
	noticeStandbyNode = "an HA-standby node rejects messaging connections; the route is for management (SEMP, monitoring)"
	noticeStandbySite = "a standby message VPN rejects a login unless the client profile allows clients to connect while it is standby, and such a client has limited rights: " +
		"direct messages, no guaranteed publish, no endpoint create or modify, and consume only from an endpoint with ack propagation disabled; " +
		"the route is also for management (SEMP, monitoring) of that site"

	noticeNamedSiteA = "the route is fixed to the active node of site site-a, whatever the state of the message VPNs there; it never moves to another site, and a message VPN that is standby there rejects a login unless the client profile allows it"
)

// Design 5: a selector other than the default gives one notice that states
// what the broker does, whichever kind of route carries it; the default gives
// none.
func TestDesign5NoticePerSelector(t *testing.T) {
	doc := mut(t, baseDR, ordersVPN, ordersVPN+"    target: { site: standby, node: active }\n")
	doc = mut(t, doc, "          vpn: orders\n", "          vpn: orders\n          target: { node: standby }\n")
	doc = mut(t, doc, "    sni:\n", "    sni:\n      default: site-a\n")
	doc += "  - { name: nodes-b, bind: \"0.0.0.0:55557\", protocol: tcp, backend_port: 8080, target: { site: site-b, node: standby } }\n" +
		"  - { name: both, bind: \"0.0.0.0:55558\", protocol: tcp, backend_port: 8080, vpn: orders, target: { site: standby, node: standby } }\n" +
		// A default selector written out, on an sni block without a default route.
		"  - { name: plain, bind: \"0.0.0.0:55559\", protocol: tcps, backend_port: 8080, sni: { routes: [{ host: plain.example.com, vpn: orders, target: { site: active, node: active } }] } }\n"
	cfg := mustParse(t, doc)
	want := []string{
		`listeners[0].target "standby/active": ` + noticeStandbySite,
		`listeners[1].sni.routes[0].target "active/standby": ` + noticeStandbyNode,
		`listeners[1].sni.default.target "site-a/active": ` + noticeNamedSiteA,
		`listeners[2].target "site-b/standby": ` + noticeStandbyNode,
		`listeners[3].target "standby/standby": ` + noticeStandbyNode,
	}
	if !slices.Equal(cfg.Notices, want) {
		t.Fatalf("notices:\n%s\nwant:\n%s", strings.Join(cfg.Notices, "\n"), strings.Join(want, "\n"))
	}
	if len(cfg.Warnings) != 0 {
		t.Fatalf("a selector is not a warning: %v", cfg.Warnings)
	}
	// check-config prints each of them.
	report := cfg.Report()
	for _, n := range want {
		if !strings.Contains(report, "notice: "+n+"\n") {
			t.Errorf("the report lacks %q:\n%s", n, report)
		}
	}
	// In mode ha the selector picks the node of the one site.
	ha := mustParse(t, mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    target: { node: standby }\n")).Notices
	if !slices.Equal(ha, []string{`listeners[0].target "active/standby": ` + noticeStandbyNode}) {
		t.Fatalf("notices in mode ha: %v", ha)
	}
}

// Design 5: in a group with one node at one site a role selector with
// node: standby loads, and its notice says when it is refused.
func TestDesign5NoticeOfAStandbyNodeInAnAsymmetricGroup(t *testing.T) {
	asymmetric := mut(t, baseDR, "      - name: b2\n        host: broker-b2.dc2.example.internal\n", "")
	notices := func(vpnAndTarget string) []string {
		return mustParse(t, mut(t, asymmetric, ordersVPN, "    backend_port: 55555\n"+vpnAndTarget)).Notices
	}
	for _, site := range []string{"active", "standby"} {
		want := []string{`listeners[0].target "` + site + `/standby": ` + noticeStandbyNode +
			"; site site-b has one node, so while it is the " + site + " site of the VPN the route resets with standby-unavailable"}
		if got := notices("    vpn: orders\n    target: { site: " + site + ", node: standby }\n"); !slices.Equal(got, want) {
			t.Errorf("notices %q, want %q", got, want)
		}
	}
	// A named site and a pinned VPN never select the site with one node, and
	// an active node is there at both sites.
	for _, tc := range []struct{ route, want string }{
		{"    target: { site: site-a, node: standby }\n", `listeners[0].target "site-a/standby": ` + noticeStandbyNode},
		{"    vpn: audit\n    target: { site: active, node: standby }\n", `listeners[0].target "active/standby": ` + noticeStandbyNode},
		{"    vpn: orders\n    target: { site: standby, node: active }\n", `listeners[0].target "standby/active": ` + noticeStandbySite},
	} {
		if got := notices(tc.route); !slices.Equal(got, []string{tc.want}) {
			t.Errorf("route %q: notices %q, want %q", tc.route, got, tc.want)
		}
	}
}
