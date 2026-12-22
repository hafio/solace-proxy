package probe

import (
	"context"
	"log/slog"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// watchdogLoop is the watchdog of R28 (design 4.2): an independent loop that,
// when no round result was published for (fall + 1) * interval, counted from
// the last publication of a round (a reload's re-evaluation does not count:
// the snapshot's Round.Published is the round's own), hands the state store a
// synthetic round, and repeats it every interval until real rounds resume.
//
// The overdue round is the one after the last round of the snapshot (or the
// last one marked, when the store has not shown it yet); it carries that
// number and its scheduled tick, each repeat the next ones (E46). Before any
// round was published the count starts at startedAt.
func (p *Prober) watchdogLoop(ctx context.Context, startedAt time.Time) {
	var lastMarkAt time.Time
	var lastMarkNum uint64
	for {
		p.d.WatchdogBeat.Beat()
		cfg := p.current()
		interval := cfg.s.Probes.Interval
		round := p.d.Snapshots.Snapshot().Round()
		base := startedAt
		if round.Published.After(base) {
			base = round.Published
		}
		step := time.Duration(cfg.s.Probes.Fall+1) * interval
		if round.Synthetic || lastMarkAt.After(base) {
			step = interval // repeating: real rounds have not resumed
		}
		ref := base
		if lastMarkAt.After(ref) {
			ref = lastMarkAt
		}
		now := p.d.Clock.Now()
		if wait := ref.Add(step).Sub(now); wait > 0 {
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
		num := round.Number
		if lastMarkNum > num {
			num = lastMarkNum
		}
		num++
		var tick time.Time
		if round.Number > 0 {
			tick = round.Tick.Add(time.Duration(num-round.Number) * interval)
		} else {
			tick = startedAt.Add(time.Duration(num-1) * interval)
		}
		lastMarkAt, lastMarkNum = now, num
		p.d.Sink(model.RoundResult{Number: num, Tick: tick, Synthetic: true})
		p.log.LogAttrs(context.Background(), slog.LevelWarn, "no round result published, marking the overdue round",
			slog.Uint64("round", num),
			slog.Duration("silent_for", now.Sub(base)))
	}
}
