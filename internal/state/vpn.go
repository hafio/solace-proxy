package state

import (
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// conflictDetail is the fixed detail of R21 rule 1.
const conflictDetail = "two active sites, or a VPN not replicated at either; see `pinned_site`"

// ReadingValue is the value of one reading (R20): Up is Up, Standby is
// Standby; Down, Disabled, Unconfigured, any other text, an empty text, a
// malformed entry and absence from a complete reply are not-up (E24, E34).
// The text is trimmed of surrounding whitespace and compared exactly and
// case-sensitively (E26); it is never interpreted (H31).
func ReadingValue(e model.VPNEntry) model.VPNValue {
	if e.Kind != model.ReadingText {
		return model.ValueNotUp
	}
	switch model.LocalStatus(strings.TrimSpace(e.LocalStatus)) {
	case model.LocalStatusUp:
		return model.ValueUp
	case model.LocalStatusStandby:
		return model.ValueStandby
	}
	return model.ValueNotUp
}

// CurrentReadings builds a node's readings from a P2a answer of the round
// (R4, R20, R29): one per configured VPN that the request asked about,
// current, with the end they keep when the list stops answering, tick + keep
// (fall * interval + hold with the values in force at this tick). A VPN that
// the complete reply does not list, or every VPN when the list is empty, has
// an entry that says so and reads as absent (E34). A configured VPN without
// an entry was not asked about, since a reload added it after the request was
// started: it gets no reading (R27). Names not configured are ignored (R4);
// the first entry of a name wins (E27).
func CurrentReadings(vpns []model.VPNSpec, p2a model.P2aOutcome, tick time.Time, keep time.Duration) []model.Reading {
	out := make([]model.Reading, 0, len(vpns))
	for _, v := range vpns {
		for _, e := range p2a.Entries {
			if e.VPN == v.Name {
				out = append(out, model.Reading{
					VPNEntry:    e,
					Value:       ReadingValue(e),
					Current:     true,
					LastCurrent: tick,
					KeptUntil:   tick.Add(keep),
				})
				break
			}
		}
	}
	return out
}

// KeptReadings returns the readings of a node whose P2a did not answer in
// the round: the last ones, marked kept (R29). Their end stays the one stored
// when they were last current.
func KeptReadings(prev []model.Reading) []model.Reading {
	out := make([]model.Reading, len(prev))
	for i, r := range prev {
		r.Current = false
		out[i] = r
	}
	return out
}

// EndKept returns the readings of a node that has stopped being its site's
// resolved node (R29, design 4.6): a reading that is kept and has not ended
// gets the tick as its end, so it is not in force again when the node is the
// resolved node again. A current reading and a reading that has ended stay as
// they are; every reading stays for /status.
func EndKept(prev []model.Reading, tick time.Time) []model.Reading {
	out := make([]model.Reading, len(prev))
	for i, r := range prev {
		if !r.Current && r.KeptUntil.After(tick) {
			r.KeptUntil = tick
		}
		out[i] = r
	}
	return out
}

// FindReading returns a node's reading of one VPN; ok is false when the node
// never answered P2a for it, or was not asked about it yet (R27).
func FindReading(rs []model.Reading, vpn model.VPNName) (model.Reading, bool) {
	for _, r := range rs {
		if r.VPN == vpn {
			return r, true
		}
	}
	return model.Reading{}, false
}

// InForce reports whether a reading counts at tick (R29): it is current, or
// kept and its end is after the tick.
func InForce(r model.Reading, tick time.Time) bool {
	return r.Current || r.KeptUntil.After(tick)
}

// ReadsUp reports whether a node reads the VPN Up at tick, current or kept
// until its end (R29). R21 rule 1 uses it for the nodes of an HA conflict
// (R30 point 9), whether or not the node is the resolved node.
func ReadsUp(rs []model.Reading, vpn model.VPNName, tick time.Time) bool {
	r, ok := FindReading(rs, vpn)
	return ok && r.Value == model.ValueUp && InForce(r, tick)
}

// SiteValue is the value of a VPN at a site (R19, R20, R29): the reading of
// the site's resolved node in its own reply, current or kept. It is none
// when the site has no resolved node, when that node never answered P2a for
// the VPN, or when its kept reading has ended.
func SiteValue(site model.SiteName, result model.SiteResult, readings []model.Reading, vpn model.VPNName, tick time.Time) model.VPNSiteValue {
	none := model.VPNSiteValue{Site: site, Value: model.ValueNone}
	node, ok := result.ResolvedNode()
	if !ok {
		return none
	}
	r, ok := FindReading(readings, vpn)
	if !ok || !InForce(r, tick) {
		return none
	}
	v := model.VPNSiteValue{Site: site, Value: r.Value, Node: node}
	if !r.Current {
		v.Kept, v.KeptUntil = true, r.KeptUntil
	}
	return v
}

// InHAConflict reports whether a site result is that of an HA conflict
// round, held or refused: Held by R30 or Unresolved(ha-conflict) (R21 rule
// 1, R30 point 9).
func InHAConflict(r model.SiteResult) bool {
	switch r.Kind {
	case model.SiteHeld:
		return r.Cause == model.ReasonHAConflict
	case model.SiteUnresolved:
		return r.Reason == model.ReasonHAConflict
	}
	return false
}

// VPNSite is what R21 reads of one site for one VPN.
type VPNSite struct {
	Name   model.SiteName
	Value  model.VPNSiteValue
	Result model.SiteResult
	// ConflictUp is true when the site is in an HA conflict (InHAConflict,
	// its episode open) and a node of its conflict reads the VPN Up, current
	// or kept: the site then counts as Up in R21 rule 1 (R30 point 9).
	ConflictUp bool
}

// VPNInput is everything R21 and R22 need to compute the result of one VPN.
type VPNInput struct {
	// Pinned is the pinned site (R22); empty for a replicated VPN.
	Pinned model.SiteName
	// Sites are the sites of the group, in config order.
	Sites []VPNSite
	Tick  time.Time
	Hold  time.Duration
	Fall  int
	// Last is the VPN result published last, a reload's re-evaluation
	// included; HasLast is false before the first publication.
	Last    model.VPNResult
	HasLast bool
	// InRun is true when the VPN's last published round was a conflict round.
	InRun   bool
	Episode model.VPNEpisode
	// Settled is the mark of R30 point 2 before the round (H41, E64): the VPN
	// was seen settled in its present run of dial results (see
	// NextSettledVPN).
	Settled bool
	// Reeval marks a reload's re-evaluation of a VPN whose inputs changed
	// (R27, R30 point 6): not a round.
	Reeval bool
}

// VPNOutcome is the result of ResolveVPN with the state the round leaves.
type VPNOutcome struct {
	Result model.VPNResult
	// Rule is the rule of R21 that matched, 1 to 4; 0 for a pinned VPN (R22).
	Rule int
	// Conflict is true in a DR conflict round (R21 rule 1), held or refused.
	Conflict bool
	InRun    bool
	Episode  model.VPNEpisode
	// Settled is the mark of R30 point 2 that the result leaves (E64).
	Settled bool
	// Opened, Returned and Closed are the episode events of the round.
	Opened   bool
	Returned bool
	Closed   bool
	// NotSettled is true when the round opens the episode or brings the
	// conflict back with nothing held although the result published last
	// named an active site: the VPN was not seen settled (R30 points 2 and
	// 8, E64).
	NotSettled bool
}

// noneReason is the reason a site without a value gives (R21 rule 3): its
// site result's reason when it is Unresolved, else signal-lost (a resolved
// node without a reading).
func noneReason(s VPNSite) model.RefusalReason {
	if s.Result.Kind == model.SiteUnresolved {
		return s.Result.Reason
	}
	return model.ReasonSignalLost
}

// reasonRank orders the reasons of R21 rule 3 (O5 item 11): ha-conflict,
// signal-lost, none-active.
func reasonRank(r model.RefusalReason) int {
	switch r {
	case model.ReasonHAConflict:
		return 0
	case model.ReasonSignalLost:
		return 1
	}
	return 2
}

// siteText names a site and its value for a detail.
func siteText(s VPNSite) string {
	t := "site " + string(s.Name) + " " + string(s.Value.Value)
	if s.Value.Kept {
		t += " (kept)"
	}
	return t
}

// ResolveVPN computes the VPN result over the sites: R22 for a pinned VPN,
// else R21, first match over its four rules, with the conflict hold of R30
// and the mark that the result leaves (E64).
func ResolveVPN(in VPNInput) VPNOutcome {
	out := resolveVPN(in)
	sites := in.Sites
	if in.Reeval {
		// A re-evaluation is not a round: the readings it sees are those of
		// the last round, so it never sets the mark.
		sites = nil
	}
	out.Settled = NextSettledVPN(in.Settled, out.Result, sites)
	return out
}

// resolveVPN is ResolveVPN without the mark that the result leaves.
func resolveVPN(in VPNInput) VPNOutcome {
	out := VPNOutcome{InRun: in.InRun, Episode: in.Episode}
	conflict := false
	if in.Pinned != "" {
		// R22: the active site is the pinned site and no conflict is
		// possible; the other site's readings are not used for routing.
		out.Result = pinnedResult(in)
	} else {
		out.Rule, out.Result, conflict = rules21(in)
	}
	if !conflict {
		if !in.Reeval {
			out.InRun = false
			out.Episode.Episode, out.Closed = episodeQuiet(in.Episode.Episode, in.Tick, in.Hold, in.Fall, true)
			if out.Closed {
				out.Episode = model.VPNEpisode{}
			}
		}
		return out
	}
	out.Conflict = true
	ep := in.Episode
	if in.Reeval {
		// R30 point 6, E44: refused at once, whether or not an episode is
		// open; an open episode keeps no held picture until a return sets one.
		ep.HeldActive, ep.HeldStandby = "", ""
	} else {
		var opened bool
		ep.Episode, opened = episodeConflict(ep.Episode, in.Tick, in.Hold)
		switch {
		case opened:
			// R30 point 2, E41: the whole previous picture, the active and the
			// standby site of the result published last before the run, when
			// it named an active site and the VPN was seen settled (E64).
			ep.HeldActive, ep.HeldStandby, out.NotSettled = heldPicture(in)
			out.Opened = true
		case !in.InRun:
			ep.HeldActive, ep.HeldStandby, out.NotSettled = heldPicture(in)
			out.Returned = true
		}
		out.InRun = true
	}
	out.Episode = ep
	detail := conflictDetail
	for _, s := range in.Sites {
		if s.Value.Kept {
			detail += "; the value of site " + string(s.Name) + " is kept"
		}
	}
	if ep.HeldActive != "" && in.Settled && in.Tick.Before(ep.Deadline) {
		// R30 point 3: the held picture, marked conflict-held, with the
		// deadline. The hold needs the mark in every conflict round (E64).
		out.Result = model.VPNResult{
			ActiveSite:   ep.HeldActive,
			StandbySite:  ep.HeldStandby,
			ConflictHeld: true,
			Deadline:     ep.Deadline,
			Detail: detail + "; site " + string(ep.HeldActive) + " is held until " +
				ep.Deadline.UTC().Format(time.RFC3339),
		}
		return out
	}
	out.Result = model.VPNResult{Reason: model.ReasonDRConflict, Detail: detail}
	return out
}

// heldPicture is the held picture of R30 point 2 for a VPN: the active and
// the standby site of the result published last before the conflict, when it
// named an active site and the VPN was seen settled in the run of dial
// results that it ends (H41, E64). notSettled is true when only the mark is
// missing.
func heldPicture(in VPNInput) (active, standby model.SiteName, notSettled bool) {
	if !in.HasLast || in.Last.ActiveSite == "" {
		return "", "", false
	}
	if !in.Settled {
		return "", "", true
	}
	return in.Last.ActiveSite, in.Last.StandbySite, false
}

// NextSettledVPN is the mark of R30 point 2 after a VPN result (H41, E64):
// the VPN was seen settled in its present run of dial results. A result
// without an active site, a refusal of any reason, ends the run and clears
// the mark. A round sets it when its result names an active site and the
// value at another site comes from a current reading of that round -- not a
// kept one, not none -- that is not Up: the proxy has seen one site serve
// the VPN beside a site that said it does not. The mark belongs to the pair
// of sites: it stays through a conflict-held result and through a change of
// the active site inside the run. sites are the values of the round; a
// reload's re-evaluation passes none, and in a watchdog round every reading
// is kept, so neither sets the mark.
func NextSettledVPN(settled bool, r model.VPNResult, sites []VPNSite) bool {
	if r.ActiveSite == "" {
		return false
	}
	for _, s := range sites {
		v := s.Value
		if s.Name != r.ActiveSite && !v.Kept && v.Value != model.ValueNone && v.Value != model.ValueUp {
			return true
		}
	}
	return settled
}

// pinnedResult is R22: the value at the pinned site must be Up, else
// vpn-not-up; none gives the reason of R21 rule 3.
func pinnedResult(in VPNInput) model.VPNResult {
	for _, s := range in.Sites {
		if s.Name != in.Pinned {
			continue
		}
		switch s.Value.Value {
		case model.ValueUp:
			return model.VPNResult{ActiveSite: s.Name, Detail: "pinned to site " + string(s.Name)}
		case model.ValueNone:
			return model.VPNResult{Reason: noneReason(s), Detail: "pinned; " + siteText(s)}
		}
		return model.VPNResult{Reason: model.ReasonVPNNotUp, Detail: "pinned; " + siteText(s)}
	}
	// The pinned site is not a site of the group: the store refuses such
	// settings at load, so this is a guard, not a rule.
	return model.VPNResult{Reason: model.ReasonSignalLost, Detail: "pinned site " + string(in.Pinned) + " is not configured"}
}

// rules21 applies R21 and reports the rule that matched and whether the
// round is a DR conflict round (rule 1; its result is built by ResolveVPN).
func rules21(in VPNInput) (int, model.VPNResult, bool) {
	var ups, nones, standbys []VPNSite
	conflictUps := 0
	for _, s := range in.Sites {
		switch {
		case s.Value.Value == model.ValueUp:
			ups = append(ups, s)
			conflictUps++
		case s.ConflictUp:
			conflictUps++
		}
		if s.Value.Value == model.ValueNone {
			nones = append(nones, s)
		}
		if s.Value.Value == model.ValueStandby {
			standbys = append(standbys, s)
		}
	}
	detail := ""
	for i, s := range in.Sites {
		if i > 0 {
			detail += "; "
		}
		detail += siteText(s)
	}
	switch {
	case len(in.Sites) >= 2 && conflictUps == len(in.Sites):
		// Rule 1: Up at both sites, current or kept; a site in an HA conflict
		// counts through a node of its conflict (R30 point 9).
		return 1, model.VPNResult{}, true
	case len(ups) == 1:
		// Rule 2: Up at exactly one site; the other is the standby site when
		// its value is Standby.
		r := model.VPNResult{ActiveSite: ups[0].Name, Detail: detail}
		for _, s := range standbys {
			r.StandbySite = s.Name
		}
		return 2, r, false
	case len(nones) > 0:
		// Rule 3: no Up, and a site's value is none: the reason of that site;
		// with two such sites the first in the order ha-conflict,
		// signal-lost, none-active (O5 item 11). The detail names both sites.
		reason := noneReason(nones[0])
		for _, s := range nones[1:] {
			if r := noneReason(s); reasonRank(r) < reasonRank(reason) {
				reason = r
			}
		}
		for _, s := range nones {
			detail += "; site " + string(s.Name) + ": " + string(noneReason(s))
		}
		return 3, model.VPNResult{Reason: reason, Detail: detail}, false
	case len(standbys) == len(in.Sites):
		// Rule 4: Standby at both sites: none-active, at once.
		return 4, model.VPNResult{Reason: model.ReasonNoneActive, Detail: detail}, false
	}
	// Rule 4: else vpn-not-up, at once, no hold.
	return 4, model.VPNResult{Reason: model.ReasonVPNNotUp, Detail: detail}, false
}
