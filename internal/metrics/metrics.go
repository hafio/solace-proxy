// Package metrics implements model.Recorder on a Prometheus registry
// (design 9, 11). It registers every metric of the model tables on a
// registry that the caller injects, next to the standard Go and process
// collectors, and serves the registry in the Prometheus text format. It
// never touches the default registry and keeps no package-level state.
package metrics

import (
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// maxInFlight bounds the concurrent scrapes; a further one gets 503.
const maxInFlight = 4

// series is one registered metric with the definition it came from.
type series[V any] struct {
	def model.MetricDef
	vec V
}

// pick returns the series at index id of a table, or false for an id outside
// it.
func pick[V any](table []series[V], id int) (series[V], bool) {
	if id < 0 || id >= len(table) {
		return series[V]{}, false
	}
	return table[id], true
}

// Recorder is the model.Recorder on a Prometheus registry. It is safe for
// concurrent use. A call that does not fit its definition (unknown id, wrong
// label count, a value outside the fixed list of its label, a negative
// counter increment) is dropped and reported to the onDrop hook of New; it
// never panics and never creates a series, so no hostile text becomes the
// value of a label with a fixed list. A label without one (site, node, vpn,
// listener, route, version, commit) takes what the caller passes.
type Recorder struct {
	reg        *prometheus.Registry
	onDrop     func(error)
	counters   []series[*prometheus.CounterVec]
	gauges     []series[*prometheus.GaugeVec]
	histograms []series[*prometheus.HistogramVec]
}

var _ model.Recorder = (*Recorder)(nil)

// NewRegistry returns an empty registry for New, so that a caller does not
// need to import the Prometheus client itself.
func NewRegistry() *prometheus.Registry { return prometheus.NewRegistry() }

// New registers the metrics of the model tables, the Go collector and the
// process collector on reg and returns the Recorder. reg must be a registry
// that nothing else registered on; a second New on the same registry fails.
// onDrop receives the error of every dropped call. It runs on the goroutine
// of the caller of the Recorder (the connection path included), so it must not
// block, and the line it writes must be rate-limited under one constant key
// (the error text holds the offending value, so it is not a bounded key).
func New(reg *prometheus.Registry, onDrop func(error)) (*Recorder, error) {
	if reg == nil || onDrop == nil {
		return nil, errors.New("metrics: New needs a registry and a drop hook; pass metrics.NewRegistry() and a function that logs the error")
	}
	r := &Recorder{reg: reg, onDrop: onDrop}
	cs := []prometheus.Collector{
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	}
	for _, d := range model.CounterDefs() {
		v := prometheus.NewCounterVec(prometheus.CounterOpts{Name: d.Name, Help: model.BrokerText(d.Help)}, d.LabelNames())
		if len(d.Labels) == 1 && d.Labels[0].Values != nil {
			// A counter whose one label has a fixed list reads 0 for every
			// value from the first scrape on, so that its first increment is
			// an increase a query can see (reload_total).
			for _, val := range d.Labels[0].Values {
				_ = v.WithLabelValues(val)
			}
		}
		r.counters = append(r.counters, series[*prometheus.CounterVec]{def: d, vec: v})
		cs = append(cs, v)
	}
	for _, d := range model.GaugeDefs() {
		v := prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: d.Name, Help: model.BrokerText(d.Help)}, d.LabelNames())
		if len(d.Labels) == 0 {
			// A gauge without labels reads 0 from the first scrape on.
			_ = v.WithLabelValues()
		}
		r.gauges = append(r.gauges, series[*prometheus.GaugeVec]{def: d, vec: v})
		cs = append(cs, v)
	}
	for _, d := range model.HistogramDefs() {
		v := prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: d.Name, Help: model.BrokerText(d.Help), Buckets: d.Buckets,
		}, d.LabelNames())
		r.histograms = append(r.histograms, series[*prometheus.HistogramVec]{def: d, vec: v})
		cs = append(cs, v)
	}
	for _, c := range cs {
		if err := reg.Register(c); err != nil {
			return nil, fmt.Errorf("metrics: cannot register on the registry: %w; pass a registry that no other Recorder uses", err)
		}
	}
	return r, nil
}

// Handler serves the registry in the Prometheus text format (design 9). The
// admin endpoint mounts it on /metrics.
func (r *Recorder) Handler() http.Handler {
	return promhttp.HandlerFor(r.reg, promhttp.HandlerOpts{MaxRequestsInFlight: maxInFlight})
}

func (r *Recorder) drop(op string, err error) {
	r.onDrop(fmt.Errorf("metrics: %s dropped: %w", op, err))
}

func unknownID(kind string, id int) error {
	return fmt.Errorf("no %s has id %d in the model tables; record with a constant of model", kind, id)
}

// Inc adds 1 to a counter.
func (r *Recorder) Inc(id model.CounterID, labels ...string) { r.Add(id, 1, labels...) }

// Add adds n to a counter. A negative or NaN n is dropped.
func (r *Recorder) Add(id model.CounterID, n float64, labels ...string) {
	s, ok := pick(r.counters, int(id))
	if !ok {
		r.drop("add", unknownID("counter", int(id)))
		return
	}
	if n < 0 || math.IsNaN(n) {
		r.drop("add", fmt.Errorf("counter %s: %v is not an amount a counter can grow by; pass zero or more", s.def.Name, n))
		return
	}
	if err := s.def.Check(labels); err != nil {
		r.drop("add", err)
		return
	}
	c, err := s.vec.GetMetricWithLabelValues(labels...)
	if err != nil {
		r.drop("add", fmt.Errorf("counter %s: %w", s.def.Name, err))
		return
	}
	c.Add(n)
}

// Set sets a gauge.
func (r *Recorder) Set(id model.GaugeID, v float64, labels ...string) {
	s, ok := pick(r.gauges, int(id))
	if !ok {
		r.drop("set", unknownID("gauge", int(id)))
		return
	}
	if err := s.def.Check(labels); err != nil {
		r.drop("set", err)
		return
	}
	g, err := s.vec.GetMetricWithLabelValues(labels...)
	if err != nil {
		r.drop("set", fmt.Errorf("gauge %s: %w", s.def.Name, err))
		return
	}
	g.Set(v)
}

// Forget removes one series of a gauge.
func (r *Recorder) Forget(id model.GaugeID, labels ...string) {
	s, ok := pick(r.gauges, int(id))
	if !ok {
		r.drop("forget", unknownID("gauge", int(id)))
		return
	}
	if err := s.def.Check(labels); err != nil {
		r.drop("forget", err)
		return
	}
	s.vec.DeleteLabelValues(labels...)
}

// Observe records one histogram observation.
func (r *Recorder) Observe(id model.HistogramID, v float64, labels ...string) {
	s, ok := pick(r.histograms, int(id))
	if !ok {
		r.drop("observe", unknownID("histogram", int(id)))
		return
	}
	if err := s.def.Check(labels); err != nil {
		r.drop("observe", err)
		return
	}
	h, err := s.vec.GetMetricWithLabelValues(labels...)
	if err != nil {
		r.drop("observe", fmt.Errorf("histogram %s: %w", s.def.Name, err))
		return
	}
	h.Observe(v)
}
