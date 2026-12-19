package validate

import (
	"sort"
	"strings"
	"testing"
)

// sample gives, for one registry key, a value the rule accepts and one it
// refuses. TestEveryRuleHasASample fails when a rule is added without a row.
type sample struct {
	key  string
	good string
	bad  string
}

func samples() []sample {
	rows := []sample{
		{"version", "1", "2"},
		{"mode", "dr", "mixed"},
		{"group", "emea-prod", "EMEA"},
		{"sites[].name", "site-a", "Site A"},
		{"sites[].nodes[].name", "a1", "A1"},
		{"sites[].nodes[].host", "broker-a1.dc1.example.internal", "a b"},
		{"sites[].nodes[].probe_host", "", "a b"},
		{"probes.interval", "3s", "1s"},
		{"probes.rise", "2", "1"},
		{"probes.fall", "3", "0"},
		{"probes.dns_refresh", "30s", "1s"},
		{"probes.semp.scheme", "https", "ftp"},
		{"probes.semp.port", "1943", "0"},
		{"probes.semp.allow_plaintext", "false", "maybe"},
		{"probes.semp.timeout", "5s", "31s"},
		{"probes.semp.username_file", "/run/secrets/semp-username", ""},
		{"probes.semp.password_file", "/run/secrets/semp-password", "secrets/rel"},
		{"probes.tls.ca_file", "", "ca.pem"},
		{"probes.tls.server_name", "", "*.example.com"},
		{"probes.tls.insecure_skip_verify", "false", "no"},
		{"resolution.hold", "15s", "11m"},
		{"transparent.topology", "active-passive", "both"},
		{"vpns[].name", "my vpn", "a*"},
		{"vpns[].pinned_site", "site-a", "Site-A"},
		{"listeners[].name", "orders-smf", "-orders"},
		{"listeners[].bind", "0.0.0.0:55555", "0.0.0.0:443"},
		{"listeners[].protocol", "tcps", "udp"},
		{"listeners[].backend_port", "55555", "70000"},
		{"listeners[].backend_port_overrides[]", "8080", "0"},
		{"listeners[].vpn", "orders", "a?"},
		{"listeners[].target.site", "standby", "Active"},
		{"listeners[].target.node", "active", "primary"},
		{"listeners[].max_connections", "0", "-1"},
		{"listeners[].allow_sources", "10.0.0.0/8", "10.0.0.1/8"},
		{"listeners[].upstream_source", "proxy", "peer"},
		{"listeners[].sni.peek_timeout", "5s", "31s"},
		{"listeners[].sni.no_sni", "reject", "ignore"},
		{"listeners[].sni.unknown_sni", "default", "ignore"},
		{"listeners[].sni.default", "site-a", "Site-A"},
		{"listeners[].sni.default.vpn", "orders", "*"},
		{"listeners[].sni.default.target.site", "active", "Active"},
		{"listeners[].sni.default.target.node", "standby", "primary"},
		{"listeners[].sni.routes[].host", "*.pay.example.com", "a b.example.com"},
		{"listeners[].sni.routes[].vpn", "payments", "a?"},
		{"listeners[].sni.routes[].target.site", "site-b", "Site-B"},
		{"listeners[].sni.routes[].target.node", "active", "primary"},
		{"limits.max_connections", "20000", "0"},
		{"limits.max_peeks", "1024", "65537"},
		{"limits.max_dials_per_node", "512", "0"},
		{"limits.max_per_source", "0", "-1"},
		{"limits.handshake_timeout", "10s", "61s"},
		{"limits.dial_timeout", "5s", "31s"},
		{"limits.half_close_timeout", "60s", "11m"},
		{"limits.fd_check", "enforce", "ignore"},
		{"keepalive.user_timeout", "auto", "2h"},
		{"admin.bind", "0.0.0.0:9900", "0.0.0.0:80"},
		{"admin.pprof", "true", "yes"},
		{"log.level", "info", "trace"},
		{"log.connections", "errors", "some"},
		{"reload.watch_interval", "0s", "11m"},
		{"shutdown.pre_stop_delay", "0s", "6m"},
		{"shutdown.drain_timeout", "20s", "2h"},
		{"shutdown.close_spread", "5s", "6m"},
	}
	for _, side := range []string{"client", "upstream"} {
		rows = append(rows,
			sample{"keepalive." + side + ".idle", "15s", "3h"},
			sample{"keepalive." + side + ".interval", "5s", "6m"},
			sample{"keepalive." + side + ".count", "3", "21"},
		)
	}
	return rows
}

func TestEveryRuleHasASample(t *testing.T) {
	reg := New()
	var want []string
	for _, s := range samples() {
		want = append(want, s.key)
	}
	sort.Strings(want)
	have := reg.Keys()
	if strings.Join(have, "\n") != strings.Join(want, "\n") {
		t.Errorf("registry keys and sample keys differ:\nregistry: %v\nsamples:  %v", have, want)
	}
}

func TestRegistryRules(t *testing.T) {
	reg := New()
	for _, s := range samples() {
		t.Run(s.key, func(t *testing.T) {
			path := strings.ReplaceAll(s.key, "[]", "[1]")
			if Key(path) != s.key {
				t.Fatalf("Key(%q) = %q, want %q", path, Key(path), s.key)
			}
			rule, ok := reg.Rule(path)
			if !ok {
				t.Fatalf("no rule for %q", path)
			}
			if rule.Key != s.key || rule.Doc == "" || rule.Check == nil {
				t.Errorf("rule = %+v, want key %q, a doc and a check", rule, s.key)
			}
			if err := reg.Check(path, s.good); err != nil {
				t.Errorf("Check(%q, %q) = %v, want nil", path, s.good, err)
			}
			_ = wantErr(t, reg.Check(path, s.bad), path)
		})
	}
}

func TestRegistryKeysAreSortedAndNormalized(t *testing.T) {
	keys := New().Keys()
	if !sort.StringsAreSorted(keys) || len(keys) < 60 {
		t.Errorf("Keys() = %d keys, sorted %v", len(keys), sort.StringsAreSorted(keys))
	}
	for _, k := range keys {
		if Key(k) != k {
			t.Errorf("key %q is not its own normal form (%q)", k, Key(k))
		}
	}
}

func TestRegistryDesignMessages(t *testing.T) {
	reg := New()
	tests := []struct{ path, value, want string }{
		{"probes.rise", "1",
			`config: probes.rise "1": below 2 (a node must be confirmed in a round after its first active answer, scenarios.md 3.9); set 2 or more`},
		{"probes.interval", "1s",
			`config: probes.interval "1s": below 2s (a round closes at its tick + interval - 1s); set 2s or more`},
		{"probes.semp.password_file", "",
			`config: probes.semp.password_file (value not shown): required in every mode, SEMP v1 is the only signal; mount the password of the read-only SEMP user as a file and name its path here`},
		{"probes.semp.username_file", "",
			`config: probes.semp.username_file (value not shown): required in every mode, SEMP v1 is the only signal; mount the user name of the read-only SEMP user as a file and name its path here`},
		{"listeners[1].bind", "0.0.0.0:443",
			`config: listeners[1].bind "0.0.0.0:443": port is below 1024; bind 1024 or higher and publish 443 from the container runtime`},
		{"listeners[0].allow_sources[2]", "10.20.1.0/16",
			`config: listeners[0].allow_sources[2] "10.20.1.0/16": host bits set; write 10.20.0.0/16`},
	}
	for _, tc := range tests {
		err := reg.Check(tc.path, tc.value)
		if err == nil || err.Error() != tc.want {
			t.Errorf("Check(%q, %q):\n got %v\nwant %s", tc.path, tc.value, err, tc.want)
		}
	}
}

func TestRegistryListRule(t *testing.T) {
	reg := New()
	rule, ok := reg.Rule("listeners[2].allow_sources")
	if !ok || !rule.IsList() {
		t.Fatalf("allow_sources rule = %+v, %v, want a list rule", rule, ok)
	}
	if err := reg.CheckList("listeners[2].allow_sources", []string{"10.0.0.0/8", "::1"}); err != nil {
		t.Errorf("CheckList(good) = %v", err)
	}
	_ = wantErr(t, reg.CheckList("listeners[2].allow_sources", []string{"10.0.0.0/8", "10.0.0.0/8"}), "listeners[2].allow_sources[1]")
	entry, ok := reg.Rule("listeners[0].allow_sources[3]")
	if !ok || entry.Key != "listeners[].allow_sources" {
		t.Errorf("entry path found %+v, %v, want the list rule", entry, ok)
	}
	scalar, _ := reg.Rule("mode")
	if scalar.IsList() {
		t.Error("mode is a list rule")
	}
	if _, ok := reg.Rule("mode[0]"); ok {
		t.Error("an entry path found a rule of a scalar field")
	}
}

func TestRegistryRefusesAnUnregisteredField(t *testing.T) {
	reg := New()
	if _, ok := reg.Rule("nope.nothing"); ok {
		t.Error("Rule found a rule for an unknown field")
	}
	ve := wantErr(t, reg.Check("nope.nothing", "x"), "nope.nothing")
	if !strings.Contains(ve.Rule, "no validation rule") {
		t.Errorf("Rule = %q", ve.Rule)
	}
	ve = wantErr(t, reg.CheckList("nope.nothing", nil), "nope.nothing")
	if !strings.Contains(ve.Rule, "no validation rule") {
		t.Errorf("Rule = %q", ve.Rule)
	}
	// A scalar field is not a list.
	ve = wantErr(t, reg.CheckList("mode", []string{"ha"}), "mode")
	if !strings.Contains(ve.Rule, "no validation rule") {
		t.Errorf("Rule = %q", ve.Rule)
	}
}

func TestOptional(t *testing.T) {
	check := Optional(Name)
	if err := check(testField, ""); err != nil {
		t.Errorf("Optional(Name)(\"\") = %v", err)
	}
	if err := check(testField, "ok"); err != nil {
		t.Errorf("Optional(Name)(ok) = %v", err)
	}
	_ = wantErr(t, check(testField, "Not Ok"), testField)
	// Required host stays required.
	_ = wantErr(t, New().Check("sites[0].nodes[0].host", ""), "sites[0].nodes[0].host")
}

func TestRegistriesAreIndependent(t *testing.T) {
	a, b := New(), New()
	keys := a.Keys()
	keys[0] = "mutated"
	if b.Keys()[0] == "mutated" || a.Keys()[0] == "mutated" {
		t.Error("Keys() shares storage with the registry")
	}
}

func TestSempFilesNeverEchoTheirValue(t *testing.T) {
	reg := New()
	for _, key := range []string{"probes.semp.username_file", "probes.semp.password_file"} {
		for _, value := range []string{
			"hunter2",           // a pasted secret
			"/run/secrets/../x", // echo-safe characters, bad path
			"/run/secrets/",     // echo-safe, not clean
			"relative/path",     // echo-safe, not absolute
			"/run/secrets/a;b",  // unsafe characters
			"",                  // missing
		} {
			err := reg.Check(key, value)
			ve := wantErr(t, err, key)
			if ve.Shown() || !strings.Contains(err.Error(), notShown) {
				t.Errorf("%s %q: error %q echoes or lacks the marker", key, value, err)
			}
			if value != "" && strings.Contains(err.Error(), value) {
				t.Errorf("%s: error %q holds the value", key, err)
			}
		}
		if err := reg.Check(key, "/run/secrets/ok"); err != nil {
			t.Errorf("%s good path: %v", key, err)
		}
	}
	// Other file keys keep echoing a safe value.
	ve := wantErr(t, reg.Check("probes.tls.ca_file", "ca.pem"), "probes.tls.ca_file")
	if !ve.Shown() {
		t.Error("probes.tls.ca_file no longer echoes a safe value")
	}
}
