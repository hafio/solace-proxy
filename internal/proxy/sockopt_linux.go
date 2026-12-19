package proxy

import (
	"fmt"
	"math"
	"net"
	"syscall"
	"time"
)

// tcpUserTimeout is TCP_USER_TIMEOUT: `#define TCP_USER_TIMEOUT 18` in the
// kernel header include/uapi/linux/tcp.h. The value is 18 on every Linux
// architecture, and package syscall has the constant for linux/arm64 but not
// for linux/amd64 (F-G11), so it is written out here.
const tcpUserTimeout = 18

// maxUserTimeout is the largest value the option takes: the kernel reads a
// 32-bit count of milliseconds.
const maxUserTimeout = math.MaxInt32 * time.Millisecond

// SetUserTimeout sets TCP_USER_TIMEOUT on c: how long transmitted data may
// stay unacknowledged, or buffered data untransmitted because of a zero
// window, before the kernel closes the connection (F-L14). Go never sets it
// on its own (F-G11). 0 sets no option (design 6.4). The kernel takes whole
// milliseconds; a fraction is rounded up, so a positive value never turns
// into 0, which would mean "off".
func SetUserTimeout(c *net.TCPConn, d time.Duration) error {
	if d == 0 {
		return nil
	}
	if d < 0 || d > maxUserTimeout {
		return fmt.Errorf("set TCP_USER_TIMEOUT: %v is outside 1ms to %v; "+
			"keepalive.user_timeout is auto, 0 or 1s to 1h", d, maxUserTimeout)
	}
	ms := (d + time.Millisecond - 1) / time.Millisecond
	if err := setTCPOption(c, tcpUserTimeout, int(ms)); err != nil {
		return fmt.Errorf("set TCP_USER_TIMEOUT to %d ms: %w", ms, err)
	}
	return nil
}

// legUserTimeout sets the user timeout of a leg in SetLegOptions.
func legUserTimeout(c *net.TCPConn, d time.Duration) error {
	return SetUserTimeout(c, d)
}

// setTCPOption sets one integer option of level IPPROTO_TCP through
// SyscallConn().Control, which keeps the connection a raw *net.TCPConn
// (design 6.4).
func setTCPOption(c *net.TCPConn, option, value int) error {
	rc, err := c.SyscallConn()
	if err != nil {
		return fmt.Errorf("get the raw connection: %w", err)
	}
	var serr error
	if err := rc.Control(func(fd uintptr) {
		serr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, option, value)
	}); err != nil {
		return fmt.Errorf("reach the socket: %w", err)
	}
	if serr != nil {
		return fmt.Errorf("setsockopt(IPPROTO_TCP, %d, %d): %w", option, value, serr)
	}
	return nil
}
