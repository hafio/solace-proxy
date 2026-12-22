package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestDiffNoChangeIsEmpty(t *testing.T) {
	cfg := mustParse(t, baseDR)
	d := Diff(cfg, mustParse(t, baseDR))
	if !reflect.DeepEqual(d, Delta{}) || d.RestartRequired() {
		t.Fatalf("delta = %+v", d)
	}
	// A change that is not a listener's leaves the sockets alone.
	d = Diff(cfg, mustParse(t, baseDR+"limits:\n  max_peeks: 10\n"))
	if !reflect.DeepEqual(d, Delta{}) {
		t.Fatalf("delta = %+v", d)
	}
}

func TestDiffSameBindIsATableChange(t *testing.T) {
	open := gates{targets: true, transparent: true}
	admin := "admin:\n  bind: \"127.0.0.1:9900\"\n"
	old := mustParse(t, baseDR+admin)
	const bind = "0.0.0.0:55555"
	cases := map[string]string{
		"name":            mut(t, baseDR, "name: orders-smf", "name: orders-two"),
		"protocol":        mut(t, baseDR, "protocol: tcp\n", "protocol: ws\n"),
		"vpn":             mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: payments\n"),
		"backend port":    mut(t, baseDR, "backend_port: 55555", "backend_port: 55556"),
		"cap":             mut(t, baseDR, ordersVPN, ordersVPN+"    max_connections: 5\n"),
		"allow_sources":   mut(t, baseDR, ordersVPN, ordersVPN+"    allow_sources: [192.0.2.0/24]\n"),
		"port override":   mut(t, baseDR, ordersVPN, ordersVPN+"    backend_port_overrides: { a1: 1 }\n"),
		"target":          mut(t, baseDR, ordersVPN, ordersVPN+"    target: { site: standby, node: active }\n"),
		"upstream_source": mut(t, baseDR, ordersVPN, ordersVPN+"    upstream_source: client\n"),
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			d := Diff(old, mustParseGates(t, doc+admin, open))
			if !reflect.DeepEqual(d, Delta{Changed: []string{bind}}) {
				t.Fatalf("delta = %+v, want one changed table at %s", d, bind)
			}
		})
	}
	// The SNI table of the second listener.
	renamed := mut(t, baseDR, "host: orders.msg.example.com", "host: orders2.msg.example.com")
	if d := Diff(old, mustParse(t, renamed+admin)); !reflect.DeepEqual(d, Delta{Changed: []string{"0.0.0.0:55443"}}) {
		t.Fatalf("delta = %+v", d)
	}
}

func TestDiffBindAddedAndRemoved(t *testing.T) {
	one := mustParse(t, baseHA)
	two := mustParse(t, baseHA+"  - name: smf2\n    bind: \"0.0.0.0:55556\"\n    protocol: tcp\n    backend_port: 55555\n")
	if d := Diff(one, two); !reflect.DeepEqual(d, Delta{Added: []string{"0.0.0.0:55556"}}) {
		t.Fatalf("added: %+v", d)
	}
	if d := Diff(two, one); !reflect.DeepEqual(d, Delta{Removed: []string{"0.0.0.0:55556"}}) {
		t.Fatalf("removed: %+v", d)
	}
	moved := mut(t, baseHA, "bind: \"0.0.0.0:55555\"", "bind: \"0.0.0.0:55557\"")
	if d := Diff(one, mustParse(t, moved)); !reflect.DeepEqual(d, Delta{Added: []string{"0.0.0.0:55557"}, Removed: []string{"0.0.0.0:55555"}}) {
		t.Fatalf("moved: %+v", d)
	}
}

func TestDiffSwappedBindsAreTableChangesOnTheExistingSockets(t *testing.T) {
	old := mustParse(t, baseDR)
	swapped := mut(t, mut(t, baseDR, "0.0.0.0:55555", "SWAP"), "0.0.0.0:55443", "0.0.0.0:55555")
	swapped = strings.Replace(swapped, "SWAP", "0.0.0.0:55443", 1)
	d := Diff(old, mustParse(t, swapped))
	want := Delta{Changed: []string{"0.0.0.0:55443", "0.0.0.0:55555"}}
	if !reflect.DeepEqual(d, want) {
		t.Fatalf("delta = %+v, want %+v", d, want)
	}
}

// Socket identity is the bind, so the order of the list is no change.
func TestDiffReorderedListenersIsEmpty(t *testing.T) {
	old := mustParse(t, baseDR)
	next := mustParse(t, baseDR)
	if len(next.Listeners) < 2 {
		t.Fatalf("the config holds %d listeners, want at least 2", len(next.Listeners))
	}
	next.Listeners[0], next.Listeners[1] = next.Listeners[1], next.Listeners[0]
	if d := Diff(old, next); !reflect.DeepEqual(d, Delta{}) {
		t.Fatalf("delta = %+v, want an empty one", d)
	}
}

func TestDiffTopologyIsValidationOnly(t *testing.T) {
	d := Diff(mustParse(t, baseHA), mustParse(t, baseHA+"transparent:\n  topology: multi-active\n"))
	if !reflect.DeepEqual(d, Delta{TopologyChanged: true}) || d.RestartRequired() {
		t.Fatalf("delta = %+v", d)
	}
}

func TestDiffRestartKeys(t *testing.T) {
	old := mustParse(t, baseHA)
	cases := []struct {
		name string
		doc  string
		want []string
	}{
		{"group", mut(t, baseHA, "group: emea-prod", "group: other"), []string{"group"}},
		{"admin.bind", baseHA + "admin:\n  bind: \"0.0.0.0:9901\"\n", []string{"admin.bind"}},
		{"admin.pprof", baseHA + "admin:\n  bind: \"127.0.0.1:9900\"\n  pprof: true\n", []string{"admin.bind", "admin.pprof"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Diff(old, mustParse(t, c.doc))
			if !reflect.DeepEqual(d.Restart, c.want) || !d.RestartRequired() {
				t.Fatalf("restart = %v, want %v", d.Restart, c.want)
			}
		})
	}
	d := Diff(old, mustParse(t, baseDR))
	if !reflect.DeepEqual(d.Restart, []string{"mode"}) {
		t.Fatalf("mode change: restart = %v", d.Restart)
	}
	only := mustParse(t, baseHA+"admin:\n  pprof: false\n")
	if d := Diff(old, only); d.RestartRequired() {
		t.Fatalf("an explicit default is no change: %+v", d)
	}
}

func TestDiffRespellingABindIsARemovalAndAnAddition(t *testing.T) {
	// The identity of a socket is the bind as written. 0.0.0.0:55555 and
	// [::]:55555 open one socket, but a reload cannot move a socket to another
	// spelling while the old one is open: it is a restart.
	old := mustParse(t, baseHA)
	respelled := mustParse(t, mut(t, baseHA, `bind: "0.0.0.0:55555"`, `bind: "[::]:55555"`))
	want := Delta{Added: []string{"[::]:55555"}, Removed: []string{"0.0.0.0:55555"}}
	if d := Diff(old, respelled); !reflect.DeepEqual(d, want) {
		t.Fatalf("delta = %+v, want %+v", d, want)
	}
}

func TestSocketsConflict(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
		why  string
	}{
		{"127.0.0.1:8000", "127.0.0.2:8000", false, "two specific addresses on one port are two sockets"},
		{"127.0.0.1:8000", "127.0.0.1:8001", false, "another port"},
		{"0.0.0.0:8000", "[::]:8000", true, "both spellings of the one wildcard socket"},
		{"0.0.0.0:8000", "127.0.0.1:8000", true, "a wildcard and a specific address on one port"},
		{"127.0.0.1:8000", "[::]:8000", true, "a specific address and the dual-stack wildcard"},
		{"[::ffff:127.0.0.1]:8000", "127.0.0.1:8000", true, "an IPv4-mapped address is its IPv4 address"},
		{"[::]:8000", "[::]:9000", false, "a wildcard on another port"},
	} {
		if got := SocketsConflict(tc.a, tc.b); got != tc.want {
			t.Errorf("SocketsConflict(%q, %q) = %v, want %v: %s", tc.a, tc.b, got, tc.want, tc.why)
		}
		if got := SocketsConflict(tc.b, tc.a); got != tc.want {
			t.Errorf("SocketsConflict(%q, %q) = %v, want %v (swapped): %s", tc.b, tc.a, got, tc.want, tc.why)
		}
	}
}
