package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// stopBound bounds each wait for a piece of the process itself to end (an
// accept loop, the admin endpoint, a connection of a start that failed), on
// the process clock, so that a stuck piece cannot keep the process from
// ending. The waits of the shutdown sequence have their own settings.
const stopBound = 10 * time.Second

// finalBound is how long the shutdown waits, after the close of the rest
// (step 5), for the stopped connections to end. What is still open then is
// the remainder of design 8: most likely a peer reads slowly or not at all.
const finalBound = 2 * time.Second

// The steps of the shutdown, as the log names them.
const (
	stepNotReady      = "not-ready"
	stepPreStop       = "pre-stop-delay"
	stepCloseListener = "close-listeners"
	stepDrain         = "drain"
	stepCloseRest     = "close-rest"
	stepFinalWait     = "final-wait"
	stepTeardown      = "teardown"
)

// onStop registers the teardown of a piece that start has brought up.
func (a *instance) onStop(fn func() error) { a.teardown = append(a.teardown, fn) }

// unwind runs the registered teardowns, last registered first, each once, and
// returns what they report.
func (a *instance) unwind() error {
	var errs []error
	for len(a.teardown) > 0 {
		n := len(a.teardown) - 1
		fn := a.teardown[n]
		a.teardown = a.teardown[:n]
		errs = append(errs, fn())
	}
	return errors.Join(errs...)
}

// stop ends the run: the shutdown sequence of design 8 (shutdown below), then
// every piece comes down in the reverse of the start order -- the accept
// loops, the admin endpoint, the probe rounds, the sockets. The admin
// endpoint and the probe rounds therefore run through the whole sequence.
// The sequence runs once: a second call, also one made while the first runs,
// waits for it and returns its result.
func (a *instance) stop() error {
	a.stopOnce.Do(func() {
		err := a.shutdown()
		a.drained = true
		a.step.Store(stepTeardown)
		a.stopErr = errors.Join(err, a.unwind())
	})
	return a.stopErr
}

// shutdown is design 8's shutdown on the control clock. A setting of 0s skips
// its wait without a timer. The only error is a piece of the process itself
// that did not end, a reload in flight among them; connections still open at
// the end are the remainder and only a WARN.
func (a *instance) shutdown() error {
	// 1. Not ready. This is also the fact that shutdown has started, which a
	// reload attempt tests under its lock: a reload in flight finishes first,
	// and every trigger after it is a logged no-op (design 7).
	a.step.Store(stepNotReady)
	a.ready.draining.Store(true)
	reloadErr := a.rl.quiesce()
	// Read after the wait: a reload that was in flight may have changed them.
	sd := a.conf().Shutdown
	a.log.Info("shutdown: not ready", "step", stepNotReady, "pre_stop_delay", sd.PreStopDelay,
		"drain_timeout", sd.DrainTimeout, "close_spread", sd.CloseSpread)

	// 2. Wait while still accepting: the accept loops, the probe rounds and
	// the state store run on.
	a.step.Store(stepPreStop)
	a.sleep(sd.PreStopDelay)
	a.log.Info("shutdown: waited while still accepting", "step", stepPreStop, "pre_stop_delay", sd.PreStopDelay)

	// 3. Close the listening sockets; the loops that ended on purpose are no
	// longer watched by /healthz, or a long drain would turn it stale.
	a.step.Store(stepCloseListener)
	err := errors.Join(reloadErr, a.bounded("the end of the accept loops", a.closeSockets))
	a.beats.set([]model.Heartbeat{a.runnerBeat, a.watchdogBeat})
	a.log.Info("shutdown: listening sockets closed", "step", stepCloseListener, "listeners", len(a.activeLoops()))

	// 4. Wait for the connections to end.
	a.step.Store(stepDrain)
	openAtStart := a.registry.OpenTotal()
	a.awaitIdle(sd.DrainTimeout)
	openAtEnd := a.registry.OpenTotal()
	a.log.Info("shutdown: drain over", "step", stepDrain, "drain_timeout", sd.DrainTimeout,
		// A connection accepted just before step 3 may be admitted after the
		// first count (design 8), so the difference can be below 0.
		"open_at_start", openAtStart, "ended", max(openAtStart-openAtEnd, 0), "open_at_end", openAtEnd)

	// 5. Close the rest, spread over close_spread, then wait for them.
	a.step.Store(stepCloseRest)
	closed := a.registry.CloseAll(sd.CloseSpread)
	a.step.Store(stepFinalWait)
	a.awaitIdle(finalBound)
	left := a.registry.OpenTotal()
	a.log.Info("shutdown: the rest closed", "step", stepCloseRest, "close_spread", sd.CloseSpread,
		"closed", closed, "open_at_end", left)
	if left > 0 {
		a.log.Warn("shutdown: connections are still open after the close; most likely a peer reads slowly or not at all; the process ends anyway and what they had not taken yet may be lost",
			"open", left, "waited", finalBound)
	}
	return err
}

// closeSockets closes every listening socket and returns when the accept
// loops have ended. Established connections go on.
func (a *instance) closeSockets(context.Context) error {
	var errs []error
	for _, l := range a.allLoops() {
		errs = append(errs, l.Close())
	}
	return errors.Join(errs...)
}

// sleep waits d on the control clock; 0 or less does not wait.
func (a *instance) sleep(d time.Duration) {
	if d <= 0 {
		return
	}
	t := a.p.Clock.NewTimer(d)
	defer t.Stop()
	<-t.C()
}

// awaitIdle waits up to d on the control clock for no connection to be open
// and reports whether none is. A d of 0 or less checks without waiting.
func (a *instance) awaitIdle(d time.Duration) bool {
	if d <= 0 {
		return a.registry.OpenTotal() == 0
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	timer := a.p.Clock.NewTimer(d)
	defer timer.Stop()
	done := make(chan struct{})
	go func() {
		// Wait returns nil when no connection is open; its only error is
		// this wait giving up (ctx is cancelled on return), which the timer
		// branch has reported already.
		_ = a.registry.Wait(ctx)
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-timer.C():
		return false
	}
}

// closeLoops is the teardown of the accept loops. After a shutdown it only
// makes sure the sockets are closed. When a start failed half way it also
// stops every connection and waits, bounded, for them and for the loops.
func (a *instance) closeLoops() error {
	errs := []error{a.bounded("the end of the accept loops", a.closeSockets)}
	if a.drained {
		return errors.Join(errs...)
	}
	// From here on a connection that was accepted but not admitted yet is
	// stopped by the registry at once, so nothing new stays open.
	a.registry.CloseAll(0)
	errs = append(errs,
		a.bounded("the wait for open connections", a.registry.Wait),
		a.bounded("the end of the accept loops and their connections", a.waitLoops))
	return errors.Join(errs...)
}

func (a *instance) waitLoops(context.Context) error {
	for _, l := range a.allLoops() {
		l.Wait()
	}
	return nil
}

// bounded runs fn within stopBound; a wait that runs out is an error that says
// what was still running.
func (a *instance) bounded(what string, fn func(context.Context) error) error {
	ended, err := a.within(fn)
	if !ended {
		return fmt.Errorf("app: %s did not end within %s; the process stops anyway, so a connection or a loop may have been cut", what, stopBound)
	}
	return err
}

// within runs fn and waits for it for at most stopBound on the process clock.
// A wait that runs out cancels the context fn was given, so a fn that honours
// it ends; one that does not is left behind, and ended is false. err is what
// fn returned.
func (a *instance) within(fn func(context.Context) error) (ended bool, err error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	timer := a.p.Clock.NewTimer(stopBound)
	defer timer.Stop()
	done := make(chan error, 1)
	go func() { done <- fn(ctx) }()
	select {
	case err := <-done:
		return true, err
	case <-timer.C():
		return false, nil
	}
}
