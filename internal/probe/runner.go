package probe

import (
	"context"
	"log/slog"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// nodeChanged is the cancel cause of a request whose node was removed or
// whose identity changed on reload (R27).
type nodeChanged struct{}

func (nodeChanged) Error() string { return "the node was removed or its identity changed on reload" }

// flight is one request in flight. Its time limit is counted from its tick
// and not from the send, so that with the timeout equal to the interval (the
// defaults, H39) the limit is the next tick itself (R3, R10).
type flight struct {
	id     uint64
	tick   time.Time // the tick it was started at
	start  time.Time // when the runner started it, at or just after its tick
	limit  time.Time // tick + semp.timeout: at or after it the request has ended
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
// only writer (addrs has its own lock and client is replaced on reload).
type nodeState struct {
	spec    model.NodeSpec
	addrs   *addrCache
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
			r.drain()
			if r.round != nil {
				r.expire(r.round.closeAt)
				r.closeRound()
			}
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

// expire ends every request whose time limit is at or before at, the tick or
// the round close the runner is at: the request is cancelled and its result
// is the timeout, counted as ended at the limit (R3: a request that ends
// exactly at a tick has ended; R2: one that ends at the close counts in the
// round). The runner decides this itself and does not wait for the request's
// own timer: that timer and the ticker (or the close timer) fall due at the
// same instant when the timeout is a whole number of intervals, or one second
// less, and whichever goroutine ran first would decide whether a new request
// starts at the tick and which round the timeout counts in. The goroutine of
// an expired request ends on the cancel; what it reports is dropped by ended,
// as it is no longer the request in flight. The caller closes the round.
func (r *runner) expire(at time.Time) {
	for _, ns := range r.order {
		for _, kind := range kinds(model.ModeDR) { // both kinds, whatever the mode is now
			sl := &ns.slots[kindIndex(kind)]
			fl := sl.inflight
			if fl == nil || fl.limit.After(at) {
				continue
			}
			fl.cancel(deadlineError{})
			r.finish(ns, kind, sl, requestResult{kind: kind, result: model.ResultTimeout, start: fl.start, end: fl.limit})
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
				r.start(ns, kind, tick, now, sl)
				rd.waiting[sl] = ns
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

// start launches one request in a goroutine of its own. Its time limit is
// tick + semp.timeout with the timeout in force now (R3; a reload changes it
// for the next request only, R27).
func (r *runner) start(ns *nodeState, kind model.ProbeKind, tick, now time.Time, sl *slot) {
	r.nextFlight++
	ctx, cancel := context.WithCancelCause(r.p.root)
	fl := &flight{id: r.nextFlight, tick: tick, start: now, limit: tick.Add(r.cfg.s.Probes.Semp.Timeout), cancel: cancel}
	sl.inflight = fl
	nc := ns.client
	r.p.wg.Add(1)
	go func() {
		defer r.p.wg.Done()
		defer cancel(nil)
		r.p.request(ctx, ns, nc, kind, fl.id, fl.start, fl.limit)
	}()
}

// request runs one request and reports it. A cancelled request reports
// nothing: its result is dropped (R27).
func (p *Prober) request(ctx context.Context, ns *nodeState, nc *nodeClient, kind model.ProbeKind, id uint64, start, limit time.Time) {
	res := nc.run(ctx, kind, start, limit)
	if res.cancelled {
		return
	}
	site, node := string(ns.spec.Site), string(ns.spec.Name)
	p.d.Recorder.Observe(model.HistogramProbeDuration, res.duration().Seconds(), site, node, kind.String())
	if res.malformed > 0 {
		p.d.Recorder.Add(model.CounterProbeMalformedItems, float64(res.malformed), site, node)
	}
	if res.fail != nil && res.fail.class != model.ResultAuth {
		p.logFailure(ns.spec, kind, res.fail, res.duration())
	}
	select {
	case p.events <- endEvent{ns: ns, kind: kind, id: id, res: res}:
	case <-p.root.Done(): // shutdown: the runner no longer reads events
	}
}

// ended takes in a request that reported its end, and the round closes early
// when every request it waits for has ended (R2). The report of a request
// that is no longer the one in flight -- its node was dropped, or the runner
// had it expire at its limit -- changes nothing.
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

// finish ends the slot's request in flight with res: it becomes the slot's
// uncounted result, the auth backoff is updated and the open round no longer
// waits for it. It reports whether that round now waits for nothing.
func (r *runner) finish(ns *nodeState, kind model.ProbeKind, sl *slot, res requestResult) bool {
	fl := sl.inflight
	sl.inflight = nil
	sl.uncounted = &res
	r.updateBackoff(ns, fl, kind, res)
	if r.round == nil {
		return false
	}
	_, waited := r.round.waiting[sl]
	delete(r.round.waiting, sl)
	return waited && len(r.round.waiting) == 0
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
		nr := model.NodeResult{Node: ns.spec.ID(), Addresses: ns.addrs.snapshot(), HasP2a: rd.mode == model.ModeDR}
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
// dropped (R27). Every node gets a client for its next request.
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

// dropNode cancels a node's requests and forgets its results.
func (r *runner) dropNode(ns *nodeState) {
	ns.removed = true
	r.cancelFlights(ns)
	if r.round != nil {
		for sl, owner := range r.round.waiting {
			if owner == ns {
				delete(r.round.waiting, sl)
			}
		}
	}
}

// reload applies a loaded config (design 4.2, 7, E38).
func (r *runner) reload(rq reloadReq) {
	old := r.cfg
	r.cfg = rq.cfg
	r.applyNodes(rq.cfg)
	for _, ns := range r.order {
		if ns.bo.active { // any reload ends every backoff, file changed or not (R6, R27)
			r.endBackoff(ns, "the configuration was reloaded")
		}
	}
	r.p.mu.Lock()
	r.p.cfg, r.p.nodes = rq.cfg, r.order
	r.p.mu.Unlock()
	select {
	case r.p.dnsKick <- struct{}{}:
	default: // uncovered: a kick is already pending, which depends on the DNS task being busy
	}
	op, np := old.s.Probes, rq.cfg.s.Probes
	if op.Interval != np.Interval || op.Rise != np.Rise || op.Fall != np.Fall || op.Semp.Timeout != np.Semp.Timeout {
		// The ticker restarts at the commit, its first tick at the commit as
		// at start; numbers keep growing (design 4.2, E38).
		// The origin first, then the ticker (see newRunner).
		origin := r.p.d.Clock.Now()
		r.ticker.Reset(np.Interval)
		r.sched = schedule{origin: origin, base: r.lastNumber + 1}
		r.lastIdx = -1
		close(rq.done)
		r.tick()
		return
	}
	// uncovered: needs a reload that lands between a round open and its last waiting slot
	if r.round != nil && len(r.round.waiting) == 0 {
		r.closeRound()
	}
	close(rq.done)
}
