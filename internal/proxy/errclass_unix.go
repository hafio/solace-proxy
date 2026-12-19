//go:build unix

package proxy

import (
	"errors"
	"syscall"
)

// IsReset reports whether err says that the peer reset the connection:
// ECONNRESET or EPIPE anywhere in the error chain (F-G7). The kernel sets
// EPIPE, not ECONNRESET, on a socket that is reset after it received the
// peer's FIN, and reports it at the next write. In the copy path the relay
// never writes to a leg it has half-closed itself, so EPIPE there means
// that the peer reset the leg. The errno differs on Windows, so every caller
// goes through this helper (design 6.4, 12).
func IsReset(err error) bool {
	return errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
}

// resetBeforeHalfClose reports whether the error of a CloseWrite says that
// the leg was reset before the half close could be passed on: ENOTCONN, the
// socket is no longer connected.
func resetBeforeHalfClose(err error) bool {
	return errors.Is(err, syscall.ENOTCONN)
}

// IsPortExhausted reports whether err says that no local port was free for
// a dial: EADDRNOTAVAIL anywhere in the error chain, the dial error reason
// `port-exhausted` (design 6.4).
func IsPortExhausted(err error) bool {
	return errors.Is(err, syscall.EADDRNOTAVAIL)
}

// IsRefused reports whether err says that the peer refused a dial:
// ECONNREFUSED anywhere in the error chain, the dial error reason `refused`
// (design 6.4).
func IsRefused(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED)
}
