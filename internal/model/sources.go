package model

import "time"

// The sources below are small read-only seams that app implements or wires,
// so that proxy, admin and the probe watchdog need no package of their own
// beyond model (design 11).

// SnapshotSource gives the current snapshot: the connection path, the admin
// endpoint and the probe watchdog all read it (design 4.9). It never returns
// nil; before the first round it is the initial snapshot.
type SnapshotSource interface {
	Snapshot() *Snapshot
}

// HeartbeatSource lists the heartbeats that /healthz watches now (design 8).
// The list changes at a reload: a removed listener's heartbeat leaves it and
// an added listener's joins it.
type HeartbeatSource interface {
	Heartbeats() []Heartbeat
}

// Readiness is the set of facts behind /readyz (design 8): listeners bound,
// warm-up complete, not draining. It does not depend on any route being
// resolved.
type Readiness struct {
	// ListenersBound is true once every listener is bound.
	ListenersBound bool
	// WarmingUp is true during warm-up (R26); it comes from the snapshot
	// (Snapshot.WarmingUp), the other two facts from app.
	WarmingUp bool
	// Draining is true once shutdown has started.
	Draining bool
}

// Ready reports whether /readyz answers 200.
func (r Readiness) Ready() bool {
	return r.ListenersBound && !r.WarmingUp && !r.Draining
}

// ReadinessSource gives the current readiness facts.
type ReadinessSource interface {
	Readiness() Readiness
}

// ReloadStatus is the last reload as /status shows it (design 7, 9): its
// result, and when it ended. A rejected reload "shows in /status" (design 7);
// its error list goes to the log only, since the list can name credential
// file paths, which /status never shows (design 9).
type ReloadStatus struct {
	Result ReloadResult
	// At is the time the reload ended. The zero time means no reload has run
	// since start; Result is then empty.
	At time.Time
	// ConfigHash is config.Hash of the config file that the reload read
	// (the rejected file, for a rejected reload): the bytes of the config
	// file only, never the watcher's digest and never a content (E67). Empty
	// when no reload has run, and when the file could not be read or did not
	// parse (it may hold a pasted secret).
	ConfigHash string
}

// StatusHeader is the top of /status (design 9): version, instance, mode,
// group, readiness and warm-up, config hash and last reload result. The last
// round, the semp-outage flag and everything below them come from the
// snapshot.
type StatusHeader struct {
	// Build is the version and commit (design 11).
	Build BuildInfo
	// Instance is the host name the process read from its runtime at start
	// (design 3, 9).
	Instance string
	Mode     Mode
	// Group is the `group` label.
	Group     string
	Readiness Readiness
	// ConfigHash is config.Hash of the config in force: SHA-256 over the bytes
	// of the config file only, in hex (E67). It is not the reload watcher's
	// hash, which also covers the credential and CA files (design 7) and must
	// never be shown: /status and the startup summary print this value.
	ConfigHash string
	Reload     ReloadStatus
}

// StatusSource gives the current /status header.
type StatusSource interface {
	StatusHeader() StatusHeader
}
