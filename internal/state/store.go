package state

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// The fixed log messages of the store (design 9: fixed message texts, facts
// as attributes).
const (
	MsgVerdict        = "node verdict changed"
	MsgExcluded       = "not a messaging node; remove it from the config"
	MsgMate           = "mate view changed"
	MsgKeptStart      = "kept readings started"
	MsgKeptEnd        = "kept readings ended"
	MsgSiteResult     = "site result changed"
	MsgHoldStart      = "hold started"
	MsgHoldEnd        = "hold ended"
	MsgConflict       = "conflict declared"
	MsgConflictReturn = "conflict returned"
	MsgConflictRefuse = "conflict hold is over: new connections are refused"
	MsgEpisodeClosed  = "conflict episode closed"
	MsgVPNValue       = "vpn value changed"
	MsgVPNResult      = "vpn result changed"
	MsgRouteTarget    = "route target changed"
	MsgOutage         = "semp-outage"
	MsgOutageEnd      = "semp-outage ended"
	MsgSameRole       = "two configured nodes answer as one broker"
	MsgCrossCheck     = "cross-check"
	MsgCrossCheckLast = "cross-check contradiction lasts"
	MsgCrossCheckEnd  = "cross-check ended"
	MsgVPNAbsent      = "VPN is not in the reply of any node; check the SEMP user's access (U4, U8) and the VPN name"
	MsgVPNAbsentEnd   = "VPN is in a reply again"

	// HeldNone is what a conflict ERROR says when nothing is held (E43), and
	// HeldNotSettled when nothing is held although a target was served,
	// because the pair was not seen settled (R30 point 2, E64).
	HeldNone       = "none: refused at once"
	HeldNotSettled = "none: refused at once, the pair was not seen as active and standby"
)

// Settings is what the store needs of the configuration (design 11: plain
// model structs, mapped by app). Sites are the sites of Nodes, in the order
// of their first node. The route table is model.RouteIDs(Listeners).
type Settings struct {
	Mode       model.Mode
	Nodes      []model.NodeSpec
	VPNs       []model.VPNSpec // dr mode
	Listeners  []model.ListenerSpec
	Probes     model.ProbeSpec      // interval, rise, fall
	Resolution model.ResolutionSpec // hold
}

// Deps are the dependencies of the store (design 11: factories take their
// dependencies; no package-level state).
type Deps struct {
	Clock    model.Clock
	Recorder model.Recorder
	Logger   *slog.Logger
	Limiter  model.LogLimiter
	Settings Settings
}

// siteNames lists the sites of the nodes, in the order of their first node.
func siteNames(nodes []model.NodeSpec) []model.SiteName {
	var out []model.SiteName
	for _, n := range nodes {
		if !slices.Contains(out, n.Site) {
			out = append(out, n.Site)
		}
	}
	return out
}

// Validate checks the settings for what the store needs to run (design 2).
// A systemic misconfiguration fails loudly at setup; config validates the
// same and more at load.
func (set Settings) Validate() error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	p := set.Probes
	if p.Interval <= 0 || p.Rise < 1 || p.Fall < 1 {
		bad("probes: interval %s, rise %d, fall %d: interval must be positive, rise and fall at least 1; fix the probes block", p.Interval, p.Rise, p.Fall)
	}
	if set.Resolution.Hold < 0 {
		bad("resolution.hold %s is negative; use 0s to turn the hold off", set.Resolution.Hold)
	}
	sites := siteNames(set.Nodes)
	switch set.Mode {
	case model.ModeHA:
		if len(sites) != 1 {
			bad("mode ha needs exactly 1 site, the nodes name %d; put both nodes in one site or use mode dr", len(sites))
		}
	case model.ModeDR:
		if len(sites) != 2 {
			bad("mode dr needs exactly 2 sites, the nodes name %d; name the nodes of both sites", len(sites))
		}
	default:
		bad("mode %q is not ha or dr; set the group mode", string(set.Mode))
	}
	seen := map[model.NodeID]bool{}
	count := map[model.SiteName]int{}
	for _, n := range set.Nodes {
		id := n.ID()
		if n.Site == "" || n.Name == "" {
			bad("node %q has an empty site or name; name both", id.String())
		}
		if seen[id] {
			bad("node %q is configured twice; node names are unique within a site", id.String())
		}
		seen[id] = true
		if count[n.Site]++; count[n.Site] == 3 {
			bad("site %q has more than 2 nodes; a site is 1 or 2 nodes and the monitor node is never configured", string(n.Site))
		}
	}
	vpns := map[model.VPNName]bool{}
	for _, v := range set.VPNs {
		if v.Name == "" || vpns[v.Name] {
			bad("VPN %q is empty or configured twice; VPN names are unique", string(v.Name))
		}
		vpns[v.Name] = true
		if v.PinnedSite != "" && !slices.Contains(sites, v.PinnedSite) {
			bad("VPN %q: pinned_site %q is not a site of the group; name a declared site", string(v.Name), string(v.PinnedSite))
		}
	}
	ids := model.RouteIDs(set.Listeners)
	routes := map[model.RouteID]bool{}
	for i, r := range model.RouteSpecs(set.Listeners) {
		id := ids[i]
		if routes[id] {
			bad("route %q is configured twice; route names are unique within a listener", id.String())
		}
		routes[id] = true
		t := r.Selection().Target
		if t.Node != model.SelectorActive && t.Node != model.SelectorStandby {
			bad("route %q: target node %q is not active or standby", id.String(), string(t.Node))
		}
		switch {
		case t.NamesSite():
			if !slices.Contains(sites, model.SiteName(t.Site)) {
				bad("route %q: target site %q is not active, standby or a site of the group", id.String(), t.Site)
			}
		case set.Mode == model.ModeDR && !vpns[r.VPN]:
			bad("route %q: VPN %q is not configured; a route that selects a site role needs a configured VPN", id.String(), string(r.VPN))
		}
	}
	return errors.Join(errs...)
}

// nodeState is the state the store keeps per node (design 4.4, 4.10).
type nodeState struct {
	spec             model.NodeSpec
	deb              Debounce
	sample           model.NodeSample
	latestSettled    model.Sample // the latest sample that is not pending
	lastA            time.Time
	latestAnswer     model.Sample // A, N or X (E45)
	latestAnswerTick time.Time
	claimEnd         time.Time
	leftActive       time.Time // tick of the verdict that left ACTIVE
	holdStart        time.Time // set on the site's previous target while its hold of R14 runs
	backoffUntil     time.Time
	mate             model.MateView
	p1               model.P1Outcome
	p1Current        bool
	latestP1         model.ProbeResult // the latest P1 result that is not pending (4.11)
	hasP2a           bool
	p2a              model.P2aOutcome
	p2aCurrent       bool
	readings         []model.Reading
	addresses        model.Addresses
	kept             bool // the readings are kept and in force (for the INFO lines)
	wasResolved      bool // the site's resolved node, until its kept readings ended (R29)
}

// siteState is the state the store keeps per site (design 4.5, 4.10).
type siteState struct {
	name  model.SiteName
	nodes []*nodeState
	// result is the result the last round left, or the one a reload's
	// re-evaluation gave; published is the result published last.
	result       model.SiteResult
	published    model.SiteResult
	hasPublished bool
	standby      model.NodeName
	previous     model.NodeName
	inRun        bool
	inconclusive bool
	running      []model.NodeName
	episode      model.SiteEpisode
	settled      bool // the pair was seen settled in the run of dial results (R30 point 2, E64)
	warned       bool // the WARN of the episode was logged (E43)
}

// vpnState is the state the store keeps per VPN (design 4.6, 4.10).
type vpnState struct {
	spec         model.VPNSpec
	result       model.VPNResult
	published    model.VPNResult
	hasPublished bool
	values       []model.VPNSiteValue
	slots        [model.SlotCount]model.RouteOutcome
	inRun        bool
	episode      model.VPNEpisode
	settled      bool // seen settled in the run of dial results (R30 point 2, E64)
	warned       bool
	absent       bool
	// added is true for a VPN added by a reload until the next round is
	// published (R27, R23 row 1).
	added bool
	// restsOn is, per site, the resolved node the result was computed
	// against, and haConflict whether that site was in an HA conflict: the
	// inputs a reload compares (R30 point 6).
	restsOn    map[model.SiteName]model.NodeName
	haConflict map[model.SiteName]bool
}

// routeState is one entry of the route table.
type routeState struct {
	id      model.RouteID
	selects model.RouteSelection // what the route's settings select, for Snapshot.Decide (E52)
	sel     Selection
	outcome model.RouteOutcome
	target  model.NodeID // the node dialled by the outcome published last
}

type checkKey struct {
	check model.CrossCheck
	site  model.SiteName
	vpn   model.VPNName
}

// Store is the state store of design 4.9: it applies round results in order,
// keeps node, site and VPN state, and publishes an immutable snapshot after
// each round. It is the only writer of that state (E37); Apply and Reload
// are serialised by one mutex and Snapshot takes no lock.
type Store struct {
	clock model.Clock
	rec   model.Recorder
	log   *slog.Logger
	lim   model.LogLimiter

	mu      sync.Mutex
	set     Settings
	sites   []*siteState
	nodes   map[model.NodeID]*nodeState
	vpns    []*vpnState
	routes  []routeState
	checks  map[checkKey]model.CheckView
	outage  model.SempOutage
	round   model.Round
	applied bool // a round has been applied
	rounds  int  // published rounds, for warm-up (R26, E32)
	warm    bool // warming up

	snap atomic.Pointer[model.Snapshot]
}

var _ model.SnapshotSource = (*Store)(nil)

// New builds a store and publishes the initial snapshot, in which every
// route is Refuse(starting) and valid_until is not set (design 4.9, R26).
func New(d Deps) (*Store, error) {
	if d.Clock == nil || d.Recorder == nil || d.Logger == nil || d.Limiter == nil {
		return nil, errors.New("state: the store needs a clock, a recorder, a logger and a log limiter; pass all four in Deps")
	}
	if err := d.Settings.Validate(); err != nil {
		return nil, fmt.Errorf("state: the settings cannot be used: %w", err)
	}
	s := &Store{
		clock:  d.Clock,
		rec:    d.Recorder,
		log:    d.Logger.With("component", "state"),
		lim:    d.Limiter,
		nodes:  map[model.NodeID]*nodeState{},
		checks: map[checkKey]model.CheckView{},
		warm:   true,
	}
	s.install(d.Settings, time.Time{})
	s.snap.Store(model.NewInitialSnapshot(model.RouteIDs(s.set.Listeners)))
	return s, nil
}

// Snapshot returns the snapshot published last; never nil (design 4.9).
func (s *Store) Snapshot() *model.Snapshot { return s.snap.Load() }

func (s *Store) hold() time.Duration { return s.set.Resolution.Hold }

func (s *Store) keep() time.Duration {
	return KeepFor(s.set.Probes.Fall, s.set.Probes.Interval, s.hold())
}

// Apply applies one round result, real or synthetic, in the order of E35:
// the samples, the debounce of every node, the site results, the VPN values,
// the VPN results, the routes; every deadline is judged against the round's
// tick. It publishes the snapshot at once and reports whether the round was
// applied: a result for a round number at or below the last one applied is
// dropped, which covers a real result for a round the watchdog has already
// marked (E37).
func (s *Store) Apply(r model.RoundResult) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.applied && r.Number <= s.round.Number {
		return false
	}
	tick := r.Tick
	for _, site := range s.sites {
		for _, n := range site.nodes {
			s.applyNode(site, n, r, tick)
		}
	}
	for _, site := range s.sites {
		s.applySite(site, tick)
	}
	// R26, E32: warm-up counts published rounds, watchdog rounds included;
	// it ends with the round that is number max(rise, fall), and a reload
	// never re-enters it.
	s.rounds++
	if s.rounds >= max(s.set.Probes.Rise, s.set.Probes.Fall) {
		s.warm = false
	}
	for _, v := range s.vpns {
		// R27: this is the first round after the reload that added the VPN.
		v.added = false
		s.applyVPN(v, tick)
	}
	now := s.clock.Now()
	s.round = model.Round{
		Number:     r.Number,
		Tick:       tick,
		Synthetic:  r.Synthetic,
		Published:  now,
		ValidUntil: s.validUntil(now),
	}
	s.applied = true
	s.applyRoutes()
	s.applyChecks()
	s.publish()
	return true
}

// applyNode is steps 1 and 2 of E35 for one node: the sample (R8), the
// debounce (R10, R11), the claim (E45), the readings (R29) and the mate's
// view (R17).
func (s *Store) applyNode(site *siteState, n *nodeState, r model.RoundResult, tick time.Time) {
	prev := n.deb.Verdict
	// A watchdog round, and a real round without an entry for the node,
	// give a failed U (R28, O5 item 28); the VPN readings are not touched:
	// they stay kept (design 4.2). An entry that was asked of another identity
	// of the node is no entry: the round was closed with the probe set of
	// before a reload that this store has taken already, and the old address
	// says nothing about the node that is configured now (R27, E29).
	sample := FailedSample()
	n.p1Current, n.p2aCurrent = false, false
	if nr, ok := r.Node(n.spec.ID()); ok && nr.Spec == n.spec && !r.Synthetic {
		n.p1, n.p1Current = nr.P1, true
		n.addresses = nr.Addresses
		n.backoffUntil = nr.BackoffUntil
		sample = SampleOf(nr.P1)
		if nr.P1.Result != model.ResultPending {
			n.latestP1 = nr.P1.Result
		}
		if nr.P1.Result == model.ResultOK {
			if mate := MateOf(nr.P1); mate != n.mate {
				n.mate = mate
				s.log.Info(MsgMate, "site", string(site.name), "node", string(n.spec.Name),
					"mate_known", mate.Known, "mate_active", mate.Active, "mate_router_name", mate.RouterName)
			}
		}
		if nr.HasP2a {
			n.hasP2a, n.p2a = true, nr.P2a
			if nr.P2a.Result == model.ResultOK {
				// R29: the readings are current in a round in which the
				// node's P2a answered.
				n.readings = CurrentReadings(s.set.VPNs, nr.P2a, tick, s.keep())
				n.p2aCurrent = true
			}
		}
	}
	if !n.p2aCurrent {
		n.readings = KeptReadings(n.readings)
	}
	n.sample = sample
	n.deb = n.deb.Next(sample, s.set.Probes.Rise, s.set.Probes.Fall)
	if !IsPending(sample) {
		// 3.1: a pending round neither gives a latest A nor takes it away.
		n.latestSettled = sample.Sample
	}
	if IsAnswer(sample) {
		// E45: failures, pending and rounds without an attempt leave the
		// latest answer as it is.
		n.latestAnswer, n.latestAnswerTick = sample.Sample, tick
	}
	if sample.Sample == model.SampleA {
		// R30 point 6: the claim end is set at each A with the values in
		// force at that tick.
		n.lastA, n.claimEnd = tick, tick.Add(s.keep())
	}
	if prev == model.VerdictActive && n.deb.Verdict != model.VerdictActive {
		n.leftActive = tick
		if n.deb.Verdict == model.VerdictUnknown && n.spec.Name == site.previous {
			// R14: the hold starts when the target leaves ACTIVE to UNKNOWN,
			// counted from the tick of the round that carried that verdict.
			// The hold belongs to the target: a node that is not the site's
			// previous target then starts none (E62).
			n.holdStart = tick
		}
	}
	if n.deb.Verdict != model.VerdictUnknown {
		// R14: the hold ends when the target answers N or is confirmed
		// ACTIVE again.
		n.holdStart = time.Time{}
	}
	if n.deb.Verdict != prev {
		s.log.Info(MsgVerdict, "site", string(site.name), "node", string(n.spec.Name),
			"from", string(prev), "to", string(n.deb.Verdict), "sample", string(sample.Sample))
		if n.deb.Verdict == model.VerdictExcluded {
			// R11, SC14: the first X logs an ERROR with the role quoted.
			s.log.Error(MsgExcluded, "site", string(site.name), "node", string(n.spec.Name),
				"role", model.BrokerText(n.p1.Role))
		}
	}
	kept := false
	for _, rd := range n.readings {
		if !rd.Current && rd.KeptUntil.After(tick) {
			kept = true
		}
	}
	if kept != n.kept {
		n.kept = kept
		msg := MsgKeptEnd
		if kept {
			msg = MsgKeptStart
		}
		s.log.Info(msg, "site", string(site.name), "node", string(n.spec.Name))
	}
}

// nodeFacts is what R13 reads of a node at tick. A reload's re-evaluation
// has no samples (R27).
func nodeFacts(n *nodeState, tick time.Time, reeval bool) NodeFacts {
	f := NodeFacts{
		Name:      n.spec.Name,
		Verdict:   n.deb.Verdict,
		LatestA:   n.latestSettled == model.SampleA,
		Claims:    Claims(n.latestAnswer, n.claimEnd, tick),
		HoldStart: n.holdStart,
	}
	if !reeval {
		f.Sample = n.sample
	}
	return f
}

func (s *Store) siteInput(site *siteState, tick time.Time, reeval bool) SiteInput {
	in := SiteInput{
		Tick:            tick,
		Hold:            s.hold(),
		Fall:            s.set.Probes.Fall,
		Previous:        site.previous,
		Last:            site.published,
		HasLast:         site.hasPublished,
		InRun:           site.inRun,
		WasInconclusive: site.inconclusive,
		Running:         site.running,
		Episode:         site.episode,
		Settled:         site.settled,
		Reeval:          reeval,
	}
	for _, n := range site.nodes {
		in.Nodes = append(in.Nodes, nodeFacts(n, tick, reeval))
	}
	return in
}

// applySite is step 3 of E35 for one site: R13 with the holds of R14 and
// R30, the episode and its log lines (E43).
func (s *Store) applySite(site *siteState, tick time.Time) {
	out := ResolveSite(s.siteInput(site, tick, false))
	if out.Opened {
		site.warned = false
	}
	if out.Opened || out.Returned {
		s.logConflict(out.Returned, model.ReasonHAConflict, "site", string(site.name),
			string(out.Episode.HeldNode), out.NotSettled, out.Episode.Deadline)
	}
	if out.Conflict && out.Episode.HeldNode != "" && !tick.Before(out.Episode.Deadline) && !site.warned {
		// E43: one WARN per episode, in the first conflict round at or after
		// the deadline in which the episode has a held target.
		site.warned = true
		s.log.Warn(MsgConflictRefuse, "kind", string(model.ReasonHAConflict), "site", string(site.name),
			"held", string(out.Episode.HeldNode), "deadline", out.Episode.Deadline)
	}
	if out.Closed {
		site.warned = false
		s.log.Info(MsgEpisodeClosed, "kind", string(model.ReasonHAConflict), "site", string(site.name))
	}
	site.result = out.Result
	site.standby = out.Standby
	site.previous = out.Previous
	site.inRun = out.InRun
	site.inconclusive, site.running = out.Inconclusive, out.Running
	site.episode = out.Episode
	site.settled = out.Settled
	s.endHolds(site, tick)
	s.publishSite(site, out.Result)
	s.endKept(site, tick)
}

// endHolds forgets the hold starts of R14 that a site's result has ended, at
// the tick of a round or the commit of a reload. The hold belongs to the
// target (E62): only the site's previous target keeps a start, and only
// while its hold runs.
//
//   - The hold ends when another node of the site is confirmed ACTIVE, that
//     is ACTIVE with a latest A: R13 rule 2 resolves that node, which makes
//     it the previous target. A suspect is no confirmation: rule 3 passes it
//     over, rule 5 holds the silent target, and its hold goes on.
//   - While a run of conflict rounds holds the target, another node's being
//     ACTIVE does not end the hold: Held(ha-conflict) keeps the previous
//     target. An Unresolved(ha-conflict) clears it (E33), and no rule holds
//     a node that is not the previous target, so the start is forgotten.
//   - A hold that has run out is forgotten, so that a longer hold set by a
//     later reload applies to a running hold only (R27).
func (s *Store) endHolds(site *siteState, at time.Time) {
	for _, n := range site.nodes {
		if n.spec.Name != site.previous || !HoldRuns(n.holdStart, s.hold(), at) {
			n.holdStart = time.Time{}
		}
	}
}

// endKept is R29 for one site, after its result is published (design 4.6):
// the kept readings of a node end when it stops being the site's resolved
// node, so they are not in force again when it is the resolved node again.
// While the site is in an HA conflict its nodes keep their readings for R21
// rule 1, whether or not they are the resolved node (R30 point 9; the test is
// that of vpnInput), so the end waits for the first result outside the
// conflict. A reading that is current is never ended, and the readings of a
// node that was not the resolved node are left as they are. tick is the tick
// of the round the result rests on.
func (s *Store) endKept(site *siteState, tick time.Time) {
	resolved, ok := site.published.ResolvedNode()
	conflict := InHAConflict(site.published) && site.episode.Open
	for _, n := range site.nodes {
		switch {
		case ok && n.spec.Name == resolved:
			n.wasResolved = true
		case n.wasResolved && !conflict:
			n.wasResolved = false
			n.readings = EndKept(n.readings, tick)
			if n.kept {
				n.kept = false
				s.log.Info(MsgKeptEnd, "site", string(site.name), "node", string(n.spec.Name))
			}
		}
	}
}

// logConflict is the ERROR of E43 at the opening of an episode and at each
// return of the conflict within it: the site or VPN, the held target or
// "none: refused at once", and the deadline. notSettled says that nothing is
// held because the pair was not seen settled, and the line says so (E64).
func (s *Store) logConflict(returned bool, kind model.RefusalReason, scope, name, held string, notSettled bool, deadline time.Time) {
	msg := MsgConflict
	if returned {
		msg = MsgConflictReturn
	}
	switch {
	case notSettled:
		held = HeldNotSettled
	case held == "":
		held = HeldNone
	}
	s.log.Error(msg, "kind", string(kind), scope, name, "held", held, "deadline", deadline)
}

func sameSiteResult(a, b model.SiteResult) bool {
	return a.Kind == b.Kind && a.Node == b.Node && a.Cause == b.Cause &&
		a.Reason == b.Reason && a.Until.Equal(b.Until)
}

// publishSite records the site result that the snapshot will carry and logs
// its changes: the result, and the start and the end of a hold (design 9).
func (s *Store) publishSite(site *siteState, r model.SiteResult) {
	old := site.published
	if !site.hasPublished || !sameSiteResult(old, r) {
		s.log.Info(MsgSiteResult, "site", string(site.name), "result", string(r.Kind),
			"node", string(r.Node), "reason", string(r.Reason), "state", string(r.State()))
	}
	wasHeld := site.hasPublished && old.Kind == model.SiteHeld
	isHeld := r.Kind == model.SiteHeld
	switch {
	case isHeld && (!wasHeld || old.Node != r.Node || old.Cause != r.Cause):
		s.log.Info(MsgHoldStart, "site", string(site.name), "node", string(r.Node),
			"cause", string(r.Cause), "until", r.Until)
	case wasHeld && !isHeld:
		s.log.Info(MsgHoldEnd, "site", string(site.name), "node", string(old.Node), "cause", string(old.Cause))
	}
	if r.Kind == model.SiteUnresolved {
		// R15: a standby node exists only while the site has a Resolved or
		// Held node.
		site.standby = ""
	}
	site.published, site.hasPublished = r, true
}

func (s *Store) site(name model.SiteName) *siteState {
	for _, st := range s.sites {
		if st.name == name {
			return st
		}
	}
	return nil
}

func (s *Store) vpn(name model.VPNName) *vpnState {
	for _, v := range s.vpns {
		if v.spec.Name == name {
			return v
		}
	}
	return nil
}

// resolvedReadings returns the readings of the site's resolved node; nil
// when the site has none.
func resolvedReadings(site *siteState) []model.Reading {
	name, ok := site.published.ResolvedNode()
	var out []model.Reading
	for _, n := range site.nodes {
		if ok && n.spec.Name == name {
			out = n.readings
		}
	}
	return out
}

// vpnInput builds what R21 reads (steps 4 and 5 of E35): per site the value
// of the VPN, from the reading of the site's resolved node (R19), and
// whether the site counts Up through a node of its HA conflict (R30 point 9).
func (s *Store) vpnInput(v *vpnState, tick time.Time, reeval bool) VPNInput {
	in := VPNInput{
		Pinned:  v.spec.PinnedSite,
		Tick:    tick,
		Hold:    s.hold(),
		Fall:    s.set.Probes.Fall,
		Last:    v.published,
		HasLast: v.hasPublished,
		InRun:   v.inRun,
		Episode: v.episode,
		Settled: v.settled,
		Reeval:  reeval,
	}
	for _, site := range s.sites {
		vs := VPNSite{
			Name:   site.name,
			Value:  SiteValue(site.name, site.published, resolvedReadings(site), v.spec.Name, tick),
			Result: site.published,
		}
		if InHAConflict(site.published) && site.episode.Open {
			for _, n := range site.nodes {
				if ReadsUp(n.readings, v.spec.Name, tick) {
					vs.ConflictUp = true
				}
			}
		}
		in.Sites = append(in.Sites, vs)
	}
	return in
}

// applyVPN is steps 4 and 5 of E35 for one VPN: its values, R21 or R22, the
// conflict hold of R30 with its episode and log lines, and the four slots.
func (s *Store) applyVPN(v *vpnState, tick time.Time) {
	in := s.vpnInput(v, tick, false)
	out := ResolveVPN(in)
	name := string(v.spec.Name)
	held := string(out.Episode.HeldActive)
	if out.Opened {
		v.warned = false
	}
	if out.Opened || out.Returned {
		s.logConflict(out.Returned, model.ReasonDRConflict, "vpn", name, held, out.NotSettled, out.Episode.Deadline)
	}
	if out.Conflict && held != "" && !tick.Before(out.Episode.Deadline) && !v.warned {
		v.warned = true
		s.log.Warn(MsgConflictRefuse, "kind", string(model.ReasonDRConflict), "vpn", name,
			"held", held, "deadline", out.Episode.Deadline)
	}
	if out.Closed {
		v.warned = false
		s.log.Info(MsgEpisodeClosed, "kind", string(model.ReasonDRConflict), "vpn", name)
	}
	v.inRun = out.InRun
	v.episode = out.Episode
	v.settled = out.Settled
	s.setVPN(v, in, out.Result)
}

// setVPN stores a VPN result with the inputs it rests on, computes the slots
// and logs the changes of the values and of the result.
func (s *Store) setVPN(v *vpnState, in VPNInput, r model.VPNResult) {
	name := string(v.spec.Name)
	v.restsOn = map[model.SiteName]model.NodeName{}
	v.haConflict = map[model.SiteName]bool{}
	values := make([]model.VPNSiteValue, 0, len(in.Sites))
	for i, vs := range in.Sites {
		node, _ := vs.Result.ResolvedNode()
		v.restsOn[vs.Name] = node
		v.haConflict[vs.Name] = InHAConflict(vs.Result)
		values = append(values, vs.Value)
		if i >= len(v.values) || v.values[i].Value != vs.Value.Value || v.values[i].Kept != vs.Value.Kept ||
			v.values[i].Site != vs.Value.Site {
			s.log.Info(MsgVPNValue, "vpn", name, "site", string(vs.Name), "value", string(vs.Value.Value),
				"node", string(vs.Value.Node), "kept", vs.Value.Kept)
		}
	}
	v.values = values
	v.result = r
	old := v.published
	if !v.hasPublished || old.ActiveSite != r.ActiveSite || old.StandbySite != r.StandbySite ||
		old.Reason != r.Reason || old.ConflictHeld != r.ConflictHeld || !old.Deadline.Equal(r.Deadline) {
		s.log.Info(MsgVPNResult, "vpn", name, "state", string(r.State()), "active_site", string(r.ActiveSite),
			"standby_site", string(r.StandbySite), "detail", r.Detail)
	}
	v.published, v.hasPublished = r, true
	v.slots = SlotsOf(r, func(site model.SiteName) SiteSide { return s.side(site, v) })
}

// side is what a route reads of a site; v is nil for a route without a VPN.
// A site the group does not have reads as Unresolved(signal-lost), so no
// route can dial through it.
func (s *Store) side(name model.SiteName, v *vpnState) SiteSide {
	side := SiteSide{Name: name, Result: model.UnresolvedResult(model.ReasonSignalLost)}
	for _, site := range s.sites {
		if site.name == name {
			side.Result, side.Standby = site.published, site.standby
		}
	}
	if v != nil {
		for _, val := range v.values {
			if val.Site == name {
				side.Value = val
			}
		}
	}
	return side
}

// applyRoutes is step 6 of E35: R23 for every route of the table, with the
// target change line and counter (design 4.9).
func (s *Store) applyRoutes() {
	for i := range s.routes {
		rt := &s.routes[i]
		starting := s.warm
		var o model.RouteOutcome
		switch rt.sel.Kind {
		case SelectSlot:
			v := s.vpn(rt.sel.VPN)
			o = v.slots[rt.sel.Slot]
			// R23 row 1: the route's VPN was added by a reload and no round
			// has been published since (R27).
			starting = starting || v.added
		case SelectSite:
			// ha mode and a route that names a site: rows 1 and 5 to 8.
			o = NodeOutcome(rt.sel.Node, s.side(rt.sel.Site, nil))
		default:
			// R23 row 4: ha mode has no standby site.
			o = model.RefuseOutcome(model.ReasonStandbyUnavailable).WithDetail("ha mode has no standby site")
		}
		o = ApplyStarting(o, starting)
		target := model.NodeID{}
		if o.IsDial() {
			target = o.Node
		}
		if target != rt.target {
			s.rec.Inc(model.CounterRouteTargetChanges, string(rt.id.Listener), string(rt.id.Route))
			s.log.Info(MsgRouteTarget, "listener", string(rt.id.Listener), "route", string(rt.id.Route),
				"from", rt.target.String(), "to", target.String(), "state", string(o.State()))
			rt.target = target
		}
		rt.outcome = o
	}
}

// checkNode is what the checks read of a node in the round just applied.
func checkNode(n *nodeState) CheckNode {
	return CheckNode{
		Name:       n.spec.Name,
		P1:         n.p1,
		P1Current:  n.p1Current,
		Sample:     n.sample,
		Readings:   n.readings,
		P2aCurrent: n.p2aCurrent,
	}
}

// resolvedCheckNode returns the site's resolved node for the checks; nil
// when it has none.
func resolvedCheckNode(site *siteState) *CheckNode {
	name, ok := site.published.ResolvedNode()
	var out *CheckNode
	for _, n := range site.nodes {
		if ok && n.spec.Name == name {
			c := checkNode(n)
			out = &c
		}
	}
	return out
}

// applyChecks runs the consistency checks of design 4.11 on the round just
// applied. They log and count; none of them changes a route.
func (s *Store) applyChecks() {
	// SEMP outage (R18).
	var latest []model.NodeClass
	for _, site := range s.sites {
		for _, n := range site.nodes {
			latest = append(latest, model.NodeClass{Node: n.spec.ID(), Class: n.latestP1})
		}
	}
	next := OutageOf(s.outage, latest)
	switch {
	case next.InForce && !s.outage.InForce:
		attrs := []any{}
		for _, c := range next.Classes {
			attrs = append(attrs, c.Node.String(), string(c.Class))
		}
		s.log.Error(MsgOutage, attrs...)
	case !next.InForce && s.outage.InForce:
		s.log.Info(MsgOutageEnd)
	}
	s.outage = next

	for _, site := range s.sites {
		nodes := make([]CheckNode, 0, len(site.nodes))
		for _, n := range site.nodes {
			nodes = append(nodes, checkNode(n))
		}
		s.stepCheck(model.CheckSameRole, site.name, "", JudgeSameRole(nodes))
		for _, v := range s.vpns {
			if v.spec.PinnedSite != "" && v.spec.PinnedSite != site.name {
				// R22: for a pinned VPN the cross-checks apply to the pinned
				// site only.
				continue
			}
			name := v.spec.Name
			s.stepCheck(model.CheckActiveVPNNotUp, site.name, name, JudgeActiveVPNNotUp(resolvedCheckNode(site), name))
			s.stepCheck(model.CheckInactiveVPNUp, site.name, name, JudgeInactiveVPNUp(nodes, name))
			s.stepCheck(model.CheckSiteTwoNodesUp, site.name, name, JudgeSiteTwoNodesUp(nodes, name))
		}
	}
	for _, v := range s.vpns {
		var resolved []*CheckNode
		for _, site := range s.sites {
			if v.spec.PinnedSite == "" || v.spec.PinnedSite == site.name {
				resolved = append(resolved, resolvedCheckNode(site))
			}
		}
		name := string(v.spec.Name)
		switch JudgeAbsent(resolved, v.spec.Name) {
		case Holds:
			v.absent = true
			// R4, SC60: an ERROR, rate-limited, from the first such round.
			if s.lim.Allow("vpn-absent/" + name) {
				s.log.Error(MsgVPNAbsent, "vpn", name)
			}
		case Clear:
			if v.absent {
				s.log.Info(MsgVPNAbsentEnd, "vpn", name)
			}
			v.absent = false
		}
	}
}

// stepCheck advances one check and writes its lines and its counter (R18,
// O5 item 15, E25).
func (s *Store) stepCheck(check model.CrossCheck, site model.SiteName, vpn model.VPNName, j Judgement) {
	key := checkKey{check: check, site: site, vpn: vpn}
	prev := s.checks[key]
	prev.Check, prev.Site, prev.VPN = check, site, vpn
	next := StepCheck(prev, j)
	attrs := []any{"check", string(check), "site", string(site), "vpn", string(vpn)}
	switch {
	case j == Holds:
		s.rec.Inc(model.CounterCrosscheck, string(site), string(check))
		switch {
		case check == model.CheckSameRole:
			if !next.ErrorLogged {
				next.ErrorLogged = true
				s.log.Error(MsgSameRole, attrs...)
			}
		case !Escalates(check):
			// active-vpn-not-up: one WARN when the state begins, never an
			// ERROR.
			if !prev.InForce {
				s.log.Warn(MsgCrossCheck, attrs...)
			}
		case next.Rounds >= s.set.Probes.Fall && !next.ErrorLogged:
			// A real contradiction: an ERROR after `fall` rounds in a row.
			next.ErrorLogged = true
			s.log.Error(MsgCrossCheckLast, append(attrs, "rounds", next.Rounds)...)
		default:
			if s.lim.Allow("crosscheck/" + string(check) + "/" + string(site) + "/" + string(vpn)) {
				s.log.Warn(MsgCrossCheck, attrs...)
			}
		}
	case j == Clear && prev.InForce:
		s.log.Info(MsgCrossCheckEnd, attrs...)
	}
	s.checks[key] = next
}

// publish builds the immutable snapshot from the state and stores it (design
// 4.9), then sets the gauges of design 9.
func (s *Store) publish() {
	d := model.SnapshotData{Round: s.round, WarmingUp: s.warm, SempOutage: s.outage}
	for _, site := range s.sites {
		holdStart := time.Time{}
		for _, n := range site.nodes {
			if n.spec.Name == site.previous {
				holdStart = n.holdStart
			}
			d.Nodes = append(d.Nodes, model.NodeView{
				Spec:             n.spec,
				Addresses:        n.addresses,
				Verdict:          n.deb.Verdict,
				Suspect:          n.deb.Verdict == model.VerdictActive && n.latestSettled != model.SampleA,
				Sample:           n.sample,
				LatestSettled:    n.latestSettled,
				RiseCount:        n.deb.Rise,
				FallRun:          n.deb.FallRun,
				FallHasN:         n.deb.FallHasN,
				LastA:            n.lastA,
				LatestAnswer:     n.latestAnswer,
				LatestAnswerTick: n.latestAnswerTick,
				ClaimEnd:         n.claimEnd,
				LeftActive:       n.leftActive,
				BackoffUntil:     n.backoffUntil,
				Mate:             n.mate,
				P1:               n.p1,
				HasP2a:           n.hasP2a,
				P2a:              n.p2a,
				Readings:         n.readings,
			})
		}
		d.Sites = append(d.Sites, model.SiteView{
			Name:              site.name,
			Result:            site.published,
			Standby:           site.standby,
			Previous:          site.previous,
			HoldStart:         holdStart,
			Inconclusive:      site.inconclusive,
			InconclusiveNodes: site.running,
			Episode:           site.episode,
		})
		if view, ok := s.checks[checkKey{check: model.CheckSameRole, site: site.name}]; ok {
			d.Checks = append(d.Checks, view)
		}
		for _, v := range s.vpns {
			for _, c := range []model.CrossCheck{model.CheckActiveVPNNotUp, model.CheckInactiveVPNUp, model.CheckSiteTwoNodesUp} {
				if view, ok := s.checks[checkKey{check: c, site: site.name, vpn: v.spec.Name}]; ok {
					d.Checks = append(d.Checks, view)
				}
			}
		}
	}
	for _, v := range s.vpns {
		d.VPNs = append(d.VPNs, model.VPNView{
			Name:       v.spec.Name,
			PinnedSite: v.spec.PinnedSite,
			Values:     v.values,
			Result:     v.published,
			Slots:      v.slots,
			Episode:    v.episode,
			Absent:     v.absent,
		})
	}
	for _, rt := range s.routes {
		d.Routes = append(d.Routes, model.RouteView{ID: rt.id, Selects: rt.selects, Outcome: rt.outcome})
	}
	s.snap.Store(model.NewSnapshot(d))
	s.gauges()
}

func flag(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// unix is a time as a Unix time in seconds, 0 for the zero time.
func unix(t time.Time) float64 {
	if t.IsZero() {
		return 0
	}
	return float64(t.UnixNano()) / float64(time.Second)
}

// gauges sets the gauges of design 9 from the published state; every label
// value is a config name or a fixed word of model.
func (s *Store) gauges() {
	s.rec.Set(model.GaugeSempOutage, flag(s.outage.InForce))
	for _, site := range s.sites {
		sn := string(site.name)
		for _, n := range site.nodes {
			for _, v := range model.AllVerdicts() {
				s.rec.Set(model.GaugeNodeHAVerdict, flag(n.deb.Verdict == v), sn, string(n.spec.Name), v.Label())
			}
		}
		state := site.published.State()
		for _, st := range model.AllSiteStates() {
			s.rec.Set(model.GaugeSiteHAState, flag(st == state), sn, string(st))
		}
		// 0 when no hold runs, of R14 or R30.
		until := time.Time{}
		if site.published.Kind == model.SiteHeld {
			until = site.published.Until
		}
		s.rec.Set(model.GaugeSiteHoldUntil, unix(until), sn)
	}
	for _, v := range s.vpns {
		vn := string(v.spec.Name)
		for _, val := range v.values {
			for _, x := range model.AllVPNValues() {
				s.rec.Set(model.GaugeVPNSiteValue, flag(val.Value == x), vn, string(val.Site), x.Label())
			}
			s.rec.Set(model.GaugeVPNSiteValueKept, flag(val.Kept), vn, string(val.Site))
		}
		state := v.published.State()
		for _, st := range model.AllVPNStates() {
			s.rec.Set(model.GaugeVPNState, flag(st == state), vn, string(st))
		}
		until := time.Time{}
		if v.published.ConflictHeld {
			until = v.published.Deadline
		}
		s.rec.Set(model.GaugeVPNConflictHoldUntil, unix(until), vn)
		s.rec.Set(model.GaugeVPNAbsent, flag(v.absent), vn)
	}
	for _, rt := range s.routes {
		state := rt.outcome.State()
		for _, st := range model.AllRouteStates() {
			s.rec.Set(model.GaugeRouteState, flag(st == state), string(rt.id.Listener), string(rt.id.Route), string(st))
		}
	}
}

// forget removes the gauge series of the nodes, sites, VPNs and routes that
// a reload removed, so that they do not linger (design 7).
func (s *Store) forget(old Settings) {
	now := map[model.NodeID]bool{}
	for _, n := range s.set.Nodes {
		now[n.ID()] = true
	}
	sites := siteNames(s.set.Nodes)
	for _, n := range old.Nodes {
		if !now[n.ID()] {
			for _, v := range model.AllVerdicts() {
				s.rec.Forget(model.GaugeNodeHAVerdict, string(n.Site), string(n.Name), v.Label())
			}
		}
	}
	for _, site := range siteNames(old.Nodes) {
		if !slices.Contains(sites, site) {
			for _, st := range model.AllSiteStates() {
				s.rec.Forget(model.GaugeSiteHAState, string(site), string(st))
			}
			s.rec.Forget(model.GaugeSiteHoldUntil, string(site))
		}
	}
	for _, v := range old.VPNs {
		gone := s.vpn(v.Name) == nil
		vn := string(v.Name)
		for _, site := range siteNames(old.Nodes) {
			if gone || !slices.Contains(sites, site) {
				for _, x := range model.AllVPNValues() {
					s.rec.Forget(model.GaugeVPNSiteValue, vn, string(site), x.Label())
				}
				s.rec.Forget(model.GaugeVPNSiteValueKept, vn, string(site))
			}
		}
		if gone {
			for _, st := range model.AllVPNStates() {
				s.rec.Forget(model.GaugeVPNState, vn, string(st))
			}
			s.rec.Forget(model.GaugeVPNConflictHoldUntil, vn)
			s.rec.Forget(model.GaugeVPNAbsent, vn)
		}
	}
	ids := model.RouteIDs(s.set.Listeners)
	for _, id := range model.RouteIDs(old.Listeners) {
		if !slices.Contains(ids, id) {
			for _, st := range model.AllRouteStates() {
				s.rec.Forget(model.GaugeRouteState, string(id.Listener), string(id.Route), string(st))
			}
		}
	}
}

// install replaces the settings and carries the state across the changed
// node, VPN and route set (R27, design 7). commit is the time of the reload
// commit; the zero time at construction. It returns the nodes whose identity
// changed or that are new, and the sites whose inputs changed.
func (s *Store) install(set Settings, commit time.Time) (changed map[model.NodeID]bool, siteChanged map[model.SiteName]bool) {
	set.Nodes = slices.Clone(set.Nodes)
	set.VPNs = slices.Clone(set.VPNs)
	set.Listeners = slices.Clone(set.Listeners)
	s.set = set
	keep := s.keep()

	changed = map[model.NodeID]bool{}
	oldNodes := s.nodes
	s.nodes = map[model.NodeID]*nodeState{}
	for _, spec := range set.Nodes {
		id := spec.ID()
		n := oldNodes[id]
		switch {
		case n == nil:
			n = &nodeState{spec: spec, deb: NewDebounce()}
			changed[id] = true
		case n.spec != spec:
			// R27, E29: a node whose identity changed starts UNKNOWN with no
			// readings. It keeps its latest answer and claim end for the
			// claim only, until its first answer (E45).
			n = &nodeState{
				spec: spec, deb: NewDebounce(),
				latestAnswer: n.latestAnswer, latestAnswerTick: n.latestAnswerTick, claimEnd: n.claimEnd,
			}
			changed[id] = true
		}
		if n.latestAnswer == model.SampleA {
			// R30 point 6, E45: a reload lowers a claim end, never raises it.
			n.claimEnd = LowerEnd(n.claimEnd, n.latestAnswerTick, keep)
		}
		readings := make([]model.Reading, 0, len(n.readings))
		for _, rd := range n.readings {
			if !slices.ContainsFunc(set.VPNs, func(v model.VPNSpec) bool { return v.Name == rd.VPN }) {
				continue // the VPN was removed: its state is dropped
			}
			// R29, E38: the end of a kept reading is lowered, never raised.
			rd.KeptUntil = LowerEnd(rd.KeptUntil, rd.LastCurrent, keep)
			readings = append(readings, rd)
		}
		n.readings = readings
		s.nodes[id] = n
	}

	siteChanged = map[model.SiteName]bool{}
	oldSites := s.sites
	s.sites = nil
	for _, name := range siteNames(set.Nodes) {
		var st *siteState
		for _, o := range oldSites {
			if o.name == name {
				st = o
			}
		}
		ch := st == nil
		if st == nil {
			st = &siteState{name: name}
		}
		var nodes []*nodeState
		for _, spec := range set.Nodes {
			if spec.Site == name {
				nodes = append(nodes, s.nodes[spec.ID()])
				ch = ch || changed[spec.ID()]
			}
		}
		ch = ch || len(nodes) != len(st.nodes)
		st.nodes = nodes
		gone := func(node model.NodeName) bool {
			return node != "" && (changed[model.NodeID{Site: name, Name: node}] ||
				!slices.ContainsFunc(nodes, func(n *nodeState) bool { return n.spec.Name == node }))
		}
		if gone(st.previous) {
			// E33: the previous target is cleared when its node is removed or
			// its identity changes.
			st.previous = ""
		}
		if gone(st.episode.HeldNode) {
			// R30 points 2 and 6: a held node whose identity changed is no
			// longer a held target.
			st.episode.HeldNode = ""
		}
		// R30 point 6, E44: a changed hold can shorten an open episode's
		// deadline, never lengthen it.
		st.episode.Episode = ShortenDeadline(st.episode.Episode, s.hold())
		siteChanged[name] = ch
		s.sites = append(s.sites, st)
	}

	oldVPNs := s.vpns
	s.vpns = nil
	for _, spec := range set.VPNs {
		var v *vpnState
		for _, o := range oldVPNs {
			if o.spec.Name == spec.Name {
				v = o
			}
		}
		if v == nil {
			// R27: a VPN added by a reload; its routes reset with starting
			// until the first round after the reload has been published.
			v = &vpnState{spec: spec, added: !commit.IsZero()}
		}
		// R27: a kept VPN takes its new spec here, the pinned_site included,
		// so that a reload committed before the first round is not lost.
		v.spec = spec
		v.episode.Episode = ShortenDeadline(v.episode.Episode, s.hold())
		if s.site(v.episode.HeldActive) == nil || (v.episode.HeldStandby != "" && s.site(v.episode.HeldStandby) == nil) {
			v.episode.HeldActive, v.episode.HeldStandby = "", ""
		}
		s.vpns = append(s.vpns, v)
	}

	only := model.SiteName("")
	if len(s.sites) > 0 {
		only = s.sites[0].name
	}
	oldRoutes := s.routes
	s.routes = nil
	ids := model.RouteIDs(set.Listeners)
	for i, spec := range model.RouteSpecs(set.Listeners) {
		rt := routeState{
			id:      ids[i],
			selects: spec.Selection(),
			sel:     SelectionOf(set.Mode, only, spec),
			outcome: model.RefuseOutcome(model.ReasonStarting),
		}
		for _, o := range oldRoutes {
			if o.id == rt.id {
				rt.target = o.target
			}
		}
		s.routes = append(s.routes, rt)
	}
	for key := range s.checks {
		if s.site(key.site) == nil || (key.vpn != "" && s.vpn(key.vpn) == nil) {
			delete(s.checks, key)
		}
	}
	return changed, siteChanged
}

// Reload replaces the settings at a reload commit (R27, design 7). The state
// is never rebuilt: unchanged nodes keep their state, a changed node starts
// UNKNOWN, a removed node or VPN drops its state. Every route of the new
// table is re-evaluated against the kept state and published at once. The
// re-evaluation is not a round (R30 point 6): it keeps the round number,
// tick and publish time of the round it rests on, and its valid_until too
// unless the new fall and interval give a later one (R28, E38). An error
// means the reload was refused and the running settings stay in force.
func (s *Store) Reload(set Settings) error {
	if err := set.Validate(); err != nil {
		return fmt.Errorf("state: reload refused, the running settings stay in force: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if set.Mode != s.set.Mode {
		return fmt.Errorf("state: reload refused, the running settings stay in force: mode changed from %q to %q; restart the proxy to change the mode",
			string(s.set.Mode), string(set.Mode))
	}
	commit := s.clock.Now()
	old := s.set
	oldPins := map[model.VPNName]model.SiteName{}
	for _, v := range s.vpns {
		oldPins[v.spec.Name] = v.spec.PinnedSite
	}
	// R27, R14: a changed hold applies to a hold of R14 that still runs. A
	// hold is judged first with the hold in force until now, at the commit:
	// one that has run out by the clock has ended, in force from the deadline
	// itself (E35), also when the round that would end it is not applied yet.
	// It is forgotten here, before the new value could revive it.
	for _, n := range s.nodes {
		if !n.holdStart.IsZero() && !HoldRuns(n.holdStart, old.Resolution.Hold, commit) {
			n.holdStart = time.Time{}
		}
	}
	_, siteChanged := s.install(set, commit)
	s.forget(old)
	if !s.applied {
		// No round yet: the initial snapshot of the new route table.
		s.snap.Store(model.NewInitialSnapshot(model.RouteIDs(s.set.Listeners)))
		return nil
	}
	// A site or VPN that is computed again is computed at the tick of the
	// round the snapshot rests on, with the run and episode state as that
	// round left them (design 7).
	tick := s.round.Tick
	for _, site := range s.sites {
		var r model.SiteResult
		if siteChanged[site.name] {
			in := s.siteInput(site, tick, true)
			// R30 point 2, E64: a site whose nodes or their identity changed is
			// no longer the pair that was seen settled.
			in.Settled = false
			out := ResolveSite(in)
			site.settled = out.Settled
			r = out.Result
			site.standby = out.Standby
			site.previous = out.Previous
			site.episode = out.Episode
		} else {
			// A site whose nodes and their identity are unchanged keeps the
			// result the last round left it (R27). A changed hold applies to
			// its deadline: start plus the new value for a hold of R14 that
			// still runs at the commit, the episode's deadline for R30. A
			// hold of R14 that had run out at the commit has no start any
			// more and keeps its old deadline, which is at or before the
			// commit.
			r = site.result
			if r.Kind == model.SiteHeld {
				if r.Cause == model.ReasonHAConflict {
					r.Until = site.episode.Deadline
				} else {
					for _, n := range site.nodes {
						if n.spec.Name == r.Node && !n.holdStart.IsZero() {
							r.Until = n.holdStart.Add(s.hold())
						}
					}
				}
			}
		}
		if r.Kind == model.SiteHeld && !r.Until.After(commit) {
			// A Held whose deadline is at or before the commit is published
			// as Unresolved with the reason of its cause (E35, E44); the
			// episode keeps its held target.
			r = model.UnresolvedResult(r.Cause)
		}
		site.result = r
		site.previous = NextPrevious(site.previous, r)
		// E64: the mark stays with a dial and an Unresolved result clears it;
		// a re-evaluation never sets it.
		site.settled = NextSettled(site.settled, r, nil)
		// A hold of R14 that has ended with the commit is forgotten: a later,
		// longer hold applies to a running hold only (R27). So is the hold of
		// a node that the re-evaluation left without the previous target
		// (E62).
		s.endHolds(site, commit)
		s.publishSite(site, r)
		s.endKept(site, tick)
	}
	for _, v := range s.vpns {
		// install gave the VPN its new spec; oldPins holds the pins of before.
		pin, existed := oldPins[v.spec.Name]
		recompute := !existed || pin != v.spec.PinnedSite
		// R30 point 6: the inputs of a VPN are the resolved node of each
		// site, as the sites' results after the commit give it, and its
		// identity, the nodes of an HA conflict at either site, and its
		// pinned_site.
		for _, site := range s.sites {
			node, _ := site.published.ResolvedNode()
			rested, known := v.restsOn[site.name]
			// A resolved node whose identity changed is no longer resolved
			// after the commit (it starts UNKNOWN and is no previous or held
			// target), so the comparison of the resolved nodes covers it.
			switch {
			case !known, rested != node:
				recompute = true
			case (v.haConflict[site.name] || InHAConflict(site.published)) && siteChanged[site.name]:
				recompute = true
			}
		}
		in := s.vpnInput(v, tick, true)
		if recompute {
			// R30 point 2, E64: a VPN whose inputs changed is no longer the
			// pair that was seen settled.
			in.Settled = false
			out := ResolveVPN(in)
			v.episode = out.Episode
			v.settled = out.Settled
			s.setVPN(v, in, out.Result)
			continue
		}
		// The VPN keeps the result of the last round. A conflict-held picture
		// whose deadline is at or before the commit is refused with
		// dr-conflict; the episode keeps its held picture.
		r := v.result
		if r.ConflictHeld {
			r.Deadline = v.episode.Deadline
			if !r.Deadline.After(commit) {
				r = model.VPNResult{Reason: model.ReasonDRConflict, Detail: conflictDetail}
			}
		}
		// E64: the mark stays with a result that names an active site and a
		// refusal clears it; a re-evaluation never sets it.
		v.settled = NextSettledVPN(v.settled, r, nil)
		s.setVPN(v, in, r)
	}
	// R28, E38: the first round of the new schedule can take as long as the
	// new interval and timeout allow, so the state it follows is valid for as
	// long as the new values say, counted from its own publication. Never
	// shorter than before, and a state that has run out is not revived.
	if end := s.validUntil(s.round.Published); !commit.After(s.round.ValidUntil) && end.After(s.round.ValidUntil) {
		s.round.ValidUntil = end
	}
	s.applyRoutes()
	s.publish()
	return nil
}

// validUntil is the end of the validity of a state published at the given
// time: (fall + 2) * interval later, with the values in force (R28).
func (s *Store) validUntil(published time.Time) time.Time {
	return published.Add(time.Duration(s.set.Probes.Fall+2) * s.set.Probes.Interval)
}
