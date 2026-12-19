package probe

import (
	"context"
	"log/slog"

	"github.com/hafio/solace-proxy/internal/model"
)

// vpnSet is the configured VPN names in config order. It is only used to
// pick entries out of a reply; a name is never sent to a broker (R4).
type vpnSet struct {
	order []model.VPNName
	index map[string]int
}

func newVPNSet(specs []model.VPNSpec) *vpnSet {
	s := &vpnSet{index: make(map[string]int, len(specs))}
	for _, v := range specs {
		if _, dup := s.index[string(v.Name)]; dup {
			continue
		}
		s.index[string(v.Name)] = len(s.order)
		s.order = append(s.order, v.Name)
	}
	return s
}

// vpnAcc collects the entries of the pages of one P2a request (design 4.1
// step 4). Only configured names are tracked, so the memory of a request is
// bounded by the config, not by the reply.
type vpnAcc struct {
	set       *vpnSet
	entries   []model.VPNEntry // by configured order; Kind "" means not seen
	malformed int
}

func newVPNAcc(set *vpnSet) *vpnAcc {
	return &vpnAcc{set: set, entries: make([]model.VPNEntry, len(set.order))}
}

// add folds one page in. A malformed item is skipped and counted: an entry
// without `name` or without `local-status` (an empty local-status is a
// reading, R20), and a second entry of a configured name, in this page or an
// earlier one (E27: the first wins). A configured VPN whose first entry was
// malformed reads not-up through Kind ReadingMalformed (E24). A duplicate
// with another local-status also logs a rate-limited WARN.
func (a *vpnAcc) add(p *Prober, spec model.NodeSpec, entries []vpnXML) {
	for _, e := range entries {
		name := trimXML(deref(e.Name))
		if name == "" {
			a.malformed++
			continue
		}
		i, configured := a.set.index[name]
		if !configured {
			// Names that are not configured, such as #config-sync, are
			// dropped (R4); an entry that lacks local-status is still a
			// malformed item of the reply.
			if e.LocalStatus == nil {
				a.malformed++
			}
			continue
		}
		prev := a.entries[i]
		if prev.Kind != "" {
			a.malformed++
			if e.LocalStatus != nil && prev.Kind == model.ReadingText &&
				model.BrokerText(trimXML(*e.LocalStatus)) != prev.LocalStatus {
				p.warnDuplicate(spec, name, prev.LocalStatus, trimXML(*e.LocalStatus))
			}
			continue
		}
		cur := model.VPNEntry{VPN: a.set.order[i]}
		if e.LocalStatus == nil {
			a.malformed++
			cur.Kind = model.ReadingMalformed
		} else {
			cur.Kind = model.ReadingText
			cur.LocalStatus = model.BrokerText(trimXML(*e.LocalStatus))
			cur.DownReason = model.BrokerText(deref(e.DownReason))
			cur.Enabled = model.BrokerText(deref(e.Enabled))
			cur.Operational = model.BrokerText(deref(e.Operational))
			cur.LocallyConfigured = model.BrokerText(deref(e.LocallyConfigured))
		}
		a.entries[i] = cur
	}
}

// result returns one entry per configured VPN, in config order; a VPN that
// no page listed is absent (R4, R20).
func (a *vpnAcc) result() []model.VPNEntry {
	out := make([]model.VPNEntry, len(a.entries))
	for i, e := range a.entries {
		if e.Kind == "" {
			e = model.VPNEntry{VPN: a.set.order[i], Kind: model.ReadingAbsent}
		}
		out[i] = e
	}
	return out
}

func (p *Prober) warnDuplicate(spec model.NodeSpec, vpn, first, second string) {
	if !p.d.Limiter.Allow("duplicate|" + spec.ID().String()) {
		return
	}
	p.log.LogAttrs(context.Background(), slog.LevelWarn, "vpn entry repeated with another local-status",
		slog.String("site", string(spec.Site)),
		slog.String("node", string(spec.Name)),
		slog.String("vpn", model.BrokerText(vpn)),
		slog.String("first", model.BrokerText(first)),
		slog.String("repeated", model.BrokerText(second)),
	)
}
