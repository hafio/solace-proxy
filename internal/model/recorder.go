package model

import "fmt"

// Recorder is the seam through which every package reports a counter, a
// gauge or a histogram observation (design 11). The ids are typed constants
// (metrics_ids.go) and each id has a fixed set of label names, so the set of
// series is bounded by construction. internal/metrics implements it on a
// Prometheus registry; tests inject the recording fake of internal/testkit.
//
// CounterID.Def and its siblings rebuild the definition tables on every call,
// so an implementation resolves the definitions it needs once, at
// construction (CounterDefs, GaugeDefs, HistogramDefs), and never on the
// recording path.
//
// labels are the label values in the order of the id's definition
// (CounterID.Def and its siblings). An implementation must not panic on a
// wrong label count; it drops the call and the tests catch the mistake
// through MetricDef.Check.
type Recorder interface {
	// Inc adds 1 to a counter.
	Inc(id CounterID, labels ...string)
	// Add adds n (not negative) to a counter.
	Add(id CounterID, n float64, labels ...string)
	// Set sets a gauge.
	Set(id GaugeID, v float64, labels ...string)
	// Forget removes one series of a gauge, so that a route, VPN or node
	// removed by a reload does not linger (design 7).
	Forget(id GaugeID, labels ...string)
	// Observe records one histogram observation.
	Observe(id HistogramID, v float64, labels ...string)
}

// MetricKind is the kind of a metric.
type MetricKind string

const (
	KindCounter   MetricKind = "counter"
	KindGauge     MetricKind = "gauge"
	KindHistogram MetricKind = "histogram"
)

func (k MetricKind) String() string { return string(k) }

// LabelSpec describes one label of a metric. Values lists the fixed label
// values of design 9 (probe kinds, results, verdicts, checks, states,
// reasons); it is nil for a label whose values come from validated config
// (site, node, vpn, listener, route, version, commit) or for which the design
// fixes no list (see metrics_ids.go).
type LabelSpec struct {
	Name   string
	Values []string
}

// MetricDef is the metadata of one metric: what internal/metrics registers
// it from and what a test enumerates.
type MetricDef struct {
	Name   string
	Help   string
	Kind   MetricKind
	Labels []LabelSpec
	// Buckets are the histogram buckets; nil means the design fixes none and
	// the registry's default applies.
	Buckets []float64
}

// LabelNames returns the label names in order.
func (d MetricDef) LabelNames() []string {
	out := make([]string, len(d.Labels))
	for i, l := range d.Labels {
		out[i] = l.Name
	}
	return out
}

// Check reports whether label values fit the definition: the right count,
// and each value in the fixed list of its label when there is one. The error
// says which metric, which label and the offending value (cut like broker
// text, in case a caller passes something it should not).
func (d MetricDef) Check(values []string) error {
	if len(values) != len(d.Labels) {
		return fmt.Errorf("metric %s takes %d label values (%v), got %d; pass one value per label in that order",
			d.Name, len(d.Labels), d.LabelNames(), len(values))
	}
	for i, l := range d.Labels {
		if l.Values == nil {
			continue
		}
		found := false
		for _, v := range l.Values {
			if v == values[i] {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("metric %s label %s: value %q is not in its fixed list %v; use a constant of model",
				d.Name, l.Name, BrokerText(values[i]), l.Values)
		}
	}
	return nil
}

func openLabel(name string) LabelSpec { return LabelSpec{Name: name} }

func fixedLabel(name string, values []string) LabelSpec {
	return LabelSpec{Name: name, Values: values}
}
