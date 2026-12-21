package main

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

// fakeRaw is a syscall.RawConn whose descriptor is a made-up number.
type fakeRaw struct {
	fd  uintptr
	err error
}

func (f fakeRaw) Control(fn func(uintptr)) error {
	if f.err != nil {
		return f.err
	}
	fn(f.fd)
	return nil
}

func (fakeRaw) Read(func(uintptr) bool) error { return nil }

func (fakeRaw) Write(func(uintptr) bool) error { return nil }

type optCall struct {
	fd                 uintptr
	level, name, value int
}

// recordSetter records every option set and fails on the nth call (1-based)
// when failAt is set.
type recordSetter struct {
	calls  []optCall
	failAt int
	err    error
}

func (r *recordSetter) set(fd uintptr, level, name, value int) error {
	r.calls = append(r.calls, optCall{fd, level, name, value})
	if r.failAt == len(r.calls) {
		return r.err
	}
	return nil
}

// Made-up numbers, all different, so a mix-up of level and name shows.
var testOpts = transparentOptions{LevelIP: 100, LevelIPv6: 101, IPTransparent: 102, IPv6Transparent: 103, BindNoPort: 104}

func TestTransparentControlSetsOptionsPerFamily(t *testing.T) {
	tests := []struct {
		network string
		want    []optCall
	}{
		{"tcp4", []optCall{{7, 100, 102, 1}, {7, 100, 104, 1}}},
		{"tcp6", []optCall{{7, 101, 103, 1}, {7, 100, 104, 1}}},
	}
	for _, tc := range tests {
		t.Run(tc.network, func(t *testing.T) {
			rec := &recordSetter{}
			hook := newTransparentControl(testOpts, rec.set, false)
			if err := hook(tc.network, "192.0.2.1:55555", fakeRaw{fd: 7}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(rec.calls, tc.want) {
				t.Errorf("calls = %+v, want %+v", rec.calls, tc.want)
			}
		})
	}
}

func TestTransparentControlSkipOptionSetsNothing(t *testing.T) {
	rec := &recordSetter{}
	hook := newTransparentControl(testOpts, rec.set, true)
	for _, n := range []string{"tcp4", "tcp6", "udp"} {
		if err := hook(n, "192.0.2.1:1", fakeRaw{fd: 7}); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
	if len(rec.calls) != 0 {
		t.Errorf("calls = %+v, want none", rec.calls)
	}
}

func TestTransparentControlErrors(t *testing.T) {
	eperm := os.NewSyscallError("setsockopt", syscall.EPERM)
	t.Run("first option refused keeps the errno and stops", func(t *testing.T) {
		rec := &recordSetter{failAt: 1, err: eperm}
		err := newTransparentControl(testOpts, rec.set, false)("tcp4", "", fakeRaw{fd: 3})
		if err == nil || !errors.Is(err, syscall.EPERM) || len(rec.calls) != 1 {
			t.Fatalf("error = %v after %d call(s)", err, len(rec.calls))
		}
		if got := err.Error(); !strings.Contains(got, "set IP_TRANSPARENT") {
			t.Errorf("error = %q", got)
		}
	})
	t.Run("second option refused", func(t *testing.T) {
		rec := &recordSetter{failAt: 2, err: syscall.EINVAL}
		err := newTransparentControl(testOpts, rec.set, false)("tcp6", "", fakeRaw{fd: 3})
		if !errors.Is(err, syscall.EINVAL) || !strings.Contains(err.Error(), "set IP_BIND_ADDRESS_NO_PORT") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("ipv6 option refused", func(t *testing.T) {
		rec := &recordSetter{failAt: 1, err: syscall.ENOPROTOOPT}
		err := newTransparentControl(testOpts, rec.set, false)("tcp6", "", fakeRaw{fd: 3})
		if !errors.Is(err, syscall.ENOPROTOOPT) || !strings.Contains(err.Error(), "set IPV6_TRANSPARENT") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("not a tcp network", func(t *testing.T) {
		rec := &recordSetter{}
		err := newTransparentControl(testOpts, rec.set, false)("udp", "", fakeRaw{fd: 3})
		if err == nil || !strings.Contains(err.Error(), "neither tcp4 nor tcp6") || len(rec.calls) != 0 {
			t.Errorf("error = %v, calls %+v", err, rec.calls)
		}
	})
	t.Run("socket not reachable", func(t *testing.T) {
		rec := &recordSetter{}
		err := newTransparentControl(testOpts, rec.set, false)("tcp4", "", fakeRaw{err: errors.New("closed for the test")})
		if err == nil || !strings.Contains(err.Error(), "cannot reach the socket") || len(rec.calls) != 0 {
			t.Errorf("error = %v, calls %+v", err, rec.calls)
		}
	})
}
