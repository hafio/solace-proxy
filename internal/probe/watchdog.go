package probe

import (
	"context"
	"log/slog"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// watchdogView is what the watchdog decides on, read in one critical section:
// the probe set in force, the schedule of its rounds with the count of ticker
// restarts, and the highest number marked.
type watchdogView struct {
	cfg      *config
	sched    schedule
	restarts uint64
	marked   uint64
}

func (p *Prober) watchdogView() watchdogView {
	p.mu.Lock()
	defer p.mu.Unlock()
	return watchdogView{cfg: p.cfg, sched: p.sched, restarts: p.restarts, marked: p.marked}
}

// mark reserves num for a synthetic round. It refuses when the ticker was
// restarted since the view with this restart count was read: the count runs
// from the restart then, and the runner has numbered its rounds without
// knowing of num.
func (p *Prober) mark(num, restarts uint64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.restarts != restarts {
		return false
	}
	p.marked = num
	return true
}

// latest returns the later of two times.
func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// watchdogLoop is the watchdog of R28 (design 4.2): an independent loop that,
// when no round result was published for (fall + 1) * interval, counted from
// the last publication of a round (a reload's re-evaluation does not count:
// the snapshot's Round.Published is the round's own) or from the last start
// of the ticker, whichever is later, hands the state store a synthetic round,
// and repeats it every interval until real rounds resume.
//
// The overdue round is the one after the last round of the snapshot (or the
// last one marked, when the store has not shown it yet), and at least the
// first round of the ticker's schedule; it carries that number and its
// scheduled tick, each repeat the next ones (E46). A reload that restarts the
// ticker (E38) begins the count again, with the full wait before the first
// mark also when the rounds before it were marked: no round of the restarted
// schedule is overdue yet.
func (p *Prober) watchdogLoop(ctx context.Context) {
	var lastMarkAt time.Time
	for {
		p.d.WatchdogBeat.Beat()
		v := p.watchdogView()
		interval := v.cfg.s.Probes.Interval
		round := p.d.Snapshots.Snapshot().Round()
		last, marked := round.Number, round.Synthetic
		if v.marked > last {
			last, marked = v.marked, true
		}
		step := time.Duration(v.cfg.s.Probes.Fall+1) * interval
		if marked && last >= v.sched.base {
			step = interval // repeating: real rounds of this schedule have not resumed
		}
		base := latest(v.sched.origin, round.Published)
		now := p.d.Clock.Now()
		if wait := latest(base, lastMarkAt).Add(step).Sub(now); wait > 0 {
			// Design 8: the heartbeat ticks at least once per interval,
			// whatever fall is; /healthz allows 10 intervals.
			wait = min(wait, interval)
			t := p.d.Clock.NewTimer(wait)
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case <-t.C():
			case <-p.wdKick:
				// A reload may have lowered the interval: size the wait again.
				t.Stop()
			}
			continue // look again: a round may have been published meanwhile
		}
		num := max(last+1, v.sched.base)
		var tick time.Time
		if round.Number >= v.sched.base {
			tick = round.Tick.Add(time.Duration(num-round.Number) * interval)
		} else { // no round of this schedule was published yet
			tick = v.sched.origin.Add(time.Duration(num-v.sched.base) * interval)
		}
		if !p.mark(num, v.restarts) {
			continue // a reload restarted the ticker meanwhile: look again
		}
		lastMarkAt = now
		p.d.Sink(model.RoundResult{Number: num, Tick: tick, Synthetic: true})
		p.log.LogAttrs(context.Background(), slog.LevelWarn, "no round result published, marking the overdue round",
			slog.Uint64("round", num),
			slog.Duration("silent_for", now.Sub(base)))
	}
}
