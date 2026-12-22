package main

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// rawConn hands fd to the Control function, or fails with err.
type rawConn struct {
	syscall.RawConn
	fd  uintptr
	err error
}

func (r rawConn) Control(f func(uintptr)) error {
	if r.err != nil {
		return r.err
	}
	f(r.fd)
	return nil
}

func TestBindNoPortReportsItsErrors(t *testing.T) {
	broken := errors.New("broken")
	if err := bindNoPort("tcp", "", rawConn{err: broken}); !errors.Is(err, broken) {
		t.Fatalf("control error: %v", err)
	}
	if err := bindNoPort("tcp", "", rawConn{fd: ^uintptr(0)}); !errors.Is(err, unix.EBADF) {
		t.Fatalf("option error: %v", err)
	}
}

func TestSystemDialFromASourceAddress(t *testing.T) {
	addr := serve(t, echoAll)
	c, err := systemDial(context.Background(), netip.MustParseAddr("127.0.0.2"), addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if got := c.LocalAddr().(*net.TCPAddr).IP.String(); got != "127.0.0.2" {
		t.Fatalf("local address %s", got)
	}
	raw, err := c.(*net.TCPConn).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var set int
	var optErr error
	if err := raw.Control(func(fd uintptr) {
		set, optErr = unix.GetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_BIND_ADDRESS_NO_PORT)
	}); err != nil || optErr != nil || set != 1 {
		t.Fatalf("IP_BIND_ADDRESS_NO_PORT = %d, %v, %v", set, err, optErr)
	}
}
