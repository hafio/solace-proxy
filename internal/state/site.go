package state

import (
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// NodeFacts is what R13 to R15 and R30 read of one node of a site.
type NodeFacts struct {
	Name    model.NodeName
	Verdict model.Verdict
	// LatestA is true when the node's latest sample that is not pending is A
	// (scenarios.md 3.1). ACTIVE without it is a suspect.
	LatestA bool
	// Sample is the node's sample of the round. It is the zero value in a
	// reload's re-evaluation, which has no samples of its own (R27, E48).
	Sample model.NodeSample
	// Claims is the kept claim of R30 point 5 (see Claims).
	Claims bool
	// HoldStart is the tick of the round in which the node, then the site's
	// previous target, left ACTIVE to UNKNOWN, while the hold of R14 that
	// started there has not ended; zero otherwise. The hold belongs to the
	// target: no other node has one (R14, E62).
	HoldStart time.Time
}

// Claims reports whether a node claims activity at tick (R30 point 5, E45):
// its latest answer (A, N or X; failures, pending and rounds without an
// attempt are passed over) is A and its claim end is after the tick,
// whatever its verdict. The claim counts only in an unbroken run of conflict
// rounds; ResolveSite applies that.
func Claims(latestAnswer model.Sample, claimEnd, tick time.Time) bool {
	return latestAnswer == model.SampleA && claimEnd.After(tick)
}

// KeepFor is fall * interval + hold: how long after its tick an A keeps a
// claim (R30 point 5) and a current round keeps its readings (R29); 21 s at
// defaults.
func KeepFor(fall int, interval, hold time.Duration) time.Duration {
	return time.Duration(fall)*interval + hold
}

// LowerEnd is the reload rule shared by a claim end and the end of a kept
// reading (R27, R29, R30 point 6, E38, E45): the end is lowered to its base
// tick plus the new fall * interval + hold when that is earlier, and never
// raised.
func LowerEnd(end, base time.Time, keep time.Duration) time.Time {
	if lowered := base.Add(keep); lowered.Before(end) {
		return lowered
	}
	return end
}

// SiteInput is everything R13 needs to compute the result of one site.
type SiteInput struct {
	// Nodes are the site's one or two nodes, in config order.
	Nodes []NodeFacts
	// Tick is the tick of the round being applied; every deadline is judged
	// against it (E35). In a reload's re-evaluation it is the tick of the
	// round the snapshot rests on (design 7).
	Tick time.Time
	Hold time.Duration
	Fall int
	// Previous is the previous target of rules 4 and 5 (E33); empty when none.
	Previous model.NodeName
	// Last is the site result published last, a reload's re-evaluation
	// included; HasLast is false before the first publication.
	Last    model.SiteResult
	HasLast bool
	// InRun is true when the site's last published round was a conflict
	// round (R30 point 5); a reload's re-evaluation is not a round.
	InRun bool
	// WasInconclusive is true when the last published round was inconclusive;
	// Running are the nodes whose answer was then running (E48).
	WasInconclusive bool
	Running         []model.NodeName
	Episode         model.SiteEpisode
	// Settled is the mark of R30 point 2 before the round (H41, E64): the
	// pair was seen settled in the present run of dial results (see
	// NextSettled).
	Settled bool
	// Reeval marks a reload's re-evaluation of a site whose inputs changed
	// (R27, R30 point 6): not a round.
	Reeval bool
}

// SiteOutcome is the result of ResolveSite with the state the round leaves.
type SiteOutcome struct {
	Result model.SiteResult
	// Rule is the rule of R13 that matched, 1 to 5.
	Rule int
	// Conflict is true in an HA conflict round (R13 rule 1), held or refused.
	Conflict bool
	// Inconclusive and Running are the mark the round leaves (E48).
	Inconclusive bool
	Running      []model.NodeName
	// Standby is the standby node (R15); empty when none.
	Standby  model.NodeName
	Previous model.NodeName
	InRun    bool
	Episode  model.SiteEpisode
	// Settled is the mark of R30 point 2 that the result leaves (E64).
	Settled bool
	// Opened, Returned and Closed are the episode events of the round (R30
	// points 1 and 8).
	Opened   bool
	Returned bool
	Closed   bool
	// NotSettled is true when the round opens the episode or brings the
	// conflict back with nothing held although the result published last
	// was a dial: the pair was not seen settled (R30 points 2 and 8, E64).
	NotSettled bool
}

const (
	rule1None = iota
	rule1Conflict
	rule1Inconclusive
)

// rule1 is the test of R13 rule 1 and reports a conflict round, an
// inconclusive round, or neither.
func rule1(in SiteInput) int {
	if len(in.Nodes) != 2 {
		// A one-node site has no second node to conflict with (R12).
		return rule1None
	}
	a, b := in.Nodes[0], in.Nodes[1]
	// R13 rule 1, second test: in an unbroken run of conflict rounds, two
	// nodes that claim activity (R30 point 5).
	claimed := in.InRun && a.Claims && b.Claims
	both := a.Verdict == model.VerdictActive && a.LatestA &&
		b.Verdict == model.VerdictActive && b.LatestA
	if !both {
		if claimed {
			return rule1Conflict
		}
		return rule1None
	}
	// R13 rule 1, the standard test: two nodes ACTIVE, each with a latest A,
	// on fresh answers (3.1, H38, E48): both samples of the round are A ...
	fresh := a.Sample.Sample == model.SampleA && b.Sample.Sample == model.SampleA
	if !fresh && in.WasInconclusive && len(in.Running) == 1 {
		// ... or, in the round after an inconclusive round, the node whose
		// answer was then running answered A and the other, which answered A
		// then, is now pending (O5 item 38 b).
		p, q := a, b
		if in.Running[0] == b.Name {
			p, q = b, a
		}
		fresh = p.Sample.Sample == model.SampleA && IsPending(q.Sample)
	}
	if fresh || claimed {
		return rule1Conflict
	}
	// Two nodes ACTIVE, each with a latest A, without fresh answers: an
	// inconclusive round. The rule text says "outside a run"; inside a run
	// both nodes claim (an ACTIVE node with a latest A is inside its claim
	// end), except when a reload has just lowered a claim end, and then no
	// other rule of R13 matches two such nodes, so that round is read as
	// inconclusive too.
	return rule1Inconclusive
}

// freshAnswerer is the node that an inconclusive round resolves (R13 rule 1,
// H40, E62): outside a run of conflict rounds, the one node that answered A
// in the round while the other's answer is still running. The brokers elect
// one active node between them, so an A is positive confirmation and wins
// over an answer that has not come. ok is false when no node answered A --
// both answers are running, or a reload's re-evaluation, which has no
// samples -- and inside a run, where only two claims decide and the round a
// lowered claim end leaves inconclusive changes nothing.
func freshAnswerer(in SiteInput) (model.NodeName, bool) {
	if in.InRun {
		return "", false
	}
	a, b := in.Nodes[0], in.Nodes[1]
	switch {
	case a.Sample.Sample == model.SampleA && IsPending(b.Sample):
		return a.Name, true
	case b.Sample.Sample == model.SampleA && IsPending(a.Sample):
		return b.Name, true
	}
	return "", false
}

// heldNode is the held target of R30 point 2: the node of the result
// published last before the conflict, if that result was a dial and the pair
// was seen settled in the run of dial results that it ends (H41, E64).
// notSettled is true when only the mark is missing.
func heldNode(in SiteInput) (node model.NodeName, notSettled bool) {
	if !in.HasLast {
		return "", false
	}
	n, dial := in.Last.ResolvedNode()
	if dial && !in.Settled {
		return "", true
	}
	return n, false
}

// NextSettled is the mark of R30 point 2 after a site result (H41, E64): the
// pair was seen settled in the present run of dial results. The run begins
// with the first Resolved after a start, after a change of the site's nodes
// or of their identity, or after an Unresolved result, and an Unresolved
// result of any reason ends it and clears the mark. A round of the run sets
// the mark when its result is a dial, Resolved or Held, and another node of
// the site answered N in that round: the proxy has seen one node serve
// beside a node that said it does not. The mark belongs to the pair, not to
// a node: it stays through Held results and through a change of the target
// inside the run. nodes are the facts of the round; a reload's
// re-evaluation passes none, and a watchdog round has no answer, so neither
// sets the mark.
func NextSettled(settled bool, r model.SiteResult, nodes []NodeFacts) bool {
	node, dial := r.ResolvedNode()
	if !dial {
		return false
	}
	for _, n := range nodes {
		if n.Name != node && n.Sample.Sample == model.SampleN {
			return true
		}
	}
	return settled
}

// episodeConflict records a conflict round in an episode (R30 point 1): it
// opens the episode at the tick when none is open, with the deadline tick +
// hold, and an open episode keeps its deadline.
func episodeConflict(e model.Episode, tick time.Time, hold time.Duration) (model.Episode, bool) {
	opened := !e.Open
	if opened {
		e = model.Episode{Open: true, Opened: tick, Deadline: tick.Add(hold)}
	}
	e.LastConflict = tick
	e.RoundsSince = 0
	return e, opened
}

// episodeQuiet records a published round without the conflict (R30 point 1,
// E41): the episode closes in the first such round whose tick is at least
// hold after its last conflict round, once at least fall rounds without the
// conflict were published. An inconclusive round counts but never closes
// (mayClose false, O5 item 38 a).
func episodeQuiet(e model.Episode, tick time.Time, hold time.Duration, fall int, mayClose bool) (model.Episode, bool) {
	if !e.Open {
		return e, false
	}
	e.RoundsSince++
	if mayClose && e.RoundsSince >= fall && !tick.Before(e.LastConflict.Add(hold)) {
		return model.Episode{}, true
	}
	return e, false
}

// ShortenDeadline applies a reload to an open episode (R27, R30 point 6,
// E44): the deadline is the earlier of the current one and the opening tick
// plus the new hold; it is never lengthened and a deadline that has passed
// stays passed.
func ShortenDeadline(e model.Episode, hold time.Duration) model.Episode {
	if !e.Open {
		return e
	}
	if d := e.Opened.Add(hold); d.Before(e.Deadline) {
		e.Deadline = d
	}
	return e
}

// ResolveSite computes the site result by R13, first match over its five
// rules, with the hold of R14, the conflict hold of R30 and the standby node
// of R15.
func ResolveSite(in SiteInput) SiteOutcome {
	out := SiteOutcome{
		Previous:     in.Previous,
		InRun:        in.InRun,
		Inconclusive: in.WasInconclusive,
		Running:      in.Running,
		Episode:      in.Episode,
	}
	switch rule1(in) {
	case rule1Conflict:
		out.Rule, out.Conflict = 1, true
		ep := in.Episode
		if in.Reeval {
			// R30 point 6, E44: a re-evaluation that computes the site again
			// and meets a conflict refuses it at once, whether or not an
			// episode is open, and an open episode keeps no held target until
			// a return sets one. It is not a round: the run and the episode's
			// ticks stay as the last round left them.
			ep.HeldNode = ""
		} else {
			var opened bool
			ep.Episode, opened = episodeConflict(ep.Episode, in.Tick, in.Hold)
			switch {
			case opened:
				// R30 point 2: the target of the result published last before the
				// run, if it was a dial and the pair was seen settled (E64).
				ep.HeldNode, out.NotSettled = heldNode(in)
				out.Opened = true
			case !in.InRun:
				// R30 point 2, O5 item 30: a conflict that returns while the
				// episode is open holds the side of the result published last
				// before it returned, on the same two conditions, and keeps
				// the episode's deadline.
				ep.HeldNode, out.NotSettled = heldNode(in)
				out.Returned = true
			}
			out.InRun = true
			out.Inconclusive, out.Running = false, nil
		}
		out.Episode = ep
		if ep.HeldNode != "" && in.Settled && in.Tick.Before(ep.Deadline) {
			// R30 point 3: held; `until` is the episode's deadline, never
			// bounded by the hold of R14 (R13 rule 1, E35). The hold needs the
			// mark in every conflict round: a conflict round without it is
			// never a dial (E64).
			out.Result = model.HeldResult(ep.HeldNode, ep.Deadline, model.ReasonHAConflict)
		} else {
			out.Result = model.UnresolvedResult(model.ReasonHAConflict)
		}
	case rule1Inconclusive:
		// R13 rule 1, E48: not a conflict round. The site result published
		// last stands, deadlines included ...
		out.Rule = 1
		out.Result = model.UnresolvedResult(model.ReasonSignalLost)
		if in.HasLast {
			out.Result = in.Last
		}
		if n, ok := freshAnswerer(in); ok {
			// ... unless one node gave a fresh A beside a running answer: it
			// is resolved at once (H40, E62). The mark and the episode below
			// are those of any inconclusive round, so the round after applies
			// the out-of-step test as before (E48), and a conflict it
			// declares holds this node, the result published last before the
			// run (R30 point 2).
			out.Result = model.ResolvedResult(n)
		}
		if !in.Reeval {
			out.Inconclusive, out.Running = true, pendingNodes(in.Nodes)
			out.InRun = false
			// It counts as a round without the conflict but never closes an
			// episode: the close waits for the next round (R30 point 1).
			out.Episode.Episode, _ = episodeQuiet(in.Episode.Episode, in.Tick, in.Hold, in.Fall, false)
		}
	default:
		out.Rule, out.Result = rules2to5(in)
		if !in.Reeval {
			out.Inconclusive, out.Running = false, nil
			out.InRun = false
			out.Episode.Episode, out.Closed = episodeQuiet(in.Episode.Episode, in.Tick, in.Hold, in.Fall, true)
			if out.Closed {
				out.Episode = model.SiteEpisode{}
			}
		}
	}
	// E35: a Held whose until is at or before the tick is published as
	// Unresolved with the reason of its cause.
	if out.Result.Kind == model.SiteHeld && !out.Result.Until.After(in.Tick) {
		out.Result = model.UnresolvedResult(out.Result.Cause)
	}
	out.Previous = NextPrevious(in.Previous, out.Result)
	// A re-evaluation has no samples (NodeFacts.Sample), so it never sets the
	// mark.
	out.Settled = NextSettled(in.Settled, out.Result, in.Nodes)
	out.Standby = StandbyOf(out.Result, out.Conflict, in.Nodes)
	return out
}

// pendingNodes lists the nodes whose answer is still running in the round.
func pendingNodes(nodes []NodeFacts) []model.NodeName {
	var out []model.NodeName
	for _, n := range nodes {
		if IsPending(n.Sample) {
			out = append(out, n.Name)
		}
	}
	return out
}

// rules2to5 applies rules 2 to 5 of R13 and returns the rule that matched.
func rules2to5(in SiteInput) (int, model.SiteResult) {
	var actives, withA []NodeFacts
	for _, n := range in.Nodes {
		if n.Verdict != model.VerdictActive {
			continue
		}
		actives = append(actives, n)
		if n.LatestA {
			withA = append(withA, n)
		}
	}
	switch {
	case len(withA) == 1:
		// Rule 2: one node ACTIVE with a latest A. A second node ACTIVE
		// without one is a suspect on its way out and does not count (O5
		// item 6).
		return 2, model.ResolvedResult(withA[0].Name)
	case len(actives) == 1 && actives[0].Name == in.Previous:
		// Rule 3: one node ACTIVE without a latest A, a suspect, that is the
		// previous target: the fall tolerance (O5 item 5). A lone suspect
		// that is not the previous target is not dialled: it is passed over
		// and rule 5 decides (E62).
		return 3, model.ResolvedResult(actives[0].Name)
	case len(actives) >= 2:
		// Rule 4: two nodes ACTIVE, neither with a latest A: the previous
		// target if it is one of them (O5 item 6).
		for _, n := range actives {
			if n.Name == in.Previous {
				return 4, model.ResolvedResult(n.Name)
			}
		}
		return 4, model.UnresolvedResult(model.ReasonSignalLost)
	}
	// Rule 5: no node ACTIVE, or only a suspect that rule 3 passed over. Such
	// a suspect is ACTIVE, so the site is not none-active while it lasts.
	definite := true
	for _, n := range in.Nodes {
		if n.Name == in.Previous && n.Verdict == model.VerdictUnknown && HoldRuns(n.HoldStart, in.Hold, in.Tick) {
			// The previous target is UNKNOWN and its hold runs (R14).
			return 5, model.HeldResult(n.Name, n.HoldStart.Add(in.Hold), model.ReasonSignalLost)
		}
		if n.Verdict != model.VerdictNotActive && n.Verdict != model.VerdictExcluded {
			definite = false
		}
	}
	if definite {
		// Every node is NOT_ACTIVE or EXCLUDED: at once, no hold.
		return 5, model.UnresolvedResult(model.ReasonNoneActive)
	}
	return 5, model.UnresolvedResult(model.ReasonSignalLost)
}

// HoldRuns reports whether the hold of a silent target runs at tick (R14):
// it started at start, the tick of the round in which the target left ACTIVE
// to UNKNOWN, and ends at start + hold. With hold 0 it never runs (design
// 4.5). Only the site's previous target has a start (E62).
func HoldRuns(start time.Time, hold time.Duration, tick time.Time) bool {
	return !start.IsZero() && tick.Before(start.Add(hold))
}

// NextPrevious is the previous target after a result (E33): the node of the
// site's last Resolved result, kept through Held and through Unresolved
// results of any reason except ha-conflict, which clears it until the next
// Resolved (R30 point 5).
func NextPrevious(previous model.NodeName, r model.SiteResult) model.NodeName {
	switch {
	case r.Kind == model.SiteResolved:
		return r.Node
	case r.Kind == model.SiteUnresolved && r.Reason == model.ReasonHAConflict:
		return ""
	}
	return previous
}

// StandbyOf is the standby node of R15: the other node of the site,
// NOT_ACTIVE, while the site has a Resolved or Held node. UNKNOWN and
// EXCLUDED nodes are not standby (O5 item 9), a one-node site has none, and a
// site in an HA conflict round, held or refused, has none (R30 point 7).
func StandbyOf(r model.SiteResult, conflictRound bool, nodes []NodeFacts) model.NodeName {
	resolved, ok := r.ResolvedNode()
	if !ok || conflictRound {
		return ""
	}
	for _, n := range nodes {
		if n.Name != resolved && n.Verdict == model.VerdictNotActive {
			return n.Name
		}
	}
	return ""
}

// MateOf is the mate's view of R17 (design 4.5): what a node's P1 answer
// says about its mate. Known is true when the own-role virtual router reads
// Local Active or Mate Active; Active is true for Mate Active. It is shown
// and logged, never used for routing in v0.1.0 (O5 item 19). The router name
// is broker text: it reaches the log and /status through model.BrokerText.
func MateOf(p1 model.P1Outcome) model.MateView {
	v := model.MateView{RouterName: model.BrokerText(strings.TrimSpace(p1.MateRouterName))}
	activity, ok := OwnActivity(p1)
	if !ok {
		return v
	}
	switch activity {
	case model.ActivityMateActive:
		v.Known, v.Active = true, true
	case model.ActivityLocalActive:
		v.Known = true
	}
	return v
}
