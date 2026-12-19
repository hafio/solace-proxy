// Package state is the state store and resolver of design 4.3 to 4.12: it
// turns the round results of the prober into node verdicts, site results,
// VPN results and route outcomes by the numbered rules of
// docs/plan/scenarios.md section 3 (R8, R10 to R15, R17 to R23, R26 to R30),
// and publishes them as an immutable model.Snapshot. The rules are pure
// functions over model types (sample.go, debounce.go, site.go, vpn.go,
// route.go, slots.go, checks.go); the Store (store.go) applies them round by
// round and is the only writer of node and VPN state (E37). It imports only
// internal/model (design 11).
package state

import (
	"strings"

	"github.com/hafio/solace-proxy/internal/model"
)

// OwnActivity returns the activity text of the node's own-role virtual
// router: the primary one for the role Primary, the backup one for Backup
// (F-H8). ok is false when the role is neither, which makes the node an X
// (R8, R11). Role and activity text are trimmed of surrounding whitespace
// and compared exactly and case-sensitively (E26).
func OwnActivity(p1 model.P1Outcome) (activity model.Activity, ok bool) {
	switch model.RoleFromText(strings.TrimSpace(p1.Role)) {
	case model.RolePrimary:
		return model.Activity(strings.TrimSpace(p1.PrimaryActivity)), true
	case model.RoleBackup:
		return model.Activity(strings.TrimSpace(p1.BackupActivity)), true
	default:
		return "", false
	}
}

// SampleOf maps a node's P1 outcome to its sample for the round (R8, first
// match; design 4.3). The P2a outcome never changes the sample. A one-node
// site is read like any node (R12): a standalone broker reports Primary with
// the primary virtual router Local Active and samples A.
func SampleOf(p1 model.P1Outcome) model.NodeSample {
	// R8 row 4: no answer -- pending (R3), a failure (R5) or no attempt (R6)
	// -- is U, with the failure class, pending or backoff as its detail.
	if p1.Result != model.ResultOK {
		return model.NodeSample{Sample: model.SampleU, Detail: p1.Result}
	}
	activity, ok := OwnActivity(p1)
	if !ok {
		// R8 row 1: answered, role not Primary or Backup (R11).
		return model.NodeSample{Sample: model.SampleX}
	}
	if activity == model.ActivityLocalActive {
		// R8 row 2: answered, own-role virtual router Local Active.
		return model.NodeSample{Sample: model.SampleA}
	}
	// R8 row 3: answered, another activity.
	return model.NodeSample{Sample: model.SampleN}
}

// FailedSample is the sample of a node in a round that carries no result for
// it: a watchdog round (R28, O5 item 28) or a real round without an entry
// for the node. It is a failed U, not pending: it resets a rise run and
// counts toward a fall run. Its detail is empty, since no request gave a
// class.
func FailedSample() model.NodeSample {
	return model.NodeSample{Sample: model.SampleU}
}

// IsPending reports whether the sample is the U of a request still running
// (R3). A pending sample neither gives a latest A nor takes it away
// (scenarios.md 3.1), extends a fall run and does not break a rise run (R10).
func IsPending(s model.NodeSample) bool {
	return s.Sample == model.SampleU && s.Detail == model.ResultPending
}

// IsAnswer reports whether the sample is an answer: A, N or X. Failures,
// pending and rounds without an attempt are not (R30 point 5, E45).
func IsAnswer(s model.NodeSample) bool {
	return s.Sample == model.SampleA || s.Sample == model.SampleN || s.Sample == model.SampleX
}
