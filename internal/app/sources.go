package app

import (
	"sync"
	"sync/atomic"

	"github.com/hafio/solace-proxy/internal/model"
)

// readiness is the model.ReadinessSource of design 8: the listeners are
// bound, the warm-up has ended and no shutdown has started. Warm-up comes from
// the snapshot, the other two facts are set here. No route being resolved is
// not a fact it looks at, so a broker failover never empties a Service.
type readiness struct {
	snaps    model.SnapshotSource
	bound    atomic.Bool
	draining atomic.Bool
}

func (r *readiness) Readiness() model.Readiness {
	return model.Readiness{
		ListenersBound: r.bound.Load(),
		WarmingUp:      r.snaps.Snapshot().WarmingUp(),
		Draining:       r.draining.Load(),
	}
}

// beats is the model.HeartbeatSource of design 8: the heartbeats /healthz
// watches now. A reload replaces the list (a removed listener's loop leaves
// it, a new one joins), which is why it is behind a lock and Heartbeats
// returns a copy.
type beats struct {
	mu   sync.Mutex
	list []model.Heartbeat
}

func (b *beats) set(list []model.Heartbeat) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.list = list
}

func (b *beats) Heartbeats() []model.Heartbeat {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]model.Heartbeat(nil), b.list...)
}

// counting wraps the metrics recorder to count the changes of each route's
// target. The state store owns the change: it writes the INFO line "route
// target changed" and increments route_target_changes_total, once per change.
// The connection path does not see it (E58), so /status gets its counter
// from the same event, here, and there is no second line or second count.
type counting struct {
	model.Recorder
	mu      sync.Mutex
	changes map[model.RouteID]uint64
}

// newCounting returns the wrapper of rec.
func newCounting(rec model.Recorder) *counting {
	return &counting{Recorder: rec, changes: make(map[model.RouteID]uint64)}
}

func (c *counting) Inc(id model.CounterID, labels ...string) {
	c.Recorder.Inc(id, labels...)
	c.count(id, 1, labels)
}

func (c *counting) Add(id model.CounterID, n float64, labels ...string) {
	c.Recorder.Add(id, n, labels...)
	c.count(id, n, labels)
}

// count tallies a route target change; a call with other labels than the
// metric's two is a bad call that the recorder dropped and reported already.
func (c *counting) count(id model.CounterID, n float64, labels []string) {
	if id != model.CounterRouteTargetChanges || len(labels) != 2 || n < 1 {
		return
	}
	rid := model.RouteID{Listener: model.ListenerName(labels[0]), Route: model.RouteName(labels[1])}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changes[rid] += uint64(n)
}

func (c *counting) targetChanges(id model.RouteID) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.changes[id]
}

// statusSource adds what only app knows to the listener statuses of the
// connection path: the target changes of each route.
type statusSource struct {
	inner  model.ListenerStatusSource
	counts *counting
}

func (s statusSource) ListenerStatuses() []model.ListenerStatus {
	out := s.inner.ListenerStatuses()
	for i := range out {
		for j := range out[i].Routes {
			out[i].Routes[j].Counters.TargetChanges = s.counts.targetChanges(out[i].Routes[j].ID)
		}
	}
	return out
}
