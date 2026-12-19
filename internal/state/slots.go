package state

import "github.com/hafio/solace-proxy/internal/model"

// SlotsOf computes the four slots of a VPN (design 4.6, 5): the resolver
// always computes all of them, so a route's selector is only an index into
// existing state. side returns what a slot reads of a site of the group.
func SlotsOf(vpn model.VPNResult, side func(model.SiteName) SiteSide) [model.SlotCount]model.RouteOutcome {
	var active, standby SiteSide
	if vpn.ActiveSite != "" {
		active = side(vpn.ActiveSite)
	}
	if vpn.StandbySite != "" {
		standby = side(vpn.StandbySite)
	}
	var out [model.SlotCount]model.RouteOutcome
	for _, s := range model.AllSlots() {
		out[s] = SlotOutcome(s, vpn, active, standby)
	}
	return out
}

// SelectionKind says what a route's selector indexes.
type SelectionKind int

const (
	// SelectSlot: one of the four slots of the route's VPN (dr mode).
	SelectSlot SelectionKind = iota
	// SelectSite: the resolved or standby node of one site, with no VPN: the
	// one site in ha mode, or a named site (design 5).
	SelectSite
	// SelectNoStandbySite: the route asks for the standby site in ha mode,
	// which has one site and no standby site (R23 row 4).
	SelectNoStandbySite
)

// Selection is what a route's selector indexes (design 5): a slot of its
// VPN, or a node of a site.
type Selection struct {
	Kind SelectionKind
	VPN  model.VPNName
	Slot model.Slot
	Site model.SiteName
	Node model.Selector
}

// SelectionOf maps a route to its selection. In ha mode there is one site
// (only) and no VPN: the slots are active and standby of that site, and rows
// 1 and 5 to 8 of R23 apply. A route that names a site carries no VPN and
// reads that site's HA result alone. Every other route picks a slot of its
// VPN.
func SelectionOf(mode model.Mode, only model.SiteName, spec model.RouteSpec) Selection {
	t := spec.Target
	if t == (model.Target{}) {
		// The zero selector is the default, {active, active} (design 5).
		t = model.DefaultTarget()
	}
	if t.NamesSite() {
		return Selection{Kind: SelectSite, Site: model.SiteName(t.Site), Node: t.Node}
	}
	if mode == model.ModeHA {
		if t.Site == string(model.SelectorStandby) {
			return Selection{Kind: SelectNoStandbySite}
		}
		return Selection{Kind: SelectSite, Site: only, Node: t.Node}
	}
	slot, _ := t.Slot()
	return Selection{Kind: SelectSlot, VPN: spec.VPN, Slot: slot}
}
