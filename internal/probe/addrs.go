package probe

import (
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// addrCache holds the cached addresses of one node (design 4.1 DNS, 4.10):
// the last good answer for `host` and for `probe_host`, the time of the last
// good lookup and the text of the last lookup error. The DNS task writes it;
// requests and the round result read it.
type addrCache struct {
	mu       sync.Mutex
	host     []netip.Addr
	probe    []netip.Addr
	lastGood time.Time
	lastErr  string
}

// record stores a good answer for the host (probe false) or for the probe
// host (probe true).
func (c *addrCache) record(probe bool, addrs []netip.Addr, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if probe {
		c.probe = slices.Clone(addrs)
	} else {
		c.host = slices.Clone(addrs)
	}
	c.lastGood = now
	c.lastErr = ""
}

// fail keeps the last good addresses and records the error text.
func (c *addrCache) fail(text string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastErr = model.BrokerText(text)
}

// resolved reports whether a name of the node ever resolved.
func (c *addrCache) resolved() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.lastGood.IsZero()
}

// forProbe returns the addresses a request dials: those of probe_host when
// the node has one, else those of host. Empty means the name never resolved.
func (c *addrCache) forProbe(hasProbeHost bool) []netip.Addr {
	c.mu.Lock()
	defer c.mu.Unlock()
	if hasProbeHost {
		return slices.Clone(c.probe)
	}
	return slices.Clone(c.host)
}

// snapshot returns the cache as the record of design 4.10.
func (c *addrCache) snapshot() model.Addresses {
	c.mu.Lock()
	defer c.mu.Unlock()
	return model.Addresses{
		Host:      slices.Clone(c.host),
		ProbeHost: slices.Clone(c.probe),
		LastGood:  c.lastGood,
		LastError: c.lastErr,
	}
}
