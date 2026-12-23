package probe

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// failure is a failed request: its class (R5) and what to log with it. Every
// text in it is safe: broker text has passed model.BrokerText (design 4.1
// step 6) and nothing in it is a credential or a reply body.
type failure struct {
	class model.ProbeResult

	// msg is what failed, for the log line and for errors.
	msg string

	// status is the HTTP status of an auth, redirect or http failure.
	status int

	// attrs are the class specific attributes (design 4.1 failure table).
	attrs []slog.Attr

	// unsent marks a `timeout` of a request that was never sent, because its
	// time limit had passed when it was to start (E36). It is logged as that
	// and not as a broker that did not answer.
	unsent bool

	// unread marks a `parse` of a reply whose body could not be read, such as
	// a connection cut inside it: it is no statement of the broker, so the
	// session cookie is kept.
	unread bool
}

func (f *failure) Error() string { return string(f.class) + ": " + f.msg }

func newFailure(class model.ProbeResult, msg string, attrs ...slog.Attr) *failure {
	return &failure{class: class, msg: model.BrokerText(msg), attrs: attrs}
}

// statusFailure is a failure that carries the HTTP status it was read from.
func statusFailure(class model.ProbeResult, code int, msg string, attrs ...slog.Attr) *failure {
	f := newFailure(class, msg, append(attrs, slog.Int("status", code))...)
	f.status = code
	return f
}

// parseFailure is the class `parse` with the element path or the reason as
// broker text (step 6).
func parseFailure(what string) *failure {
	return newFailure(model.ResultParse, what, slog.String("what", model.BrokerText(what)))
}

// timeoutFailure is the failure of a request that had not ended at its time
// limit (R3, R5), with the step and the page it had reached. The request's
// own timer, its end time and the runner at a tick or a round close all make
// it from the same state, so the WARN is the same whoever found the limit.
func timeoutFailure(st *reqState) *failure {
	step, page := st.reached()
	return newFailure(model.ResultTimeout, "the request timed out at step "+step,
		slog.String("step", step), slog.Int("page", page))
}

// unsentFailure is the failure of a request whose time limit had passed, by
// late, when it was to start: its tick was handled that late (a stall, E36).
// Nothing was sent, so the broker is not what failed.
func unsentFailure(late time.Duration) *failure {
	f := newFailure(model.ResultTimeout, "not sent: the time limit had passed when the request was to start",
		slog.Duration("late", late))
	f.unsent = true
	return f
}

// xmlSpace is the set of XML whitespace characters (step 5 of design 4.1).
const xmlSpace = " \t\r\n"

// trimXML trims leading and trailing XML whitespace.
func trimXML(s string) string { return strings.Trim(s, xmlSpace) }

// withDeadline derives a context that is cancelled with a deadlineError
// after d on the injected clock, so tests drive the request deadline with the
// fake clock (design 4.1: one deadline for the whole request). The returned
// function stops and joins the watcher goroutine; call it when done.
func withDeadline(parent context.Context, clock model.Clock, d time.Duration) (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(parent)
	t := clock.NewTimer(d)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-t.C():
			cancel(deadlineError{})
		case <-stop:
		}
	}()
	return ctx, func() {
		close(stop)
		<-done
		t.Stop()
		cancel(nil)
	}
}

// timedOut reports whether ctx ended because its deadline passed.
func timedOut(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), deadlineError{})
}

// logFailure writes the rate-limited WARN of a failed request (design 4.1
// failure table). The key is bounded: node, request kind and class. A request
// that was never sent has a line and a key of its own, so that it is not read
// as a slow broker and neither line holds the other back (E36).
func (p *Prober) logFailure(spec model.NodeSpec, kind model.ProbeKind, f *failure, elapsed time.Duration) {
	msg := "semp probe failed"
	key := "probe|" + spec.ID().String() + "|" + kind.String() + "|" + f.class.String()
	if f.unsent {
		msg, key = "semp request not sent: its time limit had passed when it was to start", key+"|unsent"
	}
	if !p.d.Limiter.Allow(key) {
		return
	}
	attrs := []slog.Attr{
		slog.String("site", string(spec.Site)),
		slog.String("node", string(spec.Name)),
		slog.String("probe", kind.String()),
		slog.String("class", f.class.String()),
		slog.Duration("elapsed", elapsed),
	}
	attrs = append(attrs, f.attrs...)
	p.log.LogAttrs(context.Background(), slog.LevelWarn, msg, attrs...)
}

// itoa is strconv.Itoa under a shorter name for attribute building.
func itoa(n int) string { return strconv.Itoa(n) }
