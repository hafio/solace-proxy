package state

import (
	"strings"

	"github.com/hafio/solace-proxy/internal/model"
)

// The consistency checks of design 4.11 (R4, R18). They feed logs and
// metrics only; none of them changes a route.

// Judgement is what one check says in one round.
type Judgement int

const (
	// NotJudged: the round does not carry the answers the check needs; the
	// condition keeps its previous state (E23 for the absent-VPN condition;
	// the cross-checks follow the same rule, see CheckNode).
	NotJudged Judgement = iota
	// Holds: the round shows the condition.
	Holds
	// Clear: the round shows that the condition does not hold.
	Clear
)

// CheckNode is what the checks read of one node in one round. A check
// compares answers of the same round: a kept reading or an old P1 answer is
// not compared with a fresh one, so a slow or failing request neither raises
// nor ends a condition.
type CheckNode struct {
	Name model.NodeName
	// P1 is the node's P1 outcome of the round; P1Current is false when the
	// round carries none (a watchdog round).
	P1        model.P1Outcome
	P1Current bool
	Sample    model.NodeSample
	// Readings are the node's readings; P2aCurrent is true when its P2a
	// answered in the round.
	Readings   []model.Reading
	P2aCurrent bool
}

// answered reports whether the node's P1 answered in the round.
func (n CheckNode) answered() bool {
	return n.P1Current && n.P1.Result == model.ResultOK
}

// JudgeSameRole is the check same-role (R18, SC27): two nodes of a site
// report the same active-standby-role, so two configured nodes answer as one
// broker. It needs both P1 answers of the round.
func JudgeSameRole(nodes []CheckNode) Judgement {
	if len(nodes) != 2 {
		return Clear
	}
	if !nodes[0].answered() || !nodes[1].answered() {
		return NotJudged
	}
	a, b := strings.TrimSpace(nodes[0].P1.Role), strings.TrimSpace(nodes[1].P1.Role)
	if a != "" && a == b {
		return Holds
	}
	return Clear
}

// JudgeActiveVPNNotUp is the check active-vpn-not-up (scenarios.md 2.4, E25):
// the site's resolved node reads Local Active and the VPN reads not-up; a
// Standby reading does not count. resolved is nil when the site has no
// resolved node.
func JudgeActiveVPNNotUp(resolved *CheckNode, vpn model.VPNName) Judgement {
	if resolved == nil {
		return Clear
	}
	if !resolved.answered() || !resolved.P2aCurrent {
		return NotJudged
	}
	r, ok := FindReading(resolved.Readings, vpn)
	if ok && resolved.Sample.Sample == model.SampleA && r.Value == model.ValueNotUp {
		return Holds
	}
	return Clear
}

// JudgeInactiveVPNUp is the check inactive-vpn-up (scenarios.md 2.4): a node
// that does not read Local Active reads the VPN Up or Standby. It holds as
// soon as one node of the round shows it and is clear only when every node
// answered and none shows it.
func JudgeInactiveVPNUp(nodes []CheckNode, vpn model.VPNName) Judgement {
	j := Clear
	for _, n := range nodes {
		if !n.answered() || !n.P2aCurrent {
			j = NotJudged
			continue
		}
		r, ok := FindReading(n.Readings, vpn)
		if ok && n.Sample.Sample == model.SampleN &&
			(r.Value == model.ValueUp || r.Value == model.ValueStandby) {
			return Holds
		}
	}
	return j
}

// JudgeSiteTwoNodesUp is the check site-two-nodes-up (scenarios.md 2.4): two
// nodes of one site read the VPN Up. It needs both VPN lists of the round.
func JudgeSiteTwoNodesUp(nodes []CheckNode, vpn model.VPNName) Judgement {
	if len(nodes) != 2 {
		return Clear
	}
	ups := 0
	for _, n := range nodes {
		if !n.P2aCurrent {
			return NotJudged
		}
		if r, ok := FindReading(n.Readings, vpn); ok && r.Value == model.ValueUp {
			ups++
		}
	}
	if ups == 2 {
		return Holds
	}
	return Clear
}

// JudgeAbsent is the absent-VPN condition (R4, SC60, E23): the VPN is absent
// from the complete replies of every site it is read at. resolved holds, per
// such site (both sites, or the pinned site of a pinned VPN), the site's
// resolved node, nil when it has none. The condition is judged only in a
// round in which every one of them gave a complete VPN list; a malformed
// entry is not an absence, and neither is a VPN that a list was not asked
// about (R27).
func JudgeAbsent(resolved []*CheckNode, vpn model.VPNName) Judgement {
	if len(resolved) == 0 {
		return NotJudged
	}
	absent := true
	for _, n := range resolved {
		if n == nil || !n.P2aCurrent {
			return NotJudged
		}
		if r, ok := FindReading(n.Readings, vpn); !ok || r.Kind != model.ReadingAbsent {
			absent = false
		}
	}
	if absent {
		return Holds
	}
	return Clear
}

// StepCheck advances the state of one check by one round's judgement: a
// condition that holds counts its rounds in a row; one that is clear ends
// and forgets its ERROR; a round that does not judge it changes nothing.
func StepCheck(c model.CheckView, j Judgement) model.CheckView {
	switch j {
	case Holds:
		c.InForce = true
		c.Rounds++
	case Clear:
		c.InForce = false
		c.Rounds = 0
		c.ErrorLogged = false
	}
	return c
}

// Escalates reports whether a check becomes an ERROR after `fall` rounds in a
// row (R18, O5 item 15): the real contradictions do; active-vpn-not-up never
// does, because the route's reason vpn-not-up already reports it (E25).
func Escalates(c model.CrossCheck) bool {
	return c == model.CheckInactiveVPNUp || c == model.CheckSiteTwoNodesUp
}

// OutageOf is the SEMP outage condition (R18, design 4.11): it is in force
// when the latest P1 result that is not pending is a failure or backoff on
// every node. latest holds that result per node, empty for a node that has
// none yet: new, or its identity changed by a reload. Such a node keeps an
// outage from starting but does not end one, since only an answer does. The
// classes are those at the start of the outage.
func OutageOf(prev model.SempOutage, latest []model.NodeClass) model.SempOutage {
	if len(latest) == 0 {
		return model.SempOutage{}
	}
	for _, n := range latest {
		if prev.InForce && n.Class == "" {
			continue
		}
		if !n.Class.IsFailure() && n.Class != model.ResultBackoff {
			return model.SempOutage{}
		}
	}
	if prev.InForce {
		return prev
	}
	return model.SempOutage{InForce: true, Classes: append([]model.NodeClass(nil), latest...)}
}
