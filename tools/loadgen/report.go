package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

const refusalRule = "a reset before a connection is established is proxy-refused (the proxy refuses by accept, then reset). " +
	"Established means: the first byte arrived (-expect echo), the node line arrived (announce), the connection " +
	"lasted -settle (none), or, with -tls and not announce, the handshake ended. A reset after that is an " +
	"unexpected close (lost-reset). A clean end before it is closed-early, not a refusal. A backend that resets " +
	"before its first byte looks the same as the proxy refusing."

const latencyRule = "connect is the TCP handshake with the proxy host, which completes before the proxy accepts " +
	"or dials the node; establish runs from the start of the dial until the connection counts as established, " +
	"so with -expect none it includes -settle."

type settings struct {
	Targets        []string `json:"targets"`
	Sources        []string `json:"source_addresses"`
	Connections    int      `json:"connections"`
	Ramp           int      `json:"ramp_per_second"`
	TLS            bool     `json:"tls"`
	SNI            string   `json:"sni"`
	CAFile         string   `json:"tls_ca"`
	VerifyDisabled bool     `json:"tls_verify_disabled"`
	Expect         string   `json:"expect"`
	MsgSize        int      `json:"msg_size"`
	MsgInterval    string   `json:"msg_interval"`
	ChurnPercent   int      `json:"churn_percent_per_minute"`
	ChurnClose     string   `json:"churn_close"`
	StormAt        string   `json:"storm_at"`
	StormClose     string   `json:"storm_close"`
	StormSpread    string   `json:"storm_spread"`
	Stall          int      `json:"stall"`
	StallAfter     string   `json:"stall_after"`
	ConnectTimeout string   `json:"connect_timeout"`
	Settle         string   `json:"settle"`
	RetryDelay     string   `json:"retry_delay"`
	Duration       string   `json:"duration"`
	SampleInterval string   `json:"sample_interval"`
	Metrics        []string `json:"metrics"`
}

type connectionReport struct {
	Attempts        int64            `json:"attempts"`
	Established     int64            `json:"established"`
	PeakOpen        int64            `json:"peak_open"`
	OpenAtEnd       int64            `json:"open_at_end"`
	Churned         int64            `json:"churned"`
	Errors          map[string]int64 `json:"errors"`
	UnexpectedTotal int64            `json:"unexpected_closes_total"`
	Unexpected      map[string]int64 `json:"unexpected_closes"`
	SilentAtEnd     int64            `json:"silent_at_end"`

	// FirstErrors holds the first error text of each kind that has one.
	FirstErrors     map[string]string `json:"first_error_text"`
	FirstUnexpected *time.Time        `json:"first_unexpected_close_at"`
	LastUnexpected  *time.Time        `json:"last_unexpected_close_at"`
}

type messageReport struct {
	Sent      int64   `json:"sent"`
	Echoed    int64   `json:"echoed"`
	PerSecond float64 `json:"per_second"` // echoed over the run's seconds
}

type latencies struct {
	Connect   latency `json:"connect"`
	Establish latency `json:"establish"`
	Echo      latency `json:"echo"`
}

type stormReport struct {
	Started          *time.Time `json:"started_at"`
	Closed           int64      `json:"closed"`
	Recovered        int64      `json:"recovered"`
	Target           int64      `json:"target"`
	RecoveredSeconds *float64   `json:"recovered_seconds"` // null: not all came back
}

type stallReport struct {
	Stalled int64   `json:"stalled"`
	Cut     int64   `json:"cut"`
	ToCut   latency `json:"stall_to_cut"`
}

// report is the whole result of a run.
type report struct {
	Schema      int                 `json:"schema"`
	Started     time.Time           `json:"started_at"`
	Ended       time.Time           `json:"ended_at"`
	Seconds     float64             `json:"seconds"`
	Interrupted bool                `json:"interrupted"`
	Settings    settings            `json:"settings"`
	Connections connectionReport    `json:"connections"`
	Messages    messageReport       `json:"messages"`
	Latency     latencies           `json:"latency"`
	Storm       stormReport         `json:"storm"`
	Stall       stallReport         `json:"stall"`
	Nodes       map[string]nodeSeen `json:"nodes"`
	OtherNodes  uint64              `json:"other_node_lines"`
	Proxies     []*proxyReport      `json:"proxies"`
	BucketRule  string              `json:"latency_bucket_rule"`
	LatencyRule string              `json:"latency_rule"`
	RefusalRule string              `json:"refusal_rule"`
}

func settingsOf(o options) settings {
	s := settings{
		Targets: []string{}, Sources: []string{}, Metrics: []string{},
		Connections: o.connections, Ramp: o.ramp,
		TLS: o.useTLS, SNI: o.sni, CAFile: o.caFile, VerifyDisabled: o.insecure,
		Expect: o.expect, MsgSize: o.msgSize, MsgInterval: o.msgInterval.String(),
		ChurnPercent: o.churn, ChurnClose: o.churnClose,
		StormAt: o.stormAt.String(), StormClose: o.stormClose, StormSpread: o.stormSpread.String(),
		Stall: o.stall, StallAfter: o.stallAfter.String(),
		ConnectTimeout: o.connectTimeout.String(), Settle: o.settle.String(), RetryDelay: o.retryDelay.String(),
		Duration: o.duration.String(), SampleInterval: o.sampleInterval.String(),
	}
	for _, t := range o.targets {
		s.Targets = append(s.Targets, t.String())
	}
	for _, a := range o.sources {
		s.Sources = append(s.Sources, a.String())
	}
	for _, m := range o.metrics {
		s.Metrics = append(s.Metrics, m.String())
	}
	return s
}

// timeOrNil leaves a time that never happened out of the report.
func timeOrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

// buildReport reads the counters after every connection has ended.
func buildReport(o options, st *stats, proxies []*proxyReport, started, ended time.Time, interrupted bool) report {
	st.mu.Lock()
	defer st.mu.Unlock()
	names := errNames()
	c := connectionReport{
		Attempts: st.attempts.Load(), Established: st.established.Load(), PeakOpen: st.peak.Load(),
		OpenAtEnd: st.openAtEnd.Load(), Churned: st.churned.Load(),
		Errors: map[string]int64{}, Unexpected: map[string]int64{}, UnexpectedTotal: st.lost.Load(),
		FirstUnexpected: timeOrNil(st.firstLost), LastUnexpected: timeOrNil(st.lastLost),
		SilentAtEnd: st.silent.Load(), FirstErrors: map[string]string{},
	}
	for k := errKind(0); k < nErrKinds; k++ {
		if k < firstLost {
			c.Errors[names[k]] = st.errs[k].Load()
		} else {
			c.Unexpected[names[k]] = st.errs[k].Load()
		}
		if st.firstErr[k] != "" {
			c.FirstErrors[names[k]] = st.firstErr[k]
		}
	}
	storm := stormReport{
		Started: timeOrNil(st.stormStart), Closed: st.stormed.Load(), Recovered: st.recovered.Load(), Target: st.stormTarget,
	}
	if !st.recoveredAt.IsZero() {
		sec := st.recoveredAt.Sub(st.stormStart).Seconds()
		storm.RecoveredSeconds = &sec
	}
	nodes := map[string]nodeSeen{}
	for name, n := range st.nodes {
		nodes[name] = nodeSeen{Connections: n.Connections, First: n.First.UTC(), Last: n.Last.UTC()}
	}
	if proxies == nil {
		proxies = []*proxyReport{}
	}
	seconds := ended.Sub(started).Seconds()
	messages := messageReport{Sent: st.sent.Load(), Echoed: st.echoes.Load()}
	if seconds > 0 {
		messages.PerSecond = float64(messages.Echoed) / seconds
	}
	return report{
		Schema: 1, Started: started.UTC(), Ended: ended.UTC(), Seconds: seconds, Messages: messages,
		Interrupted: interrupted, Settings: settingsOf(o), Connections: c,
		Latency: latencies{Connect: st.connect.summary(), Establish: st.establish.summary(), Echo: st.echo.summary()},
		Storm:   storm,
		Stall:   stallReport{Stalled: st.stalled.Load(), Cut: st.stallCut.Load(), ToCut: st.cut.summary()},
		Nodes:   nodes, OtherNodes: st.otherNodes, Proxies: proxies,
		BucketRule: bucketRule, LatencyRule: latencyRule, RefusalRule: refusalRule,
	}
}

// json renders the report. It fails on a figure that is not finite.
func (r report) json() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("render the JSON report: %w", err)
	}
	return append(b, '\n'), nil
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func stamp(t *time.Time) string {
	if t == nil {
		return "never"
	}
	return t.Format(time.RFC3339Nano)
}

// markdown renders the summary.
func (r report) markdown() []byte {
	var b strings.Builder
	line := func(format string, a ...any) { _, _ = fmt.Fprintf(&b, format+"\n", a...) }
	s, c := r.Settings, r.Connections
	line("# loadgen result")
	line("")
	line("- Run: %s to %s (%.1f s), interrupted: %t", r.Started.Format(time.RFC3339Nano), r.Ended.Format(time.RFC3339Nano),
		r.Seconds, r.Interrupted)
	line("- Targets: %s; sources: %s", strings.Join(s.Targets, " "), strings.Join(s.Sources, " "))
	line("- Connections: %d at %d/s; expect %s; %d bytes every %s", s.Connections, s.Ramp, s.Expect, s.MsgSize, s.MsgInterval)
	line("- TLS: %t; SNI: %q; certificate verification disabled: %t", s.TLS, s.SNI, s.VerifyDisabled)
	line("- Churn: %d%%/min (%s); storm at %s (%s, spread %s); stalled: %d after %s",
		s.ChurnPercent, s.ChurnClose, s.StormAt, s.StormClose, s.StormSpread, s.Stall, s.StallAfter)
	line("")
	line("## Connections")
	line("")
	line("| Figure | Count |")
	line("| --- | --- |")
	line("| attempts | %d |", c.Attempts)
	line("| established | %d |", c.Established)
	line("| peak open | %d |", c.PeakOpen)
	line("| open at end | %d |", c.OpenAtEnd)
	line("| churned | %d |", c.Churned)
	line("| unexpected closes | %d |", c.UnexpectedTotal)
	line("| silent at end | %d |", c.SilentAtEnd)
	line("| messages sent | %d |", r.Messages.Sent)
	line("| messages echoed | %d |", r.Messages.Echoed)
	line("| echoed per second | %.1f |", r.Messages.PerSecond)
	for _, group := range []map[string]int64{c.Errors, c.Unexpected} {
		for _, k := range sortedKeys(group) {
			if group[k] > 0 {
				line("| %s | %d |", k, group[k])
			}
		}
	}
	for _, k := range sortedKeys(c.FirstErrors) {
		line("")
		line("- first %s error: %q", k, c.FirstErrors[k])
	}
	line("")
	line("First unexpected close: %s; last: %s.", stamp(c.FirstUnexpected), stamp(c.LastUnexpected))
	line("")
	line("## Latency (ms)")
	line("")
	line("| Kind | count | min | mean | p50 | p90 | p99 | p99.9 | max |")
	line("| --- | --- | --- | --- | --- | --- | --- | --- | --- |")
	row := func(name string, l latency) {
		line("| %s | %d | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f | %.3f |",
			name, l.Count, l.Min, l.Mean, l.P50, l.P90, l.P99, l.P999, l.Max)
	}
	row("connect", r.Latency.Connect)
	row("establish", r.Latency.Establish)
	row("echo", r.Latency.Echo)
	row("stall to cut", r.Stall.ToCut)
	line("")
	line("Bucket rule: %s.", r.BucketRule)
	line("")
	line("Latency rule: %s", r.LatencyRule)
	line("")
	line("## Storm and stall")
	line("")
	took := "not all came back"
	if r.Storm.RecoveredSeconds != nil {
		took = fmt.Sprintf("all back after %.3f s", *r.Storm.RecoveredSeconds)
	}
	if r.Storm.Started == nil {
		took = "no storm"
	}
	line("- Storm: started %s, closed %d, recovered %d of %d; %s", stamp(r.Storm.Started), r.Storm.Closed,
		r.Storm.Recovered, r.Storm.Target, took)
	line("- Stalled: %d, cut by the far side: %d", r.Stall.Stalled, r.Stall.Cut)
	if len(r.Nodes) > 0 {
		line("")
		line("## Nodes announced")
		line("")
		line("| Node | connections | first established | last established |")
		line("| --- | --- | --- | --- |")
		for _, k := range sortedKeys(r.Nodes) {
			n := r.Nodes[k]
			line("| %s | %d | %s | %s |", k, n.Connections, stamp(&n.First), stamp(&n.Last))
		}
	}
	for _, p := range r.Proxies {
		line("")
		line("## Proxy %s", p.Endpoint)
		line("")
		line("Config hash: %q. Samples: %d, failed: %d, restarts: %d", p.ConfigHash, p.Samples, p.Failed, p.Restarts)
		if p.LastError != "" {
			line("")
			line("Last error: `%s`", strings.ReplaceAll(fmt.Sprintf("%q", p.LastError), "`", "'"))
		}
		line("")
		line("| Figure | first | peak | last |")
		line("| --- | --- | --- | --- |")
		figure := func(name string, g gauge) { line("| %s | %.0f | %.0f | %.0f |", name, g.First, g.Peak, g.Last) }
		figure("open fds", p.FDs)
		figure("goroutines", p.Goroutines)
		figure("memory bytes", p.Memory)
		figure("connections open", p.Open)
		for _, group := range []struct {
			name string
			m    map[string]float64
		}{{"dial errors", p.DialErrors}, {"rejects", p.Rejects}} {
			for _, k := range sortedKeys(group.m) {
				line("")
				line("- %s %s: %.0f", group.name, k, group.m[k])
			}
		}
	}
	line("")
	line("Refusal rule: %s", r.RefusalRule)
	return []byte(b.String())
}
