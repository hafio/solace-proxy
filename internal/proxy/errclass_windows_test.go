package proxy

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
	"testing"
)

// asNet wraps an errno the way package net reports it.
func asNet(op string, errno syscall.Errno) error {
	return &net.OpError{Op: op, Net: "tcp", Err: os.NewSyscallError(op, errno)}
}

func TestErrorClassification(t *testing.T) {
	// WSAECONNREFUSED and WSAETIMEDOUT of winerror.h.
	const wsaeconnrefused, wsaetimedout = syscall.Errno(10061), syscall.Errno(10060)
	for _, tc := range []struct {
		name      string
		err       error
		reset     bool
		exhausted bool
	}{
		{"nil", nil, false, false},
		{"WSAECONNRESET", syscall.WSAECONNRESET, true, false},
		{"WSAECONNRESET from a read", asNet("read", syscall.WSAECONNRESET), true, false},
		{"WSAECONNRESET wrapped again", fmt.Errorf("relay: copy: %w", asNet("wsarecv", syscall.WSAECONNRESET)), true, false},
		{"WSAEADDRNOTAVAIL", wsaeaddrnotavail, false, true},
		{"WSAEADDRNOTAVAIL from a dial", asNet("dial", wsaeaddrnotavail), false, true},
		// The numbers package syscall invents for the POSIX names are not
		// what a socket call returns on Windows.
		{"invented ECONNRESET", syscall.ECONNRESET, false, false},
		{"invented EADDRNOTAVAIL", syscall.EADDRNOTAVAIL, false, false},
		{"WSAECONNABORTED", asNet("write", syscall.WSAECONNABORTED), false, false},
		{"WSAETIMEDOUT", asNet("read", wsaetimedout), false, false},
		{"WSAECONNREFUSED", asNet("dial", wsaeconnrefused), false, false},
		{"end of stream", io.EOF, false, false},
		{"closed connection", net.ErrClosed, false, false},
		{"deadline", os.ErrDeadlineExceeded, false, false},
		{"other", errors.New("connection reset by peer"), false, false},
	} {
		if got := IsReset(tc.err); got != tc.reset {
			t.Errorf("IsReset(%s) = %v, want %v", tc.name, got, tc.reset)
		}
		if got := IsPortExhausted(tc.err); got != tc.exhausted {
			t.Errorf("IsPortExhausted(%s) = %v, want %v", tc.name, got, tc.exhausted)
		}
	}
}

func TestIsRefusedIsWSAECONNREFUSED(t *testing.T) {
	if !IsRefused(fmt.Errorf("dial: %w", asNet("connect", syscall.Errno(10061)))) {
		t.Errorf("WSAECONNREFUSED is not read as a refused dial")
	}
	for _, err := range []error{nil, net.ErrClosed, asNet("connect", syscall.Errno(10060)),
		asNet("connect", syscall.ECONNREFUSED)} {
		if IsRefused(err) {
			t.Errorf("IsRefused(%v) = true, want false", err)
		}
	}
}

// errnoAddrNotAvail is the errno of a dial that found no free local port,
// as this operating system reports it.
const errnoAddrNotAvail = syscall.Errno(10049)
