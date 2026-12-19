package model

// The metric ids of design 9. Every metric is a typed id here, with its
// name, help text, kind and label set in the table functions below, so a
// package that records a metric names a constant and cannot invent a series.
// internal/metrics registers every id from the tables and the tests
// enumerate the tables (see "How to add a metric id" in docs/architecture.md).
//
// Label values come from validated config (site, node, vpn, listener and
// route names; version and commit) or are the fixed words of design 9, which
// the tables carry: probe, result, verdict, check, site state, value, VPN
// state, route state, the reject and dial error reasons, the connection and
// SNI peek results, the byte direction and the reload result.

// CounterID identifies a counter.
type CounterID int

const (
	CounterProbeTotal CounterID = iota
	CounterProbeMalformedItems
	CounterCrosscheck
	CounterRouteTargetChanges
	CounterConnections
	CounterConnectionRejects
	CounterDialErrors
	CounterClosedConnectionBytes
	CounterSNIPeek
	CounterReload
	counterCount
)

// GaugeID identifies a gauge.
type GaugeID int

const (
	GaugeBuildInfo GaugeID = iota
	GaugeProbeAuthBackoff
	GaugeSempOutage
	GaugeNodeHAVerdict
	GaugeSiteHAState
	GaugeSiteHoldUntil
	GaugeVPNSiteValue
	GaugeVPNSiteValueKept
	GaugeVPNState
	GaugeVPNConflictHoldUntil
	GaugeVPNAbsent
	GaugeRouteState
	GaugeConnectionsOpen
	GaugeConfigLastReloadSuccess
	GaugeTLSVerifyDisabled
	GaugeSempPlaintext
	GaugeTransparentListeners
	gaugeCount
)

// HistogramID identifies a histogram.
type HistogramID int

const (
	HistogramProbeDuration HistogramID = iota
	histogramCount
)

// CounterIDs lists every counter id, in id order.
func CounterIDs() []CounterID {
	out := make([]CounterID, 0, int(counterCount))
	for id := CounterID(0); id < counterCount; id++ {
		out = append(out, id)
	}
	return out
}

// GaugeIDs lists every gauge id, in id order.
func GaugeIDs() []GaugeID {
	out := make([]GaugeID, 0, int(gaugeCount))
	for id := GaugeID(0); id < gaugeCount; id++ {
		out = append(out, id)
	}
	return out
}

// HistogramIDs lists every histogram id, in id order.
func HistogramIDs() []HistogramID {
	out := make([]HistogramID, 0, int(histogramCount))
	for id := HistogramID(0); id < histogramCount; id++ {
		out = append(out, id)
	}
	return out
}

// Def returns the definition of a counter; the zero MetricDef for an id that
// is not in the table.
func (id CounterID) Def() MetricDef {
	defs := CounterDefs()
	if id < 0 || int(id) >= len(defs) {
		return MetricDef{}
	}
	return defs[id]
}

// Def returns the definition of a gauge; the zero MetricDef for an id that is
// not in the table.
func (id GaugeID) Def() MetricDef {
	defs := GaugeDefs()
	if id < 0 || int(id) >= len(defs) {
		return MetricDef{}
	}
	return defs[id]
}

// Def returns the definition of a histogram; the zero MetricDef for an id
// that is not in the table.
func (id HistogramID) Def() MetricDef {
	defs := HistogramDefs()
	if id < 0 || int(id) >= len(defs) {
		return MetricDef{}
	}
	return defs[id]
}

// CounterDefs is the table of counters: element i defines CounterID(i).
func CounterDefs() []MetricDef {
	site, node := openLabel("site"), openLabel("node")
	listener := openLabel("listener")
	return []MetricDef{
		CounterProbeTotal: {
			Name: "solace_proxy_probe_total",
			Help: "SEMP requests per round and request kind, by result.",
			Kind: KindCounter,
			Labels: []LabelSpec{
				site, node,
				fixedLabel("probe", labelValues(AllProbeKinds())),
				fixedLabel("result", labelValues(AllProbeResults())),
			},
		},
		CounterProbeMalformedItems: {
			Name:   "solace_proxy_probe_malformed_items_total",
			Help:   "Malformed items skipped in SEMP replies.",
			Kind:   KindCounter,
			Labels: []LabelSpec{site, node},
		},
		CounterCrosscheck: {
			Name:   "solace_proxy_crosscheck_total",
			Help:   "Consistency checks that found a contradiction.",
			Kind:   KindCounter,
			Labels: []LabelSpec{site, fixedLabel("check", labelValues(AllCrossChecks()))},
		},
		CounterRouteTargetChanges: {
			Name:   "solace_proxy_route_target_changes_total",
			Help:   "Changes of the node a route dials.",
			Kind:   KindCounter,
			Labels: []LabelSpec{listener, openLabel("route")},
		},
		CounterConnections: {
			Name:   "solace_proxy_connections_total",
			Help:   "Connections accepted past the source checks, by result.",
			Kind:   KindCounter,
			Labels: []LabelSpec{listener, fixedLabel("result", labelValues(AllConnectionResults()))},
		},
		CounterConnectionRejects: {
			Name:   "solace_proxy_connection_rejects_total",
			Help:   "Connections reset by the proxy, by reason.",
			Kind:   KindCounter,
			Labels: []LabelSpec{listener, fixedLabel("reason", labelValues(AllRejectReasons()))},
		},
		CounterDialErrors: {
			Name:   "solace_proxy_dial_errors_total",
			Help:   "Failed dials to a broker node, by reason.",
			Kind:   KindCounter,
			Labels: []LabelSpec{listener, fixedLabel("reason", labelValues(AllDialErrorReasons()))},
		},
		CounterClosedConnectionBytes: {
			Name:   "solace_proxy_closed_connection_bytes_total",
			Help:   "Bytes relayed, added when a connection closes.",
			Kind:   KindCounter,
			Labels: []LabelSpec{listener, fixedLabel("direction", labelValues(AllByteDirections()))},
		},
		CounterSNIPeek: {
			Name:   "solace_proxy_sni_peek_total",
			Help:   "SNI peeks by result.",
			Kind:   KindCounter,
			Labels: []LabelSpec{listener, fixedLabel("result", labelValues(AllSNIPeekResults()))},
		},
		CounterReload: {
			Name:   "solace_proxy_reload_total",
			Help:   "Configuration reloads by result.",
			Kind:   KindCounter,
			Labels: []LabelSpec{fixedLabel("result", labelValues(AllReloadResults()))},
		},
	}
}

// GaugeDefs is the table of gauges: element i defines GaugeID(i).
func GaugeDefs() []MetricDef {
	site, node := openLabel("site"), openLabel("node")
	vpn, listener := openLabel("vpn"), openLabel("listener")
	return []MetricDef{
		GaugeBuildInfo: {
			Name:   "solace_proxy_build_info",
			Help:   "Build information; always 1.",
			Kind:   KindGauge,
			Labels: []LabelSpec{openLabel("version"), openLabel("commit")},
		},
		GaugeProbeAuthBackoff: {
			Name:   "solace_proxy_probe_auth_backoff",
			Help:   "1 while SEMP probes of the node back off after rejected credentials.",
			Kind:   KindGauge,
			Labels: []LabelSpec{site, node},
		},
		GaugeSempOutage: {
			Name: "solace_proxy_semp_outage",
			Help: "1 while SEMP fails on every node.",
			Kind: KindGauge,
		},
		GaugeNodeHAVerdict: {
			Name:   "solace_proxy_node_ha_verdict",
			Help:   "1 for the current verdict of the node, 0 for the others.",
			Kind:   KindGauge,
			Labels: []LabelSpec{site, node, fixedLabel("verdict", verdictLabels())},
		},
		GaugeSiteHAState: {
			Name:   "solace_proxy_site_ha_state",
			Help:   "1 for the current HA state of the site, 0 for the others.",
			Kind:   KindGauge,
			Labels: []LabelSpec{site, fixedLabel("state", labelValues(AllSiteStates()))},
		},
		GaugeSiteHoldUntil: {
			Name:   "solace_proxy_site_hold_until_timestamp_seconds",
			Help:   "End of the hold of the site as a Unix time; 0 when no hold is running.",
			Kind:   KindGauge,
			Labels: []LabelSpec{site},
		},
		GaugeVPNSiteValue: {
			Name:   "solace_proxy_vpn_site_value",
			Help:   "1 for the current value of the VPN at the site, 0 for the others.",
			Kind:   KindGauge,
			Labels: []LabelSpec{vpn, site, fixedLabel("value", valueLabels())},
		},
		GaugeVPNSiteValueKept: {
			Name:   "solace_proxy_vpn_site_value_kept",
			Help:   "1 while the value of the VPN at the site rests on a kept reading.",
			Kind:   KindGauge,
			Labels: []LabelSpec{vpn, site},
		},
		GaugeVPNState: {
			Name:   "solace_proxy_vpn_state",
			Help:   "1 for the current result of the VPN, 0 for the others.",
			Kind:   KindGauge,
			Labels: []LabelSpec{vpn, fixedLabel("state", labelValues(AllVPNStates()))},
		},
		GaugeVPNConflictHoldUntil: {
			Name:   "solace_proxy_vpn_conflict_hold_until_timestamp_seconds",
			Help:   "End of the conflict hold of the VPN as a Unix time; 0 when no hold is running.",
			Kind:   KindGauge,
			Labels: []LabelSpec{vpn},
		},
		GaugeVPNAbsent: {
			Name:   "solace_proxy_vpn_absent",
			Help:   "1 while the VPN is absent from the reply of every node.",
			Kind:   KindGauge,
			Labels: []LabelSpec{vpn},
		},
		GaugeRouteState: {
			Name:   "solace_proxy_route_state",
			Help:   "1 for the current state of the route, 0 for the others.",
			Kind:   KindGauge,
			Labels: []LabelSpec{listener, openLabel("route"), fixedLabel("state", labelValues(AllRouteStates()))},
		},
		GaugeConnectionsOpen: {
			Name:   "solace_proxy_connections_open",
			Help:   "Connections open on the listener.",
			Kind:   KindGauge,
			Labels: []LabelSpec{listener},
		},
		GaugeConfigLastReloadSuccess: {
			Name: "solace_proxy_config_last_reload_success_timestamp_seconds",
			Help: "Time of the last successful configuration load as a Unix time.",
			Kind: KindGauge,
		},
		GaugeTLSVerifyDisabled: {
			Name: "solace_proxy_tls_verify_disabled",
			Help: "1 while TLS verification of SEMP probes is disabled by configuration.",
			Kind: KindGauge,
		},
		GaugeSempPlaintext: {
			Name: "solace_proxy_semp_plaintext",
			Help: "1 while SEMP probes use plain HTTP by configuration.",
			Kind: KindGauge,
		},
		GaugeTransparentListeners: {
			Name: "solace_proxy_transparent_listeners",
			Help: "Number of listeners that dial from the client address.",
			Kind: KindGauge,
		},
	}
}

// HistogramDefs is the table of histograms: element i defines HistogramID(i).
func HistogramDefs() []MetricDef {
	return []MetricDef{
		HistogramProbeDuration: {
			Name: "solace_proxy_probe_duration_seconds",
			Help: "Duration of a whole SEMP request, pages included.",
			Kind: KindHistogram,
			Labels: []LabelSpec{
				openLabel("site"), openLabel("node"),
				fixedLabel("probe", labelValues(AllProbeKinds())),
			},
			// probes.semp.timeout reaches 30 s, so the buckets run to 30.
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
		},
	}
}

func verdictLabels() []string {
	vs := AllVerdicts()
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.Label()
	}
	return out
}

func valueLabels() []string {
	vs := AllVPNValues()
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.Label()
	}
	return out
}
