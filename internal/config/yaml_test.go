package config

import (
	"strings"
	"testing"
)

func TestUnknownKeysAreRefused(t *testing.T) {
	got := refuse(t, baseHA+"colour: red\n", `config: line[`, `"colour": unknown key`)
	if !strings.Contains(got, "docs/configuration.md") {
		t.Fatalf("hint missing: %s", got)
	}
	refuse(t, withSemp(t, baseHA, "mystery: 1"), `"mystery": unknown key`)
}

func TestRemovedKeysAreRefusedAsUnknown(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		key  string
	}{
		{"probes.timeout", withProbes(t, baseHA, "timeout: 5s"), "timeout"},
		{"probes.ha_signal", withProbes(t, baseHA, "ha_signal: semp"), "ha_signal"},
		{"probes.health_check", withProbes(t, baseHA, "health_check:", "  port: 5550"), "health_check"},
		{"probes.semp.enabled", withSemp(t, baseHA, "enabled: true"), "enabled"},
		{"resolution.dr_role_hold", baseHA + "resolution:\n  dr_role_hold: 30s\n", "dr_role_hold"},
		{"resolution.require_vpn_up", baseHA + "resolution:\n  require_vpn_up: true\n", "require_vpn_up"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			refuse(t, c.doc, `"`+c.key+`": unknown key`)
		})
	}
}

// oneProblem asserts that got is a single line that is the decoder's own
// finding: a block the decoder dropped is not handed to the loader, which
// would report keys as missing that the file holds.
func oneProblem(t *testing.T, got string) {
	t.Helper()
	if strings.Contains(got, "\n") {
		t.Errorf("want one problem, got:\n%s", got)
	}
	for _, follow := range []string{"required in every mode", "serves nothing", "not one of"} {
		if strings.Contains(got, follow) {
			t.Errorf("a false follow-up %q in:\n%s", follow, got)
		}
	}
}

func TestDuplicateKeysAreRefused(t *testing.T) {
	oneProblem(t, refuse(t, withProbes(t, baseHA, "interval: 3s", "interval: 4s"), `"interval": key written twice`))
	oneProblem(t, refuse(t, baseHA+"mode: ha\n", `"mode": key written twice`))
	oneProblem(t, refuse(t, mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    backend_port_overrides: { a1: 1, a1: 2 }\n"),
		`"a1": key written twice`))
	// A key repeated inside a listener does not empty the listener.
	oneProblem(t, refuse(t, mut(t, baseHA, "    protocol: tcp\n", "    protocol: tcp\n    protocol: tcp\n"), `"protocol": key written twice`))
}

func TestWrongShapeIsRefused(t *testing.T) {
	for _, c := range []struct{ name, doc string }{
		{"sites is a word", mut(t, baseHA, "sites:\n"+siteA, "sites: oops\n")},
		{"limits is a number", baseHA + "limits: 5\n"},
		{"probes is a number", mut(t, baseHA, sempBlock, "probes: 5\n")},
		{"listeners is a block", mut(t, baseHA, "listeners:\n"+listenerHA, "listeners:\n  a: b\n")},
		{"a listener is a word", mut(t, baseHA, "listeners:\n"+listenerHA, "listeners: [oops, {name: smf}]\n")},
	} {
		t.Run(c.name, func(t *testing.T) {
			oneProblem(t, refuse(t, c.doc, "wrong shape of value"))
		})
	}
}

func TestAnUnknownKeyAndASecondDocumentAreBothReported(t *testing.T) {
	refuse(t, baseHA+"colour: red\n---\nversion: 1\n", `"colour": unknown key`, "holds more than one YAML document")
}

func TestNullListEntriesAndNullKeysAreRefused(t *testing.T) {
	// allow_sources [~] would read as the empty list, which allows every source.
	sources := func(entries string) string {
		return mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    allow_sources: "+entries)
	}
	overrides := mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    backend_port_overrides: { ~: 55556 }\n")
	for _, c := range []struct{ name, doc string }{
		{"flow null", sources("[~]\n")},
		{"the word null", sources("[null, 10.0.0.0/8]\n")},
		{"block lone dash", sources("\n      -\n")},
		{"lone dash before a listener", mut(t, baseHA, "listeners:\n", "listeners:\n  -\n")},
		{"node", mut(t, baseHA, "    nodes:\n", "    nodes:\n      -\n")},
		{"site", mut(t, baseHA, "sites:\n", "sites:\n  -\n")},
		{"vpn", mut(t, baseDR, "vpns:\n", "vpns:\n  -\n")},
		{"sni route", mut(t, baseDR, "      routes:\n", "      routes:\n        -\n")},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := refuse(t, c.doc, "empty list entry", "write the entry, or remove the dash")
			// The loader did not run, so no index of it names the wrong entry.
			if strings.Contains(got, "\n") || strings.Contains(got, "listeners[") || strings.Contains(got, "required") {
				t.Errorf("want the one line of the walk, got:\n%s", got)
			}
		})
	}
	for _, c := range []struct{ name, doc string }{
		{"top level", baseHA + "~: 1\n"},
		{"in probes", withProbes(t, baseHA, "~: anything")},
		{"in an override map", overrides},
		{"the word null", baseHA + "null: 1\n"},
		{"in sni.default", mut(t, baseDR, "    sni:\n      routes:\n", "    sni:\n      default: { ~: x }\n      routes:\n")},
	} {
		t.Run("key "+c.name, func(t *testing.T) {
			refuse(t, c.doc, "empty key", "name the key, or remove the line")
		})
	}
}

func TestAnchorsAliasesAndMergeKeysAreRefused(t *testing.T) {
	const rule = "uses a YAML anchor, alias or merge key; write the value out; YAML anchors, aliases and merge keys are not accepted in this file"
	vpnAlias := mut(t, baseDR, ordersVPN, "    backend_port: 55555\n    vpn: &v orders\n")
	merged := mut(t, baseHA, "  - name: smf\n", "  - &base\n    name: smf\n") +
		"  - <<: *base\n    name: smf2\n    bind: \"0.0.0.0:55556\"\n"
	for _, c := range []struct{ name, doc string }{
		{"aliased keepalive leg", baseHA + "keepalive:\n  client: &leg\n    idle: 20s\n  upstream: *leg\n"},
		{"aliased listener vpn", mut(t, vpnAlias, "    sni:\n      routes:\n", "    sni:\n      routes:\n        - { host: x.example.com, vpn: *v }\n")},
		{"aliased sni.default", mut(t, vpnAlias, "    sni:\n      routes:\n", "    sni:\n      default: { vpn: *v }\n      routes:\n")},
		{"merged listener", merged},
		{"an unused anchor", withProbes(t, baseHA, "interval: &i 3s")},
		{"an anchored key", baseHA + "&k limits: {}\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := refuse(t, c.doc, rule)
			// The message names no anchor, so nothing of the file is repeated.
			for _, echoed := range []string{"leg", "*v", "&i", "base"} {
				if strings.Contains(got, echoed) {
					t.Errorf("the error repeats %q:\n%s", echoed, got)
				}
			}
		})
	}
}

func TestANumberWrittenAsAStringIsAccepted(t *testing.T) {
	// A value is judged by the one grammar of its key, never by its YAML type.
	cfg := mustParse(t, withProbes(t, baseHA, `rise: "2"`, "fall: '3'"))
	if cfg.Probes.Rise != 2 || cfg.Probes.Fall != 3 {
		t.Fatalf("probes = %+v", cfg.Probes)
	}
}

func TestANonScalarValueIsRefusedWithItsPath(t *testing.T) {
	refuse(t, withProbes(t, baseHA, "interval: [3s]"), "config: probes.interval (value not shown): not a single value")
	refuse(t, withProbes(t, baseHA, "interval: { a: 1 }"), "probes.interval", "not a single value")
}

func TestNullIsNotSet(t *testing.T) {
	cfg := mustParse(t, withProbes(t, baseHA, "interval:", "rise: ~", "fall: null"))
	if cfg.Probes.Interval.String() != "3s" || cfg.Probes.Rise != 2 || cfg.Probes.Fall != 2 {
		t.Fatalf("defaults not applied: %+v", cfg.Probes)
	}
	// A required key left null is missing.
	refuse(t, mut(t, baseHA, "mode: ha", "mode:"), `mode "": not one of: ha, dr`)
}

func TestUnreadableFiles(t *testing.T) {
	refuse(t, "", "config: file (value not shown): is empty")
	refuse(t, "# only a comment\n", "is empty")
	refuse(t, "a: [1, 2\n", "config: file (value not shown): is not valid YAML")
	refuse(t, baseHA+"---\nversion: 1\n", "holds more than one YAML document")
	refuse(t, baseHA+"x: "+strings.Repeat("a", MaxFileSize), "larger than 1 MiB")
	// An alias to a missing anchor stops the decode with a plain error.
	got := refuse(t, withProbes(t, baseHA, "interval: *nowhere"), "is not valid YAML")
	if strings.Contains(got, "\n") {
		t.Fatalf("one problem, want one line: %q", got)
	}
	// Bytes that are not text.
	refuse(t, baseHA+"x: \xff\n", "is not valid YAML")
	refuse(t, baseHA+"x: a\x00b\n", "is not valid YAML")
}

func TestNotValidYAMLNeverRepeatsTheFile(t *testing.T) {
	const good = "password_file: /run/secrets/semp-password"
	for _, c := range []struct{ name, doc, secret, text string }{
		{"unknown alias", mut(t, baseHA, good, "password_file: *Hunter2xyz"), "Hunter2xyz", "an alias (*name) names no anchor"},
		{"tag mismatch", mut(t, baseHA, good, "password_file: !!null hunter2"), "hunter2", "a value does not fit its tag"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := refuse(t, c.doc, "is not valid YAML: "+c.text)
			if strings.Contains(got, c.secret) {
				t.Fatalf("the error repeats text of the file: %s", got)
			}
		})
	}
}

func TestAllProblemsAreReportedInOneRun(t *testing.T) {
	doc := withProbes(t, baseDR, "interval: 1s", "rise: 1", "colour: red")
	doc = mut(t, doc, ordersVPN, "    backend_port: 55555\n    vpn: nope\n")
	doc += "limits:\n  max_peeks: 0\n"
	got := refuse(t, doc, `probes.interval "1s"`, `probes.rise "1"`, `"colour": unknown key`,
		`listeners[0].vpn "nope"`, `limits.max_peeks "0"`)
	if n := strings.Count(got, "\n") + 1; n != 5 {
		t.Fatalf("%d problems, want 5:\n%s", n, got)
	}
	for _, line := range strings.Split(got, "\n") {
		if !strings.HasPrefix(line, "config: ") {
			t.Fatalf("a line without the config: prefix: %q", line)
		}
	}
}

func TestYamlProblemMessages(t *testing.T) {
	cases := []struct {
		msg  string
		want string
	}{
		{"line 7: field timeout not found in type config.rawProbes", `config: line[7] "timeout": unknown key`},
		{"line 3: field x already set in type config.rawProbes", `config: line[3] "x": key written twice`},
		{`line 9: mapping key "interval" already defined at line 5`, `config: line[9] "interval": key written twice`},
		{`mapping key bare already defined at line 5`, `config: line[0] "bare": key written twice`},
		{"line 4: cannot unmarshal !!str `x` into []config.rawSite", "config: line[4] (value not shown): wrong shape of value"},
		{"surprise", "config: line[0] (value not shown): wrong shape of value"},
		{"line 2: field a;b not found in type X", "config: line[2] (value not shown): unknown key"},
	}
	for _, c := range cases {
		if got := yamlProblem(c.msg).Error(); !strings.Contains(got, c.want) {
			t.Errorf("yamlProblem(%q) = %q, want %q", c.msg, got, c.want)
		}
	}
	if got := yamlProblem("line 2: field a;b not found in type X").Error(); strings.Contains(got, "a;b") {
		t.Fatalf("a hostile key is echoed: %s", got)
	}
}

func TestPlainReducesDecoderText(t *testing.T) {
	if got := plain("yaml: line 3: bad;\x00 \"x\""); got != "yaml: line 3: bad;? ?x?" {
		t.Fatalf("plain = %q", got)
	}
	if got := plain(strings.Repeat("a", 500)); len(got) != 160 {
		t.Fatalf("plain length = %d, want 160", len(got))
	}
}
