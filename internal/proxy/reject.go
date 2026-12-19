package proxy

import (
	"context"
	"log/slog"
	"net"
	"net/netip"
	"strconv"

	"github.com/hafio/solace-proxy/internal/model"
)

// logComponent is the `component` attribute of every log line of the data
// plane (design 9: one component attribute per line).
const logComponent = "proxy"

// rejection is one connection that the accept path resets before the relay
// (design 6.1).
type rejection struct {
	listener model.ListenerName
	reason   model.RejectReason
	// client is the peer address the allow-list and the caps saw.
	client netip.AddrPort
	// sourceCheck marks the resets of the source checks (source-denied, 6.2):
	// they increment only connection_rejects_total, never connections_total.
	sourceCheck bool
	// route is set once the route is known.
	route    model.RouteID
	hasRoute bool
	// sni is the server name of the ClientHello, when the peek read one. It
	// is client input: it reaches the log only through model.SNIText, as a
	// quoted attribute, and never a metric label (design 6.3).
	sni    string
	hasSNI bool
	// node is set once the route named a node.
	node    model.NodeID
	hasNode bool
	// cause is the failure behind the reason, when there is one. Its text
	// passes model.BrokerText.
	cause error
	// policy is log.connections of the configuration in force.
	policy model.LogConnections
}

// rejecter resets connections with a reason: it counts the reject and writes
// the rate-limited log line (design 6.1, 6.5, 9). The registry only returns
// the reason of a cap; counting and logging are here (E56).
type rejecter struct {
	rec     model.Recorder
	log     *slog.Logger
	limiter model.LogLimiter
}

// reject resets the client and accounts for it. The reset is abortive
// (SetLinger(0), design 12), so the client sees a reset and not a clean end
// (R25: a refusal accepts and resets at once).
func (r *rejecter) reject(c *net.TCPConn, x rejection) {
	// Counted first, so that whoever sees the reset finds it counted.
	r.account(x)
	resetConn(c)
}

// account counts one reject and writes its log line.
func (r *rejecter) account(x rejection) {
	listener := string(x.listener)
	r.rec.Inc(model.CounterConnectionRejects, listener, x.reason.String())
	if !x.sourceCheck {
		r.rec.Inc(model.CounterConnections, listener, model.ConnectionRejected.String())
	}
	level := rejectLevel(x.reason, x.policy)
	if !r.log.Enabled(context.Background(), level) {
		return
	}
	// Rejection lines are rate-limited per listener and reason (design 6.5);
	// both come from config and a fixed list, so the keys are bounded. The
	// counters carry the totals.
	if !r.limiter.Allow("reject|" + listener + "|" + x.reason.String()) {
		return
	}
	attrs := []slog.Attr{
		slog.String("listener", listener),
		slog.String("reason", x.reason.String()),
		slog.String("client", x.client.String()),
	}
	if x.hasRoute {
		attrs = append(attrs, slog.String("route", string(x.route.Route)))
	}
	if x.hasNode {
		attrs = append(attrs, slog.String("node", x.node.String()))
	}
	if x.hasSNI {
		attrs = append(attrs, slog.String("sni", sniAttr(x.sni)))
	}
	if x.cause != nil {
		attrs = append(attrs, slog.String("error", model.BrokerText(x.cause.Error())))
	}
	r.log.LogAttrs(context.Background(), level, "connection rejected", attrs...)
}

// rejectLevel is the level of a reject line (design 9): a reset by a cap or
// by a full slot pool is WARN; every other reject is a per-connection line,
// DEBUG, which log.connections `errors` and `all` raise to INFO.
func rejectLevel(reason model.RejectReason, policy model.LogConnections) slog.Level {
	switch reason {
	case model.RejectCapGlobal, model.RejectCapListener, model.RejectCapSource,
		model.RejectPeekSlots, model.RejectDialSlots:
		return slog.LevelWarn
	}
	if policy == model.LogConnectionsErrors || policy == model.LogConnectionsAll {
		return slog.LevelInfo
	}
	return slog.LevelDebug
}

// sniAttr is the SNI value as a log attribute: cut to 255 bytes with invalid
// UTF-8 replaced (model.SNIText) and quoted, so that no byte of the client
// can shape the log line (design 6.3, 10).
func sniAttr(name string) string {
	return strconv.Quote(model.SNIText(name))
}

// resetConn closes c abortively: SetLinger(0) and Close, a reset on the wire
// (design 12). The errors say that the socket is closed already.
func resetConn(c *net.TCPConn) {
	_ = c.SetLinger(0)
	_ = c.Close()
}
