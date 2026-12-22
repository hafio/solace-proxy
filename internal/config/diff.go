package config

import (
	"maps"
	"net/netip"
	"reflect"
	"slices"

	"github.com/hafio/solace-proxy/internal/model"
)

// Delta is what a reload changes at the sockets, by the change classes of
// design 7. Socket identity is the bind address alone.
type Delta struct {
	// Added are bind addresses with no socket yet: a new socket each.
	Added []string
	// Removed are bind addresses that are gone: the socket closes,
	// established connections continue until they end.
	Removed []string
	// Changed are bind addresses kept whose listener differs (name,
	// protocol, SNI table, routes, VPN, target, backend ports, caps,
	// allow_sources, upstream_source): same socket, route table swapped,
	// connections stay. Two listeners that swap their binds are two entries
	// here.
	Changed []string
	// TopologyChanged is a change of transparent.topology: validation only,
	// no socket or connection changes.
	TopologyChanged bool
	// Restart names the keys changed that a reload cannot apply (mode,
	// group, admin.bind, admin.pprof): the reload is rejected.
	Restart []string
}

// RestartRequired reports whether the reload must be rejected.
func (d Delta) RestartRequired() bool { return len(d.Restart) > 0 }

// Diff compares the config in force with a newly loaded one.
func Diff(old, next *Config) Delta {
	var d Delta
	oldBy, newBy := byBind(old.Listeners), byBind(next.Listeners)
	for _, bind := range slices.Sorted(maps.Keys(newBy)) {
		prev, kept := oldBy[bind]
		switch {
		case !kept:
			d.Added = append(d.Added, bind)
		case !reflect.DeepEqual(prev, newBy[bind]):
			d.Changed = append(d.Changed, bind)
		}
	}
	for _, bind := range slices.Sorted(maps.Keys(oldBy)) {
		if _, kept := newBy[bind]; !kept {
			d.Removed = append(d.Removed, bind)
		}
	}
	d.TopologyChanged = old.Topology != next.Topology
	for _, k := range []struct {
		key     string
		changed bool
	}{
		{"mode", old.Mode != next.Mode},
		{"group", old.Group != next.Group},
		{"admin.bind", old.Admin.Bind != next.Admin.Bind},
		{"admin.pprof", old.Admin.Pprof != next.Admin.Pprof},
	} {
		if k.changed {
			d.Restart = append(d.Restart, k.key)
		}
	}
	return d
}

// SocketsConflict reports whether two bind addresses cannot be open at once:
// the same socket (0.0.0.0 and [::] open one dual-stack wildcard socket, and
// an IPv4-mapped address is its IPv4 address) or a wildcard and another
// address on the same port. A reload that adds one of them while it removes
// the other cannot bind the new one while the old is open (design 7); the
// reload is rejected and a restart applies it. Both must be canonical binds.
func SocketsConflict(a, b string) bool {
	ap, _ := netip.ParseAddrPort(a) // a canonical bind is the String of a validated AddrPort
	bp, _ := netip.ParseAddrPort(b)
	if ap.Port() != bp.Port() {
		return false
	}
	return ap.Addr().Unmap().IsUnspecified() || bp.Addr().Unmap().IsUnspecified() || socketKey(a) == socketKey(b)
}

func byBind(ls []model.ListenerSpec) map[string]model.ListenerSpec {
	out := make(map[string]model.ListenerSpec, len(ls))
	for _, l := range ls {
		out[l.Bind] = l
	}
	return out
}
