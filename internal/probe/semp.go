package probe

import (
	"context"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// requestResult is what one request of one kind came to.
type requestResult struct {
	kind      model.ProbeKind
	result    model.ProbeResult
	start     time.Time
	end       time.Time
	p1        model.P1Outcome  // with result ok, redundancy kind
	p2a       model.P2aOutcome // with result ok, message-vpn kind
	malformed int
	fail      *failure
	cancelled bool // the request was cancelled from outside: drop the result
}

func (r requestResult) duration() time.Duration { return r.end.Sub(r.start) }

// p1Outcome is the record of design 4.10 for a P1 request.
func (r requestResult) p1Outcome() model.P1Outcome {
	if r.result == model.ResultOK {
		o := r.p1
		o.Duration, o.End = r.duration(), r.end
		return o
	}
	return model.P1Outcome{Result: r.result, Duration: r.duration(), End: r.end}
}

// p2aOutcome is the record of design 4.10 for a P2a request.
func (r requestResult) p2aOutcome() model.P2aOutcome {
	if r.result == model.ResultOK {
		o := r.p2a
		o.Duration, o.End = r.duration(), r.end
		return o
	}
	return model.P2aOutcome{Result: r.result, Duration: r.duration(), End: r.end}
}

// timeoutResult is the result of a request that had not ended at its limit:
// `timeout`, ended at the limit (R3). It carries no reading: what a P2a
// request had read of its pages is dropped with it (R4). It is the same
// value whoever found the limit -- the request's own timer, its end time, or
// the runner at a tick or a round close (runner.expire). A start after the
// limit is clamped to it, so that no duration is negative (E36).
func timeoutResult(kind model.ProbeKind, start, limit time.Time, f *failure) requestResult {
	if start.After(limit) {
		start = limit
	}
	return requestResult{kind: kind, result: model.ResultTimeout, start: start, end: limit, fail: f}
}

// run makes one request of the given kind under one deadline: name
// resolution, connect, handshake, send, reply, and for P2a every page (R3,
// R4). The deadline is the limit of st, a time on the injected clock that the
// runner counts from the request's tick (R3); start is when the runner
// started the request.
//
// The result is judged by the request's own times, not by which timer or
// goroutine ran first: a request that has not ended at its limit, by an
// answer or by a failure, is a `timeout` ended at the limit, also when its
// timer was late and the answer came in after it. A request whose limit has
// passed when it gets to run sends nothing (its tick was handled late, E36).
func (nc *nodeClient) run(parent context.Context, kind model.ProbeKind, st *reqState, start time.Time) requestResult {
	clock, limit := nc.p.d.Clock, st.deadline
	left := limit.Sub(clock.Now())
	if left <= 0 {
		return timeoutResult(kind, start, limit, unsentFailure(-left))
	}
	res := requestResult{kind: kind, start: start}
	ctx, stop := withDeadline(parent, clock, left)
	defer stop()
	st.req, st.kind = ctx, kind
	ctx = context.WithValue(ctx, stateKey{}, st)
	var f *failure
	switch kind {
	case model.ProbeMessageVPN:
		res.p2a, res.malformed, f = nc.p2a(ctx, st)
	default:
		res.p1, f = nc.p1(ctx, st)
	}
	res.end = clock.Now()
	// A session cookie works when the broker accepted every post of the
	// request. What is found after that -- a reply that cannot be used once
	// decoded, a paging check, the limit passed -- does not take it back.
	if id := st.proof(); id != 0 {
		nc.session.proved(id, kind)
	}
	switch {
	case f != nil && ctx.Err() != nil && !timedOut(ctx):
		res.cancelled = true
		res.result = f.class
		res.fail = f
	case res.end.After(limit) || (f != nil && f.class == model.ResultTimeout):
		return timeoutResult(kind, start, limit, timeoutFailure(st))
	case f == nil:
		res.result = model.ResultOK
	default:
		res.result = f.class
		res.fail = f
	}
	return res
}

// p1 asks `show redundancy` (design 4.1).
func (nc *nodeClient) p1(ctx context.Context, st *reqState) (model.P1Outcome, *failure) {
	var doc p1Doc
	if f := nc.fetch(ctx, st, bodyRedundancy, 1, &doc); f != nil {
		return model.P1Outcome{}, f
	}
	return nc.p.readP1(nc.spec, &doc)
}

// p2a asks `show message-vpn *` and follows the paging cookie to the last
// page under the one deadline (R4, design 4.1 paging rule).
func (nc *nodeClient) p2a(ctx context.Context, st *reqState) (model.P2aOutcome, int, *failure) {
	acc := newVPNAcc(nc.vpns)
	body, prev := bodyMessageVPN, ""
	for page := 1; ; page++ {
		var doc p2aDoc
		if f := nc.fetch(ctx, st, body, page, &doc); f != nil {
			return model.P2aOutcome{}, acc.malformed, f
		}
		if doc.VPNs == nil {
			return model.P2aOutcome{}, acc.malformed, parseFailure("rpc-reply/rpc/show/message-vpn is missing")
		}
		acc.add(nc.p, nc.spec, doc.VPNs.Entries)
		if doc.Cookie == nil || trimXML(doc.Cookie.Inner) == "" {
			break
		}
		if page >= maxPages {
			return model.P2aOutcome{}, acc.malformed, parseFailure("the reply has more than 100 pages")
		}
		next, f := checkCookie(doc.Cookie.Inner)
		if f != nil {
			return model.P2aOutcome{}, acc.malformed, f
		}
		if next == prev {
			return model.P2aOutcome{}, acc.malformed, parseFailure("more-cookie repeats the previous cookie")
		}
		body, prev = next, next
	}
	return model.P2aOutcome{Result: model.ResultOK, Entries: acc.result(), Malformed: acc.malformed}, acc.malformed, nil
}
