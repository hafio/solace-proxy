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
//
// What a slot rests on (R21, R23, R24, E42):
//
//   - Every slot rests on the VPN result, and so on the active site: rows 2
//     and 3 apply to every slot, "the active site must be known to know which
//     site is the standby" (R23). The result names an active site while that
//     site's value is Up (R21 rule 2, R22), and the value is the reading of
//     the site's resolved node (R19). It ends with that node's Resolved or
//     Held result and with the end of its kept reading (R29): the next round
//     then gives R21 rule 3 and row 3 refuses every slot. So every slot
//     carries the active site's hold deadline (R14 or R30) and the end of its
//     kept reading, and no slot dials once the active site's value is no
//     longer Up.
//   - A standby-site slot rests on the standby site too: its value Standby
//     (R21 rule 2; a kept one until its end, then row 4) and its own result
//     (rows 5 to 8). A kept result whose kept reading of the standby site a
//     reload has ended refuses these slots with signal-lost until the next
//     round (R24, R29, E59), except during a conflict hold whose standby site
//     is in an HA conflict.
//   - An active-site slot does not rest on the standby site: when that is
//     lost the active site stays served (design 4.6, SC57).
//   - During a VPN conflict hold every slot rests on its deadline as well
//     (R30), and the held picture keeps every other rule (R30 point 4), with
//     one exception: a held active site that is in an HA conflict counts Up
//     through a node of its conflict, also past its own deadline (R21 rule 1,
//     R30 point 9). The standby-site slots then follow the picture until the
//     VPN's deadline and take no deadline from that site (SC69); the
//     active-site slots take it by row 8 and refuse by row 5 after it.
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
	// viaConflict: the active site counts Up through the nodes of its HA
	// conflict, not through the reading of its resolved node (see above).
	viaConflict := vpn.ConflictHeld && InHAConflict(active.Result)
	if active.Value.Value != model.ValueUp && !viaConflict {
		// A result of a round names an active site whose value is Up (R21). A
		// reload that lowered the end of the kept reading the result rests on
		// can leave a kept result without it (R27, E59): the next round gives
		// R21 rule 3 and row 3, so until then no slot dials. Past the end of
		// a kept reading the reason is signal-lost (R24).
		return model.RefuseOutcome(model.ReasonSignalLost).
			WithDetail("the reading of site " + string(active.Name) + " has ended")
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
		if standby.Value.Value == model.ValueNone && !(vpn.ConflictHeld && InHAConflict(standby.Result)) {
			// The mirror of the guard on the active site: a reload ended the
			// kept reading that made this the standby site (R24, R29, E59);
			// the next round gives row 4.
			return model.RefuseOutcome(model.ReasonSignalLost).
				WithDetail("the reading of site " + string(standby.Name) + " has ended")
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
		if viaConflict {
			return model.RefuseOutcome(model.ReasonHAConflict).
				WithDetail("site " + string(active.Name) + " counts Up only through the other node of its HA conflict")
		}
		// Otherwise the value is Up (see above) and comes from the site's
		// resolved node by construction (R19); a value that is not the
		// reading of the node dialled is refused, never dialled.
		return model.RefuseOutcome(model.ReasonSignalLost).
			WithDetail("the value of site " + string(active.Name) + " is not the reading of its resolved node")
	}
	// Rows 7 and 8: the deadlines the outcome rests on (R24, E42).
	ds := holdDeadline(chosen.Result, nil)
	onHold := chosen.Result.Kind == model.SiteHeld || vpn.ConflictHeld
	if standbySite && !viaConflict && active.Result.Kind == model.SiteHeld {
		// A standby-site slot rests on the active site's hold as well (see
		// above): from its `until` the active site has no value, and R21 rule
		// 3 refuses every slot with the cause of that hold.
		ds = holdDeadline(active.Result, ds)
		onHold = true
	}
	if vpn.ConflictHeld {
		// During a VPN conflict hold, until its deadline (R30).
		ds = append(ds, Deadline{At: vpn.Deadline, Cause: model.ReasonDRConflict})
	}
	if active.Value.Kept && !(standbySite && viaConflict) {
		// With a kept reading, until it ends (R29): every slot rests on the
		// active site's value, since the active site must be known to know
		// which site is the standby. During a conflict-held picture whose
		// active site is in an HA conflict, the standby-site slots take no
		// deadline from that site (E61, SC69).
		ds = append(ds, Deadline{At: active.Value.KeptUntil, Cause: model.ReasonSignalLost})
	}
	if standbySite && standby.Value.Kept {
		ds = append(ds, Deadline{At: standby.Value.KeptUntil, Cause: model.ReasonSignalLost})
	}
	return dial(model.NodeID{Site: chosen.Name, Name: node}, onHold, ds, vpn.Detail)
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
