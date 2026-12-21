package app

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// stopBound bounds each wait of the stop, on the process clock, so that a
// stuck connection, accept loop or endpoint cannot keep the process from
// ending. WO-13b replaces the figure with the shutdown settings of design 8
// (pre_stop_delay, drain_timeout, close_spread).
const stopBound = 10 * time.Second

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

// stop ends the run: /readyz turns to "draining", then every piece comes down
// in the reverse of the start order -- the accept loops and the connections,
// the admin endpoint, the probe rounds, the sockets. Each wait is bounded.
// This is the stop that WO-13a needs; design 8's shutdown sequence (WO-13b)
// replaces its body.
func (a *instance) stop() error {
	a.ready.draining.Store(true)
	return a.unwind()
}

// closeLoops closes the listening sockets, stops every open connection and
// waits, bounded, for them and for the accept loops to end.
func (a *instance) closeLoops() error {
	var errs []error
	for _, l := range a.loops {
		errs = append(errs, l.Close())
	}
	// From here on a connection that was accepted but not admitted yet is
	// stopped by the registry at once, so nothing new stays open.
	a.registry.CloseAll(0)
	errs = append(errs,
		a.bounded("the wait for open connections", a.registry.Wait),
		a.bounded("the end of the accept loops", a.waitLoops))
	return errors.Join(errs...)
}

func (a *instance) waitLoops(context.Context) error {
	for _, l := range a.loops {
		l.Wait()
	}
	return nil
}

// bounded runs fn and waits for it for at most stopBound on the process
// clock. A wait that runs out cancels the context fn was given, so a fn that
// honours it ends; one that does not is left behind and the error says what
// was still running.
func (a *instance) bounded(what string, fn func(context.Context) error) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	timer := a.p.Clock.NewTimer(stopBound)
	defer timer.Stop()
	done := make(chan error, 1)
	go func() { done <- fn(ctx) }()
	select {
	case err := <-done:
		return err
	case <-timer.C():
		return fmt.Errorf("app: %s did not end within %s; the process stops anyway, so a connection or a loop may have been cut", what, stopBound)
	}
}
