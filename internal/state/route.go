package state

import (
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// Deadline is one deadline a Dial outcome rests on, with the reason a
// connection past it gets (R24): signal-lost for the hold of R14 and the end
// of a kept reading (R29), ha-conflict or dr-conflict for the conflict hold
// (R30).
type Deadline struct {
	At    time.Time
	Cause model.RefusalReason
}

// causeRank orders the causes of deadlines that fall at the same moment
// (R24, E42, O5 item 29): the conflict reason wins over signal-lost. Between
// the two conflict reasons the documents name no order; dr-conflict is taken
// first, because past both deadlines R23 row 2 (dr-conflict) comes before
// row 5 (ha-conflict).
func causeRank(r model.RefusalReason) int {
	switch r {
	case model.ReasonDRConflict:
		return 0
	case model.ReasonHAConflict:
		return 1
	}
	return 2
}

// Earliest returns the deadline a route outcome carries (E42): the earliest
// of those it rests on, and on a tie the one with the conflict reason. ok is
// false when there is none.
func Earliest(ds []Deadline) (best Deadline, ok bool) {
	for _, d := range ds {
		switch {
		case !ok, d.At.Before(best.At):
			best, ok = d, true
		case d.At.Equal(best.At) && causeRank(d.Cause) < causeRank(best.Cause):
			best = d
		}
	}
	return best, ok
}

// SiteSide is what a route reads of one site (R23): its result, its standby
// node and, for a slot of a VPN, the VPN's value there.
type SiteSide struct {
	Name    model.SiteName
	Result  model.SiteResult
	Standby model.NodeName
	// Value is the VPN's value at the site; the zero value for a route that
	// carries no VPN (ha mode, a named site).
	Value model.VPNSiteValue
}

// dial builds the Dial outcome of rows 7 and 8 with its deadline (E42).
func dial(node model.NodeID, onHold bool, ds []Deadline, detail string) model.RouteOutcome {
	d, _ := Earliest(ds)
	o := model.DialOutcome(node, d.At, d.Cause).WithDetail(detail)
	if onHold {
		// Route state held: the outcome rests on a hold of either kind
		// (design 9).
		o = o.WithHold()
	}
	return o
}

// holdDeadline is the deadline of row 8: the `until` of a Held site result,
// with its cause (R14 or R30).
func holdDeadline(r model.SiteResult, ds []Deadline) []Deadline {
	if r.Kind == model.SiteHeld {
		ds = append(ds, Deadline{At: r.Until, Cause: r.Cause})
	}
	return ds
}

// NodeOutcome is R23 rows 5 to 8 for a route that carries no VPN: a slot of
// the one site in ha mode, or a route that names a site. sel picks the site's
// resolved node or its standby node.
func NodeOutcome(sel model.Selector, site SiteSide) model.RouteOutcome {
	if site.Result.Kind == model.SiteUnresolved {
		// Row 5: the chosen site's result is Unresolved(r).
		return model.RefuseOutcome(site.Result.Reason).
			WithDetail("site " + string(site.Name) + " is unresolved")
	}
	node := site.Result.Node
	if sel == model.SelectorStandby {
		if site.Standby == "" {
			// Row 6: the slot needs the standby node and there is none (R15).
			return model.RefuseOutcome(model.ReasonStandbyUnavailable).
				WithDetail("site " + string(site.Name) + " has no standby node")
		}
		node = site.Standby
	}
	// Rows 7 and 8: dial; a Held site until its `until`. The row 8 deadline
	// applies to the standby node too, since a standby node exists only
	// while its site has a resolved node.
	return dial(model.NodeID{Site: site.Name, Name: node},
		site.Result.Kind == model.SiteHeld, holdDeadline(site.Result, nil),
		"site "+string(site.Name))
}

// SlotOutcome is R23 rows 2 to 8 for one slot of a VPN (dr mode). active and
// standby are the sides of the VPN result's active and standby site; a side
// the result does not name is not read.
func SlotOutcome(slot model.Slot, vpn model.VPNResult, active, standby SiteSide) model.RouteOutcome {
	if vpn.Reason == model.ReasonDRConflict {
		// Row 2: applies to every slot bound to the VPN, the standby slots
		// included (O5 item 16).
		return model.RefuseOutcome(model.ReasonDRConflict).WithDetail(vpn.Detail)
	}
	if vpn.ActiveSite == "" {
		// Row 3: the VPN result has no active site (R21 rules 3 and 4).
		return model.RefuseOutcome(vpn.Reason).WithDetail(vpn.Detail)
	}
	standbySite := slot == model.SlotStandbyActive || slot == model.SlotStandbyStandby
	standbyNode := slot == model.SlotActiveStandby || slot == model.SlotStandbyStandby
	chosen := active
	if standbySite {
		if vpn.StandbySite == "" {
			// Row 4: the slot needs the standby site and there is none.
			return model.RefuseOutcome(model.ReasonStandbyUnavailable).
				WithDetail("the VPN has no standby site")
		}
		chosen = standby
	}
	if chosen.Result.Kind == model.SiteUnresolved {
		// Row 5: reached by a VPN-bound slot only during a DR conflict hold
		// whose held site is Unresolved(ha-conflict) (R30 point 9).
		return model.RefuseOutcome(chosen.Result.Reason).
			WithDetail("site " + string(chosen.Name) + " is unresolved")
	}
	node := chosen.Result.Node
	if standbyNode {
		if chosen.Standby == "" {
			// Row 6: the slot needs the standby node and there is none (R15;
			// none in an HA conflict round, R30 point 7).
			return model.RefuseOutcome(model.ReasonStandbyUnavailable).
				WithDetail("site " + string(chosen.Name) + " has no standby node")
		}
		node = chosen.Standby
	}
	if slot == model.SlotActiveActive && (active.Value.Value != model.ValueUp || active.Value.Node != node) {
		// R19: the default slot dials only a node whose own reading is Up.
		// During a DR conflict hold whose held active site counts Up only
		// through the other node of its HA conflict, the route resets with
		// ha-conflict (R23, R21 rule 1).
		if vpn.ConflictHeld && InHAConflict(active.Result) {
			return model.RefuseOutcome(model.ReasonHAConflict).
				WithDetail("site " + string(active.Name) + " counts Up only through the other node of its HA conflict")
		}
		// Otherwise the active site's value is Up by construction (R21). A
		// reload that lowered the end of the kept reading the result rests on
		// can leave a kept result without it (R27): past the end of a kept
		// reading the reason is signal-lost (R24).
		return model.RefuseOutcome(model.ReasonSignalLost).
			WithDetail("the reading of site " + string(active.Name) + " has ended")
	}
	// Rows 7 and 8: the deadlines the outcome rests on (R24, E42).
	ds := holdDeadline(chosen.Result, nil)
	if vpn.ConflictHeld {
		// During a VPN conflict hold, until its deadline (R30).
		ds = append(ds, Deadline{At: vpn.Deadline, Cause: model.ReasonDRConflict})
	}
	if active.Value.Kept {
		// With a kept reading, until it ends (R29): every slot rests on the
		// active site's value, since the active site must be known to know
		// which site is the standby.
		ds = append(ds, Deadline{At: active.Value.KeptUntil, Cause: model.ReasonSignalLost})
	}
	if standbySite && standby.Value.Kept {
		ds = append(ds, Deadline{At: standby.Value.KeptUntil, Cause: model.ReasonSignalLost})
	}
	return dial(model.NodeID{Site: chosen.Name, Name: node},
		chosen.Result.Kind == model.SiteHeld || vpn.ConflictHeld, ds, vpn.Detail)
}

// ApplyStarting is R23 row 1 (R26, R27; O5 item 27): while starting is true
// -- warm-up, or the route's VPN was added by a reload and no round has been
// published since -- an outcome that is not a dial resets with starting,
// whatever its reason; a route that resolves to a dial is served.
func ApplyStarting(o model.RouteOutcome, starting bool) model.RouteOutcome {
	if starting && !o.IsDial() {
		return model.RefuseOutcome(model.ReasonStarting).WithDetail(o.Detail)
	}
	return o
}
