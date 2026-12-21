package main

import (
	"fmt"
	"strings"
	"syscall"

	"github.com/hafio/solace-proxy/internal/model"
)

// transparentOptions are the socket option numbers of the transparent dial
// (design 6.7). The platform file fills them (Linux: golang.org/x/sys/unix);
// the logic below is the same everywhere and takes them as values, so that
// a test without any capability sees which option, level and value is set
// for which address family.
type transparentOptions struct {
	LevelIP         int // IPPROTO_IP
	LevelIPv6       int // IPPROTO_IPV6
	IPTransparent   int // IP_TRANSPARENT, level IPPROTO_IP
	IPv6Transparent int // IPV6_TRANSPARENT, level IPPROTO_IPV6
	BindNoPort      int // IP_BIND_ADDRESS_NO_PORT, level IPPROTO_IP
}

// optionSetter sets one integer socket option; the platform file implements
// it with setsockopt.
type optionSetter func(fd uintptr, level, name, value int) error

// newTransparentControl returns the dialer's control hook (design 6.7): it
// runs before connect and sets IP_TRANSPARENT (IPv4) or IPV6_TRANSPARENT
// (IPv6), then IP_BIND_ADDRESS_NO_PORT, so that the kernel picks the port
// at connect time. With skip it sets nothing, to record which errno the
// bind of a foreign address gives without the option (U16). A failure is
// returned wrapped, the errno inside, and the dial fails: there is no
// fallback.
func newTransparentControl(o transparentOptions, set optionSetter, skip bool) model.DialControl {
	return func(network, _ string, c syscall.RawConn) error {
		if skip {
			return nil
		}
		var steps []step
		switch {
		case strings.HasSuffix(network, "4"):
			steps = []step{{"IP_TRANSPARENT", o.LevelIP, o.IPTransparent}, {"IP_BIND_ADDRESS_NO_PORT", o.LevelIP, o.BindNoPort}}
		case strings.HasSuffix(network, "6"):
			steps = []step{{"IPV6_TRANSPARENT", o.LevelIPv6, o.IPv6Transparent}, {"IP_BIND_ADDRESS_NO_PORT", o.LevelIP, o.BindNoPort}}
		default:
			return fmt.Errorf("transparent dial: the network %q is neither tcp4 nor tcp6; the tool dials TCP only", network)
		}
		var serr error
		if err := c.Control(func(fd uintptr) {
			for _, st := range steps {
				if serr = set(fd, st.level, st.name, 1); serr != nil {
					serr = fmt.Errorf("set %s: %w", st.label, serr)
					return
				}
			}
		}); err != nil {
			return fmt.Errorf("transparent dial: cannot reach the socket: %w", err)
		}
		return serr
	}
}

// step is one option to set.
type step struct {
	label       string
	level, name int
}
