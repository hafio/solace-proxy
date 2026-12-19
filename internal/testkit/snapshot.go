package testkit

import (
	"sync/atomic"

	"github.com/hafio/solace-proxy/internal/model"
)

// SnapshotHolder is a settable model.SnapshotSource for tests: it holds the
// current snapshot and a test replaces it with Set, as the state store does
// through its atomic pointer. It is safe for concurrent use.
type SnapshotHolder struct {
	p atomic.Pointer[model.Snapshot]
}

var _ model.SnapshotSource = (*SnapshotHolder)(nil)

// NewSnapshotHolder returns a holder with s as the current snapshot. A nil s
// starts the holder on an initial snapshot with no routes, because a
// SnapshotSource never returns nil.
func NewSnapshotHolder(s *model.Snapshot) *SnapshotHolder {
	h := &SnapshotHolder{}
	h.Set(s)
	return h
}

// Set makes s the current snapshot; nil means an initial snapshot with no
// routes.
func (h *SnapshotHolder) Set(s *model.Snapshot) {
	if s == nil {
		s = model.NewInitialSnapshot(nil)
	}
	h.p.Store(s)
}

// Snapshot returns the current snapshot.
func (h *SnapshotHolder) Snapshot() *model.Snapshot {
	return h.p.Load()
}
