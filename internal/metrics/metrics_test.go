package metrics

import (
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

type drops struct {
	mu   sync.Mutex
	errs []error
}

func (d *drops) add(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.errs = append(d.errs, err)
}

func (d *drops) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.errs)
}

func (d *drops) last() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.errs[len(d.errs)-1]
}

func newRecorder(t *testing.T) (*Recorder, *drops) {
	t.Helper()
	d := &drops{}
	r, err := New(NewRegistry(), d.add)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return r, d
}

func scrape(t *testing.T, r *Recorder) string {
	t.Helper()
	w := httptest.NewRecorder()
	r.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("scrape answered %d: %s", w.Code, w.Body.String())
	}
	return w.Body.String()
}

// labelsFor returns valid label values for a definition: the first member of
// a fixed list, "x" for an open label.
func labelsFor(d model.MetricDef) []string {
	out := make([]string, len(d.Labels))
	for i, l := range d.Labels {
		out[i] = "x"
		if l.Values != nil {
			out[i] = l.Values[0]
		}
	}
	return out
}

func recordAll(r *Recorder) {
	for _, id := range model.CounterIDs() {
		r.Inc(id, labelsFor(id.Def())...)
	}
	for _, id := range model.GaugeIDs() {
		r.Set(id, 1, labelsFor(id.Def())...)
	}
	for _, id := range model.HistogramIDs() {
		r.Observe(id, 0.2, labelsFor(id.Def())...)
	}
}

// hasSample reports whether the exposition holds a sample of the named series
// with every wanted label pair and the value; the order of the labels in the
// line does not matter.
func hasSample(out, name string, pairs []string, value string) bool {
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, name+"{") || !strings.HasSuffix(line, " "+value) {
			continue
		}
		all := true
		for _, p := range pairs {
			if !strings.Contains(line, p) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

func readGolden(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

func TestEveryDefinitionIsRegistered(t *testing.T) {
	r, d := newRecorder(t)
	recordAll(r)
	if d.count() != 0 {
		t.Fatalf("a valid call was dropped: %v", d.last())
	}
	out := scrape(t, r)
	var defs []model.MetricDef
	for _, id := range model.CounterIDs() {
		defs = append(defs, id.Def())
	}
	for _, id := range model.GaugeIDs() {
		defs = append(defs, id.Def())
	}
	for _, id := range model.HistogramIDs() {
		defs = append(defs, id.Def())
	}
	for _, def := range defs {
		if !strings.Contains(out, "# HELP "+def.Name+" "+def.Help+"\n") {
			t.Errorf("%s: help line missing or different from the model table", def.Name)
		}
		if model.BrokerText(def.Help) != def.Help {
			t.Errorf("%s: help text is not valid UTF-8 of at most %d bytes", def.Name, model.BrokerTextMax)
		}
		if !strings.Contains(out, "# TYPE "+def.Name+" "+def.Kind.String()+"\n") {
			t.Errorf("%s: type line for kind %s missing", def.Name, def.Kind)
		}
	}
}

func TestMetricNamesGolden(t *testing.T) {
	r, _ := newRecorder(t)
	recordAll(r)
	var got []string
	for _, line := range strings.Split(scrape(t, r), "\n") {
		if rest, ok := strings.CutPrefix(line, "# TYPE solace_proxy_"); ok {
			got = append(got, "solace_proxy_"+rest)
		}
	}
	want := readGolden(t, "metric_names.golden")
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("metric names differ from testdata/metric_names.golden\ngot:  %q\nwant: %q", got, want)
	}
}

func TestLabelValueListsGolden(t *testing.T) {
	byName := map[string]model.MetricDef{}
	for _, id := range model.CounterIDs() {
		byName[id.Def().Name] = id.Def()
	}
	for _, id := range model.GaugeIDs() {
		byName[id.Def().Name] = id.Def()
	}
	for _, line := range readGolden(t, "label_values.golden") {
		metric, rest, _ := strings.Cut(line, " ")
		label, values, _ := strings.Cut(rest, "=")
		def, ok := byName[metric]
		if !ok {
			t.Errorf("golden names %s, which the model tables do not define", metric)
			continue
		}
		found := false
		for _, l := range def.Labels {
			if l.Name == label {
				found = true
				if got := strings.Join(l.Values, ","); got != values {
					t.Errorf("%s %s: values %q, golden %q", metric, label, got, values)
				}
			}
		}
		if !found {
			t.Errorf("%s has no label %s", metric, label)
		}
	}
}

func TestSamples(t *testing.T) {
	r, d := newRecorder(t)
	r.Inc(model.CounterConnections, "l1", "relayed")
	r.Add(model.CounterClosedConnectionBytes, 1500, "l1", "to-client")
	r.Add(model.CounterClosedConnectionBytes, 1500, "l1", "to-client")
	r.Set(model.GaugeConnectionsOpen, 7, "l1")
	r.Observe(model.HistogramProbeDuration, 0.2, "s1", "n1", "redundancy")
	out := scrape(t, r)
	if d.count() != 0 {
		t.Fatalf("a valid call was dropped: %v", d.last())
	}
	checks := []struct {
		name  string
		pairs []string
		value string
	}{
		{"solace_proxy_connections_total", []string{`listener="l1"`, `result="relayed"`}, "1"},
		{"solace_proxy_closed_connection_bytes_total", []string{`listener="l1"`, `direction="to-client"`}, "3000"},
		{"solace_proxy_connections_open", []string{`listener="l1"`}, "7"},
		{"solace_proxy_probe_duration_seconds_bucket", []string{`site="s1"`, `node="n1"`, `probe="redundancy"`, `le="0.25"`}, "1"},
		{"solace_proxy_probe_duration_seconds_bucket", []string{`probe="redundancy"`, `le="0.1"`}, "0"},
		{"solace_proxy_probe_duration_seconds_count", []string{`site="s1"`, `node="n1"`}, "1"},
	}
	for _, c := range checks {
		if !hasSample(out, c.name, c.pairs, c.value) {
			t.Errorf("no sample %s %v = %s in:\n%s", c.name, c.pairs, c.value, out)
		}
	}
	// A gauge without labels reads 0 before anyone sets it.
	if !strings.Contains(out, "solace_proxy_semp_outage 0\n") {
		t.Errorf("solace_proxy_semp_outage is not 0 before the first Set:\n%s", out)
	}
}

// A counter whose only label has a fixed list reads 0 for every value from
// the first scrape, so the first increment is an increase a query can see.
func TestReloadCounterStartsAtZero(t *testing.T) {
	r, _ := newRecorder(t)
	out := scrape(t, r)
	for _, v := range []string{`result="ok"`, `result="rejected"`} {
		if !hasSample(out, "solace_proxy_reload_total", []string{v}, "0") {
			t.Errorf("solace_proxy_reload_total{%s} is not 0 before the first reload:\n%s", v, out)
		}
	}
	r.Inc(model.CounterReload, "rejected")
	if !hasSample(scrape(t, r), "solace_proxy_reload_total", []string{`result="rejected"`}, "1") {
		t.Error("the first rejected reload did not raise the series to 1")
	}
}

func TestHistogramBucketsFollowTheTable(t *testing.T) {
	r, _ := newRecorder(t)
	r.Observe(model.HistogramProbeDuration, 40, "s1", "n1", "message-vpn")
	out := scrape(t, r)
	for _, b := range model.HistogramProbeDuration.Def().Buckets {
		want := "le=\"" + formatBound(b) + "\""
		if !strings.Contains(out, want) {
			t.Errorf("bucket %s missing", want)
		}
	}
	if !hasSample(out, "solace_proxy_probe_duration_seconds_bucket", []string{`le="30"`}, "0") ||
		!hasSample(out, "solace_proxy_probe_duration_seconds_bucket", []string{`le="+Inf"`}, "1") {
		t.Errorf("an observation of 40 s must land only in +Inf:\n%s", out)
	}
}

func formatBound(b float64) string { return strconv.FormatFloat(b, 'g', -1, 64) }

func TestLabelValuesAreEscaped(t *testing.T) {
	r, d := newRecorder(t)
	cases := []struct {
		name string
		vpn  string
		want string
	}{
		{"space", "my vpn", `vpn="my vpn"`},
		{"quote and backslash", `a "q" \ b`, `vpn="a \"q\" \\ b"`},
		{"line feed", "a\nb", `vpn="a\nb"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r.Set(model.GaugeVPNSiteValue, 1, c.vpn, "s1", "up")
			r.Set(model.GaugeVPNSiteValueKept, 0, c.vpn, "s1")
			r.Set(model.GaugeVPNState, 1, c.vpn, "resolved")
			r.Set(model.GaugeVPNConflictHoldUntil, 0, c.vpn)
			r.Set(model.GaugeVPNAbsent, 0, c.vpn)
			out := scrape(t, r)
			for _, name := range []string{
				"solace_proxy_vpn_site_value", "solace_proxy_vpn_site_value_kept", "solace_proxy_vpn_state",
				"solace_proxy_vpn_conflict_hold_until_timestamp_seconds", "solace_proxy_vpn_absent",
			} {
				found := false
				for _, line := range strings.Split(out, "\n") {
					if strings.HasPrefix(line, name+"{") && strings.Contains(line, c.want) {
						found = true
					}
				}
				if !found {
					t.Errorf("%s: no line with %s in:\n%s", name, c.want, out)
				}
			}
			// The escaped value stays on one line: no raw line feed inside a label.
			for _, line := range strings.Split(out, "\n") {
				if strings.HasPrefix(line, "solace_proxy_vpn_") && !strings.Contains(line, "}") {
					t.Errorf("a sample line was split by a label value: %q", line)
				}
			}
		})
	}
	if d.count() != 0 {
		t.Fatalf("a valid call was dropped: %v", d.last())
	}
}

func TestBrokerTextNeverBecomesALabelValue(t *testing.T) {
	r, d := newRecorder(t)
	hostile := "Primary\"} 1\nevil_metric 1 # <script>"
	r.Set(model.GaugeNodeHAVerdict, 1, "s1", "n1", hostile)
	r.Inc(model.CounterProbeTotal, "s1", "n1", "redundancy", hostile)
	r.Inc(model.CounterConnectionRejects, "l1", hostile)
	r.Inc(model.CounterDialErrors, "l1", hostile)
	r.Set(model.GaugeVPNState, 1, "v", hostile)
	r.Set(model.GaugeRouteState, 1, "l1", "r1", hostile)
	if got := d.count(); got != 6 {
		t.Fatalf("%d of 6 hostile calls were dropped", got)
	}
	out := scrape(t, r)
	if strings.Contains(out, "evil_metric") || strings.Contains(out, "<script>") {
		t.Errorf("hostile text reached the exposition:\n%s", out)
	}
	if msg := d.last().Error(); strings.Contains(msg, "\n") {
		t.Errorf("the drop error carries a raw line feed of the hostile text: %q", msg)
	}
}

// ours is the solace_proxy_ part of an exposition, without the collectors
// whose values move between scrapes.
func ours(out string) string {
	var keep []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "solace_proxy_") {
			keep = append(keep, line)
		}
	}
	return strings.Join(keep, "\n")
}

func TestBadCallsAreDroppedNotPanics(t *testing.T) {
	cases := []struct {
		name string
		call func(r *Recorder)
	}{
		{"inc unknown id", func(r *Recorder) { r.Inc(model.CounterID(999)) }},
		{"inc negative id", func(r *Recorder) { r.Inc(model.CounterID(-1)) }},
		{"add negative", func(r *Recorder) { r.Add(model.CounterConnections, -1, "l1", "relayed") }},
		{"add NaN", func(r *Recorder) { r.Add(model.CounterConnections, math.NaN(), "l1", "relayed") }},
		{"add wrong label count", func(r *Recorder) { r.Add(model.CounterConnections, 1, "l1") }},
		{"add value outside list", func(r *Recorder) { r.Add(model.CounterConnections, 1, "l1", "weird") }},
		{"add invalid UTF-8", func(r *Recorder) { r.Add(model.CounterProbeMalformedItems, 1, "\xff", "n1") }},
		{"set unknown id", func(r *Recorder) { r.Set(model.GaugeID(999), 1) }},
		{"set wrong label count", func(r *Recorder) { r.Set(model.GaugeConnectionsOpen, 1) }},
		{"set invalid UTF-8", func(r *Recorder) { r.Set(model.GaugeProbeAuthBackoff, 1, "s1", "\xff") }},
		{"forget unknown id", func(r *Recorder) { r.Forget(model.GaugeID(-3), "x") }},
		{"forget wrong label count", func(r *Recorder) { r.Forget(model.GaugeConnectionsOpen) }},
		{"observe unknown id", func(r *Recorder) { r.Observe(model.HistogramID(5), 1) }},
		{"observe value outside list", func(r *Recorder) { r.Observe(model.HistogramProbeDuration, 1, "s1", "n1", "other") }},
		{"observe invalid UTF-8", func(r *Recorder) { r.Observe(model.HistogramProbeDuration, 1, "\xff", "n1", "redundancy") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, d := newRecorder(t)
			before := ours(scrape(t, r))
			c.call(r)
			if d.count() != 1 {
				t.Fatalf("%d drops reported, want 1", d.count())
			}
			if msg := d.last().Error(); !strings.HasPrefix(msg, "metrics: ") {
				t.Errorf("drop error does not name the package: %q", msg)
			}
			if out := scrape(t, r); strings.Contains(out, "\xff") {
				t.Errorf("a dropped call left a series behind")
			}
			if after := ours(scrape(t, r)); after != before {
				t.Errorf("a dropped call changed the series of the registry\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
}

func TestForget(t *testing.T) {
	r, d := newRecorder(t)
	r.Set(model.GaugeRouteState, 1, "l1", "r1", "dial")
	r.Set(model.GaugeRouteState, 0, "l1", "r2", "dial")
	if out := scrape(t, r); !strings.Contains(out, `route="r1"`) {
		t.Fatalf("series not created:\n%s", out)
	}
	r.Forget(model.GaugeRouteState, "l1", "r1", "dial")
	out := scrape(t, r)
	if strings.Contains(out, `route="r1"`) {
		t.Errorf("forgotten series still exposed:\n%s", out)
	}
	if !strings.Contains(out, `route="r2"`) {
		t.Errorf("Forget removed a series it was not asked to:\n%s", out)
	}
	r.Forget(model.GaugeRouteState, "l1", "r1", "dial") // already gone: no drop
	if d.count() != 0 {
		t.Errorf("Forget of an absent series was reported: %v", d.last())
	}
}

func TestNewRefusesBadInputs(t *testing.T) {
	reg := NewRegistry()
	d := &drops{}
	if _, err := New(nil, d.add); err == nil {
		t.Error("New accepted a nil registry")
	}
	if _, err := New(reg, nil); err == nil {
		t.Error("New accepted a nil drop hook")
	}
	if _, err := New(reg, d.add); err != nil {
		t.Fatalf("first New: %v", err)
	}
	_, err := New(reg, d.add)
	if err == nil || !strings.Contains(err.Error(), "registry") {
		t.Errorf("second New on the same registry = %v, want an error that names the registry", err)
	}
}

func TestGoAndProcessCollectors(t *testing.T) {
	r, _ := newRecorder(t)
	out := scrape(t, r)
	for _, name := range []string{"go_goroutines", "process_resident_memory_bytes", "process_open_fds", "process_max_fds"} {
		if !strings.Contains(out, "# TYPE "+name+" ") {
			t.Errorf("%s is not exposed", name)
		}
	}
}

func TestRegistriesAreIndependent(t *testing.T) {
	a, _ := newRecorder(t)
	b, _ := newRecorder(t)
	a.Set(model.GaugeConnectionsOpen, 3, "only-a")
	if out := scrape(t, b); strings.Contains(out, "only-a") {
		t.Errorf("a series of one registry showed up in another:\n%s", out)
	}
}

func TestConcurrentRecording(t *testing.T) {
	r, d := newRecorder(t)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				r.Inc(model.CounterConnections, "l1", "relayed")
				r.Set(model.GaugeConnectionsOpen, float64(j), "l1")
				r.Observe(model.HistogramProbeDuration, 0.1, "s1", "n1", "redundancy")
			}
		}()
	}
	wg.Wait()
	if !hasSample(scrape(t, r), "solace_proxy_connections_total", []string{`listener="l1"`}, "400") || d.count() != 0 {
		t.Errorf("concurrent increments were lost or dropped")
	}
}
