package testkit

import (
	"strings"
	"sync"

	"github.com/hafio/solace-proxy/internal/model"
)

// Op names the call a recorded Call came from.
type Op string

const (
	OpInc     Op = "inc"
	OpAdd     Op = "add"
	OpSet     Op = "set"
	OpForget  Op = "forget"
	OpObserve Op = "observe"
)

// Call is one recorded call to the Recorder.
type Call struct {
	Op     Op
	Metric string // the full metric name, from the id's definition
	Labels []string
	// Value is the amount added (1 for Inc), the value set or the value
	// observed; 0 for Forget.
	Value float64
}

// Recorder is a model.Recorder that records every call, checks every call
// against the definition of its id and answers queries about what was
// recorded. It is safe for concurrent use. Like every implementation, it
// resolves the definition tables once, in NewRecorder, not per call.
type Recorder struct {
	counterDefs   []model.MetricDef
	gaugeDefs     []model.MetricDef
	histogramDefs []model.MetricDef

	mu         sync.Mutex
	calls      []Call
	counters   map[string]float64
	gauges     map[string]float64
	histograms map[string][]float64
	violations []string
}

var _ model.Recorder = (*Recorder)(nil)

// NewRecorder returns an empty recording Recorder.
func NewRecorder() *Recorder {
	return &Recorder{
		counterDefs:   model.CounterDefs(),
		gaugeDefs:     model.GaugeDefs(),
		histogramDefs: model.HistogramDefs(),
		counters:      map[string]float64{},
		gauges:        map[string]float64{},
		histograms:    map[string][]float64{},
	}
}

// defAt returns defs[i], or the zero definition for an id outside the table.
func defAt(defs []model.MetricDef, i int) model.MetricDef {
	if i < 0 || i >= len(defs) {
		return model.MetricDef{}
	}
	return defs[i]
}

func (r *Recorder) counterDef(id model.CounterID) model.MetricDef {
	return defAt(r.counterDefs, int(id))
}

func (r *Recorder) gaugeDef(id model.GaugeID) model.MetricDef {
	return defAt(r.gaugeDefs, int(id))
}

func (r *Recorder) histogramDef(id model.HistogramID) model.MetricDef {
	return defAt(r.histogramDefs, int(id))
}

// seriesKey identifies one series of a metric.
func seriesKey(metric string, labels []string) string {
	return metric + "\x00" + strings.Join(labels, "\x00")
}

// record stores the call and returns the series key, or "" when the labels do
// not fit the definition of the id (the violation is kept for Violations).
// The caller holds the lock.
func (r *Recorder) record(op Op, def model.MetricDef, v float64, labels []string) string {
	r.calls = append(r.calls, Call{Op: op, Metric: def.Name, Labels: append([]string(nil), labels...), Value: v})
	if err := def.Check(labels); err != nil {
		r.violations = append(r.violations, err.Error())
		return ""
	}
	return seriesKey(def.Name, labels)
}

// Inc implements model.Recorder.
func (r *Recorder) Inc(id model.CounterID, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if k := r.record(OpInc, r.counterDef(id), 1, labels); k != "" {
		r.counters[k]++
	}
}

// Add implements model.Recorder.
func (r *Recorder) Add(id model.CounterID, n float64, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := r.record(OpAdd, r.counterDef(id), n, labels)
	if k == "" {
		return
	}
	if n < 0 {
		r.violations = append(r.violations, "counter "+r.counterDef(id).Name+": a counter cannot go down")
		return
	}
	r.counters[k] += n
}

// Set implements model.Recorder.
func (r *Recorder) Set(id model.GaugeID, v float64, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if k := r.record(OpSet, r.gaugeDef(id), v, labels); k != "" {
		r.gauges[k] = v
	}
}

// Forget implements model.Recorder.
func (r *Recorder) Forget(id model.GaugeID, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if k := r.record(OpForget, r.gaugeDef(id), 0, labels); k != "" {
		delete(r.gauges, k)
	}
}

// Observe implements model.Recorder.
func (r *Recorder) Observe(id model.HistogramID, v float64, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if k := r.record(OpObserve, r.histogramDef(id), v, labels); k != "" {
		r.histograms[k] = append(r.histograms[k], v)
	}
}

// Counter returns the total added to the counter series with exactly these
// label values; 0 when nothing was added.
func (r *Recorder) Counter(id model.CounterID, labels ...string) float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.counters[seriesKey(r.counterDef(id).Name, labels)]
}

// Gauge returns the last value set on the gauge series with exactly these
// label values; ok is false when it was never set or has been forgotten.
func (r *Recorder) Gauge(id model.GaugeID, labels ...string) (v float64, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok = r.gauges[seriesKey(r.gaugeDef(id).Name, labels)]
	return v, ok
}

// Observations returns a copy of the values observed on the histogram series
// with exactly these label values, in order.
func (r *Recorder) Observations(id model.HistogramID, labels ...string) []float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]float64(nil), r.histograms[seriesKey(r.histogramDef(id).Name, labels)]...)
}

// Calls returns a copy of every call, in order, valid or not.
func (r *Recorder) Calls() []Call {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Call, len(r.calls))
	for i, c := range r.calls {
		c.Labels = append([]string(nil), c.Labels...)
		out[i] = c
	}
	return out
}

// Violations returns the calls whose labels did not fit the definition of
// the id (wrong count, or a value outside a fixed list) and counters that
// were asked to go down, as error texts. A test of production code asserts
// that it is empty.
func (r *Recorder) Violations() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.violations...)
}

// Reset forgets every call and every series.
func (r *Recorder) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = nil
	r.violations = nil
	r.counters = map[string]float64{}
	r.gauges = map[string]float64{}
	r.histograms = map[string][]float64{}
}
