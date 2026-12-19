package model

import "time"

// NodeResult is one node's part of a round (design 4.2, 4.10): the P1
// outcome and, in dr mode, the P2a outcome, with the node's cached addresses
// and auth backoff deadline, which the prober owns.
type NodeResult struct {
	Node      NodeID
	Addresses Addresses
	P1        P1Outcome
	HasP2a    bool // true in dr mode
	P2a       P2aOutcome
	// BackoffUntil is the auth backoff deadline (R6); zero when no backoff is
	// in force.
	BackoffUntil time.Time
}

// RoundResult is what the prober hands the state store once per round
// (design 4.2): the round number, the tick time and, per node, the P1 and
// P2a outcomes. A synthetic result is the watchdog's mark of an overdue
// round (R28): it carries the number and tick of the round it marks and no
// node results, and the store applies it as a failed U for every node
// (design 4.2).
type RoundResult struct {
	Number    uint64
	Tick      time.Time
	Synthetic bool
	Nodes     []NodeResult
}

// Node returns the result of one node; ok is false when the round holds none
// for it.
func (r RoundResult) Node(id NodeID) (NodeResult, bool) {
	for _, n := range r.Nodes {
		if n.Node == id {
			return n, true
		}
	}
	return NodeResult{}, false
}
