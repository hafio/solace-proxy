package probe

import (
	"context"
	"log/slog"
	"net/netip"
	"sync"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// dnsName is one name of a node to resolve.
type dnsName struct {
	host  string
	probe bool // the name is probe_host
}

// dnsLoop is the DNS task (design 4.1): `host` and `probe_host` of every node
// are resolved every dns_refresh, outside the round's critical path, each
// lookup under probes.semp.timeout. It resolves once at start and again at
// each reload.
func (p *Prober) dnsLoop(ctx context.Context) {
	for {
		p.refreshDNS(ctx)
		t := p.d.Clock.NewTimer(p.current().s.Probes.DNSRefresh)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C():
		case <-p.dnsKick:
			t.Stop()
		}
	}
}

// refreshDNS looks every name up, in parallel, and joins the lookups before
// it returns.
func (p *Prober) refreshDNS(ctx context.Context) {
	timeout := p.current().s.Probes.Semp.Timeout
	var wg sync.WaitGroup
	for _, ns := range p.nodeStates() {
		names := []dnsName{{host: ns.spec.Host}}
		if ns.spec.ProbeHost != "" {
			names = append(names, dnsName{host: ns.spec.ProbeHost, probe: true})
		}
		for _, n := range names {
			wg.Add(1)
			go func() {
				defer wg.Done()
				p.lookupOne(ctx, ns, n, timeout)
			}()
		}
	}
	wg.Wait()
}

// lookupOne resolves one name under the deadline. A failed lookup keeps the
// last good addresses and logs a WARN; a node whose name never resolved also
// logs an ERROR (SC30).
func (p *Prober) lookupOne(ctx context.Context, ns *nodeState, n dnsName, timeout time.Duration) {
	if a, err := netip.ParseAddr(n.host); err == nil { // an IP literal needs no lookup and no deadline
		ns.addrs.record(n.probe, []netip.Addr{a}, p.d.Clock.Now())
		return
	}
	lctx, stop := withDeadline(ctx, p.d.Clock, timeout)
	defer stop()
	addrs, err := lookup(lctx, p.d.Resolver, n.host)
	if err == nil {
		ns.addrs.record(n.probe, addrs, p.d.Clock.Now())
		return
	}
	if ctx.Err() != nil { // shutdown: not a lookup failure
		return
	}
	text := model.BrokerText(err.Error())
	if timedOut(lctx) {
		text = "the lookup timed out after " + timeout.String()
	}
	ns.addrs.fail(text)
	id := ns.spec.ID().String()
	attrs := []slog.Attr{
		slog.String("site", string(ns.spec.Site)),
		slog.String("node", string(ns.spec.Name)),
		slog.String("host", model.BrokerText(n.host)),
		slog.String("error", text),
	}
	if p.d.Limiter.Allow("dns|" + id + "|" + n.host) {
		p.log.LogAttrs(context.Background(), slog.LevelWarn, "dns lookup failed", attrs...)
	}
	if !ns.addrs.resolved() && p.d.Limiter.Allow("dns-never|"+id) {
		p.log.LogAttrs(context.Background(), slog.LevelError, "node name never resolved", attrs...)
	}
}
