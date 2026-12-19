//go:build !linux

package proxy

import (
	"errors"
	"fmt"
	"net"
	"runtime"
	"time"
)

// SetUserTimeout is the stub of the Linux function: 0 sets no option, and
// any other value reports "not supported" with errors.ErrUnsupported
// (design 12).
func SetUserTimeout(_ *net.TCPConn, d time.Duration) error {
	if d == 0 {
		return nil
	}
	return fmt.Errorf("set TCP_USER_TIMEOUT to %v: %w on %s; it is a Linux socket option, "+
		"run the proxy on Linux or set keepalive.user_timeout to 0", d, errors.ErrUnsupported, runtime.GOOS)
}

// legUserTimeout sets nothing: SetLegOptions leaves the user timeout out
// where the operating system has none, so that the tests of the other
// packages run here with the default configuration (design 12).
func legUserTimeout(*net.TCPConn, time.Duration) error {
	return nil
}
