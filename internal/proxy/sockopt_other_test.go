//go:build !linux

package proxy

import (
	"errors"
	"testing"
	"time"
)

func TestSetUserTimeoutReportsNotSupported(t *testing.T) {
	g := newRig(t)
	if err := SetUserTimeout(g.pc, 0); err != nil {
		t.Errorf("SetUserTimeout(0) = %v, want nil: 0 sets no option", err)
	}
	if err := SetUserTimeout(g.pc, 10*time.Second); !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("SetUserTimeout(10s) = %v, want errors.ErrUnsupported", err)
	}
}

func TestSetLegOptionsLeavesTheUserTimeoutOut(t *testing.T) {
	g := newRig(t)
	ka := defaultKeepalive()
	if err := SetLegOptions(g.pc, ka.Client, ka.UserTimeoutFor(ka.Client)); err != nil {
		t.Errorf("SetLegOptions with the default user timeout = %v, want nil", err)
	}
}
