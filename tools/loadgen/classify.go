package main

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"syscall"

	"github.com/hafio/solace-proxy/internal/proxy"
)

// errKind is a fixed word for a failed or lost connection.
type errKind int

const (
	// Before the TCP connection exists.
	errRefused       errKind = iota // nothing listens (RST to the SYN)
	errPortExhausted                // no free local port
	errFDLimit                      // no free descriptor on the load host
	errResolve                      // the target name does not resolve
	errUnreachable                  // no route
	errConnectTimeout
	errConnect // any other connect error
	// The TCP connection exists and is not yet established (see report).
	errProxyRefused // reset: how the proxy refuses (H23)
	errEarlyClose   // a clean end, which is not a refusal of the proxy
	errConfirmTimeout
	errTLSCert
	errTLS
	errBadAnnounce
	errEarly // any other error
	// The established connection ended and the tool did not end it.
	errLostReset
	errLostEOF
	errLostTimeout
	errLost
	nErrKinds
)

// firstLost is the first kind of an unexpected close.
const firstLost = errLostReset

func errNames() [nErrKinds]string {
	return [nErrKinds]string{
		"refused", "port-exhausted", "fd-limit", "resolve", "unreachable", "connect-timeout", "connect-other",
		"proxy-refused", "closed-early", "confirm-timeout", "tls-certificate", "tls-other", "announce-invalid", "early-other",
		"lost-reset", "lost-eof", "lost-timeout", "lost-other",
	}
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

// classifyConnect names a failed TCP connect.
func classifyConnect(err error) errKind {
	var dns *net.DNSError
	switch {
	case proxy.IsPortExhausted(err):
		return errPortExhausted
	case proxy.IsRefused(err):
		return errRefused
	case proxy.IsReset(err):
		// The peer accepted and reset before connect returned.
		return errProxyRefused
	case errors.Is(err, syscall.EMFILE), errors.Is(err, syscall.ENFILE):
		return errFDLimit
	case errors.As(err, &dns):
		return errResolve
	case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH):
		return errUnreachable
	case isTimeout(err):
		return errConnectTimeout
	default:
		return errConnect
	}
}

// classifyEarly names the end of a connection that was not yet established:
// a TLS handshake error or a read or write before the confirmation.
func classifyEarly(err error) errKind {
	var cert *tls.CertificateVerificationError
	switch {
	case proxy.IsReset(err):
		return errProxyRefused
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return errEarlyClose
	case errors.As(err, &cert):
		return errTLSCert
	case isTimeout(err):
		return errConfirmTimeout
	default:
		return errEarly
	}
}

// classifyLost names the end of an established connection.
func classifyLost(err error) errKind {
	switch {
	case proxy.IsReset(err):
		return errLostReset
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return errLostEOF
	case errors.Is(err, syscall.ETIMEDOUT), isTimeout(err):
		return errLostTimeout
	default:
		return errLost
	}
}

// ending picks the error that says most about why a connection ended: a
// reset reported to the writer leaves the reader with a plain end of stream,
// so a reset on either side wins.
func ending(read, write error) error {
	if write != nil && (proxy.IsReset(write) || read == nil) {
		return write
	}
	return read
}
