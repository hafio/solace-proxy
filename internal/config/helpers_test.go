package config

import (
	"strings"
	"testing"
)

const sempBlock = "probes:\n" +
	"  semp:\n" +
	"    username_file: /run/secrets/semp-username\n" +
	"    password_file: /run/secrets/semp-password\n"

const siteA = "  - name: site-a\n" +
	"    nodes:\n" +
	"      - name: a1\n" +
	"        host: broker-a1.dc1.example.internal\n" +
	"      - name: a2\n" +
	"        host: broker-a2.dc1.example.internal\n"

const siteB = "  - name: site-b\n" +
	"    nodes:\n" +
	"      - name: b1\n" +
	"        host: broker-b1.dc2.example.internal\n" +
	"      - name: b2\n" +
	"        host: broker-b2.dc2.example.internal\n"

const listenerOrders = "  - name: orders-smf\n" +
	"    bind: \"0.0.0.0:55555\"\n" +
	"    protocol: tcp\n" +
	"    backend_port: 55555\n" +
	"    vpn: orders\n"

const listenerSNI = "  - name: tls-shared\n" +
	"    bind: \"0.0.0.0:55443\"\n" +
	"    protocol: tcps\n" +
	"    backend_port: 55443\n" +
	"    sni:\n" +
	"      routes:\n" +
	"        - host: orders.msg.example.com\n" +
	"          vpn: orders\n" +
	"        - host: \"*.pay.example.com\"\n" +
	"          vpn: payments\n"

// ordersVPN anchors the vpn key of the first listener of baseDR (the SNI
// routes hold the same key at a deeper indent).
const ordersVPN = "    backend_port: 55555\n    vpn: orders\n"

// baseDR is a valid HA-with-DR config; every test mutates it.
const baseDR = "version: 1\nmode: dr\ngroup: emea-prod\nsites:\n" + siteA + siteB +
	sempBlock +
	"vpns:\n  - name: orders\n  - name: payments\n  - name: audit\n    pinned_site: site-a\n" +
	"listeners:\n" + listenerOrders + listenerSNI

const listenerHA = "  - name: smf\n" +
	"    bind: \"0.0.0.0:55555\"\n" +
	"    protocol: tcp\n" +
	"    backend_port: 55555\n"

// baseHA is a valid HA-only config.
const baseHA = "version: 1\nmode: ha\ngroup: emea-prod\nsites:\n" + siteA +
	sempBlock +
	"listeners:\n" + listenerHA

// mut replaces the one occurrence of old in base and fails the test when old
// is not there, so a typo in a case cannot make it pass by doing nothing.
func mut(t *testing.T, base, old, repl string) string {
	t.Helper()
	if strings.Count(base, old) != 1 {
		t.Fatalf("the base config holds %d copies of %q, want 1", strings.Count(base, old), old)
	}
	return strings.Replace(base, old, repl, 1)
}

// withProbes adds lines under probes:.
func withProbes(t *testing.T, base string, lines ...string) string {
	t.Helper()
	return mut(t, base, "probes:\n", "probes:\n"+indent("  ", lines))
}

// withSemp adds lines under probes.semp:.
func withSemp(t *testing.T, base string, lines ...string) string {
	t.Helper()
	return mut(t, base, "  semp:\n", "  semp:\n"+indent("    ", lines))
}

func indent(pad string, lines []string) string {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(pad + l + "\n")
	}
	return b.String()
}

// mustParse loads a config the test expects to be valid.
func mustParse(t *testing.T, doc string) *Config {
	t.Helper()
	cfg, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse: %v\n%s", err, doc)
	}
	return cfg
}

// mustParseGates is mustParse with stage gates lifted.
func mustParseGates(t *testing.T, doc string, g gates) *Config {
	t.Helper()
	cfg, err := parse([]byte(doc), g)
	if err != nil {
		t.Fatalf("parse: %v\n%s", err, doc)
	}
	return cfg
}

// refuse expects Parse to fail with every one of wants in the error text.
func refuse(t *testing.T, doc string, wants ...string) string {
	t.Helper()
	return refuseGates(t, doc, gates{}, wants...)
}

func refuseGates(t *testing.T, doc string, g gates, wants ...string) string {
	t.Helper()
	cfg, err := parse([]byte(doc), g)
	if err == nil {
		t.Fatalf("parse accepted the config, want an error holding %q\n%s", wants, doc)
	}
	if cfg != nil {
		t.Fatalf("parse returned a config with its error %v", err)
	}
	for _, w := range wants {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not hold %q", err.Error(), w)
		}
	}
	return err.Error()
}
