package proxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// NewDialer returns the model.Dialer of the data plane: a net.Dialer with
// the timeout and the upstream keepalive of the spec (design 6.4, 11). No
// local address is set on a standard listener, so the kernel picks the
// source port at connect time; a spec with a local IP (the transparent
// dial, 6.7) binds that address with port 0.
func NewDialer() model.Dialer { return netDialer{} }

type netDialer struct{}

func (netDialer) DialContext(ctx context.Context, spec model.DialSpec) (net.Conn, error) {
	d := net.Dialer{
		Timeout:         spec.Timeout,
		KeepAliveConfig: KeepAliveConfig(spec.Keepalive),
		Control:         spec.Control,
	}
	if spec.LocalIP.IsValid() {
		d.LocalAddr = &net.TCPAddr{IP: spec.LocalIP.AsSlice(), Zone: spec.LocalIP.Zone()}
	}
	return d.DialContext(ctx, "tcp", spec.Addr.String())
}

// nodeDial is the dial state of one node: its dial slots in use (design 6.4:
// max_dials_per_node, so a blackholed node cannot take handshake capacity
// from other nodes) and the address that connected last, which is cleared
// when a dial to it fails (E60).
type nodeDial struct {
	slots    atomic.Int64
	lastGood atomic.Pointer[netip.Addr]
}

// dialRequest is one upstream dial of the connection path.
type dialRequest struct {
	listener model.ListenerName
	node     model.NodeID
	// addrs are the node's addresses from the snapshot (design 6.4): the
	// connection path never resolves a name.
	addrs []netip.Addr
	// port is the listener's backend_port, or the node's override.
	port int
	// deadline is the absolute handshake deadline; timeout is dial_timeout.
	deadline  time.Time
	timeout   time.Duration
	keepalive model.KeepaliveLeg
	// stop is the stop handle of the connection: a stop cancels the dial
	// (E60).
	stop *Stopper
}

// dialOrder returns the addresses in the order they are tried: the one that
// connected last first, when the snapshot still lists it, then the others
// in snapshot order (design 6.4: "tried in order, last good first").
func dialOrder(addrs []netip.Addr, lastGood *netip.Addr) []netip.Addr {
	out := make([]netip.Addr, 0, len(addrs))
	if lastGood != nil {
		for _, a := range addrs {
			if a == *lastGood {
				out = append(out, a)
				break
			}
		}
	}
	for _, a := range addrs {
		if len(out) > 0 && a == out[0] {
			continue
		}
		out = append(out, a)
	}
	return out
}

// dialErrorReason is the `reason` label of dial_errors_total for a failed
// dial (design 6.4): refused, timeout, port-exhausted or other. The
// transparent reasons belong to the transparent dial (6.7).
func dialErrorReason(err error) model.DialErrorReason {
	var ne net.Error
	switch {
	case IsRefused(err):
		return model.DialRefused
	case IsPortExhausted(err):
		return model.DialPortExhausted
	case errors.As(err, &ne) && ne.Timeout():
		return model.DialTimeout
	default:
		return model.DialOther
	}
}

// dialShare is the timeout of one dial attempt (design 6.4, E60):
// dial_timeout, and never more than the attempt's share of the time left to
// the handshake deadline. Every attempt but the last gets the time left
// divided by the addresses left, the rule of the prober (E57), so a dead
// address cannot use the whole budget and the next one is still tried; the
// last attempt gets all that is left. left is positive and remaining counts
// this attempt. A share is at least 1 ns: a net.Dialer reads a timeout of 0
// as no timeout.
func dialShare(timeout, left time.Duration, remaining int) time.Duration {
	if remaining > 1 {
		left = max(left/time.Duration(remaining), time.Nanosecond)
	}
	return min(timeout, left)
}

// dial opens the upstream leg (design 6.4): the node's addresses are tried
// in dialOrder, each with its dialShare, all inside the handshake deadline.
// Every failed dial is counted in dial_errors_total under its reason, so a
// connection that tries two addresses in vain counts twice there and once,
// as dial-failed, in connection_rejects_total (design 9: "failed dials to a
// broker node"). The error names every address tried and wraps the causes.
//
// The address that connected last is tried first only while it connects:
// when the dial to it fails it is cleared, so a blackholed address does not
// take the first share of every later connection (E60).
//
// A shutdown stop cancels the dial in flight (E60). That is not a failure of
// the node: no dial error is counted, the address that connected last stays
// and no further address is tried; the caller closes the connection as a
// stopped one (E58).
func (h *Handler) dial(nd *nodeDial, q dialRequest) (*net.TCPConn, error) {
	listener := string(q.listener)
	if len(q.addrs) == 0 {
		h.rec.Inc(model.CounterDialErrors, listener, model.DialOther.String())
		return nil, fmt.Errorf("dial node %s: the snapshot holds no address for it; "+
			"check the node's host name and the DNS lookups of the prober", q.node)
	}
	ctx, cancel := context.WithDeadline(context.Background(), q.deadline)
	defer cancel()
	// The stop runs the cancel while the dial lasts; the registration ends
	// with the dial (E60).
	q.stop.OnStop(cancel)
	defer q.stop.OnStop(nil)
	last := nd.lastGood.Load()
	order := dialOrder(q.addrs, last)
	var errs []error
	for i, addr := range order {
		target := netip.AddrPortFrom(addr, uint16(q.port))
		left := q.deadline.Sub(h.clock.Now())
		if left <= 0 {
			errs = append(errs, fmt.Errorf("dial %s: not tried, the handshake deadline has passed; "+
				"check the node or raise limits.handshake_timeout", target))
			break
		}
		conn, err := h.dialer.DialContext(ctx, model.DialSpec{
			Addr:      target,
			Timeout:   dialShare(q.timeout, left, len(order)-i),
			Keepalive: q.keepalive,
		})
		if err == nil {
			if tc, ok := conn.(*net.TCPConn); ok {
				nd.lastGood.Store(&addr)
				return tc, nil
			}
			// The relay runs on raw *net.TCPConn only (F-G1, F-G5).
			_ = conn.Close()
			err = fmt.Errorf("the dialer returned a %T, the relay needs a *net.TCPConn", conn)
		}
		if q.stop.Stopped() {
			// Stop sets its flag before it runs the cancel, so a dial that the
			// stop cancelled always finds the flag set here.
			return nil, fmt.Errorf("dial node %s: stopped by shutdown at %s: %w", q.node, target, err)
		}
		if last != nil && addr == *last {
			// Only the value this dial started with is cleared, so an address
			// that another connection stored meanwhile stays.
			nd.lastGood.CompareAndSwap(last, nil)
		}
		h.rec.Inc(model.CounterDialErrors, listener, dialErrorReason(err).String())
		errs = append(errs, fmt.Errorf("dial %s: %w", target, err))
	}
	return nil, fmt.Errorf("dial node %s: %w", q.node, errors.Join(errs...))
}
