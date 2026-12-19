package model

import (
	"sync/atomic"
	"time"
)

// Heartbeat is the liveness seam (design 8, 11): the round runner, the
// watchdog and each accept loop call Beat from their own loop, not from
// traffic, and /healthz fails when Last is stale beyond 10 * interval.
type Heartbeat interface {
	// Name says whose heartbeat it is, for /healthz and logs.
	Name() string
	// Beat records a tick of the loop.
	Beat()
	// Last returns the time of the last Beat, or the time of creation before
	// the first one, so that a loop that has just started is not stale.
	Last() time.Time
}

type heartbeat struct {
	name  string
	clock Clock
	last  atomic.Pointer[time.Time] // the clock's reading of the last beat
}

// NewHeartbeat returns a Heartbeat that reads the time from clock. It is safe
// for concurrent use.
func NewHeartbeat(name string, clock Clock) Heartbeat {
	h := &heartbeat{name: name, clock: clock}
	h.Beat()
	return h
}

func (h *heartbeat) Name() string { return h.name }

// Beat stores the clock's reading as it is, so that a real clock's monotonic
// reading survives and clock.Now().Sub(Last()) does not use wall time.
func (h *heartbeat) Beat() {
	now := h.clock.Now()
	h.last.Store(&now)
}

func (h *heartbeat) Last() time.Time { return *h.last.Load() }
