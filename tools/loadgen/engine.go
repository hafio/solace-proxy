package main

import (
	"context"
	"crypto/tls"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// churnEvery is how often churn closes its share.
const churnEvery = 100 * time.Millisecond

// silentSlack is added to two -msg-interval to give the time after which a
// connection without an echo counts as silent.
const silentSlack = 5 * time.Second

// engine holds one run.
type engine struct {
	o         options
	clock     model.Clock
	dial      dialFunc
	tls       *tls.Config // nil without -tls
	st        *stats
	closeWait time.Duration // wait for the far side's end after FIN
	start     time.Time
	slots     []*slot
	failovers atomic.Uint64 // failed connections, to deal out the next target
}

func newEngine(o options, clock model.Clock, dial dialFunc, tlsCfg *tls.Config, st *stats, closeWait time.Duration) *engine {
	e := &engine{o: o, clock: clock, dial: dial, tls: tlsCfg, st: st, closeWait: closeWait, start: clock.Now()}
	e.slots = make([]*slot, o.connections)
	for i := range e.slots {
		e.slots[i] = &slot{index: i, hasStall: i < o.stall}
	}
	return e
}

// run holds the connections open until -duration has passed or ctx ends,
// then closes them and waits for them. It reports whether ctx cut it short.
func (e *engine) run(ctx context.Context) (interrupted bool) {
	// Not cancelled with ctx: the slots end only by stop(), which is called
	// after open_at_end is stored.
	runCtx, stop := context.WithCancel(context.WithoutCancel(ctx))
	defer stop()

	// Every timer of the run exists before the first connection, so that a
	// test that sees a connection may advance its clock.
	end := e.clock.NewTimer(e.o.duration)
	defer end.Stop()
	var stormC, churnC <-chan time.Time
	if e.o.stormAt > 0 {
		t := e.clock.NewTimer(e.o.stormAt)
		defer t.Stop()
		stormC = t.C()
	}
	if e.o.churn > 0 {
		t := e.clock.NewTicker(churnEvery)
		defer t.Stop()
		churnC = t.C()
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		e.rampUp(runCtx, &wg)
	}()

	var owed, cursor int
	for running := true; running; {
		select {
		case <-ctx.Done():
			running, interrupted = false, true
		case <-end.C():
			running = false
		case <-stormC:
			e.storm()
		case <-churnC:
			owed, cursor = e.churn(owed, cursor)
		}
	}
	e.st.openAtEnd.Store(e.st.open.Load())
	if e.o.expect == expectEcho && e.o.msgInterval > 0 {
		e.st.silent.Store(e.silent())
	}
	stop()
	wg.Wait()
	return interrupted
}

// rampUp starts the slots at -ramp per second.
func (e *engine) rampUp(ctx context.Context, wg *sync.WaitGroup) {
	begin := e.clock.Now()
	for i, s := range e.slots {
		if e.o.ramp > 0 {
			due := time.Duration(float64(i) / float64(e.o.ramp) * float64(time.Second))
			if !e.sleep(ctx, due-e.clock.Now().Sub(begin)) {
				return
			}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.runSlot(ctx, s)
		}()
	}
}

// storm closes every established connection at once.
func (e *engine) storm() {
	e.st.storm(e.clock.Now(), int64(len(e.slots)))
	req := stopRequest{why: endStorm, reset: e.o.stormClose == closeReset}
	for _, s := range e.slots {
		s.mu.Lock()
		s.stormed = true
		s.mu.Unlock()
		if s.stop(req, false) {
			e.st.stormed.Add(1)
		}
	}
	e.st.notify(eventStormed, e.st.stormed.Load())
}

// silent counts the established connections, stalled ones apart, whose last
// echo is older than two -msg-interval and silentSlack.
func (e *engine) silent() int64 {
	limit := 2*e.o.msgInterval + silentSlack
	now := e.clock.Now().Sub(e.start)
	var n int64
	for _, s := range e.slots {
		s.mu.Lock()
		if s.cur != nil && !s.cur.stalled.Load() && now-time.Duration(s.cur.echoed.Load()) > limit {
			n++
		}
		s.mu.Unlock()
	}
	return n
}

// churn closes the share of one churnEvery: -churn percent of -connections
// per minute, in 60000ths of a connection so that nothing is lost to
// rounding.
// Slots that are not established, or are stalled, are passed over.
func (e *engine) churn(owed, cursor int) (int, int) {
	const perConnection = 100 * int(time.Minute/churnEvery)
	owed += e.o.connections * e.o.churn
	n := owed / perConnection
	owed %= perConnection
	req := stopRequest{why: endChurn, reset: e.o.churnClose == closeReset}
	for tried := 0; n > 0 && tried < len(e.slots); tried++ {
		if e.slots[cursor].stop(req, true) {
			n--
			e.st.notify(eventChurned, e.st.churned.Add(1))
		}
		cursor = (cursor + 1) % len(e.slots)
	}
	return owed, cursor
}
