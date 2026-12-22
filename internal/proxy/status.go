package proxy

import (
	"sync/atomic"

	"github.com/hafio/solace-proxy/internal/model"
)

// routeCount holds the per-route counters of /status that the connection
// path knows (design 9).
type routeCount struct {
	// connections is the number of connections relayed through the route.
	connections atomic.Uint64
	// refused is the number of connections the route reset with a refusal
	// reason.
	refused atomic.Uint64
}

// routeCount returns the counters of a route and creates them on first use.
func (h *Handler) routeCount(id model.RouteID) *routeCount {
	if v, ok := h.routes.Load(id); ok {
		return v.(*routeCount)
	}
	v, _ := h.routes.LoadOrStore(id, new(routeCount))
	return v.(*routeCount)
}

// ListenerStatuses implements model.ListenerStatusSource (design 9, 11): one
// status per listener of the configuration in force, in config order, with
// the open count of the registry and, per route, the outcome the data plane
// applies now: the snapshot's outcome decided at the clock's time, so a
// hold or a kept reading that has ended and a snapshot past valid_until
// show as the refusal a new connection gets (4.7), and a Dial shows its
// node, its deadline and the deadline's cause. A route for which the snapshot
// has no result yet, or whose node it describes otherwise than the tables,
// around a reload commit, shows starting (E52).
//
// RouteCounters.TargetChanges stays 0 here: the state store counts the
// changes of a route's node (route_target_changes_total), the connection
// path does not see them. app fills the field in what it hands to the admin
// endpoint, from the recorder it wraps (design E69); proxy.ListenerStatuses
// leaves it 0.
func (h *Handler) ListenerStatuses() []model.ListenerStatus {
	tables := h.tables.Load()
	snap := h.snapshots.Snapshot()
	now := h.decisions.Now()
	all := tables.Tables()
	out := make([]model.ListenerStatus, 0, len(all))
	for _, t := range all {
		st := model.ListenerStatus{
			Name:       t.spec.Name,
			Bind:       t.spec.Bind,
			Protocol:   t.spec.Protocol,
			SourceMode: t.spec.SourceMode,
			Topology:   tables.settings.Topology,
			Open:       h.registry.Open(t.spec.Name),
			Routes:     make([]model.RouteStatus, 0, len(t.routes)),
		}
		for _, ref := range t.routes {
			outcome, _ := tables.decide(snap, ref, now)
			c := h.routeCount(ref.ID)
			st.Routes = append(st.Routes, model.RouteStatus{
				ID:      ref.ID,
				Outcome: outcome,
				Counters: model.RouteCounters{
					Connections: c.connections.Load(),
					Refused:     c.refused.Load(),
				},
			})
		}
		out = append(out, st)
	}
	return out
}
