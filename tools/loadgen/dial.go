package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/netip"
)

// tcpConn is what the tool needs of a TCP connection: *net.TCPConn has it.
type tcpConn interface {
	net.Conn
	SetLinger(sec int) error
	CloseWrite() error
}

// dialFunc opens a TCP connection from source (the zero Addr: any) to
// address.
type dialFunc func(ctx context.Context, source netip.Addr, address string) (tcpConn, error)

// systemDial is the dialFunc of the process. With a source address the port
// is chosen at connect time, not at bind time (Linux), so that one source
// address has the whole port range towards every target address and port.
func systemDial(ctx context.Context, source netip.Addr, address string) (tcpConn, error) {
	d := net.Dialer{KeepAlive: -1}
	if source.IsValid() {
		d.LocalAddr = net.TCPAddrFromAddrPort(netip.AddrPortFrom(source, 0))
		d.Control = bindNoPort
	}
	c, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	return c.(*net.TCPConn), nil // the "tcp" network gives no other type
}

// tlsFor builds the client TLS settings, without the server name, which
// depends on the target. It returns nil without -tls.
func tlsFor(o options, readFile func(string) ([]byte, error)) (*tls.Config, error) {
	if !o.useTLS {
		return nil, nil
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	cfg.InsecureSkipVerify = o.insecure // only with the explicit flag, and named in the report
	if o.caFile != "" {
		pem, err := readFile(o.caFile)
		if err != nil {
			return nil, fmt.Errorf("read -tls-ca %s: %w", o.caFile, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("-tls-ca %s holds no PEM certificate: give the CA that signed the server certificate", o.caFile)
		}
		cfg.RootCAs = pool
	}
	return cfg, nil
}

// serverName gives the config for one target.
func serverName(base *tls.Config, sni, host string) *tls.Config {
	cfg := base.Clone()
	cfg.ServerName = host
	if sni != "" {
		cfg.ServerName = sni
	}
	return cfg
}
