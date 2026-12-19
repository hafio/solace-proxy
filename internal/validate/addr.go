package validate

import (
	"errors"
	"net/netip"
	"strconv"
	"strings"
)

const (
	// MinBindPort is the lowest port a listener or the admin endpoint may
	// bind (design section 3, A7).
	MinBindPort = 1024
	// MaxAllowSources is the most allow_sources entries one listener has.
	MaxAllowSources = 256

	bindHint   = "write an IP address and port, such as 0.0.0.0:55555 or [::]:55555"
	sourceHint = "write an IPv4 or IPv6 CIDR prefix such as 10.20.0.0/16, or a single address"
)

// BindAddr validates a bind address: an IP literal and a port, the port in
// 1024..65535 (IPv6 in brackets, no zone). A port below 1024 is refused with
// the hint to publish the low port from the container runtime. Uniqueness
// across listeners and the admin endpoint, and the wildcard rule for the
// admin endpoint, need the whole config and belong to the config package.
func BindAddr(field, value string) (netip.AddrPort, error) {
	if value == "" {
		return netip.AddrPort{}, NewError(field, value, "empty", bindHint)
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !isDigit(c) && !(c >= 'a' && c <= 'f') && !(c >= 'A' && c <= 'F') && c != '.' && c != ':' && c != '[' && c != ']' {
			return netip.AddrPort{}, NewError(field, value, "not an IP literal with a port", bindHint)
		}
	}
	i := strings.LastIndexByte(value, ':')
	if i < 0 {
		return netip.AddrPort{}, NewError(field, value, "not an IP literal with a port", bindHint)
	}
	// The port goes through the same check as every other port; its error
	// is re-issued on the whole bind value.
	port, pe := portValue(field, value[i+1:])
	if pe != nil {
		return netip.AddrPort{}, NewError(field, value, "the port is "+pe.Rule, pe.Hint)
	}
	ap, err := netip.ParseAddrPort(value)
	if err != nil {
		return netip.AddrPort{}, NewError(field, value, "not an IP literal with a port", bindHint)
	}
	if port < MinBindPort {
		return netip.AddrPort{}, NewError(field, value, "port is below 1024",
			"bind 1024 or higher and publish "+strconv.Itoa(port)+" from the container runtime")
	}
	return ap, nil
}

// AllowSource validates one allow_sources entry: an IPv4 or IPv6 CIDR
// prefix or a single address (taken as /32 or /128). The prefix must be
// canonical (host bits clear; the error prints the canonical form), and an
// IPv4-mapped IPv6 entry is refused with its IPv4 form as the hint.
func AllowSource(field, value string) (netip.Prefix, error) {
	if value == "" {
		return netip.Prefix{}, NewError(field, value, "empty", sourceHint)
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !isDigit(c) && !(c >= 'a' && c <= 'f') && !(c >= 'A' && c <= 'F') && c != '.' && c != ':' && c != '/' {
			return netip.Prefix{}, NewError(field, value, "not an IPv4 or IPv6 CIDR prefix or address", sourceHint)
		}
	}
	single := !strings.Contains(value, "/")
	var p netip.Prefix
	if single {
		a, err := netip.ParseAddr(value)
		if err != nil {
			return netip.Prefix{}, NewError(field, value, "not an IPv4 or IPv6 CIDR prefix or address", sourceHint)
		}
		p = netip.PrefixFrom(a, a.BitLen())
	} else {
		var err error
		p, err = netip.ParsePrefix(value)
		if err != nil {
			return netip.Prefix{}, NewError(field, value, "not an IPv4 or IPv6 CIDR prefix or address", sourceHint)
		}
	}
	if p.Addr().Is4In6() && p.Bits() >= 96 {
		v4 := netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96).Masked()
		form := v4.String()
		if single {
			form = v4.Addr().String()
		}
		return netip.Prefix{}, NewError(field, value, "is an IPv4-mapped IPv6 entry", "write the IPv4 form "+form)
	}
	if m := p.Masked(); m != p {
		return netip.Prefix{}, NewError(field, value, "host bits set", "write "+m.String())
	}
	return p, nil
}

// AllowSources validates the allow_sources list of one listener: at most
// 256 entries, each valid under AllowSource, no duplicates after
// canonicalization. field is the path of the list ("listeners[0].allow_sources");
// entry errors are on "field[i]". All entry problems are reported together
// as an errors.Join of *Error values. The empty list means "all sources".
func AllowSources(field string, values []string) ([]netip.Prefix, error) {
	if len(values) > MaxAllowSources {
		return nil, &Error{
			Path:  cleanField(field),
			Value: "[" + strconv.Itoa(len(values)) + " entries]",
			Rule:  "more than 256 entries",
			Hint:  "list at most 256 networks; merge them into wider prefixes",
		}
	}
	var errs []error
	out := make([]netip.Prefix, 0, len(values))
	seen := make(map[netip.Prefix]int, len(values))
	for i, v := range values {
		at := field + "[" + strconv.Itoa(i) + "]"
		p, err := AllowSource(at, v)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if j, dup := seen[p]; dup {
			errs = append(errs, NewError(at, v, "duplicate of entry "+strconv.Itoa(j)+" after canonicalization", "remove one of the two"))
			continue
		}
		seen[p] = i
		out = append(out, p)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return out, nil
}
