package probe

import (
	"context"
	"log/slog"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// nodeChanged is the cancel cause of a request that a reload ended: its node
// was removed, its identity changed, or the new mode does not ask its kind
// (R27). The request reports nothing and its result is dropped.
type nodeChanged struct{}

func (nodeChanged) Error() string {
	return "a reload removed the node, changed its identity or no longer asks this request"
}

// flight is one request in flight. Its time limit is counted from its tick
// and not from the send, so that with the timeout equal to the interval (the
// defaults, H39) the limit is the next tick itself (R3, R10).
type flight struct {
	id     uint64
	tick   time.Time // the tick it was started at
	start  time.Time // when the runner started it, at or just after its tick and before its limit
	limit  time.Time // tick + semp.timeout: at or after it the request has ended
	st     *reqState // how far it has come, for the WARN when the runner ends it at its limit
	cancel context.CancelCauseFunc
}

// slot is one node and request kind: at most one request in flight (R3) and
// the result of the latest request that ended and was not counted yet.
type slot struct {
	inflight  *flight
	uncounted *requestResult
}

// backoff is the auth backoff of one node, shared by both request kinds (R6).
type backoff struct {
	active  bool
	n       int       // rejections so far, which sets the next wait
	until   time.Time // the first tick at or after it may attempt
	setTick time.Time // the start tick of the request that set `until`
	hash    credHash  // the credential files when the backoff began
}

// nodeState is what the runner keeps per node; the runner goroutine is its
// only writer (addrs and session have their own locks and client is replaced
// on reload).
type nodeState struct {
	spec    model.NodeSpec
	addrs   *addrCache
	session session
	client  *nodeClient
	slots   [2]slot
	bo      backoff
	removed bool
}

// endEvent reports a request that ended to the runner.
type endEvent struct {
	ns   *nodeState
	kind model.ProbeKind
	id   uint64
	res  requestResult
}

// openRound is the round between its tick and its close (R2).
type openRound struct {
	number  uint64
	tick    time.Time
	closeAt time.Time
	mode    model.Mode
	nodes   []*nodeState
	// waiting holds the slots whose request was started at the tick or found
	// in flight, and has not ended; the round closes early when it is empty.
	waiting map[*slot]*nodeState
}

// schedule gives the tick times and numbers: tick n is origin + n * interval
// on the monotonic clock and carries number base + n, so a skipped tick uses
// up its number (design 4.2, E36).
type schedule struct {
	origin time.Time
	base   uint64
}

// runner is the round runner: one goroutine on the injected clock that owns
// every nodeState and the open round (design 4.2).
type runner struct {
	p          *Prober
	cfg        *config
	states     map[model.NodeID]*nodeState
	order      []*nodeState
	ticker     model.Ticker
	closeTimer model.Timer
	sched      schedule
	lastIdx    int64 // index of the last tick run on this schedule, -1 for none
	lastNumber uint64
	nextFlight uint64
	round      *openRound
}

func newRunner(p *Prober, cfg *config) *runner {
	clock := p.d.Clock
	// The origin is taken before the ticker is created, so that no tick can
	// arrive before origin + n * interval and be read as the previous one.
	origin := clock.Now()
	r := &runner{
		p: p, cfg: cfg, states: map[model.NodeID]*nodeState{},
		ticker:     clock.NewTicker(cfg.s.Probes.Interval),
		closeTimer: clock.NewTimer(time.Hour),
		sched:      schedule{origin: origin, base: 1},
		lastIdx:    -1,
	}
	r.closeTimer.Stop()
	r.applyNodes(cfg)
	return r
}

// loop runs until ctx ends: the first tick fires at start, then at every
// ticker value, at every round close, at every ended request and at every
// reload.
func (r *runner) loop(ctx context.Context) {
	defer r.ticker.Stop()
	defer r.closeTimer.Stop()
	r.tick()
	for {
		select {
		case <-ctx.Done():
			r.shutdown()
			return
		case <-r.ticker.C():
			r.p.d.RunnerBeat.Beat()
			r.tick()
		case <-r.closeTimer.C():
			r.p.d.RunnerBeat.Beat()
			r.atClose()
		case ev := <-r.p.events:
			r.p.d.RunnerBeat.Beat()
			r.ended(ev)
		case rq := <-r.p.reloads:
			r.p.d.RunnerBeat.Beat()
			r.reload(rq)
		}
	}
}

// shutdown cancels every request in flight; the goroutines are joined by
// Prober.Close.
func (r *runner) shutdown() {
	for _, ns := range r.order {
		r.cancelFlights(ns)
	}
}

func (r *runner) cancelFlights(ns *nodeState) {
	for i := range ns.slots {
		if fl := ns.slots[i].inflight; fl != nil {
			fl.cancel(nodeChanged{})
		}
	}
}

// drain handles the ended requests that are already queued, so that a
// request that ended at or before a tick or a close is counted as ended
// whatever the order in which the select saw the events (R3).
func (r *runner) drain() {
	for {
		select {
		case ev := <-r.p.events:
			r.ended(ev)
		default:
			return
		}
	}
}

// atClose closes the open round when its close time has come (R2): what was
// reported by then is taken in, and a request whose limit is the close has
// ended, before the round is built.
func (r *runner) atClose() {
	r.drain()
	if r.round != nil {
		r.expire(r.round.closeAt)
		r.closeRound()
	}
}

// expire ends every request whose time limit is at or before at, the tick or
// the round close the runner is at: the request is cancelled and its result
// is the timeout, counted as ended at the limit (R3: a request that ends
// exactly at a tick has ended; R2: one that ends at the close counts in the
// round). The runner decides this itself and does not wait for the request's
// own timer: that timer and the ticker (or the close timer) fall due at the
// same instant when the timeout is a whole number of intervals, or one second
// less, and whichever goroutine ran first would decide whether a new request
// starts at the tick and which round the timeout counts in. The timeout is
// booked here like any result (book), with the step the request had reached.
// The goroutine of an expired request ends on the cancel; what it reports is
// dropped by ended, as it is no longer the request in flight, and leaves no
// trace. The caller closes the round.
func (r *runner) expire(at time.Time) {
	for _, ns := range r.order {
		// A slot of a kind the mode does not ask is empty (dropUnusedKinds).
		for _, kind := range kinds(r.cfg.s.Mode) {
			sl := &ns.slots[kindIndex(kind)]
			fl := sl.inflight
			if fl == nil || fl.limit.After(at) {
				continue
			}
			res := timeoutResult(kind, fl.start, fl.limit, timeoutFailure(fl.st))
			fl.cancel(deadlineError{})
			r.finish(ns, kind, sl, res)
		}
	}
}

// kinds lists the request kinds of the mode (R1).
func kinds(mode model.Mode) []model.ProbeKind {
	if mode == model.ModeDR {
		return []model.ProbeKind{model.ProbeRedundancy, model.ProbeMessageVPN}
	}
	return []model.ProbeKind{model.ProbeRedundancy}
}

// tick runs one round start: the tick time is the scheduled tick on the
// monotonic clock, the latest one at or before now, so ticks missed by a
// stall are skipped and not replayed (design 4.2, E36).
func (r *runner) tick() {
	clock := r.p.d.Clock
	now := clock.Now()
	r.drain()
	interval := r.cfg.s.Probes.Interval
	idx := int64(now.Sub(r.sched.origin) / interval)
	if idx <= r.lastIdx { // a tick that was run already: no replay
		return
	}
	r.lastIdx = idx
	tick := r.sched.origin.Add(time.Duration(idx) * interval)
	number := r.sched.base + uint64(idx)
	r.lastNumber = number
	// A request whose limit is this tick or earlier has ended, before it is
	// decided below whether one still runs (R3).
	r.expire(tick)
	if r.round != nil { // a ticker restart, or a tick seen before the close timer, leaves a round open
		r.closeRound()
	}

	r.checkCredentialFiles()
	rd := &openRound{
		number: number, tick: tick, mode: r.cfg.s.Mode,
		closeAt: tick.Add(interval - time.Second),
		nodes:   append([]*nodeState(nil), r.order...),
		waiting: map[*slot]*nodeState{},
	}
	for _, ns := range rd.nodes {
		for _, kind := range kinds(rd.mode) {
			sl := &ns.slots[kindIndex(kind)]
			switch {
			case sl.inflight != nil:
				rd.waiting[sl] = ns // found in flight: at most one per kind and node
			case ns.bo.active && tick.Before(ns.bo.until):
				// no attempt this round (R6): the result is `backoff`
			default:
				if r.start(ns, kind, tick, now, sl) {
					rd.waiting[sl] = ns
				}
			}
		}
	}
	r.round = rd
	if len(rd.waiting) == 0 {
		r.closeRound()
		return
	}
	r.closeTimer.Reset(rd.closeAt.Sub(clock.Now()))
}

// start launches one request in a goroutine of its own and reports whether
// it did. Its time limit is tick + semp.timeout with the timeout in force now
// (R3; a reload changes it for the next request only, R27, E38).
//
// A tick is handled less than one interval after its scheduled time, however
// long the runner stalled, because the missed ticks are skipped (E36). With a
// timeout below the interval that can be after the limit. Such a request is
// not sent: the node's result is a `timeout` of no duration, ended at the
// limit, booked at once and logged as a request that was not sent.
func (r *runner) start(ns *nodeState, kind model.ProbeKind, tick, now time.Time, sl *slot) bool {
	r.nextFlight++
	limit := tick.Add(r.cfg.s.Probes.Semp.Timeout)
	fl := &flight{id: r.nextFlight, tick: tick, start: now, limit: limit, st: newReqState(limit)}
	if !limit.After(now) {
		r.book(ns, kind, sl, fl, timeoutResult(kind, now, limit, unsentFailure(now.Sub(limit))))
		return false
	}
	ctx, cancel := context.WithCancelCause(r.p.root)
	fl.cancel = cancel
	sl.inflight = fl
	nc := ns.client
	r.p.wg.Add(1)
	go func() {
		defer r.p.wg.Done()
		defer cancel(nil)
		r.p.request(ctx, ns, nc, kind, fl)
	}()
	return true
}

// request runs one request and reports its result to the runner. It measures
// and logs nothing itself: the runner does that when it books the result
// (runner.book), so a report that comes after the runner ended the request at
// its limit leaves no trace. A cancelled request reports nothing: its result
// is dropped (R27).
func (p *Prober) request(ctx context.Context, ns *nodeState, nc *nodeClient, kind model.ProbeKind, fl *flight) {
	res := nc.run(ctx, kind, fl.st, fl.start)
	if res.cancelled {
		return
	}
	select {
	case p.events <- endEvent{ns: ns, kind: kind, id: fl.id, res: res}:
	case <-p.root.Done(): // shutdown: the runner no longer reads events
	}
}

// ended takes in a request that reported its end, and the round closes early
// when every request it waits for has ended (R2). The report of a request
// that is no longer the one in flight -- its node was dropped, or the runner
// had it expire at its limit -- changes nothing and is not measured or
// logged: the request was booked already, as the timeout (E63).
func (r *runner) ended(ev endEvent) {
	ns := ev.ns
	if ns.removed {
		return
	}
	sl := &ns.slots[kindIndex(ev.kind)]
	if sl.inflight == nil || sl.inflight.id != ev.id {
		return
	}
	if r.finish(ns, ev.kind, sl, ev.res) {
		r.closeRound()
	}
}

// finish ends the slot's request in flight with res: the result is booked
// and the open round no longer waits for the request. It reports whether
// that round now waits for nothing.
func (r *runner) finish(ns *nodeState, kind model.ProbeKind, sl *slot, res requestResult) bool {
	fl := sl.inflight
	sl.inflight = nil
	r.book(ns, kind, sl, fl, res)
	if r.round == nil {
		return false
	}
	_, waited := r.round.waiting[sl]
	delete(r.round.waiting, sl)
	return waited && len(r.round.waiting) == 0
}

// book makes res, the result of the request fl, the slot's uncounted result.
// It is the one place where a request that ended is measured and logged, and
// it runs once per request, whoever found the end -- the request's own report
// or the runner at the limit: one duration observation, the malformed items
// of an answer, and for a failure its one WARN; for `auth` the ERROR or WARN
// of reject, with the backoff (R6). So the histogram, the log and the backoff
// always agree with the result that a round counts (E63).
func (r *runner) book(ns *nodeState, kind model.ProbeKind, sl *slot, fl *flight, res requestResult) {
	sl.uncounted = &res
	site, node := string(ns.spec.Site), string(ns.spec.Name)
	r.p.d.Recorder.Observe(model.HistogramProbeDuration, res.duration().Seconds(), site, node, kind.String())
	if res.malformed > 0 {
		r.p.d.Recorder.Add(model.CounterProbeMalformedItems, float64(res.malformed), site, node)
	}
	if res.fail != nil && res.fail.class != model.ResultAuth {
		r.p.logFailure(ns.spec, kind, res.fail, res.duration())
	}
	r.updateBackoff(ns, fl, kind, res)
}

// closeRound builds the round result and hands it over (design 4.2). The
// result per node and kind is the uncounted result of the latest request that
// ended at or before the close, else `pending` while a request is in flight
// or ended after the close (its result is kept for the next round), else
// `backoff` (R3).
func (r *runner) closeRound() {
	rd := r.round
	r.round = nil
	r.closeTimer.Stop()
	out := model.RoundResult{Number: rd.number, Tick: rd.tick}
	for _, ns := range rd.nodes {
		if ns.removed {
			continue
		}
		nr := model.NodeResult{Node: ns.spec.ID(), Spec: ns.spec, Addresses: ns.addrs.snapshot(), HasP2a: rd.mode == model.ModeDR}
		if ns.bo.active {
			nr.BackoffUntil = ns.bo.until
		}
		for _, kind := range kinds(rd.mode) {
			sl := &ns.slots[kindIndex(kind)]
			var res requestResult
			var result model.ProbeResult
			switch {
			case sl.uncounted != nil && !sl.uncounted.end.After(rd.closeAt):
				res = *sl.uncounted
				sl.uncounted = nil
				result = res.result
			case sl.inflight != nil || sl.uncounted != nil:
				result = model.ResultPending
			default:
				result = model.ResultBackoff
			}
			if kind == model.ProbeMessageVPN {
				if result == model.ResultOK || result.IsFailure() {
					nr.P2a = res.p2aOutcome()
				} else {
					nr.P2a = model.P2aOutcome{Result: result}
				}
			} else if result == model.ResultOK || result.IsFailure() {
				nr.P1 = res.p1Outcome()
			} else {
				nr.P1 = model.P1Outcome{Result: result}
			}
			r.p.d.Recorder.Inc(model.CounterProbeTotal,
				string(ns.spec.Site), string(ns.spec.Name), kind.String(), result.String())
		}
		out.Nodes = append(out.Nodes, nr)
	}
	r.p.d.Sink(out)
}

// updateBackoff applies R6 to a request that ended: a rejection starts or
// extends the backoff, a success ends it.
func (r *runner) updateBackoff(ns *nodeState, fl *flight, kind model.ProbeKind, res requestResult) {
	switch {
	case res.result == model.ResultOK:
		if ns.bo.active {
			r.endBackoff(ns, "a request succeeded")
		}
	case res.result == model.ResultAuth:
		r.reject(ns, fl, kind, res)
	}
}

// reject handles an auth failure. The first rejection of a node logs one
// ERROR naming both credential file paths, re-reads both files at once and
// starts the backoff for both request kinds; each further rejection doubles
// the wait (interval, 2x, 4x ... up to 60 s). The wait counts from the tick
// the rejected request started at, so the first attempt is at the next tick
// and the cap is reached 93 s after the first rejection at defaults. A
// second kind rejected at the same tick does not double again.
func (r *runner) reject(ns *nodeState, fl *flight, kind model.ProbeKind, res requestResult) {
	spec := ns.spec
	semp := r.cfg.s.Probes.Semp
	if !ns.bo.active {
		r.p.log.LogAttrs(context.Background(), slog.LevelError, "semp credentials rejected",
			slog.String("site", string(spec.Site)),
			slog.String("node", string(spec.Name)),
			slog.String("probe", kind.String()),
			slog.Int("status", res.fail.status),
			slog.String("username_file", semp.UsernameFile),
			slog.String("password_file", semp.PasswordFile))
		h, err := r.cfg.creds.reload()
		if err != nil {
			r.p.log.LogAttrs(context.Background(), slog.LevelWarn, "credential files could not be re-read",
				slog.String("error", model.BrokerText(err.Error())))
			// Keep the hash of the content in use, so that the first readable
			// file that differs from it, and only that, ends the backoff.
			h = r.cfg.creds.current()
		}
		ns.bo = backoff{active: true, hash: h}
		r.p.d.Recorder.Set(model.GaugeProbeAuthBackoff, 1, string(spec.Site), string(spec.Name))
	} else {
		if !fl.tick.After(ns.bo.setTick) {
			return
		}
		r.p.logFailure(spec, kind, res.fail, res.duration())
	}
	wait := r.cfg.s.Probes.Interval << ns.bo.n
	if wait > maxBackoff || wait <= 0 {
		wait = maxBackoff
	}
	ns.bo.n++
	ns.bo.until = fl.tick.Add(wait)
	ns.bo.setTick = fl.tick
}

// endBackoff ends a node's backoff and says why.
func (r *runner) endBackoff(ns *nodeState, why string) {
	ns.bo = backoff{}
	spec := ns.spec
	r.p.d.Recorder.Set(model.GaugeProbeAuthBackoff, 0, string(spec.Site), string(spec.Name))
	r.p.log.LogAttrs(context.Background(), slog.LevelInfo, "semp auth backoff ended",
		slog.String("site", string(spec.Site)),
		slog.String("node", string(spec.Name)),
		slog.String("why", why))
}

// checkCredentialFiles hashes both credential files once per tick while any
// node backs off, and ends the backoff of every node whose baseline differs
// (E22).
func (r *runner) checkCredentialFiles() {
	any := false
	for _, ns := range r.order {
		any = any || ns.bo.active
	}
	if !any {
		return
	}
	_, _, h, err := r.cfg.creds.read()
	if err != nil {
		if r.p.d.Limiter.Allow("credfiles") {
			r.p.log.LogAttrs(context.Background(), slog.LevelWarn, "credential files could not be read during the auth backoff",
				slog.String("error", model.BrokerText(err.Error())))
		}
		return
	}
	for _, ns := range r.order {
		if ns.bo.active && ns.bo.hash != h {
			_, _ = r.cfg.creds.reload()
			r.endBackoff(ns, "a credential file changed")
		}
	}
}

// applyNodes makes the node states of cfg: a node whose identity is
// unchanged keeps its state, in-flight requests and cached addresses; a
// changed or removed node is dropped, its requests cancelled and results
// dropped (R27). Every node gets a client for its next request; the client it
// had is retired, its kept connections closed. A node that keeps its state
// keeps its SEMP session, unless the latest request of a kind with it failed,
// and tries cookies again.
func (r *runner) applyNodes(cfg *config) {
	next := make(map[model.NodeID]*nodeState, len(cfg.s.Nodes))
	var order []*nodeState
	for _, spec := range cfg.s.Nodes {
		id := spec.ID()
		if _, dup := next[id]; dup {
			continue
		}
		ns := r.states[id]
		if ns == nil || ns.spec != spec {
			if ns != nil {
				r.dropNode(ns)
			}
			ns = &nodeState{spec: spec, addrs: &addrCache{}}
			r.p.d.Recorder.Set(model.GaugeProbeAuthBackoff, 0, string(spec.Site), string(spec.Name))
		} else {
			ns.client.retire()
			ns.session.enable()
		}
		ns.client = r.p.buildClient(cfg, ns)
		next[id] = ns
		order = append(order, ns)
	}
	for id, ns := range r.states {
		if next[id] != ns && !ns.removed {
			r.dropNode(ns)
			r.p.d.Recorder.Forget(model.GaugeProbeAuthBackoff, string(ns.spec.Site), string(ns.spec.Name))
		}
	}
	r.states, r.order = next, order
}

// dropUnusedKinds empties the slots of the request kind that mode does not
// ask (P2a, in ha mode): a request in flight is cancelled and its result
// dropped, as for a changed node (R27), a result not yet counted is
// forgotten, and the open round neither waits for the kind nor reports it.
// `mode` needs a restart (design 7, E13) and the state store refuses a reload
// that changes it, but the prober takes the settings it is given: without
// this a P2a result left from dr mode would be booked in ha mode, and counted
// as a fresh one in the first round after a change back.
func (r *runner) dropUnusedKinds(mode model.Mode) {
	if mode == model.ModeDR {
		return
	}
	for _, ns := range r.order {
		sl := &ns.slots[kindIndex(model.ProbeMessageVPN)]
		if sl.inflight != nil {
			sl.inflight.cancel(nodeChanged{})
		}
		*sl = slot{}
		if r.round != nil {
			delete(r.round.waiting, sl)
		}
	}
	if r.round != nil {
		r.round.mode = mode
	}
}

// dropNode cancels a node's requests, closes its kept connections and forgets
// its results.
func (r *runner) dropNode(ns *nodeState) {
	ns.removed = true
	r.cancelFlights(ns)
	ns.client.retire()
	if r.round != nil {
		for sl, owner := range r.round.waiting {
			if owner == ns {
				delete(r.round.waiting, sl)
			}
		}
	}
}

// reload applies a loaded config (design 4.2, 7, E38). When it restarts the
// ticker, the config, the new schedule and the count of restarts are
// published in one critical section and the watchdog is woken after it, so
// the watchdog sees all of them or none, and a mark that it decided on the
// old ones is refused (Prober.mark).
func (r *runner) reload(rq reloadReq) {
	old := r.cfg
	r.cfg = rq.cfg
	r.applyNodes(rq.cfg)
	r.dropUnusedKinds(rq.cfg.s.Mode)
	for _, ns := range r.order {
		if ns.bo.active { // any reload ends every backoff, file changed or not (R6, R27)
			r.endBackoff(ns, "the configuration was reloaded")
		}
	}
	op, np := old.s.Probes, rq.cfg.s.Probes
	restart := op.Interval != np.Interval || op.Rise != np.Rise || op.Fall != np.Fall || op.Semp.Timeout != np.Semp.Timeout
	// The last round of the store. Rounds come from this goroutine and from
	// the watchdog only, and what the watchdog has marked by the time the lock
	// is held is in p.marked, shown by the store or not.
	seen := r.p.d.Snapshots.Snapshot().Round().Number
	r.p.mu.Lock()
	r.p.cfg, r.p.nodes = rq.cfg, r.order
	if restart {
		// The ticker restarts at the commit, its first tick at the commit as
		// at start; numbers keep growing (design 4.2, E38): the store drops a
		// round whose number is not above the last one it applied.
		// The origin first, then the ticker (see newRunner).
		r.sched = schedule{origin: r.p.d.Clock.Now(), base: max(r.lastNumber, seen, r.p.marked) + 1}
		r.p.sched = r.sched
		r.p.restarts++
	}
	r.p.mu.Unlock()
	if restart {
		r.ticker.Reset(np.Interval)
		r.lastIdx = -1
	}
	select {
	case r.p.dnsKick <- struct{}{}:
	default: // uncovered: a kick is already pending, which depends on the DNS task being busy
	}
	select {
	case r.p.wdKick <- struct{}{}:
	default: // a wake is already pending
	}
	if restart {
		close(rq.done)
		r.tick()
		return
	}
	// A round that waited only for what the reload dropped closes now.
	if r.round != nil && len(r.round.waiting) == 0 {
		r.closeRound()
	}
	close(rq.done)
}
