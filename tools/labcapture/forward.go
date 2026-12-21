package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"syscall"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

// forwarder is a plain TCP forwarder for the certificate check, and with
// -transparent the dial of design 6.7 for the lab drills (lab-spike.md 8).
type forwarder struct {
	e           env
	host        string
	port        int
	transparent bool
	control     model.DialControl
}

func runForward(ctx context.Context, e env, args []string) error {
	var bind, to string
	var transparent, skip bool
	fs := newFlagSet("forward", e.errw)
	fs.StringVar(&bind, "bind", "", "IP:PORT to listen on (required)")
	fs.StringVar(&to, "to", "", "HOST:PORT of the broker to forward to (required)")
	fs.BoolVar(&transparent, "transparent", false, "dial the broker from the client's address (Linux, design 6.7)")
	fs.BoolVar(&skip, "skip-option", false, "with -transparent: bind the client address without setting the transparent option (records the errno, U16)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if bind == "" || to == "" {
		return usagef("-bind and -to are required, for example -bind 0.0.0.0:55443 -to broker.lab.test:55443")
	}
	ap, err := validate.BindAddr("-bind", bind)
	if err != nil {
		return &usageError{err: err}
	}
	host, port, err := splitTarget(to)
	if err != nil {
		return &usageError{err: err}
	}
	if skip && !transparent {
		return usagef("-skip-option needs -transparent")
	}
	f := &forwarder{e: e, host: host, port: port, transparent: transparent}
	if transparent {
		opts, set, err := e.transparent()
		if err != nil {
			return &usageError{err: err}
		}
		f.control = newTransparentControl(opts, set, skip)
	}
	ln, err := e.listen("tcp", ap.String())
	if err != nil {
		return fmt.Errorf("listen on %s: %w; check that the address is free and belongs to this host", ap, err)
	}
	e.out.printf("forward: listening on %s, forwarding to %s\n", ln.Addr(), net.JoinHostPort(host, strconv.Itoa(port)))
	return serve(ctx, ln, f.handle)
}

// splitTarget splits HOST:PORT; both halves pass internal/validate.
func splitTarget(to string) (string, int, error) {
	host, portText, err := net.SplitHostPort(to)
	if err != nil {
		return "", 0, fmt.Errorf("-to %q is not HOST:PORT: %w; write a host name or IP and a port, such as broker.lab.test:55443", to, err)
	}
	if err := validate.Host("-to.host", host); err != nil {
		return "", 0, err
	}
	port, err := validate.Port("-to.port", portText)
	if err != nil {
		return "", 0, err
	}
	return host, port, nil
}

// handle forwards one client connection.
func (f *forwarder) handle(ctx context.Context, client net.Conn) {
	defer func() { _ = client.Close() }()
	peer := client.RemoteAddr().String()
	spec := model.DialSpec{Timeout: f.e.dialWait}
	// The source check comes first: a loopback or link-local client is closed
	// before anything is looked up or dialled (design 6.7).
	var ip netip.Addr
	if f.transparent {
		var why string
		if ip, why = transparentSource(client.RemoteAddr()); why != "" {
			f.e.out.printf("forward: client=%s closed: %s\n", peer, why)
			abort(client)
			return
		}
	}
	addrs, err := f.upstream(ctx)
	if err != nil {
		f.e.out.printf("forward: client=%s no upstream address: %v\n", peer, err)
		abort(client)
		return
	}
	if f.transparent {
		if addrs = sameFamily(addrs, ip); len(addrs) == 0 {
			f.e.out.printf("forward: client=%s closed: no-address-family (the broker host has no %s address)\n",
				peer, familyName(ip))
			abort(client)
			return
		}
		spec.LocalIP, spec.Control = ip, f.control
	}
	var upstream net.Conn
	var failures []error
	for _, a := range addrs {
		spec.Addr = netip.AddrPortFrom(a, uint16(f.port)) // #nosec G115 -- validated 1..65535
		if upstream, err = f.e.dialer.DialContext(ctx, spec); err == nil {
			break
		}
		failures = append(failures, fmt.Errorf("dial %s: %w", spec.Addr, err))
	}
	if upstream == nil {
		all := errors.Join(failures...)
		f.e.out.printf("forward: client=%s dial failed: %v %s\n", peer, all, errnoText(all))
		abort(client)
		return
	}
	defer func() { _ = upstream.Close() }()
	// A cancelled context also ends the upstream leg, so the relay cannot
	// wait on a broker that keeps its side open.
	defer context.AfterFunc(ctx, func() { _ = upstream.Close() })()
	f.e.out.printf("forward: client=%s upstream-local=%s upstream=%s\n", peer, upstream.LocalAddr(), upstream.RemoteAddr())
	relay(client, upstream)
}

// upstream returns the addresses of the broker host: an IP literal as it is,
// a name through the resolver.
func (f *forwarder) upstream(ctx context.Context) ([]netip.Addr, error) {
	if a, err := netip.ParseAddr(f.host); err == nil {
		return []netip.Addr{a}, nil
	}
	addrs, err := f.e.resolver.LookupNetIP(ctx, "ip", f.host)
	if err != nil {
		return nil, fmt.Errorf("look up %s: %w; check the -to host name", f.host, err)
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("look up %s: no address; check the -to host name", f.host)
	}
	return addrs, nil
}

// transparentSource returns the client IP to use as the source address:
// IPv4-mapped IPv6 unmapped, the zone dropped. A loopback or link-local
// client cannot be a source off-host (design 6.7): why says so, and the
// connection is closed before any dial.
func transparentSource(client net.Addr) (netip.Addr, string) {
	ap, err := netip.ParseAddrPort(client.String())
	if err != nil {
		return netip.Addr{}, "source-not-routable (the client address " + client.String() + " is not an IP address and port)"
	}
	ip := ap.Addr().Unmap().WithZone("")
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return netip.Addr{}, "source-not-routable (a loopback or link-local client cannot be the source address off-host; connect from another host)"
	}
	return ip, ""
}

// sameFamily keeps the addresses of the client's family, the filter that
// Go's dialer would otherwise fail on with "no suitable address found".
func sameFamily(addrs []netip.Addr, client netip.Addr) []netip.Addr {
	var out []netip.Addr
	for _, a := range addrs {
		if a.Unmap().Is4() == client.Is4() {
			out = append(out, a.Unmap())
		}
	}
	return out
}

func familyName(a netip.Addr) string {
	if a.Is4() {
		return "IPv4"
	}
	return "IPv6"
}

// errnoText names the errno inside err, for the U16 record.
func errnoText(err error) string {
	var en syscall.Errno
	if errors.As(err, &en) {
		return fmt.Sprintf("errno=%d (%v)", uint64(en), en)
	}
	return "errno=none"
}

// relay copies both ways until both directions end, then closes both.
func relay(a, b net.Conn) {
	var wg sync.WaitGroup
	cp := func(dst, src net.Conn) {
		defer wg.Done()
		_, _ = io.Copy(dst, src)
		if cw, ok := dst.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		} else {
			_ = dst.Close()
		}
	}
	wg.Add(2)
	go cp(a, b)
	go cp(b, a)
	wg.Wait()
	_ = a.Close()
	_ = b.Close()
}
