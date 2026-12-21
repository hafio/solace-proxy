package main

import (
	"context"
	"errors"
	"net"
	"syscall"
	"testing"
)

func TestPlatformTransparentNumbers(t *testing.T) {
	opts, set, err := platformTransparent()
	if err != nil || set == nil {
		t.Fatalf("platformTransparent = %v, %v", set == nil, err)
	}
	// The kernel numbers (include/uapi/linux/in.h, in6.h, ip.h).
	want := transparentOptions{LevelIP: 0, LevelIPv6: 41, IPTransparent: 19, IPv6Transparent: 75, BindNoPort: 24}
	if opts != want {
		t.Errorf("options = %+v, want %+v", opts, want)
	}
}

func TestSetsockoptInt(t *testing.T) {
	// A harmless option on a real socket works; a bad descriptor gives EBADF.
	var setErr error
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		return c.Control(func(fd uintptr) {
			setErr = setsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
		})
	}}
	l, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_ = l.Close()
	if setErr != nil {
		t.Errorf("SO_REUSEADDR: %v", setErr)
	}
	if err := setsockoptInt(^uintptr(0)>>1, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); !errors.Is(err, syscall.EBADF) {
		t.Errorf("bad descriptor: %v, want EBADF", err)
	}
}
