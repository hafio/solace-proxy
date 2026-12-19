package proxy

import (
	"errors"
	"syscall"
)

// wsaeaddrnotavail is WSAEADDRNOTAVAIL (10049) of winerror.h. Package
// syscall has no constant for it on Windows, and its EADDRNOTAVAIL is an
// invented number that no socket call returns, so the Winsock value is
// compared (design 6.4, 12).
const wsaeaddrnotavail = syscall.Errno(10049)

// IsReset reports whether err says that the peer reset the connection:
// WSAECONNRESET anywhere in the error chain (F-G7).
func IsReset(err error) bool {
	return errors.Is(err, syscall.WSAECONNRESET)
}

// IsPortExhausted reports whether err says that no local port was free for
// a dial: WSAEADDRNOTAVAIL anywhere in the error chain, the dial error
// reason `port-exhausted` (design 6.4).
func IsPortExhausted(err error) bool {
	return errors.Is(err, wsaeaddrnotavail)
}

// resetBeforeHalfClose is the Windows side of the unix helper: a failed
// half close is not read as a reset here.
func resetBeforeHalfClose(error) bool {
	return false
}

// wsaeconnrefused is WSAECONNREFUSED (10061) of winerror.h; like
// WSAEADDRNOTAVAIL, package syscall has no constant for it on Windows.
const wsaeconnrefused = syscall.Errno(10061)

// IsRefused reports whether err says that the peer refused a dial:
// WSAECONNREFUSED anywhere in the error chain, the dial error reason
// `refused` (design 6.4).
func IsRefused(err error) bool {
	return errors.Is(err, wsaeconnrefused)
}
