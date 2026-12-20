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

// run makes one request of the given kind under one deadline: name
// resolution, connect, handshake, send, reply, and for P2a every page (R3,
// R4). The deadline is limit, a time on the injected clock that the runner
// counts from the request's tick (R3); start is when the runner started the
// request. A request that times out has ended at its limit, whenever its
// timer fired and whoever saw it first: the runner gives an expired request
// the same result (runner.expire).
func (nc *nodeClient) run(parent context.Context, kind model.ProbeKind, start, limit time.Time) requestResult {
	res := requestResult{kind: kind, start: start}
	ctx, stop := withDeadline(parent, nc.p.d.Clock, limit.Sub(nc.p.d.Clock.Now()))
	defer stop()
	st := &reqState{step: "resolve", req: ctx, deadline: limit}
	ctx = context.WithValue(ctx, stateKey{}, st)
	var f *failure
	switch kind {
	case model.ProbeMessageVPN:
		res.p2a, res.malformed, f = nc.p2a(ctx, st)
	default:
		res.p1, f = nc.p1(ctx, st)
	}
	res.end = nc.p.d.Clock.Now()
	switch {
	case f == nil:
		res.result = model.ResultOK
	case ctx.Err() != nil && !timedOut(ctx):
		res.cancelled = true
		res.result = f.class
		res.fail = f
	default:
		res.result = f.class
		res.fail = f
		if f.class == model.ResultTimeout {
			res.end = limit
		}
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
