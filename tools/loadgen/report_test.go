package main

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestReportHoldsEveryField(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	o := options{
		targets: []endpoint{{"192.0.2.10", "55555"}}, sources: []netip.Addr{netip.MustParseAddr("192.0.2.20")},
		metrics: []endpoint{{"192.0.2.10", "9900"}}, connections: 7, ramp: 8, useTLS: true,
		sni: "broker.example.internal", caFile: "/var/tmp/ca.pem", insecure: true, expect: expectEcho,
		msgSize: 9, msgInterval: time.Second, churn: 10, churnClose: closeFIN, stormAt: 2 * time.Second,
		stormClose: closeReset, stormSpread: 3 * time.Second, stall: 11, stallAfter: 4 * time.Second,
		connectTimeout: 5 * time.Second, settle: 6 * time.Second, retryDelay: 7 * time.Second,
		duration: 8 * time.Second, sampleInterval: 9 * time.Second,
	}
	st := newStats(func(string, int64) {})
	st.attempts.Store(20)
	st.established.Store(19)
	st.peak.Store(18)
	st.openAtEnd.Store(17)
	st.churned.Store(16)
	st.silent.Store(23)
	st.sent.Store(40)
	st.echoes.Store(30)
	st.failure(errRefused, errors.New("first refusal"))
	st.keep(errRefused, errors.New("second refusal")) // only the first is kept
	st.loss(errLostReset, errors.New("reset by peer"), at)
	st.loss(errLostEOF, io.EOF, at.Add(time.Second))
	st.connect.observe(time.Millisecond)
	st.establish.observe(2 * time.Millisecond)
	st.echo.observe(3 * time.Millisecond)
	st.cut.observe(4 * time.Millisecond)
	st.storm(at, 1)
	st.stormed.Store(15)
	st.recover(at.Add(1500 * time.Millisecond))
	st.stalled.Store(14)
	st.stallCut.Store(13)
	st.node("a1", at)
	st.otherNodes = 12
	proxies := []*proxyReport{{
		Endpoint: "192.0.2.10:9900", ConfigHash: "abc123", Samples: 3, Failed: 1, LastError: "one failure",
		Restarts: 24, FDs: gauge{1, 2, 3}, Goroutines: gauge{4, 5, 6}, Memory: gauge{7, 8, 9}, Open: gauge{10, 11, 12},
		DialErrors: map[string]float64{"port-exhausted": 21}, Rejects: map[string]float64{"dial-failed": 22},
	}}
	r := buildReport(o, st, proxies, at, at.Add(10*time.Second), true)

	if r.Latency.Connect.Max != 1 || r.Latency.Establish.Max != 2 || r.Latency.Echo.Max != 3 || r.Stall.ToCut.Max != 4 {
		t.Errorf("latencies %+v, stall %+v", r.Latency, r.Stall)
	}
	b, err := r.json()
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"schema", "started_at", "ended_at", "seconds", "interrupted", "settings", "connections",
		"latency", "messages", "latency_rule", "storm", "stall", "nodes", "other_node_lines", "proxies", "latency_bucket_rule", "refusal_rule"} {
		if _, ok := doc[k]; !ok {
			t.Errorf("no field %s", k)
		}
	}
	flat := string(b)
	for _, want := range []string{
		`"schema": 1`, `"seconds": 10`, `"interrupted": true`,
		`"targets": [`, `"192.0.2.10:55555"`, `"source_addresses": [`, `"192.0.2.20"`, `"connections": 7`,
		`"ramp_per_second": 8`, `"tls": true`, `"sni": "broker.example.internal"`, `"tls_ca": "/var/tmp/ca.pem"`,
		`"tls_verify_disabled": true`, `"expect": "echo"`, `"msg_size": 9`, `"msg_interval": "1s"`,
		`"churn_percent_per_minute": 10`, `"churn_close": "fin"`, `"storm_at": "2s"`, `"storm_close": "reset"`,
		`"storm_spread": "3s"`, `"stall": 11`, `"stall_after": "4s"`, `"connect_timeout": "5s"`, `"settle": "6s"`,
		`"retry_delay": "7s"`, `"duration": "8s"`, `"sample_interval": "9s"`, `"192.0.2.10:9900"`,
		`"attempts": 20`, `"silent_at_end": 23`, `"sent": 40`, `"echoed": 30`, `"per_second": 3`,
		`"refused": "first refusal"`, `"lost-reset": "reset by peer"`, `"lost-eof": "EOF"`, `"restarts": 24`, `"established": 19`, `"peak_open": 18`, `"open_at_end": 17`, `"churned": 16`,
		`"refused": 1`, `"port-exhausted": 0`, `"unexpected_closes_total": 2`, `"lost-reset": 1`, `"lost-eof": 1`,
		`"first_unexpected_close_at": "2026-01-02T03:04:05Z"`, `"last_unexpected_close_at": "2026-01-02T03:04:06Z"`,
		`"started_at": "2026-01-02T03:04:05Z"`, `"closed": 15`, `"recovered": 1`, `"target": 1`,
		`"recovered_seconds": 1.5`, `"stalled": 14`, `"cut": 13`, `"stall_to_cut": {`, `"connections": 1`,
		`"first_established_at"`, `"last_established_at"`, `"other_node_lines": 12`, `"config_hash": "abc123"`,
		`"samples": 3`, `"failed_samples": 1`, `"last_error": "one failure"`, `"open_fds": {`, `"goroutines": {`,
		`"memory_bytes": {`, `"connections_open": {`, `"first": 1`, `"peak": 2`, `"last": 3`,
		`"port-exhausted": 21`, `"dial-failed": 22`, `"p50_ms"`, `"p90_ms"`, `"p99_ms"`, `"p999_ms"`, `"min_ms"`,
		`"mean_ms"`, `"max_ms": 4`,
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("JSON lacks %s", want)
		}
	}
	md := string(r.markdown())
	for _, want := range []string{
		"interrupted: true", "certificate verification disabled: true", "| attempts | 20 |", "| refused | 1 |",
		"| lost-reset | 1 |", "First unexpected close: 2026-01-02T03:04:05Z", "| connect | 1 |", "| echo | 1 |",
		"| stall to cut | 1 |", "Bucket rule:", "Refusal rule:", "all back after 1.500 s", "closed 15",
		"Stalled: 14, cut by the far side: 13", "| a1 | 1 |", "## Proxy 192.0.2.10:9900", `"abc123"`,
		"| open fds | 1 | 2 | 3 |", "| memory bytes | 7 | 8 | 9 |", "dial errors port-exhausted: 21",
		"rejects dial-failed: 22", "restarts: 24", "Last error: `\"one failure\"`", "| silent at end | 23 |",
		"| messages sent | 40 |", "| messages echoed | 30 |", "| echoed per second | 3.0 |",
		`- first refused error: "first refusal"`, "Latency rule: connect is",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown lacks %q in\n%s", want, md)
		}
	}
}

func TestReportWithoutStormOrRecovery(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	st := newStats(func(string, int64) {})
	r := buildReport(options{}, st, nil, at, at, false)
	md := string(r.markdown())
	for _, want := range []string{"no storm", "First unexpected close: never; last: never."} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown lacks %q", want)
		}
	}
	b, err := r.json()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"recovered_seconds": null`, `"first_unexpected_close_at": null`, `"proxies": []`,
		`"targets": []`, `"nodes": {}`, `"first_error_text": {}`, `"per_second": 0`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("JSON lacks %s", want)
		}
	}
	st.storm(at, 2)
	st.recover(at)
	r = buildReport(options{}, st, nil, at, at, false)
	if !strings.Contains(string(r.markdown()), "not all came back") {
		t.Errorf("Markdown: %s", r.markdown())
	}
}

func TestReportThatCannotBeRendered(t *testing.T) {
	r := report{Proxies: []*proxyReport{{FDs: gauge{Peak: math.NaN()}}}}
	if b, err := r.json(); err == nil || b != nil {
		t.Fatalf("%q, %v", b, err)
	}
}

func TestReportQuotesTheLastErrorOfAProxy(t *testing.T) {
	r := report{Proxies: []*proxyReport{{LastError: "a `<img>`\nline"}}}
	if md := string(r.markdown()); !strings.Contains(md, "Last error: `\"a '<img>'\\nline\"`") {
		t.Fatalf("%s", md)
	}
}
