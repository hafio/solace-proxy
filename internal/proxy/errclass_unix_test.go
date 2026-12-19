//go:build unix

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
	for _, tc := range []struct {
		name      string
		err       error
		reset     bool
		exhausted bool
	}{
		{"nil", nil, false, false},
		{"ECONNRESET", syscall.ECONNRESET, true, false},
		{"ECONNRESET from a read", asNet("read", syscall.ECONNRESET), true, false},
		{"ECONNRESET wrapped again", fmt.Errorf("relay: copy: %w", asNet("splice", syscall.ECONNRESET)), true, false},
		{"EADDRNOTAVAIL", syscall.EADDRNOTAVAIL, false, true},
		{"EADDRNOTAVAIL from a dial", asNet("dial", syscall.EADDRNOTAVAIL), false, true},
		{"EPIPE", asNet("write", syscall.EPIPE), true, false},
		{"ENOTCONN", asNet("shutdown", syscall.ENOTCONN), false, false},
		{"ETIMEDOUT", asNet("read", syscall.ETIMEDOUT), false, false},
		{"ECONNREFUSED", asNet("dial", syscall.ECONNREFUSED), false, false},
		{"EADDRINUSE", asNet("dial", syscall.EADDRINUSE), false, false},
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

func TestResetBeforeHalfCloseIsENOTCONN(t *testing.T) {
	if !resetBeforeHalfClose(fmt.Errorf("relay: half-close: %w", asNet("shutdown", syscall.ENOTCONN))) {
		t.Errorf("ENOTCONN is not read as a reset before the half close")
	}
	for _, err := range []error{nil, net.ErrClosed, asNet("shutdown", syscall.EPIPE)} {
		if resetBeforeHalfClose(err) {
			t.Errorf("resetBeforeHalfClose(%v) = true, want false", err)
		}
	}
}

func TestIsRefusedIsECONNREFUSED(t *testing.T) {
	if !IsRefused(fmt.Errorf("dial: %w", asNet("connect", syscall.ECONNREFUSED))) {
		t.Errorf("ECONNREFUSED is not read as a refused dial")
	}
	for _, err := range []error{nil, net.ErrClosed, asNet("connect", syscall.ETIMEDOUT),
		asNet("connect", syscall.EADDRNOTAVAIL)} {
		if IsRefused(err) {
			t.Errorf("IsRefused(%v) = true, want false", err)
		}
	}
}

// errnoAddrNotAvail is the errno of a dial that found no free local port,
// as this operating system reports it.
const errnoAddrNotAvail = syscall.EADDRNOTAVAIL
