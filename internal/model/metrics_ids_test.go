package model

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// allDefs returns every definition of the three tables.
func allDefs() []MetricDef {
	var out []MetricDef
	out = append(out, CounterDefs()...)
	out = append(out, GaugeDefs()...)
	out = append(out, HistogramDefs()...)
	return out
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func labelList(d MetricDef, name string) []string {
	for _, l := range d.Labels {
		if l.Name == name {
			return l.Values
		}
	}
	return nil
}

// The metric names, kinds and label sets of design 9, copied from the design.
// A new metric id is added here too (docs/architecture.md, "How to add a
// metric id").
func TestMetricTablesMatchDesign(t *testing.T) {
	golden := []struct {
		name   string
		kind   MetricKind
		labels string
	}{
		{"solace_proxy_build_info", KindGauge, "version,commit"},
		{"solace_proxy_probe_total", KindCounter, "site,node,probe,result"},
		{"solace_proxy_probe_duration_seconds", KindHistogram, "site,node,probe"},
		{"solace_proxy_probe_malformed_items_total", KindCounter, "site,node"},
		{"solace_proxy_probe_auth_backoff", KindGauge, "site,node"},
		{"solace_proxy_semp_outage", KindGauge, ""},
		{"solace_proxy_node_ha_verdict", KindGauge, "site,node,verdict"},
		{"solace_proxy_crosscheck_total", KindCounter, "site,check"},
		{"solace_proxy_site_ha_state", KindGauge, "site,state"},
		{"solace_proxy_site_hold_until_timestamp_seconds", KindGauge, "site"},
		{"solace_proxy_vpn_site_value", KindGauge, "vpn,site,value"},
		{"solace_proxy_vpn_site_value_kept", KindGauge, "vpn,site"},
		{"solace_proxy_vpn_state", KindGauge, "vpn,state"},
		{"solace_proxy_vpn_conflict_hold_until_timestamp_seconds", KindGauge, "vpn"},
		{"solace_proxy_vpn_absent", KindGauge, "vpn"},
		{"solace_proxy_route_state", KindGauge, "listener,route,state"},
		{"solace_proxy_route_target_changes_total", KindCounter, "listener,route"},
		{"solace_proxy_connections_open", KindGauge, "listener"},
		{"solace_proxy_connections_total", KindCounter, "listener,result"},
		{"solace_proxy_connection_rejects_total", KindCounter, "listener,reason"},
		{"solace_proxy_dial_errors_total", KindCounter, "listener,reason"},
		{"solace_proxy_closed_connection_bytes_total", KindCounter, "listener,direction"},
		{"solace_proxy_sni_peek_total", KindCounter, "listener,result"},
		{"solace_proxy_reload_total", KindCounter, "result"},
		{"solace_proxy_config_last_reload_success_timestamp_seconds", KindGauge, ""},
		{"solace_proxy_tls_verify_disabled", KindGauge, ""},
		{"solace_proxy_semp_plaintext", KindGauge, ""},
		{"solace_proxy_transparent_listeners", KindGauge, ""},
	}
	defs := allDefs()
	if len(defs) != len(golden) {
		t.Fatalf("the tables define %d metrics, design 9 lists %d", len(defs), len(golden))
	}
	byName := map[string]MetricDef{}
	for _, d := range defs {
		byName[d.Name] = d
	}
	for _, g := range golden {
		d, ok := byName[g.name]
		if !ok {
			t.Errorf("metric %s of design 9 is not defined", g.name)
			continue
		}
		if d.Kind != g.kind {
			t.Errorf("%s: kind %s, want %s", g.name, d.Kind, g.kind)
		}
		if got := strings.Join(d.LabelNames(), ","); got != g.labels {
			t.Errorf("%s: labels %q, want %q", g.name, got, g.labels)
		}
	}
}

func TestMetricTablesAreConsistent(t *testing.T) {
	metricNameRE := regexp.MustCompile(`^solace_proxy_[a-z0-9_]+$`)
	if got, want := len(CounterDefs()), len(CounterIDs()); got != want {
		t.Errorf("CounterDefs has %d entries, there are %d counter ids", got, want)
	}
	if got, want := len(GaugeDefs()), len(GaugeIDs()); got != want {
		t.Errorf("GaugeDefs has %d entries, there are %d gauge ids", got, want)
	}
	if got, want := len(HistogramDefs()), len(HistogramIDs()); got != want {
		t.Errorf("HistogramDefs has %d entries, there are %d histogram ids", got, want)
	}
	for _, id := range CounterIDs() {
		if d := id.Def(); d.Kind != KindCounter || !strings.HasSuffix(d.Name, "_total") {
			t.Errorf("counter id %d: %+v must be a counter named *_total", id, d)
		}
		if !slices.Equal(id.Def().LabelNames(), CounterDefs()[id].LabelNames()) {
			t.Errorf("counter id %d: Def() differs from its table entry", id)
		}
	}
	for _, id := range GaugeIDs() {
		if d := id.Def(); d.Kind != KindGauge {
			t.Errorf("gauge id %d: %+v must be a gauge", id, d)
		}
	}
	for _, id := range HistogramIDs() {
		if d := id.Def(); d.Kind != KindHistogram || !strings.HasSuffix(d.Name, "_seconds") {
			t.Errorf("histogram id %d: %+v must be a histogram named *_seconds", id, d)
		}
	}

	names := map[string]bool{}
	for _, d := range allDefs() {
		if !metricNameRE.MatchString(d.Name) {
			t.Errorf("metric name %q must match %v", d.Name, metricNameRE)
		}
		if names[d.Name] {
			t.Errorf("metric name %s is defined twice", d.Name)
		}
		names[d.Name] = true
		if d.Help == "" || !isASCII(d.Help) || strings.ContainsAny(d.Help, "\n\r\\") {
			t.Errorf("%s: help %q must be non-empty plain ASCII on one line", d.Name, d.Help)
		}
		labels := map[string]bool{}
		for _, l := range d.Labels {
			if l.Name == "" || labels[l.Name] {
				t.Errorf("%s: label %q is empty or repeated", d.Name, l.Name)
			}
			labels[l.Name] = true
			seen := map[string]bool{}
			for _, v := range l.Values {
				if v == "" || !isASCII(v) || seen[v] {
					t.Errorf("%s: label %s value %q is empty, not ASCII or repeated", d.Name, l.Name, v)
				}
				seen[v] = true
			}
			if l.Values != nil && len(l.Values) == 0 {
				t.Errorf("%s: label %s has an empty fixed list", d.Name, l.Name)
			}
		}
		if d.Kind != KindHistogram && d.Buckets != nil {
			t.Errorf("%s: only a histogram has buckets", d.Name)
		}
	}
}

func TestMetricDefOutOfRange(t *testing.T) {
	if d := CounterID(-1).Def(); d.Name != "" {
		t.Errorf("CounterID(-1).Def() = %+v, want the zero def", d)
	}
	if d := counterCount.Def(); d.Name != "" {
		t.Errorf("counterCount.Def() = %+v, want the zero def", d)
	}
	if d := GaugeID(-1).Def(); d.Name != "" {
		t.Errorf("GaugeID(-1).Def() = %+v, want the zero def", d)
	}
	if d := gaugeCount.Def(); d.Name != "" {
		t.Errorf("gaugeCount.Def() = %+v, want the zero def", d)
	}
	if d := HistogramID(-1).Def(); d.Name != "" {
		t.Errorf("HistogramID(-1).Def() = %+v, want the zero def", d)
	}
	if d := histogramCount.Def(); d.Name != "" {
		t.Errorf("histogramCount.Def() = %+v, want the zero def", d)
	}
}

// The fixed label-value lists of design 9.
func TestFixedLabelValueLists(t *testing.T) {
	tests := []struct {
		name  string
		def   MetricDef
		label string
		want  []string
	}{
		{"probe", CounterProbeTotal.Def(), "probe", []string{"redundancy", "message-vpn"}},
		{"result", CounterProbeTotal.Def(), "result", []string{
			"ok", "pending", "backoff", "timeout", "connect", "tls", "auth", "redirect", "http", "execute", "parse",
		}},
		{"probe duration probe", HistogramProbeDuration.Def(), "probe", []string{"redundancy", "message-vpn"}},
		{"verdict", GaugeNodeHAVerdict.Def(), "verdict", []string{"unknown", "active", "not-active", "excluded"}},
		{"check", CounterCrosscheck.Def(), "check", []string{
			"same-role", "active-vpn-not-up", "inactive-vpn-up", "site-two-nodes-up",
		}},
		{"site state", GaugeSiteHAState.Def(), "state", []string{
			"resolved", "held", "conflict-held", "ha-conflict", "signal-lost", "none-active",
		}},
		{"value", GaugeVPNSiteValue.Def(), "value", []string{"up", "standby", "not-up", "none"}},
		{"vpn state", GaugeVPNState.Def(), "state", []string{
			"resolved", "conflict-held", "ha-conflict", "dr-conflict", "signal-lost", "none-active", "vpn-not-up",
		}},
		{"route state", GaugeRouteState.Def(), "state", []string{
			"dial", "held", "starting", "signal-lost", "none-active", "ha-conflict",
			"dr-conflict", "vpn-not-up", "standby-unavailable",
		}},
		{"reject reason", CounterConnectionRejects.Def(), "reason", []string{
			"starting", "signal-lost", "none-active", "ha-conflict", "dr-conflict", "vpn-not-up", "standby-unavailable",
			"source-denied", "source-not-routable", "cap-global", "cap-listener", "cap-source",
			"peek-slots", "dial-slots", "peek-timeout", "not-tls", "no-sni", "unknown-sni",
			"handshake-timeout", "dial-failed",
		}},
		{"dial error reason", CounterDialErrors.Def(), "reason", []string{
			"refused", "timeout", "port-exhausted", "other", "transparent-denied", "no-address-family",
		}},
		{"connection result", CounterConnections.Def(), "result", []string{"relayed", "rejected"}},
		{"sni peek result", CounterSNIPeek.Def(), "result", []string{
			"matched", "no-sni", "unknown-sni", "not-tls", "timeout",
		}},
		{"byte direction", CounterClosedConnectionBytes.Def(), "direction", []string{"to-upstream", "to-client"}},
		{"reload result", CounterReload.Def(), "result", []string{"ok", "rejected"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := labelList(tt.def, tt.label); !slices.Equal(got, tt.want) {
				t.Errorf("%s label %s = %q, want %q", tt.def.Name, tt.label, got, tt.want)
			}
		})
	}
}

// Label values come from validated config or are fixed words: no label is
// open except the config names and build_info's version and commit.
func TestOpenLabels(t *testing.T) {
	fromConfig := map[string]bool{
		"site": true, "node": true, "vpn": true, "listener": true,
		"route": true, "version": true, "commit": true,
	}
	for _, d := range allDefs() {
		for _, l := range d.Labels {
			if l.Values == nil && !fromConfig[l.Name] {
				t.Errorf("%s: label %s has no fixed list and is not a config name", d.Name, l.Name)
			}
			if l.Values != nil && fromConfig[l.Name] {
				t.Errorf("%s: label %s is a config name and must stay open", d.Name, l.Name)
			}
		}
	}
	if ReloadRejected != "rejected" || ReloadOK != "ok" {
		t.Errorf("ReloadRejected = %q, ReloadOK = %q, want rejected and ok (design 7)", ReloadRejected, ReloadOK)
	}
}

func TestHistogramBuckets(t *testing.T) {
	want := []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30}
	if got := HistogramProbeDuration.Def().Buckets; !slices.Equal(got, want) {
		t.Errorf("probe duration buckets = %v, want %v (probes.semp.timeout reaches 30 s)", got, want)
	}
}

func TestMetricDefCheck(t *testing.T) {
	probe := CounterProbeTotal.Def()
	tests := []struct {
		name    string
		def     MetricDef
		values  []string
		wantErr string // substring; empty means no error
	}{
		{"ok", probe, []string{"site-a", "a1", "redundancy", "ok"}, ""},
		{"open label takes any value", probe, []string{"anything", "goes", "message-vpn", "parse"}, ""},
		{"no labels", GaugeSempOutage.Def(), nil, ""},
		{"too few", probe, []string{"site-a", "a1"}, "takes 4 label values"},
		{"too many", GaugeSempOutage.Def(), []string{"x"}, "takes 0 label values"},
		{"value outside its list", probe, []string{"site-a", "a1", "redundancy", "bogus"}, `label result: value "bogus"`},
		{"hostile value is quoted and cut", probe, []string{"s", "n", "x\n" + strings.Repeat("y", 400), "ok"}, `label probe`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.def.Check(tt.values)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Check() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Check() = %v, want an error containing %q", err, tt.wantErr)
			}
			if strings.Contains(err.Error(), strings.Repeat("y", 300)) {
				t.Errorf("the offending value must be cut like broker text: %v", err)
			}
		})
	}
}

func TestMetricKindString(t *testing.T) {
	for kind, want := range map[MetricKind]string{
		KindCounter: "counter", KindGauge: "gauge", KindHistogram: "histogram",
	} {
		if got := kind.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}
