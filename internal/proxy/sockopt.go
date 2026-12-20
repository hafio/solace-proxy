package proxy

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// This file is the portable part of the socket options; TCP_USER_TIMEOUT is
// in sockopt_linux.go and its stub in sockopt_other.go (design 12).

// KeepAliveConfig turns the keepalive of one leg into the value a
// net.ListenConfig, a net.Dialer or SetKeepAliveConfig takes (design 6.2,
// 6.4, F-G8). Keepalive is always on.
func KeepAliveConfig(leg model.KeepaliveLeg) net.KeepAliveConfig {
	return net.KeepAliveConfig{
		Enable:   true,
		Idle:     leg.Idle,
		Interval: leg.Interval,
		Count:    leg.Count,
	}
}

// SetLegOptions sets the keepalive and the user timeout on one leg of a
// connection (design 6.4). The caller passes the user timeout of that leg,
// model.KeepaliveSpec.UserTimeoutFor(leg): the fixed value, or idle +
// interval * count of the leg for `auto`; 0 sets no user timeout. Where the
// operating system has no TCP_USER_TIMEOUT only the keepalive is set: the
// product runs on Linux and the other systems only run the tests (design 12).
//
// Both options are tried and both errors are reported, joined: a keepalive
// that cannot be set must not leave the leg without its user timeout
// unnoticed (E60).
func SetLegOptions(c *net.TCPConn, leg model.KeepaliveLeg, userTimeout time.Duration) error {
	var keepalive error
	if err := c.SetKeepAliveConfig(KeepAliveConfig(leg)); err != nil {
		keepalive = fmt.Errorf("set keepalive %v / %v / %d: %w", leg.Idle, leg.Interval, leg.Count, err)
	}
	return errors.Join(keepalive, legUserTimeout(c, userTimeout))
}
