package testkit

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func TestRecorderCounters(t *testing.T) {
	r := NewRecorder()
	r.Inc(model.CounterProbeTotal, "site-a", "a1", "redundancy", "ok")
	r.Inc(model.CounterProbeTotal, "site-a", "a1", "redundancy", "ok")
	r.Add(model.CounterProbeTotal, 3, "site-a", "a1", "message-vpn", "timeout")
	r.Add(model.CounterClosedConnectionBytes, 1500, "orders-smf", "to-upstream")

	tests := []struct {
		name string
		id   model.CounterID
		lbl  []string
		want float64
	}{
		{"two incs", model.CounterProbeTotal, []string{"site-a", "a1", "redundancy", "ok"}, 2},
		{"an add", model.CounterProbeTotal, []string{"site-a", "a1", "message-vpn", "timeout"}, 3},
		{"a series with other labels is separate", model.CounterProbeTotal, []string{"site-a", "a2", "redundancy", "ok"}, 0},
		{"fixed label values", model.CounterClosedConnectionBytes, []string{"orders-smf", "to-upstream"}, 1500},
		{"never recorded", model.CounterReload, []string{model.ReloadRejected}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.Counter(tt.id, tt.lbl...); got != tt.want {
				t.Errorf("Counter() = %v, want %v", got, tt.want)
			}
		})
	}
	if v := r.Violations(); len(v) != 0 {
		t.Errorf("Violations() = %q, want none", v)
	}
}

func TestRecorderGauges(t *testing.T) {
	r := NewRecorder()
	if _, ok := r.Gauge(model.GaugeSempOutage); ok {
		t.Error("a gauge never set must report ok = false")
	}
	r.Set(model.GaugeSempOutage, 1)
	r.Set(model.GaugeSiteHAState, 1, "site-a", "resolved")
	r.Set(model.GaugeSiteHAState, 0, "site-a", "held")
	r.Set(model.GaugeSiteHAState, 0, "site-a", "resolved")

	if v, ok := r.Gauge(model.GaugeSempOutage); !ok || v != 1 {
		t.Errorf("Gauge(semp_outage) = %v, %v; want 1, true", v, ok)
	}
	if v, ok := r.Gauge(model.GaugeSiteHAState, "site-a", "resolved"); !ok || v != 0 {
		t.Errorf("the last Set wins: got %v, %v; want 0, true", v, ok)
	}
	r.Forget(model.GaugeSiteHAState, "site-a", "resolved")
	if _, ok := r.Gauge(model.GaugeSiteHAState, "site-a", "resolved"); ok {
		t.Error("a forgotten series must report ok = false")
	}
	if v, ok := r.Gauge(model.GaugeSiteHAState, "site-a", "held"); !ok || v != 0 {
		t.Errorf("Forget touched another series: %v, %v", v, ok)
	}
	if v := r.Violations(); len(v) != 0 {
		t.Errorf("Violations() = %q, want none", v)
	}
}

func TestRecorderHistograms(t *testing.T) {
	r := NewRecorder()
	r.Observe(model.HistogramProbeDuration, 0.25, "site-a", "a1", "redundancy")
	r.Observe(model.HistogramProbeDuration, 1.5, "site-a", "a1", "redundancy")
	r.Observe(model.HistogramProbeDuration, 9, "site-a", "a1", "message-vpn")

	got := r.Observations(model.HistogramProbeDuration, "site-a", "a1", "redundancy")
	if want := []float64{0.25, 1.5}; !slices.Equal(got, want) {
		t.Errorf("Observations() = %v, want %v", got, want)
	}
	got[0] = 99 // the returned slice is a copy
	if again := r.Observations(model.HistogramProbeDuration, "site-a", "a1", "redundancy"); again[0] != 0.25 {
		t.Error("Observations() must return a copy")
	}
	if got := r.Observations(model.HistogramProbeDuration, "site-b", "b1", "redundancy"); len(got) != 0 {
		t.Errorf("Observations() of an unseen series = %v, want none", got)
	}
}

func TestRecorderViolations(t *testing.T) {
	tests := []struct {
		name string
		do   func(r *Recorder)
		want string // substring of the violation
	}{
		{"too few labels", func(r *Recorder) { r.Inc(model.CounterProbeTotal, "site-a") }, "takes 4 label values"},
		{"value outside the fixed list", func(r *Recorder) {
			r.Inc(model.CounterConnectionRejects, "orders-smf", "made-up")
		}, `value "made-up"`},
		{"gauge label count", func(r *Recorder) { r.Set(model.GaugeVPNAbsent, 1) }, "takes 1 label values"},
		{"forget label count", func(r *Recorder) { r.Forget(model.GaugeVPNAbsent) }, "takes 1 label values"},
		{"histogram label value", func(r *Recorder) {
			r.Observe(model.HistogramProbeDuration, 1, "s", "n", "other")
		}, `value "other"`},
		{"a counter cannot go down", func(r *Recorder) {
			r.Add(model.CounterReload, -1, model.ReloadRejected)
		}, "cannot go down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRecorder()
			tt.do(r)
			v := r.Violations()
			if len(v) != 1 || !strings.Contains(v[0], tt.want) {
				t.Fatalf("Violations() = %q, want one containing %q", v, tt.want)
			}
		})
	}
}

func TestRecorderInvalidCallsAreNotCounted(t *testing.T) {
	r := NewRecorder()
	r.Inc(model.CounterConnectionRejects, "orders-smf", "made-up")
	r.Add(model.CounterReload, -1, model.ReloadRejected)
	if got := r.Counter(model.CounterConnectionRejects, "orders-smf", "made-up"); got != 0 {
		t.Errorf("an invalid call was counted: %v", got)
	}
	if got := r.Counter(model.CounterReload, model.ReloadRejected); got != 0 {
		t.Errorf("a negative add was counted: %v", got)
	}
	if got := len(r.Calls()); got != 2 {
		t.Errorf("Calls() has %d entries, want both calls recorded", got)
	}
}

func TestRecorderCalls(t *testing.T) {
	r := NewRecorder()
	r.Inc(model.CounterReload, "rejected")
	r.Add(model.CounterClosedConnectionBytes, 7, "l", "to-client")
	r.Set(model.GaugeConnectionsOpen, 3, "l")
	r.Forget(model.GaugeConnectionsOpen, "l")
	r.Observe(model.HistogramProbeDuration, 0.5, "s", "n", "redundancy")

	want := []Call{
		{Op: OpInc, Metric: "solace_proxy_reload_total", Labels: []string{"rejected"}, Value: 1},
		{Op: OpAdd, Metric: "solace_proxy_closed_connection_bytes_total", Labels: []string{"l", "to-client"}, Value: 7},
		{Op: OpSet, Metric: "solace_proxy_connections_open", Labels: []string{"l"}, Value: 3},
		{Op: OpForget, Metric: "solace_proxy_connections_open", Labels: []string{"l"}},
		{Op: OpObserve, Metric: "solace_proxy_probe_duration_seconds", Labels: []string{"s", "n", "redundancy"}, Value: 0.5},
	}
	got := r.Calls()
	if len(got) != len(want) {
		t.Fatalf("Calls() has %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Op != want[i].Op || got[i].Metric != want[i].Metric ||
			got[i].Value != want[i].Value || !slices.Equal(got[i].Labels, want[i].Labels) {
			t.Errorf("call %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	got[0].Labels[0] = "changed"
	if r.Calls()[0].Labels[0] != "rejected" {
		t.Error("Calls() must return copies")
	}
}

func TestRecorderReset(t *testing.T) {
	r := NewRecorder()
	r.Inc(model.CounterReload, "rejected")
	r.Set(model.GaugeSempOutage, 1)
	r.Observe(model.HistogramProbeDuration, 1, "s", "n", "redundancy")
	r.Inc(model.CounterReload, "bad\nvalue")
	if len(r.Violations()) != 1 {
		t.Fatalf("setup: want one violation before Reset, got %q", r.Violations())
	}
	r.Reset()
	if got := r.Counter(model.CounterReload, "rejected"); got != 0 {
		t.Errorf("Counter() after Reset = %v, want 0", got)
	}
	if _, ok := r.Gauge(model.GaugeSempOutage); ok {
		t.Error("Gauge() after Reset must report ok = false")
	}
	if got := r.Observations(model.HistogramProbeDuration, "s", "n", "redundancy"); len(got) != 0 {
		t.Errorf("Observations() after Reset = %v", got)
	}
	if len(r.Calls()) != 0 || len(r.Violations()) != 0 {
		t.Error("Reset must forget the calls and the violations")
	}
}

func TestRecorderConcurrentUse(t *testing.T) {
	r := NewRecorder()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				r.Inc(model.CounterProbeTotal, "site-a", "a1", "redundancy", "ok")
				r.Set(model.GaugeConnectionsOpen, float64(j), "l")
				r.Observe(model.HistogramProbeDuration, 0.1, "site-a", "a1", "redundancy")
				_ = r.Counter(model.CounterProbeTotal, "site-a", "a1", "redundancy", "ok")
				_ = r.Calls()
			}
		}()
	}
	wg.Wait()
	if got := r.Counter(model.CounterProbeTotal, "site-a", "a1", "redundancy", "ok"); got != 800 {
		t.Errorf("Counter() = %v, want 800", got)
	}
}

// An id outside the tables has the zero definition: the call is recorded and
// nothing panics.
func TestRecorderIdsOutsideTheTables(t *testing.T) {
	r := NewRecorder()
	r.Inc(model.CounterID(999))
	r.Set(model.GaugeID(-1), 1)
	r.Observe(model.HistogramID(999), 1)
	if got := len(r.Calls()); got != 3 {
		t.Errorf("Calls() has %d entries, want 3", got)
	}
	if got := r.Counter(model.CounterID(999)); got != 1 {
		t.Errorf("Counter() = %v, want 1 (counted under the empty name)", got)
	}
}

func TestRecorderAddWithBadLabelsIsNotCounted(t *testing.T) {
	r := NewRecorder()
	r.Add(model.CounterProbeTotal, 5, "site-a")
	if v := r.Violations(); len(v) != 1 {
		t.Errorf("Violations() = %q, want one", v)
	}
}
