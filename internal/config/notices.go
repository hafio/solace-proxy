package config

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/hafio/solace-proxy/internal/model"
)

// targetNotices returns one notice for every selector other than the default,
// in the order of the file: the path of the target, the selector, and what a
// client meets on the broker that it reaches (design 5; docs/operations.md
// has the table).
func (c *Config) targetNotices() []string {
	var out []string
	add := func(path string, r model.RouteSpec) {
		if r.Target != model.DefaultTarget() {
			out = append(out, path+" "+strconv.Quote(r.Target.Site+"/"+string(r.Target.Node))+": "+c.targetNotice(r))
		}
	}
	for i, ls := range c.Listeners {
		p := fmt.Sprintf("listeners[%d]", i)
		if ls.SNI == nil {
			add(p+".target", ls.Routes[0])
			continue
		}
		for j, r := range ls.Routes {
			add(fmt.Sprintf("%s.sni.routes[%d].target", p, j), r)
		}
		if ls.SNI.Default != nil {
			add(p+".sni.default.target", *ls.SNI.Default)
		}
	}
	return out
}

// targetNotice is the text for one selector other than the default.
func (c *Config) targetNotice(r model.RouteSpec) string {
	t := r.Target
	switch {
	case t.Node == model.SelectorStandby:
		n := "an HA-standby node rejects messaging connections; the route is for management (SEMP, monitoring)"
		if one := c.oneNodeSite(); one != "" && !t.NamesSite() && !c.pinned(r.VPN) {
			n += "; site " + string(one) + " has one node, so while it is the " + t.Site +
				" site of the VPN the route resets with standby-unavailable"
		}
		return n
	case t.NamesSite():
		return "the route is fixed to the active node of site " + t.Site + ", whatever the state of the message VPNs there; it never moves to another site, and a message VPN that is standby there rejects a login unless the client profile allows it"
	default:
		return "a standby message VPN rejects a login unless the client profile allows clients to connect while it is standby, and such a client has limited rights: " +
			"direct messages, no guaranteed publish, no endpoint create or modify, and consume only from an endpoint with ack propagation disabled; " +
			"the route is also for management (SEMP, monitoring) of that site"
	}
}

// oneNodeSite returns the site with one node, or "" when every site has two.
// (With one node at each site no role selector for a standby node loads.)
func (c *Config) oneNodeSite() model.SiteName {
	for _, s := range c.Sites {
		if len(s.Nodes) == 1 {
			return s.Name
		}
	}
	return ""
}

// pinned reports whether the VPN has a pinned_site: its active site never
// changes.
func (c *Config) pinned(name model.VPNName) bool {
	return slices.ContainsFunc(c.VPNs, func(v model.VPNSpec) bool { return v.Name == name && v.PinnedSite != "" })
}
