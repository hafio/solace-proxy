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

func TestDuplicateKeysAreRefused(t *testing.T) {
	refuse(t, withProbes(t, baseHA, "interval: 3s", "interval: 4s"), `"interval": key written twice`)
	refuse(t, baseHA+"mode: ha\n", `"mode": key written twice`)
	refuse(t, mut(t, baseHA, "    backend_port: 55555\n", "    backend_port: 55555\n    backend_port_overrides: { a1: 1, a1: 2 }\n"),
		`"a1": key written twice`)
}

func TestWrongShapeIsRefused(t *testing.T) {
	for name, doc := range map[string]string{
		"sites is a word":      mut(t, baseHA, "sites:\n"+siteA, "sites: oops\n"),
		"limits is a number":   baseHA + "limits: 5\n",
		"listeners is a block": mut(t, baseHA, "listeners:\n"+listenerHA, "listeners:\n  a: b\n"),
	} {
		t.Run(name, func(t *testing.T) { refuse(t, doc, "wrong shape of value") })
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
