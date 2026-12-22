package main

import (
	"bytes"
	"errors"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// base is a command line that passes; a case adds to it.
func base(more ...string) []string {
	return append([]string{"-target", "192.0.2.10:55555", "-out", "/var/tmp/run1"}, more...)
}

func TestFlagDefaults(t *testing.T) {
	o, err := parseFlags(base(), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if o.connections != 100 || o.ramp != 500 || o.expect != expectEcho || o.msgSize != 256 ||
		o.msgInterval != 10*time.Second || o.churn != 0 || o.churnClose != closeFIN || o.stormAt != 0 ||
		o.stormClose != closeReset || o.stormSpread != 0 || o.stall != 0 || o.stallAfter != 5*time.Second ||
		o.connectTimeout != 30*time.Second || o.settle != 2*time.Second || o.retryDelay != time.Second ||
		o.duration != time.Minute || o.sampleInterval != 5*time.Second || o.useTLS || o.insecure ||
		o.failOnUnexpected || len(o.sources) != 0 || len(o.metrics) != 0 {
		t.Fatalf("defaults %+v", o)
	}
}

func TestFlagValues(t *testing.T) {
	o, err := parseFlags(base("-target", "[2001:db8::10]:55443", "-source-addr", "192.0.2.20",
		"-source-addr", "2001:db8::20", "-metrics", "proxy1.example.internal:9900",
		"-connections", "20000", "-ramp", "0", "-tls", "-sni", "broker.example.internal",
		"-tls-ca", "/var/tmp/ca.pem", "-msg-size", "8", "-msg-interval", "0", "-expect", "announce",
		"-churn", "1", "-churn-close", "reset", "-storm-at", "1m", "-storm-close", "fin",
		"-storm-spread", "60s", "-duration", "30m", "-sample-interval", "1s", "-connect-timeout", "10s",
		"-retry-delay", "2s", "-fail-on-unexpected-close"), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if o.targets[1].String() != "[2001:db8::10]:55443" || o.sources[1] != netip.MustParseAddr("2001:db8::20") ||
		o.metrics[0].String() != "proxy1.example.internal:9900" || o.connections != 20000 || !o.useTLS ||
		o.stormSpread != time.Minute || !o.failOnUnexpected || o.churn != 1 || o.sni != "broker.example.internal" {
		t.Fatalf("options %+v", o)
	}
}

func TestFlagRules(t *testing.T) {
	many := func(flagName, value string, n int) []string {
		var out []string
		for range n {
			out = append(out, flagName, value)
		}
		return out
	}
	for _, tc := range []struct {
		want string
		args []string
	}{
		{"flag provided but not defined", base("-nope")},
		{"unexpected argument", base("extra")},
		{"-target is required", []string{"-out", "/var/tmp/run1"}},
		{"-out is required", []string{"-target", "192.0.2.10:55555"}},
		{"not HOST:PORT", base("-target", "192.0.2.10")},
		{"-target[1]", base("-target", "bad host:55555")},
		{"-target[1]", base("-target", "192.0.2.10:0")},
		{"-target is given 65 times", base(many("-target", "192.0.2.10:1024", maxTargets)...)},
		{"-metrics is given 17 times", base(many("-metrics", "192.0.2.10:9900", maxEndpoints+1)...)},
		{"-metrics[0]", base("-metrics", "nohost")},
		{"-source-addr is given 257 times", base(many("-source-addr", "192.0.2.20", maxSources+1)...)},
		{"-source-addr[0]", base("-source-addr", "bad addr")},
		{"not an IP address", base("-source-addr", "load.example.internal")},
		{"-connections", base("-connections", "0")},
		{"-connections", base("-connections", "1000001")},
		{"-ramp", base("-ramp", "-1")},
		{"-msg-size", base("-msg-size", "7")},
		{"-msg-size", base("-msg-size", "65537")},
		{"-msg-interval", base("-msg-interval", "1us")},
		{"-churn", base("-churn", "6001")},
		{"-stall", base("-stall", "x")},
		{"-storm-at", base("-storm-at", "soon")},
		{"-storm-spread", base("-storm-at", "1s", "-storm-spread", "2h")},
		{"-stall-after", base("-stall", "1", "-stall-after", "0s")},
		{"-connect-timeout", base("-connect-timeout", "1ms")},
		{"-settle", base("-expect", "none", "-settle", "2m")},
		{"-retry-delay", base("-retry-delay", "0s")},
		{"-duration", base("-duration", "0s")},
		{"-sample-interval", base("-metrics", "192.0.2.10:9900", "-sample-interval", "1ms")},
		{"-expect", base("-expect", "maybe")},
		{"-churn-close", base("-churn", "1", "-churn-close", "rst")},
		{"-storm-close", base("-storm-at", "1s", "-storm-close", "rst")},
		{"-sni", base("-tls", "-sni", "192.0.2.10")},
		{"-tls-ca", base("-tls", "-tls-ca", "ca.pem")},
		{"-out", []string{"-target", "192.0.2.10:55555", "-out", "run1"}},
		{"-sni needs -tls", base("-sni", "broker.example.internal")},
		{"-tls-ca needs -tls", base("-tls-ca", "/var/tmp/ca.pem")},
		{"-tls-insecure-skip-verify needs -tls", base("-tls-insecure-skip-verify")},
		{"-churn-close needs -churn", base("-churn-close", "fin")},
		{"-storm-close needs -storm-at", base("-storm-close", "fin")},
		{"-storm-spread needs -storm-at", base("-storm-spread", "1s")},
		{"-stall-after needs -stall", base("-stall-after", "1s")},
		{"-settle needs -expect none", base("-settle", "1s")},
		{"-sample-interval needs -metrics", base("-sample-interval", "1s")},
		{"are alternatives", base("-tls", "-tls-ca", "/var/tmp/ca.pem", "-tls-insecure-skip-verify")},
		{"-stall 2 is above -connections 1", base("-connections", "1", "-stall", "2")},
		{"-stall needs -expect echo", base("-stall", "1", "-expect", "none")},
		{"-stall needs -expect echo", base("-stall", "1", "-msg-interval", "0")},
		{"is not before the end", base("-storm-at", "1m")},
		{"-stall-after 1m0s is not before the end", base("-stall", "1", "-stall-after", "1m")},
	} {
		_, err := parseFlags(tc.args, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: error %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestFlagHelp(t *testing.T) {
	var out bytes.Buffer
	if _, err := parseFlags([]string{"-h"}, &out); !errors.Is(err, errHelp) {
		t.Fatalf("error %v", err)
	}
	if !strings.Contains(out.String(), "-source-addr") {
		t.Fatalf("help %q", out.String())
	}
	m := multiFlag{"a", "b"}
	if m.String() != "a b" {
		t.Fatalf("multiFlag %q", m.String())
	}
}
